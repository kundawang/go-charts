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
	"regexp"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

type svgCircle struct {
	cx float64
	cy float64
	r  float64
	// rgb fill color
	rgb [3]int
}

var circleReg = regexp.MustCompile(`<circle cx="([\d.]+)" cy="([\d.]+)" r="([\d.]+)"[^>]*fill:rgba\((\d+),(\d+),(\d+)`)

func parseSVGCircles(data []byte) []svgCircle {
	matches := circleReg.FindAllStringSubmatch(string(data), -1)
	list := make([]svgCircle, 0, len(matches))
	for _, m := range matches {
		cx, _ := strconv.ParseFloat(m[1], 64)
		cy, _ := strconv.ParseFloat(m[2], 64)
		r, _ := strconv.ParseFloat(m[3], 64)
		r0, _ := strconv.Atoi(m[4])
		g0, _ := strconv.Atoi(m[5])
		b0, _ := strconv.Atoi(m[6])
		list = append(list, svgCircle{
			cx:  cx,
			cy:  cy,
			r:   r,
			rgb: [3]int{r0, g0, b0},
		})
	}
	return list
}

func newScatterTestPainter(t *testing.T) (*Painter, SeriesList) {
	seriesList := NewScatterSeriesList([][]ScatterPoint{
		{
			{0, 0, 0},
			{5, 5, 10},
			{10, 10, 100},
		},
		{
			{0, 0, 0},
			{5, 5, 50},
		},
	}, []string{"s1", "s2"})
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(t, err)
	return p, seriesList
}

func renderScatterSVG(t *testing.T) (*Painter, *defaultRenderResult, SeriesList, []byte) {
	p, seriesList := newScatterTestPainter(t)
	result, err := defaultRender(p, defaultRenderOption{
		Theme:              defaultTheme,
		Padding:            Box{Top: 20, Right: 20, Bottom: 20, Left: 20},
		SeriesList:         seriesList,
		XAxis:              XAxisOption{},
		YAxisOptions:       []YAxisOption{{}},
		LegendOption:       NewLegendOption([]string{"s1", "s2"}),
		backgroundIsFilled: true,
		valueAxis:          true,
	})
	assert.Nil(t, err)
	_, err = NewScatterChart(p, ScatterChartOption{
		Theme: defaultTheme,
	}).render(result, seriesList.Filter(ChartTypeScatter))
	assert.Nil(t, err)
	buf, err := p.Bytes()
	assert.Nil(t, err)
	return p, result, seriesList, buf
}

// TestScatterChart verifies the fixed sample (0,0)、(5,5)、(10,10) with two
// bubble sizes: point centers, canvas edge containment and series order.
func TestScatterChart(t *testing.T) {
	assert := assert.New(t)
	p, result, _, buf := renderScatterSVG(t)
	circles := parseSVGCircles(buf)
	// 2 legend markers + 5 data points
	assert.Equal(7, len(circles))
	// the first two circles are legend markers, both rendered with the
	// circle icon and their series color
	assert.Equal([3]int{84, 112, 198}, circles[0].rgb)
	assert.Equal([3]int{145, 204, 117}, circles[1].rgb)

	dataCircles := circles[2:]
	// series order: first series has 3 points, second series has 2 points,
	// and the color follows the series index
	s1Color := [3]int{84, 112, 198}
	s2Color := [3]int{145, 204, 117}
	for i := 0; i < 3; i++ {
		assert.Equal(s1Color, dataCircles[i].rgb)
	}
	for i := 3; i < 5; i++ {
		assert.Equal(s2Color, dataCircles[i].rgb)
	}

	// centers of the first series (0,0)、(5,5)、(10,10)
	c00 := dataCircles[0]
	c55 := dataCircles[1]
	c1010 := dataCircles[2]
	// x pixel grows with the x value, y pixel shrinks with the y value
	assert.Less(c00.cx, c55.cx)
	assert.Less(c55.cx, c1010.cx)
	assert.Greater(c00.cy, c55.cy)
	assert.Greater(c55.cy, c1010.cy)
	// the diagonal x==y points are equally spaced on both axes
	dx1 := c55.cx - c00.cx
	dx2 := c1010.cx - c55.cx
	assert.InDelta(float64(dx2), float64(dx1), 1.5)
	dy1 := c00.cy - c55.cy
	dy2 := c55.cy - c1010.cy
	assert.InDelta(float64(dy2), float64(dy1), 1.5)
	// duplicate coordinate (0,0) of the two series shares the same center,
	// both bubbles are still drawn
	assert.Equal(c00.cx, dataCircles[3].cx)
	assert.Equal(c00.cy, dataCircles[3].cy)

	// bubble size: zero/min size uses the default radius, max size maps to 20
	assert.Equal(5.0, c00.r)
	assert.Equal(5.0, c55.r)
	assert.Equal(20.0, c1010.r)
	assert.Equal(5.0, dataCircles[3].r)

	// every bubble's outer edge is contained in the canvas
	width := float64(p.Width())
	height := float64(p.Height())
	for _, c := range dataCircles {
		assert.GreaterOrEqual(c.cx-c.r, 0.0)
		assert.LessOrEqual(c.cx+c.r, width)
		assert.GreaterOrEqual(c.cy-c.r, 0.0)
		assert.LessOrEqual(c.cy+c.r, height)
	}

	// the axis range must reserve the biggest bubble radius on every side
	xr := result.xAxisRange
	yr := result.axisRanges[0]
	radius := result.symbolSizeMapper.maxDiameter() / 2
	assert.True(scatterRangeContains(*xr, 0, 10, radius, xr.size))
	assert.True(scatterRangeContains(yr, 0, 10, radius, yr.size))
}

// TestScatterInvalidData verifies the deterministic handling of null,
// non-finite, duplicate and negative values.
func TestScatterInvalidData(t *testing.T) {
	assert := assert.New(t)
	null := GetNullValue()
	seriesList := SeriesList{
		{
			Type: ChartTypeScatter,
			Name: "s1",
			Data: []SeriesData{
				{XValue: -5, Value: -5, SymbolSize: 0},
				{XValue: -5, Value: -5, SymbolSize: 3}, // duplicate coordinate
				{XValue: 0, Value: null},               // null y is skipped
				{XValue: math.NaN(), Value: 5},         // non-finite x is skipped
				{XValue: 5, Value: math.Inf(1)},        // non-finite y is skipped
				{XValue: 3, Value: 3, SymbolSize: -8},  // negative size falls back
			},
		},
		{
			Type: ChartTypeScatter,
			Name: "s2",
			Data: []SeriesData{
				{XValue: 8, Value: 8, SymbolSize: 40},
			},
		},
	}
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	result, err := defaultRender(p, defaultRenderOption{
		Theme:              defaultTheme,
		Padding:            Box{Top: 20, Right: 20, Bottom: 20, Left: 20},
		SeriesList:         seriesList,
		YAxisOptions:       []YAxisOption{{}},
		LegendOption:       NewLegendOption([]string{"s1", "s2"}),
		backgroundIsFilled: true,
		valueAxis:          true,
	})
	assert.Nil(err)
	_, err = NewScatterChart(p, ScatterChartOption{
		Theme: defaultTheme,
	}).render(result, seriesList)
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	circles := parseSVGCircles(buf)
	// 2 legend markers + 4 valid points (2 duplicated + 1 negative-size + 1)
	assert.Equal(6, len(circles))
	dataCircles := circles[2:]
	// the duplicated coordinate renders two circles at the same center
	assert.Equal(dataCircles[0].cx, dataCircles[1].cx)
	assert.Equal(dataCircles[0].cy, dataCircles[1].cy)
	// negative and zero sizes both use the default radius
	assert.Equal(5.0, dataCircles[0].r)
	assert.Equal(5.0, dataCircles[2].r)
	// all points including negative coordinates stay in the canvas
	for _, c := range dataCircles {
		assert.GreaterOrEqual(c.cx-c.r, 0.0)
		assert.LessOrEqual(c.cx+c.r, float64(p.Width()))
		assert.GreaterOrEqual(c.cy-c.r, 0.0)
		assert.LessOrEqual(c.cy+c.r, float64(p.Height()))
	}
}

// TestScatterAllInvalid verifies that a series without any valid point
// renders a deterministic 0~1 axis instead of panicking.
func TestScatterAllInvalid(t *testing.T) {
	assert := assert.New(t)
	seriesList := NewScatterSeriesList([][]ScatterPoint{
		{{X: 1, Y: math.NaN()}, {X: math.Inf(-1), Y: 2}},
	})
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputPNG,
		Width:  200,
		Height: 200,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	result, err := defaultRender(p, defaultRenderOption{
		Theme:              defaultTheme,
		SeriesList:         seriesList,
		YAxisOptions:       []YAxisOption{{}},
		backgroundIsFilled: true,
		valueAxis:          true,
	})
	assert.Nil(err)
	assert.NotNil(result.xAxisRange)
	// deterministic 0~1 fallback span, rounded to ticks by NewRange
	assert.LessOrEqual(result.xAxisRange.min, 0.0)
	assert.GreaterOrEqual(result.xAxisRange.max, 1.0)
	buf, err := p.Bytes()
	assert.Nil(err)
	assert.NotEmpty(buf)
}

func TestSymbolSizeMapper(t *testing.T) {
	assert := assert.New(t)
	seriesList := NewScatterSeriesList([][]ScatterPoint{
		{{0, 0, 10}, {1, 1, 50}, {2, 2, 100}},
	})
	m := newSymbolSizeMapper(seriesList, 0, 0, 0)
	assert.True(m.enabled)
	assert.Equal(10.0, m.minSize)
	assert.Equal(40.0, m.maxSize)
	assert.Equal(40.0, m.maxDiameter())
	// linear mapping between the min/max size value
	assert.Equal(10.0, m.diameter(10))
	assert.Equal(40.0, m.diameter(100))
	assert.InDelta(23.33, m.diameter(50), 0.01)
	// zero, negative and non-finite values fall back to the default size
	assert.Equal(10.0, m.diameter(0))
	assert.Equal(10.0, m.diameter(-3))
	assert.Equal(10.0, m.diameter(math.NaN()))
	// out of range values are clamped to the diameter boundaries
	assert.Equal(10.0, m.diameter(1))
	assert.Equal(40.0, m.diameter(999))

	// only one distinct positive size: mapping is disabled,
	// every point uses the default symbol size
	single := NewScatterSeriesList([][]ScatterPoint{
		{{0, 0, 0}, {1, 1, 30}},
	})
	m2 := newSymbolSizeMapper(single, 0, 0, 0)
	assert.False(m2.enabled)
	assert.Equal(10.0, m2.diameter(30))
	assert.Equal(10.0, m2.maxDiameter())

	// custom min/max diameters are respected
	m3 := newSymbolSizeMapper(seriesList, 8, 12, 60)
	assert.Equal(12.0, m3.diameter(10))
	assert.Equal(60.0, m3.diameter(100))
	assert.Equal(60.0, m3.maxDiameter())
}

func TestScatterExtents(t *testing.T) {
	assert := assert.New(t)
	null := GetNullValue()
	sl := SeriesList{
		{
			AxisIndex: 0,
			Data: []SeriesData{
				{XValue: -3, Value: -7},
				{XValue: 9, Value: 12, SymbolSize: 20},
				{XValue: math.NaN(), Value: 5},
				{XValue: 2, Value: null},
				{XValue: 1, Value: math.Inf(1), SymbolSize: 8},
			},
		},
	}
	yMax, yMin, xMax, xMin := sl.GetScatterMaxMin(0)
	assert.Equal(12.0, yMax)
	assert.Equal(-7.0, yMin)
	assert.Equal(9.0, xMax)
	assert.Equal(-3.0, xMin)

	maxSize, minSize := sl.GetScatterSizeExtent()
	// both 20 and the 8 of the non-finite-y point are valid size values
	assert.Equal(20.0, maxSize)
	assert.Equal(8.0, minSize)
	// zero/negative/non-finite sizes are ignored
	sl2 := SeriesList{
		{Data: []SeriesData{{SymbolSize: 0}, {SymbolSize: -1}, {SymbolSize: math.NaN()}}},
	}
	maxSize, minSize = sl2.GetScatterSizeExtent()
	assert.Equal(-math.MaxFloat64, maxSize)
	assert.Equal(math.MaxFloat64, minSize)
}

func TestBuildScatterRange(t *testing.T) {
	assert := assert.New(t)
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	})
	assert.Nil(err)
	// normal data keeps nice rounded ticks and contains the bubble edge
	r := buildScatterRange(p, 0, 10, 20, 330, defaultAxisDivideCount)
	assert.True(scatterRangeContains(r, 0, 10, 20, 330))
	assert.Equal(-4.0, r.min)
	assert.Equal(20.0, r.max)

	// a bubble larger than the plot still produces a deterministic range
	// without panicking
	big := buildScatterRange(p, 0, 10, 300, 330, defaultAxisDivideCount)
	assert.True(big.max > big.min)
	assert.True(scatterRangeContains(big, 0, 10, 150, 330))

	// all invalid data falls back to a deterministic 0~1 span
	// (NewRange may round the bounds to nice ticks)
	empty := buildScatterRange(p, math.NaN(), math.NaN(), 5, 330, defaultAxisDivideCount)
	assert.LessOrEqual(empty.min, 0.0)
	assert.GreaterOrEqual(empty.max, 1.0)
	assert.True(empty.max > empty.min)
}

func TestScatterMixError(t *testing.T) {
	assert := assert.New(t)
	_, err := Render(ChartOption{
		Type: ChartOutputPNG,
		SeriesList: SeriesList{
			{Type: ChartTypeScatter, Data: []SeriesData{{XValue: 1, Value: 1}}},
			{Type: ChartTypeLine, Data: NewSeriesDataFromValues([]float64{1, 2})},
		},
	})
	assert.Error(err)
	assert.Equal("Scatter can not mix other charts", err.Error())
}

func TestScatterRenderHelper(t *testing.T) {
	assert := assert.New(t)
	// svg output
	svgPainter, err := ScatterRender([][]ScatterPoint{
		{{0, 0, 0}, {5, 5, 20}, {10, 10, 80}},
	}, []string{"speed"}, SVGTypeOption())
	assert.Nil(err)
	svgBuf, err := svgPainter.Bytes()
	assert.Nil(err)
	assert.Contains(string(svgBuf), "<svg")
	// 1 legend marker + 3 data points
	assert.Equal(4, len(parseSVGCircles(svgBuf)))

	// png output
	pngPainter, err := ScatterRender([][]ScatterPoint{
		{{X: 0, Y: 0}, {X: 5, Y: 5}},
	}, []string{"hit rate"})
	assert.Nil(err)
	pngBuf, err := pngPainter.Bytes()
	assert.Nil(err)
	assert.Equal("PNG", string(pngBuf[1:4]))
}

func TestScatterEChartsJSON(t *testing.T) {
	assert := assert.New(t)
	option := `{
		"type": "svg",
		"width": 600,
		"height": 400,
		"legend": {"data": ["enemy"]},
		"xAxis": [{"type": "value"}],
		"yAxis": [{}],
		"series": [{
			"type": "scatter",
			"name": "enemy",
			"data": [[0, 0, 0], [5, 5, 10], [10, 10, 100]]
		}]
	}`
	buf, err := RenderEChartsToSVG(option)
	assert.Nil(err)
	// 1 legend marker + 3 data points
	circles := parseSVGCircles(buf)
	assert.Equal(4, len(circles))
	// the biggest bubble maps to radius 20
	if assert.NotEmpty(circles) {
		assert.Equal(20.0, circles[len(circles)-1].r)
	}
}
