package demo2d

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// StateSection shows what the chart widgets support and what is missing.
func StateSection() fyne.CanvasObject {
	text := `# Charts state

## Works

- line, bar, histogram, pie and scatter charts
- axes, grid, value labels, zero axis and legend
- colors read from the theme, at each draw
- several series for line, bar and scatter
- pie slices with names and a legend
- tooltips and hover on the charts
- overlays (mean line, fitted curve) on the cartesian charts

## Missing

- animations between two data sets
- tests`
	return container.NewVScroll(widget.NewRichTextFromMarkdown(text))
}
