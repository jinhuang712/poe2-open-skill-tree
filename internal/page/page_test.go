package page

import (
	"encoding/json/v2"
	"errors"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/plan"
)

// sample returns a plan with three notables near the start and all that fits of the ascendancy.
func sample(t *testing.T, class, ascendancy string) *plan.Plan {
	t.Helper()
	p, err := plan.New(class, ascendancy, "", []int{100})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := passives.NewTree(class, passives.Taste{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	near := slices.DeleteFunc(tree.Reached(), func(i passives.ID) bool { return !tree.Major(i) })
	tree.Nearest(near)
	for _, i := range near[:3] {
		if err := p.Add([]string{i.Tag()}, "", plan.Group); err != nil {
			t.Fatal(err)
		}
	}
	whole, err := passives.NewAscendancy(ascendancy, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range whole.IDs {
		take := append(slices.Clone(p.Ascendancy.Take), i.Tag())
		if i == whole.Start || whole.Node(i).Variant != nil {
			continue
		}
		if a, err := passives.NewAscendancy(ascendancy, take, nil); err == nil && a.Points() <= passives.Limit {
			p.Ascendancy.Take = take
		}
	}
	return p
}

func pageOf(t *testing.T, p *plan.Plan) string {
	t.Helper()
	s, err := p.Solve()
	if err != nil {
		t.Fatal(err)
	}
	text, err := Of(s)
	if err != nil {
		t.Fatal(err)
	}
	return text
}

func TestAPlanOfEveryAscendancySurvivesItsPage(t *testing.T) {
	for _, c := range passives.Classes() {
		for _, a := range c.Ascendancies {
			p := sample(t, c.Name, a.Name)
			back, err := plan.FromPage(pageOf(t, p))
			if err != nil {
				t.Fatal(a.Name, err)
			}
			before, errBefore := p.Solve()
			after, errAfter := back.Solve()
			if errBefore != nil || errAfter != nil {
				t.Fatal(a.Name, errBefore, errAfter)
			}
			if !slices.Equal(before.Last().List(), after.Last().List()) || !slices.Equal(before.Tree.Ascendancy.Taken, after.Tree.Ascendancy.Taken) {
				t.Errorf("%s: the page gives another plan", a.Name)
			}
		}
	}
}

func TestAttributesSurviveAPage(t *testing.T) {
	for _, ascendancy := range []string{"", "Infiltrator"} {
		p, err := plan.New("Shadow", ascendancy, "", []int{90})
		if err != nil {
			t.Fatal(err)
		}
		if err := errors.Join(p.Add([]string{"手里剑"}, "", plan.Group), p.ChooseAttribute("智慧", nil, 2), p.ChooseAttribute("敏捷", nil, 1)); err != nil {
			t.Fatal(err)
		}
		back, err := plan.FromPage(pageOf(t, p))
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Attributes["智慧"]) != 2 || !maps.EqualFunc(back.Attributes, p.Attributes, slices.Equal) {
			t.Errorf("%v became %v", p.Attributes, back.Attributes)
		}
	}
}

func TestChoicesOfOneNameSurviveAPage(t *testing.T) {
	p, err := plan.New("暗影", "潜行者", "", []int{100})
	if err != nil {
		t.Fatal(err)
	}
	if err := p.Add([]string{"导电符文"}, "", plan.Group); err != nil {
		t.Fatal(err)
	}
	back, err := plan.FromPage(pageOf(t, p))
	if err != nil || back.Ascendancy.Choices["#15622"] != "导电符文" {
		t.Error(back, err)
	}
}

func TestAPlanWithoutAnOrderStaysSo(t *testing.T) {
	p := sample(t, "Shadow", "Infiltrator")
	p.Ordered = new(bool)
	back, err := plan.FromPage(pageOf(t, p))
	if err != nil || back.Ordered == nil || *back.Ordered {
		t.Error("the page gives an order", err)
	}
}

func TestEveryTextIsChinese(t *testing.T) {
	english := regexp.MustCompile("[A-Za-z]{3,}") // DPS and the like stay short
	l := whole()
	texts := slices.Clone(l.names.values)
	for _, lines := range l.effects.values {
		texts = append(texts, lines...)
	}
	for _, a := range l.Inner {
		for _, options := range a.Choices {
			for _, o := range options {
				texts = append(append(texts, o.Name), o.Lines...)
			}
		}
	}
	for _, text := range texts {
		if english.MatchString(text) {
			t.Errorf("%q is not Chinese", text)
		}
	}
}

func TestEveryCharacterHasAllItsPictures(t *testing.T) {
	places := func(name string) map[string]any {
		var out map[string]any
		if err := json.Unmarshal(atlas()[name], &out); err != nil {
			t.Fatal(name, err)
		}
		return out
	}
	l, shared, glow := whole(), places("tree"), places("glow")
	for _, pattern := range l.patterns.values {
		if glow[pattern] == nil {
			t.Errorf("no picture of the pattern %s", pattern)
		}
	}
	for name, a := range l.Inner {
		drawn, wanted := maps.Clone(shared), []string{}
		maps.Copy(drawn, places(name))
		for _, r := range slices.Concat(l.Nodes, a.Nodes) {
			if r[4] != nothing {
				wanted = append(wanted, l.icons.values[int(r[4])])
			}
			if r[5] != nothing {
				wanted = append(wanted, l.frames.values[int(r[5])][:]...)
			}
		}
		for _, picture := range wanted {
			if drawn[picture] == nil {
				t.Errorf("%s: no picture %s", name, picture)
			}
		}
	}
}

func TestAPatternShinesBehindTheNotables(t *testing.T) {
	const least = 250
	shining := 0
	for _, r := range whole().Nodes {
		if r[3] == notable && r[8] != nothing {
			shining++
		}
	}
	if shining < least {
		t.Errorf("only %d notables shine", shining)
	}
}

func TestAnOpenedStartChangesNoPassive(t *testing.T) {
	l, at := whole(), map[string]int{}
	for k, tree := range l.trees {
		at[tree.Class.Name] = k
	}
	for _, i := range l.ids {
		for _, other := range []string{"Warrior", "Sorceress"} {
			if _, own := passives.Raw(i).Options.Versions[other]; own && l.rows[at["Ranger"]][i] != l.rows[at[other]][i] {
				t.Errorf("%s has a version of %s", other, i.Tag())
			}
		}
	}
}

func TestAWebsiteHoldsEveryImageThatItNames(t *testing.T) {
	made := Site("https://example.com/tree")
	index := string(made["index.html"])
	named := map[string]bool{"index.html": true, "share.jpg": true}
	for _, found := range regexp.MustCompile(`art/[^"?]+`).FindAllString(index, -1) {
		name, err := url.PathUnescape(found)
		if err != nil || made[name] == nil {
			t.Errorf("no image %s", found)
		}
		named[name] = true
	}
	if len(named) != len(made) {
		t.Errorf("%d files, and %d with a name in the page", len(made), len(named))
	}
	addresses := regexp.MustCompile(`https?://[^"]+`).FindAllString(index, -1)
	slices.Sort(addresses)
	if got := slices.Compact(addresses); !slices.Equal(got, []string{"https://example.com/tree/", "https://example.com/tree/share.jpg"}) {
		t.Errorf("the page names %v", got)
	}
	if len(index)*10 > len(Planner()) {
		t.Error("the page holds the images")
	}
}

func TestPagesNameNoOtherSite(t *testing.T) {
	for _, text := range []string{Planner(), pageOf(t, sample(t, "Shadow", "Infiltrator"))} {
		if strings.Contains(text, "http://") || strings.Contains(text, "https://") {
			t.Error("a page names a site")
		}
	}
}
