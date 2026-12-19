package main

import (
	"math"
	"math/rand"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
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
	return chartOptionsControlsFor(list, true)
}

// chartOptionsControlsWithoutLegend returns the chart controls without the
// legend toggle, for a histogram that has no named series and so no legend entries.
func chartOptionsControlsWithoutLegend(list ...*charts.Chart) fyne.CanvasObject {
	return chartOptionsControlsFor(list, false)
}

func chartOptionsControlsFor(list []*charts.Chart, showLegend bool, onChange ...func()) fyne.CanvasObject {
	changed := func() {
		for _, update := range onChange {
			if update != nil {
				update()
			}
		}
	}

	grid := widget.NewCheck("Grid", func(checked bool) {
		for _, chart := range list {
			chart.SetGrid(checked)
		}
		changed()
	})
	grid.SetChecked(true)

	labels := widget.NewCheck("Labels", func(checked bool) {
		for _, chart := range list {
			chart.SetLabels(checked)
		}
		changed()
	})
	labels.SetChecked(true)

	tooltip := widget.NewCheck("Tooltip", func(checked bool) {
		for _, chart := range list {
			chart.SetTooltip(checked)
		}
		changed()
	})
	tooltip.SetChecked(true)

	box := container.NewHBox(grid, labels)
	if showLegend {
		legend := widget.NewCheck("Legend", func(checked bool) {
			for _, chart := range list {
				chart.SetLegend(checked)
			}
			changed()
		})
		legend.SetChecked(true)
		box.Add(legend)
	}
	box.Add(tooltip)
	return box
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

// monthEdges returns the day edges of the twelve months.
func monthEdges() []float64 {
	edges := make([]float64, 13)
	for i := range edges {
		edges[i] = float64(i) * 30
	}
	return edges
}

// monthCounts counts the values in the twelve months.
func monthCounts(values []float64) []float64 {
	counts := make([]float64, 12)
	for _, value := range values {
		index := int(value / 30)
		if index < 0 {
			index = 0
		}
		if index >= len(counts) {
			index = len(counts) - 1
		}
		counts[index]++
	}
	return counts
}

// meanStd returns the mean and the standard deviation of the values.
func meanStd(values []float64) (mean, std float64) {
	if len(values) == 0 {
		return 0, 0
	}
	for _, value := range values {
		mean += value
	}
	mean /= float64(len(values))
	for _, value := range values {
		std += (value - mean) * (value - mean)
	}
	std = math.Sqrt(std / float64(len(values)))
	return mean, std
}

// gaussianSamples returns a gaussian curve of the given peak, sampled between
// from and to.
func gaussianSamples(mean, std, peak, from, to float64, count int) []charts.Sample {
	samples := make([]charts.Sample, count)
	for i := range samples {
		x := from + (to-from)*float64(i)/float64(count-1)
		z := (x - mean) / std
		samples[i] = charts.Sample{X: x, Y: peak * math.Exp(-z*z/2)}
	}
	return samples
}

// maxValue returns the maximum of the values.
func maxValue(values []float64) float64 {
	max := 0.0
	for _, value := range values {
		if value > max {
			max = value
		}
	}
	return max
}
