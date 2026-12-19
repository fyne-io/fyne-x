package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

func pieSection() fyne.CanvasObject {
	chart := charts.NewPieChart(charts.WithTooltip(), charts.WithSliceLabels(true))
	chart.SetSlices(
		charts.Slice{Name: "Chrome", Value: 34},
		charts.Slice{Name: "Safari", Value: 18},
		charts.Slice{Name: "Firefox", Value: 9},
		charts.Slice{Name: "Edge", Value: 5},
		charts.Slice{Name: "Other", Value: 34},
	)

	palette := widget.NewSelect([]string{"Theme", "Random", "Categorical"}, func(value string) {
		switch value {
		case "Random":
			chart.SetScheme(charts.RandomScheme())
		case "Categorical":
			chart.SetScheme(charts.Scheme{
				color.NRGBA{R: 0x35, G: 0x84, B: 0xe4, A: 0xff},
				color.NRGBA{R: 0x2e, G: 0xc2, B: 0x7e, A: 0xff},
				color.NRGBA{R: 0xe5, G: 0xa5, B: 0x0a, A: 0xff},
				color.NRGBA{R: 0xe0, G: 0x1b, B: 0x24, A: 0xff},
			})
		default:
			chart.SetScheme(nil)
		}
	})
	palette.SetSelected("Theme")

	labels := widget.NewCheck("Labels", func(checked bool) {
		chart.SetSliceLabels(checked)
	})
	labels.SetChecked(true)

	legend := widget.NewCheck("Legend", func(checked bool) {
		chart.SetLegend(checked)
	})
	legend.SetChecked(true)

	controls := container.NewHBox(widget.NewLabel("Colors"), palette, labels, legend)
	desc := "Five slices with their names in the legend. The colors come from the " +
		"theme by default, the scheme can be changed."
	return sectionView("Pie chart", desc, controls, chart)
}
