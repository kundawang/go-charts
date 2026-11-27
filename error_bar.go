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
)

const (
	// The default total width of the end cap of an error bar.
	defaultErrorBarCapWidth = 8
	// The default stroke width of an error bar.
	defaultErrorBarStrokeWidth = 1.0
)

// SeriesErrorBar defines the error bar of a series.
// The lower and upper bounds of each data item are set by
// SeriesData.LowerBound and SeriesData.UpperBound. Error bars are supported
// by line and bar charts.
//
// The error bar is rendered automatically when the series data has lower and
// upper bounds. Set Show to *false to keep the original output, or use
// NewSeriesErrorBar to enable it explicitly.
type SeriesErrorBar struct {
	// Show flag for error bar. Nil means the error bar is shown when the
	// series data has valid lower and upper bounds; set this to *false to
	// disable the error bar.
	Show *bool
	// The total width of the end cap of the error bar, the default value is 8
	CapWidth int
	// The stroke width of the error bar, the default value is 1
	StrokeWidth float64
	// The color of the error bar. The color of the series is used if it is zero.
	Color Color
}

// NewSeriesErrorBar returns a series error bar whose show flag is true.
// The optional capWidth sets the total width of the end cap.
func NewSeriesErrorBar(capWidth ...int) SeriesErrorBar {
	opt := SeriesErrorBar{
		Show: TrueFlag(),
	}
	if len(capWidth) != 0 && capWidth[0] > 0 {
		opt.CapWidth = capWidth[0]
	}
	return opt
}

// isShow returns whether the error bar should be rendered. The error bar needs
// at least one valid bound pair, and can be disabled by Show.
func (s SeriesErrorBar) isShow(hasBounds bool) bool {
	if s.Show != nil {
		return *s.Show && hasBounds
	}
	return hasBounds
}

// getColor returns the color of the error bar. The color of the series is used
// if the error bar has no color.
func (s SeriesErrorBar) getColor(seriesColor Color) Color {
	if s.Color.IsZero() {
		return seriesColor
	}
	return s.Color
}

// isFiniteValue returns whether the value can be used to render a chart.
// The null value (see SetNullValue) is not a valid value.
func isFiniteValue(value float64) bool {
	return value != nullValue &&
		!math.IsNaN(value) &&
		!math.IsInf(value, 0)
}

// getErrorBarBounds returns the normalized lower and upper bounds of the error
// bar of the current data item.
// The second return value is false when the error bar should not be rendered:
// the bounds are not set, the value is missing, or a bound is not a finite
// value. Reversed bounds are swapped so that lower always <= upper. A bound
// pair with the same lower and upper value is a valid zero-width interval.
func (d SeriesData) getErrorBarBounds() (float64, float64, bool) {
	if d.LowerBound == nil || d.UpperBound == nil {
		return 0, 0, false
	}
	// A missing value means the whole sample is not available, the error bar
	// must not be connected to the neighbor samples.
	if !isFiniteValue(d.Value) {
		return 0, 0, false
	}
	lower := *d.LowerBound
	upper := *d.UpperBound
	if !isFiniteValue(lower) || !isFiniteValue(upper) {
		return 0, 0, false
	}
	// Reversed interval: normalize instead of dropping it.
	if lower > upper {
		lower, upper = upper, lower
	}
	return lower, upper, true
}

// hasErrorBarBounds returns whether any data item of the series has valid
// lower and upper bounds.
func (s *Series) hasErrorBarBounds() bool {
	for _, item := range s.Data {
		if _, _, ok := item.getErrorBarBounds(); ok {
			return true
		}
	}
	return false
}

type errorBarItem struct {
	// The x coordinate of the error bar
	X int
	// The y coordinate of the lower bound
	LowerY int
	// The y coordinate of the upper bound
	UpperY int
}

type errorBarRenderOption struct {
	StrokeColor Color
	StrokeWidth float64
	CapWidth    int
	Items       []errorBarItem
}

type errorBarPainter struct {
	p       *Painter
	options []errorBarRenderOption
}

// NewErrorBarPainter returns an error bar renderer
func NewErrorBarPainter(p *Painter) *errorBarPainter {
	return &errorBarPainter{
		p:       p,
		options: make([]errorBarRenderOption, 0),
	}
}

func (e *errorBarPainter) Add(opt errorBarRenderOption) {
	e.options = append(e.options, opt)
}

func (e *errorBarPainter) Render() (Box, error) {
	painter := e.p
	// The valid drawing area of the series painter.
	height := painter.Height()
	for _, opt := range e.options {
		if len(opt.Items) == 0 {
			continue
		}
		strokeWidth := opt.StrokeWidth
		if strokeWidth <= 0 {
			strokeWidth = defaultErrorBarStrokeWidth
		}
		capWidth := opt.CapWidth
		if capWidth <= 0 {
			capWidth = defaultErrorBarCapWidth
		}
		leftWidth := capWidth >> 1
		rightWidth := capWidth - leftWidth
		painter.OverrideDrawingStyle(Style{
			StrokeColor: opt.StrokeColor,
			StrokeWidth: strokeWidth,
		})
		for _, item := range opt.Items {
			// Keep the error bar inside the series painter. An out of range
			// bound is clipped to the axis boundary instead of being drawn
			// outside the plot area.
			lowerY := clampInt(item.LowerY, 0, height)
			upperY := clampInt(item.UpperY, 0, height)
			if lowerY < upperY {
				lowerY, upperY = upperY, lowerY
			}
			// A zero-width interval is a single cap at the value position.
			if upperY == lowerY {
				painter.LineStroke([]Point{
					{
						X: item.X - leftWidth,
						Y: upperY,
					},
					{
						X: item.X + rightWidth,
						Y: upperY,
					},
				})
				continue
			}
			// The interval line
			painter.LineStroke([]Point{
				{
					X: item.X,
					Y: upperY,
				},
				{
					X: item.X,
					Y: lowerY,
				},
			})
			// The end caps
			painter.LineStroke([]Point{
				{
					X: item.X - leftWidth,
					Y: upperY,
				},
				{
					X: item.X + rightWidth,
					Y: upperY,
				},
			})
			painter.LineStroke([]Point{
				{
					X: item.X - leftWidth,
					Y: lowerY,
				},
				{
					X: item.X + rightWidth,
					Y: lowerY,
				},
			})
		}
	}
	return BoxZero, nil
}
