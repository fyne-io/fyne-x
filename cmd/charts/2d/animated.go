package main

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

const eqBands = 31

func animatedSection() fyne.CanvasObject {
	categories := make([]string, eqBands)
	for index, label := range []string{"20", "40", "80", "160", "320", "640", "1.3k", "2.5k", "5k", "10k", "20k"} {
		categories[index*3] = label
	}
	edges := make([]float64, eqBands+1)
	for i := range edges {
		edges[i] = float64(i)
	}

	chart := charts.NewHistogramChart(
		charts.WithCategories(categories...),
		charts.WithCornerRadius(2),
		charts.WithYRange(0, 100),
		charts.WithYFormat(func(value float64) string {
			return fmt.Sprintf("%.0f%%", value)
		}),
		charts.WithTooltipFormatter(func(info charts.HoverInfo) string {
			value := fmt.Sprintf("%.0f%%", info.Value)
			if info.Index >= 0 && info.Index < eqBands {
				return formatBandFrequency(eqFrequency(info.Index)) + ": " + value
			}
			return value
		}),
	)

	levels := make([]float64, eqBands)
	eqLevels(levels, 0, 1)
	chart.SetBins(edges, levels)

	var running atomic.Bool
	running.Store(true)
	var targetFPS atomic.Int32
	targetFPS.Store(30)

	rateLabel := widget.NewLabel(fmt.Sprintf("%d bands · 30 fps", eqBands))
	play := widget.NewCheck("Play", func(checked bool) {
		running.Store(checked)
		if checked {
			rateLabel.SetText(fmt.Sprintf("%d bands · %d fps", eqBands, targetFPS.Load()))
		} else {
			rateLabel.SetText(fmt.Sprintf("%d bands · paused", eqBands))
		}
	})
	play.SetChecked(true)

	speed := widget.NewSelect([]string{"15 fps", "30 fps", "60 fps"}, func(value string) {
		var fps int32
		fmt.Sscanf(value, "%d", &fps)
		if fps > 0 {
			targetFPS.Store(fps)
		}
	})
	speed.SetSelected("30 fps")

	go func() {
		start := time.Now()
		last := start
		status := start
		frames := 0
		resetRate := true
		for {
			if !running.Load() {
				time.Sleep(20 * time.Millisecond)
				last = time.Now()
				resetRate = true
				continue
			}
			if resetRate {
				status = time.Now()
				frames = 0
				resetRate = false
			}

			frameStart := time.Now()
			dt := frameStart.Sub(last).Seconds()
			last = frameStart
			if dt > 0.1 {
				dt = 0.1
			}
			t := frameStart.Sub(start).Seconds()

			updated := false
			fyne.DoAndWait(func() {
				if !running.Load() {
					return
				}
				app := fyne.CurrentApp()
				if app == nil || app.Driver() == nil || app.Driver().CanvasForObject(chart) == nil {
					return
				}
				eqLevels(levels, t, dt)
				chart.SetBins(edges, levels)
				updated = true

				frames++
				if elapsed := time.Since(status); elapsed >= time.Second {
					fps := float64(frames) / elapsed.Seconds()
					rateLabel.SetText(fmt.Sprintf("%d bands · %.0f fps", eqBands, fps))
					frames = 0
					status = time.Now()
				}
			})
			if !updated {
				last = time.Now()
				resetRate = true
				time.Sleep(100 * time.Millisecond)
				continue
			}

			interval := time.Second / time.Duration(targetFPS.Load())
			if wait := interval - time.Since(frameStart); wait > 0 {
				time.Sleep(wait)
			}
		}
	}()

	controls := container.NewVBox(
		chartOptionsControlsWithoutLegend(chart),
		container.NewHBox(play, widget.NewLabel("Speed"), speed, rateLabel),
	)
	desc := "A simulated real-time audio spectrum analyzer: 31 log-spaced bands " +
		"from 20 Hz to 20 kHz, updated many times per second. Pause the animation " +
		"or change the target frame rate to see how fast the histogram refreshes."
	return sectionView("Animated", desc, controls, chart)
}

// eqFrequency returns the centre frequency of a simulated equalizer band.
func eqFrequency(index int) float64 {
	return 20 * math.Pow(1000, float64(index)/float64(eqBands-1))
}

func formatBandFrequency(hz float64) string {
	if hz >= 1000 {
		if hz >= 10000 {
			return fmt.Sprintf("%.0f kHz", hz/1000)
		}
		return fmt.Sprintf("%.1f kHz", hz/1000)
	}
	return fmt.Sprintf("%.0f Hz", hz)
}

// eqLevels advances the simulated spectrum by dt seconds at time t. The
// envelope combines bass, mid presence and treble, moving formant peaks, a
// regular kick and snare, and per-band shimmer, with fast attack and slower
// decay like an audio analyzer.
func eqLevels(levels []float64, t, dt float64) {
	attack := 1 - math.Exp(-dt/0.022)
	decay := 1 - math.Exp(-dt/0.11)
	kick := math.Exp(-math.Mod(t, 0.5) * 11)
	if int(math.Floor(t/0.5))%2 == 1 {
		kick *= 0.65
	}
	snare := math.Exp(-math.Mod(t+0.25, 0.5) * 18)
	peakA := 0.32 + 0.12*math.Sin(t*0.73) + 0.05*math.Sin(t*1.9)
	peakB := 0.68 + 0.10*math.Sin(t*1.13+1.4)

	for i := range levels {
		u := float64(i) / float64(len(levels)-1)
		base := 0.56*math.Exp(-u*2.6) +
			0.20*math.Exp(-math.Pow((u-0.45)/0.20, 2)) +
			0.14*math.Exp(-u*5.8) +
			0.16*math.Exp(-(1-u)*2.2)
		formants := 0.32*math.Exp(-math.Pow((u-peakA)/0.075, 2)) +
			0.26*math.Exp(-math.Pow((u-peakB)/0.065, 2))
		low := kick * 0.38 * math.Exp(-u*7.5)
		high := snare * 0.22 * math.Pow(u, 1.6) * math.Exp(-(1-u)*3.5)
		phase := float64(i) * 1.71
		shimmer := 0.04*math.Sin(t*(4.5+float64(i%5)*0.8)+phase) +
			0.03*math.Sin(t*(8.7+float64(i%3)*1.1)-phase*0.7)

		target := (base + formants + low + high + shimmer) * 100
		target = math.Min(96, math.Max(4, target))

		current := levels[i]
		factor := decay
		if target > current {
			factor = attack
		}
		levels[i] = current + (target-current)*factor
	}
}
