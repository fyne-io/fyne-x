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

![Bar chart](img/bars.png)

## Histogram

Give the raw values, the bins are computed from them:

```go
chart := charts.NewHistogramChart(charts.WithBins(12))
chart.SetValues(values)
```

Use `SetBins(edges, counts)` when the values are already counted. The bars are
contiguous, and the X labels can be given with `WithXLabels` (month names, class
names...).

![Histogram](img/histogram.png)

## Overlays

An overlay is a line drawn on the same axes as the main data, for example a mean
line or a fitted curve:

```go
chart.SetOverlay(
	charts.Series{
		Name:   "Mean",
		Dashed: true,
		Samples: []charts.Sample{{X: mean, Y: 0}, {X: mean, Y: maxCount}},
	},
	charts.Series{Name: "Fit", Samples: fitSamples},
)
```

The overlays are included in the Y range and in the legend. On a histogram the X
of the overlay is a value, so a vertical mean line or a curve over the bins line
up with the bars. On a bar chart the X is interpolated between the categories.
Overlays are available on line, bar, scatter and histogram charts. They are
drawn as line segments, so keep them sparse: a mean line, or a curve sampled at a
few dozen points. Set `Series.LineWidth` to give a line or an overlay its own
width; zero uses `WithLineWidth`.

![Histogram with a mean line and a fitted curve](img/overlay.png)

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
line from the slice to the label.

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
| `WithLabels` | true | Value labels |
| `WithLegend` | true | Legend |
| `WithXLabels` | none | Category labels |
| `WithCornerRadius` | 4 | Corner radius of the bars |
| `WithPointRadius` | 4 | Radius of the scatter points |
| `WithBarWidth` | auto | Bar width, as a fraction of the category slot |
| `WithBins` | 12 | Number of bins of a histogram |
| `WithYFormat` | compact | Format of the Y value labels |
| `WithXFormat` | compact | Format of the X value labels |
| `WithYRange` | auto | Displayed Y range |
| `WithXRange` | auto | Displayed X range of line and scatter charts |
| `WithMinSize` | 320x200 | Minimum size of the chart |
| `WithScheme` | theme | Colors of the series and of the slices |
| `WithLineColor` | theme | Color of the first line |
| `WithSliceLabels` | false | Name and percentage around a pie chart |
| `WithOverlay` | none | Series drawn as lines on the same axes |
| `WithTooltip` | false | Tooltip with the value under the pointer |
| `WithTooltipFormatter` | default | Custom text for the tooltip |
| `WithHover` | none | Callback called with the data under the pointer |

## Changing a chart

```go
chart.SetSeries(series...)   // line, bar, scatter
chart.SetSlices(slices...)   // pie
chart.SetValues(values)      // histogram
chart.SetBins(edges, counts) // histogram, already counted
chart.SetOverlay(overlays...) // line, bar, scatter, histogram

chart.SetGrid(false)
chart.SetLabels(false)
chart.SetLegend(false)
chart.SetLineWidth(3)
chart.SetPointRadius(6)
chart.SetFill(false)
chart.SetYRange(0, 100)
chart.SetXRange(0, 100)
chart.SetMinSize(400, 220)
chart.SetScheme(charts.CategoricalScheme(color.NRGBA{R: 0x35, G: 0x84, B: 0xe4, A: 0xff}))
chart.SetTooltip(true)
chart.SetSliceLabels(true)
```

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

For a scatter chart, the tooltip shows the X and the Y of the point; for a pie
chart it shows the name and the percentage. `SetTooltip(true)` toggles it at
runtime.

`chart.GetDataAt(event)` returns the data under the pointer, and
`chart.Overlay()` returns a container for a custom overlay.

`chart.DataPosition(series, index)` returns the position of a sample in the
chart, or false when the chart is not rendered or the series or index is
unknown. Use it to place any Fyne canvas object over a point. For a histogram,
use series 0 and the bin index. Stack the custom widget over the chart so its
layout follows the chart size, and refresh it when the chart data or axis options
change. The Overlays section of the demo draws an arrow with `Chart.DataPosition`.

## Demo

The demo shows every chart type:

```sh
go run ./cmd/charts/2d
```
