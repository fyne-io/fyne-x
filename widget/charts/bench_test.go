package charts

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func BenchmarkLineRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	for _, count := range []int{100, 1000, 10000, 100000} {
		b.Run(fmt.Sprintf("%d", count), func(b *testing.B) {
			data := make([]float32, count)
			for i := range data {
				data[i] = float32(i%100) - 50
			}

			chart := NewLineChart(&Options{LineWidth: 2, Fill: true})
			chart.SetData([][]float32{data})

			renderer := newLineChartRenderer(chart)
			renderer.Layout(fyne.NewSize(640, 360))

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				renderer.raster(600, 320)
			}
		})
	}
}

func BenchmarkChartLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(&Options{LineWidth: 2, Fill: true, SeriesNames: []string{"CPU", "Memory"}})
	data := make([]float32, 500)
	for i := range data {
		data[i] = float32(i % 50)
	}
	chart.SetData([][]float32{data, data})

	renderer := newLineChartRenderer(chart)
	size := fyne.NewSize(640, 360)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.Layout(size)
	}
}

func BenchmarkChartLayoutResize(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(&Options{LineWidth: 2, Fill: true, SeriesNames: []string{"CPU", "Memory"}})
	data := make([]float32, 500)
	for i := range data {
		data[i] = float32(i % 50)
	}
	chart.SetData([][]float32{data, data})

	renderer := newLineChartRenderer(chart)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.Layout(fyne.NewSize(640+float32(i%120), 360+float32(i%80)))
	}
}

func BenchmarkScatterRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewChart(SCatter, &Options{PointRadius: 4})
	for group := 0; group < 3; group++ {
		samples := make([]ScatterSample, 90)
		for i := range samples {
			samples[i] = ScatterSample{
				X: float64(group*40 + i%30),
				Y: float64(i % 50),
			}
		}
		chart.SetScatter(append(chart.scatter, ScatterSeries{Name: "g", Samples: samples})...)
	}

	renderer := newScatterRenderer(chart)
	renderer.Layout(fyne.NewSize(640, 360))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.raster(600, 320)
	}
}
