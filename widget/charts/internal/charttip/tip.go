// Package charttip draws a small tooltip for the chart widgets. It is internal:
// the charts and charts3d packages share it, so both look the same.
package charttip

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

const (
	padding = 8
	gap     = 16
	dotSize = 8
)

// Tip is a small box with a colored dot and a text, shown next to the pointer.
type Tip struct {
	box    *fyne.Container
	bg     *canvas.Rectangle
	dot    *canvas.Circle
	label  *canvas.Text
	target fyne.CanvasObject
}

// New creates a hidden tooltip. The colors are set when it is shown, so the
// widget can be created before the application is started.
func New() *Tip {
	t := &Tip{
		bg:    canvas.NewRectangle(color.Transparent),
		dot:   canvas.NewCircle(color.Transparent),
		label: canvas.NewText("", color.Transparent),
	}
	t.dot.Hide()
	t.box = container.NewWithoutLayout(t.bg, t.dot, t.label)
	t.box.Hide()
	return t
}

// Object returns the canvas object of the tooltip, to add to an overlay.
func (t *Tip) Object() fyne.CanvasObject {
	return t.box
}

// SetRefreshTarget sets the object to refresh when the tooltip is shown or
// hidden. Refreshing the tooltip alone does not always repaint it, because the
// container that holds it caches its children: refreshing the overlay works.
func (t *Tip) SetRefreshTarget(obj fyne.CanvasObject) {
	t.target = obj
}

// refresh repaints the tooltip, through its container when possible.
func (t *Tip) refresh() {
	if t.target != nil {
		canvas.Refresh(t.target)
		return
	}
	canvas.Refresh(t.box)
}

// Show displays the tooltip next to the pointer, inside the given size. The dot
// takes the color of the value, and is hidden when the color is nil.
func (t *Tip) Show(text string, dotColor color.Color, pointer fyne.Position, size fyne.Size) {
	settings := fyne.CurrentApp().Settings()
	th := settings.Theme()
	variant := settings.ThemeVariant()

	t.bg.FillColor = th.Color(theme.ColorNameMenuBackground, variant)
	t.bg.StrokeColor = th.Color(theme.ColorNameSeparator, variant)
	t.bg.StrokeWidth = 1
	t.bg.CornerRadius = 5

	t.label.Color = th.Color(theme.ColorNameForeground, variant)
	t.label.TextSize = theme.TextSize() - 2
	t.label.Text = text

	labelSize := t.label.MinSize()
	width := labelSize.Width + 2*padding
	height := labelSize.Height + 2*padding

	t.dot.Show()
	if dotColor == nil {
		t.dot.Hide()
	} else {
		t.dot.FillColor = dotColor
		t.dot.Resize(fyne.NewSize(dotSize, dotSize))
		t.dot.Move(fyne.NewPos(padding, (height-dotSize)/2))
		width += dotSize + padding/2
	}

	t.bg.Resize(fyne.NewSize(width, height))
	t.label.Resize(labelSize)
	t.label.Move(fyne.NewPos(padding, padding))
	if t.dot.Visible() {
		t.label.Move(fyne.NewPos(padding+dotSize+padding/2, padding))
	}

	t.box.Resize(fyne.NewSize(width, height))

	// place the tooltip below and on the right of the pointer, and flip it to
	// stay inside the widget near the edges
	x := pointer.X + gap
	y := pointer.Y + gap
	if x+width > size.Width {
		x = pointer.X - width - gap
	}
	if y+height > size.Height {
		y = pointer.Y - height - gap
	}
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	t.box.Move(fyne.NewPos(x, y))

	t.box.Show()
	t.refresh()
}

// Hide hides the tooltip.
func (t *Tip) Hide() {
	if !t.box.Visible() {
		return
	}
	t.box.Hide()
	t.refresh()
}
