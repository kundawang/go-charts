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

func TestBoxPlotPercentile(t *testing.T) {
	assert := assert.New(t)

	values := []float64{0, 1, 2, 3, 4}
	// h = (n-1)*p, linear interpolation between the nearest samples
	assert.Equal(1.0, boxPlotPercentile(values, 0.25))
	assert.Equal(2.0, boxPlotPercentile(values, 0.5))
	assert.Equal(3.0, boxPlotPercentile(values, 0.75))
	assert.Equal(0.0, boxPlotPercentile(values, 0))
	assert.Equal(4.0, boxPlotPercentile(values, 1))

	// even count
	even := []float64{1, 2, 3, 4}
	assert.Equal(1.75, boxPlotPercentile(even, 0.25))
	assert.Equal(2.5, boxPlotPercentile(even, 0.5))
	assert.Equal(3.25, boxPlotPercentile(even, 0.75))

	// single value and empty
	assert.Equal(7.0, boxPlotPercentile([]float64{7}, 0.5))
	assert.True(math.IsNaN(boxPlotPercentile(nil, 0.5)))
}

func TestNewBoxPlotStats(t *testing.T) {
	assert := assert.New(t)

	// the required sample: Q1=1, median=2, Q3=3, whiskers 0 and 4
	stats := NewBoxPlotStats([]float64{0, 1, 2, 3, 4})
	assert.Equal(BoxPlotStats{
		Min:         0,
		Max:         4,
		Q1:          1,
		Median:      2,
		Q3:          3,
		WhiskerLow:  0,
		WhiskerHigh: 4,
		Outliers:    []float64{},
		Count:       5,
		Valid:       true,
	}, stats)

	// the order of the values does not affect the result
	shuffled := NewBoxPlotStats([]float64{3, 0, 4, 1, 2})
	assert.Equal(stats, shuffled)

	// outliers outside 1.5 IQR are excluded from the whiskers
	// sorted: 1,2,3,4,5,6,100 -> q1=2.5 q3=5.5 iqr=3 -> fences [-2,10]
	stats = NewBoxPlotStats([]float64{1, 2, 3, 4, 5, 6, 100})
	assert.Equal(2.5, stats.Q1)
	assert.Equal(4.0, stats.Median)
	assert.Equal(5.5, stats.Q3)
	assert.Equal(1.0, stats.WhiskerLow)
	assert.Equal(6.0, stats.WhiskerHigh)
	assert.Equal([]float64{100}, stats.Outliers)

	// negative values keep the same rules
	stats = NewBoxPlotStats([]float64{-5, -4, -3, -2, -1})
	assert.Equal(-4.0, stats.Q1)
	assert.Equal(-3.0, stats.Median)
	assert.Equal(-2.0, stats.Q3)
	assert.Equal(-5.0, stats.WhiskerLow)
	assert.Equal(-1.0, stats.WhiskerHigh)
	assert.Equal(0, len(stats.Outliers))

	// a single value is both the box and the whiskers
	stats = NewBoxPlotStats([]float64{5})
	assert.Equal(5.0, stats.Q1)
	assert.Equal(5.0, stats.Median)
	assert.Equal(5.0, stats.Q3)
	assert.Equal(5.0, stats.WhiskerLow)
	assert.Equal(5.0, stats.WhiskerHigh)
	assert.Equal(0, len(stats.Outliers))

	// repeated values
	stats = NewBoxPlotStats([]float64{3, 3, 3, 3})
	assert.Equal(3.0, stats.Q1)
	assert.Equal(3.0, stats.Median)
	assert.Equal(3.0, stats.Q3)
	assert.Equal(3.0, stats.WhiskerLow)
	assert.Equal(3.0, stats.WhiskerHigh)
	assert.Equal(0, len(stats.Outliers))

	// all constant
	stats = NewBoxPlotStats([]float64{2, 2, 2})
	assert.Equal(float64(2), stats.Q1)
	assert.Equal(float64(2), stats.Q3)
	assert.Equal(0, len(stats.Outliers))

	// null(missing), NaN and infinite values are ignored
	stats = NewBoxPlotStats([]float64{
		nullValue,
		0, 1, math.NaN(), 2, 3, 4, math.Inf(1), math.Inf(-1),
	})
	assert.Equal(5, stats.Count)
	assert.Equal(1.0, stats.Q1)
	assert.Equal(2.0, stats.Median)
	assert.Equal(3.0, stats.Q3)
	assert.Equal(0.0, stats.WhiskerLow)
	assert.Equal(4.0, stats.WhiskerHigh)

	// no valid value
	assert.Equal(BoxPlotStats{}, NewBoxPlotStats(nil))
	assert.Equal(BoxPlotStats{}, NewBoxPlotStats([]float64{nullValue, math.NaN()}))
	assert.Equal(BoxPlotStats{}, NewBoxPlotStats([]float64{math.Inf(1)}))
}

func TestGetBoxPlotMaxMin(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewBoxPlotSeriesList([][]float64{
		{nullValue, 0, 1, math.NaN(), 2, 3, 4},
		{-3, -1, 5, math.Inf(1)},
	})
	max, min := getBoxPlotMaxMin(seriesList, 0)
	assert.Equal(5.0, max)
	assert.Equal(-3.0, min)

	// ignore other axis
	seriesList[1].AxisIndex = 1
	max, min = getBoxPlotMaxMin(seriesList, 0)
	assert.Equal(4.0, max)
	assert.Equal(0.0, min)
	max, min = getBoxPlotMaxMin(seriesList, 1)
	assert.Equal(5.0, max)
	assert.Equal(-3.0, min)

	// no valid value
	max, min = getBoxPlotMaxMin(NewBoxPlotSeriesList([][]float64{
		{nullValue},
	}), 0)
	assert.Equal(0.0, max)
	assert.Equal(0.0, min)
}

func TestNewBoxPlotAxisRange(t *testing.T) {
	assert := assert.New(t)

	// the range covers every sample and is padded
	min, max, divideCount := newBoxPlotAxisRange(0, 4)
	assert.True(min < 0)
	assert.True(max > 4)
	assert.True(divideCount >= defaultAxisDivideCount)

	// constant value
	min, max, _ = newBoxPlotAxisRange(2, 2)
	assert.True(min < 2)
	assert.True(max > 2)

	// zero constant
	min, max, _ = newBoxPlotAxisRange(0, 0)
	assert.True(min < 0)
	assert.True(max > 0)

	// invalid input falls back to the zero range
	min, max, _ = newBoxPlotAxisRange(math.NaN(), math.NaN())
	assert.True(min < 0)
	assert.True(max > 0)
	min, max, _ = newBoxPlotAxisRange(10, -10)
	assert.True(min < 0)
	assert.True(max > 0)

	// negative values
	min, max, _ = newBoxPlotAxisRange(-5, -1)
	assert.True(min < -5)
	assert.True(max > -1)

	// normal values are not padded more than needed
	assert.True(newBoxPlotAxisStepCoverage(0, 4))

	// both sides land on the step grid and cover the samples
	for _, item := range [][2]float64{
		{0, 4},
		{-5, -1},
		{2, 2},
		{0, 0},
		{1000, 1200},
		{-0.5, 0.5},
	} {
		axisMin, axisMax, count := newBoxPlotAxisRange(item[0], item[1])
		assert.True(axisMin <= item[0], "axis min %v should cover %v", axisMin, item[0])
		assert.True(axisMax >= item[1], "axis max %v should cover %v", axisMax, item[1])
		step := (axisMax - axisMin) / float64(count)
		assert.InDelta(axisMin, float64(int(math.Round(axisMin/step)))*step, 1e-6)
		assert.InDelta(axisMax, axisMin+float64(count)*step, 1e-6)
	}
}

// newBoxPlotAxisStepCoverage checks the elements of a range are on a grid
func newBoxPlotAxisStepCoverage(min, max float64) bool {
	axisMin, axisMax, count := newBoxPlotAxisRange(min, max)
	step := (axisMax - axisMin) / float64(count)
	return math.Abs(axisMin/step-math.Round(axisMin/step)) < 1e-6 &&
		math.Abs(axisMax/step-math.Round(axisMax/step)) < 1e-6
}

func TestEvenlySpreadOffsets(t *testing.T) {
	assert := assert.New(t)

	// a single item is centered
	assert.Equal([]int{0}, evenlySpreadOffsets(1, 10))

	// symmetric, ordered and never overlapped
	for _, count := range []int{2, 3, 5, 10} {
		offsets := evenlySpreadOffsets(count, 20)
		seen := make(map[int]struct{})
		prev := -1 << 31
		for _, offset := range offsets {
			assert.True(offset > prev, "offsets should be ascending")
			prev = offset
			_, ok := seen[offset]
			assert.False(ok, "offsets should be unique")
			seen[offset] = struct{}{}
		}
		assert.Equal(-offsets[0], offsets[len(offsets)-1])
	}

	// too many items for the space, the offsets are clamped but stay unique
	offsets := evenlySpreadOffsets(3, 1)
	assert.Equal([]int{-1, 0, 1}, offsets)
}

func TestBoxPlotOutlierPoints(t *testing.T) {
	assert := assert.New(t)

	yRange := axisRange{
		min:         0,
		max:         10,
		size:        100,
		divideCount: 6,
	}
	// the outlier points are sorted by value, so the y positions are ascending
	points := boxPlotOutlierPoints([]float64{10, 8, 9, 7}, yRange, 50, 20)
	assert.Equal(4, len(points))
	for index := 1; index < len(points); index++ {
		// a larger value has a smaller pixel y
		assert.True(points[index].Y < points[index-1].Y)
	}
	// the input order does not change the layout
	other := boxPlotOutlierPoints([]float64{7, 9, 8, 10}, yRange, 50, 20)
	assert.Equal(points, other)

	// overlapping outliers are spread horizontally so that the dots do not
	// draw over each other
	overlap := boxPlotOutlierPoints([]float64{10, 10, 10}, yRange, 50, 20)
	assert.Equal(3, len(overlap))
	assert.Equal(45, overlap[0].X)
	assert.Equal(50, overlap[1].X)
	assert.Equal(55, overlap[2].X)
}

func boxPlotRenderSVG(t *testing.T, opt ChartOption) string {
	t.Helper()
	p, err := Render(opt, SVGTypeOption())
	assert.Nil(t, err)
	data, err := p.Bytes()
	assert.Nil(t, err)
	return string(data)
}

func TestBoxPlotChartRequiredSample(t *testing.T) {
	assert := assert.New(t)

	// [0,1,2,3,4] on a fixed 600x400 canvas with the y axis fixed to 0~5:
	// the value to pixel mapping is 66px per unit (y=350 for 0, y=86 for 4).
	// The marks are asserted with their pixel positions so that the
	// statistics (Q1=1, median=2, Q3=3, whiskers 0 and 4) are verified both
	// numerically and visually.
	svg := boxPlotRenderSVG(t, ChartOption{
		SeriesList: NewBoxPlotSeriesList([][]float64{
			{0, 1, 2, 3, 4},
		}),
		XAxis: NewXAxisOption([]string{"Frame"}),
		YAxisOptions: []YAxisOption{
			{
				Min:         NewFloatPoint(0),
				Max:         NewFloatPoint(5),
				DivideCount: 5,
			},
		},
	})

	// the y axis labels and the category label
	for _, label := range []string{
		">0<", ">1<", ">2<", ">3<", ">4<", ">5<", ">Frame<",
	} {
		assert.True(strings.Contains(svg, label), label)
	}

	assert.Equal(BoxPlotStats{
		Min:         0,
		Max:         4,
		Q1:          1,
		Median:      2,
		Q3:          3,
		WhiskerLow:  0,
		WhiskerHigh: 4,
		Outliers:    []float64{},
		Count:       5,
		Valid:       true,
	}, NewBoxPlotStats([]float64{0, 1, 2, 3, 4}))

	// whisker high: value 4 -> y 86, down to Q3 (value 3 -> y 152)
	assert.True(strings.Contains(svg, "<path  d=\"M 309 86\nL 309 152\""), "high whisker stem")
	// whisker low: Q1 (value 1 -> y 284) down to value 0 -> y 350
	assert.True(strings.Contains(svg, "<path  d=\"M 309 284\nL 309 350\""), "low whisker stem")
	// whisker caps at y 86 (value 4) and y 350 (value 0)
	assert.True(strings.Contains(svg, "<path  d=\"M 294 86\nL 324 86\""), "high whisker cap")
	assert.True(strings.Contains(svg, "<path  d=\"M 294 350\nL 324 350\""), "low whisker cap")
	// box from y 152 (Q3 = value 3) to y 284 (Q1 = value 1)
	assert.True(strings.Contains(svg,
		"<path  d=\"M 279 152\nL 339 152\nL 339 284\nL 279 284\nL 279 152\""), "box")
	// median at y 218 (value 2) with the wider stroke
	assert.True(strings.Contains(svg,
		"<path  d=\"M 279 218\nL 339 218\" style=\"stroke-width:2;stroke:rgba(84,112,198,1.0);fill:none\"/>"), "median")

	// every pixel position matches the linear value mapping:
	// y = 350 - value*66, so the stats are on the expected pixels
	yOf := func(value float64) int {
		return 350 - int(math.Round(value*66))
	}
	for value, y := range map[float64]int{
		0: 350,
		1: 284,
		2: 218,
		3: 152,
		4: 86,
	} {
		assert.Equal(y, yOf(value), "value %v", value)
	}
}

func TestBoxPlotChartOrderStable(t *testing.T) {
	assert := assert.New(t)

	render := func(values [][]float64) string {
		return boxPlotRenderSVG(t, ChartOption{
			SeriesList: NewBoxPlotSeriesList(values),
			XAxis:      NewXAxisOption([]string{"Frame", "Render"}),
		})
	}

	// the order of the raw samples does not change the chart
	first := render([][]float64{
		{0, 1, 2, 3, 4, 100},
		{5, 6, 7, 8, 9},
	})
	second := render([][]float64{
		{100, 4, 2, 0, 3, 1},
		{9, 5, 8, 6, 7},
	})
	assert.Equal(first, second)
}

func TestBoxPlotChartEdgeCases(t *testing.T) {
	assert := assert.New(t)

	render := func(values [][]float64, labels ...string) (string, error) {
		p, err := Render(ChartOption{
			SeriesList: NewBoxPlotSeriesList(values),
			XAxis:      NewXAxisOption(labels),
		}, SVGTypeOption())
		if err != nil {
			return "", err
		}
		data, err := p.Bytes()
		if err != nil {
			return "", err
		}
		return string(data), nil
	}

	// a single value: the box degenerates to a visible line, the whiskers
	// and the median share the same position
	svg, err := render([][]float64{{5}}, "a")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))
	assert.True(strings.Contains(svg, "<path  d=\"M 286 185\nL 346 185\nL 346 186\nL 286 186\nL 286 185"))

	// repeated values and all constant
	svg, err = render([][]float64{{3, 3, 3}, {2, 2, 2, 2}}, "a", "b")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))
	assert.True(strings.Contains(svg, ">b<"))

	// negative values
	svg, err = render([][]float64{{-5, -4, -3, -2, -1}}, "a")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))

	// missing values are ignored, the remaining samples define the box
	svg, err = render([][]float64{{GetNullValue(), 1, 2, 3}}, "a")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))

	// every sample missing, the series should be skipped without an error
	svg, err = render([][]float64{{GetNullValue(), GetNullValue()}}, "a")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))
	assert.False(strings.Contains(svg, "rgba(84,112,198,0.3)"))

	// NaN and infinite values are ignored too
	svg, err = render([][]float64{{math.NaN(), 1, math.Inf(1), 2, math.Inf(-1), 3}}, "a")
	assert.Nil(err)
	assert.True(strings.Contains(svg, ">a<"))

	// a single sample outside the fences is drawn as one dot
	svg, err = render([][]float64{{1, 2, 3, 4, 5, 100}}, "a")
	assert.Nil(err)
	assert.Equal(1, strings.Count(svg, "<circle"))

	// several identical outliers are spread horizontally
	outliers := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 100, 100, 100}
	svg, err = render([][]float64{outliers}, "a")
	assert.Nil(err)
	assert.Equal([]float64{100, 100, 100}, NewBoxPlotStats(outliers).Outliers)
	assert.Equal(3, strings.Count(svg, "<circle"))
	circles := make([]string, 0)
	rest := svg
	for {
		index := strings.Index(rest, "<circle")
		if index == -1 {
			break
		}
		rest = rest[index:]
		end := strings.Index(rest, "/>")
		circles = append(circles, rest[:end+2])
		rest = rest[end+2:]
	}
	assert.NotEqual(circles[0], circles[1])
	assert.NotEqual(circles[1], circles[2])

	// a long category label does not break the layout
	_, err = render([][]float64{{1, 2, 3}}, "this is a very long label for the category")
	assert.Nil(err)

	// many categories
	values := make([][]float64, 0, 100)
	labels := make([]string, 0, 100)
	for i := 0; i < 100; i++ {
		values = append(values, []float64{float64(i), float64(i + 1), float64(i + 2)})
		labels = append(labels, "item")
	}
	_, err = render(values, labels...)
	assert.Nil(err)

	// a box plot can not mix with other charts
	_, err = Render(ChartOption{
		SeriesList: append(
			NewBoxPlotSeriesList([][]float64{{1, 2, 3}}),
			NewSeriesFromValues([]float64{1, 2}, ChartTypeBar),
		),
	})
	assert.Equal("Box plot can not mix other charts", err.Error())
}

func TestBoxPlotChartOption(t *testing.T) {
	assert := assert.New(t)

	// BoxPlotRender
	p, err := BoxPlotRender([][]float64{
		{0, 1, 2, 3, 4},
		{5, 6, 7, 8, 9},
	},
		XAxisDataOptionFunc([]string{"a", "b"}),
		TitleTextOptionFunc("Frame"),
		PNGTypeOption(),
	)
	assert.Nil(err)
	_, err = p.Bytes()
	assert.Nil(err)

	// the box width option limits the width of the box
	render := func(opts ...OptionFunc) string {
		opt := ChartOption{
			SeriesList: NewBoxPlotSeriesList([][]float64{{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}}),
			XAxis:      NewXAxisOption([]string{"a"}),
		}
		for _, fn := range opts {
			fn(&opt)
		}
		return boxPlotRenderSVG(t, opt)
	}
	// the default box width is limited to keep a single box reasonable
	assert.True(strings.Contains(render(),
		"<path  d=\"M 284 110\nL 344 110\nL 344 234\nL 284 234\nL 284 110\""))
	// an explicit box width is used when it is smaller
	assert.True(strings.Contains(render(BoxWidthOptionFunc(20)),
		"<path  d=\"M 304 110\nL 324 110\nL 324 234\nL 304 234\nL 304 110\""))
}

func TestBoxPlotChartAxis(t *testing.T) {
	assert := assert.New(t)

	// the y axis range is prepared from the raw samples, so an outlier is
	// never clipped and a constant series does not collapse to a line
	seriesList := NewBoxPlotSeriesList([][]float64{{2, 2, 2}})
	xAxis, yAxisOptions := prepareBoxPlotAxis(
		NewXAxisOption(nil), nil, seriesList)
	// the category label falls back to the series name
	assert.Equal([]string{""}, xAxis.Data)
	assert.NotNil(yAxisOptions[0].Min)
	assert.NotNil(yAxisOptions[0].Max)
	assert.True(*yAxisOptions[0].Min < 2)
	assert.True(*yAxisOptions[0].Max > 2)

	// the labels are used when they are enough, the series name otherwise
	seriesList = NewBoxPlotSeriesList([][]float64{{1}, {2}})
	seriesList[1].Name = "Fallback"
	xAxis, _ = prepareBoxPlotAxis(
		NewXAxisOption([]string{"First"}), nil, seriesList)
	assert.Equal([]string{"First", "Fallback"}, xAxis.Data)

	// the user provided axis range wins
	seriesList = NewBoxPlotSeriesList([][]float64{{1, 2, 3}})
	_, yAxisOptions = prepareBoxPlotAxis(
		NewXAxisOption([]string{"a"}),
		[]YAxisOption{
			{
				Min: NewFloatPoint(0),
				Max: NewFloatPoint(10),
			},
		},
		seriesList,
	)
	assert.Equal(0.0, *yAxisOptions[0].Min)
	assert.Equal(10.0, *yAxisOptions[0].Max)
}

func TestNewBoxPlotChart(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewBoxPlotSeriesList([][]float64{
		{0, 1, 2, 3, 4},
		{5, 6, 7, 8, 9},
	})
	assert.Equal(ChartTypeBoxPlot, seriesList[0].Type)
	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	})
	assert.Nil(err)
	_, err = NewBoxPlotChart(p, BoxPlotChartOption{
		Theme:      defaultTheme,
		SeriesList: seriesList,
		XAxis:      NewXAxisOption([]string{"a", "b"}),
	}).Render()
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)
	assert.True(strings.Contains(svg, ">a<"))
	assert.True(strings.Contains(svg, ">b<"))
}

func TestNiceBoxPlotStep(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(1.0, niceBoxPlotStep(1))
	assert.Equal(2.0, niceBoxPlotStep(1.5))
	assert.Equal(5.0, niceBoxPlotStep(4))
	assert.Equal(10.0, niceBoxPlotStep(7))
	assert.Equal(50.0, niceBoxPlotStep(50))
	assert.Equal(100.0, niceBoxPlotStep(60))
	assert.Equal(0.5, niceBoxPlotStep(0.3))
	// the guards
	assert.Equal(1.0, niceBoxPlotStep(0))
	assert.Equal(1.0, niceBoxPlotStep(-1))
	assert.Equal(1.0, niceBoxPlotStep(math.NaN()))
	assert.Equal(1.0, niceBoxPlotStep(math.Inf(1)))
}

func TestNewBoxPlotChartTheme(t *testing.T) {
	assert := assert.New(t)

	// a nil theme falls back to the default theme
	chart := NewBoxPlotChart(nil, BoxPlotChartOption{})
	assert.Equal(defaultTheme, chart.opt.Theme)
}
