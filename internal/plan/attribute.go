package plan

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

// Open is the name for an attribute that a plan does not choose.
const Open = "任意"

// attributeNamed returns the place of an attribute by its Chinese or English name, or -1 for Open.
func attributeNamed(name string) (int, error) {
	if name == Open {
		return -1, nil
	}
	k := slices.IndexFunc(passives.Attributes(), func(c passives.Choice) bool { return name == c.Label || strings.EqualFold(name, c.Name) })
	if k < 0 {
		return -1, fmt.Errorf("没有叫 %s 的属性；可以选：力量、敏捷、智慧，或者%s", name, Open)
	}
	return k, nil
}

// attributePassive returns the passive of a tag, when it offers an attribute.
func attributePassive(tag string) (passives.ID, error) {
	i := passives.ByTag(tag)
	if !passives.OffersAttribute(i) {
		return passives.None, fmt.Errorf("%s 不能选属性，只有“+5 任意属性”的天赋可以", tag)
	}
	return i, nil
}

// namedAttributes returns the place of the attribute that the plan names for each passive.
func (p *Plan) namedAttributes() (map[passives.ID]int, error) {
	out := map[passives.ID]int{}
	for _, name := range slices.Sorted(maps.Keys(p.Attributes)) {
		k, err := attributeNamed(name)
		if err != nil {
			return nil, err
		}
		for _, tag := range p.Attributes[name] {
			i, err := attributePassive(tag)
			if err != nil {
				return nil, err
			}
			if _, twice := out[i]; twice {
				return nil, fmt.Errorf("%s 选了两种属性", tag)
			}
			out[i] = k
		}
	}
	return out, nil
}

// chooseAttributes gives the taken passives the attributes that the plan names. A choice for another passive waits until the plan takes it.
func (s *Solved) chooseAttributes() error {
	named, err := s.namedAttributes()
	if err != nil {
		return err
	}
	taken := s.Last()
	for i, k := range named {
		if k >= 0 && taken.Has(i) {
			s.Tree.Choose(i, k)
		}
	}
	return nil
}

// attributePoints returns the taken passives that offer an attribute, in the order of play.
func (s *Solved) attributePoints() []passives.ID {
	var out []passives.ID
	for _, part := range s.Parts {
		for _, step := range part.Steps {
			out = append(out, slices.DeleteFunc(slices.Clone(step.Path), func(i passives.ID) bool { return !passives.OffersAttribute(i) })...)
		}
	}
	return out
}

// ChooseAttribute gives an attribute to the passives with the tags. Without tags it takes the first ones in the order of play that
// have none yet, at most so many, or all of them for 0. Open gives choices back in the same way.
func (p *Plan) ChooseAttribute(name string, tags []string, most int) error {
	wanted, err := attributeNamed(name)
	if err != nil {
		return err
	}
	s, err := p.Solve()
	if err != nil {
		return err
	}
	points := s.attributePoints()
	chosen, err := s.wantedPoints(points, tags, wanted >= 0)
	if err != nil {
		return err
	}
	if most > 0 && most < len(chosen) {
		chosen = chosen[:most]
	}
	p.Attributes = nil
	for _, i := range points {
		k, ok := s.Tree.Attribute(i)
		if slices.Contains(chosen, i) {
			k, ok = wanted, wanted >= 0
		}
		if ok {
			p.setAttribute(k, i)
		}
	}
	return nil
}

// wantedPoints returns the passives with the tags, or without tags those that a choice would change.
func (s *Solved) wantedPoints(points []passives.ID, tags []string, choosing bool) ([]passives.ID, error) {
	var out []passives.ID
	for _, tag := range tags {
		i, err := attributePassive(tag)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(points, i) {
			return nil, fmt.Errorf("%s 没有点", tag)
		}
		out = append(out, i)
	}
	if len(tags) > 0 {
		return out, nil
	}
	return slices.DeleteFunc(slices.Clone(points), func(i passives.ID) bool {
		_, has := s.Tree.Attribute(i)
		return has == choosing
	}), nil
}

func (p *Plan) setAttribute(k int, i passives.ID) {
	if p.Attributes == nil {
		p.Attributes = map[string][]string{}
	}
	label := passives.Attributes()[k].Label
	p.Attributes[label] = append(p.Attributes[label], i.Tag())
}

// AttributeCounts tells how many points give each attribute, and how many are still open.
func (s *Solved) AttributeCounts() string {
	points, counts := s.attributePoints(), make([]int, len(passives.Attributes()))
	open := len(points)
	for _, i := range points {
		if k, ok := s.Tree.Attribute(i); ok {
			counts[k]++
			open--
		}
	}
	var out []string
	for k, c := range passives.Attributes() {
		out = append(out, fmt.Sprintf("%s %d 点", c.Label, counts[k]))
	}
	return strings.Join(append(out, fmt.Sprintf("%s %d 点", Open, open)), "，")
}
