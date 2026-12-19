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

const (
	annotationPadX   = 8
	annotationPadY   = 5
	annotationMargin = 4
	annotationGap    = 16
)

// pointAnnotation draws a callout badge and a leader line to one sample of a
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
		bg:    canvas.NewRectangle(color.Transparent),
		dot:   canvas.NewCircle(color.Transparent),
		text:  canvas.NewText("", color.Transparent),
	}
	r.hide()
	return r
}

type pointAnnotationRenderer struct {
	a *pointAnnotation

	shaft *canvas.Line
	bg    *canvas.Rectangle
	dot   *canvas.Circle
	text  *canvas.Text
}

func (r *pointAnnotationRenderer) Layout(size fyne.Size) {
	point, ok := r.a.chart.DataPosition(r.a.series, r.a.index)
	if !ok {
		r.hide()
		return
	}

	th := r.a.chart.Theme()
	variant := fyne.CurrentApp().Settings().ThemeVariant()
	accent := th.Color(theme.ColorNamePrimary, variant)
	cardColor := th.Color(theme.ColorNameMenuBackground, variant)
	foreground := th.Color(theme.ColorNameForeground, variant)

	r.text.Text = r.a.label
	r.text.TextSize = theme.TextSize() - 2
	r.text.TextStyle = fyne.TextStyle{Bold: true}
	r.text.Color = foreground
	textSize := r.text.MinSize()
	r.text.Resize(textSize)

	labelSize := fyne.NewSize(textSize.Width+2*annotationPadX, textSize.Height+2*annotationPadY)
	labelPos := r.placeLabel(point, labelSize, size)

	r.bg.FillColor = cardColor
	r.bg.StrokeColor = accent
	r.bg.StrokeWidth = 1
	r.bg.CornerRadius = 6
	r.bg.Move(labelPos)
	r.bg.Resize(labelSize)
	r.bg.Show()

	r.text.Move(labelPos.AddXY(annotationPadX, annotationPadY))
	r.text.Show()

	// Draw the marker and a leader line from the nearest edge of the badge.
	dotSize := float32(10)
	r.dot.FillColor = accent
	r.dot.StrokeColor = cardColor
	r.dot.StrokeWidth = 2
	r.dot.Resize(fyne.NewSize(dotSize, dotSize))
	r.dot.Move(point.AddXY(-dotSize/2, -dotSize/2))
	r.dot.Show()

	tail := fyne.NewPos(
		clampFloat32(point.X, labelPos.X, labelPos.X+labelSize.Width),
		clampFloat32(point.Y, labelPos.Y, labelPos.Y+labelSize.Height),
	)
	dx, dy := float64(tail.X-point.X), float64(tail.Y-point.Y)
	if math.Hypot(dx, dy) < 1 {
		r.hideLine()
	} else {
		r.shaft.Position1 = point
		r.shaft.Position2 = tail
		r.shaft.StrokeColor = accent
		r.shaft.StrokeWidth = 2
		r.shaft.Show()
	}
	r.text.Refresh()
}

// annotationBar is the rectangle of one drawn bar, used to keep the label
// clear of the chart data.
type annotationBar struct {
	pos  fyne.Position
	size fyne.Size
}

func (b annotationBar) overlaps(pos fyne.Position, size fyne.Size, pad float32) bool {
	return pos.X < b.pos.X+b.size.Width+pad && pos.X+size.Width > b.pos.X-pad &&
		pos.Y < b.pos.Y+b.size.Height+pad && pos.Y+size.Height > b.pos.Y-pad
}

// barRects returns the rectangles of the bars of the chart, probing the series
// index beyond Series() for the histogram bins.
//
// TODO: read the drawn bar rectangles in one pass instead of probing DataRect
// for every series and index, which becomes quadratic with many bars.
func (r *pointAnnotationRenderer) barRects() []annotationBar {
	series := r.a.chart.Series()
	var bars []annotationBar
	for seriesIndex := 0; seriesIndex <= len(series); seriesIndex++ {
		for index := 0; ; index++ {
			pos, size, ok := r.a.chart.DataRect(seriesIndex, index)
			if !ok {
				break
			}
			bars = append(bars, annotationBar{pos: pos, size: size})
		}
	}
	return bars
}

// placeLabel finds a position for the badge near the point without covering a
// bar when possible. It prefers the space above the point, then the sides of
// the target bar, and only falls back to the space below.
func (r *pointAnnotationRenderer) placeLabel(point fyne.Position, labelSize, size fyne.Size) fyne.Position {
	const (
		margin float32 = annotationMargin
		gap    float32 = annotationGap
		barPad float32 = 2
	)
	bars := r.barRects()
	maxX := size.Width - margin - labelSize.Width
	if maxX < margin {
		maxX = margin
	}
	maxY := size.Height - margin - labelSize.Height
	if maxY < margin {
		maxY = margin
	}
	valid := func(pos fyne.Position) bool {
		if pos.X < margin-0.01 || pos.Y < margin-0.01 || pos.X > maxX+0.01 || pos.Y > maxY+0.01 {
			return false
		}
		for _, bar := range bars {
			if bar.overlaps(pos, labelSize, barPad) {
				return false
			}
		}
		return true
	}
	try := func(pos fyne.Position) (fyne.Position, bool) {
		pos.X = clampFloat32(pos.X, margin, maxX)
		pos.Y = clampFloat32(pos.Y, margin, maxY)
		return pos, valid(pos)
	}

	// try above the point, pushing the badge above any bar it would cover
	baseY := point.Y - labelSize.Height - gap
	for _, x := range []float32{
		clampFloat32(point.X-labelSize.Width/2, margin, maxX),
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.X-gap-labelSize.Width, margin, maxX),
	} {
		pos := fyne.NewPos(x, baseY)
		for pos.Y >= margin {
			moved := false
			for _, bar := range bars {
				if bar.overlaps(pos, labelSize, barPad) {
					if nextY := bar.pos.Y - labelSize.Height - barPad; nextY < pos.Y {
						pos.Y = nextY
						moved = true
					}
				}
			}
			if !moved {
				if valid(pos) {
					return pos
				}
				break
			}
		}
	}

	// try beside the target bar, which handles a stacked peak touching the top
	// of the plot where there is no room above the point
	if ownPos, ownSize, ok := r.a.chart.DataRect(r.a.series, r.a.index); ok {
		ys := []float32{
			clampFloat32(point.Y+gap, margin, maxY),
			clampFloat32(point.Y-labelSize.Height/2, margin, maxY),
			clampFloat32(point.Y-labelSize.Height-gap, margin, maxY),
		}
		xs := []float32{
			ownPos.X - gap - labelSize.Width,
			ownPos.X + ownSize.Width + gap,
		}
		for _, y := range ys {
			for _, x := range xs {
				if pos, ok := try(fyne.NewPos(x, y)); ok {
					return pos
				}
			}
		}
	}

	// otherwise try below the point, pushing the badge under the bars
	for _, x := range []float32{
		clampFloat32(point.X-labelSize.Width/2, margin, maxX),
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.X-gap-labelSize.Width, margin, maxX),
	} {
		pos := fyne.NewPos(x, point.Y+gap)
		for pos.Y+labelSize.Height <= size.Height-margin {
			moved := false
			for _, bar := range bars {
				if bar.overlaps(pos, labelSize, barPad) {
					if nextY := bar.pos.Y + bar.size.Height + barPad; nextY > pos.Y {
						pos.Y = nextY
						moved = true
					}
				}
			}
			if !moved {
				if valid(pos) {
					return pos
				}
				break
			}
		}
	}

	return fyne.NewPos(
		clampFloat32(point.X+gap, margin, maxX),
		clampFloat32(point.Y-labelSize.Height-gap, margin, maxY),
	)
}

func (r *pointAnnotationRenderer) hide() {
	r.hideLine()
	r.bg.Hide()
	r.dot.Hide()
	r.text.Hide()
}

func (r *pointAnnotationRenderer) hideLine() {
	r.shaft.Hide()
}

func (r *pointAnnotationRenderer) MinSize() fyne.Size {
	return fyne.NewSize(0, 0)
}

func (r *pointAnnotationRenderer) Refresh() {
	r.Layout(r.a.Size())
}

func (r *pointAnnotationRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.shaft, r.bg, r.text, r.dot}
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
