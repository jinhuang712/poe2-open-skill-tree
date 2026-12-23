package passives

import (
	"cmp"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	number  = regexp.MustCompile(`\d+(?:\.\d+)?`)
	leading = regexp.MustCompile(`^([+-]?\d+(?:\.\d+)?)(%? .+)$`)
)

// Totals adds up the English effects that start with a number, by the text after it.
func (t *Tree) Totals(taken *Set) map[string]float64 {
	sums := map[string]float64{}
	for _, i := range taken.List() {
		for _, line := range t.nodes[i].Stats {
			if m := leading.FindStringSubmatch(line); m != nil {
				value, _ := strconv.ParseFloat(m[1], 64)
				sums[m[2]] += value
			}
		}
	}
	return sums
}

// sums adds up the Chinese effects that hold one number, by the text with {} for the number.
func (t *Tree) sums(taken *Set) map[string]float64 {
	sums := map[string]float64{}
	for _, i := range taken.List() {
		for _, line := range Effects(t.nodes[i].Stats) {
			if found := number.FindAllString(line, -1); len(found) == 1 {
				value, _ := strconv.ParseFloat(found[0], 64)
				sums[number.ReplaceAllString(line, "{}")] += value
			}
		}
	}
	return sums
}

// Sums returns the sums of the effects as lines of Chinese text, the largest first.
func (t *Tree) Sums(taken *Set) []string {
	sums := t.sums(taken)
	keys := slices.SortedFunc(maps.Keys(sums), func(a, b string) int { return cmp.Or(cmp.Compare(sums[b], sums[a]), strings.Compare(a, b)) })
	for k, text := range keys {
		keys[k] = strings.Replace(text, "{}", Short(sums[text]), 1)
	}
	return keys
}

// Short writes a number without zeros at its end.
func Short(value float64) string { return strconv.FormatFloat(value, 'g', 6, 64) }

// Difference describes what a change of points adds, drops and does to the sums.
func Difference(before *Tree, old *Set, after *Tree, now *Set) []string {
	out := gainsAndLosses("点", lines(after, now.Minus(old)), lines(before, old.Minus(now)))
	was, is := before.sums(old), after.sums(now)
	all := maps.Clone(was)
	maps.Copy(all, is)
	for _, text := range slices.Sorted(maps.Keys(all)) {
		if was[text] != is[text] {
			out = append(out, "  "+strings.Replace(text, "{}", Short(was[text])+" → "+Short(is[text]), 1))
		}
	}
	return out
}

func lines(t *Tree, points *Set) []string {
	var out []string
	for _, i := range points.List() {
		out = append(out, fmt.Sprintf("  %s: %s", t.Label(i), t.Effects(i)))
	}
	return out
}

func gainsAndLosses(unit string, gains, losses []string) []string {
	slices.Sort(gains)
	slices.Sort(losses)
	out := append([]string{fmt.Sprintf("增加 %d %s", len(gains), unit)}, gains...)
	return append(append(out, fmt.Sprintf("去掉 %d %s", len(losses), unit)), losses...)
}

// InnerDifference describes what changes in the ascendancy, with the choices. Either of the two can be nil.
func InnerDifference(before, after *Ascendancy) []string {
	was, is := before.describe(), after.describe()
	only := func(a, b []string) []string {
		return slices.DeleteFunc(slices.Clone(a), func(x string) bool { return slices.Contains(b, x) })
	}
	return gainsAndLosses("个天赋", only(is, was), only(was, is))
}

func (a *Ascendancy) describe() []string {
	var out []string
	if a == nil {
		return nil
	}
	for _, i := range a.Taken {
		out = append(out, fmt.Sprintf("  %s: %s", a.LabelWithChoice(i), Line(a.Stats(i))))
	}
	return out
}

// LabelWithChoice returns the name of a passive and of its chosen option.
func (a *Ascendancy) LabelWithChoice(i ID) string {
	if choice := a.ChosenLabel(i); choice != "" {
		return a.Label(i) + "，选" + choice
	}
	return a.Label(i)
}
