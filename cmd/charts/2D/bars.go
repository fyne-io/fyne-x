package demo2d

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

// BarsSection shows the bar chart demo.
func BarsSection() fyne.CanvasObject {
	chart := charts.NewBarChart(charts.WithLineWidth(2), charts.WithTooltip())
	chart.SetSeries(
		charts.Series{Name: "2025", Samples: barSamples(4, -6, 7, 8, 2, -1, 6)},
		charts.Series{Name: "2026", Samples: barSamples(6, -3, 2, 3, 4, -2, 3)},
	)

	gap := widget.NewSlider(0.5, 6)
	gap.SetValue(2)
	gap.OnChanged = func(value float64) {
		chart.SetLineWidth(float32(value))
	}

	controls := container.NewVBox(
		chartOptionsControls(chart),
		container.NewBorder(nil, nil, widget.NewLabel("Gap"), nil, gap),
	)
	desc := "Two series with positive and negative values, and a legend. The bars " +
		"are grouped and rounded, the X of each sample is the category."
	return sectionView("Bar chart", desc, controls, chart)
}
