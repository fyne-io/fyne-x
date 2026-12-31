package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	xcontainer "fyne.io/x/fyne/container"
	"fyne.io/x/fyne/layout"
)

func main() {
	app := app.New()

	window := app.NewWindow("Responsive")
	window.Resize(fyne.Size{Width: 320, Height: 480})

	// just a button
	button := widget.NewButton("Click me", func() {
		dialog.NewInformation("Hello", "Hello World", window).Show()
	})

	one := widget.NewButton("One !", func() {})
	two := widget.NewButton("Two !", func() {})
	three := widget.NewButton("Three !", func() {})
	form1 := formLayout()
	form2 := formLayout()

	ratios := new(xcontainer.ResponsiveConfig)
	resp := xcontainer.NewResponsive(ratios,
		presentation(),       // 100% by default
		winSizeLabel(window), // 100% by default
		one, two, three,
		form1, form2,
		button, // 100% by default
	)

	// 100% for extra small, 50% for small, 33% for medium and above
	ratios.SetRatios(one, xcontainer.RatioFull, xcontainer.RatioHalf, xcontainer.RatioOneThird)
	ratios.SetRatios(two, xcontainer.RatioFull, xcontainer.RatioHalf, xcontainer.RatioOneThird)
	// 100% for extra small and small, 33% for medium and above
	ratios.SetRatios(three, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioOneThird)
	// 100% for extra small, 50% for others
	ratios.SetRatios(form1, xcontainer.RatioFull, xcontainer.RatioHalf)
	ratios.SetRatios(form2, xcontainer.RatioFull, xcontainer.RatioHalf)

	window.SetContent(
		container.NewVScroll(resp),
	)

	window.ShowAndRun()
}

// winSizeLabel returns a label with the current window size inside
func winSizeLabel(window fyne.Window) fyne.CanvasObject {
	label := widget.NewLabel("")
	label.Wrapping = fyne.TextWrapWord
	label.Alignment = fyne.TextAlignCenter

	canvas := window.Canvas()
	go func() {
		// when the window is resized, the label is updated
		for {
			time.Sleep(100 * time.Millisecond)
			fyne.Do(func() {
				width := canvas.Size().Width
				var text string
				switch {
				case width <= float32(layout.ExtraSmall):
					text = fmt.Sprintf("Extra small device %v <= %v", width, layout.ExtraSmall)
				case width <= float32(layout.Small):
					text = fmt.Sprintf("Small device %v <= %v", width, layout.Small)
				case width <= float32(layout.Medium):
					text = fmt.Sprintf("Medium device %v <= %v", width, layout.Medium)
				case width <= float32(layout.Large):
					text = fmt.Sprintf("Large device %v <= %v", width, layout.Large)
				default:
					text = fmt.Sprintf("Extra large device %v > %v", width, layout.Large)
				}
				label.SetText(text)
			})
		}
	}()

	return label
}

// presentation returns a container with a title text in bold / italic
func presentation() fyne.CanvasObject {
	label := widget.NewLabel("Example of responsive layout")
	label.TextStyle = fyne.TextStyle{Bold: true, Italic: true}
	label.Alignment = fyne.TextAlignCenter
	return label
}

// formLayout returns a responsive layout where label and entries width ratios are set.
// Each label will:
// - be 100% width for small device
// - be 25% for medium device
// - be 33% for larger device
// And to make entry to be adapted
// - be 100% width for small device
// - be 75% for medium device (100 - 25% from the label)
// - be 67% for larger device (100 - 33% from the label)
func formLayout() fyne.CanvasObject {
	title := widget.NewLabel(
		"This container should be 100% width of small device and 50% for larger.\n" +
			"The labels are sized to 100% width for small devices, 25% for medium and 33% for larger")
	title.Alignment = fyne.TextAlignCenter
	title.Wrapping = fyne.TextWrapWord

	entry1 := widget.NewEntry()
	entry2 := widget.NewEntry()
	entry3 := widget.NewEntry()

	label1 := widget.NewLabel("Give your name")
	label2 := widget.NewLabel("Give your age")
	label3 := widget.NewLabel("Give your email")
	for _, l := range []*widget.Label{label1, label2, label3} {
		l.Wrapping = fyne.TextWrapWord
		l.Truncation = fyne.TextTruncateEllipsis
	}

	ratios := new(xcontainer.ResponsiveConfig)
	form := xcontainer.NewResponsive(ratios,
		title,
		label1, entry1,
		label2, entry2,
		label3, entry3,
	)

	// 100% for extra small, 25% / 75% for small and medium, 33% / 67% for larger
	ratios.SetRatios(label1, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioOneQuarter, xcontainer.RatioOneThird)
	ratios.SetRatios(entry1, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioThreeQuarters, xcontainer.RatioTwoThirds)
	ratios.SetRatios(label2, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioOneQuarter, xcontainer.RatioOneThird)
	ratios.SetRatios(entry2, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioThreeQuarters, xcontainer.RatioTwoThirds)
	ratios.SetRatios(label3, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioOneQuarter, xcontainer.RatioOneThird)
	ratios.SetRatios(entry3, xcontainer.RatioFull, xcontainer.RatioFull, xcontainer.RatioThreeQuarters, xcontainer.RatioTwoThirds)

	return form
}
