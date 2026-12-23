package passives

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func tree(t *testing.T, class string, a *Ascendancy) *Tree {
	t.Helper()
	found, err := NewTree(class, Taste{}, a)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func inner(t *testing.T, name string, take ...string) *Ascendancy {
	t.Helper()
	a, err := NewAscendancy(name, take, nil)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func goals(t *testing.T, in *Tree, names ...string) *Set {
	t.Helper()
	found, err := in.LookupAll(names)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func route(t *testing.T, in *Tree, names ...string) *Set {
	t.Helper()
	taken, err := in.Route(goals(t, in, names...), NewSet())
	if err != nil {
		t.Fatal(err)
	}
	return taken
}

func TestNamesWorkInBothLanguages(t *testing.T) {
	shadow := tree(t, "Shadow", nil)
	for chinese, english := range map[string]string{"手里剑": "Shuriken", "坏死切除": "Necrosectomy"} {
		if i := shadow.Find(chinese); i == None || i != shadow.Find(english) {
			t.Errorf("%s and %s are two passives", chinese, english)
		}
	}
}

func TestAPassiveKeepsTheNameThatTheGameGivesToItAlone(t *testing.T) {
	shadow, names := tree(t, "Shadow", nil), map[string]bool{}
	for _, i := range All() {
		if shadow.Node(i).Name == "Mana Regeneration" {
			names[shadow.Name(i)] = true
		}
	}
	if label := shadow.Label(ByTag("#10159")); label != "#10159 魔力再生" || len(names) != 2 || !names["魔力回复"] {
		t.Errorf("%s, and all names: %v", label, names)
	}
}

func TestAClassSeesItsOwnVersionOfASharedPassive(t *testing.T) {
	for class, effect := range map[string]string{"Shadow": "Extracted Impale", "Monk": "Lightning"} {
		in := tree(t, class, nil)
		weak := tree(t, "Shadow", nil).Find("薄弱之处")
		if stats := strings.Join(in.Node(weak).Stats, " "); !strings.Contains(stats, effect) {
			t.Errorf("%s sees %s", class, stats)
		}
	}
}

func TestARouteToOnePassiveIsTheShortestWay(t *testing.T) {
	shadow := tree(t, "Shadow", nil)
	if taken := route(t, shadow, "持久苦痛"); taken.Len()-1 != shadow.Distance[shadow.Find("持久苦痛")] {
		t.Errorf("%d points", taken.Len()-1)
	}
}

func TestARouteMatchesTheExactSolution(t *testing.T) {
	shadow, names := tree(t, "Shadow", nil), []string{"持久苦痛", "手里剑", "坏死切除", "折磨快感"}
	taken := route(t, shadow, names...)
	const exact = 38 // points, from a Dreyfus-Wagner solver on the tree of 1.0
	if taken.Len()-1 != exact || goals(t, shadow, names...).Minus(taken).Len() > 0 || !shadow.Connected(taken) {
		t.Errorf("%d points", taken.Len()-1)
	}
}

func TestTheRandomNumbersAreThoseOfTheFirstVersion(t *testing.T) {
	r := newRandom()
	var words []uint32
	for range 700 {
		words = append(words, r.word())
	}
	// random.Random(1).getrandbits(32) in Python
	if want := []uint32{577090037, 2444712010, 3639700191}; !slices.Equal(words[:3], want) || words[699] != 3348972608 {
		t.Errorf("%v … %d", words[:3], words[699])
	}
}

func TestSmallPassivesBesideARouteCostOnePoint(t *testing.T) {
	shadow := tree(t, "Shadow", nil)
	taken := route(t, shadow, "持久苦痛")
	beside := shadow.Beside(taken, regexp.MustCompile("Impale"))
	if len(beside) == 0 {
		t.Fatal("nothing is beside the route")
	}
	for _, i := range beside {
		if !shadow.Connected(taken.Plus(NewSet(i))) {
			t.Errorf("%s is not joined", shadow.Label(i))
		}
	}
}

func TestADifferenceNamesGainsAndLosses(t *testing.T) {
	shadow := tree(t, "Shadow", nil)
	lines := Difference(shadow, NewSet(shadow.Start, ByTag("#10364")), shadow, NewSet(shadow.Start, ByTag("#52980")))
	for _, want := range []string{"增加 1 点", "  攻击伤害提高 10 → 0%", "  +0 → 8 点闪避值"} {
		if !slices.Contains(lines, want) {
			t.Errorf("%q is missing in %q", want, lines)
		}
	}
}

func TestHiddenPassivesNeedTheirPointOfTheAscendancy(t *testing.T) {
	const least = 150
	plain, seen, found := tree(t, "Druid", nil), tree(t, "Druid", inner(t, "Oracle", "#5571")), 0
	for _, i := range All() {
		if n := Raw(i); n.Unlock == nil || !slices.Equal(n.Unlock.Nodes, []int{5571}) {
			continue
		}
		if plain.Distance[i] >= 0 {
			t.Errorf("%s is there without its point", plain.Label(i))
		}
		if seen.Distance[i] >= 0 {
			found++
		}
	}
	if found < least {
		t.Errorf("only %d passives appear", found)
	}
}

func TestAPassiveMakesTheChoiceThatItNeeds(t *testing.T) {
	if choice := inner(t, "Master at Arms", "#2349").ChosenLabel(ByTag("#635")); choice != Chinese("Brinerot") {
		t.Errorf("the choice is %q", choice)
	}
	wantError(t, "需要", func() error {
		_, err := NewAscendancy("Master at Arms", []string{"#2349"}, map[string]string{"#635": "Redblade"})
		return err
	})
}

func TestEveryChoiceHasItsOwnNameAndAText(t *testing.T) {
	for _, c := range Classes() {
		for _, place := range c.Ascendancies {
			a := inner(t, place.Name)
			for _, i := range a.IDs {
				names := map[string]bool{}
				for _, o := range a.Options(i) {
					names[o.Label] = true
					if len(o.Stats) == 0 {
						t.Errorf("%s: %s has no text", place.Name, o.Label)
					}
				}
				if len(names) != len(a.Options(i)) {
					t.Errorf("%s: %s has choices of one name", place.Name, a.Label(i))
				}
			}
		}
	}
}

func TestWrongPointsOfAnAscendancyStopWithAReason(t *testing.T) {
	for reason, try := range map[string]func() error{
		"可选：.*伊泽洛的原型": func() error {
			_, err := NewAscendancy("Infiltrator", nil, map[string]string{"#42151": "没有这个"})
			return err
		},
		"只能选一个": func() error { _, err := NewAscendancy("Master at Arms", []string{"#37", "#1718"}, nil); return err },
		"不属于升华": func() error { _, err := NewAscendancy("Infiltrator", []string{"#1"}, nil); return err },
	} {
		wantError(t, reason, try)
	}
}

func TestAbyssalLichIsAVersionOfLich(t *testing.T) {
	a := inner(t, "Abyssal Lich")
	if i, _ := a.Find("Steward of Kulemak"); i == None {
		t.Error("the own passive is missing")
	}
	if label := a.Label(ByTag("#59")); label != "无休嘈杂" { // only its frame differs
		t.Errorf("a shared passive has the name %q", label)
	}
}

func wantError(t *testing.T, pattern string, try func() error) {
	t.Helper()
	if err := try(); err == nil || !regexp.MustCompile(pattern).MatchString(err.Error()) {
		t.Errorf("the error is %v, not %s", err, pattern)
	}
}
