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
	"github.com/wcharczuk/go-chart/v2/drawing"
)

func newErrorBarSeries(value, lower, upper float64) SeriesList {
	seriesList := NewSeriesListDataFromValues([][]float64{
		{value},
	}, ChartTypeLine)
	seriesList[0].Data[0].LowerBound = NewFloatPoint(lower)
	seriesList[0].Data[0].UpperBound = NewFloatPoint(upper)
	seriesList[0].ErrorBar = NewSeriesErrorBar()
	return seriesList
}

func TestGetErrorBarBounds(t *testing.T) {
	assert := assert.New(t)

	// The bounds are not set
	_, _, ok := SeriesData{Value: 5}.getErrorBarBounds()
	assert.False(ok)

	// Only one of the bounds is set
	_, _, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(3),
	}.getErrorBarBounds()
	assert.False(ok)

	// The value is missing, the error bar must be skipped instead of being
	// connected to the neighbor samples
	_, _, ok = SeriesData{
		Value:      nullValue,
		LowerBound: NewFloatPoint(3),
		UpperBound: NewFloatPoint(8),
	}.getErrorBarBounds()
	assert.False(ok)

	// A non-finite bound is ignored
	_, _, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(math.NaN()),
		UpperBound: NewFloatPoint(8),
	}.getErrorBarBounds()
	assert.False(ok)

	_, _, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(3),
		UpperBound: NewFloatPoint(math.Inf(1)),
	}.getErrorBarBounds()
	assert.False(ok)

	// The null value is not a valid bound
	_, _, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(nullValue),
		UpperBound: NewFloatPoint(8),
	}.getErrorBarBounds()
	assert.False(ok)

	// A normal interval
	lower, upper, ok := SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(3),
		UpperBound: NewFloatPoint(8),
	}.getErrorBarBounds()
	assert.True(ok)
	assert.Equal(3.0, lower)
	assert.Equal(8.0, upper)

	// A reversed interval is normalized
	lower, upper, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(8),
		UpperBound: NewFloatPoint(3),
	}.getErrorBarBounds()
	assert.True(ok)
	assert.Equal(3.0, lower)
	assert.Equal(8.0, upper)

	// A zero width interval is valid
	lower, upper, ok = SeriesData{
		Value:      5,
		LowerBound: NewFloatPoint(5),
		UpperBound: NewFloatPoint(5),
	}.getErrorBarBounds()
	assert.True(ok)
	assert.Equal(5.0, lower)
	assert.Equal(5.0, upper)

	// A negative interval
	lower, upper, ok = SeriesData{
		Value:      -5,
		LowerBound: NewFloatPoint(-8),
		UpperBound: NewFloatPoint(-3),
	}.getErrorBarBounds()
	assert.True(ok)
	assert.Equal(-8.0, lower)
	assert.Equal(-3.0, upper)
}

func TestGetMaxMinWithErrorBar(t *testing.T) {
	assert := assert.New(t)

	seriesList := newErrorBarSeries(5, 3, 8)

	max, min := seriesList.GetMaxMin(0)
	assert.Equal(8.0, max)
	assert.Equal(3.0, min)

	// When the error bar is disabled the bounds do not affect the axis range
	seriesList[0].ErrorBar.Show = FalseFlag()
	max, min = seriesList.GetMaxMin(0)
	assert.Equal(5.0, max)
	assert.Equal(5.0, min)
}

func TestHasErrorBar(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewSeriesListDataFromValues([][]float64{
		{5},
	})
	assert.False(seriesList.hasErrorBar())
	// Bounds alone make the error bar visible
	seriesList[0].Data[0].LowerBound = NewFloatPoint(3)
	seriesList[0].Data[0].UpperBound = NewFloatPoint(8)
	assert.True(seriesList.hasErrorBar())
	// An explicit false flag hides it
	seriesList[0].ErrorBar.Show = FalseFlag()
	assert.False(seriesList.hasErrorBar())
	// Enabling the error bar does not render it when no valid bounds exist
	seriesList[0].ErrorBar = NewSeriesErrorBar()
	seriesList[0].Data[0].LowerBound = nil
	seriesList[0].Data[0].UpperBound = nil
	assert.False(seriesList.hasErrorBar())
}

// errorBarYValues returns the y coordinates of the error bar paths rendered
// with the specified stroke color.
func errorBarYValues(t *testing.T, data []byte, color string) []int {
	t.Helper()
	pattern := regexp.MustCompile(`<path  d="([^"]*)" style="stroke-width:1;stroke:` + regexp.QuoteMeta(color) + `;fill:none"/>`)
	matches := pattern.FindAllStringSubmatch(string(data), -1)
	assert.NotEmpty(t, matches, "no error bar path found")
	yValues := make([]int, 0)
	numberPattern := regexp.MustCompile(`-?\d+`)
	for _, match := range matches {
		numbers := numberPattern.FindAllString(match[1], -1)
		// Every point is a pair of x and y
		assert.Equal(t, 0, len(numbers)%2)
		for i := 1; i < len(numbers); i += 2 {
			y, err := strconv.Atoi(numbers[i])
			assert.Nil(t, err)
			yValues = append(yValues, y)
		}
	}
	return yValues
}

// axisRangeForTest computes the y axis range used by a chart with the same
// option. It also returns the absolute top offset of the series painter.
func axisRangeForTest(t *testing.T, seriesList SeriesList, xAxis XAxisOption) (axisRange, int) {
	t.Helper()
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(t, err)
	result, err := defaultRender(p, defaultRenderOption{
		Theme:      defaultTheme,
		SeriesList: seriesList,
		XAxis:      xAxis,
	})
	assert.Nil(t, err)
	return result.axisRanges[0], result.seriesPainter.box.Top
}

// valueForY returns the value of an absolute canvas y coordinate.
func valueForY(r axisRange, top, y int) float64 {
	ratio := float64(r.size-(y-top)) / float64(r.size)
	return r.min + ratio*(r.max-r.min)
}

func TestErrorBarLineChartAcceptance(t *testing.T) {
	assert := assert.New(t)

	errorBarColor := drawing.Color{R: 255, A: 255}
	xAxis := NewXAxisOption([]string{"A"})
	seriesList := newErrorBarSeries(5, 3, 8)
	seriesList[0].ErrorBar.Color = errorBarColor

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewLineChart(p, LineChartOption{
		SeriesList: seriesList,
		XAxis:      xAxis,
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	yRange, top := axisRangeForTest(t, seriesList, xAxis)
	expectedLowerY := top + yRange.getRestHeight(3)
	expectedUpperY := top + yRange.getRestHeight(8)

	yValues := errorBarYValues(t, data, "rgba(255,0,0,1.0)")
	assert.Contains(yValues, expectedLowerY)
	assert.Contains(yValues, expectedUpperY)
	// The lower bound is below the upper bound on the canvas
	assert.Greater(expectedLowerY, expectedUpperY)

	// The endpoints are exactly on the value of the lower and upper bounds
	// (within the resolution of one pixel of the axis).
	tolerance := (yRange.max - yRange.min) / float64(yRange.size)
	assert.InDelta(3.0, valueForY(yRange, top, expectedLowerY), tolerance)
	assert.InDelta(8.0, valueForY(yRange, top, expectedUpperY), tolerance)
}

func TestErrorBarBarChartAcceptance(t *testing.T) {
	assert := assert.New(t)

	errorBarColor := drawing.Color{R: 255, A: 255}
	xAxis := NewXAxisOption([]string{"A"})
	seriesList := newErrorBarSeries(5, 3, 8)
	seriesList[0].ErrorBar.Color = errorBarColor

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewBarChart(p, BarChartOption{
		SeriesList: seriesList,
		XAxis:      xAxis,
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	yRange, top := axisRangeForTest(t, seriesList, xAxis)
	expectedLowerY := top + yRange.getRestHeight(3)
	expectedUpperY := top + yRange.getRestHeight(8)
	yValues := errorBarYValues(t, data, "rgba(255,0,0,1.0)")
	assert.Contains(yValues, expectedLowerY)
	assert.Contains(yValues, expectedUpperY)
	assert.Greater(expectedLowerY, expectedUpperY)
}

func TestErrorBarDisabledKeepsOutput(t *testing.T) {
	assert := assert.New(t)

	render := func(seriesList SeriesList) string {
		p, err := NewPainter(PainterOptions{
			Type:   ChartOutputSVG,
			Width:  600,
			Height: 400,
		}, PainterThemeOption(defaultTheme))
		assert.Nil(err)
		_, err = NewLineChart(p, LineChartOption{
			SeriesList: seriesList,
			XAxis:      NewXAxisOption([]string{"Mon", "Tue"}),
		}).Render()
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		return string(data)
	}

	baseline := NewSeriesListDataFromValues([][]float64{
		{5, 6},
	}, ChartTypeLine)

	// The bounds are set but the error bar is disabled explicitly
	withBounds := NewSeriesListDataFromValues([][]float64{
		{5, 6},
	}, ChartTypeLine)
	withBounds[0].Data[0].LowerBound = NewFloatPoint(3)
	withBounds[0].Data[0].UpperBound = NewFloatPoint(8)
	withBounds[0].Data[1].LowerBound = NewFloatPoint(4)
	withBounds[0].Data[1].UpperBound = NewFloatPoint(9)
	withBounds[0].ErrorBar.Show = FalseFlag()

	assert.Equal(render(baseline), render(withBounds))

	// Bounds make the error bar visible, which changes the output
	withBounds[0].ErrorBar.Show = nil
	assert.NotEqual(render(baseline), render(withBounds))
}

func TestErrorBarMissingValueNotConnected(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewSeriesListDataFromValues([][]float64{
		{5, 6},
	}, ChartTypeLine)
	seriesList[0].ErrorBar = NewSeriesErrorBar()
	seriesList[0].ErrorBar.Color = drawing.Color{R: 255, A: 255}
	seriesList[0].Data[1].LowerBound = NewFloatPoint(4)
	seriesList[0].Data[1].UpperBound = NewFloatPoint(9)

	xAxis := NewXAxisOption([]string{"Mon", "Tue"})
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewLineChart(p, LineChartOption{
		SeriesList: seriesList,
		XAxis:      xAxis,
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	// Only one error bar is rendered, the item without bounds is skipped
	pattern := regexp.MustCompile(`style="stroke-width:1;stroke:rgba\(255,0,0,1.0\);fill:none"`)
	assert.Equal(3, len(pattern.FindAll(data, -1)))
}

func TestErrorBarInvertedInterval(t *testing.T) {
	assert := assert.New(t)

	render := func(lower, upper float64) []int {
		xAxis := NewXAxisOption([]string{"A"})
		seriesList := newErrorBarSeries(5, lower, upper)
		seriesList[0].ErrorBar.Color = drawing.Color{R: 255, A: 255}
		p, err := NewPainter(PainterOptions{
			Type:   ChartOutputSVG,
			Width:  600,
			Height: 400,
		}, PainterThemeOption(defaultTheme))
		assert.Nil(err)
		_, err = NewLineChart(p, LineChartOption{
			SeriesList: seriesList,
			XAxis:      xAxis,
		}).Render()
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		return errorBarYValues(t, data, "rgba(255,0,0,1.0)")
	}

	normal := render(3, 8)
	inverted := render(8, 3)
	assert.Equal(normal, inverted)
}

func TestErrorBarZeroWidthInterval(t *testing.T) {
	assert := assert.New(t)

	seriesList := newErrorBarSeries(5, 5, 5)
	seriesList[0].ErrorBar.Color = drawing.Color{R: 255, A: 255}
	xAxis := NewXAxisOption([]string{"A"})
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewLineChart(p, LineChartOption{
		SeriesList: seriesList,
		XAxis:      xAxis,
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	yRange, top := axisRangeForTest(t, seriesList, xAxis)
	expectedY := top + yRange.getRestHeight(5)
	yValues := errorBarYValues(t, data, "rgba(255,0,0,1.0)")
	// A zero width interval is a single cap instead of an interval line
	assert.Equal([]int{expectedY, expectedY}, yValues)
}

func TestErrorBarNegativeValue(t *testing.T) {
	assert := assert.New(t)

	xAxis := NewXAxisOption([]string{"A"})
	seriesList := newErrorBarSeries(-5, -8, -3)
	seriesList[0].ErrorBar.Color = drawing.Color{R: 255, A: 255}
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewLineChart(p, LineChartOption{
		SeriesList: seriesList,
		XAxis:      xAxis,
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	yRange, top := axisRangeForTest(t, seriesList, xAxis)
	yValues := errorBarYValues(t, data, "rgba(255,0,0,1.0)")
	assert.Contains(yValues, top+yRange.getRestHeight(-8))
	assert.Contains(yValues, top+yRange.getRestHeight(-3))
	// The negative range is included by the axis
	assert.LessOrEqual(yRange.min, -8.0)
	assert.GreaterOrEqual(yRange.max, -3.0)
}

func TestErrorBarPainter(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  100,
		Height: 100,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	painter := NewErrorBarPainter(p)
	painter.Add(errorBarRenderOption{
		StrokeColor: drawing.Color{R: 255, A: 255},
		Items: []errorBarItem{
			{
				X:      50,
				LowerY: 80,
				UpperY: 20,
			},
			{
				X:      20,
				LowerY: 50,
				UpperY: 50,
			},
		},
	})
	_, err = painter.Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	// The interval line and the two end caps
	assert.Contains(string(data), `<path  d="M 50 20
L 50 80" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
	assert.Contains(string(data), `<path  d="M 46 20
L 54 20" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
	assert.Contains(string(data), `<path  d="M 46 80
L 54 80" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
	// The zero width interval is a single cap
	assert.Contains(string(data), `<path  d="M 16 50
L 24 50" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
}

func TestErrorBarPainterCapWidthAndStrokeWidth(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  100,
		Height: 100,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	painter := NewErrorBarPainter(p)
	painter.Add(errorBarRenderOption{
		StrokeColor: drawing.Color{R: 255, A: 255},
		CapWidth:    4,
		StrokeWidth: 2,
		Items: []errorBarItem{
			{
				X:      50,
				LowerY: 80,
				UpperY: 20,
			},
		},
	})
	_, err = painter.Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	assert.Contains(string(data), `<path  d="M 48 20
L 52 20" style="stroke-width:2;stroke:rgba(255,0,0,1.0);fill:none"/>`)
}

func TestErrorBarPainterClamp(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  100,
		Height: 100,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	painter := NewErrorBarPainter(p)
	painter.Add(errorBarRenderOption{
		StrokeColor: drawing.Color{R: 255, A: 255},
		CapWidth:    4,
		Items: []errorBarItem{
			{
				X:      50,
				LowerY: 120,
				UpperY: -20,
			},
		},
	})
	_, err = painter.Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)

	// Out of range bounds are clipped to the drawing area
	assert.Contains(string(data), `<path  d="M 50 0
L 50 100" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
	assert.Contains(string(data), `<path  d="M 48 0
L 52 0" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
	assert.Contains(string(data), `<path  d="M 48 100
L 52 100" style="stroke-width:1;stroke:rgba(255,0,0,1.0);fill:none"/>`)
}

func TestNewSeriesErrorBar(t *testing.T) {
	assert := assert.New(t)

	errorBar := NewSeriesErrorBar()
	assert.True(*errorBar.Show)
	assert.Equal(0, errorBar.CapWidth)

	errorBar = NewSeriesErrorBar(12)
	assert.True(*errorBar.Show)
	assert.Equal(12, errorBar.CapWidth)

	seriesColor := drawing.Color{R: 1, G: 2, B: 3, A: 255}
	assert.Equal(seriesColor, SeriesErrorBar{}.getColor(seriesColor))
	errorBar.Color = drawing.Color{R: 4, G: 5, B: 6, A: 255}
	assert.Equal(errorBar.Color, errorBar.getColor(seriesColor))
}

func TestErrorBarRenderViaOption(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewSeriesListDataFromValues([][]float64{
		{5},
	}, ChartTypeLine)
	seriesList[0].Data[0].LowerBound = NewFloatPoint(3)
	seriesList[0].Data[0].UpperBound = NewFloatPoint(8)

	render := func(opts ...OptionFunc) string {
		p, err := Render(ChartOption{
			Type:       ChartOutputSVG,
			SeriesList: seriesList,
			XAxis:      NewXAxisOption([]string{"A"}),
		}, opts...)
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		return string(data)
	}

	// Bounds make the error bar visible
	withBounds := render()
	assert.Contains(withBounds, `stroke-width:1;stroke:rgba(84,112,198,1.0);fill:none`)
	assert.Contains(withBounds, "L 314 323")

	// The explicit option enables the error bar too
	withOption := render(ErrorBarOptionFunc(0))
	assert.Contains(withOption, `stroke-width:1;stroke:rgba(84,112,198,1.0);fill:none`)

	// Bounds are not present, the option alone does not render anything
	noBounds := NewSeriesListDataFromValues([][]float64{
		{5},
	}, ChartTypeLine)
	p, err := Render(ChartOption{
		Type:       ChartOutputSVG,
		SeriesList: noBounds,
		XAxis:      NewXAxisOption([]string{"A"}),
	}, ErrorBarOptionFunc(0))
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	// Only the series line is rendered (stroke width 2), no error bar (width 1)
	assert.NotContains(string(data), `stroke-width:1;stroke:rgba(84,112,198,1.0);fill:none`)
}

func TestErrorBarWithSeriesLabel(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewSeriesListDataFromValues([][]float64{
		{5, 6},
	}, ChartTypeLine)
	for index := range seriesList[0].Data {
		seriesList[0].Data[index].LowerBound = NewFloatPoint(float64(3 + index))
		seriesList[0].Data[index].UpperBound = NewFloatPoint(float64(8 + index))
	}
	seriesList[0].ErrorBar = NewSeriesErrorBar()
	seriesList[0].Label.Show = true

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)
	_, err = NewLineChart(p, LineChartOption{
		SeriesList: seriesList,
		XAxis:      NewXAxisOption([]string{"A", "B"}),
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	// The label of the series value is still rendered
	assert.Contains(string(data), ">5<")
	assert.Contains(string(data), ">6<")
}

func TestErrorBarMixedLineAndBar(t *testing.T) {
	assert := assert.New(t)

	lineSeries := NewSeriesFromValues([]float64{5}, ChartTypeLine)
	lineSeries.Data[0].LowerBound = NewFloatPoint(3)
	lineSeries.Data[0].UpperBound = NewFloatPoint(8)
	lineSeries.ErrorBar = NewSeriesErrorBar()

	barSeries := NewSeriesFromValues([]float64{6}, ChartTypeBar)
	barSeries.Data[0].LowerBound = NewFloatPoint(4)
	barSeries.Data[0].UpperBound = NewFloatPoint(9)
	barSeries.ErrorBar = NewSeriesErrorBar()

	p, err := Render(ChartOption{
		Type:       ChartOutputSVG,
		SeriesList: SeriesList{lineSeries, barSeries},
		XAxis:      NewXAxisOption([]string{"A"}),
	})
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	// The error bars of both series are rendered with their own series color
	assert.Contains(string(data), "stroke:rgba(84,112,198,1.0);fill:none")
	assert.Contains(string(data), "stroke:rgba(145,204,117,1.0);fill:none")
}
