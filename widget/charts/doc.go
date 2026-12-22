// Package charts provides line, bar, histogram, pie and scatter charts for Fyne.
//
// The charts follow the current theme: the colors are read from the theme at each
// draw, so a theme change is applied to the running application.
//
// Data is set with SetSeries for the line, bar, scatter and histogram charts,
// SetSlices for a pie chart, and SetValues or SetBins for a histogram. The style
// is configured with functional options at creation, and can be changed at
// runtime with the Set methods:
//
//	chart := charts.NewLineChart(charts.WithLineWidth(2), charts.WithFill(true))
//	chart.SetSeries(
//		charts.Series{Name: "CPU", Samples: []charts.Sample{{X: 0, Y: 12}, {X: 1, Y: 18}}},
//		charts.Series{Name: "Memory", Samples: memorySamples},
//	)
//
// Every cartesian series has a Mark: MarkAuto, MarkLine, MarkBar or MarkScatter.
// MarkAuto uses the default of the chart kind, and different marks can share
// the same axes. On a histogram the bins remain series 0, and explicit series
// default to line marks:
//
//	chart.SetSeries(charts.Series{
//		Name:    "Mean",
//		Mark:    charts.MarkLine,
//		Samples: []charts.Sample{{X: mean, Y: 0}, {X: mean, Y: maxCount}},
//	})
//
// Bars can be stacked and horizontal, and category labels can span several lines
// with '\n'. The legend can stay inside the plot or be placed in a column on the
// left or right. Slice and point labels, tooltips and custom overlays positioned
// with Chart.DataPosition and Chart.DataRect complete the API. The widgets do
// not start animations themselves: update SetSeries or SetBins on the UI thread
// to animate live data or interpolate between datasets. See the README of the
// package for the animation pattern, a screenshot of each chart type and the
// options table.
package charts
