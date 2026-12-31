package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
)

// Option configures a chart at creation.
type Option func(*options)

// LegendPosition is where the legend is placed relative to a chart.
type LegendPosition uint8

const (
	// LegendAuto uses the default placement: inside the top right corner of a
	// cartesian plot, or on the right of a pie chart.
	LegendAuto LegendPosition = iota
	// LegendRight reserves a column on the right of the chart for the legend.
	LegendRight
	// LegendLeft reserves a column on the left of the chart for the legend.
	LegendLeft
)

// fixedRange is a range set explicitly by the caller.
type fixedRange struct {
	min, max float64
}

// options holds the settings of a chart.
type options struct {
	lineWidth      float32
	fill           bool
	lineColor      color.Color
	scheme         Scheme
	grid           bool
	labels         bool
	legend         bool
	legendPosition LegendPosition
	categories     []string
	stacked        bool
	horizontal     bool
	cornerRadius   float32
	pointRadius    float32
	barWidth       float32
	yFormat        func(float64) string
	xFormat        func(float64) string
	fixedX         *fixedRange
	fixedY         *fixedRange
	minSize        fyne.Size
	bins           int
	sliceLabels    bool
	hover          func(HoverInfo)
	tooltip        bool
	tooltipText    func(HoverInfo) string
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

// WithLineColor sets the color of the first series, overriding the theme
// palette.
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

// WithLegendPosition sets where the legend is placed. LegendRight and
// LegendLeft reserve a column beside the chart, so the legend does not cover
// the bars or lines.
func WithLegendPosition(position LegendPosition) Option {
	return func(o *options) { o.legendPosition = position }
}

// WithCategories sets the labels of the categories of a bar or histogram
// chart. A label can span several lines with '\n'.
func WithCategories(labels ...string) Option {
	return func(o *options) { o.categories = labels }
}

// WithStacked stacks the MarkBar series of a cartesian chart. Positive values
// stack up (or to the right), negative values stack down (or to the left).
func WithStacked(stacked bool) Option {
	return func(o *options) { o.stacked = stacked }
}

// WithHorizontal transposes the display of a bar or histogram chart: the
// categories are on the vertical axis and the values on the horizontal axis.
func WithHorizontal(horizontal bool) Option {
	return func(o *options) { o.horizontal = horizontal }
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
// The value is clamped between 0.1 and 1. For grouped bars it is the width of
// each bar, and for stacked bars the width of the stack. The default is
// computed from the number of bar series.
func WithBarWidth(width float32) Option {
	return func(o *options) { o.barWidth = width }
}

// WithYFormat sets the function used to format the value labels: the Y axis of
// a vertical chart, or the horizontal value axis of a horizontal bar or
// histogram chart.
func WithYFormat(format func(float64) string) Option {
	return func(o *options) { o.yFormat = format }
}

// WithXFormat sets the function used to format the numeric X labels and the
// generated category labels.
func WithXFormat(format func(float64) string) Option {
	return func(o *options) { o.xFormat = format }
}

// WithYRange sets the displayed value range. On a horizontal bar or histogram
// chart it is the horizontal value axis. Without it, the range is computed from
// the data. A min greater than max is swapped, and an empty range is widened by
// one.
func WithYRange(min, max float64) Option {
	return func(o *options) { o.fixedY = &fixedRange{min: min, max: max} }
}

// WithXRange sets the displayed X range of the charts with numeric X values
// (line, scatter and histogram). Without it, the range is computed from the
// data. A min greater than max is swapped, and an empty range is widened by
// one.
func WithXRange(min, max float64) Option {
	return func(o *options) { o.fixedX = &fixedRange{min: min, max: max} }
}

// WithMinSize sets the minimum size of the chart.
func WithMinSize(width, height float32) Option {
	return func(o *options) { o.minSize = fyne.NewSize(width, height) }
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
