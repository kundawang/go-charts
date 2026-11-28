package main

import (
	"os"
	"path/filepath"

	charts "github.com/vicanso/go-charts/v2"
)

func writeFile(buf []byte) error {
	tmpPath := "./tmp"
	err := os.MkdirAll(tmpPath, 0700)
	if err != nil {
		return err
	}
	file := filepath.Join(tmpPath, "scatter-chart.png")
	return os.WriteFile(file, buf, 0600)
}

func main() {
	// 敌人速度(x)与命中率(y)，同一 x 可有多个点，散点图不会将它们连成轨迹
	// 第三个值是可选的非负气泡大小
	p, err := charts.ScatterRender(
		[][]charts.ScatterPoint{
			{
				{X: 1, Y: 0.92, Size: 10},
				{X: 1, Y: 0.95, Size: 12},
				{X: 3, Y: 0.86, Size: 20},
				{X: 5, Y: 0.78, Size: 30},
				{X: 8, Y: 0.61, Size: 48},
				{X: 10, Y: 0.52, Size: 60},
			},
			{
				{X: 2, Y: 0.9, Size: 0},
				{X: 4, Y: 0.8, Size: 0},
				{X: 6, Y: 0.7, Size: 0},
			},
		},
		[]string{
			"boss",
			"minion",
		},
		charts.TitleTextOptionFunc("Enemy Speed vs Hit Rate"),
		// 气泡直径映射到 10px ~ 50px，未设置大小的点使用默认 10px
		charts.ScatterSymbolSizeOptionFunc(10, 10, 50),
		func(opt *charts.ChartOption) {
			opt.Legend.Padding = charts.Box{
				Top:    5,
				Bottom: 10,
			}
			opt.YAxisOptions = []charts.YAxisOption{
				{
					SplitLineShow: charts.FalseFlag(),
				},
			}
		},
	)
	if err != nil {
		panic(err)
	}
	buf, err := p.Bytes()
	if err != nil {
		panic(err)
	}
	err = writeFile(buf)
	if err != nil {
		panic(err)
	}
}
