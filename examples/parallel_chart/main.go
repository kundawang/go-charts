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

	file := filepath.Join(tmpPath, "parallel-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	// Each row is one character record, every column is a property of the
	// character (move, attack, defense and magic).
	values := [][]float64{
		{
			80,
			95,
			20,
			30,
		},
		{
			60,
			70,
			80,
			40,
		},
		{
			40,
			30,
			95,
			85,
		},
	}
	p, err := charts.ParallelRender(
		values,
		charts.TitleTextOptionFunc("Character Attributes"),
		charts.LegendLabelsOptionFunc([]string{
			"Warrior",
			"Mage",
			"Guardian",
		}),
		charts.ParallelIndicatorOptionFunc([]string{
			"Move",
			"Attack",
			"Defense",
			"Magic",
		}, []float64{
			0,
			0,
			0,
			0,
		}, []float64{
			100,
			100,
			100,
			100,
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
