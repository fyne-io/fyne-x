package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/x/fyne/widget/charts"
)

func histogramSection() fyne.CanvasObject {
	// events spread over a year, binned per month
	first := charts.NewHistogramChart(
		charts.WithBins(12),
		charts.WithCategories(months...),
		charts.WithTooltip(),
	)
	first.SetValues(eventsPerYear(4000, 7))

	second := charts.NewHistogramChart(
		charts.WithBins(12),
		charts.WithCategories(months...),
		charts.WithTooltip(),
	)
	second.SetValues(eventsPerYear(4000, 1))

	controls := container.NewVBox(chartOptionsControlsWithoutLegend(first, second))
	desc := "The data is spread over a year: the histogram computes the bins and " +
		"draws contiguous bars. Group A peaks in summer, group B in winter."
	return sectionView("Histogram", desc, controls, container.NewVSplit(
		labeled("Group A", first),
		labeled("Group B", second),
	))
}
