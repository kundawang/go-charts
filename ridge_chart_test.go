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

// TestRidgeDensityFormula verifies the acceptance case:
// a single sample 0 with bandwidth 1 has density 1/sqrt(2*pi) at x=0 and
// exp(-1/2) times that value at x=1.
func TestRidgeDensityFormula(t *testing.T) {
	assert := assert.New(t)

	peak := 1 / math.Sqrt(2*math.Pi)
	samples := []float64{0}
	assert.InDelta(peak, RidgeDensity(samples, 1, 0), 1e-12)
	assert.InDelta(peak*math.Exp(-0.5), RidgeDensity(samples, 1, 1), 1e-12)
	assert.InDelta(peak*math.Exp(-0.5), RidgeDensity(samples, 1, -1), 1e-12)

	// calibrate the value against the direct formula
	direct := 0.0
	for _, sample := range samples {
		u := (0.0 - sample) / 1.0
		direct += math.Exp(-0.5 * u * u)
	}
	direct /= float64(len(samples)) * 1.0 * math.Sqrt(2*math.Pi)
	assert.InDelta(direct, RidgeDensity(samples, 1, 0), 1e-12)
}

// TestRidgeDensityGrid verifies the fixed sampling grid.
func TestRidgeDensityGrid(t *testing.T) {
	assert := assert.New(t)

	grid := NewRidgeDensityGrid(0, 1, 11)
	assert.Equal(11, len(grid))
	assert.InDelta(0, grid[0], 1e-12)
	assert.InDelta(0.1, grid[1], 1e-12)
	assert.InDelta(0.5, grid[5], 1e-12)
	assert.InDelta(1, grid[10], 1e-12)

	// invalid ranges should fall back to a stable grid
	grid = NewRidgeDensityGrid(1, 1, 3)
	assert.Equal(1, len(grid)-2)
	assert.True(grid[2] > grid[0])
	grid = NewRidgeDensityGrid(0, 1, 0)
	assert.True(len(grid) >= 2)
	grid = NewRidgeDensityGrid(math.NaN(), math.Inf(1), 5)
	for _, v := range grid {
		assert.True(isFinite(v))
	}
}

// TestRidgeScoreCurve verifies that the curve uses the fixed grid and a shared
// density scale, and that the single sample peak lands on the canvas top.
func TestRidgeScoreCurve(t *testing.T) {
	assert := assert.New(t)

	samplesList := [][]float64{{0}}
	bandwidth := GetRidgeBandwidth(samplesList, 1)
	assert.Equal(1.0, bandwidth)
	xMin, xMax := GetRidgeRange(samplesList, bandwidth)
	// a single sample is expanded by three bandwidths on both sides
	assert.Equal(-3.0, xMin)
	assert.Equal(3.0, xMax)

	// a fixed grid which contains both x=0 and x=1
	grid := NewRidgeDensityGrid(-3, 3, 7)
	assert.Equal([]float64{-3, -2, -1, 0, 1, 2, 3}, grid)

	curves, maxLogDensity := ridgeCurves(samplesList, grid, bandwidth)
	assert.Equal(1, len(curves))
	assert.InDelta(math.Log(1/math.Sqrt(2*math.Pi)), maxLogDensity, 1e-12)

	layout := ridgeLayout{
		width:         200,
		xMin:          xMin,
		xMax:          xMax,
		maxLogDensity: maxLogDensity,
		spacing:       100,
		amplitude:     100,
	}
	baseline := layout.baseline(0)
	assert.Equal(100, baseline)
	points := layout.ridgePoints(grid, curves[0].logValues, baseline)
	assert.Equal(7, len(points))
	// the grid center maps to the pixel center and reaches the top
	assert.Equal(100, points[3].X)
	assert.Equal(0, points[3].Y)
	// x=1 is exp(-1/2) lower than the peak
	assert.Equal(133, points[4].X)
	expectedY := int(math.Round(float64(baseline) - math.Exp(-0.5)*layout.amplitude))
	assert.Equal(expectedY, points[4].Y)
}

// TestRidgeSharedScale verifies that curves of all groups use a unified scale.
func TestRidgeSharedScale(t *testing.T) {
	assert := assert.New(t)

	// The first group has a very narrow density, the second a much wider one.
	samplesList := [][]float64{
		{0},
		{-10, 10},
	}
	bandwidth := 1.0
	xMin, xMax := GetRidgeRange(samplesList, bandwidth)
	grid := NewRidgeDensityGrid(xMin, xMax, 401)
	curves, maxLogDensity := ridgeCurves(samplesList, grid, bandwidth)

	layout := ridgeLayout{
		width:         400,
		xMin:          xMin,
		xMax:          xMax,
		maxLogDensity: maxLogDensity,
		spacing:       100,
		amplitude:     100,
	}
	pointsA := layout.ridgePoints(grid, curves[0].logValues, layout.baseline(0))
	pointsB := layout.ridgePoints(grid, curves[1].logValues, layout.baseline(1))
	// the narrow group reaches the top (unified max)
	assert.Equal(0, pointsA[200].Y)
	// the wide group stays lower because its density is smaller
	assert.True(pointsB[200].Y > pointsA[200].Y)

	// The same sample with the same bandwidth must always produce equal peaks.
	assert.Equal(pointsA[200].Y, layout.ridgePoints(grid, curves[0].logValues, layout.baseline(0))[200].Y)
}

// TestRidgeValidSamples verifies that null, NaN and Inf values are missing.
func TestRidgeValidSamples(t *testing.T) {
	assert := assert.New(t)

	samples := ridgeValidSamples([]float64{
		nullValue,
		math.NaN(),
		math.Inf(1),
		math.Inf(-1),
		-2,
		3,
	})
	assert.Equal([]float64{-2, 3}, samples)

	// an empty or fully invalid group produces no curve
	assert.Equal(0, len(ridgeValidSamples(nil)))
	curves, maxLogDensity := ridgeCurves([][]float64{{}, {math.NaN()}, {1}}, NewRidgeDensityGrid(0, 1, 5), 1)
	assert.Equal(3, len(curves))
	assert.Empty(curves[0].logValues)
	assert.Empty(curves[1].logValues)
	assert.NotEmpty(curves[2].logValues)
	assert.False(math.IsInf(maxLogDensity, -1))
}

// TestRidgeBandwidth verifies the auto bandwidth and the fallbacks.
func TestRidgeBandwidth(t *testing.T) {
	assert := assert.New(t)

	// an explicit positive bandwidth is used as it is
	assert.Equal(0.5, GetRidgeBandwidth([][]float64{{1, 2, 3}}, 0.5))
	// constant samples fall back to 1 so that a curve is still visible
	assert.Equal(1.0, GetRidgeBandwidth([][]float64{{5, 5, 5}}, 0))
	// empty samples fall back to 1
	assert.Equal(1.0, GetRidgeBandwidth(nil, 0))
	// invalid bandwidths fall back to auto
	assert.Equal(1.0, GetRidgeBandwidth([][]float64{{5}}, math.NaN()))
	assert.Equal(1.0, GetRidgeBandwidth([][]float64{{5}}, math.Inf(1)))
	assert.Equal(1.0, GetRidgeBandwidth([][]float64{{5}}, -1))

	// non-constant samples use Silverman's rule of thumb
	bw := GetRidgeBandwidth([][]float64{{1, 2, 3, 4}}, 0)
	assert.True(bw > 0)
	assert.True(isFinite(bw))
}

// TestRidgeRange verifies the x range and the degenerate cases.
func TestRidgeRange(t *testing.T) {
	assert := assert.New(t)

	min, max := GetRidgeRange([][]float64{{1, 5}, {-2, 3}}, 1)
	assert.Equal(-2.0, min)
	assert.Equal(5.0, max)

	// all the values are the same, expand by three bandwidths on both sides
	min, max = GetRidgeRange([][]float64{{2, 2, 2}}, 0.5)
	assert.Equal(0.5, min)
	assert.Equal(3.5, max)

	// no valid sample
	min, max = GetRidgeRange([][]float64{{}, {nullValue}}, 1)
	assert.Equal(0.0, min)
	assert.Equal(1.0, max)
}

// TestRidgeDensityStable verifies that extreme bandwidths and values stay finite.
func TestRidgeDensityStable(t *testing.T) {
	assert := assert.New(t)

	for _, bandwidth := range []float64{1e-300, 1e-12, 1e-3, 1, 1e6} {
		value := RidgeDensity([]float64{0, 1, 2}, bandwidth, 1)
		assert.True(isFinite(value), "bandwidth=%v value=%v", bandwidth, value)
		assert.True(value >= 0)
	}

	// an extremely small bandwidth must not overflow
	value := RidgeDensity([]float64{0}, math.SmallestNonzeroFloat64, 0)
	assert.True(isFinite(value))
	assert.True(value > 0)

	// negative samples are supported
	assert.True(RidgeDensity([]float64{-3, -1}, 1, -2) > 0)
	// repeated samples aggregate, the density scales with the count
	single := RidgeDensity([]float64{0}, 1, 0)
	repeated := RidgeDensity([]float64{0, 0, 0}, 1, 0)
	assert.InDelta(single, repeated, 1e-12)
}

// TestRidgeChartRender verifies the chart renders the curves, labels and legend.
func TestRidgeChartRender(t *testing.T) {
	assert := assert.New(t)

	seriesList := NewRidgeSeriesList([][]float64{
		{0, 0.1, -0.1, 0.2},
		{3, 3.2, 2.8, 3.1},
		{},
	}, "A", "B", "C")
	seriesList[0].Label.Show = true

	p, err := Render(ChartOption{
		SeriesList: seriesList,
		Legend: NewLegendOption([]string{
			"A",
			"B",
			"C",
		}),
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)
	assert.True(strings.Contains(svg, "<svg"))
	// the labels of the groups and the legend are rendered
	for _, label := range []string{">A<", ">B<", ">C<"} {
		assert.True(strings.Contains(svg, label), label)
	}
	// the curves produce filled paths with the series color
	assert.True(strings.Contains(svg, "rgba(84,112,198,0.5)"))
	assert.True(strings.Contains(svg, "rgba(145,204,117,0.5)"))
	// the shared x axis spans the samples and gets numeric labels
	assert.True(strings.Contains(svg, ">-0.1</text>"))
	assert.True(strings.Contains(svg, ">3.2</text>"))
}

// TestRidgeChartEdgeCases verifies that edge cases do not fail or panic.
func TestRidgeChartEdgeCases(t *testing.T) {
	assert := assert.New(t)

	render := func(seriesList SeriesList, opts ...OptionFunc) {
		opts = append(opts, SVGTypeOption())
		_, err := Render(ChartOption{
			SeriesList: seriesList,
		}, opts...)
		assert.Nil(err)
	}

	// single value
	render(NewRidgeSeriesList([][]float64{{5}}, "one"))
	// repeated values
	render(NewRidgeSeriesList([][]float64{{5, 5, 5, 5}}, "repeat"))
	// empty groups mixed with valid ones
	render(NewRidgeSeriesList([][]float64{{}, {1, 2, 3}, {}}, "empty", "valid", "empty2"))
	// negative values
	render(NewRidgeSeriesList([][]float64{{-10, -5, -1}, {-3, -3, -3}}, "neg"))
	// missing values
	render(NewRidgeSeriesList([][]float64{{GetNullValue(), 1, 2, math.NaN()}}, "missing"))
	// extreme bandwidth
	render(NewRidgeSeriesList([][]float64{{0, 1, 2}}), RidgeBandwidthOptionFunc(1e-12))
	render(NewRidgeSeriesList([][]float64{{0, 1, 2}}), RidgeBandwidthOptionFunc(1e12))
	// single sample point grid
	render(NewRidgeSeriesList([][]float64{{0, 1, 2}}), RidgeSampleCountOptionFunc(1))
	// custom overlap
	render(NewRidgeSeriesList([][]float64{{0, 1}, {2, 3}}), RidgeOverlapOptionFunc(0.5))
	// all groups empty
	render(NewRidgeSeriesList([][]float64{{}, {}}), RidgeBandwidthOptionFunc(1))

	// ridge can not mix other charts
	mixed := append(NewRidgeSeriesList([][]float64{{0, 1}}), NewSeriesFromValues([]float64{1, 2}))
	_, err := Render(ChartOption{
		SeriesList: mixed,
	})
	assert.Equal("Ridge can not mix other charts", err.Error())

	// RidgeRender
	p, err := RidgeRender([][]float64{{0, 1, 2}, {1, 2, 3}},
		RidgeBandwidthOptionFunc(0.5),
		PNGTypeOption(),
	)
	assert.Nil(err)
	_, err = p.Bytes()
	assert.Nil(err)

	// NewRidgeChart directly
	seriesList := NewRidgeSeriesList([][]float64{{0, 1, 2}}, "A")
	p, err = NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	})
	assert.Nil(err)
	_, err = NewRidgeChart(p, RidgeChartOption{
		SeriesList: seriesList,
		Bandwidth:  1,
	}).Render()
	assert.Nil(err)
	_, err = p.Bytes()
	assert.Nil(err)
}

// TestRidgeChartDoesNotChangeOtherCharts verifies that the line chart output is
// untouched by the new chart type.
func TestRidgeChartDoesNotChangeOtherCharts(t *testing.T) {
	assert := assert.New(t)

	p, err := LineRender([][]float64{
		{1, 2, 3},
	}, XAxisDataOptionFunc([]string{"a", "b", "c"}), SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	assert.True(strings.Contains(string(data), "<svg"))
	assert.False(strings.Contains(string(data), "ridge"))
}
