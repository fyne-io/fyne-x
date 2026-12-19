package charts

import "image/color"

// Mark is the kind of mark used to draw a series.
type Mark uint8

const (
	// MarkAuto uses the default mark of the chart: line for a line chart,
	// bars for a bar chart, points for a scatter chart and a line for the
	// extra series of a histogram.
	MarkAuto Mark = iota
	// MarkLine draws the samples as a line, optionally filled and dashed.
	MarkLine
	// MarkBar draws the samples as bars.
	MarkBar
	// MarkScatter draws the samples as points.
	MarkScatter
)

// Sample is one point of a line, bar or scatter series. For a bar or histogram
// chart, X is the position of the category (or the value on a horizontal
// chart) and Y is the value.
type Sample struct {
	X, Y float64
}

// Series is a named set of samples drawn with the same mark. A nil Color uses
// the color palette of the theme.
type Series struct {
	Name    string
	Mark    Mark
	Samples []Sample
	Color   color.Color
	Fill    bool
	// Dashed draws a line mark as a dashed line.
	Dashed bool
	// LineWidth overrides WithLineWidth for this line series. Zero uses the
	// chart line width.
	LineWidth float32
}

// Slice is one part of a pie chart.
type Slice struct {
	Name string
	// Value is expected to be positive. Non-positive slices are skipped when
	// drawing but are still included in the slice label layout for now.
	Value float64
	Color color.Color
}

// defaultMark returns the mark used by MarkAuto for a chart kind.
func defaultMark(kind Type) Mark {
	switch kind {
	case Bar:
		return MarkBar
	case Scatter:
		return MarkScatter
	default:
		return MarkLine
	}
}
