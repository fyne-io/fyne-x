package charts3d

import (
	"image"
	"image/color"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
	"fyne.io/x/fyne/widget/internal/charttip"
)

// Equation returns the height of the surface at the given position. The position
// is in the normalized square, from -1 to 1 on both axes.
type Equation func(x, y float64) float64

// Surface is a pseudo 3D surface chart. The surface is built from an equation on
// a grid, projected by a small orbit camera and drawn with a software z-buffer.
// Drag the chart to rotate it, use the mouse wheel to zoom and double click to
// reset the view.
type Surface struct {
	widget.BaseWidget

	options  options
	equation Equation
	pending  atomic.Bool
	locker   sync.Mutex
	autoStop chan struct{}
	renderer *surfaceRenderer
}

// NewSurface creates a 3D surface chart.
func NewSurface(opts ...Option) *Surface {
	options := defaultSurfaceOptions()
	for _, opt := range opts {
		opt(&options)
	}

	options.tip = charttip.New()

	chart := &Surface{options: options, equation: options.equation}
	chart.ExtendBaseWidget(chart)
	return chart
}

// SetEquation changes the equation of the surface, and redraws it. The redraw is
// throttled so a slider can update the equation at every pixel.
func (s *Surface) SetEquation(equation Equation) {
	s.locker.Lock()
	s.equation = equation
	s.locker.Unlock()
	s.refreshThrottled()
}

// SetRotationMode sets how the automatic rotation turns the chart.
func (s *Surface) SetRotationMode(mode RotationMode) {
	s.options.camera.mode = mode
	s.Refresh()
}

// SetAutoRotate makes the surface rotate around the vertical axis, with one full
// turn per duration. A zero or negative duration stops the rotation. It is mostly
// useful to see the rendering speed of the chart.
func (s *Surface) SetAutoRotate(duration time.Duration) {
	s.stopAutoRotate()
	if duration <= 0 {
		return
	}

	stop := make(chan struct{})
	s.autoStop = stop

	go func() {
		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		last := time.Now()
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				elapsed := now.Sub(last).Seconds()
				last = now
				if fyne.CurrentApp() == nil {
					continue
				}
				fyne.Do(func() {
					s.options.camera.yaw += 2 * math.Pi * elapsed / duration.Seconds()
					s.Refresh()
				})
			}
		}
	}()
}

// stopAutoRotate stops the automatic rotation, if any.
func (s *Surface) stopAutoRotate() {
	if s.autoStop == nil {
		return
	}
	close(s.autoStop)
	s.autoStop = nil
}

// SetTooltip shows or hides the tooltip under the pointer.
func (s *Surface) SetTooltip(show bool) {
	s.options.tooltip = show
	if !show && s.options.tip != nil {
		s.options.tip.Hide()
	}
}

// SetHover registers a function called when the pointer moves over the surface.
func (s *Surface) SetHover(handler func(HoverInfo)) {
	s.options.hover = handler
}

// SetHeightScale sets the scale applied to the equation.
func (s *Surface) SetHeightScale(scale float64) {
	s.options.heightScale = scale
	s.Refresh()
}

// SetResolution sets the number of cells of the grid, on each axis.
func (s *Surface) SetResolution(count int) {
	if count < 2 {
		count = 2
	}
	s.options.resolution = count
	s.Refresh()
}

// SetCamera sets the angles (in radians) and the distance of the camera.
func (s *Surface) SetCamera(yaw, pitch, distance float64) {
	s.options.camera.yaw = yaw
	s.options.camera.pitch = pitch
	s.options.camera.distance = distance
	s.Refresh()
}

// ResetCamera sets the camera back to its default position.
func (s *Surface) ResetCamera() {
	s.options.camera = defaultSurfaceOptions().camera
	s.Refresh()
}

// refreshThrottled redraws the surface at most once per frame.
func (s *Surface) refreshThrottled() {
	if !s.pending.CompareAndSwap(false, true) {
		return
	}
	time.AfterFunc(16*time.Millisecond, func() {
		s.pending.Store(false)
		if fyne.CurrentApp() == nil {
			return
		}
		fyne.Do(func() { s.Refresh() })
	})
}

func (s *Surface) Dragged(event *fyne.DragEvent) {
	s.options.camera.rotate(float64(event.Dragged.DX), float64(event.Dragged.DY))
	s.Refresh()
}

func (s *Surface) DragEnd() {}

func (s *Surface) Scrolled(event *fyne.ScrollEvent) {
	s.options.camera.zoom(float64(event.Scrolled.DY))
	s.Refresh()
}

// DoubleTapped resets the camera.
func (s *Surface) DoubleTapped(*fyne.PointEvent) {
	s.ResetCamera()
}

// Cursor returns the hand cursor, so the surface looks draggable.
func (s *Surface) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

// MouseIn implements desktop.Hoverable.
func (s *Surface) MouseIn(event *desktop.MouseEvent) {
	s.hoverAt(event.Position)
}

// MouseOut implements desktop.Hoverable.
func (s *Surface) MouseOut() {
	if s.options.tip != nil {
		s.options.tip.Hide()
	}
}

// MouseMoved implements desktop.Hoverable.
func (s *Surface) MouseMoved(event *desktop.MouseEvent) {
	s.hoverAt(event.Position)
}

// Tapped implements fyne.Tappable: a click shows the tooltip.
func (s *Surface) Tapped(event *fyne.PointEvent) {
	s.hoverAt(event.Position)
}

// hoverAt finds the surface cell under the pointer, calls the hover handler and
// shows the tooltip.
func (s *Surface) hoverAt(pointer fyne.Position) {
	if s.options.hover == nil && !s.options.tooltip {
		return
	}
	if s.renderer == nil {
		return
	}

	info, ok := s.renderer.hoverAt(pointer)
	if !ok {
		s.options.tip.Hide()
		return
	}

	if s.options.hover != nil {
		s.options.hover(info)
	}
	s.options.showTooltip(info, "", surfaceColor(info.Z, 1), pointer, s.Size())
}

// CreateRenderer is a private method to Fyne which links this widget to its renderer.
func (s *Surface) CreateRenderer() fyne.WidgetRenderer {
	r := &surfaceRenderer{chart: s, overlay: container.NewWithoutLayout()}
	r.image = canvas.NewRaster(r.raster)
	if s.options.tip != nil {
		r.overlay.Add(s.options.tip.Object())
		s.options.tip.SetRefreshTarget(r.overlay)
	}
	s.renderer = r
	return r
}

// defaultEquation is a small wave, used when no equation is given.
func defaultEquation(x, y float64) float64 {
	return math.Sin(3*x) * math.Cos(3*y) * 0.9
}

type surfaceRenderer struct {
	chart   *Surface
	image   *canvas.Raster
	overlay *fyne.Container
	size    fyne.Size
	img     *image.RGBA
	zbuf    []float32
	cbuf    []int32
}

func (r *surfaceRenderer) Destroy() {}

func (r *surfaceRenderer) Layout(size fyne.Size) {
	r.size = size
	r.image.Move(fyne.NewPos(0, 0))
	r.image.Resize(size)
	r.overlay.Move(fyne.NewPos(0, 0))
	r.overlay.Resize(size)
}

func (r *surfaceRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 240)
}

func (r *surfaceRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.image, r.overlay}
}

func (r *surfaceRenderer) Refresh() {
	r.image.Refresh()
}

type surfaceVertex struct {
	x, y  float64
	depth float64
	value float64
}

func (r *surfaceRenderer) raster(w, h int) image.Image {
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	if r.img == nil || r.img.Bounds().Dx() != w || r.img.Bounds().Dy() != h {
		r.img = image.NewRGBA(image.Rect(0, 0, w, h))
		r.zbuf = make([]float32, w*h)
		r.cbuf = make([]int32, w*h)
	} else {
		for i := range r.img.Pix {
			r.img.Pix[i] = 0
		}
	}
	for i := range r.zbuf {
		r.zbuf[i] = math.MaxFloat32
		r.cbuf[i] = -1
	}

	r.chart.locker.Lock()
	equation := r.chart.equation
	r.chart.locker.Unlock()
	if equation == nil {
		equation = defaultEquation
	}

	grid := r.chart.options.resolution
	if grid < 2 {
		grid = 2
	}
	heightScale := r.chart.options.heightScale

	width, height := float64(w), float64(h)
	vertices := make([]surfaceVertex, grid*grid)

	for j := 0; j < grid; j++ {
		y := -1 + 2*float64(j)/float64(grid-1)
		for i := 0; i < grid; i++ {
			x := -1 + 2*float64(i)/float64(grid-1)
			value := equation(x, y)
			sx, sy, depth := r.chart.options.camera.project(x, value*heightScale, y, width, height)
			vertices[j*grid+i] = surfaceVertex{x: sx, y: sy, depth: depth, value: value}
		}
	}

	for j := 0; j < grid-1; j++ {
		y := -1 + 2*(float64(j)+0.5)/float64(grid-1)
		for i := 0; i < grid-1; i++ {
			x := -1 + 2*(float64(i)+0.5)/float64(grid-1)

			a := vertices[j*grid+i]
			b := vertices[j*grid+i+1]
			c := vertices[(j+1)*grid+i+1]
			d := vertices[(j+1)*grid+i]

			lightYaw := 0.0
			if r.chart.options.camera.mode == RotateView {
				// the light follows the camera, so the view seems to turn
				lightYaw = r.chart.options.camera.yaw
			}
			col := surfaceShade(equation, heightScale, x, y, (a.value+b.value+c.value+d.value)/4, lightYaw)
			cell := int32(j*(grid-1) + i)
			r.triangle(w, h, a, b, c, col, cell)
			r.triangle(w, h, a, c, d, col, cell)
		}
	}

	return r.img
}

// triangle fills a triangle in the image, with a depth test.
func (r *surfaceRenderer) triangle(w, h int, a, b, c surfaceVertex, col color.NRGBA, cell int32) {
	minX := int(math.Max(0, math.Floor(math.Min(a.x, math.Min(b.x, c.x)))))
	maxX := int(math.Min(float64(w-1), math.Ceil(math.Max(a.x, math.Max(b.x, c.x)))))
	minY := int(math.Max(0, math.Floor(math.Min(a.y, math.Min(b.y, c.y)))))
	maxY := int(math.Min(float64(h-1), math.Ceil(math.Max(a.y, math.Max(b.y, c.y)))))
	if minX > maxX || minY > maxY {
		return
	}

	area := (b.x-a.x)*(c.y-a.y) - (c.x-a.x)*(b.y-a.y)
	if math.Abs(area) < 1e-9 {
		return
	}

	for y := minY; y <= maxY; y++ {
		py := float64(y) + 0.5
		for x := minX; x <= maxX; x++ {
			px := float64(x) + 0.5

			u := ((b.x-a.x)*(py-a.y) - (b.y-a.y)*(px-a.x)) / area
			v := ((px-a.x)*(c.y-a.y) - (py-a.y)*(c.x-a.x)) / area
			if u < 0 || v < 0 || u+v > 1 {
				continue
			}

			depth := float32(a.depth + u*(b.depth-a.depth) + v*(c.depth-a.depth))
			index := y*w + x
			if depth >= r.zbuf[index] {
				continue
			}
			r.zbuf[index] = depth
			r.cbuf[index] = cell

			pixel := index * 4
			r.img.Pix[pixel] = col.R
			r.img.Pix[pixel+1] = col.G
			r.img.Pix[pixel+2] = col.B
			r.img.Pix[pixel+3] = 0xff
		}
	}
}

// hoverAt returns the data of the surface cell under the pointer, using the cell
// buffer filled by the last draw.
func (r *surfaceRenderer) hoverAt(pointer fyne.Position) (HoverInfo, bool) {
	if r.img == nil || r.cbuf == nil || r.size.Width < 1 {
		return HoverInfo{}, false
	}

	scale := float64(scaling(r.image))
	w, h := r.img.Bounds().Dx(), r.img.Bounds().Dy()
	px := int(float64(pointer.X) * scale)
	py := int(float64(pointer.Y) * scale)
	if px < 0 || py < 0 || px >= w || py >= h {
		return HoverInfo{}, false
	}

	cell := r.cbuf[py*w+px]
	if cell < 0 {
		return HoverInfo{}, false
	}

	grid := r.chart.options.resolution
	if grid < 2 {
		grid = 2
	}
	columns := grid - 1
	i, j := int(cell)%columns, int(cell)/columns
	x := -1 + 2*(float64(i)+0.5)/float64(columns)
	y := -1 + 2*(float64(j)+0.5)/float64(columns)

	r.chart.locker.Lock()
	equation := r.chart.equation
	r.chart.locker.Unlock()
	if equation == nil {
		equation = defaultEquation
	}
	value := equation(x, y)

	sx, sy, _ := r.chart.options.camera.project(x, value*r.chart.options.heightScale, y, float64(w), float64(h))
	return HoverInfo{
		Series:   0,
		Index:    int(cell),
		X:        x,
		Y:        y,
		Z:        value,
		Position: fyne.NewPos(float32(sx/scale), float32(sy/scale)),
	}, true
}

// surfaceShade returns the color of a cell, with a simple light shading.
func surfaceShade(equation Equation, heightScale, x, y, value, lightYaw float64) color.NRGBA {
	const eps = 0.02
	dzdx := (equation(x+eps, y) - equation(x-eps, y)) / (2 * eps)
	dzdy := (equation(x, y+eps) - equation(x, y-eps)) / (2 * eps)

	// normal of the surface: the height is on Y, so the normal points up and
	// follows the slopes in X and Z
	nx, ny, nz := -dzdx*heightScale, 1.0, -dzdy*heightScale
	length := math.Sqrt(nx*nx + ny*ny + nz*nz)
	nx, ny, nz = nx/length, ny/length, nz/length

	// light coming from above, slightly on the front left. In view rotation mode
	// it follows the camera, so the shading does not change while the view turns.
	lx, ly, lz := 0.35, 0.85, 0.45
	if lightYaw != 0 {
		cosLight, sinLight := math.Cos(lightYaw), math.Sin(lightYaw)
		lx, lz = lx*cosLight+lz*sinLight, -lx*sinLight+lz*cosLight
	}
	lightLength := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/lightLength, ly/lightLength, lz/lightLength

	diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
	return surfaceColor(value, 0.5+0.6*diffuse)
}

// surfaceColor returns the color of a height, shaded by the light.
func surfaceColor(value, shade float64) color.NRGBA {
	stops := [][3]float64{
		{0x2c, 0x3e, 0x70}, // deep blue
		{0x2a, 0x9d, 0x8f}, // teal
		{0xe0, 0x8a, 0x3c}, // orange
	}

	t := math.Max(0, math.Min(1, (value+1)/2))
	segment := t * float64(len(stops)-1)
	index := int(segment)
	if index >= len(stops)-1 {
		index = len(stops) - 2
	}
	fraction := segment - float64(index)

	shade = math.Max(0.35, math.Min(1.2, shade))
	channel := func(i int) uint8 {
		v := stops[index][i] + (stops[index+1][i]-stops[index][i])*fraction
		return uint8(math.Max(0, math.Min(255, v*shade)))
	}
	return color.NRGBA{R: channel(0), G: channel(1), B: channel(2), A: 0xff}
}
