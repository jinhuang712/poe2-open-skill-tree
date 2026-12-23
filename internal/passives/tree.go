package passives

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	otherStart = regexp.MustCompile(`^Can Allocate Passive Skills from the (\w+)'s starting point`)
	morePoints = regexp.MustCompile(`^Grants (\d+) Passive Skill Point`)
)

// Taste tells which points a route takes when several routes have one length: those whose English effects match Prefer and not Avoid.
type Taste struct {
	Prefer, Avoid *regexp.Regexp
}

// Tree is the passive tree seen from the start of one class, with the changes that the ascendancy makes.
type Tree struct {
	Class      Class
	Ascendancy *Ascendancy // or nil
	Start      ID
	Bonus      int   // points that the ascendancy grants
	Distance   []int // points from the start, by ID, or -1 where no way leads
	nodes      []Node
	usable     *Set
	near       [][]ID
	preferred  *Set
	attribute  map[ID]int // the place of a chosen attribute
	walk       walk
}

// NewTree returns the tree of a class, by its English name.
func NewTree(class string, taste Taste, ascendancy *Ascendancy) (*Tree, error) {
	k := slices.IndexFunc(Classes(), func(c Class) bool { return c.Name == class })
	if k < 0 {
		return nil, fmt.Errorf("没有叫 %s 的职业；可用的职业：%s", class, joined(Classes(), func(c Class) string { return Chinese(c.Name) }))
	}
	t := &Tree{Class: Classes()[k], Ascendancy: ascendancy, nodes: slices.Clone(data().nodes), Start: startOf(class)}
	others := t.gifts()
	// Two classes share each start, and some passives near it have another name and effect for one of the two.
	for i := range t.nodes {
		for _, owner := range append([]string{class}, others...) {
			if version, ok := t.nodes[i].Options.Versions[owner]; ok {
				t.nodes[i] = t.nodes[i].as(version)
			}
		}
	}
	t.join(others)
	t.walk = newWalk(len(t.nodes))
	t.search([]ID{t.Start}, nil, nil)
	t.Distance = slices.Repeat([]int{-1}, len(t.nodes))
	for _, i := range t.walk.queue {
		t.Distance[i] = t.walk.distance[i]
	}
	t.preferred = NewSet()
	for _, i := range t.walk.queue {
		if text := strings.Join(t.nodes[i].Stats, " | "); taste.likes(text) {
			t.preferred.Add(i)
		}
	}
	return t, nil
}

func (t Taste) likes(text string) bool {
	return t.Prefer != nil && t.Prefer.MatchString(text) && (t.Avoid == nil || !t.Avoid.MatchString(text))
}

func startOf(class string) ID {
	for _, i := range All() {
		if slices.Contains(Raw(i).Starts, class) {
			return i
		}
	}
	return None
}

// gifts counts the points that the ascendancy grants, and returns the classes whose start it opens.
func (t *Tree) gifts() []string {
	var others []string
	if t.Ascendancy == nil {
		return nil
	}
	for _, i := range t.Ascendancy.Taken {
		gift := GiftOf(t.Ascendancy.Stats(i))
		t.Bonus += gift.Points
		if gift.Class != "" {
			others = append(others, gift.Class)
		}
	}
	return others
}

// Gift is what a point of an ascendancy opens.
type Gift struct {
	Points int
	Class  string // whose start it opens
}

// GiftOf reads the gift from the English effects.
func GiftOf(stats []string) Gift {
	var g Gift
	for _, text := range stats {
		if m := morePoints.FindStringSubmatch(text); m != nil {
			n, _ := strconv.Atoi(m[1])
			g.Points += n
		}
		if m := otherStart.FindStringSubmatch(text); m != nil {
			g.Class = m[1]
		}
	}
	return g
}

// join finds the neighbours of every usable passive. The start of another class costs no point, so its neighbours join this start.
func (t *Tree) join(others []string) {
	t.usable = NewSet()
	for i, n := range t.nodes {
		if ID(i) == t.Start || t.open(n) {
			t.usable.Add(ID(i))
		}
	}
	links := neighbours(t.nodes, t.usable)
	for _, class := range others {
		start := startOf(class)
		for _, i := range neighbours(t.nodes, t.usable.Plus(NewSet(start)))[start] {
			links[t.Start], links[i] = append(links[t.Start], i), append(links[i], t.Start)
		}
	}
	t.near = make([][]ID, len(t.nodes))
	for i, near := range links {
		slices.Sort(near)
		t.near[i] = slices.Compact(near)
	}
}

func neighbours(nodes []Node, among *Set) map[ID][]ID {
	links := map[ID][]ID{}
	for _, i := range among.List() {
		for _, l := range nodes[i].Links {
			if l.To != None && l.To != i && among.Has(l.To) {
				links[i], links[l.To] = append(links[i], l.To), append(links[l.To], i)
			}
		}
	}
	return links
}

// open tells whether a passive belongs to the tree of this character. Some appear only after a point of the ascendancy.
func (t *Tree) open(n Node) bool {
	if n.Unlock != nil {
		for _, need := range n.Unlock.Nodes {
			if t.Ascendancy == nil || !slices.Contains(t.Ascendancy.Taken, ByNumber(need)) {
				return false
			}
		}
	}
	return n.Name != "" && n.Ascendancy == "" && !n.OnlyImage && len(n.Starts) == 0
}

// Node returns a passive as this class sees it.
func (t *Tree) Node(i ID) Node { return t.nodes[i] }

// Reached returns the passives to which a way leads, in the order of their IDs.
func (t *Tree) Reached() []ID {
	var out []ID
	for i, d := range t.Distance {
		if d >= 0 {
			out = append(out, ID(i))
		}
	}
	return out
}

// Major tells whether a passive is a notable or a keystone.
func (t *Tree) Major(i ID) bool { return t.nodes[i].Notable || t.nodes[i].Keystone }

// Label returns the name that a reader sees.
func (t *Tree) Label(i ID) string {
	switch {
	case t.nodes[i].Socket:
		return "珠宝插槽"
	case t.Major(i):
		return chineseOf(t.nodes[i])
	}
	return i.Tag() + " " + chineseOf(t.nodes[i])
}

// Name returns the Chinese name of a passive without its number.
func (t *Tree) Name(i ID) string { return chineseOf(t.nodes[i]) }

// Effects returns the Chinese effects of a passive in one line.
func (t *Tree) Effects(i ID) string { return Line(t.nodes[i].Stats) }

// Matches tells whether the name or an effect matches a pattern, in either language.
func (t *Tree) Matches(i ID, pattern *regexp.Regexp) bool {
	return pattern.MatchString(strings.Join([]string{t.nodes[i].Name, t.Label(i), strings.Join(t.nodes[i].Stats, " | "), t.Effects(i)}, " | "))
}

// Find finds a notable or keystone by its Chinese or English name, or any passive by "#number". The nearest one wins.
func (t *Tree) Find(name string) ID {
	if strings.HasPrefix(name, "#") {
		if i := ByTag(name); i != None && t.Distance[i] >= 0 {
			return i
		}
		return None
	}
	best := None
	for _, i := range t.Reached() {
		if t.Major(i) && t.named(i, strings.TrimSpace(name)) && (best == None || t.Distance[i] < t.Distance[best]) {
			best = i
		}
	}
	return best
}

func (t *Tree) named(i ID, name string) bool {
	return strings.EqualFold(name, strings.TrimSpace(t.nodes[i].Name)) || strings.EqualFold(name, chineseOf(t.nodes[i]))
}

// Namesakes returns the passives that have a name, nearest first.
func (t *Tree) Namesakes(name string) []ID {
	var hits []ID
	for _, i := range t.Reached() {
		if i != t.Start && t.named(i, name) {
			hits = append(hits, i)
		}
	}
	t.Nearest(hits)
	return hits
}

// Nearest sorts passives by the distance from the start.
func (t *Tree) Nearest(ids []ID) {
	slices.SortFunc(ids, func(a, b ID) int { return cmp.Or(t.Distance[a]-t.Distance[b], int(a-b)) })
}

// Lookup finds a passive like Find does, or tells how to find its name.
func (t *Tree) Lookup(name string) (ID, error) {
	if i := t.Find(name); i != None {
		return i, nil
	}
	return None, fmt.Errorf("没有点得到的核心天赋叫 %s；先查名字：poe2-tree find '%s' --class %s", name, name, Chinese(t.Class.Name))
}

// LookupAll finds several passives.
func (t *Tree) LookupAll(names []string) (*Set, error) {
	found := NewSet()
	for _, name := range names {
		i, err := t.Lookup(name)
		if err != nil {
			return nil, err
		}
		found.Add(i)
	}
	return found, nil
}

// Beside returns the small passives that match a pattern and touch the route, so that each costs one point.
func (t *Tree) Beside(taken *Set, pattern *regexp.Regexp) []ID {
	var out []ID
	for _, i := range t.usable.Minus(taken).List() {
		if !t.Major(i) && t.touches(i, taken) && t.Matches(i, pattern) {
			out = append(out, i)
		}
	}
	return out
}

func (t *Tree) touches(i ID, taken *Set) bool { return slices.ContainsFunc(t.near[i], taken.Has) }

func joined[T any](list []T, text func(T) string) string {
	out := make([]string, len(list))
	for k, x := range list {
		out[k] = text(x)
	}
	return strings.Join(out, "、")
}
