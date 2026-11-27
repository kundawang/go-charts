package main

import (
	"math"
	"math/rand"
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

	file := filepath.Join(tmpPath, "hexbin-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	// thousands of overlapping two dimensional sampling points
	r := rand.New(rand.NewSource(7))
	points := make([]charts.HexPoint, 0, 3000)
	// a dense cluster
	for i := 0; i < 2000; i++ {
		points = append(points, charts.HexPoint{
			X: r.NormFloat64()*1.5 + 4,
			Y: r.NormFloat64()*1.5 + 4,
		})
	}
	// a sparse cluster with negative coordinates
	for i := 0; i < 1000; i++ {
		points = append(points, charts.HexPoint{
			X: r.NormFloat64() - 5,
			Y: r.NormFloat64() - 3,
		})
	}
	// duplicate points and non-finite values are handled safely
	points = append(points,
		charts.HexPoint{X: 0, Y: 0},
		charts.HexPoint{X: 0, Y: 0},
		charts.HexPoint{X: math.NaN(), Y: 1},
	)

	p, err := charts.HexBinRender(
		points,
		charts.HexBinTypeOptionFunc(charts.ChartOutputPNG),
		charts.HexBinWidthOptionFunc(900),
		charts.HexBinHeightOptionFunc(600),
		charts.HexRadiusOptionFunc(18),
		charts.HexBinTitleOptionFunc(charts.TitleOption{
			Text: "Hexbin Density",
			Left: charts.PositionCenter,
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
