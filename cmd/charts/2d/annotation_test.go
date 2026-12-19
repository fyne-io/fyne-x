package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/x/fyne/widget/charts"
)

func TestPointAnnotationLayout(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	chart := charts.NewHistogramChart()
	chart.SetBins([]float64{0, 1, 2}, []float64{2, 5})
	annotation := newPointAnnotation(chart, 0, 1, "Peak")
	box := container.NewStack(chart, annotation)
	box.Resize(fyne.NewSize(400, 300))

	renderer := test.WidgetRenderer(annotation).(*pointAnnotationRenderer)
	point, ok := chart.DataPosition(0, 1)
	if !ok {
		t.Fatal("chart did not report the annotated point position")
	}
	if !renderer.text.Visible() || !renderer.dot.Visible() || !renderer.shaft.Visible() {
		t.Fatal("annotation objects are hidden after layout")
	}
	want := point.AddXY(-3, -3)
	if renderer.dot.Position() != want {
		t.Errorf("annotation dot position = %v, want %v", renderer.dot.Position(), want)
	}
}
