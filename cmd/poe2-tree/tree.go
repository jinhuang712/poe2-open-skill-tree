package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/plan"
)

const farthest = 40 // points from the start, for find

func classes(options, []string) error {
	for _, c := range passives.Classes() {
		names := make([]string, len(c.Ascendancies))
		for k, a := range c.Ascendancies {
			names[k] = both(a.Name)
		}
		fmt.Printf("%s：%s\n", both(c.Name), strings.Join(names, "、"))
	}
	return nil
}

func both(english string) string { return passives.Chinese(english) + "（" + english + "）" }

// treeOf returns the tree of the class that the flag names.
func treeOf(o options) (*passives.Tree, error) {
	if o.class == "" {
		return nil, errors.New("要用 --class 写明职业，例如 --class 暗影")
	}
	c, err := plan.ClassNamed(o.class)
	if err != nil {
		return nil, err
	}
	return passives.NewTree(c.Name, passives.Taste{}, nil)
}

func find(o options, args []string) error {
	t, err := treeOf(o)
	if err != nil {
		return err
	}
	pattern, err := plan.Pattern(args[0])
	if err != nil {
		return err
	}
	var hits []passives.ID
	for _, i := range t.Reached() {
		if (o.all || t.Major(i)) && t.Distance[i] <= o.within && (pattern == nil || t.Matches(i, pattern)) {
			hits = append(hits, i)
		}
	}
	t.Nearest(hits)
	for _, i := range hits {
		fmt.Printf("%3d  %s (%s): %s\n", t.Distance[i], t.Label(i), strings.TrimSpace(t.Node(i).Name), t.Effects(i))
	}
	return nil
}

func route(o options, args []string) error {
	t, err := treeOf(o)
	if err != nil {
		return err
	}
	goals, err := t.LookupAll(args)
	if err != nil {
		return err
	}
	none := passives.NewSet(t.Start)
	taken, err := t.Route(goals, none)
	if err != nil {
		return err
	}
	_, steps, err := t.Attach(none, goals, taken)
	if err != nil {
		return err
	}
	fmt.Printf("%d 点\n", taken.Len()-1)
	for _, step := range steps {
		fmt.Printf("%4d  %s: %s\n", step.Spent, t.Label(step.Goal), t.Effects(step.Goal))
	}
	return nil
}

func ascendancy(_ options, args []string) error {
	var names []string
	for _, c := range passives.Classes() {
		for _, a := range c.Ascendancies {
			names = append(names, a.Name)
		}
	}
	name, err := plan.English(args[0], names)
	if err != nil {
		return err
	}
	a, err := passives.NewAscendancy(name, nil, nil)
	if err != nil {
		return err
	}
	for _, i := range a.IDs {
		near := make([]string, len(a.Near(i)))
		for k, j := range a.Near(i) {
			near[k] = j.Tag()
		}
		fmt.Printf("%s %s（%d 点）: %s  [连着 %s]\n", i.Tag(), a.Label(i), a.Cost(i), passives.Line(a.Node(i).Stats), strings.Join(near, "、"))
		for _, c := range a.Options(i) {
			fmt.Printf("      可选 %s: %s\n", c.Label, passives.Line(c.Stats))
		}
	}
	return nil
}
