package charts

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

// chartLegend draws the name and the color of each data series.
type chartLegend struct {
	box  *fyne.Container
	rows []legendRow
}

type legendRow struct {
	swatch *canvas.Rectangle
	label  *canvas.Text
	cached textMeasure
}

func newLegend() *chartLegend {
	return &chartLegend{box: container.NewWithoutLayout()}
}

// layout places the rows in the legend and returns the size it needs. The
// caller moves the box where it wants.
func (l *chartLegend) layout(names []string, colors []color.Color, textColor color.Color) fyne.Size {
	textSize := theme.TextSize() - 3
	width, height := float32(0), float32(0)

	for i, name := range names {
		row := l.row(i)

		size := row.cached.measure(row.label, name, textSize)
		row.label.Color = textColor
		row.label.Resize(size)
		row.label.Move(fyne.NewPos(16, float32(i)*(textSize+4)))
		row.label.Show()

		var swatchColor color.Color = color.Transparent
		if i < len(colors) {
			swatchColor = colors[i]
		}
		row.swatch.FillColor = swatchColor
		row.swatch.CornerRadius = 2
		row.swatch.Move(fyne.NewPos(0, float32(i)*(textSize+4)+textSize/2-4))
		row.swatch.Resize(fyne.NewSize(9, 9))
		row.swatch.Show()

		if w := 16 + size.Width; w > width {
			width = w
		}
		height = float32(i)*(textSize+4) + textSize
	}

	for i := len(names); i < len(l.rows); i++ {
		l.rows[i].swatch.Hide()
		l.rows[i].label.Hide()
	}

	if l.box.Visible() != (len(names) > 0) {
		if len(names) > 0 {
			l.box.Show()
		} else {
			l.box.Hide()
		}
	}
	return fyne.NewSize(width, height)
}

// place moves the legend so its top right corner is at the given position.
func (l *chartLegend) place(right, top float32) {
	size := l.box.Size()
	l.box.Move(fyne.NewPos(right-size.Width, top))
}

func (l *chartLegend) row(index int) *legendRow {
	for len(l.rows) <= index {
		row := legendRow{
			swatch: canvas.NewRectangle(color.Transparent),
			label:  canvas.NewText("", color.Transparent),
		}
		l.rows = append(l.rows, row)
		l.box.Add(row.swatch)
		l.box.Add(row.label)
	}
	return &l.rows[index]
}
