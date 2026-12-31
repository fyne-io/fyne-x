package charts

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

// Overlayable is a chart that provides a container above its drawing, for
// custom Fyne canvas objects.
type Overlayable interface {
	// Overlay returns the container stacked above the chart.
	Overlay() *fyne.Container
}

// DataInfo represent a point in the drawn chart.
type DataInfo struct {
	// Value is the "pointed" value.
	Value float32
	// Position is the position in the chart where the value is drawn.
	Position fyne.Position
	// Series is the index of the series (or of the slice) of the value.
	Series int
	// Index is the index of the value in the series.
	Index int
}

// HoverInfo describes the data under the pointer, for the hover callback.
type HoverInfo struct {
	// Series is the index of the series, or of the slice for a pie chart.
	Series int
	// Index is the index of the value in the series.
	Index int
	// Value is the value under the pointer.
	Value float64
	// Position is the position of the value in the chart.
	Position fyne.Position
}

// Pointable is a chart where a "pointer event" can be used
// to get the data at a given position.
type Pointable interface {
	// AtPointer return the positions and values in
	// the chart at the given pointer position.
	AtPointer(fyne.PointEvent) []DataInfo

	// AtIndex return the positions and values in
	// the chart at the given data index.
	AtIndex(dataline, index int) *DataInfo
}

// Rasterizer represents a chart that uses a canvas.Raster to draw the chart.
type Rasterizer interface {
	// Image returns the canvas.Raster used to draw the chart.
	Image() *canvas.Raster
}
