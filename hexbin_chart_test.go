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

// TestHexBinBinning verifies the acceptance case:
// two points at the same coordinate and one far point produce exactly two
// non-empty cells with counts 2 and 1, and the grid center is recoverable.
func TestHexBinBinning(t *testing.T) {
	assert := assert.New(t)

	radius := 10.0
	xScale := hexLinearScale{min: 0, max: 500, size: 500}
	yScale := hexLinearScale{min: 0, max: 400, size: 400}

	points := []HexPoint{
		{X: 100, Y: 100},
		{X: 100, Y: 100},
		{X: 400, Y: 150},
	}
	cells := hexBin(points, xScale, yScale, radius)
	assert.Equal(2, len(cells))

	countDict := map[int]int{}
	for _, cell := range cells {
		countDict[cell.count]++
		// the center recovered from the axial coordinate must map back
		// to the same cell, which guarantees a consistent grid
		qf := (math.Sqrt(3)/3*cell.cx - 1.0/3*cell.cy) / radius
		rf := (2.0 / 3 * cell.cy) / radius
		q, r := hexRound(qf, rf)
		assert.Equal(cell.q, q)
		assert.Equal(cell.r, r)
	}
	assert.Equal(1, countDict[2])
	assert.Equal(1, countDict[1])
}

// TestHexBinDuplicatePoints verifies repeated points always aggregate into
// a single cell regardless of their position.
func TestHexBinDuplicatePoints(t *testing.T) {
	assert := assert.New(t)

	radius := 8.0
	xScale := hexLinearScale{min: -100, max: 100, size: 300}
	yScale := hexLinearScale{min: -100, max: 100, size: 300}

	// negative coordinates and a large number of duplicate points
	points := make([]HexPoint, 50)
	for index := range points {
		points[index] = HexPoint{X: -42.5, Y: 17.25}
	}
	cells := hexBin(points, xScale, yScale, radius)
	assert.Equal(1, len(cells))
	assert.Equal(50, cells[0].count)
}

// TestHexBinNonFiniteAndEmpty verifies non-finite values are skipped and
// empty / fully invalid input never produces a cell.
func TestHexBinNonFiniteAndEmpty(t *testing.T) {
	assert := assert.New(t)

	xScale := hexLinearScale{min: 0, max: 100, size: 200}
	yScale := hexLinearScale{min: 0, max: 100, size: 200}
	radius := 10.0

	assert.Equal(0, len(hexBin(nil, xScale, yScale, radius)))
	assert.Equal(0, len(hexBin([]HexPoint{}, xScale, yScale, radius)))

	invalid := []HexPoint{
		{X: math.NaN(), Y: 1},
		{X: 1, Y: math.Inf(1)},
		{X: math.Inf(-1), Y: math.NaN()},
	}
	assert.Equal(0, len(hexBin(invalid, xScale, yScale, radius)))

	mixed := append(invalid, HexPoint{X: 10, Y: 10}, HexPoint{X: 10, Y: 10})
	cells := hexBin(mixed, xScale, yScale, radius)
	assert.Equal(1, len(cells))
	assert.Equal(2, cells[0].count)
}

// TestHexBinGridBoundary verifies points on the canvas boundary are clamped
// and binned instead of overflowing the grid.
func TestHexBinGridBoundary(t *testing.T) {
	assert := assert.New(t)

	xScale := hexLinearScale{min: 0, max: 100, size: 200}
	yScale := hexLinearScale{min: 0, max: 100, size: 200}
	radius := 10.0

	// values outside the data range must be clamped rather than discarded
	points := []HexPoint{
		{X: -50, Y: -50},
		{X: 150, Y: 150},
		{X: 0, Y: 0},
		{X: 100, Y: 100},
	}
	cells := hexBin(points, xScale, yScale, radius)
	assert.True(len(cells) >= 2)
	for _, cell := range cells {
		assert.True(cell.count >= 1)
		// every center should stay within the painter area
		assert.True(cell.cx >= -radius && cell.cx <= float64(xScale.size)+radius)
		assert.True(cell.cy >= -radius && cell.cy <= float64(yScale.size)+radius)
	}
}

// TestHexBinCanvasResize verifies the same data keeps stable binning counts
// when the canvas is resized.
func TestHexBinCanvasResize(t *testing.T) {
	assert := assert.New(t)

	points := []HexPoint{
		{X: 1, Y: 1}, {X: 1, Y: 1}, {X: 1, Y: 1},
		{X: 9, Y: 9}, {X: 9, Y: 9},
		{X: 5, Y: 5},
	}
	countOf := func(cells []hexCell) map[int]int {
		dict := map[int]int{}
		for _, cell := range cells {
			dict[cell.count]++
		}
		return dict
	}

	smallCells := hexBin(points,
		hexLinearScale{min: 0, max: 10, size: 200},
		hexLinearScale{min: 0, max: 10, size: 200}, 10)
	largeCells := hexBin(points,
		hexLinearScale{min: 0, max: 10, size: 600},
		hexLinearScale{min: 0, max: 10, size: 600}, 30)
	// radius grows proportionally with the canvas, so the aggregation result
	// stays identical
	assert.Equal(countOf(smallCells), countOf(largeCells))
	assert.Equal(3, len(smallCells))
}

func TestHexLinearScaleClamp(t *testing.T) {
	assert := assert.New(t)

	scale := hexLinearScale{min: 10, max: 20, size: 100}
	assert.Equal(0.0, scale.getPixel(5))
	assert.Equal(100.0, scale.getPixel(25))
	assert.Equal(50.0, scale.getPixel(15))

	// degenerate range returns the middle position
	degenerate := hexLinearScale{min: 3, max: 3, size: 80}
	assert.Equal(40.0, degenerate.getPixel(3))
}

func TestInterpolateHexColor(t *testing.T) {
	assert := assert.New(t)

	stops := []hexColorStop{
		{offset: 0, color: Color{R: 0, G: 0, B: 0, A: 255}},
		{offset: 1, color: Color{R: 100, G: 200, B: 255, A: 255}},
	}
	assert.Equal(Color{R: 0, G: 0, B: 0, A: 255}, interpolateHexColor(stops, 0))
	assert.Equal(Color{R: 100, G: 200, B: 255, A: 255}, interpolateHexColor(stops, 1))
	assert.Equal(Color{R: 50, G: 100, B: 128, A: 255}, interpolateHexColor(stops, 0.5))
	// an offset aligned exactly with a stop must return that stop rather
	// than interpolating against the final stop
	multiStops := []hexColorStop{
		{offset: 0, color: Color{R: 0, G: 0, B: 0, A: 255}},
		{offset: 0.5, color: Color{R: 50, G: 100, B: 150, A: 255}},
		{offset: 1, color: Color{R: 100, G: 200, B: 255, A: 255}},
	}
	assert.Equal(Color{R: 50, G: 100, B: 150, A: 255}, interpolateHexColor(multiStops, 0.5))
	// out of range t is clamped instead of overflowing
	assert.Equal(Color{R: 0, G: 0, B: 0, A: 255}, interpolateHexColor(stops, -1))
	assert.Equal(Color{R: 100, G: 200, B: 255, A: 255}, interpolateHexColor(stops, 2))
}

// TestInterpolateHexColorNoWrap verifies a decreasing color channel can not
// wrap around through the uint8 cast (a regression test for purple/green
// artifacts generated between adjacent sequential scale stops).
func TestInterpolateHexColorNoWrap(t *testing.T) {
	assert := assert.New(t)

	stops := []hexColorStop{
		{offset: 0, color: Color{R: 244, G: 109, B: 67, A: 255}},
		{offset: 1, color: Color{R: 165, G: 0, B: 38, A: 255}},
	}
	for index := 0; index <= 100; index++ {
		tv := float64(index) / 100
		color := interpolateHexColor(stops, tv)
		// every channel must stay within the two stop values
		assert.True(color.R >= 165 && color.R <= 244)
		assert.True(color.G <= 109)
		assert.True(color.B >= 38 && color.B <= 67)
	}
	// the very first step must be a near-orange color, not a wrapped blue/green
	first := interpolateHexColor(stops, 0.01)
	assert.True(first.R > first.G && first.R > first.B)
}

func TestGetValidPoints(t *testing.T) {
	assert := assert.New(t)

	points := []HexPoint{
		{X: -3, Y: 8},
		{X: 2, Y: -1},
		{X: math.NaN(), Y: 5},
		{X: 4, Y: math.Inf(1)},
	}
	valid, minX, maxX, minY, maxY := getValidPoints(points)
	assert.Equal(2, len(valid))
	assert.Equal(-3.0, minX)
	assert.Equal(2.0, maxX)
	assert.Equal(-1.0, minY)
	assert.Equal(8.0, maxY)

	// fully invalid input yields neutral bounds
	invalid := []HexPoint{{X: math.NaN(), Y: math.NaN()}}
	valid2, _, _, _, _ := getValidPoints(invalid)
	assert.Equal(0, len(valid2))
}

// TestHexBinRender verifies the full render pipeline produces hexagons and a
// color legend for both svg and png outputs.
func TestHexBinRender(t *testing.T) {
	assert := assert.New(t)

	points := []HexPoint{
		{X: 1, Y: 1}, {X: 1, Y: 1},
		{X: 8, Y: 8},
		{X: 4, Y: 5},
	}
	t.Run("svg", func(t *testing.T) {
		p, err := HexBinRender(points,
			HexBinWidthOptionFunc(600),
			HexBinHeightOptionFunc(400),
			HexRadiusOptionFunc(16),
		)
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		svg := string(data)
		assert.True(strings.HasPrefix(svg, "<svg"))
		// each non-empty cell renders a six-vertex hexagon path,
		// every hexagon path contains exactly five "L" line segments
		hexPathCount := 0
		for _, segment := range strings.Split(svg, "<path ") {
			if strings.Count(segment, "L ") == 5 {
				hexPathCount++
			}
		}
		assert.Equal(3, hexPathCount)
		// the color legend bar with checkable count labels is rendered
		assert.Contains(svg, "540")
		assert.Contains(svg, ">0<")
	})

	t.Run("png", func(t *testing.T) {
		p, err := NewHexBinChart(HexBinChartOption{
			Type:      ChartOutputPNG,
			Points:    points,
			Width:     600,
			Height:    400,
			HexRadius: 16,
		})
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		// PNG signature
		assert.Equal([]byte{0x89, 0x50, 0x4e, 0x47}, data[:4])
	})

	t.Run("custom color scale", func(t *testing.T) {
		p, err := HexBinRender(points,
			HexColorScaleOptionFunc([]Color{
				parseColor("#ffffff"),
				parseColor("#000000"),
			}),
		)
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		assert.NotEmpty(data)
	})
}

// TestHexBinRenderEmpty verifies empty input still renders axes without error.
func TestHexBinRenderEmpty(t *testing.T) {
	assert := assert.New(t)

	p, err := HexBinRender(nil)
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)
	assert.True(strings.HasPrefix(svg, "<svg"))
	// no hexagon path is generated for empty input
	for _, segment := range strings.Split(svg, "<path ") {
		assert.NotEqual(5, strings.Count(segment, "L "))
	}
}

// TestHexBinRenderNonFinite verifies non-finite input does not break render.
func TestHexBinRenderNonFinite(t *testing.T) {
	assert := assert.New(t)

	points := []HexPoint{
		{X: math.NaN(), Y: 1},
		{X: 1, Y: math.Inf(1)},
		{X: 2, Y: 2},
	}
	p, err := HexBinRender(points)
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	assert.NotEmpty(data)
}

// TestNewHexPoints verifies the [][2]float64 helper.
func TestNewHexPoints(t *testing.T) {
	assert := assert.New(t)

	points := NewHexPoints([][2]float64{{1, 2}, {3, 4}})
	assert.Equal(2, len(points))
	assert.Equal(HexPoint{X: 1, Y: 2}, points[0])
	assert.Equal(HexPoint{X: 3, Y: 4}, points[1])
}

// TestHexPointVertices verifies the hexagon vertex geometry.
func TestHexPointVertices(t *testing.T) {
	assert := assert.New(t)

	vertices := hexPointVertices(100, 100, 10)
	assert.Equal(6, len(vertices))
	// pointy-top: the first vertex is above the center
	assert.Equal(100, vertices[0].X)
	assert.Equal(90, vertices[0].Y)
	// the bottom vertex is below the center
	assert.Equal(100, vertices[3].X)
	assert.Equal(110, vertices[3].Y)
}
