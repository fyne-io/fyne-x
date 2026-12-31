# Charts

Chart widgets for [Fyne](https://fyne.io): line, bar, histogram, pie and scatter.
The colors are read from the current theme at each draw, so a light, dark or
accented theme is followed without recreating the widget.

![Line chart](img/line.png)

## Install

```sh
go get fyne.io/x/fyne/widget/charts
```

## Line chart

```go
chart := charts.NewLineChart(
	charts.WithLineWidth(2),
	charts.WithFill(true),
)
chart.SetSeries(
	charts.Series{Name: "CPU", Samples: []charts.Sample{{X: 0, Y: 12}, {X: 1, Y: 18}}},
	charts.Series{Name: "Memory", Samples: memorySamples},
)
```

![Line chart](img/line.png)

## Bar chart

The X of each sample is the position of the category, so several series with the
same X are drawn as a group.

```go
chart := charts.NewBarChart()
chart.SetSeries(
	charts.Series{Name: "2025", Samples: []charts.Sample{{X: 0, Y: 4}, {X: 1, Y: -6}}},
	charts.Series{Name: "2026", Samples: []charts.Sample{{X: 0, Y: 6}, {X: 1, Y: -3}}},
)
```

Use `WithStacked(true)` (or `SetStacked`) to stack the bars. Positive values
stack upwards and negative values stack downwards. Only series drawn with
`MarkBar` are stacked. The displayed value range includes the whole stack.

Use `WithHorizontal(true)` (or `SetHorizontal`) to transpose a bar or histogram
chart: the categories are on the vertical axis and the values on the horizontal
axis. `WithXRange` and `WithYRange` keep their names: on a horizontal bar chart
`WithYRange` and `WithYFormat` apply to the value axis.

Use `WithLegendPosition(LegendRight)` or `WithLegendPosition(LegendLeft)` to
place the legend in a column beside the plot instead of inside its top right
corner, so it does not cover the bars or lines.

Category labels can span several lines with `'\n'`, for example
`WithCategories("Q1\n2025", "Q2\n2025")`.

![Bar chart](img/bars.png)

## Histogram

Give the raw values, the bins are computed from them:

```go
chart := charts.NewHistogramChart(charts.WithBins(12))
chart.SetValues(values)
```

Use `SetBins(edges, counts)` when the values are already counted. The bins
cover consecutive intervals and the bars are separated by a thin, uniform gap;
the labels can be given with `WithCategories` (month names, class names...).

The bins are always series 0. Additional series added with `SetSeries` or
`AddSeries` are drawn over the bins, and default to `MarkLine`, so a mean line or
a fitted curve is an ordinary series on the same axes:

```go
chart.SetSeries(
	charts.Series{
		Name:    "Mean",
		Dashed:  true,
		Samples: []charts.Sample{{X: mean, Y: 0}, {X: mean, Y: maxCount}},
	},
	charts.Series{Name: "Fit", Samples: fitSamples},
)
```

The X of an explicit series on a histogram is a value, so a vertical mean line
or a curve over the bins lines up with the bars. The explicit series are
included in the value range and in the legend. Set `Series.LineWidth` to give a
line series its own width; zero uses `WithLineWidth`.

![Histogram with a mean line and a fitted curve](img/overlay.png)

## Series marks

Every cartesian series has a `Mark`: `MarkAuto`, `MarkLine`, `MarkBar` or
`MarkScatter`. `MarkAuto` uses the default of the chart: a line on a line chart,
bars on a bar chart, points on a scatter chart and a line for the explicit series
of a histogram.

Set `Series.Mark` to mix marks on the same axes, for example bars with a trend
line over a line or bar chart:

```go
chart := charts.NewBarChart()
chart.SetSeries(
	charts.Series{Name: "Bars", Samples: barSamples},
	charts.Series{Name: "Trend", Mark: charts.MarkLine, Samples: trendSamples},
	charts.Series{Name: "Targets", Mark: charts.MarkScatter, Samples: targetSamples},
)
```

Only `MarkBar` series take part in grouping and stacking; lines and points share
the same axes and ranges. Lines and points are painted on a raster above the
bars, one color per series.

## Pie chart

```go
chart := charts.NewPieChart()
chart.SetSlices(
	charts.Slice{Name: "Chrome", Value: 34},
	charts.Slice{Name: "Safari", Value: 18},
	charts.Slice{Name: "Firefox", Value: 9},
	charts.Slice{Name: "Edge", Value: 5},
	charts.Slice{Name: "Other", Value: 34},
)
```

`WithSliceLabels(true)` draws the name and the percentage of each slice, with a
line from the slice to the label. The pie shrinks when the chart is resized so
the labels stay inside the chart, and they are hidden when there is not enough
room. The legend is placed on the right by default and can be moved to the left
with `WithLegendPosition(LegendLeft)`. Slice values are expected to be
positive: zero or negative slices are not drawn but are still counted in the
label layout for now, so avoid them. The pie chart is separate from the
cartesian marks.

![Pie chart](img/pie.png)

## Scatter chart

```go
chart := charts.NewScatterChart(charts.WithPointRadius(4))
chart.SetSeries(
	charts.Series{Name: "Adelie", Samples: []charts.Sample{{X: 181, Y: 3700}}},
	charts.Series{Name: "Gentoo", Samples: []charts.Sample{{X: 217, Y: 5050}}},
)
```

![Scatter chart](img/scatter.png)

## Options

| Option | Default | Description |
|---|---|---|
| `WithLineWidth` | 2 | Line width, and gap between the bars |
| `WithFill` | false | Fill the area below the line series |
| `WithGrid` | true | Grid and zero axis |
| `WithLabels` | true | Value and category labels |
| `WithLegend` | true | Legend |
| `WithLegendPosition` | auto | `LegendAuto` (top right in the plot), `LegendRight` or `LegendLeft` beside the plot |
| `WithCategories` | auto | Category labels of a bar or histogram chart, `'\n'` splits lines |
| `WithStacked` | false | Stack the `MarkBar` series, positives up and negatives down |
| `WithHorizontal` | false | Categories on the vertical axis, values on the horizontal axis |
| `WithCornerRadius` | 4 | Corner radius of the bars |
| `WithPointRadius` | 4 | Radius of the scatter points |
| `WithBarWidth` | auto | Bar width as a fraction of the category slot; in a stack it is the stack width |
| `WithBins` | 12 | Number of bins of a histogram |
| `WithYFormat` | compact | Format of the value labels (Y axis, or horizontal value axis) |
| `WithXFormat` | compact | Format of the numeric X labels and generated category labels |
| `WithYRange` | auto | Displayed value range |
| `WithXRange` | auto | Displayed X range of line, scatter and histogram charts |
| `WithMinSize` | 320x200 | Minimum size of the chart |
| `WithScheme` | theme | Colors of the series and of the slices |
| `WithLineColor` | theme | Color of the first series |
| `WithSliceLabels` | false | Name and percentage around a pie chart |
| `WithTooltip` | false | Tooltip with the value under the pointer |
| `WithTooltipFormatter` | default | Custom text for the tooltip |
| `WithHover` | none | Callback called with the data under the pointer |

## Changing a chart

```go
chart.SetSeries(series...)      // line, bar, scatter, histogram (over the bins)
chart.AddSeries(series)         // append one series
chart.SetSlices(slices...)      // pie
chart.SetValues(values)         // histogram
chart.SetBins(edges, counts)    // histogram, already counted
chart.SetCategories(labels...)  // bar, histogram
chart.SetStacked(true)          // bar, histogram, line, scatter
chart.SetHorizontal(true)       // bar, histogram

chart.SetGrid(false)
chart.SetLabels(false)
chart.SetLegend(false)
chart.SetLegendPosition(charts.LegendRight)
chart.SetLineWidth(3)
chart.SetPointRadius(6)
chart.SetFill(false)
chart.SetYRange(0, 100)
chart.SetXRange(0, 100)
chart.SetMinSize(400, 220)
chart.SetScheme(charts.CategoricalScheme(color.NRGBA{R: 0x35, G: 0x84, B: 0xe4, A: 0xff}))
chart.SetTooltip(true)
chart.SetSliceLabels(true)
chart.Clear()
```

## Animation and data transitions

The chart widgets draw the data they currently hold; they do not start
animations by themselves. To animate a chart, update its data on the Fyne UI
goroutine from `fyne.NewAnimation`, or from a goroutine using `fyne.Do` /
`fyne.DoAndWait`, calling `SetSeries`, `SetValues` or `SetBins` on each frame.
Use a fixed range (`WithYRange` / `SetYRange`) when the axis scale should not
move during the animation.

### Live updates

For live data, compute the next values and replace the chart data on every
frame. The **Animated** section of the demo simulates a 31-band audio spectrum:
it computes a new spectrum for the current time, smooths each band with a fast
attack and slower decay, and calls `chart.SetBins(edges, levels)` from a
`fyne.DoAndWait` loop. The target rate can be set to 15, 30 or 60 fps, and the
demo shows the rate actually achieved. Blocking the loop until the UI update is
done avoids queuing frames faster than Fyne can repaint them.

### Dataset transitions

To animate between two signed datasets, keep the values currently displayed,
interpolate them toward the target values on each frame, and call the chart
setter with the interpolated values:

```go
// Run from a goroutine: go animateBins(chart, edges, from, to, 550*time.Millisecond)
func animateBins(chart *charts.Chart, edges, from, to []float64, duration time.Duration) {
	start := time.Now()
	frame := make([]float64, len(from))
	for {
		progress := float64(time.Since(start)) / float64(duration)
		if progress > 1 {
			progress = 1
		}
		eased := progress * progress * (3 - 2*progress) // smoothstep
		for i := range frame {
			frame[i] = from[i] + (to[i]-from[i])*eased
		}
		fyne.DoAndWait(func() {
			chart.SetBins(edges, frame)
		})
		if progress >= 1 {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
}
```

Copy `from` before starting so it holds the values currently on screen. If
another dataset is selected during a transition, start the new transition from
a copy of the current `frame` values and ignore frames from the previous
transition, for example with a generation counter.

The **Animated data** section of the demo uses this pattern with monthly values
for 2024, 2025 and 2026: selecting a year tweens the 12 histogram bars with a
550 ms smoothstep over a fixed Y range that fits all three years, and selecting
another year mid-transition retargets from the current interpolated bars.

## Pointer position

A tooltip can be shown under the pointer:

```go
chart := charts.NewLineChart(charts.WithTooltip())
```

The tooltip is shown only when the pointer is on a value: on a scatter point, on
a bar, in a pie slice, or near a line. It is hidden in the empty space of the
plot and outside the plot area. Use `WithTooltipFormatter` to change the text, or
`WithHover` to get a callback without a tooltip:

```go
chart := charts.NewScatterChart(charts.WithHover(func(info charts.HoverInfo) {
	log.Printf("%d/%d: %v", info.Series, info.Index, info.Value)
}))
```

Scatter marks show the X and the Y of the point in the tooltip; bar marks show
their value and a pie chart shows the name and the percentage. On a histogram,
series 0 is the bins and the explicit series use the indices they have in
`Series()`. `SetTooltip(true)` toggles the tooltip at runtime.

`chart.GetDataAt(event)` returns the data under the pointer, and
`chart.Overlay()` returns a container stacked above the chart for custom Fyne
canvas objects.

`chart.DataPosition(series, index)` returns the position of a sample in the
chart, or false when the chart is not rendered or the series or index is unknown.
Use it to place any Fyne canvas object over a point. On a stacked bar the
position is the end of the stacked segment, so it is not the raw sample value
once other segments are below it. On a histogram, series 0 and the bin index
refer to the bins, and the series returned by `Series()` use indices starting
at 1.

`chart.DataRect(series, index)` returns the drawn rectangle of a bar segment, or
false when the value is not a bar. It uses the same series and index convention
as `DataPosition`. Stack the custom widget over the chart so its layout follows
the chart size, and refresh it when the chart data or axis options change. The
Mixed marks and Stacked bars sections of the demo draw callout annotations with
`Chart.DataPosition` and keep their labels clear of the bars with
`Chart.DataRect`.

## Demo

The demo shows every chart type, mixed marks, stacked and horizontal bars, a
horizontal age pyramid with percentage labels, multi-line category labels, a
simulated real-time audio equalizer updating a 31-band histogram and animated
yearly dataset transitions:

```sh
go run ./cmd/charts/2d
```
