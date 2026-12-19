package charts

import "image/color"

// Sample is one point of a line, bar or scatter series. For a bar chart, X is
// the position of the category.
type Sample struct {
	X, Y float64
}

// Series is a named set of samples drawn with the same style. A nil Color uses
// the color palette of the theme.
type Series struct {
	Name    string
	Samples []Sample
	Color   color.Color
	Fill    bool
	// Dashed draws an overlay as a dashed line. It is ignored for the main
	// series.
	Dashed bool
	// LineWidth overrides WithLineWidth for this line or overlay series. Zero
	// uses the chart line width.
	LineWidth float32
}

// Slice is one part of a pie chart.
type Slice struct {
	Name  string
	Value float64
	Color color.Color
}
