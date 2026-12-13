package charts

import "image/color"

// Options holds the options for the plot.
type Options struct {

	// LineWidth is the width of the line, and the gap between the bars.
	// Default to 2.
	LineWidth float32

	// Fill fills the area below the line chart with the series color.
	Fill bool

	// FillColor is the background that fills the "line" chart (below the line).
	// It overrides Fill when it is set.
	FillColor color.Color

	// LineColor is the color of the line. Default is the primary color of the theme.
	LineColor color.Color

	// Scheme is the color scheme for the chart.
	// Note: Pie chart uses this to define the colors of the data.
	// Default is a categorical scheme built from the primary color of the theme.
	Scheme Scheme

	// SeriesNames are the names of the data series, shown in the legend.
	SeriesNames []string

	// DisableLegend hides the legend.
	DisableLegend bool

	// DisableGrid hides the grid and the zero axis.
	DisableGrid bool

	// DisableLabels hides the value labels and the axis labels.
	DisableLabels bool

	// XLabels are the labels drawn under the plot area. The first one is aligned
	// on the left side and the last one on the right side.
	XLabels []string

	// CornerRadius is the radius of the bar corners. Default to 3.
	CornerRadius float32

	// PointRadius is the radius of the scatter points. Default to 3.
	PointRadius float32

	// YFormat formats the values of the value labels. Default to a compact number.
	YFormat func(float64) string
}

// format formats a value with the YFormat function, or with the default format.
func (o *Options) format(value float64) string {
	if o.YFormat != nil {
		return o.YFormat(value)
	}
	return formatValue(value)
}
