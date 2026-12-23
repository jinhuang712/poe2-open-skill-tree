// Package shot reads which passives are lit in a screenshot of the passive tree.
package shot

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // screenshots come in these formats
	_ "image/png"
	"maps"
	"math"
	"os"
	"slices"

	_ "golang.org/x/image/webp"

	"github.com/jinhuang712/poe2-open-skill-tree/internal/passives"
)

const (
	redLeast, greenLeast, blueLeast = 165, 145, 85 // of the gold of a lit frame or line
	litShare                        = 0.004        // the share of gold pixels that marks a passive as lit
	majorRadius, smallRadius        = 87, 54       // in units of the tree
	reach                           = 2            // pixels between the computed and the real place, because a person reads an anchor roughly
	// FewestAnchors is the number of anchors that a reading needs.
	FewestAnchors = 4
	// WorstError is in pixels. A larger error at an anchor means a wrong anchor.
	WorstError = 4
)

// Anchors holds known passives with their pixels in the image.
type Anchors map[passives.ID]Pixel

// Pixel is a place in the image.
type Pixel struct{ X, Y float64 }

// Reading is what a screenshot shows.
type Reading struct {
	Lit      *passives.Set
	Doubtful map[passives.ID]float64 // the share of the fitting readings that hold the passive
	Error    float64                 // the largest one at an anchor, in pixels
}

// axis is a straight line from a coordinate of the tree to a pixel.
type axis struct{ scale, offset float64 }

func (a axis) at(place float64) float64 { return a.scale*place + a.offset }

// fit returns the line that lies nearest to the pairs.
func fit(places, pixels []float64) axis {
	var x, y, xx, xy float64
	n := float64(len(places))
	for k := range places {
		x, y = x+places[k]/n, y+pixels[k]/n
	}
	for k := range places {
		xx, xy = xx+(places[k]-x)*(places[k]-x), xy+(places[k]-x)*(pixels[k]-y)
	}
	return axis{xy / xx, y - xy/xx*x}
}

// gold holds sums of the gold pixels, so that any square is counted at once.
type gold struct {
	width, height int
	sums          []int
}

func newGold(path string) (*gold, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("没有文件 %s", path)
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("%s 不是 PNG、JPEG 或 WebP 图片", path)
	}
	size := img.Bounds()
	g := &gold{width: size.Dx(), height: size.Dy()}
	g.sums = make([]int, (g.width+1)*(g.height+1))
	for y := range g.height {
		row := 0
		for x := range g.width {
			r, green, b, _ := img.At(size.Min.X+x, size.Min.Y+y).RGBA()
			if isGold(r>>8, green>>8, b>>8) {
				row++
			}
			g.sums[(y+1)*(g.width+1)+x+1] = g.sums[y*(g.width+1)+x+1] + row
		}
	}
	return g, nil
}

func isGold(r, g, b uint32) bool { return r > redLeast && g > greenLeast && b > blueLeast && r >= b }

// share returns the share of gold in the square around a place, or 0 where the square leaves the image.
func (g *gold) share(x, y float64, radius int) float64 {
	left, top, side := int(math.RoundToEven(x))-radius, int(math.RoundToEven(y))-radius, 2*radius+1
	if left < 0 || top < 0 || left+side > g.width || top+side > g.height {
		return 0
	}
	low, high := g.sums[top*(g.width+1):], g.sums[(top+side)*(g.width+1):]
	return float64(high[left+side]-high[left]-low[left+side]+low[left]) / float64(side*side)
}

// reader looks at the passives of one tree in one image.
type reader struct {
	tree *passives.Tree
	gold *gold
}

func (r reader) lit(i passives.ID, x, y axis, reach int) bool {
	units := smallRadius
	if r.tree.Major(i) {
		units = majorRadius
	}
	n, radius := r.tree.Node(i), int(math.RoundToEven(float64(units)*x.scale))
	for dx := -reach; dx <= reach; dx++ {
		for dy := -reach; dy <= reach; dy++ {
			if r.gold.share(x.at(n.X)+float64(dx), y.at(n.Y)+float64(dy), radius) > litShare {
				return true
			}
		}
	}
	return false
}

// shifted returns the line of one axis, moved and stretched by half pixels up to reach.
func shifted(line axis, values []float64) []axis {
	low, high := slices.Min(values), slices.Max(values)
	middle, half := (low+high)/2, (high-low)/2
	var out []axis
	for stretch := -reach; stretch <= reach; stretch++ {
		for shift := -2 * reach; shift <= 2*reach; shift++ {
			scale := line.scale + float64(stretch)/2/half
			out = append(out, axis{scale, line.offset + (line.scale-scale)*middle + float64(shift)/2})
		}
	}
	return out
}

// count is a set of lit passives with the number of positions that show it.
type count struct {
	points *passives.Set
	times  int
}

// readings counts the connected sets of lit passives over all small corrections of the position.
func (r reader) readings(x, y axis) []count {
	near := slices.DeleteFunc(r.tree.Reached(), func(i passives.ID) bool { return !r.lit(i, x, y, 2*reach) })
	if len(near) == 0 {
		return nil
	}
	xs, ys := make([]float64, len(near)), make([]float64, len(near))
	for k, i := range near {
		xs[k], ys[k] = r.tree.Node(i).X, r.tree.Node(i).Y
	}
	found := map[string]*count{}
	for _, xLine := range shifted(x, xs) {
		for _, yLine := range shifted(y, ys) {
			points := r.among(near, xLine, yLine)
			key := fmt.Sprint(points.List())
			if found[key] == nil {
				found[key] = &count{points: points}
			}
			found[key].times++
		}
	}
	var out []count
	for _, c := range found {
		if r.tree.Connected(c.points) {
			out = append(out, *c)
		}
	}
	return out
}

// among returns the lit ones of some passives, with the start.
func (r reader) among(near []passives.ID, x, y axis) *passives.Set {
	points := passives.NewSet(r.tree.Start)
	for _, i := range near {
		if r.lit(i, x, y, 0) {
			points.Add(i)
		}
	}
	return points
}

// Read returns the most frequent reading that has the expected totals. A passive is doubtful when some fitting readings hold it and others do not.
func Read(t *passives.Tree, path string, anchors Anchors, expected map[string]float64) (*Reading, error) {
	if len(anchors) < FewestAnchors {
		return nil, fmt.Errorf("至少要 %d 个定位点，现在有 %d 个", FewestAnchors, len(anchors))
	}
	g, err := newGold(path)
	if err != nil {
		return nil, err
	}
	x, y, worst := lines(t, anchors)
	found := reader{t, g}.readings(x, y)
	fitting := slices.DeleteFunc(slices.Clone(found), func(c count) bool { return !matches(t.Totals(c.points), expected) })
	if len(fitting) == 0 {
		return nil, fmt.Errorf("没有一种读法符合：相连的读法有 %d 种，定位点最多偏了 %.1f 像素。请检查定位点", len(found), worst)
	}
	best := slices.MaxFunc(fitting, func(a, b count) int {
		return cmp.Or(a.times-b.times, slices.Compare(a.points.List(), b.points.List()))
	})
	return &Reading{Lit: best.points, Doubtful: doubts(fitting), Error: worst}, nil
}

// lines returns the lines of both axes, and the largest error at an anchor.
func lines(t *passives.Tree, anchors Anchors) (axis, axis, float64) {
	var places, pixels [2][]float64
	ids := slices.Sorted(maps.Keys(anchors))
	for _, i := range ids {
		n, at := t.Node(i), anchors[i]
		places[0], places[1] = append(places[0], n.X), append(places[1], n.Y)
		pixels[0], pixels[1] = append(pixels[0], at.X), append(pixels[1], at.Y)
	}
	x, y, worst := fit(places[0], pixels[0]), fit(places[1], pixels[1]), 0.0
	for k := range ids {
		worst = max(worst, math.Abs(x.at(places[0][k])-pixels[0][k]), math.Abs(y.at(places[1][k])-pixels[1][k]))
	}
	return x, y, worst
}

func matches(totals, expected map[string]float64) bool {
	for text, value := range expected {
		if totals["% "+text]+totals[" "+text] != value {
			return false
		}
	}
	return true
}

func doubts(fitting []count) map[passives.ID]float64 {
	votes, all := map[passives.ID]int{}, 0
	for _, c := range fitting {
		all += c.times
		for _, i := range c.points.List() {
			votes[i] += c.times
		}
	}
	out := map[passives.ID]float64{}
	for i, n := range votes {
		if n < all {
			out[i] = float64(n) / float64(all)
		}
	}
	return out
}

// ErrAnchor tells that an anchor is wrong.
var ErrAnchor = errors.New("定位点有误：请检查名字和像素")
