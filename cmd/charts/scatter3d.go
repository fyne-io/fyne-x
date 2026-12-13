package main

import (
	"image"
	"image/color"
	"math"
	"math/rand"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/srwiley/rasterx"
)

// point3 is a point in the 3D space of the scatter chart.
type point3 struct {
	X, Y, Z float64
}

// scatter3dGroup is a cloud of points drawn with the same color.
type scatter3dGroup struct {
	name   string
	color  color.Color
	points []point3
}

// scatter3d is a small pseudo 3D scatter plot. Drag to rotate, scroll to zoom.
// It is a demo prototype, not a library widget: the projection is a simple orbit
// camera and the points are drawn in a raster image.
type scatter3d struct {
	widget.BaseWidget

	groups []scatter3dGroup
	center point3
	extent float64
	camera3d
}

func newScatter3D(groups []scatter3dGroup) *scatter3d {
	s := &scatter3d{
		groups:   groups,
		camera3d: camera3d{yaw: -0.75, pitch: 0.5, distance: 5.5, scale: 0.58},
	}
	s.center, s.extent = bounds3(groups)
	s.ExtendBaseWidget(s)
	return s
}

// bounds3 returns the center and the radius of the point cloud.
func bounds3(groups []scatter3dGroup) (center point3, extent float64) {
	min := point3{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	max := point3{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}

	for _, group := range groups {
		for _, p := range group.points {
			min.X = math.Min(min.X, p.X)
			min.Y = math.Min(min.Y, p.Y)
			min.Z = math.Min(min.Z, p.Z)
			max.X = math.Max(max.X, p.X)
			max.Y = math.Max(max.Y, p.Y)
			max.Z = math.Max(max.Z, p.Z)
		}
	}

	center = point3{X: (min.X + max.X) / 2, Y: (min.Y + max.Y) / 2, Z: (min.Z + max.Z) / 2}
	extent = math.Max(max.X-min.X, math.Max(max.Y-min.Y, max.Z-min.Z)) / 2
	if extent == 0 {
		extent = 1
	}
	return center, extent
}

// project returns the screen position and the depth of a point.
func (s *scatter3d) project(p point3, width, height float64) (x, y, depth float64) {
	return s.projectNormalized(
		(p.X-s.center.X)/s.extent,
		(p.Y-s.center.Y)/s.extent,
		(p.Z-s.center.Z)/s.extent,
		width, height,
	)
}

// projectNormalized projects a point expressed in the normalized space, where the
// data spans roughly [-1, 1].
func (s *scatter3d) projectNormalized(x0, y0, z0, width, height float64) (x, y, depth float64) {
	return s.camera3d.project(x0, y0, z0, width, height)
}

func (s *scatter3d) CreateRenderer() fyne.WidgetRenderer {
	r := &scatter3dRenderer{chart: s}
	r.image = canvas.NewRaster(r.raster)
	for _, name := range []string{"X", "Y", "Z"} {
		r.labels = append(r.labels, canvas.NewText(name, color.Transparent))
	}
	return r
}

// SetView sets the camera angles (radians) and the distance, and refreshes the
// chart. It is used to preset a view, the user rotates with the mouse.
func (s *scatter3d) SetView(yaw, pitch, distance float64) {
	s.yaw, s.pitch, s.distance = yaw, pitch, distance
	s.Refresh()
}

func (s *scatter3d) Dragged(event *fyne.DragEvent) {
	s.camera3d.rotate(float64(event.Dragged.DX), float64(event.Dragged.DY))
	s.Refresh()
}

func (s *scatter3d) DragEnd() {}

// DoubleTapped resets the view to the default angles.
func (s *scatter3d) DoubleTapped(*fyne.PointEvent) {
	s.camera3d = camera3d{yaw: -0.75, pitch: 0.5, distance: 5.5, scale: 0.58}
	s.Refresh()
}

// Cursor returns the hand cursor, so the chart looks draggable.
func (s *scatter3d) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (s *scatter3d) Scrolled(event *fyne.ScrollEvent) {
	s.camera3d.zoom(float64(event.Scrolled.DY))
	s.Refresh()
}

type scatter3dRenderer struct {
	chart   *scatter3d
	image   *canvas.Raster
	labels  []*canvas.Text
	size    fyne.Size
	img     *image.RGBA
	scanner *rasterx.ScannerGV
}

func (r *scatter3dRenderer) Destroy() {}

func (r *scatter3dRenderer) Layout(size fyne.Size) {
	r.size = size
	r.image.Resize(size)
	r.image.Move(fyne.NewPos(0, 0))
	r.placeLabels(size)
}

func (r *scatter3dRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 240)
}

func (r *scatter3dRenderer) Objects() []fyne.CanvasObject {
	objects := []fyne.CanvasObject{r.image}
	for _, label := range r.labels {
		objects = append(objects, label)
	}
	return objects
}

func (r *scatter3dRenderer) Refresh() {
	r.image.Refresh()
	r.placeLabels(r.size)
}

// placeLabels puts the X, Y and Z labels at the end of the axes.
func (r *scatter3dRenderer) placeLabels(size fyne.Size) {
	axes := []struct {
		end   point3
		color color.Color
	}{
		{point3{X: 1.2}, color.NRGBA{R: 0xd9, G: 0x5a, B: 0x5a, A: 0xff}},
		{point3{Y: 1.2}, color.NRGBA{R: 0x4c, G: 0x9a, B: 0x5a, A: 0xff}},
		{point3{Z: 1.2}, color.NRGBA{R: 0x5a, G: 0x8c, B: 0xc9, A: 0xff}},
	}

	for i, axis := range axes {
		x, y, _ := r.chart.projectNormalized(axis.end.X, axis.end.Y, axis.end.Z, float64(size.Width), float64(size.Height))
		// keep the labels inside the widget, the axis ends can be outside
		x = math.Max(6, math.Min(float64(size.Width)-24, x+4))
		y = math.Max(6, math.Min(float64(size.Height)-16, y-8))

		label := r.labels[i]
		label.Text = []string{"X", "Y", "Z"}[i]
		label.Color = axis.color
		label.TextSize = theme.TextSize() - 3
		label.Resize(label.MinSize())
		label.Move(fyne.NewPos(float32(x), float32(y)))
	}
}

func (r *scatter3dRenderer) raster(w, h int) image.Image {
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	if r.img == nil || r.img.Bounds().Dx() != w || r.img.Bounds().Dy() != h {
		r.img = image.NewRGBA(image.Rect(0, 0, w, h))
		r.scanner = rasterx.NewScannerGV(w, h, r.img, r.img.Bounds())
	} else {
		for i := range r.img.Pix {
			r.img.Pix[i] = 0
		}
	}

	width, height := float64(w), float64(h)
	r.drawAxes(width, height)
	r.drawGroups(width, height)
	return r.img
}

// drawAxes draws the three axes of the 3D space.
func (r *scatter3dRenderer) drawAxes(width, height float64) {
	axes := []struct {
		from, to point3
		color    color.Color
	}{
		{point3{X: -1.05}, point3{X: 1.05}, color.NRGBA{R: 0xd9, G: 0x5a, B: 0x5a, A: 0xc0}},
		{point3{Y: -1.05}, point3{Y: 1.05}, color.NRGBA{R: 0x4c, G: 0x9a, B: 0x5a, A: 0xc0}},
		{point3{Z: -1.05}, point3{Z: 1.05}, color.NRGBA{R: 0x5a, G: 0x8c, B: 0xc9, A: 0xc0}},
	}

	for _, axis := range axes {
		stroke := rasterx.NewStroker(int(width), int(height), r.scanner)
		stroke.SetColor(axis.color)
		stroke.SetStroke(64, 1, rasterx.ButtCap, rasterx.ButtCap, rasterx.FlatGap, rasterx.ArcClip)

		x1, y1, _ := r.chart.projectNormalized(axis.from.X, axis.from.Y, axis.from.Z, width, height)
		x2, y2, _ := r.chart.projectNormalized(axis.to.X, axis.to.Y, axis.to.Z, width, height)
		stroke.Start(rasterx.ToFixedP(x1, y1))
		stroke.Line(rasterx.ToFixedP(x2, y2))
		stroke.Stop(false)
		stroke.Draw()
		r.scanner.Clear()
	}
}

// drawGroups draws the point clouds, the farthest group first.
func (r *scatter3dRenderer) drawGroups(width, height float64) {
	type orderedGroup struct {
		group scatter3dGroup
		depth float64
	}

	ordered := make([]orderedGroup, 0, len(r.chart.groups))
	for _, group := range r.chart.groups {
		depth := 0.0
		for _, p := range group.points {
			_, _, d := r.chart.project(p, width, height)
			depth += d
		}
		if len(group.points) > 0 {
			depth /= float64(len(group.points))
		}
		ordered = append(ordered, orderedGroup{group: group, depth: depth})
	}
	for i := 1; i < len(ordered); i++ {
		for j := i; j > 0 && ordered[j].depth > ordered[j-1].depth; j-- {
			ordered[j], ordered[j-1] = ordered[j-1], ordered[j]
		}
	}

	radius := math.Max(2.4, math.Min(width, height)*0.008)
	filler := rasterx.NewFiller(int(width), int(height), r.scanner)

	for _, item := range ordered {
		filler.SetColor(item.group.color)
		for _, p := range item.group.points {
			x, y, _ := r.chart.project(p, width, height)
			rasterx.AddCircle(x, y, radius, filler)
		}
		filler.Draw()
		r.scanner.Clear()
	}
}

// cluster3 returns a gaussian cluster of points around the given center.
func cluster3(count int, cx, cy, cz, spread float64) []point3 {
	points := make([]point3, count)
	for i := range points {
		points[i] = point3{
			X: cx + rand.NormFloat64()*spread,
			Y: cy + rand.NormFloat64()*spread,
			Z: cz + rand.NormFloat64()*spread,
		}
	}
	return points
}
