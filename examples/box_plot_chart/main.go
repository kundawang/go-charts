package main

import (
	"os"
	"path/filepath"

	"github.com/vicanso/go-charts/v2"
)

func writeFile(buf []byte) error {
	tmpPath := "./tmp"
	err := os.MkdirAll(tmpPath, 0700)
	if err != nil {
		return err
	}

	file := filepath.Join(tmpPath, "box-plot-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	// 每一行为一个分类的原始帧耗时(ms)
	values := [][]float64{
		{
			12.1, 12.4, 12.8, 13.0, 13.2, 13.3, 13.5, 13.8,
			14.0, 14.2, 14.5, 15.1, 16.0, 18.2, 24.5,
		},
		{
			10.2, 10.5, 10.8, 11.0, 11.2, 11.4, 11.6, 11.8,
			12.0, 12.2, 12.4, 12.9, 13.5, 40.2,
		},
		{
			16.0, 16.5, 17.0, 17.5, 18.0, 18.5, 19.0, 19.5,
			20.0, 21.0, 22.0, 23.0, 25.0, 30.0,
		},
		{
			20.0, 20.0, 20.0, 20.0, 20.0, 20.0,
		},
	}
	p, err := charts.BoxPlotRender(
		values,
		charts.TitleTextOptionFunc("Game Frame Time"),
		charts.XAxisDataOptionFunc([]string{
			"Device A",
			"Device B",
			"Device C",
			"Device D",
		}),
		charts.PaddingOptionFunc(charts.Box{
			Top:    40,
			Right:  30,
			Bottom: 10,
			Left:   30,
		}),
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
