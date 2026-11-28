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
	"strconv"

	"github.com/golang/freetype/truetype"
	"github.com/wcharczuk/go-chart/v2"
)

// Interval is one segment of the interval timeline chart. All the intervals
// share the same continuous x axis, the intervals of the same track are drawn
// in the same category band and the overlapping ones get different sub rows.
type Interval struct {
	// The track(category) of the interval, all the intervals of a track are
	// displayed in the same band. The tracks are ordered by their first
	// appearance in the interval list.
	Track string
	// The begin of the interval on the continuous x axis
	Start float64
	// The end of the interval on the continuous x axis.
	// If it is less than Start the two values are swapped.
	End float64
	// The label of the interval, empty means no label
	Label string
	// The style of the interval, only the fill color is used.
	// The color of the track is used if the fill color is empty.
	Style Style
}

// IntervalChartOption is the option of the interval timeline chart
type IntervalChartOption struct {
	// The theme
	Theme ColorPalette
	// The font
	Font *truetype.Font
	// The data series list, every series is a track and its intervals are the
	// segments of the track
	SeriesList SeriesList
	// The x axis option, the tick labels are generated from the interval range
	XAxis XAxisOption
	// The padding of chart
	Padding Box
	// The y axis option list, the data of the first y axis are the tracks
	YAxisOptions []YAxisOption
	// The option of title
	Title TitleOption
	// The legend option
	Legend LegendOption
	// The max height of an interval bar, the default value is calculated
	// from the height of the track band
	BarHeight int
}

type intervalChart struct {
	p   *Painter
	opt *IntervalChartOption
}

// NewIntervalChart returns an interval timeline chart renderer
func NewIntervalChart(p *Painter, opt IntervalChartOption) *intervalChart {
	if opt.Theme == nil {
		opt.Theme = defaultTheme
	}
	return &intervalChart{
		p:   p,
		opt: &opt,
	}
}

func isFiniteFloat(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// normalizeInterval normalizes one interval. The intervals whose start or end
// is not a finite number are ignored, the reversed intervals are swapped so
// that start is always not greater than end.
func normalizeInterval(item Interval) (Interval, bool) {
	if !isFiniteFloat(item.Start) || !isFiniteFloat(item.End) {
		return item, false
	}
	if item.End < item.Start {
		item.Start, item.End = item.End, item.Start
	}
	return item, true
}

// normalizeIntervals returns the usable intervals in their original order
func normalizeIntervals(intervals []Interval) []Interval {
	result := make([]Interval, 0, len(intervals))
	for _, item := range intervals {
		normalized, ok := normalizeInterval(item)
		if !ok {
			continue
		}
		result = append(result, normalized)
	}
	return result
}

// assignIntervalRows implments the sub row assignment of the intervals which
// are already grouped by track. It returns the row of every interval and the
// number of rows used by every track.
func assignIntervalRows(intervals []Interval) (rows []int, counts []int, indexes map[string]int, tracks []string) {
	rows = make([]int, len(intervals))
	indexes = make(map[string]int)
	tracks = make([]string, 0)
	normalized := make([]Interval, len(intervals))
	valid := make([]int, 0, len(intervals))
	for index, item := range intervals {
		rows[index] = -1
		value, ok := normalizeInterval(item)
		if !ok {
			continue
		}
		normalized[index] = value
		valid = append(valid, index)
		if _, ok := indexes[value.Track]; !ok {
			indexes[value.Track] = len(tracks)
			tracks = append(tracks, value.Track)
		}
	}

	rowEnds := make([][]float64, len(tracks))
	counts = make([]int, len(tracks))

	// handle the intervals by the start time so the result does not depend on
	// the order of the input
	sort.SliceStable(valid, func(i, j int) bool {
		a := normalized[valid[i]]
		b := normalized[valid[j]]
		if a.Start != b.Start {
			return a.Start < b.Start
		}
		if a.End != b.End {
			return a.End < b.End
		}
		return valid[i] < valid[j]
	})

	for _, index := range valid {
		item := normalized[index]
		trackIndex := indexes[item.Track]
		ends := rowEnds[trackIndex]
		row := -1
		for i, end := range ends {
			// only touching at the endpoint can reuse the row
			if item.Start >= end {
				row = i
				break
			}
		}
		if row == -1 {
			row = len(ends)
			ends = append(ends, item.End)
		} else {
			// the intervals are sorted by the start time, the new end is the
			// last end of the row
			ends[row] = item.End
		}
		rowEnds[trackIndex] = ends
		rows[index] = row
		if row+1 > counts[trackIndex] {
			counts[trackIndex] = row + 1
		}
	}
	return rows, counts, indexes, tracks
}

// AssignIntervalRows returns the sub row index of every interval. The result
// is aligned with the input list, the row of an interval whose start or end is
// not a finite number is -1.
//
// The intervals of the same track which overlap are placed in different rows,
// the intervals which only touch at the endpoint(one ends at the start of the
// other) reuse the same row.
func AssignIntervalRows(intervals []Interval) []int {
	rows, _, _, _ := assignIntervalRows(intervals)
	return rows
}

// intervalMinMax returns the min start and the max end of the usable intervals
func intervalMinMax(intervals []Interval) (float64, float64, bool) {
	min := math.MaxFloat64
	max := -math.MaxFloat64
	found := false
	for _, item := range intervals {
		value, ok := normalizeInterval(item)
		if !ok {
			continue
		}
		found = true
		if value.Start < min {
			min = value.Start
		}
		if value.End > max {
			max = value.End
		}
	}
	if !found {
		return 0, 0, false
	}
	return min, max, true
}

// intervalAxisStep returns a nice step of 1, 2, 5 (or 10) multiplied by a
// power of 10 for the value axis. The step is rounded up so that the count of
// the ticks generated from it never exceeds the requested divide count.
func intervalAxisStep(value float64) float64 {
	if value <= 0 || !isFiniteFloat(value) {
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
	return roundIntervalFloat(step * exp)
}

// roundIntervalFloat removes the float error of the calculated values. The
// rounding precision follows the magnitude of the value, so the large values
// such as the timestamps do not lose their low digits.
func roundIntervalFloat(value float64) float64 {
	if value == 0 || !isFiniteFloat(value) {
		return value
	}
	exp := math.Pow(10, math.Floor(math.Log10(math.Abs(value)))-9)
	return math.Round(value/exp) * exp
}

// newIntervalAxisRange returns the range of the continuous x axis. The range
// covers every interval and both sides are padded so that the bars do not
// touch the frame. It works for the negative, constant and large values.
func newIntervalAxisRange(p *Painter, intervals []Interval, size int, divideCount int) axisRange {
	if divideCount <= 0 {
		divideCount = defaultAxisDivideCount
	}
	min, max, ok := intervalMinMax(intervals)
	if !ok {
		min, max = 0, 1
	}
	span := max - min
	padding := math.Abs(span) * 0.05
	if span == 0 {
		// a single instant or the same range, the padding can not depend on
		// the span which is zero
		padding = math.Abs(max) * 0.05
		if padding == 0 {
			padding = 1
		}
	}
	low := min - padding
	high := max + padding
	step := intervalAxisStep((high - low) / float64(divideCount))
	axisMin := roundIntervalFloat(math.Floor(low/step) * step)
	axisMax := roundIntervalFloat(math.Ceil(high/step) * step)
	// the padding should not create a negative tick for the timeline which
	// starts at zero
	if min >= 0 && axisMin < 0 {
		axisMin = 0
	}
	if axisMax <= axisMin {
		axisMax = axisMin + step
	}
	count := int(math.Round((axisMax - axisMin) / step))
	if count < 1 {
		count = 1
	}
	return axisRange{
		p:           p,
		divideCount: count,
		min:         axisMin,
		max:         axisMax,
		size:        size,
	}
}

// formatIntervalAxisValue formats a tick of the continuous x axis. The raw
// value is kept instead of the short "k"/"M"/"G" form of the other charts, so
// the large values(timestamps) are still distinguishable from each other.
func formatIntervalAxisValue(value float64) string {
	return strconv.FormatFloat(roundIntervalFloat(value), 'f', -1, 64)
}

// reverseStringSliceCopy returns a reversed copy of the string list
func reverseStringSliceCopy(values []string) []string {
	result := make([]string, len(values))
	for index, value := range values {
		result[len(values)-1-index] = value
	}
	return result
}

// intervalSeriesNames returns the track names of the interval series list. The
// series name is used first, the name of the first interval track is used when
// the series name is empty.
func intervalSeriesNames(seriesList SeriesList) []string {
	names := make([]string, len(seriesList))
	for index, series := range seriesList {
		if series.Name != "" {
			names[index] = series.Name
			continue
		}
		for _, item := range series.Intervals {
			if item.Track != "" {
				names[index] = item.Track
				break
			}
		}
	}
	return names
}

// intervalSeriesIntervals returns all the intervals of the series list
func intervalSeriesIntervals(seriesList SeriesList) []Interval {
	intervals := make([]Interval, 0)
	for _, series := range seriesList {
		intervals = append(intervals, series.Intervals...)
	}
	return intervals
}

// prepareIntervalYAxisOptions fills the tracks into the y axis. The y axis is
// rendered from top to bottom while the default renderer reverses its data, so
// the tracks are passed in reversed order and the first track is displayed at
// the top.
func prepareIntervalYAxisOptions(options []YAxisOption, tracks []string) []YAxisOption {
	count := len(options)
	if count == 0 {
		count = 1
	}
	result := make([]YAxisOption, count)
	copy(result, options)
	result[0].Data = reverseStringSliceCopy(tracks)
	result[0].DivideCount = len(tracks)
	if result[0].DivideCount <= 0 {
		result[0].DivideCount = 1
	}
	// show every track label
	result[0].Unit = 1
	return result
}

// getIntervalMaxMin returns the function which provides the value range of the
// interval chart. The numeric range of the category y axis is not used, so the
// same interval range is returned for every axis.
func getIntervalMaxMin(intervals []Interval) func(axisIndex int) (float64, float64) {
	return func(axisIndex int) (float64, float64) {
		min, max, ok := intervalMinMax(intervals)
		if !ok {
			return 0, 0
		}
		return max, min
	}
}

// intervalValueAxisRange returns the value range used by the reversed x axis.
// The tick labels and the interval bars share the same range. The raw value is
// used by default(the short "k"/"M"/"G" form hides the low digits of a large
// timeline value) and the caller provided formatter is kept.
func intervalValueAxisRange(p *Painter, intervals []Interval, divideCount int) func(size int) axisRange {
	return func(size int) axisRange {
		r := newIntervalAxisRange(nil, intervals, size, divideCount)
		if p != nil {
			if p.valueFormatter != nil {
				r.p = p
			} else {
				// use a copy so that the raw formatter does not leak into the
				// other charts which share the painter
				cp := *p
				cp.valueFormatter = formatIntervalAxisValue
				r.p = &cp
			}
		}
		return r
	}
}

// intervalRenderGroup is a track to be rendered, every series is a group
type intervalRenderGroup struct {
	// The index of the series in the filtered series list
	seriesIndex int
	// The intervals of the track
	intervals []Interval
	// The sub row of every interval, aligned with the intervals
	rows []int
	// The number of the sub rows used by the track
	rowCount int
	// The label option of the series
	label SeriesLabel
}

// newIntervalRenderGroups returns the render groups of the series list. The
// sub rows are assigned per series(track) so that the intervals of different
// tracks never affect the rows of each other.
func newIntervalRenderGroups(seriesList SeriesList) []intervalRenderGroup {
	groups := make([]intervalRenderGroup, 0, len(seriesList))
	for index, series := range seriesList {
		intervals := normalizeIntervals(series.Intervals)
		if len(intervals) == 0 {
			continue
		}
		for i := range intervals {
			// the series is the track
			intervals[i].Track = strconv.Itoa(index)
		}
		rows, counts, _, _ := assignIntervalRows(intervals)
		rowCount := 0
		if len(counts) != 0 {
			rowCount = counts[0]
		}
		if rowCount <= 0 {
			rowCount = 1
		}
		groups = append(groups, intervalRenderGroup{
			seriesIndex: index,
			intervals:   intervals,
			rows:        rows,
			rowCount:    rowCount,
			label:       series.Label,
		})
	}
	return groups
}

// filterIntervalSeries returns the interval series which have at least one
// usable interval
func filterIntervalSeries(seriesList SeriesList) SeriesList {
	result := make(SeriesList, 0, len(seriesList))
	for _, series := range seriesList {
		if len(normalizeIntervals(series.Intervals)) == 0 {
			continue
		}
		result = append(result, series)
	}
	return result
}

// intervalBand returns the top and bottom of the band of a track. The bands
// are calculated from the category y axis which is divided by the track count.
func intervalBand(divideValues []int, trackIndex, trackCount int) (int, int, bool) {
	if trackCount <= 0 || trackIndex < 0 || trackIndex+1 >= len(divideValues) {
		return 0, 0, false
	}
	top := divideValues[trackIndex]
	bottom := divideValues[trackIndex+1]
	if bottom <= top {
		bottom = top + 1
	}
	return top, bottom, true
}

// intervalBarBox returns the box of an interval bar in its band. The sub rows
// divide the band, a margin is kept between the rows when the band is high
// enough so that the overlapping intervals remain distinguishable.
func intervalBarBox(bandTop, bandBottom, row, rowCount, maxHeight int) (int, int) {
	if rowCount <= 0 {
		rowCount = 1
	}
	if row < 0 {
		row = 0
	}
	if row >= rowCount {
		row = rowCount - 1
	}
	bandHeight := bandBottom - bandTop
	if bandHeight < 1 {
		bandHeight = 1
	}
	rowTop := bandTop + row*bandHeight/rowCount
	rowBottom := bandTop + (row+1)*bandHeight/rowCount
	if rowBottom <= rowTop {
		rowBottom = rowTop + 1
	}
	margin := 0
	if rowBottom-rowTop >= 3 {
		margin = 1
	}
	barTop := rowTop + margin
	barBottom := rowBottom - margin
	if barBottom <= barTop {
		barTop = rowTop
		barBottom = rowTop + 1
	}
	if maxHeight > 0 && barBottom-barTop > maxHeight {
		center := barTop + (barBottom-barTop)/2
		barTop = center - maxHeight/2
		barBottom = barTop + maxHeight
	}
	// never draw outside the band
	if barTop < bandTop {
		barTop = bandTop
	}
	if barBottom > bandBottom {
		barBottom = bandBottom
	}
	if barBottom <= barTop {
		if barTop < bandBottom {
			barBottom = barTop + 1
		} else {
			barTop = bandBottom - 1
			barBottom = bandBottom
		}
	}
	return barTop, barBottom
}

// intervalBarWidth returns the pixel range of an interval bar on the
// continuous x axis. A zero length interval is drawn as a line of at least one
// pixel instead of disappearing.
func intervalBarWidth(xRange axisRange, start, end float64, width int) (int, int) {
	if width < 1 {
		width = 1
	}
	x0 := xRange.getHeight(start)
	x1 := xRange.getHeight(end)
	if x1 <= x0 {
		x1 = x0 + 1
	}
	if x0 < 0 {
		x0 = 0
	}
	if x0 >= width {
		x0 = width - 1
		if x1 <= x0 {
			x1 = width
		}
	}
	if x1 > width {
		x1 = width
	}
	if x1 <= x0 {
		x0 = x1 - 1
	}
	if x0 < 0 {
		x0 = 0
	}
	return x0, x1
}

func (c *intervalChart) render(result *defaultRenderResult, seriesList SeriesList) (Box, error) {
	p := c.p
	opt := c.opt
	seriesPainter := result.seriesPainter
	groups := newIntervalRenderGroups(seriesList)
	if len(groups) == 0 {
		return p.box, nil
	}
	theme := opt.Theme

	// the x axis is shared by all the tracks
	allIntervals := make([]Interval, 0)
	for _, group := range groups {
		allIntervals = append(allIntervals, group.intervals...)
	}

	yRange := result.axisRanges[0]
	// the boundaries of the track bands from top to bottom
	divideValues := yRange.AutoDivide()
	width := seriesPainter.Width()
	height := seriesPainter.Height()
	divideCount := opt.XAxis.SplitNumber
	if divideCount <= 0 {
		divideCount = defaultAxisDivideCount
	}
	xRange := newIntervalAxisRange(seriesPainter, allIntervals, width, divideCount)

	font := opt.Font
	if font == nil {
		font = p.font
	}
	fontSize := theme.GetFontSize()
	trackCount := len(seriesList)

	for _, group := range groups {
		bandTop, bandBottom, ok := intervalBand(divideValues, group.seriesIndex, trackCount)
		if !ok {
			continue
		}
		for index, item := range group.intervals {
			barTop, barBottom := intervalBarBox(bandTop, bandBottom,
				group.rows[index], group.rowCount, opt.BarHeight)
			x0, x1 := intervalBarWidth(xRange, item.Start, item.End, width)

			fillColor := theme.GetSeriesColor(group.seriesIndex)
			if !item.Style.FillColor.IsZero() {
				fillColor = item.Style.FillColor
			}
			seriesPainter.OverrideDrawingStyle(Style{
				FillColor: fillColor,
			}).Rect(chart.Box{
				Top:    barTop,
				Left:   x0,
				Right:  x1,
				Bottom: barBottom,
			})

			if item.Label == "" {
				continue
			}
			c.drawIntervalLabel(seriesPainter, item.Label, group.label, fillColor,
				x0, x1, barTop, barBottom, width, height, font, fontSize)
		}
	}

	return p.box, nil
}

// drawIntervalLabel draws the label of an interval. The label is drawn inside
// the bar if it fits, otherwise it is placed on the right or the left side of
// the bar. The position is finally clamped into the painter so that a long
// label or a label of an interval near the edge is not clipped.
func (c *intervalChart) drawIntervalLabel(p *Painter, label string, seriesLabel SeriesLabel,
	fillColor Color, x0, x1, barTop, barBottom, width, height int, font *truetype.Font, fontSize float64) {
	style := Style{
		FontColor: c.opt.Theme.GetTextColor(),
		FontSize:  fontSize,
		Font:      font,
	}
	if seriesLabel.FontSize > 0 {
		style.FontSize = seriesLabel.FontSize
	}
	if !seriesLabel.Color.IsZero() {
		style.FontColor = seriesLabel.Color
	}

	if width < 1 || height < 1 {
		return
	}

	p.OverrideTextStyle(style)
	textBox := p.MeasureText(label)
	textWidth := textBox.Width()
	textHeight := textBox.Height()

	// a label wider than the chart is wrapped at any rune instead of being
	// clipped, every line is centered and clamped into the painter
	if textWidth > width {
		wrapStyle := style
		wrapStyle.TextWrap = chart.TextWrapRune
		p.OverrideTextStyle(wrapStyle)
		lines := chart.Text.WrapFit(p.render, label, width, wrapStyle)
		lineHeight := textHeight
		blockHeight := lineHeight * len(lines)
		textY := barTop + (barBottom-barTop)>>1 - blockHeight/2 + lineHeight
		if textY < lineHeight {
			textY = lineHeight
		}
		if textY+blockHeight-lineHeight > height {
			textY = height - blockHeight + lineHeight
		}
		if textY < lineHeight {
			textY = lineHeight
		}
		p.OverrideTextStyle(style)
		for _, line := range lines {
			if line == "" {
				continue
			}
			lineWidth := p.MeasureText(line).Width()
			lineX := (width - lineWidth) >> 1
			if lineX < 0 {
				lineX = 0
			}
			if lineX+lineWidth > width {
				lineX = width - lineWidth
			}
			p.Text(line, lineX, textY)
			textY += lineHeight + wrapStyle.GetTextLineSpacing()
		}
		return
	}

	barWidth := x1 - x0
	textX := x0 + 3
	inside := barWidth >= textWidth+6
	if !inside {
		switch {
		case x1+4+textWidth <= width:
			textX = x1 + 4
		case x0-4-textWidth >= 0:
			textX = x0 - 4 - textWidth
		default:
			// neither side has enough space, keep it inside the bar and
			// clamp it into the painter
			inside = true
			textX = x0 + 3
		}
	}
	if inside && seriesLabel.Color.IsZero() {
		if isLightColor(fillColor) {
			style.FontColor = defaultLightFontColor
		} else {
			style.FontColor = defaultDarkFontColor
		}
	}
	if textX+textWidth > width {
		textX = width - textWidth
	}
	if textX < 0 {
		textX = 0
	}
	textY := barTop + (barBottom-barTop)>>1 + textHeight>>1 - 2
	if textY < textHeight {
		textY = textHeight
	}
	if textY > height {
		textY = height
	}
	p.OverrideTextStyle(style)
	p.Text(label, textX, textY)
}

// Render renders the interval timeline chart
func (c *intervalChart) Render() (Box, error) {
	p := c.p
	opt := c.opt
	initIntervalSeriesType(opt.SeriesList)
	opt.SeriesList.init()
	seriesList := filterIntervalSeries(opt.SeriesList.Filter(ChartTypeInterval))
	intervals := intervalSeriesIntervals(seriesList)
	divideCount := opt.XAxis.SplitNumber
	if divideCount <= 0 {
		divideCount = defaultAxisDivideCount
	}
	legend := opt.Legend
	if legend.IsEmpty() {
		legend.Data = intervalSeriesNames(seriesList)
	}
	renderResult, err := defaultRender(p, defaultRenderOption{
		Theme:          opt.Theme,
		Padding:        opt.Padding,
		SeriesList:     opt.SeriesList,
		XAxis:          opt.XAxis,
		YAxisOptions:   prepareIntervalYAxisOptions(opt.YAxisOptions, intervalSeriesNames(seriesList)),
		TitleOption:    opt.Title,
		LegendOption:   legend,
		axisReversed:   true,
		getMaxMin:      getIntervalMaxMin(intervals),
		valueAxisRange: intervalValueAxisRange(p, intervals, divideCount),
	})
	if err != nil {
		return BoxZero, err
	}
	return c.render(renderResult, seriesList)
}

// initIntervalSeriesType marks the series which provide intervals as the
// interval series when no type is specified, so that the series are not
// treated as the default line series.
func initIntervalSeriesType(seriesList SeriesList) {
	for index := range seriesList {
		if seriesList[index].Type != "" {
			continue
		}
		if len(seriesList[index].Intervals) == 0 {
			continue
		}
		seriesList[index].Type = ChartTypeInterval
	}
}

// NewIntervalSeriesList returns a series list for the interval timeline chart.
// Every track is a series, the tracks are ordered by their first appearance in
// the interval list.
func NewIntervalSeriesList(intervals []Interval) SeriesList {
	trackNames := make([]string, 0)
	trackIndexes := make(map[string]int)
	for _, item := range normalizeIntervals(intervals) {
		if _, ok := trackIndexes[item.Track]; ok {
			continue
		}
		trackIndexes[item.Track] = len(trackNames)
		trackNames = append(trackNames, item.Track)
	}
	seriesList := make(SeriesList, len(trackNames))
	for index, track := range trackNames {
		seriesList[index] = Series{
			Type: ChartTypeInterval,
			Name: track,
		}
	}
	for _, item := range normalizeIntervals(intervals) {
		index := trackIndexes[item.Track]
		seriesList[index].Intervals = append(seriesList[index].Intervals, item)
	}
	return seriesList
}
