package plan

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

func made(t *testing.T, class, ascendancy string, levels ...int) *Plan {
	t.Helper()
	p, err := New(class, ascendancy, "", levels)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func add(t *testing.T, p *Plan, names ...string) {
	t.Helper()
	if err := p.Add(names, "", Group); err != nil {
		t.Fatal(err)
	}
}

func solved(t *testing.T, p *Plan) *Solved {
	t.Helper()
	s, err := p.Solve()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// core returns a plan with two core passives.
func core(t *testing.T) *Plan {
	t.Helper()
	p := made(t, "暗影", "潜行者", 80, 90)
	add(t, p, "持久苦痛", "手里剑")
	return p
}

func wantError(t *testing.T, err error, pattern string) {
	t.Helper()
	if err == nil || !regexp.MustCompile("(?s)"+pattern).MatchString(err.Error()) {
		t.Errorf("the error is %v, not %s", err, pattern)
	}
}

func TestAStageHasThePointsOfItsLevel(t *testing.T) {
	for k, want := range []int{103, 113} {
		if got := core(t).Stages[k].Budget; got != want {
			t.Errorf("%d points, not %d", got, want)
		}
	}
}

func TestTheWayFollowsAndLeavesWithThePassive(t *testing.T) {
	p := core(t)
	both := solved(t, p).Last()
	if err := p.Remove([]string{"手里剑"}); err != nil {
		t.Fatal(err)
	}
	if one := solved(t, p).Last(); one.Len() >= both.Len() {
		t.Errorf("%d points stay", one.Len())
	}
	add(t, p, "手里剑")
	if again := solved(t, p).Last(); !slices.Equal(again.List(), both.List()) {
		t.Error("the passive came back with another way")
	}
}

func TestAChoiceBringsItsPassive(t *testing.T) {
	p := core(t)
	add(t, p, "伊泽洛的原型", "专家规划")
	mine := solved(t, p).Tree.Ascendancy
	i, _ := mine.Find("惊天劫案")
	if !slices.Contains(mine.Taken, i) || mine.ChosenLabel(i) != "伊泽洛的原型" {
		t.Errorf("the choice is %q", mine.ChosenLabel(i))
	}
}

func TestWrongRequestsStopWithAReason(t *testing.T) {
	p := core(t)
	for _, name := range []string{"没有这个", "#1"} {
		wantError(t, p.Add([]string{name}, "", Group), "没有叫")
	}
	wantError(t, p.Add([]string{"手里剑"}, "70 级", Group), "现有：80 级、90 级")
	s := solved(t, p)
	onTheWay := s.Parts[1].Taken.Minus(passives.NewSet(s.Tree.Start)).List()[0]
	if s.Tree.Major(onTheWay) {
		t.Fatal("the test needs a small passive")
	}
	wantError(t, p.Remove([]string{onTheWay.Tag()}), "在通往其他天赋的路上")
}

func TestANameThatSeveralPassivesShareNeedsANumber(t *testing.T) {
	p := made(t, "游侠", "锐眼", 100)
	wantError(t, p.Add([]string{"穿刺强度"}, "", Group), "有 5 个天赋叫 穿刺强度.*#31288")
	wantError(t, p.Add([]string{"投射物伤害"}, "", Group), "投射物伤害.*升华：")
	if len(p.Ascendancy.Take) > 0 {
		t.Error("the plan took one of them")
	}
}

func TestAMissingChoiceIsTold(t *testing.T) {
	p := core(t)
	add(t, p, "惊天劫案")
	if missing := strings.Join(solved(t, p).OpenChoices(), ""); !strings.Contains(missing, "伊泽洛的原型") {
		t.Errorf("the message is %q", missing)
	}
	add(t, p, "伊泽洛的原型")
	if missing := strings.Join(solved(t, p).OpenChoices(), ""); strings.Contains(missing, "伊泽洛的原型") {
		t.Errorf("the message is still %q", missing)
	}
}

func TestAComparisonNamesTheChoice(t *testing.T) {
	p := core(t)
	before := solved(t, p).Tree.Ascendancy
	add(t, p, "伊泽洛的原型")
	if lines := strings.Join(passives.InnerDifference(before, solved(t, p).Tree.Ascendancy), "\n"); !strings.Contains(lines, "惊天劫案，选伊泽洛的原型") {
		t.Error(lines)
	}
}

func TestASecondStartCostsNoPoint(t *testing.T) {
	sorceress, err := passives.NewTree("Sorceress", passives.Taste{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var major []passives.ID
	for _, i := range sorceress.Reached() {
		if sorceress.Major(i) {
			major = append(major, i)
		}
	}
	sorceress.Nearest(major)
	p := made(t, "游侠", "追猎者", 100)
	add(t, p, "魔巫道途")
	add(t, p, major[0].Tag())
	s := solved(t, p)
	if s.Last().Len()-1 != sorceress.Distance[major[0]] || s.Tree.Bonus < 4 {
		t.Errorf("%d points, and %d more to spend", s.Last().Len()-1, s.Tree.Bonus)
	}
}

func TestATasteAvoidsWhatThePlanCannotUse(t *testing.T) {
	p := core(t)
	p.Prefer, p.Avoid = "Damage", "Spell"
	s := solved(t, p)
	if s.Last().Len() != solved(t, core(t)).Last().Len() {
		t.Error("a taste changes the length of the route")
	}
	p.Prefer = "(?!x)"
	_, err := p.Solve()
	wantError(t, err, "不是正则表达式")
}

func TestWrongFilesStopWithAReason(t *testing.T) {
	place := filepath.Join(t.TempDir(), "my.json")
	_, err := Load(place)
	wantError(t, err, "没有文件")
	for text, reason := range map[string]string{"{\n": "第 2 行不合 JSON", "{}": "缺少 class、stages", "[]": "缺少", `{"class": 1, "stages": []}`: "不是加点文件"} {
		if err := os.WriteFile(place, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		_, err := Load(place)
		wantError(t, err, reason)
	}
	_, err = FromPage("<html>")
	wantError(t, err, "没有加点")
}

func TestAFileKeepsFieldsThatThisVersionDoesNotKnow(t *testing.T) {
	place := filepath.Join(t.TempDir(), "my.json")
	if err := os.WriteFile(place, []byte(`{"class": "Shadow", "note": "我的备注", "stages": [{"name": "一", "budget": 9, "groups": []}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	p, err := Load(place)
	if err != nil {
		t.Fatal(err)
	}
	add(t, p, "#10364", "#42857")
	if err := p.Save(place); err != nil {
		t.Fatal(err)
	}
	if text, _ := Read(place); !strings.Contains(text, "我的备注") || !strings.Contains(text, `"take": ["#10364", "#42857"]`) {
		t.Error(text)
	}
}
