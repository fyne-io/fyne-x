package main

import (
	"fmt"
	"image/color"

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
	w := a.NewWindow("Adwaita theme kitchen sink")
	w.Resize(fyne.NewSize(760, 820))

	light := theme.VariantLight
	dark := theme.VariantDark
	variants := map[string]*fyne.ThemeVariant{
		"System": nil,
		"Light":  &light,
		"Dark":   &dark,
	}

	infinite := widget.NewProgressBarInfinite()
	// Fyne does not update the colors of a running infinite progress bar when
	// the theme changes, so stop it, refresh it and start it again.
	restartInfinite := func() {
		infinite.Stop()
		infinite.Refresh()
		infinite.Start()
	}

	variant := widget.NewRadioGroup([]string{"System", "Light", "Dark"}, func(value string) {
		a.Settings().SetTheme(variantTheme{Theme: adwaitatheme.AdwaitaTheme(), variant: variants[value]})
		restartInfinite()
	})
	variant.Horizontal = true
	variant.SetSelected("System")

	header := container.NewVBox(
		widget.NewLabelWithStyle("Adwaita theme", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		variant,
		widget.NewSeparator(),
	)

	w.SetContent(container.NewBorder(header, nil, nil, nil, container.NewVScroll(kitchenSink(w, infinite))))
	w.ShowAndRun()
}

// kitchenSink builds a page with the main Fyne widgets to see the theme.
func kitchenSink(w fyne.Window, infinite *widget.ProgressBarInfinite) fyne.CanvasObject {
	return container.NewVBox(
		buttonsSection(w),
		inputsSection(),
		selectionSection(infinite),
		iconsSection(),
		collectionsSection(),
		contentSection(),
		dialogsSection(w),
		canvasSection(),
	)
}

func buttonsSection(w fyne.Window) fyne.CanvasObject {
	normal := widget.NewButton("Normal button", func() {})
	disabled := widget.NewButton("Disabled button", func() {})
	disabled.Disable()

	important := widget.NewButton("Important button", func() {})
	important.Importance = widget.HighImportance
	danger := widget.NewButton("Danger button", func() {})
	danger.Importance = widget.DangerImportance

	toolbar := widget.NewToolbar(
		widget.NewToolbarAction(theme.Icon(theme.IconNameContentAdd), func() {}),
		widget.NewToolbarAction(theme.Icon(theme.IconNameContentCopy), func() {}),
		widget.NewToolbarAction(theme.Icon(theme.IconNameContentPaste), func() {}),
		widget.NewToolbarSeparator(),
		widget.NewToolbarAction(theme.Icon(theme.IconNameDelete), func() {}),
		widget.NewToolbarSpacer(),
		widget.NewToolbarAction(theme.Icon(theme.IconNameSearch), func() {}),
		widget.NewToolbarAction(theme.Icon(theme.IconNameSettings), func() {}),
	)

	card := widget.NewCard("A card", "with a subtitle", widget.NewLabel(
		"Cards group some content with a title and a subtitle."))

	return section("Buttons and toolbar",
		container.NewGridWithColumns(2, normal, disabled),
		container.NewGridWithColumns(2, important, danger),
		toolbar,
		card,
	)
}

func inputsSection() fyne.CanvasObject {
	entry := widget.NewEntry()
	entry.SetPlaceHolder("Placeholder text")

	disabled := widget.NewEntry()
	disabled.SetText("Disabled entry")
	disabled.Disable()

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Password")

	selectWidget := widget.NewSelect([]string{"First item", "Second item", "Third item"}, nil)
	selectWidget.SetSelected("Second item")

	selectEntry := widget.NewSelectEntry([]string{"First item", "Second item", "Third item"})
	selectEntry.SetPlaceHolder("Select or type a value")

	multiline := widget.NewMultiLineEntry()
	multiline.SetText("A multiline entry\nwith some text inside")
	multiline.SetMinRowsVisible(2)

	return section("Inputs", entry, disabled, password,
		container.NewGridWithColumns(2, selectWidget, selectEntry), multiline)
}

func selectionSection(infinite *widget.ProgressBarInfinite) fyne.CanvasObject {
	unchecked := widget.NewCheck("Unchecked", nil)
	checked := widget.NewCheck("Checked", nil)
	checked.SetChecked(true)
	partial := widget.NewCheck("Partial", nil)
	partial.SetChecked(true)
	partial.Partial = true

	radio := widget.NewRadioGroup([]string{"First choice", "Second choice", "Third choice"}, nil)
	radio.SetSelected("Second choice")

	slider := widget.NewSlider(0, 100)
	slider.SetValue(60)
	progress := widget.NewProgressBar()
	progress.SetValue(0.6)

	return section("Selection",
		container.NewGridWithColumns(3, unchecked, checked, partial),
		radio,
		slider,
		progress,
		infinite,
	)
}

// iconsSection shows some theme icons, including the ones the Adwaita theme
// provides itself.
func iconsSection() fyne.CanvasObject {
	names := []fyne.ThemeIconName{
		theme.IconNameWindowClose, theme.IconNameWindowMaximize, theme.IconNameWindowMinimize,
		theme.IconNameCancel, theme.IconNameConfirm, theme.IconNameDelete,
		theme.IconNameCalendar, theme.IconNameDesktop, theme.IconNameHistory,
		theme.IconNameBrokenImage, theme.IconNameCheckButtonPartial,
		theme.IconNameHome, theme.IconNameFolder, theme.IconNameSearch,
		theme.IconNameSettings, theme.IconNameHelp, theme.IconNameInfo,
		theme.IconNameWarning, theme.IconNameError, theme.IconNameAccount,
	}

	items := make([]fyne.CanvasObject, 0, len(names))
	for _, name := range names {
		label := widget.NewLabelWithStyle(string(name), fyne.TextAlignCenter, fyne.TextStyle{})
		items = append(items, container.NewVBox(
			container.NewCenter(widget.NewIcon(theme.Icon(name))),
			label,
		))
	}

	return section("Icons", container.NewGridWrap(fyne.NewSize(120, 64), items...))
}

func collectionsSection() fyne.CanvasObject {
	list := widget.NewList(
		func() int { return 50 },
		func() fyne.CanvasObject { return widget.NewLabel("item") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(fmt.Sprintf("List item %d", id+1))
		},
	)

	table := widget.NewTable(
		func() (int, int) { return 20, 4 },
		func() fyne.CanvasObject { return widget.NewLabel("cell") },
		func(id widget.TableCellID, cell fyne.CanvasObject) {
			cell.(*widget.Label).SetText(fmt.Sprintf("cell %d/%d", id.Row+1, id.Col+1))
		},
	)

	return section("Collections",
		container.NewGridWithColumns(2,
			container.NewGridWrap(fyne.NewSize(350, 180), list),
			container.NewGridWrap(fyne.NewSize(350, 180), table),
		),
	)
}

func contentSection() fyne.CanvasObject {
	markdown := widget.NewRichTextFromMarkdown(
		"# Markdown title\n\nSome **bold** text, some *italic* text and a [link](https://fyne.io).")

	grid := widget.NewTextGridFromString("Name\tValue\nalpha\t42\nbeta\t7")

	accordion := widget.NewAccordion(
		widget.NewAccordionItem("First item", widget.NewLabel("Content of the first item")),
		widget.NewAccordionItem("Second item", widget.NewLabel("Content of the second item")),
	)

	link := widget.NewHyperlink("A hyperlink", nil)

	return section("Content", markdown, grid, accordion, link)
}

func dialogsSection(w fyne.Window) fyne.CanvasObject {
	info := widget.NewButton("Information dialog", func() {
		dialog.ShowInformation("Information", "This is an information dialog", w)
	})
	confirm := widget.NewButton("Confirm dialog", func() {
		dialog.ShowConfirm("Confirm", "Do you want to continue?", func(ok bool) {}, w)
	})
	custom := widget.NewButton("Custom dialog", func() {
		dialog.ShowCustom("Custom", "Close", widget.NewLabel("Any content here"), w)
	})

	return section("Dialogs", container.NewGridWithColumns(3, info, confirm, custom))
}

func canvasSection() fyne.CanvasObject {
	rect := canvas.NewRectangle(theme.Color(theme.ColorNamePrimary))
	circle := canvas.NewCircle(theme.Color(theme.ColorNameSuccess))
	line := canvas.NewLine(theme.Color(theme.ColorNameWarning))
	line.StrokeWidth = 3
	text := canvas.NewText("Canvas text", theme.Color(theme.ColorNameForeground))
	text.TextSize = theme.TextSize()

	return section("Canvas objects", container.NewHBox(
		container.NewGridWrap(fyne.NewSize(80, 40), rect),
		container.NewGridWrap(fyne.NewSize(40, 40), circle),
		container.NewCenter(line),
		text,
	))
}

func section(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	content := append([]fyne.CanvasObject{head, widget.NewSeparator()}, objects...)
	return container.NewVBox(append(content, widget.NewLabel(""))...)
}
