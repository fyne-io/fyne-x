package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

func overlaySection() fyne.CanvasObject {
	values := eventsPerYear(4000, 7)
	counts := monthCounts(values)
	mean, std := meanStd(values)
	peak := maxValue(counts)

	meanSeries := charts.Series{
		Name:    "Mean",
		Dashed:  true,
		Samples: []charts.Sample{{X: mean, Y: 0}, {X: mean, Y: peak}},
	}
	fitSeries := charts.Series{
		Name:    "Fit",
		Samples: gaussianSamples(mean, std, peak, 0, 360, 60),
	}

	chart := charts.NewHistogramChart(
		charts.WithXLabels(months...),
		charts.WithTooltip(),
	)
	chart.SetBins(monthEdges(), counts)

	peakIndex := 0
	for i, count := range counts {
		if count > counts[peakIndex] {
			peakIndex = i
		}
	}
	annotation := newPointAnnotation(chart, 0, peakIndex, "Peak: "+months[peakIndex])

	meanCheck := widget.NewCheck("Mean line", nil)
	fitCheck := widget.NewCheck("Gaussian fit", nil)
	meanCheck.SetChecked(true)
	fitCheck.SetChecked(true)

	apply := func() {
		overlays := []charts.Series{}
		if meanCheck.Checked {
			overlays = append(overlays, meanSeries)
		}
		if fitCheck.Checked {
			overlays = append(overlays, fitSeries)
		}
		chart.SetOverlay(overlays...)
		annotation.Refresh()
	}
	meanCheck.OnChanged = func(bool) { apply() }
	fitCheck.OnChanged = func(bool) { apply() }
	apply()

	desc := "The same data as the histogram, with two overlays on the same axes. " +
		"The vertical line is the mean, the curve is a gaussian fit. Toggle them to " +
		"see each overlay on its own. The arrow marking the peak is a custom Fyne " +
		"overlay positioned with Chart.DataPosition."
	controls := container.NewVBox(
		chartOptionsControlsFor([]*charts.Chart{chart}, true, annotation.Refresh),
		container.NewHBox(meanCheck, fitCheck),
	)
	return sectionView("Overlays", desc, controls, container.NewStack(chart, annotation))
}
