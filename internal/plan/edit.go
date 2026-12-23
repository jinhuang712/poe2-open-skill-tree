package plan

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

const (
	mostNamesakes = 6 // that a message lists
	mostSimilar   = 8
)

// Add adds passives of the tree or of the ascendancy, by name or "#number". The way to them follows by itself.
func (p *Plan) Add(names []string, stage, group string) error {
	s, err := p.Solve()
	if err != nil {
		return err
	}
	place, err := p.stage(stage)
	if err != nil {
		return err
	}
	for _, name := range names {
		i, err := s.meant(name)
		if err != nil {
			return err
		}
		if i != passives.None {
			place.add(group, s.Named(i))
		} else if !p.addInner(s.Tree.Ascendancy, name) {
			return s.unknown(name)
		}
	}
	return nil
}

func (p *Plan) stage(name string) (*Stage, error) {
	names := make([]string, len(p.Stages))
	for k, s := range p.Stages {
		names[k] = s.Name
	}
	k := slices.Index(names, name)
	if name == "" {
		k = len(names) - 1
	}
	if k < 0 {
		return nil, fmt.Errorf("没有叫 %s 的阶段；现有：%s", name, strings.Join(names, "、"))
	}
	return &p.Stages[k], nil
}

func (s *Stage) add(group, name string) {
	k := slices.IndexFunc(s.Groups, func(g PassiveList) bool { return g.Name == group })
	if k < 0 {
		k, s.Groups = len(s.Groups), append(s.Groups, PassiveList{Name: group, Take: []string{}})
	}
	if !slices.Contains(s.Groups[k].Take, name) {
		s.Groups[k].Take = append(s.Groups[k].Take, name)
	}
}

// Named returns the text that a plan uses for a passive: its name, or "#number" when the name is not enough.
func (s *Solved) Named(i passives.ID) string {
	if label := s.Tree.Label(i); s.Tree.Major(i) && s.Tree.Find(label) == i {
		return label
	}
	return i.Tag()
}

// meant returns the passive of the tree that a name means, or None. A name that several passives share is an error.
func (s *Solved) meant(name string) (passives.ID, error) {
	if i := s.Tree.Find(name); i != passives.None || strings.HasPrefix(name, "#") {
		return i, nil
	}
	outer, inner := s.Tree.Namesakes(name), []passives.ID(nil)
	if s.Tree.Ascendancy != nil {
		inner = s.Tree.Ascendancy.Namesakes(name)
	}
	all := append(slices.Clone(outer), inner...)
	if len(all) < 2 {
		if len(outer) == 1 {
			return outer[0], nil
		}
		return passives.None, nil
	}
	rows := []string{fmt.Sprintf("有 %d 个天赋叫 %s，要写编号，例如 '%s'：", len(all), name, all[0].Tag())}
	for _, i := range outer[:min(len(outer), mostNamesakes)] {
		rows = append(rows, fmt.Sprintf("  %s  离起点 %d 点：%s", i.Tag(), s.Tree.Distance[i], s.Tree.Effects(i)))
	}
	for _, i := range inner {
		rows = append(rows, fmt.Sprintf("  %s  升华：%s", i.Tag(), passives.Line(s.Tree.Ascendancy.Stats(i))))
	}
	if len(outer) > mostNamesakes {
		rows = append(rows, fmt.Sprintf("  还有 %d 个更远的", len(outer)-mostNamesakes))
	}
	return passives.None, fmt.Errorf("%s", strings.Join(rows, "\n"))
}

// addInner adds a point of the ascendancy by its name, its tag or the name of a choice. It tells whether there is one.
func (p *Plan) addInner(mine *passives.Ascendancy, name string) bool {
	if mine == nil {
		return false
	}
	i, choice := mine.Find(name)
	if i == passives.None {
		return false
	}
	if !slices.Contains(p.Ascendancy.Take, i.Tag()) {
		p.Ascendancy.Take = append(p.Ascendancy.Take, i.Tag())
	}
	if choice != "" {
		if p.Ascendancy.Choices == nil {
			p.Ascendancy.Choices = map[string]string{}
		}
		p.Ascendancy.Choices[i.Tag()] = choice
	}
	return true
}

// unknown tells that no passive has a name, with names that hold the text.
func (s *Solved) unknown(name string) error {
	var near []string
	for _, i := range s.Tree.Reached() {
		if s.Tree.Major(i) {
			near = append(near, s.Tree.Label(i))
		}
	}
	if mine := s.Tree.Ascendancy; mine != nil {
		for _, i := range mine.IDs {
			near = append(near, mine.Label(i))
		}
	}
	near = slices.DeleteFunc(near, func(label string) bool { return !strings.Contains(label, name) })
	slices.Sort(near)
	near = slices.Compact(near)
	if len(near) == 0 {
		return fmt.Errorf("没有叫 %s 的天赋", name)
	}
	return fmt.Errorf("没有叫 %s 的天赋；相近的名字：%s", name, strings.Join(near[:min(len(near), mostSimilar)], "、"))
}

// Remove removes passives. The way that only they needed goes with them.
func (p *Plan) Remove(names []string) error {
	s, err := p.Solve()
	if err != nil {
		return err
	}
	for _, name := range names {
		if !p.removeOuter(s, name) && !p.removeInner(s.Tree.Ascendancy, name) {
			return s.notTaken(name)
		}
	}
	for k := range p.Stages {
		p.Stages[k].Groups = slices.DeleteFunc(p.Stages[k].Groups, func(g PassiveList) bool { return len(g.Take) == 0 })
	}
	return nil
}

func (p *Plan) removeOuter(s *Solved, name string) bool {
	i, found := s.Tree.Find(name), false
	if i == passives.None {
		return false
	}
	for _, stage := range p.Stages {
		for k := range stage.Groups {
			stage.Groups[k].Take = slices.DeleteFunc(stage.Groups[k].Take, func(n string) bool {
				same := s.Tree.Find(n) == i
				found = found || same
				return same
			})
		}
	}
	return found
}

func (p *Plan) removeInner(mine *passives.Ascendancy, name string) bool {
	if mine == nil {
		return false
	}
	i, _ := mine.Find(name)
	if i == passives.None || !slices.Contains(p.Ascendancy.Take, i.Tag()) {
		return false
	}
	p.Ascendancy.Take = slices.DeleteFunc(p.Ascendancy.Take, func(tag string) bool { return tag == i.Tag() })
	delete(p.Ascendancy.Choices, i.Tag())
	return true
}

func (s *Solved) notTaken(name string) error {
	i, onTheWay := s.Tree.Find(name), false
	if i != passives.None {
		onTheWay = s.Last().Has(i)
	}
	if mine := s.Tree.Ascendancy; mine != nil {
		inner, _ := mine.Find(name)
		onTheWay = onTheWay || slices.Contains(mine.Taken, inner)
	}
	if onTheWay {
		return fmt.Errorf("%s 在通往其他天赋的路上，要先去掉它后面的天赋", name)
	}
	return fmt.Errorf("%s 没有点", name)
}

// OpenChoices returns one line for each point of the ascendancy that still needs a choice.
func (s *Solved) OpenChoices() []string {
	var out []string
	mine := s.Tree.Ascendancy
	if mine == nil {
		return nil
	}
	for _, i := range mine.Unchosen() {
		var labels []string
		for _, c := range mine.Options(i) {
			labels = append(labels, c.Label)
		}
		out = append(out, fmt.Sprintf("%s（%s）还没有选效果，用 add 加上其中一个：%s", mine.Label(i), i.Tag(), strings.Join(labels, "、")))
	}
	return out
}
