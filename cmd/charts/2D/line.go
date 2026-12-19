package demo2d

import (
	"fmt"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

// LineSection shows the line chart demo.
func LineSection() fyne.CanvasObject {
	chart := charts.NewLineChart(charts.WithLineWidth(2), charts.WithFill(true), charts.WithTooltip())

	series := [2][]charts.Sample{}
	phase := 0.0
	reset := func(count int) {
		series[0] = samples(count, 0.05, 0)
		series[1] = samples(count, 0.05, 1.2)
		phase = float64(count) * 0.05
		chart.SetSeries(
			charts.Series{Name: "CPU", Samples: series[0]},
			charts.Series{Name: "Memory", Samples: series[1]},
		)
	}
	reset(100)

	width := widget.NewSlider(0.5, 6)
	width.SetValue(2)
	width.OnChanged = func(value float64) {
		chart.SetLineWidth(float32(value))
	}

	fill := widget.NewCheck("Fill", func(checked bool) {
		chart.SetFill(checked)
	})
	fill.SetChecked(true)

	points := widget.NewSelect([]string{"100", "500", "2000", "10000"}, func(value string) {
		count := 100
		fmt.Sscanf(value, "%d", &count)
		reset(count)
	})
	points.SetSelected("100")

	var liveFlag atomic.Bool
	live := widget.NewCheck("Live", func(checked bool) { liveFlag.Store(checked) })

	go func() {
		for range time.Tick(time.Millisecond * 500) {
			if !liveFlag.Load() {
				continue
			}
			fyne.Do(func() {
				phase += 0.05
				for i := range series {
					shifted := series[i]
					copy(shifted, shifted[1:])
					// the X values must stay 0..n-1, otherwise the chart zooms
					// on the remaining range and the line looks stretched
					for index := range shifted {
						shifted[index].X = float64(index)
					}
					shifted[len(shifted)-1].Y = sampleValue(phase + float64(i)*1.2)
					series[i] = shifted
				}
				chart.SetSeries(
					charts.Series{Name: "CPU", Samples: series[0]},
					charts.Series{Name: "Memory", Samples: series[1]},
				)
			})
		}
	}()

	controls := container.NewVBox(
		chartOptionsControls(chart),
		container.NewBorder(nil, nil,
			widget.NewLabel("Width"),
			container.NewHBox(fill, widget.NewLabel("Samples"), points, live),
			width,
		),
	)

	desc := "Two data series with a legend. The line width, the fill and the number " +
		"of samples can be changed, and the data can scroll with the Live option."
	return sectionView("Line chart", desc, controls, chart)
}
