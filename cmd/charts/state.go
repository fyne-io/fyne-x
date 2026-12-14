package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func stateSection() fyne.CanvasObject {
	text := `# Charts state

## Works

- line, bar, histogram, pie and scatter charts
- axes, grid, value labels, zero axis and legend
- colors read from the theme, at each draw
- several series for line, bar and scatter
- pie slices with names and a legend
- tooltips and hover on the 2D and 3D charts
- overlays (mean line, fitted curve) on the cartesian charts

## Missing

- animations between two data sets
- tests`
	return container.NewVScroll(widget.NewRichTextFromMarkdown(text))
}
