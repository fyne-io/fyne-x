package charts3d

import (
	"image"
	"image/color"
	"math"
	"sort"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/internal/charttip"
	"github.com/srwiley/rasterx"
)

// Point3 is a point in the 3D space.
type Point3 struct {
	X, Y, Z float64
}

// Series is a group of points drawn with the same color.
type Series struct {
	Name    string
	Samples []Point3
	Color   color.Color
}

// Scatter is a pseudo 3D scatter chart. The points are projected by a small orbit
// camera and drawn in a raster image. Drag the chart to rotate it, use the mouse
// wheel to zoom and double click to reset the view.
type Scatter struct {
	widget.BaseWidget

	options options
	series  []Series
	center  Point3
	extent  float64
	locker  sync.Mutex
}

// NewScatter creates a 3D scatter chart.
func NewScatter(opts ...Option) *Scatter {
	options := defaultScatterOptions()
	for _, opt := range opts {
		opt(&options)
	}

	options.tip = charttip.New()

	chart := &Scatter{options: options, extent: 1}
	chart.ExtendBaseWidget(chart)
	return chart
}

// SetSeries replaces the data of the chart.
func (s *Scatter) SetSeries(series ...Series) {
	s.locker.Lock()
	s.series = append([]Series(nil), series...)
	s.center, s.extent = bounds(s.series)
	s.locker.Unlock()
	s.Refresh()
}

// SetRotationMode sets how the automatic rotation turns the chart.
func (s *Scatter) SetRotationMode(mode RotationMode) {
	s.options.camera.mode = mode
	s.Refresh()
}

// SetTooltip shows or hides the tooltip under the pointer.
func (s *Scatter) SetTooltip(show bool) {
	s.options.tooltip = show
	if !show && s.options.tip != nil {
		s.options.tip.Hide()
	}
}

// SetHover registers a function called when the pointer moves over a point.
func (s *Scatter) SetHover(handler func(HoverInfo)) {
	s.options.hover = handler
}

// SetPointRadius sets the radius of the points.
func (s *Scatter) SetPointRadius(radius float32) {
	s.options.pointRadius = radius
	s.Refresh()
}

// SetCamera sets the angles (in radians) and the distance of the camera.
func (s *Scatter) SetCamera(yaw, pitch, distance float64) {
	s.options.camera.yaw = yaw
	s.options.camera.pitch = pitch
	s.options.camera.distance = distance
	s.Refresh()
}

// ResetCamera sets the camera back to its default position.
func (s *Scatter) ResetCamera() {
	def := defaultScatterOptions().camera
	s.options.camera = def
	s.Refresh()
}

func (s *Scatter) Dragged(event *fyne.DragEvent) {
	s.options.camera.rotate(float64(event.Dragged.DX), float64(event.Dragged.DY))
	s.Refresh()
}

func (s *Scatter) DragEnd() {}

func (s *Scatter) Scrolled(event *fyne.ScrollEvent) {
	s.options.camera.zoom(float64(event.Scrolled.DY))
	s.Refresh()
}

// DoubleTapped resets the camera.
func (s *Scatter) DoubleTapped(*fyne.PointEvent) {
	s.ResetCamera()
}

// Cursor returns the hand cursor, so the chart looks draggable.
func (s *Scatter) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

// MouseIn implements desktop.Hoverable.
func (s *Scatter) MouseIn(event *desktop.MouseEvent) {
	s.hoverAt(event.Position)
}

// MouseOut implements desktop.Hoverable.
func (s *Scatter) MouseOut() {
	if s.options.tip != nil {
		s.options.tip.Hide()
	}
}

// MouseMoved implements desktop.Hoverable.
func (s *Scatter) MouseMoved(event *desktop.MouseEvent) {
	s.hoverAt(event.Position)
}

// Tapped implements fyne.Tappable: a click shows the tooltip.
func (s *Scatter) Tapped(event *fyne.PointEvent) {
	s.hoverAt(event.Position)
}

// hoverAt finds the point under the pointer, calls the hover handler and shows
// the tooltip.
func (s *Scatter) hoverAt(pointer fyne.Position) {
	if s.options.hover == nil && !s.options.tooltip {
		return
	}

	size := s.Size()
	if size.Width < 1 || size.Height < 1 {
		return
	}

	s.locker.Lock()
	series := append([]Series(nil), s.series...)
	center, extent := s.center, s.extent
	s.locker.Unlock()

	project := func(p Point3) (x, y float64) {
		x, y, _ = s.projectNormalized(
			(p.X-center.X)/extent,
			(p.Y-center.Y)/extent,
			(p.Z-center.Z)/extent,
			float64(size.Width), float64(size.Height),
		)
		return x, y
	}

	best := HoverInfo{}
	bestDistance := math.MaxFloat64
	found := false
	for seriesIndex, item := range series {
		for index, point := range item.Samples {
			x, y := project(point)
			distance := math.Hypot(x-float64(pointer.X), y-float64(pointer.Y))
			if distance < bestDistance {
				bestDistance = distance
				found = true
				best = HoverInfo{
					Series:   seriesIndex,
					Index:    index,
					X:        point.X,
					Y:        point.Y,
					Z:        point.Z,
					Position: fyne.NewPos(float32(x), float32(y)),
				}
			}
		}
	}

	limit := math.Max(8, float64(s.options.pointRadius)+6)
	if !found || bestDistance > limit {
		s.options.tip.Hide()
		return
	}

	if s.options.hover != nil {
		s.options.hover(best)
	}

	name := ""
	color := seriesColor(best.Series)
	if best.Series >= 0 && best.Series < len(series) {
		name = series[best.Series].Name
		if series[best.Series].Color != nil {
			color = series[best.Series].Color
		}
	}
	s.options.showTooltip(best, name, color, pointer, size)
}

// CreateRenderer is a private method to Fyne which links this widget to its renderer.
func (s *Scatter) CreateRenderer() fyne.WidgetRenderer {
	r := &scatterRenderer{chart: s, overlay: container.NewWithoutLayout()}
	r.image = canvas.NewRaster(r.raster)
	for _, name := range []string{"X", "Y", "Z"} {
		r.labels = append(r.labels, canvas.NewText(name, color.Transparent))
	}
	if s.options.tip != nil {
		r.overlay.Add(s.options.tip.Object())
		s.options.tip.SetRefreshTarget(r.overlay)
	}
	return r
}

// project returns the screen position and the depth of a point.
func (s *Scatter) project(p Point3, width, height float64) (x, y, depth float64) {
	return s.projectNormalized(
		(p.X-s.center.X)/s.extent,
		(p.Y-s.center.Y)/s.extent,
		(p.Z-s.center.Z)/s.extent,
		width, height,
	)
}

// projectNormalized projects a point expressed in the normalized space, where the
// data spans roughly [-1, 1]. The axes and their labels use this space.
func (s *Scatter) projectNormalized(x, y, z, width, height float64) (px, py, depth float64) {
	return s.options.camera.project(x, y, z, width, height)
}

// bounds returns the center and the radius of the point cloud.
func bounds(series []Series) (center Point3, extent float64) {
	min := Point3{X: math.Inf(1), Y: math.Inf(1), Z: math.Inf(1)}
	max := Point3{X: math.Inf(-1), Y: math.Inf(-1), Z: math.Inf(-1)}

	for _, s := range series {
		for _, p := range s.Samples {
			min.X = math.Min(min.X, p.X)
			min.Y = math.Min(min.Y, p.Y)
			min.Z = math.Min(min.Z, p.Z)
			max.X = math.Max(max.X, p.X)
			max.Y = math.Max(max.Y, p.Y)
			max.Z = math.Max(max.Z, p.Z)
		}
	}

	if math.IsInf(min.X, 1) {
		return Point3{}, 1
	}
	center = Point3{X: (min.X + max.X) / 2, Y: (min.Y + max.Y) / 2, Z: (min.Z + max.Z) / 2}
	extent = math.Max(max.X-min.X, math.Max(max.Y-min.Y, max.Z-min.Z)) / 2
	if extent == 0 {
		extent = 1
	}
	return center, extent
}

type scatterRenderer struct {
	chart   *Scatter
	image   *canvas.Raster
	labels  []*canvas.Text
	overlay *fyne.Container
	cache   rasterCache
	size    fyne.Size
}

func (r *scatterRenderer) Destroy() {}

func (r *scatterRenderer) Layout(size fyne.Size) {
	r.size = size
	r.image.Move(fyne.NewPos(0, 0))
	r.image.Resize(size)
	r.overlay.Move(fyne.NewPos(0, 0))
	r.overlay.Resize(size)
	r.placeLabels(size)
}

func (r *scatterRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 240)
}

func (r *scatterRenderer) Objects() []fyne.CanvasObject {
	objects := []fyne.CanvasObject{r.image}
	for _, label := range r.labels {
		objects = append(objects, label)
	}
	return append(objects, r.overlay)
}

func (r *scatterRenderer) Refresh() {
	r.image.Refresh()
	r.placeLabels(r.size)
}

// placeLabels puts the X, Y and Z labels at the end of the axes.
func (r *scatterRenderer) placeLabels(size fyne.Size) {
	axes := []struct {
		end   Point3
		color color.Color
	}{
		{Point3{X: 1.18}, color.NRGBA{R: 0xe8, G: 0x5f, B: 0x5f, A: 0xff}},
		{Point3{Y: 1.18}, color.NRGBA{R: 0x5c, G: 0xb8, B: 0x6a, A: 0xff}},
		{Point3{Z: 1.18}, color.NRGBA{R: 0x6c, G: 0xa0, B: 0xe0, A: 0xff}},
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

func (r *scatterRenderer) raster(w, h int) image.Image {
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	scanner := r.cache.scannerFor(w, h)
	width, height := float64(w), float64(h)
	r.drawAxes(scanner, width, height)
	r.drawGroups(scanner, width, height)
	return r.cache.image()
}

// drawAxes draws the three axes of the 3D space.
func (r *scatterRenderer) drawAxes(scanner *rasterx.ScannerGV, width, height float64) {
	axes := []struct {
		from, to Point3
		color    color.Color
	}{
		{Point3{X: -1.15}, Point3{X: 1.15}, color.NRGBA{R: 0xe8, G: 0x5f, B: 0x5f, A: 0xd0}},
		{Point3{Y: -1.15}, Point3{Y: 1.15}, color.NRGBA{R: 0x5c, G: 0xb8, B: 0x6a, A: 0xd0}},
		{Point3{Z: -1.15}, Point3{Z: 1.15}, color.NRGBA{R: 0x6c, G: 0xa0, B: 0xe0, A: 0xd0}},
	}

	for _, axis := range axes {
		stroke := rasterx.NewStroker(int(width), int(height), scanner)
		stroke.SetColor(axis.color)
		stroke.SetStroke(96, 1, rasterx.ButtCap, rasterx.ButtCap, rasterx.FlatGap, rasterx.ArcClip)

		x1, y1, _ := r.chart.projectNormalized(axis.from.X, axis.from.Y, axis.from.Z, width, height)
		x2, y2, _ := r.chart.projectNormalized(axis.to.X, axis.to.Y, axis.to.Z, width, height)
		stroke.Start(rasterx.ToFixedP(x1, y1))
		stroke.Line(rasterx.ToFixedP(x2, y2))
		stroke.Stop(false)
		stroke.Draw()
		scanner.Clear()
	}
}

// drawGroups draws the point clouds, the farthest group first.
func (r *scatterRenderer) drawGroups(scanner *rasterx.ScannerGV, width, height float64) {
	r.chart.locker.Lock()
	series := append([]Series(nil), r.chart.series...)
	r.chart.locker.Unlock()

	type orderedSeries struct {
		series Series
		index  int
		depth  float64
	}

	ordered := make([]orderedSeries, 0, len(series))
	for index, s := range series {
		depth := 0.0
		for _, p := range s.Samples {
			_, _, d := r.chart.project(p, width, height)
			depth += d
		}
		if len(s.Samples) > 0 {
			depth /= float64(len(s.Samples))
		}
		ordered = append(ordered, orderedSeries{series: s, index: index, depth: depth})
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].depth > ordered[j].depth })

	radius := math.Max(2.4, math.Min(width, height)*float64(r.chart.options.pointRadius)/500)
	filler := rasterx.NewFiller(int(width), int(height), scanner)

	for _, item := range ordered {
		col := seriesColor(item.index)
		if item.series.Color != nil {
			col = item.series.Color
		}

		filler.SetColor(col)
		for _, p := range item.series.Samples {
			x, y, _ := r.chart.project(p, width, height)
			rasterx.AddCircle(x, y, radius, filler)
		}
		filler.Draw()
		scanner.Clear()
	}
}
