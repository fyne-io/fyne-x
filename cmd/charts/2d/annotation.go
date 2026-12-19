package main

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/charts"
)

// pointAnnotation draws a label and an arrow pointing at one sample of a
// chart, using Fyne canvas objects stacked over the chart. The position comes
// from Chart.DataPosition, so the annotation follows resizes and axis changes.
type pointAnnotation struct {
	widget.BaseWidget

	chart  *charts.Chart
	series int
	index  int
	label  string
}

func newPointAnnotation(chart *charts.Chart, series, index int, label string) *pointAnnotation {
	annotation := &pointAnnotation{
		chart:  chart,
		series: series,
		index:  index,
		label:  label,
	}
	annotation.ExtendBaseWidget(annotation)
	return annotation
}

func (a *pointAnnotation) CreateRenderer() fyne.WidgetRenderer {
	r := &pointAnnotationRenderer{
		a:     a,
		shaft: canvas.NewLine(color.Transparent),
		left:  canvas.NewLine(color.Transparent),
		right: canvas.NewLine(color.Transparent),
		dot:   canvas.NewCircle(color.Transparent),
		text:  canvas.NewText("", color.Transparent),
	}
	r.hide()
	return r
}

type pointAnnotationRenderer struct {
	a *pointAnnotation

	shaft *canvas.Line
	left  *canvas.Line
	right *canvas.Line
	dot   *canvas.Circle
	text  *canvas.Text
}

func (r *pointAnnotationRenderer) Layout(size fyne.Size) {
	point, ok := r.a.chart.DataPosition(r.a.series, r.a.index)
	if !ok {
		r.hide()
		return
	}

	accent := r.a.chart.Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	r.text.Text = r.a.label
	r.text.TextSize = theme.TextSize() - 2
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Color = accent
	textSize := r.text.MinSize()
	r.text.Resize(textSize)

	// Place the label near the point, flipping it when it would leave the chart.
	gap := float32(20)
	labelPos := fyne.NewPos(point.X+gap*2, point.Y-textSize.Height-gap)
	if labelPos.X+textSize.Width > size.Width-4 {
		labelPos.X = point.X - gap*2 - textSize.Width
	}
	if labelPos.Y < 4 {
		labelPos.Y = point.Y + gap
	}
	labelPos.X = clampFloat32(labelPos.X, 4, size.Width-4-textSize.Width)
	labelPos.Y = clampFloat32(labelPos.Y, 4, size.Height-4-textSize.Height)
	r.text.Move(labelPos)
	r.text.Show()

	// Draw the marker and an arrow from the label edge to the point.
	dotSize := float32(6)
	r.dot.FillColor = accent
	r.dot.StrokeColor = color.Transparent
	r.dot.Resize(fyne.NewSize(dotSize, dotSize))
	r.dot.Move(point.AddXY(-dotSize/2, -dotSize/2))
	r.dot.Show()

	tail := fyne.NewPos(
		clampFloat32(point.X, labelPos.X, labelPos.X+textSize.Width),
		clampFloat32(point.Y, labelPos.Y, labelPos.Y+textSize.Height),
	)
	dx, dy := float64(tail.X-point.X), float64(tail.Y-point.Y)
	length := math.Hypot(dx, dy)
	if length < 1 {
		r.hideLines()
	} else {
		angle := math.Atan2(dy, dx)
		head := math.Min(10, length*0.6)
		spread := 0.5
		leftEnd := fyne.NewPos(
			point.X+float32(head*math.Cos(angle-spread)),
			point.Y+float32(head*math.Sin(angle-spread)),
		)
		rightEnd := fyne.NewPos(
			point.X+float32(head*math.Cos(angle+spread)),
			point.Y+float32(head*math.Sin(angle+spread)),
		)
		r.setLine(r.shaft, point, tail, accent)
		r.setLine(r.left, point, leftEnd, accent)
		r.setLine(r.right, point, rightEnd, accent)
	}
	r.text.Refresh()
}

func (r *pointAnnotationRenderer) setLine(line *canvas.Line, from, to fyne.Position, col color.Color) {
	line.Position1 = from
	line.Position2 = to
	line.StrokeColor = col
	line.StrokeWidth = 1.5
	line.Show()
}

func (r *pointAnnotationRenderer) hide() {
	r.hideLines()
	r.dot.Hide()
	r.text.Hide()
}

func (r *pointAnnotationRenderer) hideLines() {
	r.shaft.Hide()
	r.left.Hide()
	r.right.Hide()
}

func (r *pointAnnotationRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 0)
}

func (r *pointAnnotationRenderer) Refresh() {
	r.Layout(r.a.Size())
}

func (r *pointAnnotationRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shaft, r.left, r.right, r.dot, r.text}
}

func (r *pointAnnotationRenderer) Destroy() {}

func clampFloat32(value, min, max float32) float32 {
	if max < min {
		max = min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
