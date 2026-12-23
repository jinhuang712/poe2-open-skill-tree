package plan

import (
	"slices"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

// Report is a solved plan for other programs, with every passive that the character can see.
type Report struct {
	Title      string          `json:"title"`
	Class      string          `json:"class"`
	Start      int             `json:"start"`
	Bonus      int             `json:"bonus"`
	Stages     []ReportStage   `json:"stages"`
	Ascendancy *ReportInner    `json:"ascendancy,omitempty"`
	Passives   []ReportPassive `json:"passives"`
}

// ReportStage lists the points of a stage and of those before it, without the start.
type ReportStage struct {
	Name   string `json:"name"`
	Budget int    `json:"budget"`
	Points []int  `json:"points"`
}

// ReportInner lists the points of the ascendancy in the order of play.
type ReportInner struct {
	Name     string          `json:"name"`
	Start    int             `json:"start"`
	Points   []int           `json:"points"`
	Passives []ReportPassive `json:"passives"`
}

// ReportPassive is a passive in both languages. Its cost is the points from the start, or the points of the ascendancy.
type ReportPassive struct {
	Number  int      `json:"id"`
	Name    string   `json:"name"`
	English string   `json:"english"`
	Major   bool     `json:"major"`
	Cost    int      `json:"cost"`
	Choice  string   `json:"choice,omitempty"`
	Effects []string `json:"effects"`
	Stats   []string `json:"stats"`
}

// Report describes the plan for other programs.
func (s *Solved) Report() Report {
	t := s.Tree
	r := Report{Title: s.Title, Class: s.Class, Start: t.Start.Number(), Bonus: t.Bonus}
	for _, part := range s.Parts {
		r.Stages = append(r.Stages, ReportStage{part.Name, part.Budget, numbers(part.Taken.Minus(passives.NewSet(t.Start)).List())})
	}
	for _, i := range sorted(t.Reached()) {
		n := t.Node(i)
		r.Passives = append(r.Passives, ReportPassive{Number: n.Number, Name: t.Name(i), English: n.Name, Major: t.Major(i), Cost: t.Distance[i], Effects: passives.Effects(n.Stats), Stats: n.Stats})
	}
	if mine := t.Ascendancy; mine != nil {
		r.Ascendancy = &ReportInner{Name: mine.Name, Start: mine.Start.Number(), Points: numbers(mine.Taken)}
		for _, i := range mine.IDs {
			n, stats := mine.Node(i), mine.Stats(i)
			r.Ascendancy.Passives = append(r.Ascendancy.Passives, ReportPassive{Number: n.Number, Name: mine.Label(i), English: n.Name, Major: n.Notable || n.Keystone,
				Cost: mine.Cost(i), Choice: mine.ChosenLabel(i), Effects: passives.Effects(stats), Stats: stats})
		}
	}
	return r
}

func numbers(ids []passives.ID) []int {
	out := make([]int, len(ids))
	for k, i := range ids {
		out[k] = i.Number()
	}
	return out
}

func sorted(ids []passives.ID) []passives.ID {
	return slices.SortedFunc(slices.Values(ids), passives.ByNumbers)
}
