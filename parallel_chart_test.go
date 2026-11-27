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
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

var parallelPathRegexp = regexp.MustCompile(`<path\s+d="([^"]*)"`)
var parallelLinePointRegexp = regexp.MustCompile(`([ML]) (-?\d+) (-?\d+)`)

// parallelLineList returns every straight line of the rendered svg. The axis
// and tick paths are one pixel wide, the background path is skipped.
func parallelLineList(svg string) []string {
	lineList := make([]string, 0)
	for _, match := range parallelPathRegexp.FindAllStringSubmatch(svg, -1) {
		d := match[1]
		if strings.Contains(d, "Z") || !strings.Contains(d, "L") {
			continue
		}
		// The background is the only path that covers the whole canvas
		if strings.Contains(d, "L 600") {
			continue
		}
		lineList = append(lineList, d)
	}
	return lineList
}

// getParallelSeriesPoints returns the points of the series polyline (the path
// drawn with the default stroke width).
func getParallelSeriesPoints(svg string) [][]Point {
	result := make([][]Point, 0)
	pathRegexp := regexp.MustCompile(`<path\s+d="([^"]*)" style="stroke-width:2;[^"]*fill:none"`)
	for _, match := range pathRegexp.FindAllStringSubmatch(svg, -1) {
		if strings.TrimSpace(match[1]) == "" {
			continue
		}
		points := make([]Point, 0)
		for _, pointMatch := range parallelLinePointRegexp.FindAllStringSubmatch(match[1], -1) {
			x, _ := strconv.Atoi(pointMatch[2])
			y, _ := strconv.Atoi(pointMatch[3])
			points = append(points, Point{X: x, Y: y})
		}
		result = append(result, points)
	}
	return result
}

func TestNewParallelIndicators(t *testing.T) {
	assert := assert.New(t)

	// one value list: max value
	assert.Equal([]ParallelIndicator{
		{Name: "a", Min: 0, Max: 10},
		{Name: "b", Min: 0, Max: 20},
	}, NewParallelIndicators([]string{"a", "b"}, []float64{10, 20}))

	// two value lists: min and max
	assert.Equal([]ParallelIndicator{
		{Name: "a", Min: -5, Max: 10},
		{Name: "b", Min: 1, Max: 20},
	}, NewParallelIndicators([]string{"a", "b"}, []float64{-5, 1}, []float64{10, 20}))

	// length mismatch
	assert.Nil(NewParallelIndicators([]string{"a", "b"}, []float64{10}))
	assert.Nil(NewParallelIndicators([]string{"a"}, []float64{0}, []float64{1, 2}))
	// too many value lists
	assert.Nil(NewParallelIndicators([]string{"a"}, []float64{0}, []float64{1}, []float64{2}))

	assert.Equal([]ParallelIndicator{
		{Name: "a", Min: 0, Max: 0},
	}, NewParallelIndicatorsFromRanges([]string{"a"}, []float64{0}, []float64{0}))
	assert.Nil(NewParallelIndicatorsFromRanges([]string{"a", "b"}, []float64{0}, []float64{0, 1}))
}

func TestResolveParallelDimensions(t *testing.T) {
	assert := assert.New(t)

	seriesList := SeriesList{
		NewSeriesFromValues([]float64{2, 20, 5}, ChartTypeParallel),
		NewSeriesFromValues([]float64{8, 10, 5}, ChartTypeParallel),
	}
	// the range is derived from the data when there is no indicator
	dimensions := resolveParallelDimensions(nil, seriesList)
	assert.Equal([]parallelDimension{
		{min: 2, max: 8},
		{min: 10, max: 20},
		// constant dimension
		{min: 5, max: 5},
	}, dimensions)

	// explicit range
	dimensions = resolveParallelDimensions([]ParallelIndicator{
		{Name: "a", Min: -10, Max: 10},
	}, seriesList)
	assert.Equal([]parallelDimension{
		{name: "a", min: -10, max: 10},
	}, dimensions)

	// a zero min/max means the range is not configured
	dimensions = resolveParallelDimensions([]ParallelIndicator{
		{Name: "a"},
	}, seriesList)
	assert.Equal([]parallelDimension{
		{name: "a", min: 2, max: 8},
	}, dimensions)

	// more dimensions than values of the series
	dimensions = resolveParallelDimensions(nil, SeriesList{
		NewSeriesFromValues([]float64{1}, ChartTypeParallel),
		NewSeriesFromValues([]float64{1, 2, 3, 4}, ChartTypeParallel),
	})
	assert.Len(dimensions, 4)
	assert.Equal(parallelDimension{min: 4, max: 4}, dimensions[3])
}

func TestGetParallelValuePercent(t *testing.T) {
	assert := assert.New(t)

	percent, ok := getParallelValuePercent(0, 0, 10)
	assert.True(ok)
	assert.Equal(0.0, percent)

	percent, ok = getParallelValuePercent(5, 0, 10)
	assert.True(ok)
	assert.Equal(0.5, percent)

	percent, ok = getParallelValuePercent(10, 0, 10)
	assert.True(ok)
	assert.Equal(1.0, percent)

	// out of range values are clamped
	percent, _ = getParallelValuePercent(-5, 0, 10)
	assert.Equal(0.0, percent)
	percent, _ = getParallelValuePercent(15, 0, 10)
	assert.Equal(1.0, percent)

	// negative values
	percent, _ = getParallelValuePercent(-5, -10, 10)
	assert.Equal(0.25, percent)

	// reversed range flips the direction
	percent, _ = getParallelValuePercent(0, 10, 0)
	assert.Equal(1.0, percent)
	percent, _ = getParallelValuePercent(10, 10, 0)
	assert.Equal(0.0, percent)

	// constant dimension is placed in the middle
	percent, ok = getParallelValuePercent(5, 5, 5)
	assert.True(ok)
	assert.Equal(0.5, percent)

	// missing or non-finite values
	_, ok = getParallelValuePercent(nullValue, 0, 10)
	assert.False(ok)
	_, ok = getParallelValuePercent(math.NaN(), 0, 10)
	assert.False(ok)
	_, ok = getParallelValuePercent(math.Inf(1), 0, 10)
	assert.False(ok)
	_, ok = getParallelValuePercent(math.Inf(-1), 0, 10)
	assert.False(ok)
}

func TestParallelTickTexts(t *testing.T) {
	assert := assert.New(t)

	texts := parallelTickTexts(parallelDimension{min: 0, max: 10}, 2, nil)
	assert.Equal([]string{"0", "5", "10"}, texts)

	// reversed range
	texts = parallelTickTexts(parallelDimension{min: 10, max: 0}, 2, nil)
	assert.Equal([]string{"10", "5", "0"}, texts)

	// constant dimension has one tick
	texts = parallelTickTexts(parallelDimension{min: 5, max: 5}, 4, nil)
	assert.Equal([]string{"5"}, texts)
}

func TestParallelChartCoordinates(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	// The range of all three dimensions is 0..10, the record is (0, 5, 10).
	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				0,
				5,
				10,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicatorsFromRanges(
			[]string{"move", "attack", "defense"},
			[]float64{0, 0, 0},
			[]float64{10, 10, 10},
		),
	}).Render()
	assert.Nil(err)

	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	lines := getParallelSeriesPoints(svg)
	assert.Len(lines, 1)
	assert.Len(lines[0], 3)

	first, middle, last := lines[0][0], lines[0][1], lines[0][2]
	// The axes are evenly distributed on the canvas
	assert.Equal(29, first.X)
	assert.Equal(300, middle.X)
	assert.Equal(571, last.X)
	// The value 0 is at the bottom, 5 in the middle and 10 at the top
	assert.Equal(358, first.Y)
	assert.Equal(191, middle.Y)
	assert.Equal(24, last.Y)
	assert.Equal((first.Y+last.Y)/2, middle.Y)

	// Each axis has 5 ticks (with the default divide count 4), and the labels
	// of the dimensions are the indicator names.
	assert.Contains(svg, ">move<")
	assert.Contains(svg, ">attack<")
	assert.Contains(svg, ">defense<")
	assert.Contains(svg, ">2.5<")
	assert.Contains(svg, ">7.5<")

	// Three vertical axes and five horizontal ticks on every axis
	verticalCount := 0
	horizontalCount := 0
	for _, line := range parallelLineList(svg) {
		points := parallelLinePointRegexp.FindAllStringSubmatch(line, -1)
		if len(points) != 2 {
			continue
		}
		x0, _ := strconv.Atoi(points[0][2])
		x1, _ := strconv.Atoi(points[1][2])
		if x0 == x1 {
			verticalCount++
		} else {
			horizontalCount++
		}
	}
	assert.Equal(3, verticalCount)
	assert.Equal(15, horizontalCount)
}

func TestParallelChartMissingValue(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				0,
				nullValue,
				10,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicatorsFromRanges(
			[]string{"move", "attack", "defense"},
			[]float64{0, 0, 0},
			[]float64{10, 10, 10},
		),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	points := getParallelSeriesPoints(svg)
	// The missing value breaks the line into two separate segments: the first
	// axis and the last axis are never joined together.
	assert.Len(points, 2)
	assert.Len(points[0], 1)
	assert.Len(points[1], 1)
	assert.Equal(Point{X: 29, Y: 358}, points[0][0])
	assert.Equal(Point{X: 571, Y: 24}, points[1][0])

	// Neither segment contains a line join, so the missing value can not be
	// connected to any other point or record.
	seriesPaths := regexp.MustCompile(`<path\s+d="([^"]*)" style="stroke-width:2;[^"]*fill:none"`).
		FindAllStringSubmatch(svg, -1)
	assert.Len(seriesPaths, 2)
	for _, path := range seriesPaths {
		assert.NotContains(path[1], "L")
	}
}

func TestParallelChartValueOutsideRange(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				-100,
				100,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicatorsFromRanges(
			[]string{"move", "attack"},
			[]float64{0, 0},
			[]float64{10, 10},
		),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)

	points := getParallelSeriesPoints(string(buf))
	assert.Len(points, 1)
	// Values below the minimum are at the bottom, values above the maximum at
	// the top.
	assert.Equal(358, points[0][0].Y)
	assert.Equal(24, points[0][1].Y)
}

func TestParallelChartConstantDimension(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				5,
				1,
			},
			{
				5,
				2,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicatorsFromRanges(
			[]string{"constant", "variable"},
			[]float64{5, 0},
			[]float64{5, 3},
		),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	points := getParallelSeriesPoints(svg)
	assert.Len(points, 2)
	// The constant dimension has the same (middle) y value for every record
	assert.Equal(points[0][0], points[1][0])
	assert.Equal((24+358)/2, points[0][0].Y)
}

func TestParallelChartSingleDimension(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				5,
			},
			{
				8,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicators([]string{"only"}, []float64{10}),
		Legend:             NewLegendOption([]string{"first", "second"}),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	points := getParallelSeriesPoints(svg)
	assert.Len(points, 2)
	assert.Len(points[0], 1)
	// A single dimension is drawn in the middle of the plot area
	assert.Equal(points[0][0].X, points[1][0].X)
	// The single axis is placed in the middle of the plot area
	assert.InDelta(300, points[0][0].X, 10)
}

func TestParallelChartNonFiniteValue(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				math.NaN(),
				math.Inf(1),
				5,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicatorsFromRanges(
			[]string{"a", "b", "c"},
			[]float64{0, 0, 0},
			[]float64{10, 10, 10},
		),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	points := getParallelSeriesPoints(svg)
	// Non-finite values are treated as missing values, so only the finite
	// value of the last axis is drawn.
	assert.Len(points, 1)
	assert.Len(points[0], 1)
	assert.Equal(191, points[0][0].Y)
}

func TestParallelChartColor(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList: NewSeriesListDataFromValues([][]float64{
			{
				0,
				10,
			},
			{
				10,
				0,
			},
		}, ChartTypeParallel),
		ParallelIndicators: NewParallelIndicators([]string{"a", "b"}, []float64{10, 10}),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)

	// The color of a record follows the series index, which is the same as
	// the order of the legend.
	assert.Contains(svg, "stroke-width:2;stroke:rgba(84,112,198,1.0)")
	assert.Contains(svg, "stroke-width:2;stroke:rgba(145,204,117,1.0)")
	assert.Equal(defaultTheme.GetSeriesColor(0), parseColor("#5470c6"))
}

func TestParallelRender(t *testing.T) {
	assert := assert.New(t)

	p, err := ParallelRender([][]float64{
		{
			0,
			5,
			10,
		},
	},
		SVGTypeOption(),
		WidthOptionFunc(600),
		HeightOptionFunc(400),
		TitleTextOptionFunc("Parallel"),
		LegendLabelsOptionFunc([]string{"record"}),
		ParallelIndicatorOptionFunc([]string{
			"move",
			"attack",
			"defense",
		}, []float64{0, 0, 0}, []float64{10, 10, 10}),
	)
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)
	assert.Contains(svg, ">Parallel<")
	assert.Contains(svg, ">record<")
	assert.Contains(svg, ">move<")
	assert.Contains(svg, ">defense<")
}

func TestParallelChartMixError(t *testing.T) {
	assert := assert.New(t)

	_, err := Render(ChartOption{
		SeriesList: SeriesList{
			NewSeriesFromValues([]float64{1, 2}, ChartTypeParallel),
			NewSeriesFromValues([]float64{1, 2}, ChartTypeLine),
		},
	})
	assert.NotNil(err)
	assert.Equal("Parallel can not mix other charts", err.Error())
}

func TestRadarChartUnchangedByParallel(t *testing.T) {
	assert := assert.New(t)

	// The radar indicator and the series type of a radar chart are not
	// affected by the parallel chart.
	indicators := NewRadarIndicators([]string{"a", "b", "c"}, []float64{1, 2, 3})
	assert.Equal([]RadarIndicator{
		{Name: "a", Max: 1},
		{Name: "b", Max: 2},
		{Name: "c", Max: 3},
	}, indicators)

	p, err := RadarRender([][]float64{
		{
			1,
			2,
			3,
		},
	}, SVGTypeOption(), WidthOptionFunc(600), HeightOptionFunc(400),
		RadarIndicatorOptionFunc([]string{"a", "b", "c"}, []float64{5, 5, 5}))
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	assert.Contains(string(buf), "L")
}

func TestParallelChartSeriesLabel(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	seriesList := NewSeriesListDataFromValues([][]float64{
		{
			0,
			5,
		},
	}, ChartTypeParallel)
	seriesList[0].Label = SeriesLabel{
		Show: true,
	}
	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList:         seriesList,
		ParallelIndicators: NewParallelIndicators([]string{"a", "b"}, []float64{10, 10}),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)
	assert.Contains(svg, ">0<")
	assert.Contains(svg, ">5<")
}

func TestParallelChartAutoIndicators(t *testing.T) {
	assert := assert.New(t)

	// No indicator is given, the names come from the x axis data and the
	// ranges are derived from the series data.
	p, err := ParallelRender([][]float64{
		{
			1,
			20,
		},
		{
			3,
			10,
		},
	}, SVGTypeOption(), WidthOptionFunc(600), HeightOptionFunc(400),
		XAxisDataOptionFunc([]string{"speed", "power"}))
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)
	assert.Contains(svg, ">speed<")
	assert.Contains(svg, ">power<")
	assert.Contains(svg, ">1<")
	assert.Contains(svg, ">3<")
}

func TestEChartsParallelOption(t *testing.T) {
	assert := assert.New(t)

	data := []byte(`{
		"parallel": {
			"parallelAxisDefault": {
				"min": 0,
				"max": 100
			},
			"parallelAxis": [
				{
					"name": "move"
				},
				{
					"name": "attack",
					"min": -10,
					"max": 10
				}
			]
		},
		"series": [
			{
				"type": "parallel",
				"name": "warrior",
				"data": [
					{
						"name": "warrior",
						"value": [20, -5]
					}
				]
			}
		]
	}`)
	var eo EChartsOption
	assert.Nil(json.Unmarshal(data, &eo))
	opt := eo.ToOption()
	assert.Equal([]ParallelIndicator{
		{Name: "move", Min: 0, Max: 100},
		{Name: "attack", Min: -10, Max: 10},
	}, opt.ParallelIndicators)
	assert.Len(opt.SeriesList, 1)
	assert.Equal(ChartTypeParallel, opt.SeriesList[0].Type)

	_, err := Render(opt, SVGTypeOption(), WidthOptionFunc(600), HeightOptionFunc(400))
	assert.Nil(err)
}

func TestParallelChartGroupColor(t *testing.T) {
	assert := assert.New(t)

	p, err := NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	}, PainterThemeOption(defaultTheme))
	assert.Nil(err)

	// Two records belong to the same group and share the same color.
	seriesList := NewSeriesListDataFromValues([][]float64{
		{
			0,
			10,
		},
		{
			10,
			0,
		},
	}, ChartTypeParallel)
	groupColor := parseColor("#ff0000")
	seriesList[0].Style.StrokeColor = groupColor
	seriesList[1].Style.StrokeColor = groupColor
	_, err = NewParallelChart(p, ParallelChartOption{
		SeriesList:         seriesList,
		ParallelIndicators: NewParallelIndicators([]string{"a", "b"}, []float64{10, 10}),
	}).Render()
	assert.Nil(err)
	buf, err := p.Bytes()
	assert.Nil(err)
	svg := string(buf)
	assert.NotContains(svg, "rgba(84,112,198,1.0)")
	assert.Equal(2, strings.Count(svg, "stroke-width:2;stroke:rgba(255,0,0,1.0)"))
}
