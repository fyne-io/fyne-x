package main

import (
	_ "embed"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/sidebar"
)

const version = "v1.0.0"

// logo.png is the transparent Fyne logo, taken from the Fyne project assets.
//
//go:embed logo.png
var logoData []byte

var logo = fyne.NewStaticResource("logo.png", logoData)

func main() {
	a := app.New()

	window := a.NewWindow("Fyne Sidebar")
	window.SetIcon(logo)
	window.SetContent(demo(window))
	window.Resize(fyne.NewSize(1000, 700))
	window.ShowAndRun()
}

func demo(window fyne.Window) *sidebar.Sidebar {
	section := sectionTitle("Projects")

	view := sidebar.New(nil, nil)
	view.SetWidth(260)
	view.SetBreakpoint(700)

	view.SetContent(container.NewBorder(header(view), nil, nil, nil, page(view, section)))
	view.SetSideContent(sidePanel(view, section, window))

	return view
}

func header(view *sidebar.Sidebar) fyne.CanvasObject {
	menu := widget.NewButtonWithIcon("", theme.MenuIcon(), view.Toggle)
	menu.Importance = widget.LowImportance

	title := widget.NewLabelWithStyle("Fyne Sidebar", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText

	left := widget.NewButtonWithIcon("", theme.NavigateBackIcon(), func() {
		view.SetSide(sidebar.Left)
	})
	left.Importance = widget.LowImportance

	right := widget.NewButtonWithIcon("", theme.NavigateNextIcon(), func() {
		view.SetSide(sidebar.Right)
	})
	right.Importance = widget.LowImportance

	bar := container.NewBorder(nil, nil,
		container.NewHBox(menu, title),
		container.NewHBox(left, right),
		nil,
	)
	return container.NewPadded(bar)
}

func brand() fyne.CanvasObject {
	image := canvas.NewImageFromResource(logo)
	image.FillMode = canvas.ImageFillContain
	image.SetMinSize(fyne.NewSize(72, 72))

	title := widget.NewLabelWithStyle("Fyne Sidebar", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	title.SizeName = theme.SizeNameSubHeadingText

	versionLabel := widget.NewLabelWithStyle(version, fyne.TextAlignCenter, fyne.TextStyle{})
	versionLabel.SizeName = theme.SizeNameCaptionText

	return container.NewVBox(container.NewCenter(image), title, versionLabel)
}

func page(view *sidebar.Sidebar, section *widget.Label) fyne.CanvasObject {
	widthValue := widget.NewLabel("260")
	widthSlider := widget.NewSlider(160, 420)
	widthSlider.Step = 10
	widthSlider.Value = float64(view.Width())
	widthSlider.OnChanged = func(value float64) {
		widthValue.SetText(fmt.Sprintf("%.0f", value))
		view.SetWidth(float32(value))
	}

	breakpointValue := widget.NewLabel("700")
	breakpointSlider := widget.NewSlider(400, 1200)
	breakpointSlider.Step = 10
	breakpointSlider.Value = float64(view.Breakpoint())
	breakpointSlider.OnChanged = func(value float64) {
		breakpointValue.SetText(fmt.Sprintf("%.0f", value))
		view.SetBreakpoint(float32(value))
	}

	collapseCheck := widget.NewCheck("Collapse below the breakpoint", view.SetAutoCollapse)
	collapseCheck.SetChecked(view.AutoCollapse())
	swipeCheck := widget.NewCheck("Swipe from the edge to open", view.SetSwipeEnabled)
	swipeCheck.SetChecked(view.SwipeEnabled())

	hero := container.NewVBox(
		section,
		widget.NewLabel("Resize the window to collapse the sidebar."),
		widget.NewLabel("Swipe from the edge to reveal it slowly."),
		widget.NewLabel("Drag the dimmed content to close it."),
	)

	settings := container.NewVBox(
		heading("Settings"),
		settingRow("Panel width", widthValue, widthSlider),
		settingRow("Breakpoint", breakpointValue, breakpointSlider),
		collapseCheck,
		swipeCheck,
	)

	actions := container.NewVBox(
		heading("Actions"),
		widget.NewButton("Toggle the sidebar", view.Toggle),
		widget.NewButton("Collapse the sidebar", func() {
			view.SetCollapsed(true)
		}),
		widget.NewButton("Show the sidebar", func() {
			view.SetCollapsed(false)
		}),
	)

	content := container.NewVBox(
		hero,
		widget.NewSeparator(),
		settings,
		widget.NewSeparator(),
		actions,
	)
	return container.NewVScroll(container.NewPadded(content))
}

func sidePanel(view *sidebar.Sidebar, section *widget.Label, window fyne.Window) fyne.CanvasObject {
	search := widget.NewEntry()
	search.SetPlaceHolder("Search")

	header := container.NewVBox(
		container.NewPadded(brand()),
		container.NewPadded(search),
		widget.NewSeparator(),
	)

	buttons := make(map[string]*widget.Button)
	selectSection := func(name string) {
		for label, button := range buttons {
			if label == name {
				button.Importance = widget.MediumImportance
			} else {
				button.Importance = widget.LowImportance
			}
			button.Refresh()
		}
		section.SetText(name)
	}
	addItem := func(icon fyne.Resource, label string) *widget.Button {
		button := widget.NewButtonWithIcon(label, icon, func() {
			selectSection(label)
		})
		button.Alignment = widget.ButtonAlignLeading
		button.Importance = widget.LowImportance
		buttons[label] = button
		return button
	}

	animations := widget.NewCheck("Animate transitions", view.SetAnimationsEnabled)
	animations.SetChecked(view.AnimationsEnabled())

	menu := container.NewVBox(
		container.NewPadded(sectionLabel("WORKSPACE")),
		addItem(theme.HomeIcon(), "Home"),
		addItem(theme.FolderIcon(), "Projects"),
		addItem(theme.HistoryIcon(), "Activity"),
		container.NewPadded(sectionLabel("PREFERENCES")),
		addItem(theme.SettingsIcon(), "Settings"),
		container.NewPadded(animations),
	)
	selectSection("Projects")

	account := widget.NewButtonWithIcon("J. Doe", theme.AccountIcon(), func() {
		showAccount(window)
	})
	account.Alignment = widget.ButtonAlignLeading
	account.Importance = widget.LowImportance
	footer := container.NewVBox(
		widget.NewSeparator(),
		container.NewPadded(account),
	)

	return container.NewBorder(header, footer, nil, nil,
		view.NewSideScroll(container.NewPadded(menu)))
}

func showAccount(window fyne.Window) {
	avatar := canvas.NewImageFromResource(theme.AccountIcon())
	avatar.FillMode = canvas.ImageFillContain
	avatar.SetMinSize(fyne.NewSize(64, 64))

	name := widget.NewLabelWithStyle("J. Doe", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	email := widget.NewLabelWithStyle("j.doe@example.com", fyne.TextAlignCenter, fyne.TextStyle{})

	content := container.NewVBox(
		container.NewCenter(avatar),
		name,
		email,
	)
	dialog.ShowCustom("Account", "Close", content, window)
}

func heading(text string) fyne.CanvasObject {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.SizeName = theme.SizeNameSubHeadingText
	return label
}

func sectionTitle(text string) *widget.Label {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.SizeName = theme.SizeNameHeadingText
	return label
}

func sectionLabel(text string) *widget.Label {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.SizeName = theme.SizeNameCaptionText
	return label
}

func settingRow(label string, value fyne.CanvasObject, slider *widget.Slider) fyne.CanvasObject {
	return container.NewBorder(nil, nil, widget.NewLabel(label), value, slider)
}
