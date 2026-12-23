// Package page writes plans as HTML pages that work offline and look like the passive tree of the game.
package page

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"math"
	"slices"
	"strconv"
	"sync"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

// Kinds of a passive, by their place in the list that a page holds.
const (
	small = iota
	notable
	keystone
	socket
	start
	innerSmall
	innerNotable
	innerStart
)

var kinds = []string{"small", "notable", "keystone", "socket", "start", "ascendancySmall", "ascendancyNotable", "ascendancyStart"}

// column holds values that many passives share, so that the page holds each value once.
type column[T any] struct {
	values []T
	place  map[string]int
}

// add returns the place of a value.
func (c *column[T]) add(value T) int {
	key := string(encoded(value))
	if k, ok := c.place[key]; ok {
		return k
	}
	if c.place == nil {
		c.place = map[string]int{}
	}
	c.place[key] = len(c.values)
	c.values = append(c.values, value)
	return c.place[key]
}

const nothing = -1 // the place of a missing value

// addText returns the place of a text, or nothing for an empty one.
func addText(c *column[string], text string) int {
	if text == "" {
		return nothing
	}
	return c.add(text)
}

type columns struct {
	names, icons, patterns column[string]
	effects                column[[]string]
	frames                 column[[3]string]
}

type (
	// row is a passive: its number, x, y, its kind, and the places of its icon, frame, name, effects and pattern.
	row [9]float64
	// line is a connection: two numbers, the name of its art, and for a curve its middle, its radius and two angles.
	line []any
	// Entries is a JSON object that keeps its order, because the planner shows the classes in this order.
	Entries []Entry
	// Entry is a member of an object.
	Entry struct {
		Key   string
		Value any
	}
)

// MarshalJSONTo writes the object.
func (e Entries) MarshalJSONTo(out *jsontext.Encoder) error {
	if err := out.WriteToken(jsontext.BeginObject); err != nil {
		return err
	}
	for _, x := range e {
		if err := out.WriteToken(jsontext.String(x.Key)); err != nil {
			return err
		}
		if err := json.MarshalEncode(out, x.Value); err != nil {
			return err
		}
	}
	return out.WriteToken(jsontext.EndObject)
}

// classPart is what only one class has.
type classPart struct {
	Title        string   `json:"title"`
	Number       int      `json:"id"`
	Start        int      `json:"start"`
	Nodes        []row    `json:"nodes"`
	Ascendancies []string `json:"ascendancies"`
}

// innerPart is what an ascendancy adds to the tree of its class.
type innerPart struct {
	Title   string              `json:"title"`
	Number  int                 `json:"id"`
	Limit   int                 `json:"limit"`
	Start   *int                `json:"start"`
	Nodes   []row               `json:"nodes"`
	Lines   []line              `json:"lines"`
	Free    []int               `json:"free"`
	Choices map[string][]choice `json:"choices"`
	Needs   map[string][]int    `json:"needs"`
	When    map[string][2]int   `json:"when"`
	Either  [][]int             `json:"either"`
	Opens   map[string][]gift   `json:"opens"`
	Gates   map[string][]int    `json:"gates"`
}

type choice struct {
	Name  string   `json:"name"`
	Lines []string `json:"lines"`
	Icon  int      `json:"icon"`
}

// attributePart tells what the passives with one entry of the effects can give instead.
type attributePart struct {
	Effects int      `json:"effects"`
	Choices []choice `json:"choices"`
}

type gift struct {
	Bonus int `json:"bonus,omitzero"`
	Start int `json:"start,omitzero"`
}

// library holds the trees of all characters. They share most of the tree, so each part stands here once.
type library struct {
	columns
	trees   []*passives.Tree
	ids     []passives.ID // of the main tree, by number
	rows    []map[passives.ID]row
	common  map[passives.ID]bool // passives that are the same for every class
	Nodes   []row
	Lines   []line
	Glows   [][3]int
	Classes map[string]classPart
	Inner   map[string]innerPart
	Offer   attributePart
}

var whole = sync.OnceValue(func() *library {
	l := &library{Classes: map[string]classPart{}, Inner: map[string]innerPart{}, common: map[passives.ID]bool{}, Nodes: []row{}}
	among := passives.NewSet()
	for _, c := range passives.Classes() {
		t, err := passives.NewTree(c.Name, passives.Taste{}, nil)
		if err != nil {
			panic(err) // the names come from the same data
		}
		l.trees = append(l.trees, t)
		among.Add(t.Start)
	}
	among = among.Plus(passives.NewSet(l.trees[0].Reached()...))
	l.ids = slices.SortedFunc(slices.Values(among.List()), passives.ByNumbers)
	l.addRows()
	for k, t := range l.trees {
		for place := range t.Class.Ascendancies {
			l.Inner[t.Class.Ascendancies[place].Name] = l.inner(l.trees[k], place)
		}
	}
	first := l.trees[0]
	l.Lines, l.Glows = connect(first.Node, l.ids, among, origin), l.glows()
	for k, t := range l.trees {
		l.Classes[t.Class.Name] = l.owner(t, l.rows[k])
	}
	l.Offer = attributePart{l.effects.add(passives.Effects([]string{passives.AnyAttribute})), l.choices(passives.Attributes())}
	return l
})

func (l *library) choices(list []passives.Choice) []choice {
	var out []choice
	for _, c := range list {
		out = append(out, choice{c.Label, passives.Effects(c.Stats), addText(&l.icons, c.Icon)})
	}
	return out
}

// addRows writes the main tree of each class, and finds the passives that are the same for all.
func (l *library) addRows() {
	for _, t := range l.trees {
		rows := map[passives.ID]row{}
		for _, i := range l.ids {
			rows[i] = l.row(i, kindOf(t, i), t.Node(i), t.Name(i), origin)
		}
		l.rows = append(l.rows, rows)
	}
	for _, i := range l.ids {
		if !slices.ContainsFunc(l.rows, func(r map[passives.ID]row) bool { return r[i] != l.rows[0][i] }) {
			l.common[i], l.Nodes = true, append(l.Nodes, l.rows[0][i])
		}
	}
}

func kindOf(t *passives.Tree, i passives.ID) int {
	switch n := t.Node(i); {
	case len(n.Starts) > 0:
		return start
	case n.Socket:
		return socket
	case n.Keystone:
		return keystone
	case n.Notable:
		return notable
	}
	return small
}

type spot struct{ x, y float64 }

var origin spot

// row returns the columns of a passive. The middle moves an ascendancy to the middle of the tree, where the game shows it.
func (l *library) row(i passives.ID, kind int, n passives.Node, name string, middle spot) row {
	icon := n.Icon
	switch kind {
	case socket:
		name, icon = "珠宝插槽", ""
	case start:
		name, icon = "", ""
	case innerStart:
		icon = ""
	}
	at := passives.Raw(i)
	out := row{float64(n.Number), rounded(at.X-middle.x, 1), rounded(at.Y-middle.y, 1), float64(kind)}
	out[4] = float64(addText(&l.icons, icon))
	out[5] = nothing
	if o := n.Overlay; o != nil {
		out[5] = float64(l.frames.add([3]string{o.Dark, o.Next, o.Lit}))
	}
	out[6] = float64(l.names.add(name))
	out[7] = float64(l.effects.add(passives.Effects(n.Stats)))
	out[8] = float64(addText(&l.patterns, n.Pattern))
	return out
}

// rounded rounds the decimal value that the number stands for, and a half to the even digit.
func rounded(x float64, digits int) float64 {
	out, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', digits, 64), 64)
	return out + 0 // turns -0 into 0
}

func (l *library) owner(t *passives.Tree, rows map[passives.ID]row) classPart {
	out := classPart{Title: passives.Chinese(t.Class.Name), Number: t.Class.Number, Start: t.Start.Number(), Nodes: []row{}, Ascendancies: []string{}}
	for _, i := range l.ids {
		if !l.common[i] {
			out.Nodes = append(out.Nodes, rows[i])
		}
	}
	for _, a := range t.Class.Ascendancies {
		out.Ascendancies = append(out.Ascendancies, a.Name)
	}
	return out
}

// connect returns the connections among some passives that touch a fresh one.
func connect(node func(passives.ID) passives.Node, ids []passives.ID, fresh *passives.Set, middle spot) []line {
	lines, among, done := []line{}, passives.NewSet(ids...), map[[2]passives.ID]bool{}
	for _, i := range ids {
		for _, link := range passives.Raw(i).Links {
			j := link.To
			if j == passives.None || j == i || !among.Has(j) || done[pair(i, j)] || !fresh.Has(i) && !fresh.Has(j) {
				continue
			}
			done[pair(i, j)] = true
			l := line{i.Number(), j.Number(), lineArt(node(i), node(j))}
			if len(link.Middle) == 2 {
				l = append(l, bow(i, j, spot{link.Middle[0], link.Middle[1]}, middle)...)
			}
			lines = append(lines, l)
		}
	}
	return lines
}

func pair(i, j passives.ID) [2]passives.ID { return [2]passives.ID{min(i, j), max(i, j)} }

func lineArt(a, b passives.Node) string {
	switch {
	case a.HideLinks || b.HideLinks:
		return ""
	case a.Art != "":
		return a.Art
	case b.Art != "":
		return b.Art
	case a.Ascendancy != "":
		return "CharacterAscendancy"
	}
	return "Character"
}

// bow returns the curve that joins two passives around a point: its middle, its radius and its two angles.
func bow(i, j passives.ID, around, middle spot) []any {
	const place, turn = 1, 4 // digits
	a, b := passives.Raw(i), passives.Raw(j)
	from, to := math.Atan2(a.Y-around.y, a.X-around.x), math.Atan2(b.Y-around.y, b.X-around.x)
	from, to = min(from, to), max(from, to)
	if to-from >= math.Pi {
		from, to = to, from
	}
	radius := (math.Hypot(a.X-around.x, a.Y-around.y) + math.Hypot(b.X-around.x, b.Y-around.y)) / 2
	return []any{rounded(rounded(around.x, place)-middle.x, place), rounded(rounded(around.y, place)-middle.y, place), rounded(radius, place), rounded(from, turn), rounded(to, turn)}
}

// glows returns the place and the pattern behind each group of passives.
func (l *library) glows() [][3]int {
	out := [][3]int{}
	for _, i := range passives.All() {
		if n := l.trees[0].Node(i); n.OnlyImage && n.Pattern != "" && n.Unlock == nil {
			out = append(out, [3]int{int(math.RoundToEven(n.X)), int(math.RoundToEven(n.Y)), l.patterns.add(n.Pattern)})
		}
	}
	return out
}

func encoded(value any) []byte {
	body, err := json.Marshal(value, json.Deterministic(true))
	if err != nil {
		panic(err) // every value comes from this program
	}
	return body
}
