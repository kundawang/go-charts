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
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSeriesListDataFromValues(t *testing.T) {
	assert := assert.New(t)

	assert.Equal(SeriesList{
		{
			Type: ChartTypeBar,
			Data: []SeriesData{
				{
					Value: 1.0,
				},
			},
		},
	}, NewSeriesListDataFromValues([][]float64{
		{
			1,
		},
	}, ChartTypeBar))
}

func TestSeriesLists(t *testing.T) {
	assert := assert.New(t)
	seriesList := NewSeriesListDataFromValues([][]float64{
		{
			1,
			2,
		},
		{
			10,
		},
	}, ChartTypeBar)

	assert.Equal(2, len(seriesList.Filter(ChartTypeBar)))
	assert.Equal(0, len(seriesList.Filter(ChartTypeLine)))

	max, min := seriesList.GetMaxMin(0)
	assert.Equal(float64(10), max)
	assert.Equal(float64(1), min)

	assert.Equal(seriesSummary{
		MaxIndex:     1,
		MaxValue:     2,
		MinIndex:     0,
		MinValue:     1,
		AverageValue: 1.5,
	}, seriesList[0].Summary())
}

func TestGetStackMaxMin(t *testing.T) {
	assert := assert.New(t)

	// 同一分类的正、负值分别累计
	seriesList := NewSeriesListDataFromValues([][]float64{
		{3, -2},
		{4, -5},
	}, ChartTypeBar)
	max, min := seriesList.GetStackMaxMin(0)
	assert.Equal(float64(7), max)
	assert.Equal(float64(-7), min)

	// 缺值（分类数量不一致）不影响其它分类的累计
	seriesList = NewSeriesListDataFromValues([][]float64{
		{5, -3, 2},
		{4, -2},
	}, ChartTypeBar)
	max, min = seriesList.GetStackMaxMin(0)
	assert.Equal(float64(9), max)
	assert.Equal(float64(-5), min)

	// 非法数值（空值、NaN、Inf）按缺值处理
	seriesList = NewSeriesListDataFromValues([][]float64{
		{5, nullValue},
		{math.NaN(), -2},
		{math.Inf(1), -3},
	}, ChartTypeBar)
	max, min = seriesList.GetStackMaxMin(0)
	assert.Equal(float64(5), max)
	assert.Equal(float64(-5), min)

	// 全部为正/负值时，零线仍在范围内
	seriesList = NewSeriesListDataFromValues([][]float64{
		{3, 4},
		{4, 3},
	}, ChartTypeBar)
	max, min = seriesList.GetStackMaxMin(0)
	assert.Equal(float64(7), max)
	assert.Equal(float64(0), min)

	// 只统计指定轴的系列
	seriesList = NewSeriesListDataFromValues([][]float64{
		{3, -2},
		{4, -5},
	}, ChartTypeBar)
	seriesList[1].AxisIndex = 1
	max, min = seriesList.GetStackMaxMin(0)
	assert.Equal(float64(3), max)
	assert.Equal(float64(-2), min)
	max, min = seriesList.GetStackMaxMin(1)
	assert.Equal(float64(4), max)
	assert.Equal(float64(-5), min)

	// 无有效数据时返回零值范围
	seriesList = NewSeriesListDataFromValues([][]float64{
		{nullValue},
	}, ChartTypeBar)
	max, min = seriesList.GetStackMaxMin(0)
	assert.Equal(float64(0), max)
	assert.Equal(float64(0), min)
}

func TestIsValidValue(t *testing.T) {
	assert := assert.New(t)

	assert.True(isValidValue(0))
	assert.True(isValidValue(-1.5))
	assert.False(isValidValue(nullValue))
	assert.False(isValidValue(math.NaN()))
	assert.False(isValidValue(math.Inf(1)))
	assert.False(isValidValue(math.Inf(-1)))
}

func TestFormatter(t *testing.T) {
	assert := assert.New(t)

	assert.Equal("a: 12%", NewPieLabelFormatter([]string{
		"a",
		"b",
	}, "")(0, 10, 0.12))

	assert.Equal("10", NewValueLabelFormatter([]string{
		"a",
		"b",
	}, "")(0, 10, 0.12))
}
