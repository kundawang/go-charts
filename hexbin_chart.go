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
)

// HexPoint is a two dimensional sampling point of a hexbin chart.
type HexPoint struct {
	X float64
	Y float64
}

// NewHexPoints converts a [][2]float64 slice to HexPoint slice.
// Each element should be a pair of x and y coordinate.
func NewHexPoints(values [][2]float64) []HexPoint {
	points := make([]HexPoint, len(values))
	for index, value := range values {
		points[index] = HexPoint{
			X: value[0],
			Y: value[1],
		}
	}
	return points
}

// hexCell describes a non-empty hexagonal bin.
type hexCell struct {
	// axial coordinate q of the hex grid
	q int
	// axial coordinate r of the hex grid
	r int
	// center x in the series painter coordinate
	cx float64
	// center y in the series painter coordinate
	cy float64
	// the count of points fall into this hex
	count int
}

// hexColorStop is a stop of the sequential color scale.
type hexColorStop struct {
	offset float64
	color  Color
}

// defaultHexColorScale is a blue to red sequential scale,
// the same orientation as the common density color scales.
var defaultHexColorScale = []hexColorStop{
	{offset: 0.0, color: parseColor("#313695")},
	{offset: 0.125, color: parseColor("#4575b4")},
	{offset: 0.25, color: parseColor("#74add1")},
	{offset: 0.375, color: parseColor("#abd9e9")},
	{offset: 0.5, color: parseColor("#e0f3f8")},
	{offset: 0.625, color: parseColor("#fee090")},
	{offset: 0.75, color: parseColor("#fdae61")},
	{offset: 0.875, color: parseColor("#f46d43")},
	{offset: 1.0, color: parseColor("#a50026")},
}

// hexLinearScale maps a value within [min, max] linearly to [0, size] pixels.
type hexLinearScale struct {
	min  float64
	max  float64
	size int
}

// getPixel returns the pixel position of value,
// result is always clamped into the range of [0, size].
func (s hexLinearScale) getPixel(value float64) float64 {
	if s.max <= s.min {
		return float64(s.size) / 2
	}
	v := (value - s.min) / (s.max - s.min)
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return v * float64(s.size)
}

// interpolateHexColor interpolates the sequential color scale by t,
// t should be in the range of [0, 1].
func interpolateHexColor(stops []hexColorStop, t float64) Color {
	if len(stops) == 0 {
		return Color{}
	}
	if t <= 0 {
		return stops[0].color
	}
	if t >= 1 {
		return stops[len(stops)-1].color
	}
	for index := 1; index < len(stops); index++ {
		prev := stops[index-1]
		next := stops[index]
		if t >= next.offset {
			continue
		}
		span := next.offset - prev.offset
		if span <= 0 {
			return next.color
		}
		ratio := (t - prev.offset) / span
		prevR, nextR := float64(prev.color.R), float64(next.color.R)
		prevG, nextG := float64(prev.color.G), float64(next.color.G)
		prevB, nextB := float64(prev.color.B), float64(next.color.B)
		return Color{
			R: roundColorChannel(prevR + (nextR-prevR)*ratio),
			G: roundColorChannel(prevG + (nextG-prevG)*ratio),
			B: roundColorChannel(prevB + (nextB-prevB)*ratio),
			A: 255,
		}
	}
	return stops[len(stops)-1].color
}

// roundColorChannel rounds a float channel value and clamps it into [0, 255]
// so that a decreasing channel can not wrap around through the uint8 cast.
func roundColorChannel(value float64) uint8 {
	v := math.Round(value)
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v)
}

// hexBin aggregates points into pointy-top hexagonal cells.
// radius is the side length of each hexagon in pixels.
// Pointy-top hex layout:
// horizontal distance of adjacent columns: sqrt(3) * radius
// vertical distance of adjacent rows: 1.5 * radius
func hexBin(points []HexPoint, xScale, yScale hexLinearScale, radius float64) []hexCell {
	if radius <= 0 {
		return nil
	}
	cells := make(map[[2]int]*hexCell)
	for _, point := range points {
		// non-finite value can not be mapped to a stable cell, ignore it
		if !isFinite(point.X) || !isFinite(point.Y) {
			continue
		}
		px := xScale.getPixel(point.X)
		// painter y axis grows downward while data y axis grows upward
		py := float64(yScale.size) - yScale.getPixel(point.Y)

		// convert the pixel position to the axial coordinate
		qf := (math.Sqrt(3)/3*px - 1.0/3*py) / radius
		rf := (2.0 / 3 * py) / radius
		q, r := hexRound(qf, rf)
		key := [2]int{q, r}
		cell, ok := cells[key]
		if !ok {
			cell = &hexCell{
				q: q,
				r: r,
				// recover the center of the hex from its axial coordinate
				cx: radius * math.Sqrt(3) * (float64(q) + float64(r)/2),
				cy: radius * 1.5 * float64(r),
			}
			cells[key] = cell
		}
		cell.count++
	}
	result := make([]hexCell, 0, len(cells))
	for _, cell := range cells {
		result = append(result, *cell)
	}
	// sort by the axial coordinate for stable render output
	sort.Slice(result, func(i, j int) bool {
		if result[i].q != result[j].q {
			return result[i].q < result[j].q
		}
		return result[i].r < result[j].r
	})
	return result
}

// hexRound converts a fractional axial coordinate to the nearest hex cell.
func hexRound(q, r float64) (int, int) {
	x := q
	z := r
	y := -x - z
	rx := math.Round(x)
	ry := math.Round(y)
	rz := math.Round(z)

	xDiff := math.Abs(rx - x)
	yDiff := math.Abs(ry - y)
	zDiff := math.Abs(rz - z)
	if xDiff > yDiff && xDiff > zDiff {
		rx = -ry - rz
	} else if yDiff <= zDiff {
		rz = -rx - ry
	}
	return int(rx), int(rz)
}

func isFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// hexPointVertices returns the six vertices of a pointy-top hexagon
// centered at (cx, cy) with the side length radius.
func hexPointVertices(cx, cy, radius float64) []Point {
	points := make([]Point, 6)
	for index := 0; index < 6; index++ {
		// pointy-top hexagon starts at -pi/2
		angle := math.Pi/3*float64(index) - math.Pi/2
		points[index] = Point{
			X: int(math.Round(cx + radius*math.Cos(angle))),
			Y: int(math.Round(cy + radius*math.Sin(angle))),
		}
	}
	return points
}

type hexBinChart struct {
	p   *Painter
	opt *HexBinChartOption
}

// HexBinChartOption is the option of a hexbin chart.
type HexBinChartOption struct {
	theme ColorPalette
	font  *truetype.Font
	// The output type of chart, "svg" or "png", default value is "svg"
	Type string
	// The theme of chart, "light", "dark", "grafana" or "ant"
	Theme string
	// The title option
	Title TitleOption
	// The width of chart, default width is 600
	Width int
	// The height of chart, default height is 400
	Height int
	// The padding for chart
	Padding Box
	// The sampling points
	Points []HexPoint
	// The side length of each hexagon in pixels, default value is 20
	HexRadius float64
	// The sequential color scale used for the count,
	// default value is a blue to red sequential scale
	ColorScale []Color
	// The count of color legend segments, default value is 6
	LegendCount int
	// The font family, which should be installed first
	FontFamily string
}

// HexBinOptionFunc option function for hexbin chart
type HexBinOptionFunc func(opt *HexBinChartOption)

// HexBinWidthOptionFunc set width of hexbin chart
func HexBinWidthOptionFunc(width int) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Width = width
	}
}

// HexBinHeightOptionFunc set height of hexbin chart
func HexBinHeightOptionFunc(height int) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Height = height
	}
}

// HexBinThemeOptionFunc set theme of hexbin chart
func HexBinThemeOptionFunc(theme string) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Theme = theme
	}
}

// HexBinTypeOptionFunc set output type of hexbin chart, "svg" or "png"
func HexBinTypeOptionFunc(t string) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Type = t
	}
}

// HexBinTitleOptionFunc set title of hexbin chart
func HexBinTitleOptionFunc(title TitleOption) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Title = title
	}
}

// HexBinPaddingOptionFunc set padding of hexbin chart
func HexBinPaddingOptionFunc(padding Box) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.Padding = padding
	}
}

// HexRadiusOptionFunc set the side length of each hexagon in pixels
func HexRadiusOptionFunc(radius float64) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.HexRadius = radius
	}
}

// HexColorScaleOptionFunc set the sequential color scale of hexbin chart
func HexColorScaleOptionFunc(colors []Color) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.ColorScale = colors
	}
}

// HexLegendCountOptionFunc set the segment count of color legend
func HexLegendCountOptionFunc(count int) HexBinOptionFunc {
	return func(opt *HexBinChartOption) {
		opt.LegendCount = count
	}
}

// NewHexBinChart returns a hexbin chart renderer.
func NewHexBinChart(opt HexBinChartOption) (*Painter, error) {
	opt.fillDefault()
	p, err := NewPainter(PainterOptions{
		Type:   opt.Type,
		Width:  opt.Width,
		Height: opt.Height,
		Font:   opt.font,
	})
	if err != nil {
		return nil, err
	}
	err = newHexBinChart(p, &opt).render()
	if err != nil {
		return nil, err
	}
	return p, nil
}

// HexBinRender renders a hexbin density chart.
func HexBinRender(points []HexPoint, opts ...HexBinOptionFunc) (*Painter, error) {
	opt := HexBinChartOption{
		Points: points,
	}
	for _, fn := range opts {
		fn(&opt)
	}
	return NewHexBinChart(opt)
}

func newHexBinChart(p *Painter, opt *HexBinChartOption) *hexBinChart {
	return &hexBinChart{
		p:   p,
		opt: opt,
	}
}

func (o *HexBinChartOption) fillDefault() {
	o.theme = NewTheme(o.Theme)
	o.Width = getDefaultInt(o.Width, defaultChartWidth)
	o.Height = getDefaultInt(o.Height, defaultChartHeight)
	if o.HexRadius <= 0 {
		o.HexRadius = 20
	}
	if o.LegendCount <= 0 {
		o.LegendCount = 6
	}
	if len(o.ColorScale) < 2 {
		o.ColorScale = make([]Color, len(defaultHexColorScale))
		for index, stop := range defaultHexColorScale {
			o.ColorScale[index] = stop.color
		}
	}
	if o.Padding.IsZero() {
		o.Padding = Box{
			Top:    20,
			Right:  20,
			Bottom: 20,
			Left:   20,
		}
	}
	if o.Type == "" {
		o.Type = ChartOutputSVG
	}
	o.font, _ = GetFont(o.FontFamily)
	if o.font == nil {
		o.font, _ = GetDefaultFont()
	} else {
		o.theme.SetFont(o.font)
	}
}

// getValidPoints returns the finite points and the min/max of x and y.
func getValidPoints(points []HexPoint) ([]HexPoint, float64, float64, float64, float64) {
	validPoints := make([]HexPoint, 0, len(points))
	minX := math.MaxFloat64
	maxX := -math.MaxFloat64
	minY := math.MaxFloat64
	maxY := -math.MaxFloat64
	for _, point := range points {
		if !isFinite(point.X) || !isFinite(point.Y) {
			continue
		}
		validPoints = append(validPoints, point)
		if point.X < minX {
			minX = point.X
		}
		if point.X > maxX {
			maxX = point.X
		}
		if point.Y < minY {
			minY = point.Y
		}
		if point.Y > maxY {
			maxY = point.Y
		}
	}
	return validPoints, minX, maxX, minY, maxY
}

func (h *hexBinChart) render() error {
	p := h.p
	opt := h.opt
	theme := opt.theme
	p.SetBackground(p.Width(), p.Height(), theme.GetBackgroundColor())

	content := p.Child(PainterPaddingOption(opt.Padding))

	// title
	if opt.Title.Text != "" {
		if opt.Title.Theme == nil {
			opt.Title.Theme = theme
		}
		titleBox, err := NewTitlePainter(content, opt.Title).Render()
		if err != nil {
			return err
		}
		content = content.Child(PainterPaddingOption(Box{
			Top: titleBox.Height() + 20,
		}))
	}

	validPoints, minX, maxX, minY, maxY := getValidPoints(opt.Points)
	// empty input: axes are still rendered, but there is no hex cell
	if len(validPoints) == 0 {
		minX, maxX, minY, maxY = 0, 1, 0, 1
	}
	// all points share the same x or y, expand the degenerate dimension
	if maxX == minX {
		minX -= 1
		maxX += 1
	}
	if maxY == minY {
		minY -= 1
		maxY += 1
	}

	// reserve the space of the color legend on the right
	legendWidth := 70
	axisArea := content.Child(PainterPaddingOption(Box{
		Right: legendWidth,
	}))

	yRange := NewRange(AxisRangeOption{
		Painter:     axisArea,
		Min:         minY,
		Max:         maxY,
		Size:        axisArea.Height() - defaultXAxisHeight,
		DivideCount: defaultAxisDivideCount,
	})
	xRange := NewRange(AxisRangeOption{
		Painter:     axisArea,
		Min:         minX,
		Max:         maxX,
		Size:        axisArea.Width(),
		DivideCount: defaultAxisDivideCount,
	})

	yAxisOption := YAxisOption{
		Theme: theme,
		Data:  yRange.Values(),
	}
	// y axis ticks grow upward, reverse the data so that the lowest
	// value is rendered at the bottom of the painter
	reverseStringSlice(yAxisOption.Data)
	yAxisBox, err := NewLeftYAxis(axisArea, yAxisOption).Render()
	if err != nil {
		return err
	}
	xAxisOption := XAxisOption{
		Theme:       theme,
		Data:        xRange.Values(),
		BoundaryGap: FalseFlag(),
		isValueAxis: true,
	}
	axisPainter := axisArea.Child(PainterPaddingOption(Box{
		Left: yAxisBox.Width(),
	}))
	_, err = NewBottomXAxis(axisPainter, xAxisOption).Render()
	if err != nil {
		return err
	}

	seriesPainter := axisArea.Child(PainterPaddingOption(Box{
		Left:   yAxisBox.Width(),
		Bottom: defaultXAxisHeight,
	}))

	xScale := hexLinearScale{
		min:  xRange.min,
		max:  xRange.max,
		size: seriesPainter.Width(),
	}
	yScale := hexLinearScale{
		min:  yRange.min,
		max:  yRange.max,
		size: seriesPainter.Height(),
	}

	cells := hexBin(validPoints, xScale, yScale, opt.HexRadius)
	if len(cells) == 0 {
		return nil
	}

	maxCount := 0
	for _, cell := range cells {
		if cell.count > maxCount {
			maxCount = cell.count
		}
	}
	stops := make([]hexColorStop, len(opt.ColorScale))
	for index, color := range opt.ColorScale {
		stops[index] = hexColorStop{
			offset: float64(index) / float64(len(opt.ColorScale)-1),
			color:  color,
		}
	}
	// draw the hex cells
	for _, cell := range cells {
		t := float64(cell.count) / float64(maxCount)
		fillColor := interpolateHexColor(stops, t)
		seriesPainter.SetDrawingStyle(Style{
			FillColor:   fillColor,
			StrokeColor: fillColor,
			StrokeWidth: 1,
		})
		seriesPainter.FillArea(hexPointVertices(cell.cx, cell.cy, opt.HexRadius))
	}

	h.renderColorLegend(content, legendWidth, stops, maxCount, theme)
	return nil
}

// renderColorLegend draws a vertical color bar with checkable count labels.
func (h *hexBinChart) renderColorLegend(parent *Painter, legendWidth int, stops []hexColorStop, maxCount int, theme ColorPalette) {
	barWidth := 16
	barHeight := parent.Height() - defaultXAxisHeight
	if barHeight <= 0 {
		return
	}
	legend := parent.Child(PainterPaddingOption(Box{
		Left: parent.Width() - legendWidth + 10,
	}))
	textStyle := Style{
		Font:      h.opt.font,
		FontSize:  smallLabelFontSize,
		FontColor: theme.GetTextColor(),
	}
	// the segment count should not exceed the actual max count
	segmentCount := h.opt.LegendCount
	if maxCount < segmentCount {
		segmentCount = maxCount
	}
	if segmentCount <= 0 {
		segmentCount = 1
	}
	segmentHeight := barHeight / segmentCount
	for index := 0; index < segmentCount; index++ {
		// draw from the top, the top segment corresponds to the highest count
		t := 1 - float64(index)/float64(segmentCount)
		color := interpolateHexColor(stops, t)
		legend.SetDrawingStyle(Style{
			FillColor:   color,
			StrokeColor: color,
			StrokeWidth: 0,
		})
		top := index * segmentHeight
		legend.Rect(Box{
			Top:    top,
			Left:   0,
			Right:  barWidth,
			Bottom: top + segmentHeight,
		})
		// the lower count threshold of this segment, round to an integer
		threshold := int(math.Round(float64(segmentCount-index-1) * float64(maxCount) / float64(segmentCount)))
		legend.OverrideTextStyle(textStyle)
		legend.Text(strconv.Itoa(threshold), barWidth+4, top+segmentHeight)
	}
}
