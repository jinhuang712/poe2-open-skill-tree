package plan

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

// Draft is a plan as a page saves it: every point in the order of play.
type Draft struct {
	Title      string         `json:"title"`
	Class      string         `json:"class"`
	Ascendancy string         `json:"ascendancyName"`
	Ordered    bool           `json:"ordered"`
	Stages     []DraftStage   `json:"stages"`
	Points     []DraftPoint   `json:"points"`
	Inner      []int          `json:"ascendancy"`
	Choices    map[string]int `json:"choices"` // the place of the option, by the number of the passive
}

// DraftStage ends after so many points.
type DraftStage struct {
	Name   string `json:"name"`
	Budget int    `json:"budget"`
	End    int    `json:"end"`
}

// Marks of a point.
const (
	Wanted = 1
	Core   = 2
)

// DraftPoint is a point with its heading and its marks. A page saves the three as a list.
type DraftPoint struct {
	Number int
	Group  string
	Mark   int
}

// MarshalJSON writes the point as a list.
func (p DraftPoint) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{p.Number, p.Group, p.Mark})
}

// UnmarshalJSON reads the list.
func (p *DraftPoint) UnmarshalJSON(body []byte) error {
	var parts []jsontext.Value
	if err := json.Unmarshal(body, &parts); err != nil {
		return err
	}
	if len(parts) != 3 {
		return errors.New("a point has three parts")
	}
	return errors.Join(json.Unmarshal(parts[0], &p.Number), json.Unmarshal(parts[1], &p.Group), json.Unmarshal(parts[2], &p.Mark))
}

// Draft returns the plan in the way that a page saves it.
func (s *Solved) Draft() (*Draft, error) {
	core, err := s.Tree.LookupAll(s.Highlight)
	if err != nil {
		return nil, err
	}
	d := &Draft{Title: s.Title, Class: s.Class, Ordered: s.Ordered == nil || *s.Ordered, Stages: []DraftStage{}, Points: []DraftPoint{}, Inner: []int{}, Choices: map[string]int{}}
	if d.Title == "" {
		d.Title = "天赋树"
	}
	for _, part := range s.Parts {
		d.Stages = append(d.Stages, DraftStage{part.Name, part.Budget, part.Taken.Len() - 1})
		for _, step := range part.Steps {
			for _, i := range step.Path {
				d.Points = append(d.Points, DraftPoint{i.Number(), step.Group, markOf(i, step.Goal, core)})
			}
		}
	}
	d.addAttributes(s)
	if s.Tree.Ascendancy != nil {
		d.addInner(s.Tree.Ascendancy)
	}
	return d, nil
}

func markOf(i, goal passives.ID, core *passives.Set) int {
	mark := 0
	if i == goal {
		mark |= Wanted
	}
	if core.Has(i) {
		mark |= Core
	}
	return mark
}

func (d *Draft) addAttributes(s *Solved) {
	for _, i := range s.attributePoints() {
		if k, ok := s.Tree.Attribute(i); ok {
			d.Choices[strconv.Itoa(i.Number())] = k
		}
	}
}

func (d *Draft) addInner(mine *passives.Ascendancy) {
	d.Ascendancy = mine.Name
	for _, i := range mine.Taken {
		d.Inner = append(d.Inner, i.Number())
		if k, ok := mine.Chosen(i); ok {
			d.Choices[strconv.Itoa(i.Number())] = k
		}
	}
}

var saved = regexp.MustCompile(`(?s)<script type="application/json" id="plan">(.*?)</script>`)

// FromPage returns the plan inside a page, also after changes in the browser.
func FromPage(text string) (*Plan, error) {
	found := saved.FindStringSubmatch(text)
	if found == nil {
		return nil, errors.New("这个文件里没有加点；只能读取本工具导出的网页")
	}
	var d Draft
	if err := json.Unmarshal([]byte(found[1]), &d); err != nil {
		return nil, fmt.Errorf("网页里的加点已经损坏：%w", err)
	}
	return d.Plan()
}

// Plan returns the plan file of a draft.
func (d *Draft) Plan() (*Plan, error) {
	p, err := New(d.Class, d.Ascendancy, d.Title, nil)
	if err != nil {
		return nil, err
	}
	if d.Ascendancy != "" {
		if err := d.fillInner(p.Ascendancy); err != nil {
			return nil, err
		}
	}
	if err := d.fillAttributes(p); err != nil {
		return nil, err
	}
	for _, s := range d.Stages {
		p.Stages = append(p.Stages, Stage{Name: s.Name, Budget: s.Budget})
	}
	if !d.Ordered {
		p.Ordered = new(bool)
	}
	return p, d.fill(p)
}

func (d *Draft) fillInner(inner *Inner) error {
	mine, err := passives.NewAscendancy(inner.Name, nil, nil)
	if err != nil {
		return err
	}
	for _, number := range d.Inner {
		inner.Take = append(inner.Take, "#"+strconv.Itoa(number))
	}
	for number, k := range d.Choices {
		i := passives.ByTag(number)
		if passives.OffersAttribute(i) {
			continue
		}
		if i == passives.None || k < 0 || k >= len(mine.Options(i)) {
			return fmt.Errorf("网页里的加点已经损坏：#%s 没有第 %d 个选项", number, k+1)
		}
		inner.Choices[i.Tag()] = mine.Options(i)[k].Label
	}
	return nil
}

// fillAttributes puts the chosen attributes into the plan, in the order of play.
func (d *Draft) fillAttributes(p *Plan) error {
	for _, point := range d.Points {
		i := passives.ByNumber(point.Number)
		k, ok := d.Choices[strconv.Itoa(point.Number)]
		if !ok || !passives.OffersAttribute(i) {
			continue
		}
		if k < 0 || k >= len(passives.Attributes()) {
			return fmt.Errorf("网页里的加点已经损坏：#%d 没有第 %d 种属性", point.Number, k+1)
		}
		p.setAttribute(k, i)
	}
	return nil
}

// fill puts the points into the stages: first only the wanted passives, and all points when the way to them differs.
func (d *Draft) fill(p *Plan) error {
	empty, err := p.Solve()
	if err != nil {
		return err
	}
	all, err := d.points(empty.Tree)
	if err != nil {
		return err
	}
	for _, least := range []int{Wanted, 0} {
		d.put(p, empty, least)
		s, err := p.Solve()
		if err != nil {
			return err
		}
		if slices.Equal(s.Last().List(), all.List()) {
			break
		}
	}
	for _, point := range d.Points {
		if point.Mark&Core != 0 {
			p.Highlight = append(p.Highlight, empty.Named(passives.ByNumber(point.Number)))
		}
	}
	return nil
}

// points returns all points with the start.
func (d *Draft) points(t *passives.Tree) (*passives.Set, error) {
	all := passives.NewSet(t.Start)
	for _, point := range d.Points {
		i := passives.ByNumber(point.Number)
		if i == passives.None || t.Distance[i] < 0 {
			return nil, fmt.Errorf("这棵树上没有 #%d", point.Number)
		}
		all.Add(i)
	}
	return all, nil
}

func (d *Draft) put(p *Plan, s *Solved, least int) {
	for k := range p.Stages {
		p.Stages[k].Groups = []PassiveList{}
	}
	for at, point := range d.Points {
		k := slices.IndexFunc(d.Stages, func(s DraftStage) bool { return at < s.End })
		if point.Mark < least || k < 0 {
			continue
		}
		group := point.Group
		if group == "" {
			group = Group
		}
		p.Stages[k].add(group, s.Named(passives.ByNumber(point.Number)))
	}
}
