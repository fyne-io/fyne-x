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
- fixed ranges, custom formatters and minimum sizes
- colors read from the theme, at each draw
- several series for line, bar and scatter
- pie slices with names and a legend
- tooltips and hover on the charts
- overlays (mean line, fitted curve) on the cartesian charts
- custom Fyne overlays positioned with DataPosition

## Missing

- animations between two data sets`
	return container.NewVScroll(widget.NewRichTextFromMarkdown(text))
}
