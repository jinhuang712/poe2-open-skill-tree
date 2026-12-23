package passives

import (
	"slices"
	"strings"
	"sync"
)

// AnyAttribute is the effect of a small passive whose attribute the character chooses. A plan can leave this open.
const AnyAttribute = "+5 to any Attribute"

// Attributes returns what a passive with AnyAttribute can give, in the order of the game.
var Attributes = sync.OnceValue(func() []Choice {
	var out []Choice
	for _, name := range []string{"Strength", "Dexterity", "Intelligence"} {
		icon := "Art/2DArt/SkillIcons/passives/plus" + strings.ToLower(name)
		out = append(out, Choice{Chinese(name), Option{Name: name, Icon: icon, Stats: []string{"+5 to " + name}}})
	}
	return out
})

// OffersAttribute tells whether the character chooses the attribute of a passive.
func OffersAttribute(i ID) bool {
	return i != None && slices.Equal(Raw(i).Stats, []string{AnyAttribute})
}

// Choose lets a passive give one of the Attributes, by its place.
func (t *Tree) Choose(i ID, k int) {
	if t.attribute == nil {
		t.attribute = map[ID]int{}
	}
	t.attribute[i], t.nodes[i] = k, t.nodes[i].as(Attributes()[k].Option)
}

// Attribute returns the place of the chosen attribute of a passive.
func (t *Tree) Attribute(i ID) (int, bool) {
	k, ok := t.attribute[i]
	return k, ok
}
