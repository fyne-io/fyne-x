package charts

import (
	"image/color"
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestFixedRanges(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(WithYRange(0, 100), WithXRange(0, 100))
	chart.SetSeries(Series{Samples: []Sample{{X: 50, Y: 50}}})

	renderer := newCartesianRenderer(chart)
	renderer.Layout(fyne.NewSize(400, 300))
	info := renderer.AtIndex(0, 0)
	if info == nil {
		t.Fatal("AtIndex returned nil")
	}
	pos, plotSize := renderer.chrome.plotRect(renderer.size)
	center := fyne.NewPos(pos.X+plotSize.Width/2, pos.Y+plotSize.Height/2)
	if math.Abs(float64(info.Position.X-center.X)) > 1 || math.Abs(float64(info.Position.Y-center.Y)) > 1 {
		t.Errorf("sample position = %v, want plot center %v", info.Position, center)
	}

	minX, maxX, xTicks := chart.options.xAxis(chart.series, 4)
	if minX != 0 || maxX != 100 {
		t.Errorf("X range = %v..%v, want 0..100", minX, maxX)
	}
	for _, tick := range xTicks {
		if tick < 0 || tick > 100 {
			t.Errorf("X tick %v is outside the fixed range", tick)
		}
	}
	minY, maxY, yTicks := chart.options.yAxis(chart.series, true, 4)
	if minY != 0 || maxY != 100 {
		t.Errorf("Y range = %v..%v, want 0..100", minY, maxY)
	}
	for _, tick := range yTicks {
		if tick < 0 || tick > 100 {
			t.Errorf("Y tick %v is outside the fixed range", tick)
		}
	}

	chart.SetYRange(10, 20)
	chart.SetXRange(20, 30)
	if minX, maxX, _ := chart.options.xAxis(chart.series, 4); minX != 20 || maxX != 30 {
		t.Errorf("SetXRange gave %v..%v, want 20..30", minX, maxX)
	}
	if minY, maxY, _ := chart.options.yAxis(chart.series, true, 4); minY != 10 || maxY != 20 {
		t.Errorf("SetYRange gave %v..%v, want 10..20", minY, maxY)
	}
}

func TestAutoAxisKeepsDataBounds(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	samples := make([]Sample, 500)
	for i := range samples {
		samples[i] = Sample{X: float64(i), Y: math.Sin(float64(i)*0.05) * 10}
	}
	chart := NewLineChart()
	chart.SetSeries(Series{Samples: samples})

	minX, maxX, xTicks := chart.options.xAxis(chart.series, 4)
	if minX != 0 || maxX != 499 {
		t.Errorf("automatic X range = %v..%v, want 0..499", minX, maxX)
	}
	if len(xTicks) < 3 {
		t.Errorf("automatic X axis has %d ticks %v, want several inside the data", len(xTicks), xTicks)
	}
	for _, tick := range xTicks {
		if tick < minX || tick > maxX {
			t.Errorf("X tick %v is outside the automatic data range %v..%v", tick, minX, maxX)
		}
	}

	size := fyne.NewSize(600, 400)
	renderer := chart.CreateRenderer()
	renderer.Layout(size)
	last, ok := chart.DataPosition(0, len(samples)-1)
	if !ok {
		t.Fatal("DataPosition failed on the last sample")
	}
	pos, plotSize := renderer.(*cartesianRenderer).chrome.plotRect(size)
	if want := pos.X + plotSize.Width; math.Abs(float64(last.X-want)) > 0.5 {
		t.Errorf("last sample X = %v, want the right edge of the plot %v", last.X, want)
	}

	scatter := NewScatterChart()
	scatter.SetSeries(Series{Samples: []Sample{{X: 0, Y: -12}, {X: 10, Y: 12}}})
	minY, maxY, yTicks := scatter.options.yAxis(scatter.series, false, 4)
	if minY != -12 || maxY != 12 {
		t.Errorf("automatic Y range = %v..%v, want -12..12", minY, maxY)
	}
	for _, tick := range yTicks {
		if tick < minY || tick > maxY {
			t.Errorf("Y tick %v is outside the automatic data range %v..%v", tick, minY, maxY)
		}
	}
}

func TestSchemeSafety(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	if got := (Scheme{}).ColorAt(0); got == nil {
		t.Error("empty scheme ColorAt returned nil, want transparent")
	}
	scheme := Scheme{color.NRGBA{R: 0xff, A: 0xff}, color.NRGBA{B: 0xff, A: 0xff}}
	if got := scheme.ColorAt(-1); got != scheme[1] {
		t.Errorf("negative scheme index gave %v, want the last color %v", got, scheme[1])
	}
	if got := CategoricalScheme(nil); len(got) == 0 {
		t.Error("CategoricalScheme(nil) returned an empty scheme")
	}

	chart := NewLineChart(WithScheme(Scheme{}))
	chart.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}})
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(400, 300))
}

func TestMinSize(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	for _, chart := range []*Chart{
		NewLineChart(),
		NewBarChart(),
		NewHistogramChart(),
		NewScatterChart(),
		NewPieChart(),
	} {
		if got := chart.CreateRenderer().MinSize(); got != fyne.NewSize(320, 200) {
			t.Errorf("%T default MinSize = %v, want 320x200", chart, got)
		}
		chart.SetMinSize(500, 300)
		if got := chart.CreateRenderer().MinSize(); got != fyne.NewSize(500, 300) {
			t.Errorf("%T SetMinSize gave %v, want 500x300", chart, got)
		}
	}

	chart := NewLineChart(WithMinSize(640, 360))
	if got := chart.CreateRenderer().MinSize(); got != fyne.NewSize(640, 360) {
		t.Errorf("WithMinSize gave %v, want 640x360", got)
	}
}

func TestDynamicMargins(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	sparkline := NewLineChart(WithLabels(false))
	sparkline.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}})
	renderer := newCartesianRenderer(sparkline)
	size := fyne.NewSize(300, 200)
	renderer.Layout(size)
	pos, plotSize := renderer.chrome.plotRect(size)
	if pos != fyne.NewPos(chartSparkPadding, chartSparkPadding) {
		t.Errorf("plot position without labels = %v, want %v", pos, fyne.NewPos(chartSparkPadding, chartSparkPadding))
	}
	wantSize := fyne.NewSize(size.Width-2*chartSparkPadding, size.Height-2*chartSparkPadding)
	if plotSize != wantSize {
		t.Errorf("plot size without labels = %v, want %v", plotSize, wantSize)
	}

	short := NewLineChart(WithYFormat(func(float64) string { return "1" }))
	short.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}})
	shortRenderer := newCartesianRenderer(short)
	shortRenderer.Layout(size)

	long := NewLineChart(WithYFormat(func(float64) string { return "3.0 MB/s" }))
	long.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}})
	longRenderer := newCartesianRenderer(long)
	longRenderer.Layout(size)

	if longRenderer.chrome.margins.left <= shortRenderer.chrome.margins.left {
		t.Errorf("left margin with long Y labels = %v, want more than %v",
			longRenderer.chrome.margins.left, shortRenderer.chrome.margins.left)
	}
	widest := float32(0)
	for i := range longRenderer.chrome.valueLabels {
		if !longRenderer.chrome.valueLabels[i].Visible() {
			continue
		}
		if width := longRenderer.chrome.valueMeasure[i].size.Width; width > widest {
			widest = width
		}
	}
	if want := widest + 14; longRenderer.chrome.margins.left != want {
		t.Errorf("left margin with long Y labels = %v, want %v", longRenderer.chrome.margins.left, want)
	}
}

func TestSeparateFormatters(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatterChart(
		WithXFormat(func(value float64) string { return "X:" + formatValue(value) }),
		WithYFormat(func(value float64) string { return "Y:" + formatValue(value) }),
	)
	chart.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 10, Y: 10}}})
	renderer := newCartesianRenderer(chart)
	renderer.Layout(fyne.NewSize(600, 400))

	xLabels := 0
	for _, label := range renderer.chrome.crossLabels {
		if !label.Visible() {
			continue
		}
		xLabels++
		if !strings.HasPrefix(label.Text, "X:") {
			t.Errorf("X label = %q, want the X format", label.Text)
		}
	}
	yLabels := 0
	for _, label := range renderer.chrome.valueLabels {
		if !label.Visible() {
			continue
		}
		yLabels++
		if !strings.HasPrefix(label.Text, "Y:") {
			t.Errorf("Y label = %q, want the Y format", label.Text)
		}
	}
	if xLabels == 0 || yLabels == 0 {
		t.Errorf("formatted labels: %d X labels and %d Y labels, want both", xLabels, yLabels)
	}
}

func TestSeriesLineWidth(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	if got := lineWidthFor(Series{}, 2); got != 2 {
		t.Errorf("default line width = %v, want 2", got)
	}
	if got := lineWidthFor(Series{LineWidth: 5}, 2); got != 5 {
		t.Errorf("series line width = %v, want 5", got)
	}

	chart := NewLineChart(WithLineWidth(2))
	chart.SetSeries(
		Series{Name: "Main", Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}},
		Series{Name: "Wide", Mark: MarkLine, LineWidth: 5, Samples: []Sample{{X: 0, Y: 0}, {X: 1, Y: 1}}},
	)
	if got := maxLineWidth(chart.series, 2); got != 5 {
		t.Errorf("max line width = %v, want 5", got)
	}
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(400, 200))
	if _, ok := chart.DataPosition(1, 0); !ok {
		t.Error("mixed line series was not laid out")
	}
	if got := renderer.(*cartesianRenderer).rasterPad(); got <= 1 {
		t.Errorf("raster pad = %v, want room for the wide line", got)
	}
}

func TestDataPosition(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(WithXRange(0, 100), WithYRange(0, 100))
	chart.SetSeries(Series{Samples: []Sample{{X: 50, Y: 50}}})
	if _, ok := chart.DataPosition(0, 0); ok {
		t.Error("DataPosition succeeded before the chart was rendered")
	}

	size := fyne.NewSize(400, 300)
	renderer := chart.CreateRenderer()
	renderer.Layout(size)
	pos, ok := chart.DataPosition(0, 0)
	if !ok {
		t.Fatal("DataPosition failed for a rendered chart")
	}
	line := renderer.(*cartesianRenderer)
	plotPos, plotSize := line.chrome.plotRect(size)
	center := fyne.NewPos(plotPos.X+plotSize.Width/2, plotPos.Y+plotSize.Height/2)
	if math.Abs(float64(pos.X-center.X)) > 1 || math.Abs(float64(pos.Y-center.Y)) > 1 {
		t.Errorf("DataPosition = %v, want plot center %v", pos, center)
	}
	if _, ok := chart.DataPosition(0, 1); ok {
		t.Error("DataPosition succeeded for an unknown sample")
	}
	if _, ok := chart.DataPosition(1, 0); ok {
		t.Error("DataPosition succeeded for an unknown series")
	}

	histogram := NewHistogramChart()
	histogram.SetBins([]float64{0, 1, 2}, []float64{2, 5})
	histogramRenderer := histogram.CreateRenderer()
	histogramRenderer.Layout(size)
	histogramPos, ok := histogram.DataPosition(0, 1)
	if !ok {
		t.Fatal("DataPosition failed on a histogram")
	}
	barPos, barSize, ok := histogram.DataRect(0, 1)
	if !ok {
		t.Fatal("DataRect failed on a histogram bin")
	}
	want := fyne.NewPos(barPos.X+barSize.Width/2, barPos.Y)
	if math.Abs(float64(histogramPos.X-want.X)) > 0.5 || math.Abs(float64(histogramPos.Y-want.Y)) > 0.5 {
		t.Errorf("histogram DataPosition = %v, want the top of bar 1 at %v", histogramPos, want)
	}
}
