package charts

import (
	"math"

	"fyne.io/fyne/v2"
)

// insidePlot reports whether the pointer is inside the plot area. A small margin
// makes the edges easier to reach.
func insidePlot(pointer, pos fyne.Position, size fyne.Size, margin float32) bool {
	return pointer.X >= pos.X-margin && pointer.Y >= pos.Y-margin &&
		pointer.X <= pos.X+size.Width+margin && pointer.Y <= pos.Y+size.Height+margin
}

// distanceBetween returns the distance between two positions.
func distanceBetween(a, b fyne.Position) float32 {
	return float32(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)))
}
