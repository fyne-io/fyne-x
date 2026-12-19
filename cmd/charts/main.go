package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	demo2d "fyne.io/x/fyne/cmd/charts/2D"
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
		{"State", demo2d.StateSection()},
		{"Line", demo2d.LineSection()},
		{"Bars", demo2d.BarsSection()},
		{"Histogram", demo2d.HistogramSection()},
		{"Overlays", demo2d.OverlaySection()},
		{"Pie", demo2d.PieSection()},
		{"Scatter", demo2d.ScatterSection()},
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
