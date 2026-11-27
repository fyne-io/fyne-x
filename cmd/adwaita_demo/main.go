package main

import (
	"fmt"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	adwaitatheme "fyne.io/x/fyne/theme"
)

// variantTheme forces the light or dark variant of the Adwaita theme, the
// application variant is used when no variant is forced.
type variantTheme struct {
	fyne.Theme
	variant *fyne.ThemeVariant
}

func (t variantTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	if t.variant != nil {
		variant = *t.variant
	}
	return t.Theme.Color(name, variant)
}

func main() {
	a := app.NewWithID("io.fyne.x.demo.adwaita")
	w := a.NewWindow("Adwaita theme demo")
	w.Resize(fyne.NewSize(720, 620))

	light := theme.VariantLight
	dark := theme.VariantDark
	variants := map[string]*fyne.ThemeVariant{
		"System": nil,
		"Light":  &light,
		"Dark":   &dark,
	}

	variant := widget.NewRadioGroup([]string{"System", "Light", "Dark"}, func(value string) {
		a.Settings().SetTheme(variantTheme{Theme: adwaitatheme.AdwaitaTheme(), variant: variants[value]})
	})
	variant.Horizontal = true
	variant.SetSelected("System")

	w.SetContent(container.NewBorder(
		container.NewVBox(
			widget.NewLabelWithStyle("Adwaita theme", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
			variant,
			widget.NewSeparator(),
		),
		nil, nil, nil,
		container.NewVScroll(demoContent(w)),
	))

	w.ShowAndRun()
}

func demoContent(w fyne.Window) fyne.CanvasObject {
	normal := widget.NewButton("Normal button", func() {})
	important := widget.NewButton("Important button", func() {})
	important.Importance = widget.HighImportance
	danger := widget.NewButton("Danger button", func() {
		dialog.ShowError(fmt.Errorf("something went wrong"), w)
	})
	danger.Importance = widget.DangerImportance

	disabledButton := widget.NewButton("Disabled button", func() {})
	disabledButton.Disable()

	entry := widget.NewEntry()
	entry.SetPlaceHolder("Placeholder text")

	entryDisabled := widget.NewEntry()
	entryDisabled.SetText("Disabled entry")
	entryDisabled.Disable()

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Password")

	multiline := widget.NewMultiLineEntry()
	multiline.SetText("A multiline entry\nwith some text inside")

	selectWidget := widget.NewSelect([]string{"First item", "Second item", "Third item"}, nil)
	selectWidget.SetSelected("Second item")

	unchecked := widget.NewCheck("Unchecked", nil)
	checked := widget.NewCheck("Checked", nil)
	checked.SetChecked(true)
	partial := widget.NewCheck("Partial", nil)
	partial.SetChecked(true)
	partial.Partial = true

	radio := widget.NewRadioGroup([]string{"First choice", "Second choice"}, nil)
	radio.SetSelected("Second choice")

	slider := widget.NewSlider(0, 100)
	slider.SetValue(60)
	progress := widget.NewProgressBar()
	progress.SetValue(0.6)

	link := widget.NewHyperlink("A hyperlink", nil)
	link.OnTapped = func() {
		dialog.ShowInformation("Hyperlink", "You tapped the link", w)
	}

	tabs := container.NewAppTabs(
		container.NewTabItem("List", widget.NewList(
			func() int { return 20 },
			func() fyne.CanvasObject { return widget.NewLabel("item") },
			func(id widget.ListItemID, item fyne.CanvasObject) {
				item.(*widget.Label).SetText("List item " + strconv.Itoa(id+1))
			},
		)),
		container.NewTabItem("Table", widget.NewTable(
			func() (int, int) { return 5, 3 },
			func() fyne.CanvasObject { return widget.NewLabel("cell") },
			func(id widget.TableCellID, cell fyne.CanvasObject) {
				cell.(*widget.Label).SetText("cell " + strconv.Itoa(id.Row+1) + "/" + strconv.Itoa(id.Col+1))
			},
		)),
	)

	text := canvas.NewText("Raw canvas text", theme.Color(theme.ColorNameForeground))
	text.TextSize = theme.TextSize()

	return container.NewVBox(
		widget.NewLabelWithStyle("Buttons", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(2, normal, important),
		container.NewGridWithColumns(2, danger, disabledButton),

		widget.NewLabelWithStyle("Inputs", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		entry,
		entryDisabled,
		password,
		selectWidget,
		multiline,

		widget.NewLabelWithStyle("Selection", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		container.NewGridWithColumns(3, unchecked, checked, partial),
		radio,
		slider,
		progress,

		widget.NewLabelWithStyle("Others", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		link,
		text,
		tabs,
	)
}
