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
	// defaultScatterSymbolSize is the default diameter(px) of a scatter symbol
	defaultScatterSymbolSize = 10.0
	// defaultScatterMaxSymbolSize is the default max diameter(px) of a bubble
	defaultScatterMaxSymbolSize = 40.0
)

// symbolSizeMapper maps the non-negative size value of a scatter point
// to a bubble diameter in pixel. The mapping is linear and shared by all
// series so that the legend marker stays consistent with the bubbles.
type symbolSizeMapper struct {
	// defaultSize is used when the point has no size value or
	// the size mapping is not enabled
	defaultSize float64
	// minSize/maxSize are the diameter(px) boundaries of the mapping
	minSize float64
	maxSize float64
	// minValue/maxValue are the valid size value boundaries
	minValue float64
	maxValue float64
	// enabled means there are at least two distinct positive size values
	enabled bool
}

// newSymbolSizeMapper creates a bubble size mapper from the series data.
func newSymbolSizeMapper(seriesList SeriesList, defaultSize, minDiameter, maxDiameter float64) *symbolSizeMapper {
	if defaultSize <= 0 {
		defaultSize = defaultScatterSymbolSize
	}
	if minDiameter <= 0 {
		minDiameter = defaultSize
	}
	if maxDiameter <= 0 {
		maxDiameter = defaultScatterMaxSymbolSize
	}
	if maxDiameter < minDiameter {
		maxDiameter = minDiameter
	}
	maxValue, minValue := seriesList.GetScatterSizeExtent()
	m := &symbolSizeMapper{
		defaultSize: defaultSize,
		minSize:     minDiameter,
		maxSize:     maxDiameter,
	}
	// Mapping is enabled only when there are at least two distinct
	// positive size values.
	if minValue > 0 && maxValue > minValue {
		m.enabled = true
		m.minValue = minValue
		m.maxValue = maxValue
	}
	return m
}

// maxDiameter returns the biggest possible diameter rendered by the mapper.
// It is used to pad the axis range so every bubble's outer edge is contained.
func (m *symbolSizeMapper) maxDiameter() float64 {
	if m.enabled {
		return m.maxSize
	}
	return m.defaultSize
}

// diameter maps a size value to a bubble diameter(px).
// A zero, negative or non-finite size value falls back to the default size.
func (m *symbolSizeMapper) diameter(sizeValue float64) float64 {
	if !m.enabled || sizeValue <= 0 || !isFinite(sizeValue) {
		return m.defaultSize
	}
	ratio := (sizeValue - m.minValue) / (m.maxValue - m.minValue)
	if ratio < 0 {
		ratio = 0
	} else if ratio > 1 {
		ratio = 1
	}
	return m.minSize + ratio*(m.maxSize-m.minSize)
}

// newScatterRange creates an axis range whose bounds always contain
// minValue/maxValue (already adjusted for the bubble outer edge).
// NewRange may shrink the generated bounds for some data sets
// (e.g. negative-only data), therefore the result is clamped afterwards.
func newScatterRange(opt AxisRangeOption) axisRange {
	r := NewRange(opt)
	if r.min > opt.Min {
		r.min = opt.Min
	}
	if r.max < opt.Max {
		r.max = opt.Max
	}
	if r.max <= r.min {
		r.max = r.min + 1
	}
	return r
}

// buildScatterRange builds a value axis range for the scatter chart and
// guarantees that a bubble whose center sits on minValue/maxValue is fully
// contained in the plot area.
// It is a two pass calculation: the first pass produces a preliminary range
// whose real pixel/data scale is used to convert the bubble radius(px) into
// data units; the second pass feeds the padded min/max back into NewRange so
// that the axis keeps nice rounded ticks. If the rounded range still cannot
// reserve radiusPx pixels on both sides (possible only when the biggest
// bubble is large relative to the plot), an exact analytic range is used.
func buildScatterRange(p *Painter, minValue, maxValue, radiusPx float64, sizePx, divideCount int) axisRange {
	// No valid data: fall back to a deterministic 0~1 range
	if !isFinite(minValue) || !isFinite(maxValue) {
		minValue = 0
		maxValue = 1
	}
	first := newScatterRange(AxisRangeOption{
		Painter:     p,
		Min:         minValue,
		Max:         maxValue,
		Size:        sizePx,
		DivideCount: divideCount,
	})
	span := first.max - first.min
	var padding float64
	if span > 0 {
		padding = radiusPx * span / float64(sizePx)
	} else {
		// Degenerate span: treat one pixel as one data unit
		padding = radiusPx
	}
	r := newScatterRange(AxisRangeOption{
		Painter:     p,
		Min:         minValue - padding,
		Max:         maxValue + padding,
		Size:        sizePx,
		DivideCount: divideCount,
	})
	if scatterRangeContains(r, minValue, maxValue, radiusPx, sizePx) {
		return r
	}
	// Exact analytic fix: both sides reserve exactly radiusPx pixels.
	// span = dataSpan / (1 - 2*radiusPx/sizePx), which requires the
	// plot to be wider than the bubble diameter.
	n := float64(sizePx)
	dataSpan := maxValue - minValue
	if n > 2*radiusPx {
		if dataSpan <= 0 {
			// All points share one value: use a 1 unit/px scale
			r.min = minValue - radiusPx
			r.max = maxValue + radiusPx
		} else {
			finalSpan := dataSpan / (1 - 2*radiusPx/n)
			exactPadding := radiusPx * finalSpan / n
			r.min = minValue - exactPadding
			r.max = maxValue + exactPadding
		}
	} else {
		// The bubble is wider than the plot, full containment is impossible:
		// keep the best effort centered range deterministically.
		r.min = minValue - radiusPx
		r.max = maxValue + radiusPx
	}
	return r
}

// scatterRangeContains checks whether both sides of the range reserve
// at least radiusPx pixels for a bubble centered on minValue/maxValue.
func scatterRangeContains(r axisRange, minValue, maxValue, radiusPx float64, sizePx int) bool {
	span := r.max - r.min
	if span <= 0 || sizePx <= 0 {
		return false
	}
	dataPerPixel := span / float64(sizePx)
	minMarginPx := (minValue - r.min) / dataPerPixel
	maxMarginPx := (r.max - maxValue) / dataPerPixel
	return minMarginPx >= radiusPx && maxMarginPx >= radiusPx
}

type scatterChart struct {
	p   *Painter
	opt *ScatterChartOption
}

// ScatterChartOption is the option of scatter chart
type ScatterChartOption struct {
	// The theme
	Theme ColorPalette
	// The font
	Font *truetype.Font
	// The data series list
	SeriesList SeriesList
	// The x axis option
	XAxis XAxisOption
	// The padding of scatter chart
	Padding Box
	// The y axis option list
	YAxisOptions []YAxisOption
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// background is filled
	backgroundIsFilled bool
	// SymbolSize is the default diameter(px) of scatter symbol,
	// default value is 10
	SymbolSize float64
	// MinSymbolSize is the min diameter(px) used by the bubble size mapping,
	// default value is the SymbolSize
	MinSymbolSize float64
	// MaxSymbolSize is the max diameter(px) used by the bubble size mapping,
	// default value is 40
	MaxSymbolSize float64
}

// NewScatterChart returns a scatter chart renderer
func NewScatterChart(p *Painter, opt ScatterChartOption) *scatterChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &scatterChart{
		p:   p,
		opt: &opt,
	}
}

func (s *scatterChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	p := s.p
	opt := s.opt
	seriesPainter := result.seriesPainter
	xRange := result.xAxisRange
	if xRange == nil {
		return BoxZero, nil
	}
	mapper := result.symbolSizeMapper
	if mapper == nil {
		mapper = newSymbolSizeMapper(seriesList, opt.SymbolSize, opt.MinSymbolSize, opt.MaxSymbolSize)
	}
	theme := opt.Theme
	seriesNames := seriesList.Names()

	rendererList := make([]Renderer, 0)
	for index := range seriesList {
		series := seriesList[index]
		seriesColor := theme.GetSeriesColor(series.index)
		yRange := result.axisRanges[series.AxisIndex]

		var labelPainter *SeriesLabelPainter
		if series.Label.Show {
			labelPainter = NewSeriesLabelPainter(SeriesLabelPainterParams{
				P:           seriesPainter,
				SeriesNames: seriesNames,
				Label:       series.Label,
				Theme:       theme,
				Font:        opt.Font,
			})
			rendererList = append(rendererList, labelPainter)
		}

		fillColor := seriesColor
		if !series.Style.FillColor.IsZero() {
			fillColor = series.Style.FillColor
		}
		seriesPainter.SetDrawingStyle(Style{
			FillColor:   fillColor,
			StrokeColor: fillColor,
		})
		for _, item := range series.Data {
			// Null value, missing value and non-finite value are skipped deterministically
			if !isScatterDataValid(item) {
				continue
			}
			// Negative coordinates are supported, both axes are continuous value axes
			x := xRange.getHeight(item.XValue)
			y := yRange.getRestHeight(item.Value)
			radius := mapper.diameter(item.SymbolSize) / 2
			if radius <= 0 || math.IsNaN(radius) {
				continue
			}
			seriesPainter.Circle(radius, x, y)
			if labelPainter != nil {
				labelPainter.Add(LabelValue{
					Index:    index,
					Value:    item.Value,
					X:        x,
					Y:        y,
					FontSize: series.Label.FontSize,
				})
			}
		}
		// Flush per series so every series keeps its own color,
		// the raster renderer applies the style only on fill/stroke.
		seriesPainter.FillStroke()
	}
	err := doRender(rendererList...)
	if err != nil {
		return BoxZero, err
	}
	return p.box, nil
}

// Render renders the scatter chart
func (s *scatterChart) Render() (Box, error) {
	p := s.p
	opt := s.opt
	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:              opt.Theme,
		Padding:            opt.Padding,
		SeriesList:         opt.SeriesList,
		XAxis:              opt.XAxis,
		YAxisOptions:       opt.YAxisOptions,
		TitleOption:        opt.Title,
		LegendOption:       opt.Legend,
		backgroundIsFilled: opt.backgroundIsFilled,
		valueAxis:          true,
		SymbolSize:         opt.SymbolSize,
		MinSymbolSize:      opt.MinSymbolSize,
		MaxSymbolSize:      opt.MaxSymbolSize,
	})
	if err != nil {
		return BoxZero, err
	}
	seriesList := opt.SeriesList.Filter(ChartTypeScatter)
	return s.render(renderResult, seriesList)
}
