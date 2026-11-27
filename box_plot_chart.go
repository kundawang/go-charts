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
	"sort"

	"github.com/golang/freetype/truetype"
	"github.com/wcharczuk/go-chart/v2"
)

const (
	// defaultBoxPlotFillAlpha is the fill alpha of a box
	defaultBoxPlotFillAlpha = 80
	// defaultBoxPlotBoxWidthRatio is the ratio of a box width to its slot
	defaultBoxPlotBoxWidthRatio = 0.5
	// defaultBoxPlotMaxWidth limits the width of a box so that a chart with a
	// single category does not draw a huge box
	defaultBoxPlotMaxWidth = 60
	// defaultBoxPlotOutlierRadius is the radius of the outlier dots
	defaultBoxPlotOutlierRadius = 2.0
	// defaultBoxPlotWhisker is the multiplier of the IQR used to select the
	// whisker ends, values outside of it are treated as outliers
	defaultBoxPlotWhisker = 1.5
)

// BoxPlotStats is the summary of the raw samples of one category.
type BoxPlotStats struct {
	// The minimum and maximum of the valid samples
	Min float64
	Max float64
	// The first quartile (25%)
	Q1 float64
	// The median (50%)
	Median float64
	// The third quartile (75%)
	Q3 float64
	// The low and high ends of the whiskers, they are the most extreme samples
	// which are still within 1.5 IQR of the box
	WhiskerLow  float64
	WhiskerHigh float64
	// The samples outside of the whiskers, sorted in ascending order
	Outliers []float64
	// The count of the valid samples
	Count int
	// The flag for whether there is any valid sample
	Valid bool
}

// isValidBoxPlotValue checks whether the value can be used by the box plot.
// The null(missing) value and the non-finite values are ignored.
func isValidBoxPlotValue(v float64) bool {
	return v != nullValue &&
		!math.IsNaN(v) &&
		!math.IsInf(v, 0)
}

// boxPlotPercentile returns the percentile of the sorted values, the position
// is calculated with h = (n - 1) * p and the value is linearly interpolated
// between the two nearest samples, so that [0,1,2,3,4] returns 1, 2, 3 for
// the 25%, 50% and 75% percentiles.
func boxPlotPercentile(sorted []float64, p float64) float64 {
	count := len(sorted)
	if count == 0 {
		return math.NaN()
	}
	if count == 1 {
		return sorted[0]
	}
	h := float64(count-1) * p
	lo := int(math.Floor(h))
	hi := int(math.Ceil(h))
	if lo == hi {
		return sorted[lo]
	}
	return sorted[lo] + (h-float64(lo))*(sorted[hi]-sorted[lo])
}

// NewBoxPlotStats calculates the quartiles, the whisker ends and the outliers
// of the raw values. The null and the non-finite values are ignored, the order
// of the values does not affect the result.
func NewBoxPlotStats(values []float64) BoxPlotStats {
	sorted := make([]float64, 0, len(values))
	for _, v := range values {
		if !isValidBoxPlotValue(v) {
			continue
		}
		sorted = append(sorted, v)
	}
	if len(sorted) == 0 {
		return BoxPlotStats{}
	}
	sort.Float64s(sorted)

	q1 := boxPlotPercentile(sorted, 0.25)
	median := boxPlotPercentile(sorted, 0.5)
	q3 := boxPlotPercentile(sorted, 0.75)
	iqr := q3 - q1
	lowFence := q1 - defaultBoxPlotWhisker*iqr
	highFence := q3 + defaultBoxPlotWhisker*iqr

	// the whisker ends are the most extreme samples inside the fences
	lowIndex := 0
	for lowIndex < len(sorted) && sorted[lowIndex] < lowFence {
		lowIndex++
	}
	highIndex := len(sorted) - 1
	for highIndex >= 0 && sorted[highIndex] > highFence {
		highIndex--
	}
	// at least one sample lies between the fences (the ones around Q1/Q3),
	// so both ends exist and lowIndex <= highIndex

	outliers := make([]float64, 0)
	for _, v := range sorted {
		if v < lowFence || v > highFence {
			outliers = append(outliers, v)
		}
	}

	return BoxPlotStats{
		Min:         sorted[0],
		Max:         sorted[len(sorted)-1],
		Q1:          q1,
		Median:      median,
		Q3:          q3,
		WhiskerLow:  sorted[lowIndex],
		WhiskerHigh: sorted[highIndex],
		Outliers:    outliers,
		Count:       len(sorted),
		Valid:       true,
	}
}

// boxPlotValues returns the usable raw values of a series
func boxPlotValues(series Series) []float64 {
	values := make([]float64, 0, len(series.Data))
	for _, item := range series.Data {
		if !isValidBoxPlotValue(item.Value) {
			continue
		}
		values = append(values, item.Value)
	}
	return values
}

// getBoxPlotMaxMin returns the max and min value of all the valid samples of
// the axis, so that the auto range covers every sample even if some of them
// are null or non-finite.
func getBoxPlotMaxMin(seriesList SeriesList, axisIndex int) (float64, float64) {
	min := math.MaxFloat64
	max := -math.MaxFloat64
	found := false
	for _, series := range seriesList {
		if series.AxisIndex != axisIndex {
			continue
		}
		for _, v := range boxPlotValues(series) {
			found = true
			if v > max {
				max = v
			}
			if v < min {
				min = v
			}
		}
	}
	if !found {
		return 0, 0
	}
	return max, min
}

// niceBoxPlotStep returns a step of 1, 2, 5 (or 10) multiplied by a power of 10
func niceBoxPlotStep(value float64) float64 {
	if value <= 0 || math.IsNaN(value) || math.IsInf(value, 0) {
		return 1
	}
	exp := math.Pow(10, math.Floor(math.Log10(value)))
	f := value / exp
	step := float64(10)
	switch {
	case f <= 1:
		step = 1
	case f <= 2:
		step = 2
	case f <= 5:
		step = 5
	}
	return roundFloatToDigits(step * exp)
}

// newBoxPlotAxisRange returns a nice range which covers every sample. Both
// sides are padded by 10% so that the marks do not touch the frame, it also
// works for constant and negative values.
func newBoxPlotAxisRange(min, max float64) (float64, float64, int) {
	if math.IsNaN(min) || math.IsNaN(max) || min > max {
		min, max = 0, 0
	}
	span := max - min
	padding := math.Abs(span) * 0.1
	if span == 0 {
		padding = math.Abs(max) * 0.1
		if padding == 0 {
			padding = 1
		}
	}
	min -= padding
	max += padding
	span = max - min

	step := niceBoxPlotStep(span / float64(defaultAxisDivideCount))
	// floor/ceil already place the axis ends outside the padded values
	axisMin := roundFloatToDigits(math.Floor(min/step) * step)
	axisMax := roundFloatToDigits(math.Ceil(max/step) * step)
	count := int(math.Round((axisMax - axisMin) / step))
	if count < 2 {
		count = 2
	}
	return axisMin, axisMax, count
}

// normalizeBoxPlotXAxisData aligns the category labels with the boxes. If the
// labels are not enough, the name of the series is used.
func normalizeBoxPlotXAxisData(data []string, seriesList SeriesList) []string {
	count := len(seriesList)
	result := make([]string, count)
	for index := 0; index < count; index++ {
		if index < len(data) {
			result[index] = data[index]
			continue
		}
		result[index] = seriesList[index].Name
	}
	return result
}

// prepareBoxPlotAxis normalizes the x axis labels and fills the y axis range
// of the box plot when the caller does not specify it.
func prepareBoxPlotAxis(xAxis XAxisOption, yAxisOptions []YAxisOption, seriesList SeriesList) (XAxisOption, []YAxisOption) {
	xAxis.Data = normalizeBoxPlotXAxisData(xAxis.Data, seriesList)

	axisCount := len(yAxisOptions)
	for _, series := range seriesList {
		if series.AxisIndex+1 > axisCount {
			axisCount = series.AxisIndex + 1
		}
	}
	options := make([]YAxisOption, axisCount)
	copy(options, yAxisOptions)
	prepared := make(map[int]struct{})
	for _, series := range seriesList {
		index := series.AxisIndex
		if _, ok := prepared[index]; ok {
			continue
		}
		prepared[index] = struct{}{}
		if options[index].Min != nil || options[index].Max != nil {
			continue
		}
		max, min := getBoxPlotMaxMin(seriesList, index)
		axisMin, axisMax, divideCount := newBoxPlotAxisRange(min, max)
		options[index].Min = NewFloatPoint(axisMin)
		options[index].Max = NewFloatPoint(axisMax)
		if options[index].DivideCount <= 0 {
			options[index].DivideCount = divideCount
		}
	}
	return xAxis, options
}

// evenlySpreadOffsets returns symmetrical offsets used to separate the
// outliers which would otherwise overlap at the same position.
func evenlySpreadOffsets(count, maxOffset int) []int {
	offsets := make([]int, count)
	if count <= 1 {
		return offsets
	}
	if maxOffset < 1 {
		maxOffset = 1
	}
	// the diameter of a dot plus one pixel
	step := int(defaultBoxPlotOutlierRadius)*2 + 1
	if (count-1)*step > 2*maxOffset {
		step = (2 * maxOffset) / (count - 1)
		if step < 1 {
			step = 1
		}
	}
	mid := float64(count-1) / 2
	for index := 0; index < count; index++ {
		// round to the nearest pixel so the offsets are symmetrical
		offset := int(math.Round((float64(index) - mid) * float64(step)))
		if offset > maxOffset {
			offset = maxOffset
		}
		if offset < -maxOffset {
			offset = -maxOffset
		}
		offsets[index] = offset
	}
	return offsets
}

// boxPlotOutlierPoints returns the points of the outliers. The outliers are
// sorted by value, and the ones whose positions overlap are spread
// horizontally in a deterministic way, so the input order does not change the
// layout.
func boxPlotOutlierPoints(outliers []float64, yRange axisRange, centerX, maxOffset int) []Point {
	if len(outliers) == 0 {
		return nil
	}
	sorted := make([]float64, len(outliers))
	copy(sorted, outliers)
	sort.Float64s(sorted)

	ys := make([]int, len(sorted))
	for index, value := range sorted {
		ys[index] = yRange.getRestHeight(value)
	}
	maxDistance := int(defaultBoxPlotOutlierRadius) * 2
	points := make([]Point, 0, len(sorted))
	for start := 0; start < len(sorted); {
		end := start + 1
		for end < len(sorted) && ys[start]-ys[end] < maxDistance {
			end++
		}
		offsets := evenlySpreadOffsets(end-start, maxOffset)
		for index := start; index < end; index++ {
			points = append(points, Point{
				X: centerX + offsets[index-start],
				Y: ys[index],
			})
		}
		start = end
	}
	return points
}

type boxPlotChart struct {
	p   *Painter
	opt *BoxPlotChartOption
}

// BoxPlotChartOption is the option of the box plot chart
type BoxPlotChartOption struct {
	// The theme
	Theme ColorPalette
	// The font
	Font *truetype.Font
	// The data series list, every series is one box and its data are the raw
	// samples of the category
	SeriesList SeriesList
	// The x axis option, its data are the category names
	XAxis XAxisOption
	// The padding of chart
	Padding Box
	// The y axis option
	YAxisOptions []YAxisOption
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// The width of a box, the default value is half of its slot
	BoxWidth int
}

// NewBoxPlotSeriesList returns a series list for the box plot. Every row
// contains the raw samples of one category and is drawn as one box.
func NewBoxPlotSeriesList(values [][]float64) SeriesList {
	seriesList := make(SeriesList, len(values))
	for index, row := range values {
		seriesList[index] = NewSeriesFromValues(row, ChartTypeBoxPlot)
	}
	return seriesList
}

// NewBoxPlotChart returns a box plot renderer
func NewBoxPlotChart(p *Painter, opt BoxPlotChartOption) *boxPlotChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &boxPlotChart{
		p:   p,
		opt: &opt,
	}
}

func (b *boxPlotChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	p := b.p
	opt := b.opt
	seriesPainter := result.seriesPainter

	categoryCount := len(seriesList)
	if categoryCount == 0 {
		return p.box, nil
	}
	xRange := NewRange(AxisRangeOption{
		Painter:     p,
		DivideCount: categoryCount,
		Size:        seriesPainter.Width(),
	})
	divideValues := xRange.AutoDivide()

	theme := opt.Theme
	for index := range seriesList {
		series := seriesList[index]
		stats := NewBoxPlotStats(boxPlotValues(series))
		if !stats.Valid {
			continue
		}
		yRange := result.axisRanges[series.AxisIndex]

		slotLeft := divideValues[index]
		slotRight := divideValues[index+1]
		slotWidth := slotRight - slotLeft
		boxWidth := int(float64(slotWidth) * defaultBoxPlotBoxWidthRatio)
		if opt.BoxWidth > 0 && opt.BoxWidth < boxWidth {
			boxWidth = opt.BoxWidth
		}
		if boxWidth > defaultBoxPlotMaxWidth {
			boxWidth = defaultBoxPlotMaxWidth
		}
		if boxWidth < 3 {
			boxWidth = slotWidth
		}
		if boxWidth < 1 {
			boxWidth = 1
		}

		centerX := (slotLeft + slotRight) >> 1
		boxLeft := centerX - boxWidth>>1
		boxRight := boxLeft + boxWidth

		q3Y := yRange.getRestHeight(stats.Q3)
		q1Y := yRange.getRestHeight(stats.Q1)
		medianY := yRange.getRestHeight(stats.Median)
		highY := yRange.getRestHeight(stats.WhiskerHigh)
		lowY := yRange.getRestHeight(stats.WhiskerLow)
		if q3Y > q1Y {
			q3Y, q1Y = q1Y, q3Y
		}
		// keep a degenerate box (Q1 == Q3) visible
		if q1Y-q3Y < 1 {
			q1Y = q3Y + 1
		}

		// the categories are encoded by the x axis, the per series style still
		// wins so that the box matches its legend swatch
		color := theme.GetSeriesColor(series.index)
		strokeColor := color
		if !series.Style.StrokeColor.IsZero() {
			strokeColor = series.Style.StrokeColor
		}
		fillColor := strokeColor.WithAlpha(defaultBoxPlotFillAlpha)
		if !series.Style.FillColor.IsZero() {
			fillColor = series.Style.FillColor
		}

		// whisker ends
		capWidth := boxWidth / 2
		if capWidth < 2 {
			capWidth = 2
		}
		if capWidth > slotWidth {
			capWidth = slotWidth
		}
		capLeft := centerX - capWidth>>1
		capRight := capLeft + capWidth
		seriesPainter.OverrideDrawingStyle(Style{
			StrokeColor: strokeColor,
			StrokeWidth: 1,
		})
		seriesPainter.LineStroke([]Point{
			{X: centerX, Y: highY},
			{X: centerX, Y: q3Y},
		})
		seriesPainter.LineStroke([]Point{
			{X: centerX, Y: q1Y},
			{X: centerX, Y: lowY},
		})
		seriesPainter.LineStroke([]Point{
			{X: capLeft, Y: highY},
			{X: capRight, Y: highY},
		})
		seriesPainter.LineStroke([]Point{
			{X: capLeft, Y: lowY},
			{X: capRight, Y: lowY},
		})

		// box
		seriesPainter.OverrideDrawingStyle(Style{
			FillColor:   fillColor,
			StrokeColor: strokeColor,
			StrokeWidth: 1,
		}).Rect(chart.Box{
			Top:    q3Y,
			Left:   boxLeft,
			Right:  boxRight,
			Bottom: q1Y,
		})

		// median
		seriesPainter.OverrideDrawingStyle(Style{
			StrokeColor: strokeColor,
			StrokeWidth: 2,
		}).LineStroke([]Point{
			{X: boxLeft, Y: medianY},
			{X: boxRight, Y: medianY},
		})

		// outliers
		// the spread is allowed to use the whole slot so that even many
		// overlapping outliers stay visible
		maxOffset := slotWidth >> 1
		if maxOffset < 1 {
			maxOffset = 1
		}
		outlierPoints := boxPlotOutlierPoints(stats.Outliers, yRange, centerX, maxOffset)
		if len(outlierPoints) != 0 {
			seriesPainter.OverrideDrawingStyle(Style{
				FillColor:   strokeColor,
				StrokeColor: strokeColor,
			}).Dots(outlierPoints)
		}
	}
	return p.box, nil
}

func (b *boxPlotChart) Render() (Box, error) {
	p := b.p
	opt := b.opt
	seriesList := opt.SeriesList
	// the series index is used for the color, the caller of this method does
	// not go through the chart dispatcher which initializes it
	seriesList.init()
	seriesList = seriesList.Filter(ChartTypeBoxPlot)
	xAxis, yAxisOptions := prepareBoxPlotAxis(opt.XAxis, opt.YAxisOptions, seriesList)
	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:        opt.Theme,
		Padding:      opt.Padding,
		SeriesList:   opt.SeriesList,
		XAxis:        xAxis,
		YAxisOptions: yAxisOptions,
		TitleOption:  opt.Title,
		LegendOption: opt.Legend,
		getMaxMin: func(axisIndex int) (float64, float64) {
			return getBoxPlotMaxMin(seriesList, axisIndex)
		},
	})
	if err != nil {
		return BoxZero, err
	}
	return b.render(renderResult, seriesList)
}
