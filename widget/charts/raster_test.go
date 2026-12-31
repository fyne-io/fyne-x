package charts

import (
	"image"
	"image/color"
	"math"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func rasterAlphaNear(img image.Image, x, y, radius int) bool {
	for dy := -radius; dy <= radius; dy++ {
		for dx := -radius; dx <= radius; dx++ {
			px, py := x+dx, y+dy
			if !image.Pt(px, py).In(img.Bounds()) {
				continue
			}
			if _, _, _, a := img.At(px, py).RGBA(); a != 0 {
				return true
			}
		}
	}
	return false
}

func TestLineRasterAlignment(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewLineChart(WithLineWidth(2))
	chart.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 10, Y: 10}}})
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(400, 300))
	r := renderer.(*cartesianRenderer)

	scale := float64(scaling(r.image))
	w := int(math.Round(float64(r.image.Size().Width) * scale))
	h := int(math.Round(float64(r.image.Size().Height) * scale))
	img := r.raster(w, h)

	point, ok := chart.DataPosition(0, 1)
	if !ok {
		t.Fatal("DataPosition failed on the line endpoint")
	}
	px := int(math.Round(float64((point.X - r.image.Position().X)) * scale))
	py := int(math.Round(float64((point.Y - r.image.Position().Y)) * scale))
	if !rasterAlphaNear(img, px, py, 2) {
		t.Errorf("line raster is transparent at the sample position %v (pixel %d,%d)", point, px, py)
	}

	// the opposite corner is far from the diagonal line and must stay empty
	emptyX := int(math.Round(float64(r.pad+2) * scale))
	emptyY := int(math.Round(float64(r.pad+2) * scale))
	if rasterAlphaNear(img, emptyX, emptyY, 1) {
		t.Errorf("line raster has unexpected pixels at %d,%d", emptyX, emptyY)
	}
}

func TestScatterRasterAlignment(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatterChart(WithPointRadius(4))
	chart.SetSeries(Series{Samples: []Sample{{X: 0, Y: 0}, {X: 5, Y: 5}, {X: 10, Y: 10}}})
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(400, 300))
	r := renderer.(*cartesianRenderer)

	scale := float64(scaling(r.image))
	w := int(math.Round(float64(r.image.Size().Width) * scale))
	h := int(math.Round(float64(r.image.Size().Height) * scale))
	img := r.raster(w, h)

	point, ok := chart.DataPosition(0, 1)
	if !ok {
		t.Fatal("DataPosition failed on the scatter point")
	}
	px := int(math.Round(float64((point.X - r.image.Position().X)) * scale))
	py := int(math.Round(float64((point.Y - r.image.Position().Y)) * scale))
	if !rasterAlphaNear(img, px, py, 1) {
		t.Errorf("scatter raster is transparent at the sample position %v (pixel %d,%d)", point, px, py)
	}

	emptyX := int(math.Round(float64(r.pad+2) * scale))
	emptyY := int(math.Round(float64(r.pad+2) * scale))
	if rasterAlphaNear(img, emptyX, emptyY, 1) {
		t.Errorf("scatter raster has unexpected pixels at %d,%d", emptyX, emptyY)
	}
}

func TestRasterClearsBetweenSeries(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	red := color.NRGBA{R: 0xff, A: 0xff}
	blue := color.NRGBA{B: 0xff, A: 0xff}
	chart := NewLineChart()
	chart.SetSeries(
		Series{Name: "Top", Color: red, Samples: []Sample{{X: 0, Y: 10}, {X: 10, Y: 10}}},
		Series{Name: "Bottom", Color: blue, Samples: []Sample{{X: 0, Y: 0}, {X: 10, Y: 0}}},
	)
	renderer := chart.CreateRenderer()
	renderer.Layout(fyne.NewSize(400, 300))
	r := renderer.(*cartesianRenderer)

	scale := float64(scaling(r.image))
	w := int(math.Round(float64(r.image.Size().Width) * scale))
	h := int(math.Round(float64(r.image.Size().Height) * scale))
	img := r.raster(w, h)

	sampleColor := func(series int) color.RGBA {
		point, ok := chart.DataPosition(series, 0)
		if !ok {
			t.Fatalf("DataPosition failed for series %d", series)
		}
		px := int(math.Round(float64(point.X-r.image.Position().X) * scale))
		py := int(math.Round(float64(point.Y-r.image.Position().Y) * scale))
		c := color.RGBAModel.Convert(img.At(px, py)).(color.RGBA)
		if c.A < 0xf0 {
			t.Fatalf("pixel at series %d point %v (%d,%d) has alpha %d", series, point, px, py, c.A)
		}
		return c
	}

	if got := sampleColor(0); got.R < 0xc0 || got.B > 0x40 {
		t.Errorf("first line color = %+v, want red", got)
	}
	if got := sampleColor(1); got.B < 0xc0 || got.R > 0x40 {
		t.Errorf("second line color = %+v, want blue", got)
	}
}
