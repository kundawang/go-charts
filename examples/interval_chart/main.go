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

	file := filepath.Join(tmpPath, "interval-chart.png")
	err = os.WriteFile(file, buf, 0600)
	if err != nil {
		return err
	}
	return nil
}

func main() {
	p, err := charts.IntervalRender(
		[]charts.Interval{
			// 贴图阶段：两批贴图的区间重叠，需要分行
			{Track: "Texture", Start: 0, End: 4, Label: "diffuse"},
			{Track: "Texture", Start: 2, End: 5, Label: "atlas"},
			// 与前一段端点相接，可复用同一子行
			{Track: "Texture", Start: 5, End: 7, Label: "mipmap"},
			// 音频阶段与贴图并行，位于独立轨道
			{Track: "Audio", Start: 1, End: 6, Label: "bgm"},
			// 打包阶段
			{Track: "Pack", Start: 7, End: 10, Label: "bundle"},
		},
		charts.TitleTextOptionFunc("Game Asset Build"),
		charts.PaddingOptionFunc(charts.Box{
			Top:    20,
			Right:  40,
			Bottom: 20,
			Left:   20,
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
