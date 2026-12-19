package demo2d

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

// ScatterSection shows the scatter chart demo.
func ScatterSection() fyne.CanvasObject {
	chart := charts.NewScatterChart(charts.WithPointRadius(4), charts.WithTooltip())
	chart.SetSeries(
		charts.Series{Name: "Adelie", Samples: cluster(120, 181, 3.5, 3700, 280)},
		charts.Series{Name: "Chinstrap", Samples: cluster(60, 196, 2.2, 3750, 240)},
		charts.Series{Name: "Gentoo", Samples: cluster(90, 217, 4.5, 5050, 420)},
	)

	radius := widget.NewSlider(1, 8)
	radius.SetValue(4)
	radius.OnChanged = func(value float64) {
		chart.SetPointRadius(float32(value))
	}

	controls := container.NewVBox(
		chartOptionsControls(chart),
		container.NewBorder(nil, nil, widget.NewLabel("Radius"), nil, radius),
	)
	desc := "Three groups of points, one color per group, like the penguins data " +
		"set. Both axes are values, the legend lists every group."
	return sectionView("Scatter chart", desc, controls, chart)
}
