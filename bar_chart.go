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

type barChart struct {
	p   *Painter
	opt *BarChartOption
}

// NewBarChart returns a bar chart renderer
func NewBarChart(p *Painter, opt BarChartOption) *barChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &barChart{
		p:   p,
		opt: &opt,
	}
}

type BarChartOption struct {
	// The theme
	Theme ColorPalette
	// The font size
	Font *truetype.Font
	// The data series list
	SeriesList SeriesList
	// The x axis option
	XAxis XAxisOption
	// The padding of line chart
	Padding Box
	// The y axis option
	YAxisOptions []YAxisOption
	// The option of title
	Title TitleOption
	// The legend option
	Legend   LegendOption
	BarWidth int
	// Margin of bar
	BarMargin int
	// Stack the series of the same category into one bar,
	// positive values are accumulated upwards and negative values downwards from the zero line
	Stack bool
}

func (b *barChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	if b.opt.Stack {
		return b.stackRender(result, seriesList)
	}
	p := b.p
	opt := b.opt
	seriesPainter := result.seriesPainter

	xRange := NewRange(AxisRangeOption{
		Painter:     b.p,
		DivideCount: len(opt.XAxis.Data),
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
	if opt.BarMargin > 0 {
		barMargin = opt.BarMargin
	}
	seriesCount := len(seriesList)
	// 总的宽度-两个margin-(总数-1)的barMargin
	barWidth := (width - 2*margin - barMargin*(seriesCount-1)) / seriesCount
	if opt.BarWidth > 0 && opt.BarWidth < barWidth {
		barWidth = opt.BarWidth
		// 重新计算margin
		margin = (width - seriesCount*barWidth - barMargin*(seriesCount-1)) / 2
	}
	barMaxHeight := seriesPainter.Height()
	theme := opt.Theme
	seriesNames := seriesList.Names()

	markPointPainter := NewMarkPointPainter(seriesPainter)
	markLinePainter := NewMarkLinePainter(seriesPainter)
	rendererList := []Renderer{
		markPointPainter,
		markLinePainter,
	}
	for index := range seriesList {
		series := seriesList[index]
		yRange := result.axisRanges[series.AxisIndex]
		seriesColor := theme.GetSeriesColor(series.index)

		divideValues := xRange.AutoDivide()
		points := make([]Point, len(series.Data))
		var labelPainter *SeriesLabelPainter
		if series.Label.Show {
			labelPainter = NewSeriesLabelPainter(SeriesLabelPainterParams{
				P:           seriesPainter,
				SeriesNames: seriesNames,
				Label:       series.Label,
				Theme:       opt.Theme,
				Font:        opt.Font,
			})
			rendererList = append(rendererList, labelPainter)
		}

		for j, item := range series.Data {
			if j >= xRange.divideCount {
				continue
			}
			x := divideValues[j]
			x += margin
			if index != 0 {
				x += index * (barWidth + barMargin)
			}

			h := int(yRange.getHeight(item.Value))
			fillColor := seriesColor
			if !item.Style.FillColor.IsZero() {
				fillColor = item.Style.FillColor
			}
			top := barMaxHeight - h

			if series.RoundRadius <= 0 {
				seriesPainter.OverrideDrawingStyle(Style{
					FillColor: fillColor,
				}).Rect(chart.Box{
					Top:    top,
					Left:   x,
					Right:  x + barWidth,
					Bottom: barMaxHeight - 1,
				})
			} else {
				seriesPainter.OverrideDrawingStyle(Style{
					FillColor: fillColor,
				}).RoundedRect(chart.Box{
					Top:    top,
					Left:   x,
					Right:  x + barWidth,
					Bottom: barMaxHeight - 1,
				}, series.RoundRadius)
			}
			// 用于生成marker point
			points[j] = Point{
				// 居中的位置
				X: x + barWidth>>1,
				Y: top,
			}
			// 用于生成marker point
			points[j] = Point{
				// 居中的位置
				X: x + barWidth>>1,
				Y: top,
			}
			// 如果label不需要展示，则返回
			if labelPainter == nil {
				continue
			}
			y := barMaxHeight - h
			radians := float64(0)
			fontColor := series.Label.Color
			if series.Label.Position == PositionBottom {
				y = barMaxHeight
				radians = -math.Pi / 2
				if fontColor.IsZero() {
					if isLightColor(fillColor) {
						fontColor = defaultLightFontColor
					} else {
						fontColor = defaultDarkFontColor
					}
				}
			}
			labelPainter.Add(LabelValue{
				Index: index,
				Value: item.Value,
				X:     x + barWidth>>1,
				Y:     y,
				// 旋转
				Radians:   radians,
				FontColor: fontColor,
				Offset:    series.Label.Offset,
				FontSize:  series.Label.FontSize,
			})
		}

		markPointPainter.Add(markPointRenderOption{
			FillColor: seriesColor,
			Font:      opt.Font,
			Series:    series,
			Points:    points,
		})
		markLinePainter.Add(markLineRenderOption{
			FillColor:   seriesColor,
			FontColor:   opt.Theme.GetTextColor(),
			StrokeColor: seriesColor,
			Font:        opt.Font,
			Series:      series,
			Range:       yRange,
		})
	}
	// 最大、最小的mark point
	err := doRender(rendererList...)
	if err != nil {
		return BoxZero, err
	}

	return p.box, nil
}

// stackRender renders the series of the same category stacked into one bar,
// positive values are accumulated upwards and negative values downwards from the zero line
func (b *barChart) stackRender(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	p := b.p
	opt := b.opt
	seriesPainter := result.seriesPainter

	xRange := NewRange(AxisRangeOption{
		Painter:     b.p,
		DivideCount: len(opt.XAxis.Data),
		Size:        seriesPainter.Width(),
	})
	x0, x1 := xRange.GetRange(0)
	width := int(x1 - x0)
	// 堆叠模式下每个分类只有一根柱，因此只有两侧的margin
	margin := 10
	if width < 20 {
		margin = 2
	} else if width < 50 {
		margin = 5
	}
	barWidth := width - 2*margin
	if opt.BarWidth > 0 && opt.BarWidth < barWidth {
		barWidth = opt.BarWidth
		// 重新计算margin
		margin = (width - barWidth) / 2
	}
	if barWidth < 1 {
		barWidth = 1
	}
	barMaxHeight := seriesPainter.Height()
	theme := opt.Theme
	seriesNames := seriesList.Names()

	// y轴范围同时包含正、负值时，绘制零线
	for _, yRange := range result.axisRanges {
		if yRange.min < 0 && yRange.max > 0 {
			zeroY := barMaxHeight - yRange.getHeight(0)
			seriesPainter.OverrideDrawingStyle(Style{
				StrokeColor: theme.GetAxisStrokeColor(),
				StrokeWidth: 1,
			}).LineStroke([]Point{
				{X: 0, Y: zeroY},
				{X: seriesPainter.Width(), Y: zeroY},
			})
		}
	}

	markPointPainter := NewMarkPointPainter(seriesPainter)
	markLinePainter := NewMarkLinePainter(seriesPainter)
	rendererList := []Renderer{
		markPointPainter,
		markLinePainter,
	}
	divideValues := xRange.AutoDivide()
	// 同一分类的正、负值分别累计（按轴区分）
	type stackKey struct {
		axis     int
		category int
	}
	positiveSums := map[stackKey]float64{}
	negativeSums := map[stackKey]float64{}

	for index := range seriesList {
		series := seriesList[index]
		yRange := result.axisRanges[series.AxisIndex]
		seriesColor := theme.GetSeriesColor(series.index)

		points := make([]Point, len(series.Data))
		var labelPainter *SeriesLabelPainter
		if series.Label.Show {
			labelPainter = NewSeriesLabelPainter(SeriesLabelPainterParams{
				P:           seriesPainter,
				SeriesNames: seriesNames,
				Label:       series.Label,
				Theme:       opt.Theme,
				Font:        opt.Font,
			})
			rendererList = append(rendererList, labelPainter)
		}
		zeroY := barMaxHeight - yRange.getHeight(0)

		for j, item := range series.Data {
			if j >= xRange.divideCount {
				continue
			}
			x := divideValues[j] + margin
			// 非法数值（空值、NaN、Inf）按缺值处理，不参与堆叠
			if !isValidValue(item.Value) {
				points[j] = Point{
					X: x + barWidth>>1,
					Y: zeroY,
				}
				continue
			}
			value := item.Value
			key := stackKey{
				axis:     series.AxisIndex,
				category: j,
			}
			var top, bottom int
			if value >= 0 {
				base := positiveSums[key]
				positiveSums[key] = base + value
				top = barMaxHeight - yRange.getHeight(base+value)
				bottom = barMaxHeight - yRange.getHeight(base)
			} else {
				base := negativeSums[key]
				negativeSums[key] = base + value
				top = barMaxHeight - yRange.getHeight(base)
				bottom = barMaxHeight - yRange.getHeight(base+value)
			}
			// 限制在绘图区域内
			if top < 0 {
				top = 0
			}
			if bottom > barMaxHeight-1 {
				bottom = barMaxHeight - 1
			}

			fillColor := seriesColor
			if !item.Style.FillColor.IsZero() {
				fillColor = item.Style.FillColor
			}
			if series.RoundRadius <= 0 {
				seriesPainter.OverrideDrawingStyle(Style{
					FillColor: fillColor,
				}).Rect(chart.Box{
					Top:    top,
					Left:   x,
					Right:  x + barWidth,
					Bottom: bottom,
				})
			} else {
				seriesPainter.OverrideDrawingStyle(Style{
					FillColor: fillColor,
				}).RoundedRect(chart.Box{
					Top:    top,
					Left:   x,
					Right:  x + barWidth,
					Bottom: bottom,
				}, series.RoundRadius)
			}
			// mark point使用堆叠段远离零线的一端
			pointY := top
			if value < 0 {
				pointY = bottom
			}
			points[j] = Point{
				// 居中的位置
				X: x + barWidth>>1,
				Y: pointY,
			}
			// 如果label不需要展示，则返回
			if labelPainter == nil {
				continue
			}
			labelPainter.Add(LabelValue{
				Index: index,
				Value: value,
				X:     x + barWidth>>1,
				Y:     pointY,
				// 旋转
				Radians:   0,
				FontColor: series.Label.Color,
				Offset:    series.Label.Offset,
				FontSize:  series.Label.FontSize,
			})
		}

		markPointPainter.Add(markPointRenderOption{
			FillColor: seriesColor,
			Font:      opt.Font,
			Series:    series,
			Points:    points,
		})
		markLinePainter.Add(markLineRenderOption{
			FillColor:   seriesColor,
			FontColor:   opt.Theme.GetTextColor(),
			StrokeColor: seriesColor,
			Font:        opt.Font,
			Series:      series,
			Range:       yRange,
		})
	}
	// 最大、最小的mark point
	err := doRender(rendererList...)
	if err != nil {
		return BoxZero, err
	}

	return p.box, nil
}

func (b *barChart) Render() (Box, error) {
	p := b.p
	opt := b.opt
	// 先初始化，保证series的type已设置为默认值
	opt.SeriesList.init()
	seriesList := opt.SeriesList.Filter(ChartTypeLine)
	renderOpt := defaultRenderOption{
		Theme:        opt.Theme,
		Padding:      opt.Padding,
		SeriesList:   opt.SeriesList,
		XAxis:        opt.XAxis,
		YAxisOptions: opt.YAxisOptions,
		TitleOption:  opt.Title,
		LegendOption: opt.Legend,
	}
	if opt.Stack {
		renderOpt.stackSeriesList = seriesList
	}
	renderResult, err := defaultRender(p, renderOpt)
	if err != nil {
		return BoxZero, err
	}
	return b.render(renderResult, seriesList)
}
