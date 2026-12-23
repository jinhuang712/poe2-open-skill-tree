package passives

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Limit is the most points that an ascendancy takes.
const Limit = 8

// Ascendancy holds the points of one ascendancy, and those that a plan takes.
type Ascendancy struct {
	Name   string // in English
	Start  ID
	IDs    []ID // in the order of the numbers
	Taken  []ID // in the order of play, without the start
	Either [][]ID
	nodes  map[ID]Node
	links  map[ID][]ID
	chosen map[ID]int // the place of the chosen option
}

// Choice is an option with the name that a reader sees.
type Choice struct {
	Label string
	Option
}

// NewAscendancy returns an ascendancy with the points of a plan. Choices holds the name of an option by the tag of its passive.
func NewAscendancy(name string, take []string, choices map[string]string) (*Ascendancy, error) {
	a := &Ascendancy{Name: name, Start: None, nodes: map[ID]Node{}, chosen: map[ID]int{}}
	a.collect()
	if a.Start == None {
		return nil, fmt.Errorf("没有叫 %s 的升华", name)
	}
	a.links = neighbours(data().nodes, NewSet(a.IDs...))
	for i := range a.links {
		slices.Sort(a.links[i])
		a.links[i] = slices.Compact(a.links[i])
	}
	a.findRivals()
	for _, tag := range slices.Sorted(maps.Keys(choices)) {
		if err := a.choose(ByTag(tag), choices[tag]); err != nil {
			return nil, err
		}
	}
	return a, a.solve(take)
}

// collect finds the passives of the ascendancy.
func (a *Ascendancy) collect() {
	for _, i := range All() {
		n := Raw(i)
		if version, ok := n.Options.Versions[a.Name]; ok { // Abyssal Lich is a version of Lich
			n = n.as(version)
		} else if n.Ascendancy != a.Name {
			continue
		}
		a.nodes[i], a.IDs = n, append(a.IDs, i)
		if n.AscendancyRoot {
			a.Start = i
		}
	}
}

// findRivals finds the passives of which only one can be taken.
func (a *Ascendancy) findRivals() {
	for _, i := range a.IDs {
		if !a.nodes[i].Chooser {
			continue
		}
		var group []ID
		for _, j := range a.Near(i) {
			if a.nodes[j].Choice {
				group = append(group, j)
			}
		}
		a.Either = append(a.Either, group)
	}
}

func (a *Ascendancy) choose(i ID, name string) error {
	options := a.Options(i)
	if len(options) == 0 {
		return nil
	}
	k := slices.IndexFunc(options, func(c Choice) bool { return name == c.Name || name == c.Label })
	if k < 0 {
		return fmt.Errorf("%s 没有叫 %s 的选项；可选：%s", a.Label(i), name, joined(options, func(c Choice) string { return c.Label }))
	}
	a.chosen[i] = k
	return nil
}

// Has tells whether a passive belongs to the ascendancy.
func (a *Ascendancy) Has(i ID) bool { _, ok := a.nodes[i]; return ok }

// Node returns a passive as this ascendancy sees it.
func (a *Ascendancy) Node(i ID) Node { return a.nodes[i] }

// Near returns the passives next to one, in the order of the numbers.
func (a *Ascendancy) Near(i ID) []ID { return slices.SortedFunc(slices.Values(a.links[i]), ByNumbers) }

// Label returns the Chinese name of a passive.
func (a *Ascendancy) Label(i ID) string { return chineseOf(a.nodes[i]) }

// Cost returns the points that a passive costs. The options of a choice are free.
func (a *Ascendancy) Cost(i ID) int {
	if n := a.nodes[i]; i == a.Start || n.Free || n.Choice {
		return 0
	}
	return 1
}

// Points returns the points that the plan spends.
func (a *Ascendancy) Points() int {
	sum := 0
	for _, i := range a.Taken {
		sum += a.Cost(i)
	}
	return sum
}

// Options returns the choices that a passive offers after it is taken. When they all have the name of the passive, the skill that each grants tells them apart.
func (a *Ascendancy) Options(i ID) []Choice {
	var out []Choice
	names := map[string]bool{}
	for _, o := range a.nodes[i].Options.Choices {
		out = append(out, Choice{Chinese(o.Name), o})
		names[Chinese(o.Name)] = true
	}
	if len(names) == len(out) {
		return out
	}
	for k := range out {
		lines := Effects(out[k].Stats)
		parts := strings.Split(lines[len(lines)-1], ": ")
		out[k].Label = parts[len(parts)-1]
	}
	return out
}

// Chosen returns the place of the chosen option of a passive.
func (a *Ascendancy) Chosen(i ID) (int, bool) { k, ok := a.chosen[i]; return k, ok }

// ChosenLabel returns the name of the chosen option of a passive, or nothing.
func (a *Ascendancy) ChosenLabel(i ID) string {
	if k, ok := a.chosen[i]; ok {
		return a.Options(i)[k].Label
	}
	return ""
}

// Unchosen returns the taken passives that still need a choice.
func (a *Ascendancy) Unchosen() []ID {
	var out []ID
	for _, i := range a.Taken {
		if _, ok := a.chosen[i]; !ok && len(a.nodes[i].Options.Choices) > 0 {
			out = append(out, i)
		}
	}
	return out
}

// Stats returns the English effects of a passive, with those of its chosen option.
func (a *Ascendancy) Stats(i ID) []string {
	stats := slices.Clone(a.nodes[i].Stats)
	if k, ok := a.chosen[i]; ok {
		stats = append(stats, a.nodes[i].Options.Choices[k].Stats...)
	}
	return stats
}

// Find finds a passive by its tag or by name, also through one of its choices. It returns the passive and the name of the choice.
func (a *Ascendancy) Find(name string) (ID, string) {
	if i := ByTag(name); i != None && a.Has(i) {
		return i, ""
	}
	for _, i := range a.IDs {
		if a.named(i, name) {
			return i, ""
		}
		options := a.Options(i)
		if k := slices.IndexFunc(options, func(c Choice) bool { return name == c.Name || name == c.Label }); k >= 0 {
			return i, options[k].Label
		}
	}
	return None, ""
}

func (a *Ascendancy) named(i ID, name string) bool {
	return i != a.Start && (name == a.nodes[i].Name || name == a.Label(i))
}

// Namesakes returns the passives that have a name.
func (a *Ascendancy) Namesakes(name string) []ID {
	return slices.DeleteFunc(slices.Clone(a.IDs), func(i ID) bool { return !a.named(i, name) })
}

// solve takes every passive that the goals need, in the order of play.
func (a *Ascendancy) solve(goals []string) error {
	taken := []ID{a.Start}
	for _, tag := range goals {
		goal := ByTag(tag)
		if goal == None || !a.Has(goal) {
			return fmt.Errorf("%s 不属于升华 %s", tag, Chinese(a.Name))
		}
		steps, err := a.needs(goal)
		if err != nil {
			return err
		}
		for _, step := range append(steps, goal) {
			path, err := a.path(taken, step)
			if err != nil {
				return err
			}
			taken = append(taken, path...)
		}
	}
	a.Taken = taken[1:]
	return a.checkRivals()
}

// needs returns the points that make a passive appear, and makes the choice that it needs at another one.
func (a *Ascendancy) needs(goal ID) ([]ID, error) {
	var steps []ID
	n := a.nodes[goal]
	if n.Unlock != nil {
		for _, number := range n.Unlock.Nodes {
			steps = append(steps, ByNumber(number))
		}
	}
	if n.Variant == nil || n.Variant.Effect == 0 {
		return steps, nil
	}
	at := ByNumber(n.Variant.Node)
	wanted := slices.IndexFunc(a.Options(at), func(c Choice) bool { return c.Effect == n.Variant.Effect })
	if k, ok := a.chosen[at]; ok && k != wanted {
		return nil, fmt.Errorf("%s 需要 %s 选 %s", a.Label(goal), a.Label(at), a.Options(at)[wanted].Label)
	}
	a.chosen[at] = wanted
	return steps, nil
}

func (a *Ascendancy) checkRivals() error {
	for _, group := range a.Either {
		var both []ID
		for _, i := range group {
			if slices.Contains(a.Taken, i) {
				both = append(both, i)
			}
		}
		if len(both) > 1 {
			return fmt.Errorf("%s 只能选一个", joined(both, a.Label))
		}
	}
	return nil
}

// path returns the cheapest way from the taken passives to a goal, in the order of play.
func (a *Ascendancy) path(taken []ID, goal ID) ([]ID, error) {
	type way struct {
		spent int
		steps []ID
	}
	best, queue := map[ID]way{}, slices.Sorted(slices.Values(taken))
	for _, i := range taken {
		best[i] = way{}
	}
	for at := 0; at < len(queue); at++ {
		i := queue[at]
		for _, j := range a.links[i] {
			spent := best[i].spent + a.Cost(j)
			if old, ok := best[j]; !ok || spent < old.spent {
				best[j] = way{spent, append(slices.Clone(best[i].steps), j)}
				queue = append(queue, j)
			}
		}
	}
	found, ok := best[goal]
	if !ok {
		return nil, fmt.Errorf("%s（%s）不能用升华点数点出来", a.Label(goal), goal.Tag())
	}
	return found.steps, nil
}
