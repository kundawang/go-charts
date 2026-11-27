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

	file := filepath.Join(tmpPath, "ridge-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	// The frame latency samples of three devices, every group keeps its raw
	// samples so that the bimodal distribution is visible.
	samples := [][]float64{
		{
			8, 9, 9, 10, 10, 11, 11, 12, 13, 30, 31, 32, 33, 34, 35,
		},
		{
			10, 11, 12, 12, 13, 14, 15, 16, 17, 22, 23, 24, 25, 26, 27,
		},
		{
			5, 6, 7, 8, 9, 18, 19, 20, 21, 22, 40, 41, 42, 43, 44,
		},
	}
	seriesList := charts.NewRidgeSeriesList(samples, "Device A", "Device B", "Device C")
	p, err := charts.Render(
		charts.ChartOption{
			SeriesList: seriesList,
			Legend: charts.NewLegendOption([]string{
				"Device A",
				"Device B",
				"Device C",
			}, charts.PositionCenter),
		},
		charts.TitleTextOptionFunc("Frame Latency Distribution"),
		charts.RidgeBandwidthOptionFunc(1.5),
		charts.WidthOptionFunc(800),
		charts.HeightOptionFunc(500),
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
