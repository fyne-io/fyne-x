package main

import (
	"fmt"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

const transitionDuration = 550 * time.Millisecond

var transitionYears = []string{"2024", "2025", "2026"}

var transitionValues = [][]float64{
	{128, 112, 96, 82, 74, 68, 71, 79, 92, 108, 124, 136},    // winter peaks
	{82, 78, 85, 99, 118, 142, 158, 151, 128, 104, 91, 84},   // summer peaks
	{70, 84, 119, 156, 149, 112, 95, 88, 102, 124, 138, 164}, // spring and December peaks
}

func transitionSection() fyne.CanvasObject {
	edges := make([]float64, len(months)+1)
	maxValue := 0.0
	for i := range edges {
		edges[i] = float64(i)
	}
	for _, values := range transitionValues {
		for _, value := range values {
			if value > maxValue {
				maxValue = value
			}
		}
	}

	chart := charts.NewHistogramChart(
		charts.WithCategories(months...),
		charts.WithCornerRadius(3),
		charts.WithYRange(0, maxValue*1.08),
		charts.WithTooltipFormatter(func(info charts.HoverInfo) string {
			value := fmt.Sprintf("%.0f", info.Value)
			if info.Index >= 0 && info.Index < len(months) {
				return months[info.Index] + ": " + value
			}
			return value
		}),
	)

	current := append([]float64(nil), transitionValues[1]...)
	chart.SetBins(edges, current)

	var generation atomic.Int64
	years := widget.NewRadioGroup(transitionYears, nil)
	years.Horizontal = true
	years.SetSelected(transitionYears[1])

	animateTo := func(target []float64) {
		from := append([]float64(nil), current...)
		to := append([]float64(nil), target...)
		gen := generation.Add(1)
		go func() {
			started := time.Now()
			frame := make([]float64, len(from))
			for {
				if generation.Load() != gen {
					return
				}
				progress := float64(time.Since(started)) / float64(transitionDuration)
				interpolateValues(from, to, frame, progress)
				fyne.DoAndWait(func() {
					if generation.Load() != gen {
						return
					}
					copy(current, frame)
					chart.SetBins(edges, current)
				})
				if progress >= 1 || generation.Load() != gen {
					return
				}
				time.Sleep(15 * time.Millisecond)
			}
		}()
	}
	years.OnChanged = func(value string) {
		for i, year := range transitionYears {
			if year == value {
				animateTo(transitionValues[i])
				return
			}
		}
	}

	controls := container.NewVBox(
		chartOptionsControlsWithoutLegend(chart),
		container.NewHBox(widget.NewLabel("Year"), years),
	)
	desc := "Monthly activity for three simulated years. Select a year to animate " +
		"the histogram bars from their current values to that year's values. " +
		"Selecting another year during the transition starts from the current " +
		"interpolated bars."
	return sectionView("Animated data", desc, controls, chart)
}

// interpolateValues eases the values from from to target into out. The
// progress is clamped to 0..1.
func interpolateValues(from, target, out []float64, progress float64) {
	if progress < 0 {
		progress = 0
	}
	if progress > 1 {
		progress = 1
	}
	eased := progress * progress * (3 - 2*progress)
	for i := range out {
		out[i] = from[i] + (target[i]-from[i])*eased
	}
}
