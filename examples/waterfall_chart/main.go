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

	file := filepath.Join(tmpPath, "waterfall-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	seriesList := charts.NewWaterfallSeriesList(120, []float64{
		45,
		-30,
		80,
		-15,
		-40,
		60,
	})
	seriesList[0].Label.Show = true
	p, err := charts.Render(charts.ChartOption{
		SeriesList: seriesList,
		XAxis: charts.XAxisOption{
			Data: []string{
				"Initial",
				"Textures",
				"Audio",
				"Models",
				"Cleanup",
				"Compress",
				"Patch",
			},
		},
	},
		charts.TitleTextOptionFunc("Resource Size (MB)"),
		charts.PNGTypeOption(),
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
