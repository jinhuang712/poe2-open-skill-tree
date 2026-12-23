package page

import (
	"slices"
	"strconv"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

func numbers(ids []passives.ID) []int {
	out := make([]int, len(ids))
	for k, i := range ids {
		out[k] = i.Number()
	}
	return out
}

func key(i passives.ID) string { return strconv.Itoa(i.Number()) }

// noInner is the part of a character without an ascendancy.
func noInner() innerPart {
	return innerPart{Nodes: []row{}, Lines: []line{}, Free: []int{}, Choices: map[string][]choice{}, Needs: map[string][]int{},
		When: map[string][2]int{}, Either: [][]int{}, Opens: map[string][]gift{}, Gates: map[string][]int{}}
}

// inner returns what an ascendancy adds to the tree of its class.
func (l *library) inner(t *passives.Tree, place int) innerPart {
	where := t.Class.Ascendancies[place]
	a, err := passives.NewAscendancy(where.Name, nil, nil)
	if err != nil {
		panic(err) // the names come from the same data
	}
	out, middle, first := noInner(), spot{where.X, where.Y}, a.Start.Number()
	out.Title, out.Number, out.Limit, out.Start = passives.Chinese(a.Name), place+1, passives.Limit, &first
	for _, i := range a.IDs {
		l.addInner(&out, a, i, middle)
	}
	for _, group := range a.Either {
		out.Either = append(out.Either, numbers(group))
	}
	gates, fresh := gatesOf(t, a)
	out.Gates = gates
	out.Lines = connect(a.Node, a.IDs, passives.NewSet(a.IDs...), middle)
	hidden := slices.SortedFunc(slices.Values(fresh.List()), passives.ByNumbers)
	for _, i := range hidden {
		out.Nodes = append(out.Nodes, l.row(i, kindOf(t, i), t.Node(i), t.Name(i), origin))
	}
	all := fresh.Plus(passives.NewSet(l.ids...)).List()
	slices.SortFunc(all, passives.ByNumbers)
	out.Lines = append(out.Lines, connect(t.Node, all, fresh, origin)...)
	return out
}

// addInner adds one passive of the ascendancy with its choices, its conditions and what it opens.
func (l *library) addInner(out *innerPart, a *passives.Ascendancy, i passives.ID, middle spot) {
	n, kind := a.Node(i), innerSmall
	switch {
	case i == a.Start:
		kind = innerStart
	case n.Notable || n.Keystone:
		kind = innerNotable
	}
	out.Nodes = append(out.Nodes, l.row(i, kind, n, a.Label(i), middle))
	options := a.Options(i)
	for _, o := range options {
		out.Choices[key(i)] = append(out.Choices[key(i)], choice{o.Label, passives.Effects(o.Stats), addText(&l.icons, o.Icon)})
	}
	if n.Unlock != nil {
		out.Needs[key(i)] = n.Unlock.Nodes
	}
	if v := n.Variant; v != nil {
		out.When[key(i)] = [2]int{v.Node, slices.IndexFunc(a.Options(passives.ByNumber(v.Node)), func(c passives.Choice) bool { return v.Effect != 0 && c.Effect == v.Effect })}
	}
	if a.Cost(i) == 0 {
		out.Free = append(out.Free, i.Number())
	}
	if gifts := l.opens(n, options); len(gifts) > 0 {
		out.Opens[key(i)] = gifts
	}
}

// opens returns what a point opens: more points, or the start of another class. A point with choices has one entry for each.
// The classes whose start can be opened have no versions of passives of their own, so the start is all that changes.
func (l *library) opens(n passives.Node, options []passives.Choice) []gift {
	some := func(g gift) bool { return g != gift{} }
	var gifts []gift
	for _, o := range options {
		gifts = append(gifts, l.gift(o.Stats))
	}
	if slices.ContainsFunc(gifts, some) {
		return gifts
	}
	if own := l.gift(n.Stats); some(own) {
		return []gift{own}
	}
	return nil
}

func (l *library) gift(stats []string) gift {
	g := passives.GiftOf(stats)
	out := gift{Bonus: g.Points}
	for _, t := range l.trees {
		if t.Class.Name == g.Class {
			out.Start = t.Start.Number()
		}
	}
	return out
}

// gatesOf returns the passives of the main tree that appear only after a point of the ascendancy, by that point and as one set.
func gatesOf(t *passives.Tree, a *passives.Ascendancy) (map[string][]int, *passives.Set) {
	gates, fresh := map[string][]int{}, passives.NewSet()
	for _, i := range passives.All() {
		n := t.Node(i)
		if n.Unlock == nil || len(n.Unlock.Nodes) != 1 || n.Name == "" || n.OnlyImage {
			continue
		}
		if need := passives.ByNumber(n.Unlock.Nodes[0]); need != passives.None && a.Has(need) {
			gates[key(need)] = append(gates[key(need)], i.Number())
			fresh.Add(i)
		}
	}
	return gates, fresh
}

// Library returns the trees of all characters for the planner.
func Library() Entries {
	l := whole()
	var classes, inner Entries
	for _, t := range l.trees {
		classes = append(classes, Entry{t.Class.Name, l.Classes[t.Class.Name]})
		for _, a := range t.Class.Ascendancies {
			inner = append(inner, Entry{a.Name, l.Inner[a.Name]})
		}
	}
	return append(Entries{{"nodes", l.Nodes}, {"lines", l.Lines}, {"classes", classes}, {"ascendancies", inner}}, l.shared()...)
}

func (l *library) shared() Entries {
	return Entries{{"kinds", kinds}, {"glows", l.Glows}, {"names", l.names.values}, {"effects", l.effects.values},
		{"icons", l.icons.values}, {"frames", l.frames.values}, {"patterns", l.patterns.values}}
}

// Character returns the tree of one character, by the English names. web/chooser.js joins the parts in the same way.
func Character(class, ascendancy string) Entries {
	l := whole()
	own, inner := l.Classes[class], noInner()
	if ascendancy != "" {
		inner = l.Inner[ascendancy]
	}
	return append(l.shared(), Entries{
		{"className", own.Title}, {"classId", own.Number}, {"start", own.Start},
		{"nodes", slices.Concat(l.Nodes, own.Nodes, inner.Nodes)}, {"lines", slices.Concat(l.Lines, inner.Lines)},
		{"ascendancy", inner.Title}, {"ascendancyId", inner.Number}, {"ascendancyStart", inner.Start}, {"limit", inner.Limit},
		{"free", inner.Free}, {"choices", inner.Choices}, {"needs", inner.Needs}, {"when", inner.When}, {"either", inner.Either},
		{"opens", inner.Opens}, {"gates", inner.Gates},
	}...)
}
