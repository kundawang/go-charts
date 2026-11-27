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
	"github.com/wcharczuk/go-chart/v2"
)

// default colors of waterfall chart
var (
	// the color for the item which value is increased
	defaultWaterfallUpColor = Color{R: 145, G: 204, B: 117, A: 255}
	// the color for the item which value is decreased
	defaultWaterfallDownColor = Color{R: 238, G: 102, B: 102, A: 255}
	// the color for the initial value and the total value
	defaultWaterfallTotalColor = Color{R: 84, G: 112, B: 198, A: 255}
)

const defaultWaterfallTotalName = "Total"

// WaterfallSegment describes a floating bar of the waterfall chart,
// it is the range from the previous cumulative value to the new cumulative value.
type WaterfallSegment struct {
	// The cumulative value before the item
	Start float64
	// The cumulative value after the item
	End float64
	// The change value of the item (the initial value for the first segment)
	Value float64
	// The flag for null(missing) value, a null value is treated as zero change
	IsNull bool
}

// NewWaterfallSegments returns the segments of the waterfall chart.
// The first segment is from 0 to the initial value, each of the remaining
// segments is from the previous cumulative value to the new cumulative value.
// e.g. initial value 0 and changes [+5, -2, +4] return segments
// [0->0, 0->5, 5->3, 3->7] and the total value is 7.
func NewWaterfallSegments(initial float64, changes []float64) []WaterfallSegment {
	if initial == nullValue {
		initial = 0
	}
	segments := make([]WaterfallSegment, 0, len(changes)+1)
	segments = append(segments, WaterfallSegment{
		Start: 0,
		End:   initial,
		Value: initial,
	})
	cum := initial
	for _, v := range changes {
		isNull := v == nullValue
		if isNull {
			v = 0
		}
		next := cum + v
		segments = append(segments, WaterfallSegment{
			Start:  cum,
			End:    next,
			Value:  v,
			IsNull: isNull,
		})
		cum = next
	}
	return segments
}

// WaterfallTotal returns the total value of the waterfall segments
func WaterfallTotal(segments []WaterfallSegment) float64 {
	if len(segments) == 0 {
		return 0
	}
	return segments[len(segments)-1].End
}

// newWaterfallSegmentsFromSeries returns the segments of a waterfall series,
// the first data item is the initial value and the others are the changes.
func newWaterfallSegmentsFromSeries(series Series) []WaterfallSegment {
	if len(series.Data) == 0 {
		return nil
	}
	changes := make([]float64, 0, len(series.Data)-1)
	for _, item := range series.Data[1:] {
		changes = append(changes, item.Value)
	}
	return NewWaterfallSegments(series.Data[0].Value, changes)
}

// getWaterfallMaxMin returns the max and min value of all the cumulative
// values(including the intermediate values, 0 and the total value),
// so that the auto range of the axis contains every floating bar.
func getWaterfallMaxMin(seriesList SeriesList, axisIndex int) (float64, float64) {
	max := 0.0
	min := 0.0
	for _, series := range seriesList {
		if series.AxisIndex != axisIndex {
			continue
		}
		for _, segment := range newWaterfallSegmentsFromSeries(series) {
			max = math.Max(max, math.Max(segment.Start, segment.End))
			min = math.Min(min, math.Min(segment.Start, segment.End))
		}
	}
	return max, min
}

// padWaterfallXAxisData pads the x axis data for the waterfall chart,
// the name of the total bar is appended if it is not specified.
func padWaterfallXAxisData(data []string, seriesList SeriesList, totalName string) []string {
	if totalName == "" {
		totalName = defaultWaterfallTotalName
	}
	count := 0
	for _, series := range seriesList {
		if len(series.Data) > count {
			count = len(series.Data)
		}
	}
	// add one for the total bar
	count++
	if len(data) >= count {
		return data
	}
	result := make([]string, count)
	copy(result, data)
	for i := len(data); i < count; i++ {
		if i == count-1 {
			result[i] = totalName
		}
	}
	return result
}

type waterfallChart struct {
	p   *Painter
	opt *WaterfallChartOption
}

// NewWaterfallChart returns a waterfall chart renderer
func NewWaterfallChart(p *Painter, opt WaterfallChartOption) *waterfallChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &waterfallChart{
		p:   p,
		opt: &opt,
	}
}

type WaterfallChartOption struct {
	// The theme
	Theme ColorPalette
	// The font size
	Font *truetype.Font
	// The data series list, the first data item of the series is the initial
	// value and the others are the ordered changes
	SeriesList SeriesList
	// The x axis option
	XAxis XAxisOption
	// The padding of chart
	Padding Box
	// The y axis option
	YAxisOptions []YAxisOption
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// The width of bar
	BarWidth int
	// The color of the bar which value is increased
	UpColor Color
	// The color of the bar which value is decreased
	DownColor Color
	// The color of the initial value bar and the total value bar
	TotalColor Color
	// The name of the total bar, default value is "Total"
	TotalName string
}

// waterfallBar describes a bar to be drawn
type waterfallBar struct {
	// The index of the x axis group
	index int
	// The start value(bottom or top) of the bar
	start float64
	// The end value(bottom or top) of the bar
	end float64
	// The value of the item
	value float64
	// The color of the bar
	color Color
	// The label of the bar, empty means no label
	label string
}

func (w *waterfallChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	p := w.p
	opt := w.opt
	seriesPainter := result.seriesPainter
	theme := opt.Theme

	upColor := opt.UpColor
	if upColor.IsZero() {
		upColor = defaultWaterfallUpColor
	}
	downColor := opt.DownColor
	if downColor.IsZero() {
		downColor = defaultWaterfallDownColor
	}
	totalColor := opt.TotalColor
	if totalColor.IsZero() {
		totalColor = defaultWaterfallTotalColor
	}

	formatter := commafWithDigits
	if seriesPainter.valueFormatter != nil {
		formatter = seriesPainter.valueFormatter
	}

	// the max count of the data items
	maxItemCount := 0
	for _, series := range seriesList {
		if len(series.Data) > maxItemCount {
			maxItemCount = len(series.Data)
		}
	}
	if maxItemCount == 0 {
		return p.box, nil
	}
	// the count of the x axis groups, add one for the total bar
	divideCount := maxItemCount + 1
	if len(opt.XAxis.Data) > divideCount {
		divideCount = len(opt.XAxis.Data)
	}

	xRange := NewRange(AxisRangeOption{
		Painter:     p,
		DivideCount: divideCount,
		Size:        seriesPainter.Width(),
	})
	x0, x1 := xRange.GetRange(0)
	width := int(x1 - x0)
	// 每一块之间的margin
	margin := 10
	// 每一个bar之间的margin
	barMargin := 5
	if width < 20 {
		margin = 2
		barMargin = 2
	} else if width < 50 {
		margin = 5
		barMargin = 3
	}
	seriesCount := len(seriesList)
	// 总的宽度-两个margin-(总数-1)的barMargin
	barWidth := (width - 2*margin - barMargin*(seriesCount-1)) / seriesCount
	if opt.BarWidth > 0 && opt.BarWidth < barWidth {
		barWidth = opt.BarWidth
		// 重新计算margin
		margin = (width - seriesCount*barWidth - barMargin*(seriesCount-1)) / 2
	}
	// 保证bar的宽度至少为1，避免大量项目时宽度为0
	if barWidth < 1 {
		barWidth = 1
	}
	if margin < 0 {
		margin = 0
	}
	barMaxHeight := seriesPainter.Height()
	divideValues := xRange.AutoDivide()

	connectorColor := theme.GetAxisStrokeColor()
	for index := range seriesList {
		series := seriesList[index]
		yRange := result.axisRanges[series.AxisIndex]
		segments := newWaterfallSegmentsFromSeries(series)
		if len(segments) == 0 {
			continue
		}

		// 生成每一项的浮动柱以及最后的合计柱
		bars := make([]waterfallBar, 0, len(segments)+1)
		for j, segment := range segments {
			color := totalColor
			label := formatter(segment.Value)
			if j != 0 {
				if segment.Value >= 0 {
					color = upColor
					label = "+" + label
				} else {
					color = downColor
				}
			}
			if segment.IsNull {
				label = ""
			}
			bars = append(bars, waterfallBar{
				index: j,
				start: segment.Start,
				end:   segment.End,
				value: segment.Value,
				color: color,
				label: label,
			})
		}
		// 最后的合计柱
		total := WaterfallTotal(segments)
		bars = append(bars, waterfallBar{
			index: maxItemCount,
			start: 0,
			end:   total,
			value: total,
			color: totalColor,
			label: formatter(total),
		})

		// 画浮动柱
		prevRight := -1
		prevY := 0
		for _, bar := range bars {
			if bar.index >= xRange.divideCount {
				continue
			}
			x := divideValues[bar.index]
			x += margin
			if index != 0 {
				x += index * (barWidth + barMargin)
			}
			yStart := yRange.getHeight(bar.start)
			yEnd := yRange.getHeight(bar.end)
			top := barMaxHeight - chart.MaxInt(yStart, yEnd)
			bottom := barMaxHeight - chart.MinInt(yStart, yEnd)
			// 零变化时保证柱至少有1px的高度
			if bottom <= top {
				bottom = top + 1
			}
			if bottom > barMaxHeight-1 {
				bottom = barMaxHeight - 1
			}
			if top >= bottom {
				top = bottom - 1
			}
			seriesPainter.OverrideDrawingStyle(Style{
				FillColor: bar.color,
			}).Rect(chart.Box{
				Top:    top,
				Left:   x,
				Right:  x + barWidth,
				Bottom: bottom,
			})

			// 连接线，从前一个柱的结束位置水平连接到当前柱
			if prevRight >= 0 {
				seriesPainter.OverrideDrawingStyle(Style{
					StrokeColor:     connectorColor,
					StrokeWidth:     1,
					StrokeDashArray: []float64{4, 2},
				}).LineStroke([]Point{
					{
						X: prevRight,
						Y: prevY,
					},
					{
						X: x,
						Y: prevY,
					},
				})
			}
			prevRight = x + barWidth
			prevY = barMaxHeight - yEnd

			// 数值标签
			if !series.Label.Show || bar.label == "" {
				continue
			}
			fontColor := series.Label.Color
			if fontColor.IsZero() {
				fontColor = theme.GetTextColor()
			}
			fontSize := series.Label.FontSize
			if fontSize == 0 {
				fontSize = labelFontSize
			}
			seriesPainter.OverrideTextStyle(Style{
				FontColor: fontColor,
				FontSize:  fontSize,
				Font:      opt.Font,
			})
			textBox := seriesPainter.MeasureText(bar.label)
			textX := x + (barWidth-textBox.Width())>>1
			textY := top - 2
			if textY < textBox.Height() {
				textY = textBox.Height()
			}
			seriesPainter.Text(bar.label, textX, textY)
		}
	}

	return p.box, nil
}

func (w *waterfallChart) Render() (Box, error) {
	p := w.p
	opt := w.opt
	seriesList := opt.SeriesList.Filter(ChartTypeWaterfall)
	xAxis := opt.XAxis
	xAxis.Data = padWaterfallXAxisData(xAxis.Data, seriesList, opt.TotalName)
	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:        opt.Theme,
		Padding:      opt.Padding,
		SeriesList:   opt.SeriesList,
		XAxis:        xAxis,
		YAxisOptions: opt.YAxisOptions,
		TitleOption:  opt.Title,
		LegendOption: opt.Legend,
		getMaxMin: func(axisIndex int) (float64, float64) {
			return getWaterfallMaxMin(seriesList, axisIndex)
		},
	})
	if err != nil {
		return BoxZero, err
	}
	return w.render(renderResult, seriesList)
}

// NewWaterfallSeriesList returns a series list for waterfall chart,
// the first value is the initial value and the others are the ordered changes.
func NewWaterfallSeriesList(initial float64, changes []float64) SeriesList {
	values := make([]float64, 0, len(changes)+1)
	values = append(values, initial)
	values = append(values, changes...)
	return SeriesList{
		NewSeriesFromValues(values, ChartTypeWaterfall),
	}
}
