package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
)

// Option configures a chart at creation.
type Option func(*options)

// fixedRange is a range set explicitly by the caller.
type fixedRange struct {
	min, max float64
}

// options holds the settings of a chart.
type options struct {
	lineWidth    float32
	fill         bool
	lineColor    color.Color
	scheme       Scheme
	grid         bool
	labels       bool
	legend       bool
	xLabels      []string
	cornerRadius float32
	pointRadius  float32
	barWidth     float32
	yFormat      func(float64) string
	xFormat      func(float64) string
	fixedX       *fixedRange
	fixedY       *fixedRange
	minSize      fyne.Size
	bins         int
	sliceLabels  bool
	overlays     []Series
	hover        func(HoverInfo)
	tooltip      bool
	tooltipText  func(HoverInfo) string
}

// defaultOptions returns the options used when none is given.
func defaultOptions() options {
	return options{
		lineWidth:    2,
		grid:         true,
		labels:       true,
		legend:       true,
		cornerRadius: 4,
		pointRadius:  4,
		minSize:      fyne.NewSize(320, 200),
		bins:         12,
	}
}

// WithLineWidth sets the line width, and the gap between the bars.
func WithLineWidth(width float32) Option {
	return func(o *options) { o.lineWidth = width }
}

// WithFill fills the area below a line series.
func WithFill(fill bool) Option {
	return func(o *options) { o.fill = fill }
}

// WithLineColor sets the color of the first line, overriding the theme palette.
func WithLineColor(c color.Color) Option {
	return func(o *options) { o.lineColor = c }
}

// WithScheme sets the color scheme used for the series and the pie slices.
func WithScheme(scheme Scheme) Option {
	return func(o *options) { o.scheme = scheme }
}

// WithGrid shows or hides the grid and the zero axis.
func WithGrid(show bool) Option {
	return func(o *options) { o.grid = show }
}

// WithLabels shows or hides the value labels and the axis labels.
func WithLabels(show bool) Option {
	return func(o *options) { o.labels = show }
}

// WithLegend shows or hides the legend.
func WithLegend(show bool) Option {
	return func(o *options) { o.legend = show }
}

// WithXLabels sets the labels drawn under the categories.
func WithXLabels(labels ...string) Option {
	return func(o *options) { o.xLabels = labels }
}

// WithCornerRadius sets the radius of the bar corners.
func WithCornerRadius(radius float32) Option {
	return func(o *options) { o.cornerRadius = radius }
}

// WithPointRadius sets the radius of the scatter points.
func WithPointRadius(radius float32) Option {
	return func(o *options) { o.pointRadius = radius }
}

// WithBarWidth sets the width of the bars, as a fraction of the category slot.
// The value is clamped between 0.1 and 1, the default is computed from the
// number of series.
func WithBarWidth(width float32) Option {
	return func(o *options) { o.barWidth = width }
}

// WithYFormat sets the function used to format the Y value labels.
func WithYFormat(format func(float64) string) Option {
	return func(o *options) { o.yFormat = format }
}

// WithXFormat sets the function used to format the X value labels.
func WithXFormat(format func(float64) string) Option {
	return func(o *options) { o.xFormat = format }
}

// WithYRange sets the displayed Y range. Without it, the range is computed from
// the data. A min greater than max is swapped, and an empty range is widened by
// one.
func WithYRange(min, max float64) Option {
	return func(o *options) { o.fixedY = &fixedRange{min: min, max: max} }
}

// WithXRange sets the displayed X range of the charts with numeric X values
// (line and scatter). Without it, the range is computed from the data.
func WithXRange(min, max float64) Option {
	return func(o *options) { o.fixedX = &fixedRange{min: min, max: max} }
}

// WithMinSize sets the minimum size of the chart.
func WithMinSize(width, height float32) Option {
	return func(o *options) { o.minSize = fyne.NewSize(width, height) }
}

// WithOverlay sets the overlay series of the chart. The overlays are drawn as
// lines on the same axes as the main data, and they are included in the value
// range. Use it to add a mean line or a fitted curve to a bar or histogram
// chart.
func WithOverlay(series ...Series) Option {
	return func(o *options) { o.overlays = series }
}

// WithSliceLabels shows the name and the percentage of each slice of a pie
// chart, with a line from the slice to the label.
func WithSliceLabels(show bool) Option {
	return func(o *options) { o.sliceLabels = show }
}

// WithHover registers a function called when the pointer moves over a data
// value of the chart.
func WithHover(handler func(HoverInfo)) Option {
	return func(o *options) { o.hover = handler }
}

// WithTooltip shows a tooltip with the value under the pointer.
func WithTooltip() Option {
	return func(o *options) { o.tooltip = true }
}

// WithTooltipFormatter shows a tooltip with a custom text for the value under
// the pointer.
func WithTooltipFormatter(format func(HoverInfo) string) Option {
	return func(o *options) {
		o.tooltip = true
		o.tooltipText = format
	}
}

// WithBins sets the number of bins of a histogram.
func WithBins(count int) Option {
	return func(o *options) { o.bins = count }
}
