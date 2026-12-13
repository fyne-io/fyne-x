package main

import (
	"image/color"
	"math"
	"math/rand"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts3d"
)

func scatter3DSection() fyne.CanvasObject {
	chart := charts3d.NewScatter(charts3d.WithPointRadius(4))
	chart.SetSeries(
		charts3d.Series{
			Name:    "Cluster A",
			Color:   theme.Color(theme.ColorNamePrimary),
			Samples: cluster3(200, 1.1, 0.8, -0.7, 0.35),
		},
		charts3d.Series{
			Name:    "Cluster B",
			Color:   color.NRGBA{R: 0xe0, G: 0x8a, B: 0x3c, A: 0xff},
			Samples: cluster3(140, -1.2, -0.4, 0.9, 0.3),
		},
		charts3d.Series{
			Name:    "Cluster C",
			Color:   color.NRGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff},
			Samples: cluster3(120, 0.2, -1.0, 0.2, 0.4),
		},
	)

	desc := "A pseudo 3D scatter chart: the points are projected in the image, the " +
		"three axes are drawn in perspective. Drag the chart to rotate it, use the " +
		"mouse wheel to zoom, double click to reset."
	hint := widget.NewLabel("Drag to rotate, wheel to zoom, double click to reset")
	tooltip := widget.NewCheck("Tooltip", func(checked bool) { chart.SetTooltip(checked) })
	tooltip.SetChecked(true)
	reset := widget.NewButton("Reset", func() { chart.ResetCamera() })
	return sectionView("3D scatter", desc, container.NewHBox(hint, tooltip, reset), chart)
}

func surface3DSection() fyne.CanvasObject {
	equation := 1
	phase := 0.0

	chart := charts3d.NewSurface(charts3d.WithEquation(func(x, y float64) float64 {
		return surfaceValue(equation, x, y, phase)
	}))

	update := func() {
		chart.SetEquation(func(x, y float64) float64 {
			return surfaceValue(equation, x, y, phase)
		})
	}

	equationSelect := widget.NewSelect([]string{"Ripple", "Waves", "Saddle", "Gaussian"}, func(value string) {
		switch value {
		case "Ripple":
			equation = 0
		case "Saddle":
			equation = 2
		case "Gaussian":
			equation = 3
		default:
			equation = 1
		}
		update()
	})
	equationSelect.SetSelected("Waves")

	phaseSlider := widget.NewSlider(0, 2*math.Pi)
	phaseSlider.Step = 0.01
	phaseSlider.SetValue(0)
	phaseSlider.OnChanged = func(value float64) {
		phase = value
		update()
	}

	rotation := widget.NewSelect([]string{"Y axis", "View"}, func(value string) {
		if value == "View" {
			chart.SetRotationMode(charts3d.RotateView)
		} else {
			chart.SetRotationMode(charts3d.RotateY)
		}
	})
	rotation.SetSelected("Y axis")

	autoRotate := widget.NewCheck("Auto rotate (5s)", func(checked bool) {
		if checked {
			chart.SetAutoRotate(5 * time.Second)
		} else {
			chart.SetAutoRotate(0)
		}
	})

	reset := widget.NewButton("Reset", func() {
		chart.ResetCamera()
	})

	tooltip := widget.NewCheck("Tooltip", func(checked bool) { chart.SetTooltip(checked) })
	tooltip.SetChecked(true)

	controls := container.NewBorder(nil, nil,
		container.NewHBox(widget.NewLabel("Equation"), equationSelect, widget.NewLabel("Phase")),
		container.NewHBox(widget.NewLabel("Rotation"), rotation, autoRotate, tooltip, reset),
		phaseSlider,
	)
	desc := "A surface z = f(x, y, phase) drawn with a software z-buffer: the " +
		"height gives the color, a simple light shades the slopes. Change the phase " +
		"to make the surface move, drag to rotate it and use the wheel to zoom."
	return sectionView("3D surface", desc, controls, chart)
}

// cluster3 returns a gaussian cluster of points.
func cluster3(count int, centerX, spreadX, centerY, spreadY float64) []charts3d.Point3 {
	points := make([]charts3d.Point3, count)
	for i := range points {
		x := centerX + rand.NormFloat64()*spreadX
		y := centerY + rand.NormFloat64()*spreadY + (x-centerX)*spreadY/2
		points[i] = charts3d.Point3{X: x, Y: y, Z: rand.NormFloat64() * 0.4}
	}
	return points
}

// surfaceValue returns the height of a demo equation.
func surfaceValue(equation int, x, y, phase float64) float64 {
	switch equation {
	case 1: // waves
		return math.Sin(3*x+phase) * math.Cos(3*y) * 0.9
	case 2: // saddle
		return (x*x - y*y) * 0.8
	case 3: // moving gaussian
		cx, cy := math.Cos(phase)*0.55, math.Sin(phase)*0.55
		return math.Exp(-((x-cx)*(x-cx) + (y-cy)*(y-cy)) * 6)
	default: // ripple
		r := math.Hypot(x, y)
		return math.Sin(8*r-phase*2) * math.Exp(-1.6*r)
	}
}
