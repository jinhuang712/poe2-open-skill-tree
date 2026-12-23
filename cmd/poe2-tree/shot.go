package main

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
	"github.com/jinhuang712/poe2-open-skill-tree/internal/shot"
)

const shotUsage = `poe2-tree read：从天赋树的截图认出点了哪些天赋

  poe2-tree read shot.webp --class 暗影 --anchor 灵巧之手=179,688 --anchor 坏死切除=656,370 \
      --anchor 精确要点=833,1434 --anchor 诡计面纱=536,788 --expect 'increased Evasion Rating=252'

  --anchor <天赋=x,y>    认得出的一个天赋，和它在原图里的像素位置；至少四个，彼此离得远一些
  --expect <效果=合计>   截图旁边显示的合计，效果写英文，不算升华的部分
  --plan <文件>          和这份加点的最后一个阶段比较

输出会列出没有把握的天赋。请在截图里核对它们，或者再给几个合计。`

func readShot(o options, args []string) error {
	t, err := treeOf(o)
	if err != nil {
		return err
	}
	anchors, err := anchorsOf(t, o.anchors)
	if err != nil {
		return err
	}
	expected := map[string]float64{}
	for _, text := range o.expected {
		name, value, err := lastPart(text)
		if err != nil {
			return err
		}
		if expected[name], err = strconv.ParseFloat(value, 64); err != nil {
			return fmt.Errorf("%s 写错了，要写成 效果=合计", text)
		}
	}
	r, err := shot.Read(t, args[0], anchors, expected)
	if err != nil {
		return err
	}
	if r.Error > shot.WorstError {
		return fmt.Errorf("%w。最多偏了 %.1f 像素", shot.ErrAnchor, r.Error)
	}
	report(t, r)
	return compareShot(t, r, o.compare)
}

func lastPart(text string) (string, string, error) {
	name, value, ok := strings.CutLast(text, "=")
	if !ok {
		return "", "", fmt.Errorf("%s 写错了，中间要有等号", text)
	}
	return name, value, nil
}

func anchorsOf(t *passives.Tree, texts []string) (shot.Anchors, error) {
	anchors := shot.Anchors{}
	for _, text := range texts {
		name, pixel, err := lastPart(text)
		if err != nil {
			return nil, err
		}
		i, err := t.Lookup(name)
		if err != nil {
			return nil, err
		}
		var at shot.Pixel
		if _, err := fmt.Sscanf(pixel, "%g,%g", &at.X, &at.Y); err != nil {
			return nil, fmt.Errorf("%s 写错了，要写成 天赋=x,y", text)
		}
		anchors[i] = at
	}
	return anchors, nil
}

func report(t *passives.Tree, r *shot.Reading) {
	const even = .5
	fmt.Printf("%d 点，定位点最多偏了 %.1f 像素\n", r.Lit.Len()-1, r.Error)
	unsure := slices.SortedFunc(maps.Keys(r.Doubtful), func(a, b passives.ID) int {
		return cmp.Or(cmp.Compare(math.Abs(r.Doubtful[a]-even), math.Abs(r.Doubtful[b]-even)), int(a-b))
	})
	for _, i := range unsure {
		state := "这里算没点"
		if r.Lit.Has(i) {
			state = "这里算点了"
		}
		fmt.Printf("  没有把握，%s：%s: %s\n", state, t.Label(i), t.Effects(i))
	}
	for _, line := range t.Sums(r.Lit) {
		fmt.Println("  " + line)
	}
}

func compareShot(t *passives.Tree, r *shot.Reading, path string) error {
	if path != "" {
		s, err := load(path)
		if err != nil {
			return err
		}
		printLines(passives.Difference(s.Tree, s.Last(), t, r.Lit))
	}
	tags := []string{}
	for _, i := range slices.SortedFunc(slices.Values(r.Lit.List()), passives.ByNumbers) {
		if i != t.Start {
			tags = append(tags, i.Tag())
		}
	}
	body, err := json.Marshal(tags)
	fmt.Println("编号：" + string(body))
	return err
}
