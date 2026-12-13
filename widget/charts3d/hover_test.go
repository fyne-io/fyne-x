package charts3d

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestScatterHover(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewScatter()
	chart.SetSeries(Series{
		Name:    "Points",
		Samples: []Point3{{X: 0, Y: 0, Z: 0}, {X: 1, Y: 1, Z: 1}},
	})

	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	var hovered HoverInfo
	chart.SetHover(func(info HoverInfo) { hovered = info })

	size := chart.Size()
	x, y, _ := chart.project(Point3{X: 1, Y: 1, Z: 1}, float64(size.Width), float64(size.Height))
	test.MoveMouse(win.Canvas(), fyne.NewPos(float32(x), float32(y)))

	if hovered.Index != 1 {
		t.Errorf("hovered point = %+v, want index 1", hovered)
	}
}

func TestSurfaceHover(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := NewSurface(WithEquation(func(x, y float64) float64 { return x + y }))
	win := test.NewWindow(chart)
	win.Resize(fyne.NewSize(600, 400))
	win.Show()
	defer win.Close()

	// the cell buffer is filled when the surface is drawn
	_ = win.Canvas().Capture()

	size := chart.Size()
	info, ok := chart.renderer.hoverAt(fyne.NewPos(size.Width/2, size.Height/2))
	if !ok {
		t.Fatal("hoverAt returned nothing in the middle of the surface")
	}
	if info.X != 0 || info.Y != 0 || info.Z != 0 {
		t.Errorf("hoverAt = %+v, want the center of the surface", info)
	}
}
