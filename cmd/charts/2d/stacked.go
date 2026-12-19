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
	controls := container.NewVBox(
		chartOptionsControlsFor([]*charts.Chart{chart}, true, annotation.Refresh),
		stacked,
	)

	desc := "Three series stacked vertically, with multi-line category labels. " +
		"Uncheck Stacked to compare the grouped bars. The label above the highest " +
		"segment is a custom Fyne overlay positioned with Chart.DataPosition."
	return sectionView("Stacked bars", desc, controls, container.NewStack(chart, annotation))
}
