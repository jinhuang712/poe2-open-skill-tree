package shot

import (
	"encoding/json/v2"
	"os"
	"testing"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

const screenshot = "../../testdata/tree-123-points" // of a player, so it is not in the repository

// four rough anchors each, off by a pixel in places, as a person would read them
var anchors = []map[string]Pixel{
	{"灵巧之手": {179, 688}, "坏死切除": {656, 370}, "诡计面纱": {536, 788}, "折磨快感": {733, 112}},
	{"灵巧之手": {180, 688}, "坏死切除": {656, 371}, "诡计面纱": {535, 788}, "精确要点": {833, 1435}},
	{"持久苦痛": {437, 702}, "精确要点": {833, 1434}, "折磨快感": {734, 112}, "坏死切除": {655, 370}},
}

var totals = map[string]float64{"increased Evasion Rating": 252, "increased Attack Damage": 151, "increased maximum Energy Shield": 156,
	"increased Hazard Damage": 60, "increased Impale Magnitude": 78}

func setup(t *testing.T) (*passives.Tree, []Anchors, *passives.Set) {
	t.Helper()
	body, err := os.ReadFile(screenshot + ".json")
	if err != nil {
		t.Skip("needs the screenshot in testdata/")
	}
	tree, err := passives.NewTree("Shadow", passives.Taste{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	var tags []string
	if err := json.Unmarshal(body, &tags); err != nil {
		t.Fatal(err)
	}
	truth, known := passives.NewSet(), []Anchors{}
	for _, tag := range tags {
		truth.Add(passives.ByTag(tag))
	}
	for _, named := range anchors {
		found := Anchors{}
		for name, at := range named {
			found[tree.Find(name)] = at
		}
		known = append(known, found)
	}
	return tree, known, truth
}

func TestAReadingIsRightExceptForWhatItCallsDoubtful(t *testing.T) {
	const mostWrong = 2
	tree, known, truth := setup(t)
	for _, a := range known {
		r, err := Read(tree, screenshot+".webp", a, totals)
		if err != nil {
			t.Fatal(err)
		}
		wrong := append(r.Lit.Minus(truth).List(), truth.Minus(r.Lit).List()...)
		if len(wrong) > mostWrong || r.Error > WorstError {
			t.Errorf("%d passives are wrong, and an anchor by %.1f pixels", len(wrong), r.Error)
		}
		for _, i := range wrong {
			if _, told := r.Doubtful[i]; !told {
				t.Errorf("%s is wrong, and nothing tells it", tree.Label(i))
			}
		}
	}
}

func TestWrongTotalsAreRefused(t *testing.T) {
	tree, known, _ := setup(t)
	if _, err := Read(tree, screenshot+".webp", known[0], map[string]float64{"increased Attack Damage": 999}); err == nil {
		t.Error("the reading is accepted")
	}
}
