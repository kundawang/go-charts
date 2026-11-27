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
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewWaterfallSegments(t *testing.T) {
	assert := assert.New(t)

	// 初值0，变化+5、-2、+4，各柱端点依次是 0->5、5->3、3->7，合计为7
	segments := NewWaterfallSegments(0, []float64{5, -2, 4})
	assert.Equal([]WaterfallSegment{
		{Start: 0, End: 0, Value: 0},
		{Start: 0, End: 5, Value: 5},
		{Start: 5, End: 3, Value: -2},
		{Start: 3, End: 7, Value: 4},
	}, segments)
	assert.Equal(7.0, WaterfallTotal(segments))

	// 负初值
	segments = NewWaterfallSegments(-10, []float64{3, -2})
	assert.Equal([]WaterfallSegment{
		{Start: 0, End: -10, Value: -10},
		{Start: -10, End: -7, Value: 3},
		{Start: -7, End: -9, Value: -2},
	}, segments)
	assert.Equal(-9.0, WaterfallTotal(segments))

	// 零变化
	segments = NewWaterfallSegments(5, []float64{0, 1})
	assert.Equal([]WaterfallSegment{
		{Start: 0, End: 5, Value: 5},
		{Start: 5, End: 5, Value: 0},
		{Start: 5, End: 6, Value: 1},
	}, segments)

	// 缺值按0处理
	segments = NewWaterfallSegments(1, []float64{nullValue, 2})
	assert.Equal([]WaterfallSegment{
		{Start: 0, End: 1, Value: 1},
		{Start: 1, End: 1, Value: 0, IsNull: true},
		{Start: 1, End: 3, Value: 2},
	}, segments)
	assert.Equal(3.0, WaterfallTotal(segments))

	// 无变化项时仅有初值柱
	assert.Equal([]WaterfallSegment{
		{Start: 0, End: 0, Value: 0},
	}, NewWaterfallSegments(0, nil))
	assert.Equal(0.0, WaterfallTotal(nil))
}

func TestGetWaterfallMaxMin(t *testing.T) {
	assert := assert.New(t)

	// 范围需要包含每个累计中间值(0, 5, 3, 7)以及0和合计
	seriesList := NewWaterfallSeriesList(0, []float64{5, -2, 4})
	max, min := getWaterfallMaxMin(seriesList, 0)
	assert.Equal(7.0, max)
	assert.Equal(0.0, min)

	// 负初值，累计值均小于0，范围仍包含0(合计柱从0开始)
	seriesList = NewWaterfallSeriesList(-10, []float64{3, -2})
	max, min = getWaterfallMaxMin(seriesList, 0)
	assert.Equal(0.0, max)
	assert.Equal(-10.0, min)

	// 中间累计值超过初值与变化值本身
	seriesList = NewWaterfallSeriesList(100, []float64{50, -200})
	max, min = getWaterfallMaxMin(seriesList, 0)
	assert.Equal(150.0, max)
	assert.Equal(-50.0, min)
}

func TestPadWaterfallXAxisData(t *testing.T) {
	assert := assert.New(t)

	// 自动追加合计柱的label
	assert.Equal([]string{"a", "b", "Total"},
		padWaterfallXAxisData([]string{"a", "b"}, NewWaterfallSeriesList(1, []float64{2}), ""))
	// 自定义合计名称
	assert.Equal([]string{"a", "b", "Sum"},
		padWaterfallXAxisData([]string{"a", "b"}, NewWaterfallSeriesList(1, []float64{2}), "Sum"))
	// label不足时补空字符串
	assert.Equal([]string{"a", "", "Total"},
		padWaterfallXAxisData([]string{"a"}, NewWaterfallSeriesList(1, []float64{2}), ""))
	// label已足够时不处理
	assert.Equal([]string{"a", "b", "c"},
		padWaterfallXAxisData([]string{"a", "b", "c"}, NewWaterfallSeriesList(1, []float64{2}), ""))
}

func TestWaterfallChart(t *testing.T) {
	assert := assert.New(t)

	// 固定画布(600x400)核对柱的顺序与端点：
	// 初值0，变化+5、-2、+4，各柱端点依次是 0->5、5->3、3->7，合计柱为 0->7
	seriesList := NewWaterfallSeriesList(0, []float64{5, -2, 4})
	seriesList[0].Label.Show = true
	p, err := Render(ChartOption{
		SeriesList: seriesList,
		XAxis: XAxisOption{
			Data: []string{"Start", "Texture", "Audio", "Clean"},
		},
	}, SVGTypeOption())
	assert.Nil(err)
	data, err := p.Bytes()
	assert.Nil(err)
	svg := string(data)
	// 数值轴范围包含每个累计中间值(0~12)
	for _, label := range []string{">0<", ">2<", ">4<", ">6<", ">8<", ">10<", ">12<"} {
		assert.True(strings.Contains(svg, label), label)
	}
	// x轴label顺序及自动追加的合计
	for _, label := range []string{">Start<", ">Texture<", ">Audio<", ">Clean<", ">Total<"} {
		assert.True(strings.Contains(svg, label), label)
	}
	// 各柱端点(画布y坐标)：0->0(零高度柱)、0->5、5->3、3->7、合计0->7
	for _, bar := range []string{
		// 初值0的零高度柱
		`<path  d="M 58 348
L 144 348
L 144 349
L 58 349
L 58 348" style="stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)"/>`,
		// 0->5 正增长
		`<path  d="M 164 213
L 250 213
L 250 349
L 164 349
L 164 213" style="stroke-width:0;stroke:none;fill:rgba(145,204,117,1.0)"/>`,
		// 5->3 下降
		`<path  d="M 270 213
L 356 213
L 356 268
L 270 268
L 270 213" style="stroke-width:0;stroke:none;fill:rgba(238,102,102,1.0)"/>`,
		// 3->7 正增长
		`<path  d="M 377 158
L 463 158
L 463 268
L 377 268
L 377 158" style="stroke-width:0;stroke:none;fill:rgba(145,204,117,1.0)"/>`,
		// 合计 0->7
		`<path  d="M 483 158
L 569 158
L 569 349
L 483 349
L 483 158" style="stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)"/>`,
	} {
		assert.True(strings.Contains(svg, bar), bar)
	}
	// 连接线(上一累计值水平连接到下一柱)
	for _, line := range []string{
		`<path stroke-dasharray="4.0, 2.0" d="M 144 350
L 164 350"`,
		`<path stroke-dasharray="4.0, 2.0" d="M 250 213
L 270 213"`,
		`<path stroke-dasharray="4.0, 2.0" d="M 356 268
L 377 268"`,
		`<path stroke-dasharray="4.0, 2.0" d="M 463 158
L 483 158"`,
	} {
		assert.True(strings.Contains(svg, line), line)
	}
	// 完整快照
	assert.Equal("<svg xmlns=\"http://www.w3.org/2000/svg\" xmlns:xlink=\"http://www.w3.org/1999/xlink\" width=\"600\" height=\"400\">\\n<path  d=\"M 0 0\nL 600 0\nL 600 400\nL 0 400\nL 0 0\" style=\"stroke-width:0;stroke:none;fill:rgba(255,255,255,1.0)\"/><text x=\"20\" y=\"27\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">12</text><text x=\"20\" y=\"82\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">10</text><text x=\"29\" y=\"137\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">8</text><text x=\"29\" y=\"192\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">6</text><text x=\"29\" y=\"247\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">4</text><text x=\"29\" y=\"302\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">2</text><text x=\"29\" y=\"357\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">0</text><path  d=\"M 48 20\nL 580 20\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 75\nL 580 75\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 130\nL 580 130\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 185\nL 580 185\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 240\nL 580 240\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 295\nL 580 295\" style=\"stroke-width:1;stroke:rgba(224,230,242,1.0);fill:none\"/><path  d=\"M 48 355\nL 48 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 154 355\nL 154 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 260 355\nL 260 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 367 355\nL 367 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 473 355\nL 473 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 580 355\nL 580 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><path  d=\"M 48 350\nL 580 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"84\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">Start</text><text x=\"181\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">Texture</text><text x=\"293\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">Audio</text><text x=\"401\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">Clean</text><text x=\"508\" y=\"375\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:15.3px;font-family:'Roboto Medium',sans-serif\">Total</text><path  d=\"M 58 348\nL 144 348\nL 144 349\nL 58 349\nL 58 348\" style=\"stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)\"/><text x=\"97\" y=\"346\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:12.8px;font-family:'Roboto Medium',sans-serif\">0</text><path  d=\"M 164 213\nL 250 213\nL 250 349\nL 164 349\nL 164 213\" style=\"stroke-width:0;stroke:none;fill:rgba(145,204,117,1.0)\"/><path stroke-dasharray=\"4.0, 2.0\" d=\"M 144 350\nL 164 350\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"199\" y=\"211\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:12.8px;font-family:'Roboto Medium',sans-serif\">+5</text><path  d=\"M 270 213\nL 356 213\nL 356 268\nL 270 268\nL 270 213\" style=\"stroke-width:0;stroke:none;fill:rgba(238,102,102,1.0)\"/><path stroke-dasharray=\"4.0, 2.0\" d=\"M 250 213\nL 270 213\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"307\" y=\"211\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:12.8px;font-family:'Roboto Medium',sans-serif\">-2</text><path  d=\"M 377 158\nL 463 158\nL 463 268\nL 377 268\nL 377 158\" style=\"stroke-width:0;stroke:none;fill:rgba(145,204,117,1.0)\"/><path stroke-dasharray=\"4.0, 2.0\" d=\"M 356 268\nL 377 268\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"412\" y=\"156\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:12.8px;font-family:'Roboto Medium',sans-serif\">+4</text><path  d=\"M 483 158\nL 569 158\nL 569 349\nL 483 349\nL 483 158\" style=\"stroke-width:0;stroke:none;fill:rgba(84,112,198,1.0)\"/><path stroke-dasharray=\"4.0, 2.0\" d=\"M 463 158\nL 483 158\" style=\"stroke-width:1;stroke:rgba(110,112,121,1.0);fill:none\"/><text x=\"522\" y=\"156\" style=\"stroke-width:0;stroke:none;fill:rgba(70,70,70,1.0);font-size:12.8px;font-family:'Roboto Medium',sans-serif\">7</text></svg>", svg)
}

func TestWaterfallChartEdgeCases(t *testing.T) {
	assert := assert.New(t)

	render := func(seriesList SeriesList, xData []string) error {
		_, err := Render(ChartOption{
			SeriesList: seriesList,
			XAxis: XAxisOption{
				Data: xData,
			},
		}, SVGTypeOption())
		return err
	}

	// 零变化
	seriesList := NewWaterfallSeriesList(5, []float64{0, 0, 0})
	seriesList[0].Label.Show = true
	assert.Nil(render(seriesList, []string{"a", "b", "c", "d"}))

	// 负初值
	seriesList = NewWaterfallSeriesList(-100, []float64{30, -20, 50})
	seriesList[0].Label.Show = true
	assert.Nil(render(seriesList, []string{"a", "b", "c", "d"}))

	// 缺值
	seriesList = NewWaterfallSeriesList(10, []float64{GetNullValue(), 5, GetNullValue()})
	seriesList[0].Label.Show = true
	assert.Nil(render(seriesList, []string{"a", "b", "c", "d"}))

	// 长标签
	seriesList = NewWaterfallSeriesList(0, []float64{1, 2})
	assert.Nil(render(seriesList, []string{
		"this is a very long label for the initial value",
		"this is a very long label for the first change",
		"this is a very long label for the second change",
	}))

	// 大量项目
	changes := make([]float64, 0, 200)
	names := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		v := float64(i%7 - 3)
		changes = append(changes, v)
		names = append(names, "item")
	}
	seriesList = NewWaterfallSeriesList(3, changes)
	seriesList[0].Label.Show = true
	assert.Nil(render(seriesList, names))

	// 只有初值
	seriesList = NewWaterfallSeriesList(8, nil)
	assert.Nil(render(seriesList, []string{"only"}))

	// 不能与其它图表混用
	mixed := append(NewWaterfallSeriesList(1, []float64{2}), NewSeriesFromValues([]float64{1, 2}, ChartTypeBar))
	_, err := Render(ChartOption{
		SeriesList: mixed,
	})
	assert.Equal("Waterfall can not mix other charts", err.Error())

	// WaterfallRender
	p, err := WaterfallRender(0, []float64{5, -2, 4},
		XAxisDataOptionFunc([]string{"a", "b", "c", "d"}),
		PNGTypeOption(),
	)
	assert.Nil(err)
	_, err = p.Bytes()
	assert.Nil(err)

	// NewWaterfallChart 直接渲染
	seriesList = NewWaterfallSeriesList(0, []float64{5, -2, 4})
	seriesList[0].Label.Show = true
	p, err = NewPainter(PainterOptions{
		Type:   ChartOutputSVG,
		Width:  600,
		Height: 400,
	})
	assert.Nil(err)
	_, err = NewWaterfallChart(p, WaterfallChartOption{
		SeriesList: seriesList,
		XAxis: NewXAxisOption([]string{
			"Start", "Texture", "Audio", "Clean",
		}),
	}).Render()
	assert.Nil(err)
	_, err = p.Bytes()
	assert.Nil(err)
}
