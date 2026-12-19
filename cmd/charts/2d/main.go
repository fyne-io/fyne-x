package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type section struct {
	title string
	view  fyne.CanvasObject
}

func main() {
	a := app.NewWithID("io.fyne.x.demo.charts")

	w := a.NewWindow("Charts")
	w.Resize(fyne.NewSize(1100, 760))

	sections := []section{
		{"State", stateSection()},
		{"Line", lineSection()},
		{"Bars", barsSection()},
		{"Histogram", histogramSection()},
		{"Animated", animatedSection()},
		{"Animated data", transitionSection()},
		{"Mixed marks", overlaySection()},
		{"Stacked bars", stackedSection()},
		{"Pyramid", pyramidSection()},
		{"Pie", pieSection()},
		{"Scatter", scatterSection()},
	}

	detail := container.NewStack()

	navigation := widget.NewList(
		func() int { return len(sections) },
		func() fyne.CanvasObject { return widget.NewLabel("") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(sections[id].title)
		},
	)
	navigation.OnSelected = func(id widget.ListItemID) {
		detail.Objects = []fyne.CanvasObject{sections[id].view}
		detail.Refresh()
	}

	split := container.NewHSplit(navigation, detail)
	split.SetOffset(0.18)

	w.SetContent(split)
	navigation.Select(0)
	w.ShowAndRun()
}
