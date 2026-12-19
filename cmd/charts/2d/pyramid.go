package main

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/x/fyne/widget/charts"
)

func pyramidSection() fyne.CanvasObject {
	// Oldest group at the top, youngest at the bottom.
	ages := []string{"80+", "70-79", "60-69", "50-59", "40-49", "30-39", "20-29", "10-19", "0-9"}
	men := []float64{0.9, 1.6, 2.7, 3.6, 4.1, 4.6, 4.4, 3.8, 3.2}
	women := []float64{1.1, 1.8, 2.9, 3.7, 4.2, 4.5, 4.2, 3.6, 3.0}

	maleSamples := make([]charts.Sample, len(ages))
	femaleSamples := make([]charts.Sample, len(ages))
	for i := range ages {
		maleSamples[i] = charts.Sample{X: float64(i), Y: -men[i]}
		femaleSamples[i] = charts.Sample{X: float64(i), Y: women[i]}
	}

	names := []string{"Men", "Women"}
	chart := charts.NewBarChart(
		charts.WithHorizontal(true),
		charts.WithStacked(true),
		charts.WithCategories(ages...),
		charts.WithLegendPosition(charts.LegendRight),
		charts.WithYRange(-5, 5),
		charts.WithYFormat(func(value float64) string {
			return fmt.Sprintf("%.0f%%", math.Abs(value))
		}),
		charts.WithTooltipFormatter(func(info charts.HoverInfo) string {
			value := fmt.Sprintf("%.1f%%", math.Abs(info.Value))
			if info.Series >= 0 && info.Series < len(names) {
				return names[info.Series] + ": " + value
			}
			return value
		}),
	)
	chart.SetSeries(
		charts.Series{Name: "Men", Samples: maleSamples},
		charts.Series{Name: "Women", Samples: femaleSamples},
	)

	controls := container.NewVBox(chartOptionsControls(chart))
	desc := "A horizontal diverging pyramid: the categories are on the vertical axis, " +
		"the values on the horizontal axis with a fixed -5% to 5% range and a " +
		"percentage format. Negative values stack to the left, positive to the right."
	return sectionView("Pyramid", desc, controls, chart)
}
