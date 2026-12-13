package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

type section struct {
	title string
	view  fyne.CanvasObject
}

func main() {
	a := app.NewWithID("io.fyne.x.demo.charts")
	w := a.NewWindow("Charts")
	w.Resize(fyne.NewSize(1100, 760))

	sections := []section{
		{"State", stateSection()},
		{"Line", lineSection()},
		{"Bars", barsSection()},
		{"Histogram", histogramSection()},
		{"Pie", pieSection()},
		{"Scatter", scatterSection()},
		{"3D scatter", scatter3DSection()},
		{"3D surface", surface3DSection()},
	}

	detail := container.NewStack()

	navigation := widget.NewList(
		func() int { return len(sections) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(sections[id].title)
		},
	)
	navigation.OnSelected = func(id widget.ListItemID) {
		detail.Objects = []fyne.CanvasObject{sections[id].view}
		detail.Refresh()
	}

	split := container.NewHSplit(navigation, detail)
	split.SetOffset(0.18)

	w.SetContent(split)
	navigation.Select(0)
	w.ShowAndRun()
}

// stateSection shows what works and what is missing in the current charts code.
func stateSection() fyne.CanvasObject {
	text := `# Charts state

## Works

- line, bar, histogram, pie and scatter charts
- axes, grid, value labels, zero axis and legend
- colors read from the theme, including the accent color
- pie slices with names and a legend
- several data lines for line, bar and scatter
- pointer position to data value

## Missing

- tooltips and hover on the charts
- animations between two data sets
- tests`
	return container.NewVScroll(widget.NewRichTextFromMarkdown(text))
}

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

// chartOptionsControls returns the check boxes to show or hide the grid, the
// labels and the legend of one or several charts.
func chartOptionsControls(list ...*charts.Chart) fyne.CanvasObject {
	update := func(set func(options *charts.Options)) {
		for _, chart := range list {
			set(chart.Options())
			chart.Refresh()
		}
	}

	grid := widget.NewCheck("Grid", func(checked bool) {
		update(func(options *charts.Options) { options.DisableGrid = !checked })
	})
	grid.SetChecked(true)

	labels := widget.NewCheck("Labels", func(checked bool) {
		update(func(options *charts.Options) { options.DisableLabels = !checked })
	})
	labels.SetChecked(true)

	legend := widget.NewCheck("Legend", func(checked bool) {
		update(func(options *charts.Options) { options.DisableLegend = !checked })
	})
	legend.SetChecked(true)

	return container.NewHBox(grid, labels, legend)
}

func lineSection() fyne.CanvasObject {
	const count = 200

	chart := charts.NewLineChart(&charts.Options{
		LineWidth:   2,
		Fill:        true,
		SeriesNames: []string{"CPU", "Memory"},
	})
	width := widget.NewSlider(0.5, 6)
	width.SetValue(2)
	width.OnChanged = func(value float64) {
		chart.Options().LineWidth = float32(value)
		chart.Refresh()
	}

	fill := widget.NewCheck("Fill", func(checked bool) {
		chart.Options().Fill = checked
		chart.Refresh()
	})
	fill.SetChecked(true)

	series := [2][]float32{}
	phase := 0.0
	reset := func(n int) {
		series[0] = sine(n, 0.05, 0)
		series[1] = sine(n, 0.05, 1.2)
		phase = float64(n) * 0.05
		chart.SetData([][]float32{series[0], series[1]})
	}
	reset(100)

	points := widget.NewSelect([]string{"100", "500", "2000", "10000"}, func(value string) {
		n := 100
		fmt.Sscanf(value, "%d", &n)
		reset(n)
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
					series[i] = append(series[i][1:], sampleValue(phase+float64(i)*1.2))
				}
				chart.SetData([][]float32{series[0], series[1]})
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

	desc := "Two data lines with a legend. The line width, the fill and the number " +
		"of samples can be changed, and the data can scroll with the Live option."
	return sectionView("Line chart", desc, controls, chart)
}

func barsSection() fyne.CanvasObject {
	chart := charts.NewBarChart(&charts.Options{
		LineWidth:   2,
		SeriesNames: []string{"2025", "2026"},
	})
	chart.SetData([][]float32{
		{4, -6, 7, 8, 2, -1, 6},
		{6, -3, 2, 3, 4, -2, 3},
	})

	gap := widget.NewSlider(0.5, 6)
	gap.SetValue(2)
	gap.OnChanged = func(value float64) {
		chart.Options().LineWidth = float32(value)
		chart.Refresh()
	}

	controls := container.NewVBox(
		chartOptionsControls(chart),
		container.NewBorder(nil, nil, widget.NewLabel("Gap"), nil, gap),
	)
	desc := "Two data lines with positive and negative values, and a legend. The " +
		"bars are grouped and rounded."
	return sectionView("Bar chart", desc, controls, chart)
}

func histogramSection() fyne.CanvasObject {
	// events spread over a year, binned per month
	first := eventsPerYear(4000, 7)  // peak in july
	second := eventsPerYear(4000, 1) // peak in january

	months := []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"}

	chartFirst := histogramChart(first, months)
	chartSecond := histogramChart(second, months)

	controls := container.NewVBox(chartOptionsControls(chartFirst, chartSecond))
	desc := "The data is spread over a year and binned per month: the bars are " +
		"contiguous because the months follow each other, the X axis shows the " +
		"months. Group A peaks in summer, group B in winter."
	return sectionView("Histogram", desc, controls, container.NewVSplit(
		labeled("Group A", chartFirst),
		labeled("Group B", chartSecond),
	))
}

// histogramChart builds a histogram of the days of the year, with one bar per
// month and the months as X labels.
func histogramChart(days []float32, months []string) *charts.Chart {
	counts := make([]float32, len(months))
	for _, day := range days {
		month := int(day) / 30
		if month >= len(counts) {
			month = len(counts) - 1
		}
		counts[month]++
	}

	chart := charts.NewHistogramChart(&charts.Options{
		DisableLegend: true,
		XLabels:       months,
	})
	chart.SetData([][]float32{counts})
	return chart
}

// eventsPerYear returns random days of the year, around the given peak month.
func eventsPerYear(count int, peakMonth float64) []float32 {
	days := make([]float32, count)
	for i := range days {
		month := rand.NormFloat64()*2.2 + peakMonth
		month = math.Mod(month+12, 12)
		day := month*30 + rand.Float64()*30
		if day >= 360 {
			day = 359.9
		}
		days[i] = float32(day)
	}
	return days
}

// labeled puts a small title above a chart.
func labeled(title string, chart *charts.Chart) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewBorder(label, nil, nil, nil, chart)
}

func pieSection() fyne.CanvasObject {
	chart := charts.NewPieChart(&charts.Options{LineWidth: 2})
	chart.SetSlices(
		charts.PieSlice{Name: "Chrome", Value: 34},
		charts.PieSlice{Name: "Safari", Value: 18},
		charts.PieSlice{Name: "Firefox", Value: 9},
		charts.PieSlice{Name: "Edge", Value: 5},
		charts.PieSlice{Name: "Other", Value: 34},
	)

	palette := widget.NewSelect([]string{"Theme", "Random", "Categorical"}, func(value string) {
		switch value {
		case "Random":
			chart.Options().Scheme = charts.RandomScheme()
		case "Categorical":
			chart.Options().Scheme = charts.Scheme{
				color.NRGBA{R: 0x35, G: 0x84, B: 0xe4, A: 0xff},
				color.NRGBA{R: 0x2e, G: 0xc2, B: 0x7e, A: 0xff},
				color.NRGBA{R: 0xe5, G: 0xa5, B: 0x0a, A: 0xff},
				color.NRGBA{R: 0xe0, G: 0x1b, B: 0x24, A: 0xff},
			}
		default:
			chart.Options().Scheme = nil
		}
		chart.Refresh()
	})
	palette.SetSelected("Theme")

	controls := container.NewHBox(widget.NewLabel("Colors"), palette)
	desc := "Four slices, the colors come from the theme by default. A pie chart is " +
		"a list of labelled values, not a list of points."
	return sectionView("Pie chart", desc, controls, chart)
}

func scatterSection() fyne.CanvasObject {
	chart := charts.NewChart(charts.SCatter, &charts.Options{PointRadius: 4})
	chart.SetScatter(
		charts.ScatterSeries{Name: "Adelie", Samples: cluster(120, 181, 3.5, 3700, 280)},
		charts.ScatterSeries{Name: "Chinstrap", Samples: cluster(60, 196, 2.2, 3750, 240)},
		charts.ScatterSeries{Name: "Gentoo", Samples: cluster(90, 217, 4.5, 5050, 420)},
	)

	radius := widget.NewSlider(1, 8)
	radius.SetValue(4)
	radius.OnChanged = func(value float64) {
		chart.Options().PointRadius = float32(value)
		chart.Refresh()
	}

	controls := container.NewVBox(
		chartOptionsControls(chart),
		container.NewBorder(nil, nil, widget.NewLabel("Radius"), nil, radius),
	)
	desc := "Three groups of points, one color per group, like the penguins data set. " +
		"Both axes are values, the legend lists every group."
	return sectionView("Scatter chart", desc, controls, chart)
}

func scatter3DSection() fyne.CanvasObject {
	groups := []scatter3dGroup{
		{name: "Cluster A", color: theme.PrimaryColor(), points: cluster3(200, 1.1, 0.8, -0.7, 0.35)},
		{name: "Cluster B", color: color.NRGBA{R: 0xe0, G: 0x8a, B: 0x3c, A: 0xff}, points: cluster3(140, -1.2, -0.4, 0.9, 0.3)},
		{name: "Cluster C", color: color.NRGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}, points: cluster3(120, 0.2, -1.0, 0.2, 0.4)},
	}

	chart := newScatter3D(groups)
	desc := "A pseudo 3D scatter chart: the points are projected in the image, the " +
		"three axes are drawn in perspective. Drag the chart to rotate it, use the " +
		"mouse wheel to zoom."
	hint := widget.NewLabel("Drag to rotate, wheel to zoom")
	return sectionView("3D scatter", desc, container.NewHBox(hint), chart)
}

func surface3DSection() fyne.CanvasObject {
	chart := newSurface3D()

	equation := widget.NewSelect([]string{"Ripple", "Waves", "Saddle", "Gaussian"}, func(value string) {
		switch value {
		case "Waves":
			chart.SetEquation(1)
		case "Saddle":
			chart.SetEquation(2)
		case "Gaussian":
			chart.SetEquation(3)
		default:
			chart.SetEquation(0)
		}
	})
	equation.SetSelected("Waves")

	phase := widget.NewSlider(0, 2*math.Pi)
	phase.SetValue(0)
	phase.OnChanged = func(value float64) {
		chart.SetPhase(value)
	}

	controls := container.NewBorder(nil, nil,
		container.NewHBox(widget.NewLabel("Equation"), equation, widget.NewLabel("Phase")),
		nil,
		phase,
	)
	desc := "A surface z = f(x, y, phase) drawn with a software z-buffer: the " +
		"height gives the color, a simple light shades the slopes. Change the phase " +
		"to make the surface move, drag to rotate it and use the wheel to zoom."
	return sectionView("3D surface", desc, controls, chart)
}

func cluster(count int, centerX, spreadX, centerY, spreadY float64) []charts.ScatterSample {
	samples := make([]charts.ScatterSample, count)
	for i := range samples {
		x := centerX + rand.NormFloat64()*spreadX
		y := centerY + rand.NormFloat64()*spreadY + (x-centerX)*spreadY/2
		samples[i] = charts.ScatterSample{X: x, Y: y}
	}
	return samples
}

func sine(count int, freq, phase float64) []float32 {
	out := make([]float32, count)
	for i := range out {
		out[i] = sampleValue(float64(i)*freq + phase)
	}
	return out
}

func sampleValue(phase float64) float32 {
	return float32(math.Sin(phase)*10 + math.Sin(phase*2.3)*2)
}

func normalValues(count int, mean, spread float64) []float32 {
	out := make([]float32, count)
	for i := range out {
		out[i] = float32(rand.NormFloat64()*spread + mean)
	}
	return out
}

// histogram computes the bins of the values between minValue and maxValue.
func histogram(values []float32, minValue, maxValue float32, count int) []float32 {
	step := (maxValue - minValue) / float32(count)
	if step == 0 {
		step = 1
	}

	bins := make([]float32, count)
	for _, value := range values {
		index := int((value - minValue) / step)
		if index < 0 {
			index = 0
		}
		if index >= count {
			index = count - 1
		}
		bins[index]++
	}
	return bins
}

func minFloat32(values []float32) float32 {
	min := values[0]
	for _, value := range values {
		if value < min {
			min = value
		}
	}
	return min
}

func maxFloat32(values []float32) float32 {
	max := values[0]
	for _, value := range values {
		if value > max {
			max = value
		}
	}
	return max
}

func sortFloat32(values []float32) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j] < values[j-1]; j-- {
			values[j], values[j-1] = values[j-1], values[j]
		}
	}
}
