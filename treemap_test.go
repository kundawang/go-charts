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
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func findTreemapItem(items []*treemapItem, id string) *treemapItem {
	for _, item := range items {
		if item.id == id {
			return item
		}
		if child := findTreemapItem(item.children, id); child != nil {
			return child
		}
	}
	return nil
}

func treemapRectMap(items []*treemapItem) map[string]treemapRectF {
	result := make(map[string]treemapRectF)
	for _, item := range flattenTreemapItems(items) {
		result[item.id] = item.rect
	}
	return result
}

func assertTreemapRectsValid(assert *assert.Assertions, items []*treemapItem, parent treemapRectF) {
	for _, item := range items {
		// the rect of every node is inside the rect of its parent
		assert.True(parent.contains(item.rect), "rect of %s should be inside parent", item.id)
		assert.True(item.rect.w >= 0 && item.rect.h >= 0, "rect of %s should not be negative", item.id)
		// the rects of siblings do not overlap
		for _, other := range items {
			if other == item {
				continue
			}
			overlapW := math.Min(item.rect.x+item.rect.w, other.rect.x+other.rect.w) - math.Max(item.rect.x, other.rect.x)
			overlapH := math.Min(item.rect.y+item.rect.h, other.rect.y+other.rect.h) - math.Max(item.rect.y, other.rect.y)
			assert.True(overlapW <= 1e-6 || overlapH <= 1e-6, "rect of %s and %s should not overlap", item.id, other.id)
		}
		assertTreemapRectsValid(assert, item.children, item.rect)
	}
}

func TestTreemapLayoutAreaRatio(t *testing.T) {
	assert := assert.New(t)
	// two leaves with weight 4 and 2 under a fixed parent
	items, err := layoutTreemap([]TreemapNode{
		{
			ID:   "root",
			Name: "root",
			Children: []TreemapNode{
				{ID: "a", Value: 4},
				{ID: "b", Value: 2},
			},
		},
	}, 600, 400)
	assert.Nil(err)
	root := findTreemapItem(items, "root")
	a := findTreemapItem(items, "a")
	b := findTreemapItem(items, "b")
	// the area ratio should be 2:1
	assert.InDelta(2.0, a.rect.area()/b.rect.area(), 1e-9)
	// the total area of the children should not exceed the parent rect
	assert.True(a.rect.area()+b.rect.area() <= root.rect.area()+1e-6)
	// the children should be inside the parent and should not overlap
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})
	// the int boxes used for rendering keep the same properties
	rootBox := root.rect.toBox()
	aBox := a.rect.toBox()
	bBox := b.rect.toBox()
	assert.True(aBox.Left >= rootBox.Left && aBox.Top >= rootBox.Top &&
		aBox.Right <= rootBox.Right && aBox.Bottom <= rootBox.Bottom)
	assert.True(bBox.Left >= rootBox.Left && bBox.Top >= rootBox.Top &&
		bBox.Right <= rootBox.Right && bBox.Bottom <= rootBox.Bottom)
	assert.True(aBox.Right <= bBox.Left || bBox.Right <= aBox.Left ||
		aBox.Bottom <= bBox.Top || bBox.Bottom <= aBox.Top)
	// the area ratio of the int boxes should still be close to 2:1
	assert.InDelta(2.0, float64(aBox.Width()*aBox.Height())/float64(bBox.Width()*bBox.Height()), 0.05)
}

func TestTreemapLayoutOrderStable(t *testing.T) {
	assert := assert.New(t)
	orders := [][]TreemapNode{
		{
			{ID: "a", Value: 1},
			{ID: "b", Value: 3},
			{ID: "c", Value: 2},
			{ID: "d", Value: 2},
		},
		{
			{ID: "d", Value: 2},
			{ID: "c", Value: 2},
			{ID: "b", Value: 3},
			{ID: "a", Value: 1},
		},
		{
			{ID: "b", Value: 3},
			{ID: "a", Value: 1},
			{ID: "d", Value: 2},
			{ID: "c", Value: 2},
		},
	}
	var first map[string]treemapRectF
	for _, nodes := range orders {
		items, err := layoutTreemap(nodes, 600, 400)
		assert.Nil(err)
		rects := treemapRectMap(items)
		if first == nil {
			first = rects
			continue
		}
		// the layout should be the same whatever the input order is
		assert.Equal(first, rects)
	}
}

func TestTreemapLayoutZeroWeight(t *testing.T) {
	assert := assert.New(t)
	items, err := layoutTreemap([]TreemapNode{
		{ID: "a", Value: 4},
		{ID: "b", Value: 0},
		{ID: "c", Value: 2},
	}, 600, 400)
	assert.Nil(err)
	b := findTreemapItem(items, "b")
	// a zero weight node gets a zero area rect
	assert.Equal(float64(0), b.rect.area())
	// the other nodes are not affected by the zero weight node
	a := findTreemapItem(items, "a")
	c := findTreemapItem(items, "c")
	assert.InDelta(2.0, a.rect.area()/c.rect.area(), 1e-9)
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})

	// all zero weights should also produce a stable result
	items, err = layoutTreemap([]TreemapNode{
		{ID: "a", Value: 0},
		{ID: "b", Value: 0},
	}, 600, 400)
	assert.Nil(err)
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})
}

func TestTreemapLayoutErrors(t *testing.T) {
	assert := assert.New(t)
	// empty nodes
	_, err := layoutTreemap(nil, 600, 400)
	assert.NotNil(err)
	// empty id
	_, err = layoutTreemap([]TreemapNode{{Value: 1}}, 600, 400)
	assert.NotNil(err)
	// duplicated id, including duplicated id in different levels
	_, err = layoutTreemap([]TreemapNode{
		{ID: "a", Value: 1},
		{ID: "a", Value: 2},
	}, 600, 400)
	assert.NotNil(err)
	_, err = layoutTreemap([]TreemapNode{
		{
			ID:       "a",
			Children: []TreemapNode{{ID: "a", Value: 1}},
		},
	}, 600, 400)
	assert.NotNil(err)
	// invalid weights
	for _, value := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		_, err = layoutTreemap([]TreemapNode{{ID: "a", Value: value}}, 600, 400)
		assert.NotNil(err)
	}
}

func TestTreemapLayoutDeepAndTiny(t *testing.T) {
	assert := assert.New(t)
	// deep nesting
	deep := TreemapNode{ID: "leaf", Value: 1}
	for i := 0; i < 20; i++ {
		deep = TreemapNode{
			ID:       strings.Repeat("d", i+1),
			Children: []TreemapNode{deep},
		}
	}
	items, err := layoutTreemap([]TreemapNode{deep}, 600, 400)
	assert.Nil(err)
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})

	// tiny nodes beside huge nodes
	items, err = layoutTreemap([]TreemapNode{
		{ID: "huge", Value: 1e6},
		{ID: "tiny", Value: 1},
		{ID: "small", Value: 10},
	}, 600, 400)
	assert.Nil(err)
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})
	huge := findTreemapItem(items, "huge")
	tiny := findTreemapItem(items, "tiny")
	assert.True(huge.rect.area() > tiny.rect.area())
}

func TestTreemapLayoutScaling(t *testing.T) {
	assert := assert.New(t)
	nodes := []TreemapNode{
		{
			ID: "root",
			Children: []TreemapNode{
				{ID: "a", Value: 4},
				{ID: "b", Value: 2},
				{ID: "c", Value: 3},
			},
		},
	}
	small, err := layoutTreemap(nodes, 300, 200)
	assert.Nil(err)
	big, err := layoutTreemap(nodes, 600, 400)
	assert.Nil(err)
	smallRects := treemapRectMap(small)
	bigRects := treemapRectMap(big)
	// scaling the canvas should scale every rect proportionally
	for id, r := range smallRects {
		r2 := bigRects[id]
		assert.InDelta(r.x*2, r2.x, 1e-6, id)
		assert.InDelta(r.y*2, r2.y, 1e-6, id)
		assert.InDelta(r.w*2, r2.w, 1e-6, id)
		assert.InDelta(r.h*2, r2.h, 1e-6, id)
	}
}

func TestTreemapLayoutWithHeader(t *testing.T) {
	assert := assert.New(t)
	// the header strip reserved for the labels of internal nodes
	// should not break the containment and non-overlap properties
	items, err := layoutTreemapWithHeader([]TreemapNode{
		{
			ID: "root",
			Children: []TreemapNode{
				{ID: "a", Value: 4},
				{ID: "b", Value: 2},
				{
					ID: "c",
					Children: []TreemapNode{
						{ID: "c1", Value: 1},
						{ID: "c2", Value: 3},
					},
				},
			},
		},
	}, 600, 400, treemapHeaderHeight)
	assert.Nil(err)
	assertTreemapRectsValid(assert, items, treemapRectF{w: 600, h: 400})
	// the area ratio of the two leaves should still be 2:1
	a := findTreemapItem(items, "a")
	b := findTreemapItem(items, "b")
	assert.InDelta(2.0, a.rect.area()/b.rect.area(), 1e-9)
}

func TestTreemapChartRender(t *testing.T) {
	assert := assert.New(t)
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewTreemapChart(p, TreemapChartOption{
		Title: TitleOption{
			Text: "Treemap",
		},
		Nodes: []TreemapNode{
			{
				ID:   "src",
				Name: "src",
				Children: []TreemapNode{
					{ID: "src/main.go", Name: "main.go", Value: 4},
					{ID: "src/util.go", Name: "util.go", Value: 2},
					{
						ID:   "src/charts",
						Name: "charts",
						Children: []TreemapNode{
							{ID: "src/charts/pie.go", Name: "pie.go", Value: 3},
							{ID: "src/charts/bar.go", Name: "bar.go", Value: 1},
						},
					},
				},
			},
			{
				ID:    "assets",
				Name:  "assets",
				Value: 5,
			},
		},
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	content := string(data)
	// the labels and the legend should be rendered
	assert.True(strings.Contains(content, "<svg"))
	assert.True(strings.Contains(content, ">main.go</text>"))
	assert.True(strings.Contains(content, ">assets</text>"))
	assert.True(strings.Contains(content, ">src</text>"))

	// invalid input should return an error and other chart types are not affected
	p, err = NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	})
	assert.Nil(err)
	_, err = NewTreemapChart(p, TreemapChartOption{
		Nodes: []TreemapNode{
			{ID: "a", Value: -1},
		},
	}).Render()
	assert.NotNil(err)
}
