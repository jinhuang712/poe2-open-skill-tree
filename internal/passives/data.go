// Package passives holds the passive tree, the ascendancies, and the routes on them.
package passives

import (
	"cmp"
	"encoding/json/v2"
	"slices"
	"strconv"
	"sync"

	assets "github.com/jinhuang712/poe2-open-skill-tree"
)

// ID stands for a passive in this program. IDs follow the numbers of the game in the order of their text, 10 before 9,
// because routes break ties in this order, and another order would change the routes of existing plans.
type ID int32

// None is the ID of no passive.
const None ID = -1

// Node is a passive as data/tree.json describes it.
type Node struct {
	Number         int      `json:"-"`
	Name           string   `json:"name"`
	Icon           string   `json:"icon"`
	Stats          []string `json:"stats"`
	X              float64  `json:"x"`
	Y              float64  `json:"y"`
	Links          []Link   `json:"connections"`
	Ascendancy     string   `json:"ascendancyName"`
	Overlay        *Overlay `json:"nodeOverlay"`
	Pattern        string   `json:"activeEffectImage"`
	Options        Options  `json:"options"`
	Art            string   `json:"connectionArt"`
	Unlock         *Unlock  `json:"unlockConstraint"`
	Variant        *Variant `json:"variantRequirement"`
	Starts         []string `json:"classesStart"`
	Notable        bool     `json:"isNotable"`
	Keystone       bool     `json:"isKeystone"`
	Socket         bool     `json:"isJewelSocket"`
	Free           bool     `json:"isFreeAllocate"`
	Chooser        bool     `json:"isMultipleChoice"`
	Choice         bool     `json:"isMultipleChoiceOption"`
	AscendancyRoot bool     `json:"isAscendancyStart"`
	HideLinks      bool     `json:"isHideConnection"`
	OnlyImage      bool     `json:"isOnlyImage"`
}

// Link joins a passive to another one, in a straight line or in a curve around a point.
type Link struct {
	Number int       `json:"id"`
	Middle []float64 `json:"middle"`
	To     ID        `json:"-"`
}

// Overlay names the three frames of a passive.
type Overlay struct {
	Dark string `json:"unalloc"`
	Next string `json:"path"`
	Lit  string `json:"alloc"`
}

// Unlock names the points of an ascendancy that make a passive appear.
type Unlock struct {
	Nodes []int `json:"nodes"`
}

// Variant names the choice at another passive that makes this one appear.
type Variant struct {
	Node   int `json:"nodeId"`
	Effect int `json:"effectId"`
}

// Option is a choice that a passive offers, or its version for one class or ascendancy.
type Option struct {
	Effect     int      `json:"effectId"`
	Name       string   `json:"name"`
	Icon       string   `json:"icon"`
	Stats      []string `json:"stats"`
	Ascendancy string   `json:"ascendancyName"`
	Overlay    *Overlay `json:"nodeOverlay"`
}

// Options holds the choices of a passive or its versions by owner. The data uses one field for both.
type Options struct {
	Choices  []Option
	Versions map[string]Option
}

// UnmarshalJSON tells choices from versions by the kind of the value.
func (o *Options) UnmarshalJSON(body []byte) error {
	if body[0] == '[' {
		return json.Unmarshal(body, &o.Choices)
	}
	return json.Unmarshal(body, &o.Versions)
}

// Class is a class with its ascendancies.
type Class struct {
	Name         string  `json:"name"`
	Number       int     `json:"integerId"`
	Ascendancies []Place `json:"ascendancies"`
}

// Place tells where the tree shows an ascendancy.
type Place struct {
	Name string  `json:"name"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
}

type world struct {
	nodes    []Node // by ID
	byNumber map[int]ID
	order    []ID // by number
	classes  []Class
}

var data = sync.OnceValue(func() *world {
	var file struct {
		Classes []Class      `json:"classes"`
		Nodes   map[int]Node `json:"nodes"`
	}
	must(json.Unmarshal(assets.Read("data/tree.json"), &file))
	w := &world{classes: file.Classes, byNumber: map[int]ID{}}
	for number, n := range file.Nodes {
		n.Number = number
		w.nodes = append(w.nodes, n)
	}
	slices.SortFunc(w.nodes, func(a, b Node) int { return cmp.Compare(strconv.Itoa(a.Number), strconv.Itoa(b.Number)) })
	for i, n := range w.nodes {
		w.byNumber[n.Number] = ID(i)
		w.order = append(w.order, ID(i))
	}
	slices.SortFunc(w.order, func(a, b ID) int { return w.nodes[a].Number - w.nodes[b].Number })
	for _, n := range w.nodes {
		for k := range n.Links {
			n.Links[k].To = ByNumberIn(w.byNumber, n.Links[k].Number)
		}
	}
	return w
})

// must stops the program, because its own files are broken.
func must(err error) {
	if err != nil {
		panic(err)
	}
}

// ByNumberIn returns the ID of a number, or None.
func ByNumberIn(known map[int]ID, number int) ID {
	if i, ok := known[number]; ok {
		return i
	}
	return None
}

// ByNumber returns the passive with a number of the game, or None.
func ByNumber(number int) ID { return ByNumberIn(data().byNumber, number) }

// ByTag returns the passive of a text such as "#31288", or None.
func ByTag(tag string) ID {
	if number, err := strconv.Atoi(trimTag(tag)); err == nil {
		return ByNumber(number)
	}
	return None
}

func trimTag(tag string) string {
	if tag != "" && tag[0] == '#' {
		return tag[1:]
	}
	return tag
}

// Number returns the number of a passive in the game.
func (i ID) Number() int { return data().nodes[i].Number }

// Tag returns the text that names one passive for certain.
func (i ID) Tag() string { return "#" + strconv.Itoa(i.Number()) }

// ByNumbers sorts passives by their numbers in the game.
func ByNumbers(a, b ID) int { return a.Number() - b.Number() }

// Classes returns every class.
func Classes() []Class { return data().classes }

// All returns every passive of the data in the order of the numbers.
func All() []ID { return data().order }

// Raw returns a passive without the version of any class.
func Raw(i ID) Node { return data().nodes[i] }

// as returns the version of a passive that belongs to a class or an ascendancy.
func (n Node) as(o Option) Node {
	if o.Name != "" { // some versions change only the frame
		n.Name, n.Icon, n.Stats = o.Name, o.Icon, o.Stats
	}
	if o.Ascendancy != "" {
		n.Ascendancy = o.Ascendancy
	}
	if o.Overlay != nil {
		n.Overlay = o.Overlay
	}
	return n
}
