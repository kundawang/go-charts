// MIT License

// Copyright (c) 2022 Tree Xie

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package charts

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/golang/freetype/truetype"
)

// TreemapNode is a node of the tree rendered by the treemap chart.
// Every node must have a unique stable ID. The weight of a leaf node is
// its Value, the weight of an internal node is the sum of its children.
type TreemapNode struct {
	// The unique and stable id of the node, it can not be empty
	ID string
	// The name of the node, used for label and legend.
	// If it is empty, the id is used instead.
	Name string
	// The weight of the node, it should be a finite number gte 0.
	// It is only used when the node has no children.
	Value float64
	// The children of the node
	Children []TreemapNode
}

type treemapRectF struct {
	x float64
	y float64
	w float64
	h float64
}

func (r treemapRectF) area() float64 {
	return r.w * r.h
}

// contains checks whether r fully contains the rect o
func (r treemapRectF) contains(o treemapRectF) bool {
	const epsilon = 1e-6
	return o.x >= r.x-epsilon && o.y >= r.y-epsilon &&
		o.x+o.w <= r.x+r.w+epsilon && o.y+o.h <= r.y+r.h+epsilon
}

func (r treemapRectF) toBox() Box {
	return Box{
		Left:   int(math.Round(r.x)),
		Top:    int(math.Round(r.y)),
		Right:  int(math.Round(r.x + r.w)),
		Bottom: int(math.Round(r.y + r.h)),
	}
}

type treemapItem struct {
	id        string
	name      string
	value     float64
	weight    float64
	depth     int
	rootIndex int
	rect      treemapRectF
	children  []*treemapItem
}

// buildTreemapItems validates the nodes and builds the layout tree.
// Invalid weights (negative, NaN or Inf) and duplicated or empty ids
// return an explicit error.
func buildTreemapItems(nodes []TreemapNode, depth int, rootIndex int, ids map[string]struct{}) ([]*treemapItem, error) {
	items := make([]*treemapItem, 0, len(nodes))
	for index, node := range nodes {
		if node.ID == "" {
			return nil, errors.New("The id of treemap node can not be empty")
		}
		if _, ok := ids[node.ID]; ok {
			return nil, fmt.Errorf("The id(%s) of treemap node is duplicated", node.ID)
		}
		ids[node.ID] = struct{}{}
		if node.Value < 0 || math.IsNaN(node.Value) || math.IsInf(node.Value, 0) {
			return nil, fmt.Errorf("The weight of treemap node(%s) should be a finite number gte 0", node.ID)
		}
		if depth == 0 {
			rootIndex = index
		}
		children, err := buildTreemapItems(node.Children, depth+1, rootIndex, ids)
		if err != nil {
			return nil, err
		}
		name := node.Name
		if name == "" {
			name = node.ID
		}
		item := &treemapItem{
			id:        node.ID,
			name:      name,
			value:     node.Value,
			depth:     depth,
			rootIndex: rootIndex,
			children:  children,
		}
		if len(children) == 0 {
			item.weight = node.Value
		} else {
			for _, child := range children {
				item.weight += child.weight
			}
		}
		items = append(items, item)
	}
	return items, nil
}

// treemapRowWorstRatio returns the worst aspect ratio of a row,
// side is the length of the side along which the row is laid out.
func treemapRowWorstRatio(areas []float64, rowArea float64, side float64) float64 {
	worst := float64(0)
	sideSquare := side * side
	rowAreaSquare := rowArea * rowArea
	for _, area := range areas {
		ratio := math.Max(sideSquare*area/rowAreaSquare, rowAreaSquare/(sideSquare*area))
		if ratio > worst {
			worst = ratio
		}
	}
	return worst
}

// squarifyTreemapItems lays out the items (all with weight gt 0) into the
// rect with the squarified treemap algorithm. The area of every item is
// exactly proportional to its weight and every rect is inside the given rect.
func squarifyTreemapItems(items []*treemapItem, r treemapRectF) {
	if len(items) == 0 {
		return
	}
	// normalize the weights first so that huge or tiny weights
	// do not overflow or underflow
	maxWeight := float64(0)
	for _, item := range items {
		if item.weight > maxWeight {
			maxWeight = item.weight
		}
	}
	sumNormalized := float64(0)
	for _, item := range items {
		sumNormalized += item.weight / maxWeight
	}
	if sumNormalized <= 0 || r.w <= 0 || r.h <= 0 {
		for _, item := range items {
			item.rect = treemapRectF{x: r.x, y: r.y}
		}
		return
	}
	unit := r.area() / sumNormalized
	areas := make([]float64, len(items))
	for index, item := range items {
		areas[index] = item.weight / maxWeight * unit
	}

	remaining := r
	i := 0
	for i < len(items) {
		start := i
		rowArea := areas[i]
		i++
		// extend the current row while the worst aspect ratio does not get worse
		for i < len(items) {
			side := math.Min(remaining.w, remaining.h)
			if side <= 0 {
				break
			}
			current := treemapRowWorstRatio(areas[start:i], rowArea, side)
			next := treemapRowWorstRatio(areas[start:i+1], rowArea+areas[i], side)
			if next > current {
				break
			}
			rowArea += areas[i]
			i++
		}
		side := math.Min(remaining.w, remaining.h)
		if side <= 0 {
			// no space left, the remaining items get zero area rects
			for j := start; j < len(items); j++ {
				items[j].rect = treemapRectF{x: remaining.x, y: remaining.y}
			}
			return
		}
		thickness := rowArea / side
		if remaining.w >= remaining.h {
			// vertical strip on the left side
			y := remaining.y
			for j := start; j < i; j++ {
				h := areas[j] / thickness
				items[j].rect = treemapRectF{
					x: remaining.x,
					y: y,
					w: thickness,
					h: h,
				}
				y += h
			}
			remaining.x += thickness
			remaining.w -= thickness
		} else {
			// horizontal strip on the top side
			x := remaining.x
			for j := start; j < i; j++ {
				w := areas[j] / thickness
				items[j].rect = treemapRectF{
					x: x,
					y: remaining.y,
					w: w,
					h: thickness,
				}
				x += w
			}
			remaining.y += thickness
			remaining.h -= thickness
		}
	}
}

// treemapHeaderHeight is the height of the label strip reserved at the top
// of an internal node when the treemap is rendered
const treemapHeaderHeight = 16.0

// layoutTreemapItems computes the rect of every item, the rects of children
// are inside the rect of their parent and do not overlap each other.
// The result only depends on the weights and ids of the nodes,
// not on the order of the input. If header is gt 0, a strip of that height
// is reserved at the top of internal nodes which are big enough,
// so that the label of the parent stays visible.
func layoutTreemapItems(items []*treemapItem, r treemapRectF, header float64) {
	// sort by weight desc and id asc so that the layout is
	// stable even if the order of the input changes
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].weight != items[j].weight {
			return items[i].weight > items[j].weight
		}
		return items[i].id < items[j].id
	})
	positive := make([]*treemapItem, 0, len(items))
	zero := make([]*treemapItem, 0)
	for _, item := range items {
		if item.weight > 0 {
			positive = append(positive, item)
		} else {
			zero = append(zero, item)
		}
	}
	squarifyTreemapItems(positive, r)
	// zero weight nodes get a zero area rect at the corner of the parent
	for _, item := range zero {
		item.rect = treemapRectF{
			x: r.x + r.w,
			y: r.y + r.h,
		}
	}
	for _, item := range items {
		if len(item.children) != 0 {
			childRect := item.rect
			if header > 0 && childRect.w >= 2*header && childRect.h >= 2*header {
				childRect.y += header
				childRect.h -= header
			}
			layoutTreemapItems(item.children, childRect, header)
		}
	}
}

// layoutTreemap validates the nodes and computes the rect of every node
// for a canvas of the given width and height.
func layoutTreemap(nodes []TreemapNode, width float64, height float64) ([]*treemapItem, error) {
	return layoutTreemapWithHeader(nodes, width, height, 0)
}

// layoutTreemapWithHeader is layoutTreemap with a label header strip
// reserved for internal nodes
func layoutTreemapWithHeader(nodes []TreemapNode, width float64, height float64, header float64) ([]*treemapItem, error) {
	if len(nodes) == 0 {
		return nil, errors.New("The nodes of treemap can not be empty")
	}
	items, err := buildTreemapItems(nodes, 0, 0, make(map[string]struct{}))
	if err != nil {
		return nil, err
	}
	layoutTreemapItems(items, treemapRectF{
		w: width,
		h: height,
	}, header)
	return items, nil
}

// flattenTreemapItems returns all items in depth first order(parents first)
func flattenTreemapItems(items []*treemapItem) []*treemapItem {
	result := make([]*treemapItem, 0, len(items))
	for _, item := range items {
		result = append(result, item)
		result = append(result, flattenTreemapItems(item.children)...)
	}
	return result
}

// treemapLevelColor returns the color of a node, the color is based on the
// series color of the root and blended towards the background color
// as the depth increases, so that the levels are distinguishable.
func treemapLevelColor(theme ColorPalette, rootIndex int, depth int) Color {
	base := theme.GetSeriesColor(rootIndex)
	if depth <= 0 {
		return base
	}
	factor := 0.2 * float64(depth)
	if factor > 0.65 {
		factor = 0.65
	}
	target := theme.GetBackgroundColor()
	blend := func(a, b uint8) uint8 {
		return uint8(math.Round((1-factor)*float64(a) + factor*float64(b)))
	}
	return Color{
		R: blend(base.R, target.R),
		G: blend(base.G, target.G),
		B: blend(base.B, target.B),
		A: 255,
	}
}

type treemapChart struct {
	p   *Painter
	opt *TreemapChartOption
}

type TreemapChartOption struct {
	// The theme
	Theme ColorPalette
	// The font of labels
	Font *truetype.Font
	// The root nodes of the tree, every node must have a unique stable id
	// and a non-negative finite weight
	Nodes []TreemapNode
	// The padding of treemap chart
	Padding Box
	// The option of title
	Title TitleOption
	// The legend option, the default data is the names of the root nodes
	Legend LegendOption
}

// NewTreemapChart returns a treemap chart renderer
func NewTreemapChart(p *Painter, opt TreemapChartOption) *treemapChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &treemapChart{
		p:   p,
		opt: &opt,
	}
}

func (t *treemapChart) Render() (Box, error) {
	opt := t.opt
	// validate the nodes before anything is drawn
	items, err := buildTreemapItems(opt.Nodes, 0, 0, make(map[string]struct{}))
	if err != nil {
		return BoxZero, err
	}
	if len(items) == 0 {
		return BoxZero, errors.New("The nodes of treemap can not be empty")
	}
	legendOption := opt.Legend
	if len(legendOption.Data) == 0 {
		names := make([]string, len(items))
		for index, item := range items {
			names[index] = item.name
		}
		legendOption.Data = names
	}
	renderResult, err := defaultRender(t.p, defaultRenderOption{
		Theme:   opt.Theme,
		Padding: opt.Padding,
		XAxis: XAxisOption{
			Show: FalseFlag(),
		},
		YAxisOptions: []YAxisOption{
			{
				Show: FalseFlag(),
			},
		},
		TitleOption:  opt.Title,
		LegendOption: legendOption,
	})
	if err != nil {
		return BoxZero, err
	}
	seriesPainter := renderResult.seriesPainter
	layoutTreemapItems(items, treemapRectF{
		w: float64(seriesPainter.Width()),
		h: float64(seriesPainter.Height()),
	}, treemapHeaderHeight)
	flatItems := flattenTreemapItems(items)
	theme := opt.Theme
	backgroundColor := theme.GetBackgroundColor()
	// draw the rects first(parents before children)
	for _, item := range flatItems {
		box := item.rect.toBox()
		if box.Width() <= 0 || box.Height() <= 0 {
			continue
		}
		seriesPainter.OverrideDrawingStyle(Style{
			StrokeWidth: 1,
			StrokeColor: backgroundColor,
			FillColor:   treemapLevelColor(theme, item.rootIndex, item.depth),
		})
		seriesPainter.Rect(box)
	}
	// then draw the labels, labels which do not fit into the rect are skipped
	for _, item := range flatItems {
		box := item.rect.toBox()
		if box.Width() <= 0 || box.Height() <= 0 {
			continue
		}
		seriesPainter.OverrideTextStyle(Style{
			FontColor: theme.GetTextColor(),
			FontSize:  labelFontSize,
			Font:      opt.Font,
		})
		textBox := seriesPainter.MeasureText(item.name)
		if textBox.Width() > box.Width()-4 || textBox.Height() > box.Height()-2 {
			continue
		}
		seriesPainter.Text(item.name, box.Left+2, box.Top+textBox.Height())
	}
	return t.p.box, nil
}
