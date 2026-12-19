package charts

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestPieLegendHidden(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart(WithLegend(false))
	chart.SetSlices(
		Slice{Name: "A", Value: 70},
		Slice{Name: "B", Value: 30},
	)
	renderer := newPieChartRenderer(chart)
	size := fyne.NewSize(300, 200)
	renderer.Layout(size)

	if renderer.legend.box.Visible() {
		t.Error("pie legend is visible with WithLegend(false)")
	}
	if got := renderer.image.Size().Width; got != size.Width {
		t.Errorf("pie width with hidden legend = %v, want %v", got, size.Width)
	}

	chart.SetLegend(true)
	renderer.Layout(size)
	if !renderer.legend.box.Visible() {
		t.Error("pie legend is hidden after SetLegend(true)")
	}
	if got := renderer.image.Size().Width; got >= size.Width {
		t.Errorf("pie width with visible legend = %v, want less than %v", got, size.Width)
	}
}

func TestPieFullSlice(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewPieChart()
	chart.SetSlices(Slice{Name: "All", Value: 100})
	renderer := newPieChartRenderer(chart)

	img, ok := renderer.raster(160, 160).(*image.RGBA)
	if !ok {
		t.Fatal("pie raster is not an RGBA image")
	}
	opaque := 0
	for y := 0; y < 160; y++ {
		for x := 0; x < 160; x++ {
			if _, _, _, alpha := img.At(x, y).RGBA(); alpha != 0 {
				opaque++
			}
		}
	}
	if opaque < 10000 {
		t.Errorf("100%% pie slice drew %d opaque pixels, want a full disc", opaque)
	}
	if _, _, _, alpha := img.At(80, 80).RGBA(); alpha == 0 {
		t.Error("center of a 100% pie slice is transparent")
	}
}
