package main

import (
	"fmt"
	"image/color"
	"log"
	"os"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	xfynetheme "fyne.io/x/fyne/theme"
)

//go:generate go run ./themes_generator.go
//go:generate go run -tags wayland . -themes-docs

// themeOption describes an option accepted by a theme constructor.
type themeOption struct {
	Name string
	Doc  string
	Args string
}

// themeChoice is one theme listed in the sidebar.
type themeChoice struct {
	Name     string
	Function string
	Options  []themeOption
	New      func() fyne.Theme
}

// variantTheme forces the light or dark variant of a theme. The application
// variant is used when no variant is forced.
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
	if len(os.Args) > 1 && os.Args[1] == "-themes-docs" {
		if err := writeThemesDocs(); err != nil {
			log.Fatal(err)
		}
		return
	}

	a := app.NewWithID("io.fyne.x.demo.theme")
	w := a.NewWindow("Theme demo")
	w.Resize(fyne.NewSize(1040, 860))
	w.SetContent(themeDemoContent(a, w))
	w.ShowAndRun()
}

func themeDemoContent(a fyne.App, w fyne.Window) fyne.CanvasObject {
	light := theme.VariantLight
	dark := theme.VariantDark
	variants := map[string]*fyne.ThemeVariant{
		"System": nil,
		"Light":  &light,
		"Dark":   &dark,
	}
	themes := make(map[string]func() fyne.Theme, len(availableThemes))
	for _, item := range availableThemes {
		themes[item.Name] = item.New
	}

	infinite := widget.NewProgressBarInfinite()
	// Fyne does not update the colors of a running infinite progress bar when
	// the theme changes, so stop it, refresh it and start it again.
	restartInfinite := func() {
		infinite.Stop()
		infinite.Refresh()
		infinite.Start()
	}
	body, refreshCanvas := kitchenSink(w, infinite)

	variantChoice := widget.NewRadioGroup([]string{"System", "Light", "Dark"}, nil)
	variantChoice.Horizontal = true
	variantChoice.SetSelected("System")

	selectedTheme := "Default"
	usePortalAccent := true
	var accentCheck *widget.Check
	applyTheme := func() {
		var base fyne.Theme
		if selectedTheme == "Adwaita" && usePortalAccent {
			base = xfynetheme.AdwaitaTheme(xfynetheme.WithPortalAccentColor())
		} else {
			factory := themes[selectedTheme]
			if factory == nil {
				factory = theme.DefaultTheme
			}
			base = factory()
		}
		selected := variantTheme{Theme: base, variant: variants[variantChoice.Selected]}
		a.Settings().SetTheme(selected)
		refreshCanvas(selected)
		restartInfinite()
		if accentCheck != nil {
			if selectedTheme == "Adwaita" {
				accentCheck.Show()
			} else {
				accentCheck.Hide()
			}
		}
	}
	variantChoice.OnChanged = func(string) { applyTheme() }
	accentCheck = widget.NewCheck("Use desktop accent color", func(checked bool) {
		usePortalAccent = checked
		applyTheme()
	})
	accentCheck.SetChecked(true)

	themeList := widget.NewList(
		func() int { return len(availableThemes) },
		func() fyne.CanvasObject { return widget.NewLabel("theme") },
		func(id widget.ListItemID, item fyne.CanvasObject) {
			item.(*widget.Label).SetText(availableThemes[id].Name)
		},
	)
	for index, item := range availableThemes {
		if item.Name == selectedTheme {
			themeList.Select(index)
			break
		}
	}
	themeList.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(availableThemes) {
			return
		}
		selectedTheme = availableThemes[id].Name
		applyTheme()
	}
	applyTheme()

	sidebar := container.NewBorder(container.NewPadded(widget.NewLabelWithStyle(
		"Themes", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})), nil, nil, nil, themeList)
	header := container.NewVBox(
		widget.NewLabelWithStyle("Theme demo", fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		container.NewCenter(container.NewHBox(widget.NewLabel("Variant"), variantChoice)),
		container.NewCenter(accentCheck),
		widget.NewSeparator(),
	)
	split := container.NewHSplit(sidebar, container.NewBorder(header, nil, nil, nil, container.NewVScroll(body)))
	split.SetOffset(0.2)
	return split
}

// kitchenSink builds a page with the main Fyne widgets to see the theme.
func kitchenSink(w fyne.Window, infinite *widget.ProgressBarInfinite) (fyne.CanvasObject, func(fyne.Theme)) {
	buttons, refreshButtons := buttonsSection(w)
	icons, refreshIcons := iconsSection()
	canvasObjects, refreshCanvas := canvasSection()
	content := container.NewVBox(
		buttons,
		inputsSection(),
		selectionSection(infinite),
		icons,
		collectionsSection(),
		contentSection(),
		dialogsSection(w),
		canvasObjects,
	)
	refresh := func(th fyne.Theme) {
		refreshButtons(th)
		refreshIcons(th)
		refreshCanvas(th)
	}
	return content, refresh
}

func buttonsSection(w fyne.Window) (fyne.CanvasObject, func(fyne.Theme)) {
	normal := widget.NewButton("Normal button", func() {})
	disabled := widget.NewButton("Disabled button", func() {})
	disabled.Disable()

	important := widget.NewButton("Important button", func() {})
	important.Importance = widget.HighImportance
	danger := widget.NewButton("Danger button", func() {})
	danger.Importance = widget.DangerImportance

	addAction := widget.NewToolbarAction(theme.Icon(theme.IconNameContentAdd), func() {})
	copyAction := widget.NewToolbarAction(theme.Icon(theme.IconNameContentCopy), func() {})
	pasteAction := widget.NewToolbarAction(theme.Icon(theme.IconNameContentPaste), func() {})
	deleteAction := widget.NewToolbarAction(theme.Icon(theme.IconNameDelete), func() {})
	searchAction := widget.NewToolbarAction(theme.Icon(theme.IconNameSearch), func() {})
	settingsAction := widget.NewToolbarAction(theme.Icon(theme.IconNameSettings), func() {})
	toolbar := widget.NewToolbar(
		addAction,
		copyAction,
		pasteAction,
		widget.NewToolbarSeparator(),
		deleteAction,
		widget.NewToolbarSpacer(),
		searchAction,
		settingsAction,
	)

	card := widget.NewCard("A card", "with a subtitle", widget.NewLabel(
		"Cards group some content with a title and a subtitle."))

	refresh := func(th fyne.Theme) {
		addAction.SetIcon(th.Icon(theme.IconNameContentAdd))
		copyAction.SetIcon(th.Icon(theme.IconNameContentCopy))
		pasteAction.SetIcon(th.Icon(theme.IconNameContentPaste))
		deleteAction.SetIcon(th.Icon(theme.IconNameDelete))
		searchAction.SetIcon(th.Icon(theme.IconNameSearch))
		settingsAction.SetIcon(th.Icon(theme.IconNameSettings))
	}

	return section("Buttons and toolbar",
		container.NewGridWithColumns(2, normal, disabled),
		container.NewGridWithColumns(2, important, danger),
		toolbar,
		card,
	), refresh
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

// iconsSection shows all the icons provided by the Fyne theme, including the
// ones the Adwaita theme replaces.
func iconsSection() (fyne.CanvasObject, func(fyne.Theme)) {
	names := []fyne.ThemeIconName{
		theme.IconNameCancel,
		theme.IconNameConfirm,
		theme.IconNameDelete,
		theme.IconNameSearch,
		theme.IconNameSearchReplace,
		theme.IconNameMenu,
		theme.IconNameMenuExpand,
		theme.IconNameCheckButton,
		theme.IconNameCheckButtonChecked,
		theme.IconNameCheckButtonFill,
		theme.IconNameCheckButtonPartial,
		theme.IconNameRadioButton,
		theme.IconNameRadioButtonChecked,
		theme.IconNameRadioButtonFill,
		theme.IconNameColorAchromatic,
		theme.IconNameColorChromatic,
		theme.IconNameColorPalette,
		theme.IconNameContentAdd,
		theme.IconNameContentRemove,
		theme.IconNameContentCut,
		theme.IconNameContentCopy,
		theme.IconNameContentPaste,
		theme.IconNameContentClear,
		theme.IconNameContentRedo,
		theme.IconNameContentUndo,
		theme.IconNameInfo,
		theme.IconNameQuestion,
		theme.IconNameWarning,
		theme.IconNameError,
		theme.IconNameBrokenImage,
		theme.IconNameDocument,
		theme.IconNameDocumentCreate,
		theme.IconNameDocumentPrint,
		theme.IconNameDocumentSave,
		theme.IconNameDragCornerIndicator,
		theme.IconNameMoreHorizontal,
		theme.IconNameMoreVertical,
		theme.IconNameMailAttachment,
		theme.IconNameMailCompose,
		theme.IconNameMailForward,
		theme.IconNameMailReply,
		theme.IconNameMailReplyAll,
		theme.IconNameMailSend,
		theme.IconNameMediaMusic,
		theme.IconNameMediaPhoto,
		theme.IconNameMediaVideo,
		theme.IconNameMediaFastForward,
		theme.IconNameMediaFastRewind,
		theme.IconNameMediaPause,
		theme.IconNameMediaPlay,
		theme.IconNameMediaRecord,
		theme.IconNameMediaReplay,
		theme.IconNameMediaSkipNext,
		theme.IconNameMediaSkipPrevious,
		theme.IconNameMediaStop,
		theme.IconNameMoveDown,
		theme.IconNameMoveUp,
		theme.IconNameNavigateBack,
		theme.IconNameNavigateNext,
		theme.IconNameArrowDropDown,
		theme.IconNameArrowDropUp,
		theme.IconNameFile,
		theme.IconNameFileApplication,
		theme.IconNameFileAudio,
		theme.IconNameFileImage,
		theme.IconNameFileText,
		theme.IconNameFileVideo,
		theme.IconNameFolder,
		theme.IconNameFolderNew,
		theme.IconNameFolderOpen,
		theme.IconNameHelp,
		theme.IconNameHistory,
		theme.IconNameHome,
		theme.IconNameSettings,
		theme.IconNameStorage,
		theme.IconNameUpload,
		theme.IconNameViewFullScreen,
		theme.IconNameViewRefresh,
		theme.IconNameViewZoomFit,
		theme.IconNameViewZoomIn,
		theme.IconNameViewZoomOut,
		theme.IconNameViewRestore,
		theme.IconNameVisibility,
		theme.IconNameVisibilityOff,
		theme.IconNameVolumeDown,
		theme.IconNameVolumeMute,
		theme.IconNameVolumeUp,
		theme.IconNameDownload,
		theme.IconNameComputer,
		theme.IconNameDesktop,
		theme.IconNameAccount,
		theme.IconNameCalendar,
		theme.IconNameLogin,
		theme.IconNameLogout,
		theme.IconNameList,
		theme.IconNameGrid,
		theme.IconNameWindowClose,
		theme.IconNameWindowMaximize,
		theme.IconNameWindowMinimize,
	}

	items := make([]fyne.CanvasObject, 0, len(names))
	iconWidgets := make([]*widget.Icon, 0, len(names))
	for _, name := range names {
		label := widget.NewLabelWithStyle(
			strings.TrimPrefix(string(name), "iconName"), fyne.TextAlignCenter, fyne.TextStyle{})
		label.SizeName = theme.SizeNameCaptionText
		label.Truncation = fyne.TextTruncateEllipsis
		icon := widget.NewIcon(theme.Icon(name))
		iconWidgets = append(iconWidgets, icon)
		items = append(items, container.NewVBox(
			container.NewCenter(icon),
			label,
		))
	}

	refresh := func(th fyne.Theme) {
		for i, name := range names {
			iconWidgets[i].SetResource(th.Icon(name))
		}
	}
	return section("Icons", container.NewGridWrap(fyne.NewSize(150, 64), items...)), refresh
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
	for col := 0; col < 4; col++ {
		table.SetColumnWidth(col, 80)
	}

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

func canvasSection() (fyne.CanvasObject, func(fyne.Theme)) {
	rect := canvas.NewRectangle(color.Transparent)
	circle := canvas.NewCircle(color.Transparent)
	line := canvas.NewLine(color.Transparent)
	line.StrokeWidth = 3
	text := canvas.NewText("Canvas text", color.Transparent)
	text.TextSize = theme.TextSize()

	refresh := func(th fyne.Theme) {
		variant := fyne.CurrentApp().Settings().ThemeVariant()
		rect.FillColor = th.Color(theme.ColorNamePrimary, variant)
		circle.FillColor = th.Color(theme.ColorNameSuccess, variant)
		line.StrokeColor = th.Color(theme.ColorNameWarning, variant)
		text.Color = th.Color(theme.ColorNameForeground, variant)
		rect.Refresh()
		circle.Refresh()
		line.Refresh()
		text.Refresh()
	}

	content := section("Canvas objects", container.NewHBox(
		container.NewGridWrap(fyne.NewSize(80, 40), rect),
		container.NewGridWrap(fyne.NewSize(40, 40), circle),
		container.NewCenter(line),
		text,
	))
	return content, refresh
}

func section(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	head := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	content := append([]fyne.CanvasObject{head, widget.NewSeparator()}, objects...)
	return container.NewVBox(append(content, widget.NewLabel(""))...)
}
