// Package plan makes plan files, changes them, and solves them. skills/poe2-tree/SKILL.md describes the fields of a plan.
package plan

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

const (
	questPoints = 24
	// Group is the heading of passives that a plan adds without another one.
	Group = "核心天赋"
)

// Plan is a plan file.
type Plan struct {
	Title      string              `json:"title,omitempty"`
	Class      string              `json:"class"`
	Prefer     string              `json:"prefer,omitempty"`
	Avoid      string              `json:"avoid,omitempty"`
	Highlight  []string            `json:"highlight,omitempty"`
	Ordered    *bool               `json:"ordered,omitempty"`
	Ascendancy *Inner              `json:"ascendancy,omitempty"`
	Attributes map[string][]string `json:"attributes,omitempty"` // tags of passives by the attribute that they give
	Stages     []Stage             `json:"stages"`
	Extra      jsontext.Value      `json:",embed"` // fields that this version does not know stay in the file
}

// Inner is what a plan takes of an ascendancy.
type Inner struct {
	Name    string            `json:"name"`
	Take    []string          `json:"take"`
	Choices map[string]string `json:"choices"`
}

// Stage is a part of a plan, such as the points up to a level.
type Stage struct {
	Name    string        `json:"name"`
	Budget  int           `json:"budget"`
	Sockets int           `json:"sockets,omitzero"`
	Groups  []PassiveList `json:"groups"`
}

// PassiveList is a list of passives under one heading.
type PassiveList struct {
	Name string   `json:"name"`
	Take []string `json:"take"`
}

// Solved is a plan with its tree and the points of each stage.
type Solved struct {
	*Plan
	Tree  *passives.Tree
	Parts []Part
}

// Part is a solved stage. Taken holds the points of the stages before it too, and the start.
type Part struct {
	Stage
	Taken *passives.Set
	Steps []Step
}

// Step is a wanted passive with its way and its heading.
type Step struct {
	passives.Step
	Group string
}

// Read returns the text of a file.
func Read(path string) (string, error) {
	body, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("没有文件 %s", path)
	}
	return string(body), err
}

// Load reads a plan file.
func Load(path string) (*Plan, error) {
	text, err := Read(path)
	if err != nil {
		return nil, err
	}
	var known map[string]jsontext.Value
	var broken *jsontext.SyntacticError
	switch err := json.Unmarshal([]byte(text), &known); {
	case errors.As(err, &broken):
		before := text[:broken.ByteOffset]
		return nil, fmt.Errorf("%s 不是加点文件：第 %d 行不合 JSON 的格式", path, strings.Count(before, "\n")+1)
	case err != nil:
		return nil, fmt.Errorf("%s 不是加点文件：缺少 class、stages。用 poe2-tree new 新建一个", path)
	}
	lost := slices.DeleteFunc([]string{"class", "stages"}, func(key string) bool { return known[key] != nil })
	if len(lost) > 0 {
		return nil, fmt.Errorf("%s 不是加点文件：缺少 %s。用 poe2-tree new 新建一个", path, strings.Join(lost, "、"))
	}
	p := &Plan{}
	if err := json.Unmarshal([]byte(text), p); err != nil {
		return nil, fmt.Errorf("%s 不是加点文件：%w", path, err)
	}
	return p, nil
}

var stringList = regexp.MustCompile(`\[\s*((?:"[^"]*",?\s*)+)\]`)

// Save writes a plan file, with each list of names on one line.
func (p *Plan) Save(path string) error {
	body, err := json.Marshal(p, jsontext.WithIndent("  "), json.Deterministic(true))
	if err != nil {
		return err
	}
	text := stringList.ReplaceAllStringFunc(string(body), func(list string) string {
		return "[" + regexp.MustCompile(`,\s*`).ReplaceAllString(strings.TrimSpace(list[1:len(list)-1]), ", ") + "]"
	})
	return os.WriteFile(path, []byte(text+"\n"), 0o644)
}

// Budget returns the passive points of a character at a level, with those from quests.
func Budget(level int) int { return level - 1 + questPoints }

// English returns the English name of a class or an ascendancy that is given in Chinese or English.
func English(name string, known []string) (string, error) {
	for _, k := range known {
		if strings.EqualFold(name, k) || strings.EqualFold(name, passives.Chinese(k)) {
			return k, nil
		}
	}
	names := make([]string, len(known))
	for i, k := range known {
		names[i] = passives.Chinese(k)
	}
	return "", fmt.Errorf("没有叫 %s 的；可以选：%s", name, strings.Join(names, "、"))
}

// ClassNamed returns a class by its Chinese or English name.
func ClassNamed(name string) (passives.Class, error) {
	names := make([]string, len(passives.Classes()))
	for i, c := range passives.Classes() {
		names[i] = c.Name
	}
	english, err := English(name, names)
	if err != nil {
		return passives.Class{}, err
	}
	return passives.Classes()[slices.Index(names, english)], nil
}

// New returns a plan without points, with one stage for each level.
func New(class, ascendancy, title string, levels []int) (*Plan, error) {
	owner, err := ClassNamed(class)
	if err != nil {
		return nil, err
	}
	p := &Plan{Title: passives.Chinese(owner.Name), Class: owner.Name, Stages: []Stage{}}
	if ascendancy != "" {
		var names []string
		for _, a := range owner.Ascendancies {
			names = append(names, a.Name)
		}
		english, err := English(ascendancy, names)
		if err != nil {
			return nil, err
		}
		p.Title = passives.Chinese(english)
		p.Ascendancy = &Inner{Name: english, Take: []string{}, Choices: map[string]string{}}
	}
	if title != "" {
		p.Title = title
	}
	for _, level := range levels {
		p.Stages = append(p.Stages, Stage{Name: fmt.Sprintf("%d 级", level), Budget: Budget(level), Groups: []PassiveList{}})
	}
	return p, nil
}

// Pattern returns a regular expression that ignores the case.
func Pattern(text string) (*regexp.Regexp, error) {
	if text == "" {
		return nil, nil
	}
	found, err := regexp.Compile("(?i)" + text)
	if err != nil {
		return nil, fmt.Errorf("%s 不是正则表达式：括号等符号前面加 \\，也不能用 (?!…)", text)
	}
	return found, nil
}

// Solve finds the points of every stage.
func (p *Plan) Solve() (*Solved, error) {
	tree, err := p.tree()
	if err != nil {
		return nil, err
	}
	s := &Solved{Plan: p, Tree: tree}
	taken := passives.NewSet()
	for _, stage := range p.Stages {
		part, err := s.solve(stage, taken)
		if err != nil {
			return nil, err
		}
		s.Parts, taken = append(s.Parts, part), part.Taken
	}
	return s, s.chooseAttributes() // after the routes, which do not depend on it
}

func (p *Plan) tree() (*passives.Tree, error) {
	var mine *passives.Ascendancy
	var err error
	if p.Ascendancy != nil {
		if mine, err = passives.NewAscendancy(p.Ascendancy.Name, p.Ascendancy.Take, p.Ascendancy.Choices); err != nil {
			return nil, err
		}
	}
	prefer, err := Pattern(p.Prefer)
	if err != nil {
		return nil, err
	}
	avoid, err := Pattern(p.Avoid)
	if err != nil {
		return nil, err
	}
	return passives.NewTree(p.Class, passives.Taste{Prefer: prefer, Avoid: avoid}, mine)
}

func (s *Solved) solve(stage Stage, before *passives.Set) (Part, error) {
	goals, groups := passives.NewSet(), make([]*passives.Set, len(stage.Groups))
	for k, group := range stage.Groups {
		found, err := s.Tree.LookupAll(group.Take)
		if err != nil {
			return Part{}, err
		}
		groups[k], goals = found, goals.Plus(found)
	}
	taken, err := s.Tree.Route(goals, before)
	if err != nil {
		return Part{}, err
	}
	for range stage.Sockets {
		if taken, _, err = s.Tree.Attach(taken, passives.NewSet(s.Tree.NearestSocket(taken)), nil); err != nil {
			return Part{}, err
		}
	}
	part := Part{Stage: stage, Taken: taken}
	err = s.order(&part, groups, before)
	return part, err
}

// order finds the order of play inside the points of a stage.
func (s *Solved) order(part *Part, groups []*passives.Set, before *passives.Set) error {
	done := before.Plus(passives.NewSet(s.Tree.Start))
	for k, group := range groups {
		all, steps, err := s.Tree.Attach(done, group, part.Taken)
		if err != nil {
			return err
		}
		done = all
		for _, step := range steps {
			part.Steps = append(part.Steps, Step{step, part.Groups[k].Name})
		}
	}
	return nil
}

// CheckAscendancy tells when the plan takes too many points of the ascendancy.
func (s *Solved) CheckAscendancy() error {
	if mine := s.Tree.Ascendancy; mine != nil && mine.Points() > passives.Limit {
		return fmt.Errorf("升华要 %d 点，只有 %d 点", mine.Points(), passives.Limit)
	}
	return nil
}

// Last returns the points of the last stage, with the start.
func (s *Solved) Last() *passives.Set {
	if len(s.Parts) == 0 {
		return passives.NewSet(s.Tree.Start)
	}
	return s.Parts[len(s.Parts)-1].Taken
}

// Used returns how many points a stage uses, as text.
func (s *Solved) Used(part Part) string {
	points, most := part.Taken.Len()-1, part.Budget+s.Tree.Bonus
	if points > most {
		return fmt.Sprintf("%d/%d 点，超出 %d 点", points, most, points-most)
	}
	return fmt.Sprintf("%d/%d 点", points, most)
}
