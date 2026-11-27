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

	"github.com/dustin/go-humanize"
	"github.com/golang/freetype/truetype"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

const defaultParallelDivideCount = 4
const parallelAxisTickLength = 4
const parallelLabelOffset = 6

type parallelChart struct {
	p   *Painter
	opt *ParallelChartOption
}

// ParallelIndicator describes one dimension of a parallel coordinates chart.
// Every dimension has its own label and numeric range, which makes it possible
// to compare values with different units.
//
// It shares the same structure as RadarIndicator so that both chart types can
// reuse the same value definition.
type ParallelIndicator = RadarIndicator

// ParallelAxis is an alias of ParallelIndicator, which is the naming used by
// eCharts for the axis of a parallel coordinates chart.
type ParallelAxis = ParallelIndicator

type ParallelChartOption struct {
	// The theme
	Theme ColorPalette
	// The font
	Font *truetype.Font
	// The data series list, every series is one record
	SeriesList SeriesList
	// The padding of chart
	Padding Box
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// The indicator (axis) list of parallel chart. If it is empty the
	// dimensions are derived from the series data.
	ParallelIndicators []ParallelIndicator
	// The same as ParallelIndicators, which follows the eCharts naming.
	ParallelAxis []ParallelAxis
	// The same as ParallelIndicators.
	Indicators []ParallelIndicator
	// The x axis option, the axis data can be used as the dimension names
	// when no indicator is provided.
	XAxis XAxisOption
	// The count of segments of every axis, default value is 4
	DivideCount int
	// background is filled
	backgroundIsFilled bool
}

// NewParallelIndicators returns a parallel indicator list.
//
// With one value list the values are used as the maximum of every dimension
// (and the minimum defaults to 0), e.g.:
//
//	NewParallelIndicators([]string{"attack", "defense"}, []float64{100, 80})
//
// With two value lists the first is the minimum and the second the maximum:
//
//	NewParallelIndicators([]string{"attack", "defense"},
//		[]float64{-10, 0}, []float64{100, 80})
func NewParallelIndicators(names []string, values ...[]float64) []ParallelIndicator {
	if len(values) > 2 {
		return nil
	}
	minValues := make([]float64, len(names))
	maxValues := make([]float64, len(names))
	switch len(values) {
	case 1:
		if len(values[0]) != len(names) {
			return nil
		}
		copy(maxValues, values[0])
	case 2:
		if len(values[0]) != len(names) ||
			len(values[1]) != len(names) {
			return nil
		}
		copy(minValues, values[0])
		copy(maxValues, values[1])
	}
	return NewParallelIndicatorsFromRanges(names, minValues, maxValues)
}

// NewParallelIndicatorsFromRanges returns a parallel indicator list with
// explicit min and max value for every dimension.
func NewParallelIndicatorsFromRanges(names []string, minValues, maxValues []float64) []ParallelIndicator {
	if len(names) != len(minValues) || len(names) != len(maxValues) {
		return nil
	}
	indicators := make([]ParallelIndicator, len(names))
	for index, name := range names {
		indicators[index] = ParallelIndicator{
			Name: name,
			Min:  minValues[index],
			Max:  maxValues[index],
		}
	}
	return indicators
}

// NewParallelChart returns a parallel coordinates chart renderer
func NewParallelChart(p *Painter, opt ParallelChartOption) *parallelChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &parallelChart{
		p:   p,
		opt: &opt,
	}
}

type parallelDimension struct {
	name string
	min  float64
	max  float64
}

// isFiniteSeriesValue checks whether the value can be used to draw a point.
// The null value of the package (see SetNullValue) and non-finite values
// (NaN, +Inf, -Inf) are treated as missing values.
func isFiniteSeriesValue(value float64) bool {
	return value != nullValue &&
		!math.IsNaN(value) &&
		!math.IsInf(value, 0)
}

func isFiniteRangeValue(value float64) bool {
	return !math.IsNaN(value) &&
		!math.IsInf(value, 0)
}

// deriveParallelRange returns the min and max value of one dimension. Missing
// values and non-finite values are ignored.
func deriveParallelRange(seriesList SeriesList, index int) (float64, float64) {
	min := math.MaxFloat64
	max := -math.MaxFloat64
	found := false
	for _, series := range seriesList {
		if index >= len(series.Data) {
			continue
		}
		value := series.Data[index].Value
		if !isFiniteSeriesValue(value) {
			continue
		}
		found = true
		if value < min {
			min = value
		}
		if value > max {
			max = value
		}
	}
	if !found {
		return 0, 0
	}
	return min, max
}

// resolveParallelDimensions returns the dimension list for rendering. If no
// indicator is provided (or an indicator leaves both min and max as 0), the
// range is derived from the series data.
func resolveParallelDimensions(indicators []ParallelIndicator, seriesList SeriesList) []parallelDimension {
	count := len(indicators)
	if count == 0 {
		for _, series := range seriesList {
			if len(series.Data) > count {
				count = len(series.Data)
			}
		}
	}
	if count == 0 {
		return nil
	}
	dimensions := make([]parallelDimension, count)
	for index := 0; index < count; index++ {
		dimension := parallelDimension{}
		useExplicitRange := false
		if index < len(indicators) {
			indicator := indicators[index]
			dimension.name = indicator.Name
			// A zero min/max pair means that the range is not configured and
			// should be derived from the data. A real constant range with a
			// non-zero value is still treated as explicit.
			if isFiniteRangeValue(indicator.Min) &&
				isFiniteRangeValue(indicator.Max) &&
				!(indicator.Min == 0 && indicator.Max == 0) {
				dimension.min = indicator.Min
				dimension.max = indicator.Max
				useExplicitRange = true
			}
		}
		if !useExplicitRange {
			dimension.min, dimension.max = deriveParallelRange(seriesList, index)
		}
		dimensions[index] = dimension
	}
	return dimensions
}

// getParallelValuePercent returns the position (0 means the bottom of the
// axis and 1 the top) of the value. A constant dimension is always placed in
// the middle of the axis. Values outside the range are clamped. A reversed
// range (max < min) inverts the axis direction.
func getParallelValuePercent(value, min, max float64) (float64, bool) {
	if !isFiniteSeriesValue(value) {
		return 0, false
	}
	if !isFiniteRangeValue(min) ||
		!isFiniteRangeValue(max) ||
		min == max {
		return 0.5, true
	}
	percent := (value - min) / (max - min)
	if percent < 0 {
		percent = 0
	} else if percent > 1 {
		percent = 1
	}
	return percent, true
}

func defaultParallelValueFormatter(value float64) string {
	return humanize.FtoaWithDigits(value, 2)
}

// parallelTickTexts returns the tick labels of one dimension from bottom to
// top. A constant dimension only has one tick, which is placed in the middle
// of the axis.
func parallelTickTexts(dimension parallelDimension, divideCount int, formatter ValueFormatter) []string {
	if formatter == nil {
		formatter = defaultParallelValueFormatter
	}
	if dimension.min == dimension.max {
		return []string{
			formatter(dimension.min),
		}
	}
	if divideCount <= 0 {
		divideCount = defaultParallelDivideCount
	}
	texts := make([]string, divideCount+1)
	offset := (dimension.max - dimension.min) / float64(divideCount)
	for index := 0; index <= divideCount; index++ {
		texts[index] = formatter(dimension.min + float64(index)*offset)
	}
	return texts
}

type parallelLayout struct {
	// The x coordinate of every axis
	xList []int
	// The top of every axis
	top int
	// The bottom of every axis
	bottom int
	// The baseline of dimension names
	nameBaseline int
}

// getLayout calculates the position of every axis. Tick labels are drawn on
// the left of an axis, the names of the dimensions are drawn above the axes.
func (pc *parallelChart) getLayout(p *Painter, dimensions []parallelDimension, divideCount int) parallelLayout {
	width := p.Width()
	height := p.Height()

	formatter := ValueFormatter(p.valueFormatter)
	if formatter == nil {
		formatter = defaultParallelValueFormatter
	}

	maxTickWidth := 0
	textHeight := 0
	firstAxisNameHalfWidth := 0
	lastAxisNameHalfWidth := 0
	for index, dimension := range dimensions {
		if dimension.name != "" {
			box := p.MeasureText(dimension.name)
			if box.Height() > textHeight {
				textHeight = box.Height()
			}
			if index == 0 {
				firstAxisNameHalfWidth = box.Width()/2 + parallelLabelOffset
			}
			if index == len(dimensions)-1 {
				lastAxisNameHalfWidth = box.Width()/2 + parallelLabelOffset
			}
		}
		for _, text := range parallelTickTexts(dimension, divideCount, formatter) {
			box := p.MeasureText(text)
			if box.Width() > maxTickWidth {
				maxTickWidth = box.Width()
			}
			if box.Height() > textHeight {
				textHeight = box.Height()
			}
		}
	}
	if textHeight <= 0 {
		textHeight = labelFontSize
	}

	// The name of a dimension is drawn above its axis, while a tick label is
	// vertically centered on its tick.
	nameBaseline := textHeight
	topMargin := nameBaseline + textHeight/2 + parallelLabelOffset
	bottomMargin := textHeight/2 + parallelLabelOffset
	leftMargin := maxTickWidth + parallelAxisTickLength + parallelLabelOffset
	if leftMargin < firstAxisNameHalfWidth {
		leftMargin = firstAxisNameHalfWidth
	}
	rightMargin := lastAxisNameHalfWidth
	if rightMargin < parallelLabelOffset {
		rightMargin = parallelLabelOffset
	}
	// If the canvas is too narrow for the labels, the axes use the whole
	// width and the labels are clamped to the canvas.
	if leftMargin+rightMargin >= width-1 {
		leftMargin = 0
		rightMargin = 0
	}
	if topMargin+bottomMargin >= height-1 {
		topMargin = 0
		bottomMargin = 0
	}

	plotWidth := width - leftMargin - rightMargin
	if plotWidth < 1 {
		plotWidth = 1
	}
	top := topMargin
	bottom := height - bottomMargin
	if bottom <= top {
		top = 0
		bottom = height
	}

	xList := make([]int, len(dimensions))
	if len(dimensions) == 1 {
		// A single dimension is placed in the middle of the plot area.
		xList[0] = leftMargin + plotWidth>>1
	} else {
		for index := range dimensions {
			xList[index] = leftMargin + int(math.Round(
				float64(index)*float64(plotWidth)/float64(len(dimensions)-1)))
		}
	}
	return parallelLayout{
		xList:        xList,
		top:          top,
		bottom:       bottom,
		nameBaseline: nameBaseline,
	}
}

type parallelPointValue struct {
	point Point
	value float64
}

func (pc *parallelChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	opt := pc.opt
	theme := opt.Theme
	if theme == nil {
		theme = defaultTheme
	}
	indicators := opt.ParallelIndicators
	if len(indicators) == 0 {
		indicators = opt.ParallelAxis
	}
	if len(indicators) == 0 {
		indicators = opt.Indicators
	}
	if len(indicators) == 0 && len(opt.XAxis.Data) != 0 {
		// The dimension names can also be provided by the x axis data, the
		// range is then derived from the series data.
		for _, name := range opt.XAxis.Data {
			indicators = append(indicators, ParallelIndicator{
				Name: name,
			})
		}
	}
	dimensions := resolveParallelDimensions(indicators, seriesList)
	if len(dimensions) == 0 {
		return pc.p.box, nil
	}
	p := result.seriesPainter

	divideCount := opt.DivideCount
	if divideCount <= 0 {
		divideCount = defaultParallelDivideCount
	}

	textStyle := Style{
		FontColor: theme.GetTextColor(),
		FontSize:  labelFontSize,
		Font:      opt.Font,
	}
	p.OverrideTextStyle(textStyle)

	layout := pc.getLayout(p, dimensions, divideCount)
	formatter := ValueFormatter(p.valueFormatter)
	if formatter == nil {
		formatter = defaultParallelValueFormatter
	}
	axisRange := float64(layout.bottom - layout.top)

	// Draw the axes, ticks and labels
	axisStyle := Style{
		StrokeColor: theme.GetAxisStrokeColor(),
		StrokeWidth: 1,
	}
	p.SetDrawingStyle(axisStyle)
	for index, dimension := range dimensions {
		x := layout.xList[index]
		p.LineStroke([]Point{
			{
				X: x,
				Y: layout.top,
			},
			{
				X: x,
				Y: layout.bottom,
			},
		})

		texts := parallelTickTexts(dimension, divideCount, formatter)
		for tickIndex, text := range texts {
			percent := 0.5
			if len(texts) > 1 {
				percent = float64(tickIndex) / float64(len(texts)-1)
			}
			y := layout.bottom - int(math.Round(percent*axisRange))
			p.LineStroke([]Point{
				{
					X: x - parallelAxisTickLength,
					Y: y,
				},
				{
					X: x,
					Y: y,
				},
			})
			box := p.MeasureText(text)
			textX := x - parallelAxisTickLength - parallelLabelOffset - box.Width()
			if textX < 0 {
				textX = 0
			}
			p.Text(text, textX, y+box.Height()/2)
		}

		// The name of the dimension is centered above the axis
		if dimension.name != "" {
			box := p.MeasureText(dimension.name)
			textX := x - box.Width()/2
			if textX < 0 {
				textX = 0
			}
			if textX > p.Width()-box.Width() {
				textX = p.Width() - box.Width()
			}
			p.Text(dimension.name, textX, layout.nameBaseline)
		}
	}

	// Draw one polyline for every record. Missing values break the line into
	// separate segments and are never connected to another record.
	dotFillColor := drawing.ColorWhite
	for _, series := range seriesList {
		// A record is colored by its series index, which is the same color
		// that the legend uses for the series name. An explicit series color
		// allows multiple records to share one color (group coloring).
		color := theme.GetSeriesColor(series.index)
		if !series.Style.StrokeColor.IsZero() {
			color = series.Style.StrokeColor
		} else if !series.Style.FillColor.IsZero() {
			color = series.Style.FillColor
		}
		strokeWidth := defaultStrokeWidth
		var strokeDashArray []float64
		if series.Style.StrokeWidth != 0 {
			strokeWidth = series.Style.StrokeWidth
		}
		if series.Style.StrokeDashArray != nil {
			strokeDashArray = series.Style.StrokeDashArray
		}
		if theme.IsDark() {
			dotFillColor = color
		} else {
			dotFillColor = drawing.ColorWhite
		}

		// Split the record into continuous segments. A missing value only
		// interrupts the line, it never connects the values on both sides or
		// the values of another record.
		segments := make([][]Point, 0, 1)
		segment := make([]Point, 0, len(dimensions))
		validPoints := make([]Point, 0, len(dimensions))
		var pointValues []parallelPointValue
		appendSegment := func() {
			if len(segment) != 0 {
				segments = append(segments, segment)
				segment = make([]Point, 0, len(dimensions))
			}
		}
		for index, dimension := range dimensions {
			x := layout.xList[index]
			var value float64
			if index < len(series.Data) {
				value = series.Data[index].Value
			} else {
				// A record with fewer values than dimensions has a missing
				// value for the remaining dimensions.
				value = nullValue
			}
			percent, ok := getParallelValuePercent(value, dimension.min, dimension.max)
			if !ok {
				appendSegment()
				continue
			}
			point := Point{
				X: x,
				Y: layout.bottom - int(math.Round(percent*axisRange)),
			}
			segment = append(segment, point)
			validPoints = append(validPoints, point)
			pointValues = append(pointValues, parallelPointValue{
				point: point,
				value: value,
			})
		}
		appendSegment()
		if len(validPoints) == 0 {
			continue
		}

		p.SetDrawingStyle(Style{
			StrokeColor:     color,
			StrokeWidth:     strokeWidth,
			StrokeDashArray: strokeDashArray,
		})
		for _, points := range segments {
			p.LineStroke(points)
		}

		// Draw the points so that a single dimension record is still visible
		p.SetDrawingStyle(Style{
			StrokeColor: color,
			StrokeWidth: 1,
			FillColor:   dotFillColor,
		})
		p.Dots(validPoints)

		// The value labels are only drawn for the series that enables them
		if series.Label.Show {
			for _, item := range pointValues {
				text := NewValueLabelFormatter(seriesList.Names(), series.Label.Formatter)(
					series.index, item.value, -1)
				box := p.MeasureText(text)
				textX := item.point.X - box.Width()/2
				if textX < 0 {
					textX = 0
				}
				p.Text(text, textX, item.point.Y-box.Height())
			}
		}
	}

	return pc.p.box, nil
}

func (pc *parallelChart) Render() (Box, error) {
	p := pc.p
	opt := pc.opt
	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:      opt.Theme,
		Padding:    opt.Padding,
		SeriesList: opt.SeriesList,
		XAxis: XAxisOption{
			Show: FalseFlag(),
		},
		YAxisOptions: []YAxisOption{
			{
				Show: FalseFlag(),
			},
		},
		TitleOption:        opt.Title,
		LegendOption:       opt.Legend,
		backgroundIsFilled: opt.backgroundIsFilled,
	})
	if err != nil {
		return BoxZero, err
	}
	seriesList := opt.SeriesList.Filter(ChartTypeParallel)
	return pc.render(renderResult, seriesList)
}
