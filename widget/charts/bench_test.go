package charts

import (
	"fmt"
	"math"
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
				renderer.Layout(fyne.NewSize(640, 360))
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

// overlaySeries returns curve overlays with the given number of points.
func overlaySeries(count, curves int) []Series {
	series := make([]Series, curves)
	for c := range series {
		samples := make([]Sample, count)
		for i := range samples {
			x := float64(i) * 100 / float64(count)
			samples[i] = Sample{X: x, Y: math.Sin(x/10) * 20}
		}
		series[c] = Series{Name: fmt.Sprintf("overlay %d", c), Samples: samples}
	}
	return series
}

func BenchmarkLineOverlayLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	for _, curves := range []int{0, 1, 2, 5} {
		b.Run(fmt.Sprintf("%d", curves), func(b *testing.B) {
			chart := NewLineChart(WithLineWidth(2))
			chart.SetSeries(Series{Samples: lineSeries(1000)})
			chart.SetOverlay(overlaySeries(60, curves)...)

			renderer := newLineChartRenderer(chart)
			renderer.Layout(fyne.NewSize(640, 360))

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				renderer.Layout(fyne.NewSize(640, 360))
			}
		})
	}
}

func BenchmarkHistogramOverlayLines(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	mean := Series{Name: "Mean", Dashed: true, Samples: []Sample{{X: 180, Y: 0}, {X: 180, Y: 700}}}
	fit := Series{Name: "Fit", Samples: overlaySeries(60, 1)[0].Samples}

	for _, test := range []struct {
		name     string
		overlays []Series
	}{
		{"mean", []Series{mean}},
		{"fit", []Series{fit}},
		{"both", []Series{mean, fit}},
	} {
		b.Run(test.name, func(b *testing.B) {
			chart := NewHistogramChart()
			chart.SetBins([]float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330, 360},
				[]float64{10, 20, 40, 80, 160, 320, 620, 700, 640, 480, 300, 180})
			chart.SetOverlay(test.overlays...)

			renderer := newBarChartRenderer(chart)
			renderer.Layout(fyne.NewSize(900, 600))

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				renderer.layoutOverlays(renderer.palette())
			}
		})
	}
}

func BenchmarkHistogramOverlayLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewHistogramChart()
	chart.SetBins([]float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330, 360},
		[]float64{10, 20, 40, 80, 160, 320, 620, 700, 640, 480, 300, 180})
	chart.SetOverlay(
		Series{Name: "Mean", Dashed: true, Samples: []Sample{{X: 180, Y: 0}, {X: 180, Y: 700}}},
		Series{Name: "Fit", Samples: overlaySeries(60, 1)[0].Samples},
	)

	renderer := newBarChartRenderer(chart)
	size := fyne.NewSize(900, 600)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		renderer.Layout(size)
	}
}
