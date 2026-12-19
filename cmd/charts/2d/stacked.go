package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

func stackedSection() fyne.CanvasObject {
	categories := []string{"Q1\n2025", "Q2\n2025", "Q3\n2025", "Q4\n2025"}
	cloud := barSamples(4.2, 5.1, 5.8, 6.5)
	devices := barSamples(2.8, 2.4, 3.1, 3.8)
	services := barSamples(1.5, 2.2, 2.9, 3.4)

	chart := charts.NewBarChart(
		charts.WithStacked(true),
		charts.WithCategories(categories...),
		charts.WithLegendPosition(charts.LegendRight),
		charts.WithTooltip(),
	)
	chart.SetSeries(
		charts.Series{Name: "Cloud", Samples: cloud},
		charts.Series{Name: "Devices", Samples: devices},
		charts.Series{Name: "Services", Samples: services},
	)

	peak := 0
	peakTotal := 0.0
	for i := range cloud {
		total := cloud[i].Y + devices[i].Y + services[i].Y
		if total > peakTotal {
			peak, peakTotal = i, total
		}
	}
	annotation := newPointAnnotation(chart, 2, peak, "Peak: "+categories[peak])

	stacked := widget.NewCheck("Stacked", func(checked bool) {
		chart.SetStacked(checked)
		annotation.Refresh()
	})
	stacked.SetChecked(true)
	legendPosition := widget.NewSelect([]string{"Auto", "Right", "Left"}, func(value string) {
		switch value {
		case "Right":
			chart.SetLegendPosition(charts.LegendRight)
		case "Left":
			chart.SetLegendPosition(charts.LegendLeft)
		default:
			chart.SetLegendPosition(charts.LegendAuto)
		}
		annotation.Refresh()
	})
	legendPosition.SetSelected("Right")
	controls := container.NewVBox(
		chartOptionsControlsFor([]*charts.Chart{chart}, true, annotation.Refresh),
		container.NewHBox(stacked, widget.NewLabel("Legend side"), legendPosition),
	)

	desc := "Three series stacked vertically, with multi-line category labels. " +
		"Uncheck Stacked to compare the grouped bars. The label above the highest " +
		"segment is a custom Fyne overlay positioned with Chart.DataPosition. " +
		"The legend can be placed on the right or the left of the plot."
	return sectionView("Stacked bars", desc, controls, container.NewStack(chart, annotation))
}
