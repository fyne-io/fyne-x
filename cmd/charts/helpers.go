package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
	"math"
	"math/rand"
)

func sectionView(title, description string, controls, body fyne.CanvasObject) fyne.CanvasObject {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	desc := widget.NewLabel(description)
	desc.Wrapping = fyne.TextWrapWord

	top := container.NewVBox(head, desc, widget.NewSeparator())
	if controls != nil {
		top.Add(controls)
		top.Add(widget.NewSeparator())
	}
	return container.NewBorder(container.NewPadded(top), nil, nil, nil, body)
}

func chartOptionsControls(list ...*charts.Chart) fyne.CanvasObject {
	grid := widget.NewCheck("Grid", func(checked bool) {
		for _, chart := range list {
			chart.SetGrid(checked)
		}
	})
	grid.SetChecked(true)

	labels := widget.NewCheck("Labels", func(checked bool) {
		for _, chart := range list {
			chart.SetLabels(checked)
		}
	})
	labels.SetChecked(true)

	legend := widget.NewCheck("Legend", func(checked bool) {
		for _, chart := range list {
			chart.SetLegend(checked)
		}
	})
	legend.SetChecked(true)

	tooltip := widget.NewCheck("Tooltip", func(checked bool) {
		for _, chart := range list {
			chart.SetTooltip(checked)
		}
	})
	tooltip.SetChecked(true)

	return container.NewHBox(grid, labels, legend, tooltip)
}

func labeled(title string, chart *charts.Chart) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewBorder(label, nil, nil, nil, chart)
}

func samples(count int, freq, phase float64) []charts.Sample {
	out := make([]charts.Sample, count)
	for i := range out {
		out[i] = charts.Sample{X: float64(i), Y: sampleValue(float64(i)*freq + phase)}
	}
	return out
}

func sampleValue(phase float64) float64 {
	return math.Sin(phase)*10 + math.Sin(phase*2.3)*2
}

func barSamples(values ...float64) []charts.Sample {
	out := make([]charts.Sample, len(values))
	for i, value := range values {
		out[i] = charts.Sample{X: float64(i), Y: value}
	}
	return out
}

func cluster(count int, centerX, spreadX, centerY, spreadY float64) []charts.Sample {
	samples := make([]charts.Sample, count)
	for i := range samples {
		x := centerX + rand.NormFloat64()*spreadX
		y := centerY + rand.NormFloat64()*spreadY + (x-centerX)*spreadY/2
		samples[i] = charts.Sample{X: x, Y: y}
	}
	return samples
}

func eventsPerYear(count int, peakMonth float64) []float64 {
	days := make([]float64, count)
	for i := range days {
		month := rand.NormFloat64()*2.2 + peakMonth
		month = math.Mod(month+12, 12)
		day := month*30 + rand.Float64()*30
		if day >= 360 {
			day = 359.9
		}
		days[i] = day
	}
	return days
}

var months = []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
	"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}
