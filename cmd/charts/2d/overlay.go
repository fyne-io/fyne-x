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
		Mark:    charts.MarkLine,
		Dashed:  true,
		Samples: []charts.Sample{{X: mean, Y: 0}, {X: mean, Y: peak}},
	}
	fitSeries := charts.Series{
		Name:    "Fit",
		Mark:    charts.MarkLine,
		Samples: gaussianSamples(mean, std, peak, 0, 360, 60),
	}

	chart := charts.NewHistogramChart(
		charts.WithCategories(months...),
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
		series := []charts.Series{}
		if meanCheck.Checked {
			series = append(series, meanSeries)
		}
		if fitCheck.Checked {
			series = append(series, fitSeries)
		}
		chart.SetSeries(series...)
		annotation.Refresh()
	}
	meanCheck.OnChanged = func(bool) { apply() }
	fitCheck.OnChanged = func(bool) { apply() }
	apply()

	desc := "The same data as the histogram, with two line series drawn on the same " +
		"axes. The vertical line is the mean, the curve is a gaussian fit. Toggle " +
		"them to see each series on its own. The arrow marking the peak is a custom " +
		"Fyne overlay positioned with Chart.DataPosition."
	controls := container.NewVBox(
		chartOptionsControlsFor([]*charts.Chart{chart}, true, annotation.Refresh),
		container.NewHBox(meanCheck, fitCheck),
	)
	return sectionView("Mixed marks", desc, controls, container.NewStack(chart, annotation))
}
