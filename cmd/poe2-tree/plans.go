package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	assets "github.com/jinhuang712/poe2-open-skill-tree"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/page"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/plan"
)

const mostLevel = 100

// load reads and solves a plan file.
func load(path string) (*plan.Solved, error) {
	p, err := plan.Load(path)
	if err != nil {
		return nil, err
	}
	return solve(p)
}

func solve(p *plan.Plan) (*plan.Solved, error) {
	s, err := p.Solve()
	if err != nil {
		return nil, err
	}
	return s, s.CheckAscendancy()
}

func show(o options, args []string) error {
	s, err := load(args[0])
	if err != nil {
		return err
	}
	if o.json {
		return json.MarshalWrite(os.Stdout, s.Report(), jsontext.WithIndent(" "))
	}
	beside, err := plan.Pattern(o.beside)
	if err != nil {
		return err
	}
	for _, part := range s.Parts {
		showPart(s, part, beside)
		if o.totals {
			for _, line := range s.Tree.Sums(part.Taken) {
				fmt.Println("      " + line)
			}
		}
	}
	fmt.Println("## 属性小天赋：" + s.AttributeCounts())
	showInner(s)
	return nil
}

// showPart prints a stage, with the small passives beside it that match a pattern when one is given.
func showPart(s *plan.Solved, part plan.Part, beside *regexp.Regexp) {
	fmt.Printf("## %s：%s\n", part.Name, s.Used(part))
	for _, step := range part.Steps {
		fmt.Printf("%4d  %s: %s\n", step.Spent, s.Tree.Label(step.Goal), s.Tree.Effects(step.Goal))
	}
	if beside == nil {
		return
	}
	for _, i := range s.Tree.Beside(part.Taken, beside) {
		fmt.Printf("  +1  %s: %s\n", s.Tree.Label(i), s.Tree.Effects(i))
	}
}

func showInner(s *plan.Solved) {
	mine := s.Tree.Ascendancy
	if mine == nil {
		return
	}
	fmt.Printf("## 升华 %s：%d/%d 点\n", passives.Chinese(mine.Name), mine.Points(), passives.Limit)
	for _, i := range mine.Taken {
		fmt.Printf("      %s %s: %s\n", i.Tag(), mine.LabelWithChoice(i), passives.Line(mine.Stats(i)))
	}
	for _, line := range s.OpenChoices() {
		fmt.Println("      ⚠️ " + line)
	}
}

func create(o options, args []string) error {
	var levels []int
	for text := range strings.SplitSeq(o.levels, ",") {
		level, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || level < 1 || level > mostLevel {
			return fmt.Errorf("等级是 1 到 %d 的数字，几个等级用逗号分开，例如 --levels 60,90，不是 %s", mostLevel, o.levels)
		}
		levels = append(levels, level)
	}
	p, err := plan.New(args[1], strings.Join(args[2:], ""), o.title, levels)
	if err != nil {
		return err
	}
	return writeNew(p, args[0])
}

// writeNew writes a plan to a file that does not exist yet, and tells what it holds.
func writeNew(p *plan.Plan, path string) error {
	if err := folderOf(path); err != nil {
		return err
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%s 已经存在", path)
	}
	s, err := solve(p)
	if err != nil {
		return err
	}
	if err := p.Save(path); err != nil {
		return err
	}
	parts := []string{p.Title}
	for _, part := range s.Parts {
		parts = append(parts, part.Name+" "+s.Used(part))
	}
	fmt.Printf("%s：%s\n", path, strings.Join(parts, "，"))
	printLines(s.OpenChoices())
	return nil
}

func folderOf(path string) error {
	if folder, err := os.Stat(filepath.Dir(path)); err != nil || !folder.IsDir() {
		return fmt.Errorf("没有文件夹 %s", filepath.Dir(path))
	}
	return nil
}

func printLines(lines []string) {
	for _, line := range lines {
		fmt.Println(line)
	}
}

func add(o options, args []string) error {
	group := o.group
	if group == "" {
		group = plan.Group
	}
	return change(args[0], func(p *plan.Plan) error { return p.Add(args[1:], o.stage, group) })
}

func remove(_ options, args []string) error {
	return change(args[0], func(p *plan.Plan) error { return p.Remove(args[1:]) })
}

func attribute(o options, args []string) error {
	after, err := rewrite(args[0], func(p *plan.Plan) error { return p.ChooseAttribute(args[1], args[2:], o.points) })
	if err != nil {
		return err
	}
	fmt.Println(after.AttributeCounts())
	return nil
}

// rewrite changes a plan file and solves it again.
func rewrite(path string, edit func(*plan.Plan) error) (*plan.Solved, error) {
	p, err := plan.Load(path)
	if err != nil {
		return nil, err
	}
	if err := edit(p); err != nil {
		return nil, err
	}
	after, err := solve(p)
	if err != nil {
		return nil, err
	}
	return after, p.Save(path)
}

// change changes a plan file, and prints the points before and after.
func change(path string, edit func(*plan.Plan) error) error {
	before, err := load(path)
	if err != nil {
		return err
	}
	after, err := rewrite(path, edit)
	if err != nil {
		return err
	}
	for k, part := range after.Parts {
		fmt.Printf("%s：%s（原来 %d 点）\n", part.Name, after.Used(part), before.Parts[k].Taken.Len()-1)
	}
	if mine := after.Tree.Ascendancy; mine != nil {
		fmt.Printf("升华：%d/%d 点\n", mine.Points(), passives.Limit)
		printLines(after.OpenChoices())
	}
	return nil
}

func importPage(_ options, args []string) error {
	text, err := plan.Read(args[0])
	if err != nil {
		return err
	}
	p, err := plan.FromPage(text)
	if err != nil {
		return err
	}
	return writeNew(p, args[1])
}

func compare(_ options, args []string) error {
	before, err := load(args[0])
	if err != nil {
		return err
	}
	after, err := load(args[1])
	if err != nil {
		return err
	}
	both := min(len(before.Parts), len(after.Parts))
	for k := range both {
		old, now := before.Parts[k], after.Parts[k]
		fmt.Printf("## %s：%d → %d 点\n", old.Name, old.Taken.Len()-1, now.Taken.Len()-1)
		printLines(passives.Difference(before.Tree, old.Taken, after.Tree, now.Taken))
	}
	if len(before.Parts) != len(after.Parts) {
		fmt.Printf("阶段的数量不同：%d → %d，只比较了前 %d 个\n", len(before.Parts), len(after.Parts), both)
	}
	if before.Tree.Ascendancy != nil || after.Tree.Ascendancy != nil {
		fmt.Println("## 升华")
		printLines(passives.InnerDifference(before.Tree.Ascendancy, after.Tree.Ascendancy))
	}
	return nil
}

func writePage(_ options, args []string) error {
	out := strings.TrimSuffix(args[0], filepath.Ext(args[0])) + ".html"
	if len(args) > 1 {
		out = args[1]
	}
	s, err := load(args[0])
	if err != nil {
		return err
	}
	text, err := page.Of(s)
	if err != nil {
		return err
	}
	return write(out, text)
}

func writePlanner(_ options, args []string) error {
	return write(append(args, "天赋模拟器.html")[0], page.Planner())
}

func write(path, text string) error {
	if err := folderOf(path); err != nil {
		return err
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		return err
	}
	fmt.Printf("%s：%.1f MB\n", path, megabytes(len(text)))
	return nil
}

func printSkill(options, []string) error {
	_, err := os.Stdout.Write(assets.Read("skills/poe2-tree/SKILL.md"))
	return err
}

func megabytes(bytes int) float64 { return float64(bytes) / 1e6 }

func writeSite(_ options, args []string) error {
	files, size := page.Site(args[1]), 0
	for name, body := range files {
		place := filepath.Join(args[0], filepath.FromSlash(name))
		if err := errors.Join(os.MkdirAll(filepath.Dir(place), 0o755), os.WriteFile(place, body, 0o644)); err != nil {
			return err
		}
		size += len(body)
	}
	fmt.Printf("%s：%d 个文件，%.1f MB\n", args[0], len(files), megabytes(size))
	return nil
}
