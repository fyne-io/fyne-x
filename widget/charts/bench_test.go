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

			renderer := newCartesianRenderer(chart)
			renderer.Layout(fyne.NewSize(640, 360))

			b.ResetTimer()
			for range b.N {
				renderer.Layout(fyne.NewSize(640, 360))
			}
		})
	}
}

func BenchmarkScatterRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatterChart(WithPointRadius(4))
	for group := range 3 {
		samples := make([]Sample, 90)
		for i := range samples {
			samples[i] = Sample{X: float64(group*40 + i%30), Y: float64(i % 50)}
		}
		chart.SetSeries(append(chart.Series(), Series{Name: "g", Samples: samples})...)
	}

	renderer := newCartesianRenderer(chart)
	renderer.Layout(fyne.NewSize(640, 360))

	b.ResetTimer()
	for range b.N {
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

	renderer := newCartesianRenderer(chart)
	size := fyne.NewSize(640, 360)

	b.ResetTimer()
	for range b.N {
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

	renderer := newCartesianRenderer(chart)

	b.ResetTimer()
	for i := range b.N {
		renderer.Layout(fyne.NewSize(640+float32(i%120), 360+float32(i%80)))
	}
}

// curveSeries returns line series with the given number of points, drawn on
// the same axes as the main data.
func curveSeries(count, curves int) []Series {
	series := make([]Series, curves)
	for c := range series {
		samples := make([]Sample, count)
		for i := range samples {
			x := float64(i) * 100 / float64(count)
			samples[i] = Sample{X: x, Y: math.Sin(x/10) * 20}
		}
		series[c] = Series{Name: fmt.Sprintf("curve %d", c), Samples: samples}
	}
	return series
}

func BenchmarkLineSeriesLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	for _, curves := range []int{0, 1, 2, 5} {
		b.Run(fmt.Sprintf("%d", curves), func(b *testing.B) {
			chart := NewLineChart(WithLineWidth(2))
			series := append([]Series{{Samples: lineSeries(1000)}}, curveSeries(60, curves)...)
			chart.SetSeries(series...)

			renderer := newCartesianRenderer(chart)
			renderer.Layout(fyne.NewSize(640, 360))

			b.ResetTimer()
			for range b.N {
				renderer.Layout(fyne.NewSize(640, 360))
			}
		})
	}
}

func BenchmarkHistogramSeriesRaster(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	mean := Series{Name: "Mean", Dashed: true, Samples: []Sample{{X: 180, Y: 0}, {X: 180, Y: 700}}}
	fit := Series{Name: "Fit", Samples: curveSeries(60, 1)[0].Samples}

	for _, test := range []struct {
		name   string
		series []Series
	}{
		{"mean", []Series{mean}},
		{"fit", []Series{fit}},
		{"both", []Series{mean, fit}},
	} {
		b.Run(test.name, func(b *testing.B) {
			chart := NewHistogramChart()
			chart.SetBins([]float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330, 360},
				[]float64{10, 20, 40, 80, 160, 320, 620, 700, 640, 480, 300, 180})
			chart.SetSeries(test.series...)

			renderer := newCartesianRenderer(chart)
			renderer.Layout(fyne.NewSize(900, 600))

			b.ResetTimer()
			for range b.N {
				renderer.Layout(fyne.NewSize(900, 600))
			}
		})
	}
}

func BenchmarkHistogramSeriesLayout(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewHistogramChart()
	chart.SetBins([]float64{0, 30, 60, 90, 120, 150, 180, 210, 240, 270, 300, 330, 360},
		[]float64{10, 20, 40, 80, 160, 320, 620, 700, 640, 480, 300, 180})
	chart.SetSeries(
		Series{Name: "Mean", Dashed: true, Samples: []Sample{{X: 180, Y: 0}, {X: 180, Y: 700}}},
		Series{Name: "Fit", Samples: curveSeries(60, 1)[0].Samples},
	)

	renderer := newCartesianRenderer(chart)
	size := fyne.NewSize(900, 600)

	b.ResetTimer()
	for range b.N {
		renderer.Layout(size)
	}
}

func BenchmarkHistogramEqualizerUpdate(b *testing.B) {
	a := test.NewApp()
	defer a.Quit()

	const bands = 31
	edges := make([]float64, bands+1)
	categories := make([]string, bands)
	counts := make([]float64, bands)
	for i := range edges {
		edges[i] = float64(i)
	}
	for i := range counts {
		counts[i] = 20 + float64((i*17)%70)
	}

	chart := NewHistogramChart(
		WithCategories(categories...),
		WithCornerRadius(2),
		WithYRange(0, 100),
	)
	chart.SetBins(edges, counts)
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(900, 500))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		counts[i%bands] = 4 + float64((i*29)%92)
		chart.SetBins(edges, counts)
	}
}
