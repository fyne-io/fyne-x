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
	if !renderer.bg.Visible() || !renderer.text.Visible() || !renderer.dot.Visible() || !renderer.shaft.Visible() {
		t.Fatal("annotation objects are hidden after layout")
	}
	want := point.AddXY(-5, -5)
	if renderer.dot.Position() != want {
		t.Errorf("annotation dot position = %v, want %v", renderer.dot.Position(), want)
	}
}

func TestPointAnnotationAvoidsBars(t *testing.T) {
	a := test.NewApp()
	defer a.Quit()

	for _, stacked := range []bool{false, true} {
		chart := charts.NewBarChart(
			charts.WithCategories("Q1", "Q2", "Q3", "Q4"),
			charts.WithLegendPosition(charts.LegendRight),
			charts.WithStacked(stacked),
		)
		chart.SetSeries(
			charts.Series{Name: "Cloud", Samples: []charts.Sample{{X: 0, Y: 4.2}, {X: 1, Y: 5.1}, {X: 2, Y: 5.8}, {X: 3, Y: 6.5}}},
			charts.Series{Name: "Devices", Samples: []charts.Sample{{X: 0, Y: 2.8}, {X: 1, Y: 2.4}, {X: 2, Y: 3.1}, {X: 3, Y: 3.8}}},
			charts.Series{Name: "Services", Samples: []charts.Sample{{X: 0, Y: 1.5}, {X: 1, Y: 2.2}, {X: 2, Y: 2.9}, {X: 3, Y: 3.4}}},
		)
		annotation := newPointAnnotation(chart, 2, 3, "Peak: Q4 2025")
		box := container.NewStack(chart, annotation)
		box.Resize(fyne.NewSize(960, 600))

		renderer := test.WidgetRenderer(annotation).(*pointAnnotationRenderer)
		if !renderer.bg.Visible() || !renderer.text.Visible() {
			t.Fatalf("stacked=%v: annotation label is hidden", stacked)
		}
		labelPos, labelSize := renderer.bg.Position(), renderer.bg.Size()
		if labelPos.X < 0 || labelPos.Y < 0 ||
			labelPos.X+labelSize.Width > 960 || labelPos.Y+labelSize.Height > 600 {
			t.Errorf("stacked=%v: annotation label at %v size %v is outside the chart",
				stacked, labelPos, labelSize)
		}

		if stacked && renderer.shaft.Position1.Y == renderer.shaft.Position2.Y {
			t.Error("stacked annotation arrow is horizontal along the top of the bar")
		}

		series := chart.Series()
		for seriesIndex := range series {
			for index := range series[seriesIndex].Samples {
				barPos, barSize, ok := chart.DataRect(seriesIndex, index)
				if !ok {
					continue
				}
				if labelPos.X < barPos.X+barSize.Width && labelPos.Y < barPos.Y+barSize.Height &&
					labelPos.X+labelSize.Width > barPos.X && labelPos.Y+labelSize.Height > barPos.Y {
					t.Errorf("stacked=%v: annotation label at %v size %v covers bar %d/%d at %v size %v",
						stacked, labelPos, labelSize, seriesIndex, index, barPos, barSize)
				}
			}
		}
	}
}
