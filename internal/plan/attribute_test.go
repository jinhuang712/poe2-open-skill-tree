package plan

import (
	"slices"
	"strings"
	"testing"
)

func choose(t *testing.T, p *Plan, name string, most int, tags ...string) {
	t.Helper()
	if err := p.ChooseAttribute(name, tags, most); err != nil {
		t.Fatal(err)
	}
}

func wantCounts(t *testing.T, p *Plan, want string) {
	t.Helper()
	if got := solved(t, p).AttributeCounts(); got != want {
		t.Errorf("%s, not %s", got, want)
	}
}

func TestAnAttributeStaysOpenUntilThePlanChoosesIt(t *testing.T) {
	p := core(t)
	before := solved(t, p)
	points := len(before.attributePoints())
	if points < 5 {
		t.Fatalf("the plan has only %d points with any attribute", points)
	}
	if sums := before.Tree.Sums(before.Last()); !slices.ContainsFunc(sums, func(x string) bool { return strings.HasSuffix(x, "任意属性") }) {
		t.Error("no open attribute in the sums")
	}
	choose(t, p, "智慧", 2)
	choose(t, p, "Strength", 0)
	after := solved(t, p)
	if got := len(p.Attributes["智慧"])*100 + len(p.Attributes["力量"]); got != 200+points-2 {
		t.Errorf("the choices are %v", p.Attributes)
	}
	if !slices.Equal(after.Last().List(), before.Last().List()) {
		t.Error("a choice changes the route")
	}
	choose(t, p, Open, 0)
	if p.Attributes != nil {
		t.Errorf("%v stays", p.Attributes)
	}
}

func TestAChoiceNamesATakenPassive(t *testing.T) {
	p := core(t)
	tag := solved(t, p).attributePoints()[1].Tag()
	choose(t, p, "敏捷", 0, tag)
	choose(t, p, "智慧", 0, tag)
	if len(p.Attributes) != 1 || !slices.Equal(p.Attributes["智慧"], []string{tag}) {
		t.Errorf("the choices are %v", p.Attributes)
	}
	wantError(t, p.ChooseAttribute("智力", nil, 0), "可以选：力量、敏捷、智慧")
	wantError(t, p.ChooseAttribute("力量", []string{"#4"}, 0), "不能选属性")
	wantError(t, core(t).ChooseAttribute("力量", []string{"#1140"}, 0), "没有点")
	p.Attributes["力量"] = []string{tag}
	_, err := p.Solve()
	wantError(t, err, "两种属性")
}

func TestAChoiceForAnotherWayWaits(t *testing.T) {
	p := core(t)
	p.Attributes = map[string][]string{"力量": {"#1140"}}
	if strings.Contains(solved(t, p).AttributeCounts(), "力量 1 点") {
		t.Error("a passive counts that is not taken")
	}
	choose(t, p, "智慧", 1)
	if len(p.Attributes) != 1 {
		t.Errorf("%v holds a passive that is not taken", p.Attributes)
	}
	wantCounts(t, made(t, "暗影", "", 90), "力量 0 点，敏捷 0 点，智慧 0 点，任意 0 点")
}
