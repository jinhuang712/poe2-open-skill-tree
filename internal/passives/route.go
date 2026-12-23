package passives

import (
	"cmp"
	"errors"
	"slices"
)

const rounds = 250 // of the search for a shorter route

// Step is a wanted passive with the points on the way to it, in the order of play.
type Step struct {
	Goal  ID
	Path  []ID // ends at the goal
	Spent int  // points in the whole plan after this step
}

// walk is the memory of a search, which every search of a tree uses again.
type walk struct {
	seen     []uint32 // the search that reached a passive last
	now      uint32
	parent   []ID
	distance []int
	queue    []ID
}

func newWalk(n int) walk {
	return walk{seen: make([]uint32, n), parent: make([]ID, n), distance: make([]int, n)}
}

func (w *walk) visit(i, from ID, distance int) {
	w.seen[i], w.parent[i], w.distance[i] = w.now, from, distance
}

// search walks away from some passives, inside a set when one is given, and stops at the first goal. It returns that goal or None.
// The walk stays in t.walk until the next search.
func (t *Tree) search(from []ID, goals, inside *Set) ID {
	w := &t.walk
	w.now++
	w.queue = append(w.queue[:0], from...)
	for _, i := range from {
		w.visit(i, None, 0)
	}
	at := 0
	for at < len(w.queue) { // the queue grows on the way
		if goal := t.spread(w.queue[at], goals, inside); goal != None {
			return goal
		}
		at++
	}
	return None
}

// spread visits the new neighbours of a passive. It stops at a goal and returns it, or returns None.
func (t *Tree) spread(i ID, goals, inside *Set) ID {
	w := &t.walk
	for _, j := range t.near[i] {
		if w.seen[j] == w.now || inside != nil && !inside.Has(j) {
			continue
		}
		w.visit(j, i, w.distance[i]+1)
		if goals != nil && goals.Has(j) {
			return j
		}
		w.queue = append(w.queue, j)
	}
	return None
}

// Connected tells whether every taken point is joined to the start.
func (t *Tree) Connected(taken *Set) bool {
	t.search([]ID{t.Start}, nil, taken)
	return len(t.walk.queue) == taken.Len()
}

// Attach joins goals to the taken points, nearest first. It returns all points and the steps.
func (t *Tree) Attach(taken, goals, inside *Set) (*Set, []Step, error) {
	taken, goals = taken.Clone(), goals.Minus(taken)
	var steps []Step
	for goals.Len() > 0 {
		goal := t.search(taken.List(), goals, inside)
		if goal == None {
			return nil, nil, errors.New("到不了：" + joined(goals.List(), t.Label))
		}
		path := []ID{}
		for i := goal; !taken.Has(i); i = t.walk.parent[i] {
			path = append(path, i)
			taken.Add(i)
			goals.Drop(i)
		}
		slices.Reverse(path)
		steps = append(steps, Step{Goal: goal, Path: path, Spent: taken.Len() - 1})
	}
	return taken, steps, nil
}

// reach is Attach for goals to which a way is known to lead.
func (t *Tree) reach(taken, goals *Set) *Set {
	all, _, err := t.Attach(taken, goals, nil)
	must(err)
	return all
}

// prune drops every point that neither is wanted nor holds the route together: first the plain ones, and far ones before near ones.
func (t *Tree) prune(taken, keep *Set) *Set {
	taken = taken.Clone()
	loose := taken.Minus(keep).List()
	slices.SortFunc(loose, func(a, b ID) int {
		return cmp.Or(t.liking(a)-t.liking(b), t.Distance[b]-t.Distance[a], int(a-b))
	})
	for _, i := range loose {
		taken.Drop(i)
		if !t.Connected(taken) {
			taken.Add(i)
		}
	}
	return taken
}

// liking is 1 for a passive that the plan prefers, and 0 for another one.
func (t *Tree) liking(i ID) int {
	if t.preferred.Has(i) {
		return 1
	}
	return 0
}

// Route searches for the smallest connected set that holds the base and the goals: first greedy, then with random changes.
// Between routes of one size, the one with more preferred points wins.
func (t *Tree) Route(goals, base *Set) (*Set, error) {
	base = base.Plus(NewSet(t.Start))
	first, _, err := t.Attach(base, goals, nil)
	if err != nil {
		return nil, err
	}
	keep, loose := base.Plus(goals), goals.Minus(base).List()
	best, chance := t.prune(first, keep), newRandom()
	if len(loose) < 2 {
		return best, nil
	}
	for range rounds {
		trial := t.prune(t.reach(t.changed(best, base, loose, chance), goals), keep)
		if t.noWorse(trial, best) {
			best = trial
		}
	}
	return best, nil
}

func (t *Tree) noWorse(a, b *Set) bool {
	return cmp.Or(a.Len()-b.Len(), b.Common(t.preferred)-a.Common(t.preferred)) <= 0
}

// changed takes some goals out of a route, and joins a few of them again in a random order, so that the next route can take another way.
func (t *Tree) changed(best, base *Set, loose []ID, chance *random) *Set {
	const mostCut, mostFirst = 4, 4
	cut := chance.sample(loose, min(len(loose), 1+chance.below(mostCut)))
	t.search([]ID{t.Start}, nil, best.Minus(NewSet(cut...)))
	part := t.prune(NewSet(t.walk.queue...), base)
	first := chance.sample(loose, len(loose))
	for _, goal := range first[:min(len(first), chance.below(mostFirst))] {
		part = t.reach(part, NewSet(goal))
	}
	var liked []ID
	for _, i := range t.preferred.Minus(best).List() {
		if t.touches(i, best) {
			liked = append(liked, i)
		}
	}
	if len(liked) > 0 && chance.half() {
		part = t.reach(part, NewSet(liked[chance.below(len(liked))]))
	}
	return part
}

// NearestSocket returns the jewel socket that costs the fewest points, or None.
func (t *Tree) NearestSocket(taken *Set) ID {
	sockets := NewSet()
	for _, i := range t.usable.List() {
		if t.nodes[i].Socket && !taken.Has(i) {
			sockets.Add(i)
		}
	}
	return t.search(taken.List(), sockets, nil)
}
