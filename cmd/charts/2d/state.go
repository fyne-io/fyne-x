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
- legend placed inside the plot, or in a column on the left or right
- fixed ranges, custom formatters and minimum sizes
- colors read from the theme, at each draw
- several series for line, bar and scatter
- pie slices with names and a legend
- tooltips and hover on the charts
- mixed marks (line, bars, points) on the same cartesian axes
- stacked, diverging and horizontal bars
- multi-line category labels
- simulated animated equalizer histogram
- animated transitions between yearly datasets
- custom Fyne overlays positioned with DataPosition and DataRect

## Missing

- built-in chart animation API (demos animate by updating chart data)`
	return container.NewVScroll(widget.NewRichTextFromMarkdown(text))
}
