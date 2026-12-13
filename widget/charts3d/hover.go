package charts3d

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
)

// HoverInfo describes the data under the pointer, for the hover callback and the
// tooltip.
type HoverInfo struct {
	// Series is the index of the series, 0 for a surface.
	Series int
	// Index is the index of the point, or of the surface cell.
	Index int
	// X, Y and Z are the coordinates of the value in the data space.
	X, Y, Z float64
	// Position is the projected position of the value in the widget.
	Position fyne.Position
}

// tooltipLabel returns the text of the tooltip for a hovered value.
func (o *options) tooltipLabel(info HoverInfo, name string) string {
	if o.tooltipText != nil {
		return o.tooltipText(info)
	}

	value := fmt.Sprintf("%s, %s, %s",
		formatNumber(info.X), formatNumber(info.Y), formatNumber(info.Z))
	if name == "" {
		return fmt.Sprintf("x %s, y %s, z %s",
			formatNumber(info.X), formatNumber(info.Y), formatNumber(info.Z))
	}
	return name + ": " + value
}

// showTooltip shows the tooltip of a value, when it is enabled.
func (o *options) showTooltip(info HoverInfo, name string, dot color.Color, pointer fyne.Position, size fyne.Size) {
	if o.tip == nil {
		return
	}
	o.tip.Show(o.tooltipLabel(info, name), dot, pointer, size)
}

// formatNumber formats a value for a tooltip, with at most three decimals.
func formatNumber(value float64) string {
	abs := math.Abs(value)
	var text string
	switch {
	case abs >= 1e9:
		return fmt.Sprintf("%.1fG", value/1e9)
	case abs >= 1e6:
		return fmt.Sprintf("%.1fM", value/1e6)
	case abs >= 1e4:
		return fmt.Sprintf("%.1fk", value/1e3)
	case abs >= 100:
		return fmt.Sprintf("%.0f", value)
	case abs >= 10:
		text = fmt.Sprintf("%.1f", value)
	case abs >= 1:
		text = fmt.Sprintf("%.2f", value)
	default:
		return strconv.FormatFloat(value, 'g', 3, 64)
	}
	return strings.TrimRight(strings.TrimRight(text, "0"), ".")
}
