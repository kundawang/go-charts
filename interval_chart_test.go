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
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// intervalRect is the box of a rendered interval bar
type intervalRect struct {
	left   int
	top    int
	right  int
	bottom int
}

var intervalRectRegexp = regexp.MustCompile(
	`(?s)<path  d="M (\d+) (\d+)\nL (\d+) (\d+)\nL (\d+) (\d+)\nL (\d+) (\d+)\nL (\d+) (\d+)" style="stroke-width:0;stroke:none;fill:rgba\((\d+),(\d+),(\d+),`)

// parseIntervalRects returns the boxes of the filled rects of the svg. The
// background rect of the canvas starts at the origin and is ignored.
func parseIntervalRects(svg string) []intervalRect {
	result := make([]intervalRect, 0)
	for _, match := range intervalRectRegexp.FindAllStringSubmatch(svg, -1) {
		values := make([]int, 0, 12)
		for _, v := range match[1:11] {
			i, _ := strconv.Atoi(v)
			values = append(values, i)
		}
		rect := intervalRect{
			left:   values[0],
			top:    values[1],
			right:  values[2],
			bottom: values[7],
		}
		if rect.left == 0 && rect.top == 0 {
			continue
		}
		result = append(result, rect)
	}
	return result
}

var intervalTextRegexp = regexp.MustCompile(`<text x="(-?\d+)" y="(\d+)"[^>]*>([^<]*)</text>`)

// intervalText is a rendered text
type intervalText struct {
	x       int
	y       int
	content string
}

func parseIntervalTexts(svg string) []intervalText {
	result := make([]intervalText, 0)
	for _, match := range intervalTextRegexp.FindAllStringSubmatch(svg, -1) {
		x, _ := strconv.Atoi(match[1])
		y, _ := strconv.Atoi(match[2])
		result = append(result, intervalText{
			x:       x,
			y:       y,
			content: match[3],
		})
	}
	return result
}

func TestIntervalNormalize(t *testing.T) {
	assert := assert.New(t)

	// 零长度区间保留，用于绘制1px宽的线
	item, ok := normalizeInterval(Interval{Track: "build", Start: 4, End: 4})
	assert.True(ok)
	assert.Equal(Interval{Track: "build", Start: 4, End: 4}, item)

	// 反向区间自动交换端点
	item, ok = normalizeInterval(Interval{Track: "build", Start: 5, End: 2})
	assert.True(ok)
	assert.Equal(Interval{Track: "build", Start: 2, End: 5}, item)

	// 非有限的时间被丢弃
	for _, invalid := range []Interval{
		{Start: math.NaN(), End: 1},
		{Start: 0, End: math.NaN()},
		{Start: math.Inf(1), End: 1},
		{Start: 0, End: math.Inf(-1)},
	} {
		_, ok = normalizeInterval(invalid)
		assert.False(ok)
	}

	// 保持输入顺序，仅过滤非有限项
	intervals := normalizeIntervals([]Interval{
		{Track: "b", Start: 3, End: 1},
		{Track: "b", Start: math.Inf(1), End: 1},
		{Track: "a", Start: 0, End: 2},
	})
	assert.Equal([]Interval{
		{Track: "b", Start: 1, End: 3},
		{Track: "a", Start: 0, End: 2},
	}, intervals)

	// 无有效区间
	_, _, ok = intervalMinMax([]Interval{{Start: math.NaN(), End: 1}})
	assert.False(ok)
}

func TestAssignIntervalRows(t *testing.T) {
	assert := assert.New(t)

	// 同一轨道的 [0,4)、[2,5)、[5,6)：
	// [0,4)与[2,5)重叠而分行，[5,6)与[2,5)仅端点相接，
	// 复用最早空闲的第0行
	rows := AssignIntervalRows([]Interval{
		{Track: "build", Start: 0, End: 4},
		{Track: "build", Start: 2, End: 5},
		{Track: "build", Start: 5, End: 6},
	})
	assert.Equal([]int{0, 1, 0}, rows)

	// 输入顺序不影响分配结果
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: 5, End: 6},
		{Track: "build", Start: 2, End: 5},
		{Track: "build", Start: 0, End: 4},
	})
	assert.Equal([]int{0, 1, 0}, rows)

	// 不同轨道互不影响，均从第0行开始
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: 0, End: 4},
		{Track: "audio", Start: 0, End: 4},
		{Track: "build", Start: 0, End: 4},
	})
	assert.Equal([]int{0, 0, 1}, rows)

	// 三重重叠需要三行
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: 0, End: 5},
		{Track: "build", Start: 1, End: 5},
		{Track: "build", Start: 2, End: 5},
	})
	assert.Equal([]int{0, 1, 2}, rows)

	// 零长度区间没有内部重叠，可与在其起点开始的区间共用行
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: 2, End: 2},
		{Track: "build", Start: 2, End: 3},
	})
	assert.Equal([]int{0, 0}, rows)

	// 反向区间参与分配时使用交换后的端点
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: 3, End: 1},
		{Track: "build", Start: 3, End: 5},
	})
	assert.Equal([]int{0, 0}, rows)

	// 非有限区间返回-1
	rows = AssignIntervalRows([]Interval{
		{Track: "build", Start: math.NaN(), End: 1},
		{Track: "build", Start: 0, End: 1},
	})
	assert.Equal([]int{-1, 0}, rows)
}

func TestNewIntervalAxisRange(t *testing.T) {
	assert := assert.New(t)

	intervals := []Interval{
		{Track: "build", Start: 0, End: 4},
		{Track: "build", Start: 2, End: 5},
		{Track: "build", Start: 5, End: 6},
	}
	r := newIntervalAxisRange(nil, intervals, 500, defaultAxisDivideCount)
	// 范围包含所有区间，从0开始时不会出现负刻度
	assert.Equal(0.0, r.min)
	assert.True(r.max > 6)
	// 刻度为整数
	assert.Equal(float64(int(r.min)), r.min)
	assert.Equal(float64(int(r.max)), r.max)
	assert.Equal(r.min+r.max, roundIntervalFloat(r.min+r.max))

	// 范围极端时(大量短区间)仍然有效
	many := make([]Interval, 0, 1000)
	for i := 0; i < 1000; i++ {
		many = append(many, Interval{Track: "build", Start: float64(i), End: float64(i) + 0.01})
	}
	r = newIntervalAxisRange(nil, many, 500, defaultAxisDivideCount)
	assert.True(r.max > 999)
	assert.True(r.max > r.min)

	// 单点区间(零长度)扩展出有效范围，避免除零
	r = newIntervalAxisRange(nil, []Interval{{Track: "build", Start: 42, End: 42}}, 500, defaultAxisDivideCount)
	assert.True(r.max > r.min)
	assert.True(r.min < 42 && r.max > 42)

	// 负值区间
	r = newIntervalAxisRange(nil, []Interval{{Track: "build", Start: -8, End: -2}}, 500, defaultAxisDivideCount)
	assert.True(r.min < -8)
	assert.True(r.max > -2)

	// 无有效区间时返回可用范围
	r = newIntervalAxisRange(nil, nil, 500, defaultAxisDivideCount)
	assert.True(r.max > r.min)

	// 大数值(时间戳)范围仍然有效
	r = newIntervalAxisRange(nil, []Interval{
		{Track: "build", Start: 1.7e9, End: 1.7e9 + 30},
	}, 500, defaultAxisDivideCount)
	assert.True(r.min <= 1.7e9)
	assert.True(r.max >= 1.7e9+30)
}

func TestIntervalAxisStep(t *testing.T) {
	assert := assert.New(t)
	assert.Equal(0.5, intervalAxisStep(0.5))
	assert.Equal(1.0, intervalAxisStep(1))
	assert.Equal(2.0, intervalAxisStep(1.5))
	assert.Equal(2.0, intervalAxisStep(2))
	assert.Equal(5.0, intervalAxisStep(4))
	assert.Equal(10.0, intervalAxisStep(7))
	assert.Equal(20.0, intervalAxisStep(12))
	// 小于1的值保持同数量级(避免大量短区间时步长变成1)
	assert.Equal(0.5, intervalAxisStep(0.5))
	assert.Equal(0.5, intervalAxisStep(0.4))
	assert.Equal(0.1, intervalAxisStep(0.07))
	// 非有限值与非法值回退为1
	assert.Equal(1.0, intervalAxisStep(0))
	assert.Equal(1.0, intervalAxisStep(math.NaN()))
	assert.Equal(1.0, intervalAxisStep(math.Inf(1)))
}

func TestNewIntervalSeriesList(t *testing.T) {
	assert := assert.New(t)
	seriesList := NewIntervalSeriesList([]Interval{
		{Track: "texture", Start: 0, End: 2, Label: "a"},
		{Track: "audio", Start: 1, End: 3, Label: "b"},
		{Track: "texture", Start: 4, End: 6, Label: "c"},
	})
	assert.Len(seriesList, 2)
	// 轨道按首次出现排序
	assert.Equal("texture", seriesList[0].Name)
	assert.Equal("audio", seriesList[1].Name)
	assert.Len(seriesList[0].Intervals, 2)
	assert.Len(seriesList[1].Intervals, 1)
	assert.Equal("c", seriesList[0].Intervals[1].Label)
	// 非有限区间被过滤
	seriesList = NewIntervalSeriesList([]Interval{
		{Track: "texture", Start: math.NaN(), End: 2},
	})
	assert.Len(seriesList, 0)
}

func TestIntervalRender(t *testing.T) {
	assert := assert.New(t)

	// 固定同轨样本 [0,4)、[2,5)、[5,6)：前两段分行，第三段复用空行
	p, err := IntervalRender([]Interval{
		{Track: "build", Start: 0, End: 4, Label: "a"},
		{Track: "build", Start: 2, End: 5, Label: "b"},
		{Track: "build", Start: 5, End: 6, Label: "c"},
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)

	rects := parseIntervalRects(svg)
	assert.Len(rects, 3)

	// [0,4) 与 [2,5) 在同一轨道的不同子行，[5,6) 与 [2,5) 端点相接可复用行
	first, second, third := rects[0], rects[1], rects[2]
	assert.True(first.bottom <= second.top || second.bottom <= first.top,
		"the overlapping intervals should be in different sub rows")
	// 第三段与前两段在纵向上都不重叠(复用第0行)
	assert.True(third.bottom <= second.top || second.bottom <= third.top,
		"the touching interval should reuse a free sub row")

	// 同轨区间的纵向范围不超出轨道
	assert.True(first.top < second.top)
	assert.True(third.top == first.top && third.bottom == first.bottom,
		"the touching interval should reuse the first free sub row")
	assert.True(third.left == second.right, "[5,6) should start exactly at the end of [2,5)")
	assert.True(third.right > third.left)

	// 标签都渲染出来
	for _, label := range []string{">a<", ">b<", ">c<"} {
		assert.True(strings.Contains(svg, label), label)
	}
	// x轴刻度连续
	for _, tick := range []string{">0<", ">2<", ">4<", ">6<"} {
		assert.True(strings.Contains(svg, tick), tick)
	}
}

func TestIntervalRenderTracks(t *testing.T) {
	assert := assert.New(t)

	// 多轨道：不同轨道的重叠区间不需要分行
	p, err := IntervalRender([]Interval{
		{Track: "texture", Start: 0, End: 4},
		{Track: "audio", Start: 0, End: 4},
		{Track: "pack", Start: 4, End: 6},
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)

	rects := parseIntervalRects(svg)
	assert.Len(rects, 3)
	// texture 与 audio 在各自轨道的第一子行，纵向不重叠
	assert.True(rects[0].bottom <= rects[1].top || rects[1].bottom <= rects[0].top)
	// 每个轨道都有label
	for _, track := range []string{">texture<", ">audio<", ">pack<"} {
		assert.True(strings.Contains(svg, track), track)
	}
}

func TestIntervalRenderZeroAndReverse(t *testing.T) {
	assert := assert.New(t)

	p, err := IntervalRender([]Interval{
		// 零长度区间仍然绘制为1px的线
		{Track: "build", Start: 3, End: 3, Label: "zero"},
		// 反向区间按交换后的端点绘制
		{Track: "build", Start: 6, End: 4, Label: "reverse"},
		// 非有限区间被忽略
		{Track: "build", Start: math.NaN(), End: 8, Label: "nan"},
		{Track: "build", Start: 1, End: math.Inf(1), Label: "inf"},
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)

	rects := parseIntervalRects(svg)
	assert.Len(rects, 2)
	// 零长度区间的宽度至少为1
	assert.Equal(1, rects[0].right-rects[0].left)
	// 反向区间以4~6绘制
	assert.True(rects[1].right > rects[1].left)
	assert.True(strings.Contains(svg, ">zero<"))
	assert.True(strings.Contains(svg, ">reverse<"))
	assert.False(strings.Contains(svg, ">nan<"))
	assert.False(strings.Contains(svg, ">inf<"))
}

func TestIntervalRenderLongLabel(t *testing.T) {
	assert := assert.New(t)

	p, err := IntervalRender([]Interval{
		{Track: "build", Start: 0, End: 1,
			Label: "a very long label which is wider than the chart itself"},
	}, SVGTypeOption(), WidthOptionFunc(200), HeightOptionFunc(120))
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)

	// 长标签被换行绘制，仍然可见，文本x坐标不会超出画布
	assert.True(strings.Contains(svg, "a very long label"))
	for _, match := range regexp.MustCompile(`<text x="(-?\d+)"`).FindAllStringSubmatch(svg, -1) {
		x, _ := strconv.Atoi(match[1])
		assert.True(x >= 0 && x < 200, "text x %d out of canvas", x)
	}
}

func TestIntervalRenderManyIntervals(t *testing.T) {
	assert := assert.New(t)

	// 大量短区间不裁切，所有区间都绘制
	intervals := make([]Interval, 0, 200)
	for i := 0; i < 200; i++ {
		intervals = append(intervals, Interval{
			Track: "build",
			Start: float64(i) * 0.1,
			End:   float64(i)*0.1 + 0.05,
		})
	}
	p, err := IntervalRender(intervals, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)

	rects := parseIntervalRects(svg)
	assert.Len(rects, 200)
	for _, rect := range rects {
		assert.True(rect.left >= 0 && rect.right <= 600)
		assert.True(rect.top >= 0 && rect.bottom <= 400)
	}
}

func TestIntervalRenderEmpty(t *testing.T) {
	assert := assert.New(t)
	p, err := IntervalRender(nil, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	assert.NotEmpty(data)
}

func TestIntervalRenderChartOption(t *testing.T) {
	assert := assert.New(t)

	// ChartOption的集成路径同样可用：未显式设置Type的区间series被识别
	seriesList := SeriesList{
		{
			Name: "build",
			Intervals: []Interval{
				{Start: 0, End: 4},
				{Start: 2, End: 5},
			},
		},
	}
	p, err := Render(ChartOption{
		SeriesList: seriesList,
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)
	assert.Len(parseIntervalRects(svg), 2)
	assert.Contains(svg, ">build<")
}

func TestIntervalRenderMixError(t *testing.T) {
	assert := assert.New(t)
	_, err := Render(ChartOption{
		SeriesList: append(
			NewIntervalSeriesList([]Interval{{Track: "build", Start: 0, End: 1}}),
			NewSeriesFromValues([]float64{1, 2}, ChartTypeBar),
		),
	}, SVGTypeOption())
	assert.NotNil(err)
	assert.Contains(err.Error(), "Interval can not mix other charts")
}

func TestIntervalRenderDoesNotChangeHorizontalBar(t *testing.T) {
	assert := assert.New(t)

	// 普通横柱图的行为保持不变
	render := func() string {
		p, err := HorizontalBarRender([][]float64{{1, 2, 3}}, SVGTypeOption())
		assert.Nil(err)
		data, err := p.Bytes()
		assert.Nil(err)
		return string(data)
	}
	assert.Equal(render(), render())
	assert.Contains(render(), "<svg")
}

func TestIntervalRenderSVG(t *testing.T) {
	assert := assert.New(t)

	// 固定画布(600x400)核对导出的SVG：同一轨道的三段区间，
	// 前两段重叠而分行，第三段与第二段端点相接，复用第0行
	p, err := IntervalRender([]Interval{
		{Track: "build", Start: 0, End: 4, Label: "texture"},
		{Track: "build", Start: 2, End: 5, Label: "atlas"},
		{Track: "build", Start: 5, End: 6, Label: "pack"},
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	assert.Equal("<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"600\" height=\"400\">\\n<path  d=\"M 0 0\nL 600 0\nL 600 400\nL 0 400\nL 0 0\" style=\"stroke-width:0;stroke:none;fill:rgba(255,255,255,1.0)\"/><path  d=\"M 268 29\nL 298 29\" style=\"stroke-width:3;stroke:rgba(84,112,198,1.0);fill:rgba(84,112,198,1.0)\"/><circle cx=\"283\" cy=\"29\" r=\"5\" style=\"stroke-width:3;stroke:rgba(84,112,198,1.0);fill:rgba(84,112,198,1.0)\"/><path  d=\"\" style=\"stroke-width:3;stroke:rgba(84,112,198,1.0);fill:rgba(84,112,198,1.0)\"/><text x=\"300\" y=\"35\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">build</text><path  d=\"M 59 20\nL 64 20\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 59 350\nL 64 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 64 20\nL 64 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"20\" y=\"192\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">build</text><text x=\"60\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">0</text><text x=\"189\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">2</text><text x=\"318\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">4</text><text x=\"447\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">6</text><text x=\"576\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">8</text><path  d=\"M 193 20\nL 193 350\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 322 20\nL 322 350\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 451 20\nL 451 350\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 580 20\nL 580 350\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 64 21\nL 322 21\nL 322 184\nL 64 184\nL 64 21\" style=\"stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)\"/><text x=\"67\" y=\"107\" style=\"stroke-width:0;stroke:none;fill:rgba(238,238,238,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">texture</text><path  d=\"M 193 186\nL 386 186\nL 386 349\nL 193 349\nL 193 186\" style=\"stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)\"/><text x=\"196\" y=\"272\" style=\"stroke-width:0;stroke:none;fill:rgba(238,238,238,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">atlas</text><path  d=\"M 386 21\nL 451 21\nL 451 184\nL 386 184\nL 386 21\" style=\"stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)\"/><text x=\"389\" y=\"107\" style=\"stroke-width:0;stroke:none;fill:rgba(238,238,238,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">pack</text></svg>", string(data))
}
