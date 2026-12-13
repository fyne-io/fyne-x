package charts

import (
	"fyne.io/x/fyne/widget/internal/charttip"
)

// newChartTooltip creates a hidden tooltip, shown under the pointer.
func newChartTooltip() *charttip.Tip {
	return charttip.New()
}
