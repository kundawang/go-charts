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

	"github.com/golang/freetype/truetype"
)

const (
	// The default count of the sample points of a ridge curve.
	// It is odd so that a symmetric x range always samples its center, e.g.
	// the single sample case where the peak is at the center.
	defaultRidgeSampleCount = 201
	// The default overlap factor of the ridge curves. The height of a curve is
	// `overlap` times the vertical distance between two group baselines.
	defaultRidgeOverlap = 2.0
	// The alpha of the filled ridge area
	defaultRidgeFillAlpha = 128
)

// isFinite checks whether the value is neither NaN nor Inf
func isFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// ridgeValidSamples returns the finite sample values.
// Null values, NaN and Inf are treated as missing and are ignored.
func ridgeValidSamples(values []float64) []float64 {
	samples := make([]float64, 0, len(values))
	for _, value := range values {
		if value == nullValue || !isFinite(value) {
			continue
		}
		samples = append(samples, value)
	}
	return samples
}

// ridgeStandardDeviation returns the population standard deviation of samples.
func ridgeStandardDeviation(samples []float64) float64 {
	if len(samples) == 0 {
		return 0
	}
	sum := 0.0
	for _, sample := range samples {
		sum += sample
	}
	mean := sum / float64(len(samples))
	sumSquare := 0.0
	for _, sample := range samples {
		diff := sample - mean
		sumSquare += diff * diff
	}
	return math.Sqrt(sumSquare / float64(len(samples)))
}

// GetRidgeBandwidth returns the bandwidth of the gaussian kernel.
// A positive bandwidth is used as it is, otherwise the Silverman's rule of
// thumb is used. If the samples are constant (or empty), a bandwidth of 1 is
// used so that a single value still produces a visible curve.
func GetRidgeBandwidth(samplesList [][]float64, bandwidth float64) float64 {
	if isFinite(bandwidth) && bandwidth > 0 {
		return bandwidth
	}
	samples := make([]float64, 0)
	for _, values := range samplesList {
		samples = append(samples, ridgeValidSamples(values)...)
	}
	if len(samples) == 0 {
		return 1
	}
	std := ridgeStandardDeviation(samples)
	if !isFinite(std) || std <= 0 {
		return 1
	}
	bw := 1.06 * std * math.Pow(float64(len(samples)), -0.2)
	if !isFinite(bw) || bw <= 0 {
		return 1
	}
	return bw
}

// GetRidgeRange returns the x range which is shared by all the groups.
// If there is no valid sample the range is [0, 1]. If all the samples have the
// same value, the range is expanded by three bandwidths on both sides so that
// the density curve can be rendered.
func GetRidgeRange(samplesList [][]float64, bandwidth float64) (float64, float64) {
	min := math.MaxFloat64
	max := -math.MaxFloat64
	for _, values := range samplesList {
		for _, value := range ridgeValidSamples(values) {
			if value < min {
				min = value
			}
			if value > max {
				max = value
			}
		}
	}
	if min > max {
		return 0, 1
	}
	if max == min {
		pad := bandwidth * 3
		if !isFinite(pad) || pad <= 0 {
			pad = 3
		}
		min -= pad
		max += pad
	}
	// A pathological range (e.g. the opposite extremes of float64) overflows
	// the span; fall back to a stable range instead of producing NaN pixels.
	if !isFinite(max-min) || max <= min {
		return 0, 1
	}
	return min, max
}

// ridgeDensityAt returns both the density and its natural logarithm for the
// gaussian kernel density estimate of samples at x:
// 1/(n*h*sqrt(2*pi)) * sum(exp(-0.5*((x-sample)/h)^2)).
// The direct formula is used when it stays finite, which keeps the common
// values exact. If it underflows or overflows (an extremely small or large
// bandwidth), the log space computation is used instead.
func ridgeDensityAt(samples []float64, bandwidth, x float64) (value, logValue float64) {
	if len(samples) == 0 || !isFinite(bandwidth) || bandwidth <= 0 {
		return 0, math.Inf(-1)
	}
	n := float64(len(samples))
	// log(1/(n*h*sqrt(2*pi)))
	logNorm := -math.Log(n) - math.Log(bandwidth) - 0.5*math.Log(2*math.Pi)
	// The exponent values, and their max which is used to avoid underflow
	exponents := make([]float64, len(samples))
	maxExponent := math.Inf(-1)
	for index, sample := range samples {
		u := (x - sample) / bandwidth
		exponents[index] = -0.5 * u * u
		if exponents[index] > maxExponent {
			maxExponent = exponents[index]
		}
	}
	if math.IsInf(maxExponent, -1) {
		return 0, math.Inf(-1)
	}

	// Direct formula, only when every term stays finite.
	sum := 0.0
	overflow := false
	for _, exponent := range exponents {
		term := math.Exp(exponent)
		if math.IsInf(term, 1) {
			overflow = true
			break
		}
		sum += term
	}
	if !overflow {
		direct := math.Exp(logNorm) * sum
		if direct > 0 && isFinite(direct) {
			return direct, math.Log(direct)
		}
	}

	// Fallback in log space: log(norm) + max + log(sum(exp(v-max)))
	sum = 0.0
	for _, exponent := range exponents {
		sum += math.Exp(exponent - maxExponent)
	}
	logValue = logNorm + maxExponent + math.Log(sum)
	// exp overflows to +Inf above ~709.78
	if logValue > 709 {
		return math.MaxFloat64, logValue
	}
	return math.Exp(logValue), logValue
}

// RidgeDensity returns the gaussian kernel density estimate of the finite
// samples at x with the given bandwidth.
// If the bandwidth is not a positive finite number, it is derived from the
// samples by GetRidgeBandwidth.
// The result is always finite: an extremely small bandwidth may produce a
// density which overflows float64, it is clamped to math.MaxFloat64.
func RidgeDensity(samples []float64, bandwidth, x float64) float64 {
	validSamples := ridgeValidSamples(samples)
	if len(validSamples) == 0 {
		return 0
	}
	if !isFinite(bandwidth) || bandwidth <= 0 {
		bandwidth = GetRidgeBandwidth([][]float64{validSamples}, bandwidth)
	}
	value, _ := ridgeDensityAt(validSamples, bandwidth, x)
	if !isFinite(value) {
		return 0
	}
	return value
}

// NewRidgeDensityCurves returns the fixed sampling grid of the x range which
// is shared by all groups and the density curve of every group.
// Every curve has the same length as the grid, an empty group has a nil curve.
// The density of all groups is generated by the same bandwidth so that the
// curves share one unified density scale.
func NewRidgeDensityCurves(samplesList [][]float64, bandwidth float64, sampleCount int) ([]float64, [][]float64) {
	bandwidth = GetRidgeBandwidth(samplesList, bandwidth)
	xMin, xMax := GetRidgeRange(samplesList, bandwidth)
	if sampleCount < 2 {
		sampleCount = defaultRidgeSampleCount
	}
	grid := NewRidgeDensityGrid(xMin, xMax, sampleCount)
	curves := make([][]float64, len(samplesList))
	for index, values := range samplesList {
		samples := ridgeValidSamples(values)
		if len(samples) == 0 {
			continue
		}
		curve := make([]float64, len(grid))
		for i, x := range grid {
			value, _ := ridgeDensityAt(samples, bandwidth, x)
			if !isFinite(value) || value < 0 {
				value = 0
			}
			curve[i] = value
		}
		curves[index] = curve
	}
	return grid, curves
}

// NewRidgeDensityGrid returns a fixed sampling grid of count points from min
// to max. The last point is exactly max, which keeps the grid stable when the
// offset is not exactly representable.
func NewRidgeDensityGrid(min, max float64, count int) []float64 {
	if count < 2 {
		count = 2
	}
	if !isFinite(min) || !isFinite(max) || max <= min {
		if !isFinite(min) {
			min = 0
		}
		max = min + 1
	}
	offset := (max - min) / float64(count-1)
	// A huge range may overflow the offset, fall back to a stable range.
	if !isFinite(offset) || offset <= 0 {
		min, max = 0, 1
		offset = (max - min) / float64(count-1)
	}
	grid := make([]float64, count)
	for i := 0; i < count; i++ {
		if i == count-1 {
			grid[i] = max
		} else {
			grid[i] = min + float64(i)*offset
		}
	}
	return grid
}

// ridgeDensityCurve is the density curve of one group.
type ridgeDensityCurve struct {
	// The log density of every point of the grid, empty means the group is empty
	logValues []float64
}

// ridgeCurves returns the curves of the groups and the max log density of all
// the groups, which is the unified density scale.
// Empty groups have no curve and never affect the unified scale.
func ridgeCurves(samplesList [][]float64, grid []float64, bandwidth float64) ([]ridgeDensityCurve, float64) {
	curves := make([]ridgeDensityCurve, len(samplesList))
	maxLogDensity := math.Inf(-1)
	for index, values := range samplesList {
		samples := ridgeValidSamples(values)
		if len(samples) == 0 {
			continue
		}
		logValues := make([]float64, len(grid))
		for i, x := range grid {
			_, logValues[i] = ridgeDensityAt(samples, bandwidth, x)
			if logValues[i] > maxLogDensity {
				maxLogDensity = logValues[i]
			}
		}
		curves[index] = ridgeDensityCurve{
			logValues: logValues,
		}
	}
	return curves, maxLogDensity
}

// ridgeSamplesFromSeriesList returns the sample values of every series.
func ridgeSamplesFromSeriesList(seriesList SeriesList) [][]float64 {
	samplesList := make([][]float64, len(seriesList))
	for index, series := range seriesList {
		values := make([]float64, len(series.Data))
		for i, item := range series.Data {
			values[i] = item.Value
		}
		samplesList[index] = values
	}
	return samplesList
}

// ridgeXAxisData returns the labels of the shared x axis.
// They are evenly distributed so that the labels are aligned with the linear
// mapping from the value to the x pixel.
func ridgeXAxisData(xMin, xMax float64, divideCount int, formatter ValueFormatter) []string {
	if divideCount <= 0 {
		divideCount = defaultAxisDivideCount
	}
	if formatter == nil {
		formatter = commafWithDigits
	}
	values := make([]string, divideCount+1)
	offset := (xMax - xMin) / float64(divideCount)
	for i := 0; i <= divideCount; i++ {
		v := xMin + float64(i)*offset
		if i == divideCount {
			v = xMax
		}
		values[i] = formatter(v)
	}
	return values
}

type ridgeChart struct {
	p   *Painter
	opt *RidgeChartOption
}

// RidgeChartOption is the option of a ridge density chart.
// Every series is a group, the values of the series data are the raw samples
// of the group and the name of the series is the label of the group.
type RidgeChartOption struct {
	// The theme
	Theme ColorPalette
	// The font
	Font *truetype.Font
	// The data series list, every series is a group of raw samples
	SeriesList SeriesList
	// The x axis option, the data of the x axis is generated from the samples
	XAxis XAxisOption
	// The padding of chart
	Padding Box
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// The bandwidth of the gaussian kernel, 0 means auto(Silverman's rule)
	Bandwidth float64
	// The count of the sample points of every curve, default value is 200
	SampleCount int
	// The overlap factor of the curves, it is the max curve height in units of
	// the vertical distance between two group baselines. Default value is 1.
	Overlap float64
}

// NewRidgeChart returns a ridge density chart renderer
func NewRidgeChart(p *Painter, opt RidgeChartOption) *ridgeChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	// Make sure every series has its stable index, which is used for the
	// series color.
	opt.SeriesList.init()
	return &ridgeChart{
		p:   p,
		opt: &opt,
	}
}

type ridgeGroupCurve struct {
	// The points of the density curve, nil means that the group is empty
	points []Point
	// The baseline y of the group
	baseline int
	// The color of the group
	color Color
	// The label of the group
	name string
}

// ridgeLayout holds the mapping which is shared by all the groups.
type ridgeLayout struct {
	width int
	xMin  float64
	xMax  float64
	// The max log density of all the groups
	maxLogDensity float64
	// The vertical distance between two group baselines
	spacing float64
	// The max pixel height of a curve
	amplitude float64
}

func (l ridgeLayout) xPixel(value float64) int {
	if l.xMax <= l.xMin || !isFinite(value) {
		return l.width >> 1
	}
	v := (value - l.xMin) / (l.xMax - l.xMin) * float64(l.width)
	if math.IsNaN(v) {
		return l.width >> 1
	}
	if v < 0 {
		v = 0
	}
	if v > float64(l.width) {
		v = float64(l.width)
	}
	return int(math.Round(v))
}

// baseline returns the baseline y of the group. The first group is on the top,
// its curve peak starts at y=0, and the baseline of the last group is at the
// bottom of the painter.
func (l ridgeLayout) baseline(index int) int {
	return int(math.Round(l.amplitude + float64(index)*l.spacing))
}

// ridgePoints returns the points of a density curve.
// Every height is scaled by the max log density of all the groups, so that the
// curves share one unified density scale.
func (l ridgeLayout) ridgePoints(grid, logValues []float64, baseline int) []Point {
	if len(logValues) == 0 {
		return nil
	}
	points := make([]Point, len(grid))
	for i, logDensity := range logValues {
		ratio := 0.0
		if !math.IsInf(logDensity, -1) && !math.IsNaN(logDensity) {
			ratio = math.Exp(logDensity - l.maxLogDensity)
		}
		if ratio < 0 || math.IsNaN(ratio) {
			ratio = 0
		}
		if ratio > 1 {
			ratio = 1
		}
		points[i] = Point{
			X: l.xPixel(grid[i]),
			Y: int(math.Round(float64(baseline) - ratio*l.amplitude)),
		}
	}
	return points
}

func (r *ridgeChart) render(seriesPainter *Painter, seriesList SeriesList) (Box, error) {
	p := r.p
	opt := r.opt
	width := seriesPainter.Width()
	height := seriesPainter.Height()
	if len(seriesList) == 0 || width <= 0 || height <= 0 {
		return p.box, nil
	}

	samplesList := ridgeSamplesFromSeriesList(seriesList)
	bandwidth := GetRidgeBandwidth(samplesList, opt.Bandwidth)
	xMin, xMax := GetRidgeRange(samplesList, bandwidth)
	sampleCount := opt.SampleCount
	if sampleCount < 2 {
		sampleCount = defaultRidgeSampleCount
	}
	grid := NewRidgeDensityGrid(xMin, xMax, sampleCount)
	curves, maxLogDensity := ridgeCurves(samplesList, grid, bandwidth)
	if math.IsInf(maxLogDensity, -1) || math.IsNaN(maxLogDensity) {
		return p.box, nil
	}

	groupCount := len(seriesList)
	overlap := opt.Overlap
	if !isFinite(overlap) || overlap <= 0 {
		overlap = defaultRidgeOverlap
	}
	// Keep the bottom baseline inside the canvas so that its stroke is not
	// clipped by the painter boundary.
	usableHeight := height
	if usableHeight > 1 {
		usableHeight--
	}
	layout := ridgeLayout{
		width:         width,
		xMin:          xMin,
		xMax:          xMax,
		maxLogDensity: maxLogDensity,
	}
	if groupCount > 1 {
		layout.spacing = float64(usableHeight) / (float64(groupCount-1) + overlap)
		layout.amplitude = layout.spacing * overlap
	} else {
		// A single group fills the whole painter
		layout.spacing = float64(usableHeight)
		layout.amplitude = float64(usableHeight)
	}
	if layout.spacing <= 0 || layout.amplitude <= 0 || !isFinite(layout.spacing) {
		return p.box, nil
	}

	// Calculate the points of every curve first, so that the fills and the
	// strokes can be drawn in separated passes.
	groupCurves := make([]ridgeGroupCurve, groupCount)
	for index, series := range seriesList {
		baseline := layout.baseline(index)
		groupCurves[index] = ridgeGroupCurve{
			baseline: baseline,
			color:    opt.Theme.GetSeriesColor(series.index),
			name:     series.Name,
			points:   layout.ridgePoints(grid, curves[index].logValues, baseline),
		}
	}

	// Fill the area between the curve and its baseline.
	for _, group := range groupCurves {
		if len(group.points) == 0 {
			continue
		}
		areaPoints := make([]Point, 0, len(group.points)+3)
		areaPoints = append(areaPoints, group.points...)
		areaPoints = append(areaPoints,
			Point{X: width, Y: group.baseline},
			Point{X: 0, Y: group.baseline},
			group.points[0],
		)
		seriesPainter.SetDrawingStyle(Style{
			FillColor: group.color.WithAlpha(defaultRidgeFillAlpha),
		})
		seriesPainter.FillArea(areaPoints)
	}
	// Stroke the density curve.
	for _, group := range groupCurves {
		if len(group.points) == 0 {
			continue
		}
		seriesPainter.SetDrawingStyle(Style{
			StrokeColor: group.color,
			StrokeWidth: 1,
		})
		seriesPainter.LineStroke(group.points)
	}

	// Draw the label of every group on the left of its baseline.
	seriesPainter.OverrideTextStyle(Style{
		FontColor: opt.Theme.GetTextColor(),
		FontSize:  labelFontSize,
		Font:      opt.Font,
	})
	for _, group := range groupCurves {
		if group.name == "" {
			continue
		}
		textBox := seriesPainter.MeasureText(group.name)
		if textBox.Width() > width-8 {
			continue
		}
		y := group.baseline - 2
		if y < textBox.Height() {
			y = textBox.Height()
		}
		seriesPainter.Text(group.name, 4, y)
	}

	return p.box, nil
}

func (r *ridgeChart) Render() (Box, error) {
	p := r.p
	opt := r.opt
	samplesList := ridgeSamplesFromSeriesList(opt.SeriesList)
	bandwidth := GetRidgeBandwidth(samplesList, opt.Bandwidth)
	xMin, xMax := GetRidgeRange(samplesList, bandwidth)
	xAxis := opt.XAxis
	xAxis.Data = ridgeXAxisData(xMin, xMax, defaultAxisDivideCount, p.valueFormatter)
	xAxis.BoundaryGap = FalseFlag()

	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:        opt.Theme,
		Padding:      opt.Padding,
		SeriesList:   opt.SeriesList,
		XAxis:        xAxis,
		YAxisOptions: []YAxisOption{{Show: FalseFlag()}},
		TitleOption:  opt.Title,
		LegendOption: opt.Legend,
	})
	if err != nil {
		return BoxZero, err
	}
	return r.render(renderResult.seriesPainter, opt.SeriesList)
}

// NewRidgeSeriesList returns a series list of ridge chart from the raw samples
// of every group.
func NewRidgeSeriesList(samples [][]float64, names ...string) SeriesList {
	seriesList := NewSeriesListDataFromValues(samples, ChartTypeRidge)
	for index := range seriesList {
		if index < len(names) {
			seriesList[index].Name = names[index]
		}
	}
	return seriesList
}
