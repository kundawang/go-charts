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

	file := filepath.Join(tmpPath, "error-bar.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	// The mean duration of each sample
	values := []float64{
		120,
		132,
		101,
		134,
		90,
		230,
		210,
	}
	// The lower and upper bounds of each sample
	bounds := [][2]float64{
		{110, 130},
		{128, 140},
		{96, 106},
		{130, 138},
		{80, 102},
		{220, 245},
		{200, 220},
	}
	seriesList := charts.NewSeriesListDataFromValues([][]float64{
		values,
	})
	for index, bound := range bounds {
		seriesList[0].Data[index].LowerBound = charts.NewFloatPoint(bound[0])
		seriesList[0].Data[index].UpperBound = charts.NewFloatPoint(bound[1])
	}

	p, err := charts.Render(
		charts.ChartOption{
			Type: charts.ChartOutputPNG,
			Title: charts.TitleOption{
				Text: "Encoding Duration",
			},
			XAxis: charts.NewXAxisOption([]string{
				"Mon",
				"Tue",
				"Wed",
				"Thu",
				"Fri",
				"Sat",
				"Sun",
			}),
			SeriesList: seriesList,
		},
		charts.ErrorBarOptionFunc(0),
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
