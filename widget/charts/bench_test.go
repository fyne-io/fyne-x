package charts

import (
	"fmt"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func lineSeries(count int) []Sample {
	samples := make([]Sample, count)
	for i := range samples {
		samples[i] = Sample{X: float64(i), Y: float64(i%100) - 50}
	}
	return samples
}

func BenchmarkLineRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	for _, count := range []int{100, 1000, 10000, 100000} {
		b.Run(fmt.Sprintf("%d", count), func(b *testing.B) {
			chart := NewLineChart(WithLineWidth(2), WithFill(true))
			chart.SetSeries(Series{Samples: lineSeries(count)})

			renderer := newLineChartRenderer(chart)
			renderer.Layout(fyne.NewSize(640, 360))

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				renderer.raster(600, 320)
			}
		})
	}
}

func BenchmarkScatterRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatterChart(WithPointRadius(4))
	for group := 0; group < 3; group++ {
		samples := make([]Sample, 90)
		for i := range samples {
			samples[i] = Sample{X: float64(group*40 + i%30), Y: float64(i % 50)}
		}
		chart.SetSeries(append(chart.Series(), Series{Name: "g", Samples: samples})...)
	}

	renderer := newScatterRenderer(chart)
	renderer.Layout(fyne.NewSize(640, 360))

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.raster(600, 320)
	}
}

func BenchmarkChartLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(WithLineWidth(2), WithFill(true))
	chart.SetSeries(
		Series{Name: "CPU", Samples: lineSeries(500)},
		Series{Name: "Memory", Samples: lineSeries(500)},
	)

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

	chart := NewLineChart(WithLineWidth(2), WithFill(true))
	chart.SetSeries(
		Series{Name: "CPU", Samples: lineSeries(500)},
		Series{Name: "Memory", Samples: lineSeries(500)},
	)

	renderer := newLineChartRenderer(chart)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.Layout(fyne.NewSize(640+float32(i%120), 360+float32(i%80)))
	}
}
