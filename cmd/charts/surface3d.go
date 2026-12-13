package main

import (
	"image"
	"image/color"
	"math"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// surface3d is a small pseudo 3D surface plot. Drag to rotate, scroll to zoom.
// The surface is drawn with a software z-buffer in a raster image.
type surface3d struct {
	widget.BaseWidget
	camera3d

	phase    float64
	equation int
	pending  atomic.Bool
}

func newSurface3D() *surface3d {
	s := &surface3d{
		camera3d: camera3d{yaw: 0, pitch: 0.62, distance: 5, scale: 0.75},
		phase:    0,
		equation: 1,
	}
	s.ExtendBaseWidget(s)
	return s
}

// SetPhase changes the phase of the equation, and redraws the surface. The
// redraw is throttled so the slider does not rebuild the surface more than once
// per frame.
func (s *surface3d) SetPhase(phase float64) {
	s.phase = phase
	s.interacting()
}

// interacting redraws the surface at most once per frame during an interaction.
func (s *surface3d) interacting() {
	if s.pending.CompareAndSwap(false, true) {
		time.AfterFunc(16*time.Millisecond, func() {
			s.pending.Store(false)
			fyne.Do(func() { s.Refresh() })
		})
	}
}

// SetEquation changes the equation used to build the surface.
func (s *surface3d) SetEquation(equation int) {
	s.equation = equation
	s.Refresh()
}

func (s *surface3d) Dragged(event *fyne.DragEvent) {
	s.camera3d.rotate(float64(event.Dragged.DX), float64(event.Dragged.DY))
	s.interacting()
}

func (s *surface3d) DragEnd() {}

// DoubleTapped resets the view to the default angles.
func (s *surface3d) DoubleTapped(*fyne.PointEvent) {
	s.camera3d = camera3d{yaw: 0, pitch: 0.62, distance: 5, scale: 0.75}
	s.Refresh()
}

// Cursor returns the hand cursor, so the surface looks draggable.
func (s *surface3d) Cursor() desktop.Cursor {
	return desktop.PointerCursor
}

func (s *surface3d) Scrolled(event *fyne.ScrollEvent) {
	s.camera3d.zoom(float64(event.Scrolled.DY))
	s.Refresh()
}

func (s *surface3d) CreateRenderer() fyne.WidgetRenderer {
	r := &surface3dRenderer{chart: s}
	r.image = canvas.NewRaster(r.raster)
	return r
}

// surfaceHeight is the scale applied to the equation, so the relief stays
// readable without turning the surface into a wall.
const surfaceHeight = 0.38

// surfaceValue returns the height of the surface at the given position.
func surfaceValue(equation int, x, y, phase float64) float64 {
	switch equation {
	case 1: // waves
		return math.Sin(3*x+phase) * math.Cos(3*y) * 0.9
	case 2: // saddle
		return (x*x - y*y) * 0.8
	case 3: // moving gaussian
		cx, cy := math.Cos(phase)*0.55, math.Sin(phase)*0.55
		return math.Exp(-((x-cx)*(x-cx) + (y-cy)*(y-cy)) * 6)
	default: // ripple
		r := math.Hypot(x, y)
		return math.Sin(8*r-phase*2) * math.Exp(-1.6*r)
	}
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

// surfaceShade returns the color of a cell, with a simple light shading.
func surfaceShade(equation int, x, y, phase, value float64) color.NRGBA {
	const eps = 0.02
	dzdx := (surfaceValue(equation, x+eps, y, phase) - surfaceValue(equation, x-eps, y, phase)) / (2 * eps)
	dzdy := (surfaceValue(equation, x, y+eps, phase) - surfaceValue(equation, x, y-eps, phase)) / (2 * eps)

	// normal of the surface: the height is on Y, so the normal points up and
	// follows the slopes in X and Z
	nx, ny, nz := -dzdx*surfaceHeight, 1.0, -dzdy*surfaceHeight
	length := math.Sqrt(nx*nx + ny*ny + nz*nz)
	nx, ny, nz = nx/length, ny/length, nz/length

	// light coming from above, slightly on the front left
	lx, ly, lz := 0.35, 0.85, 0.45
	lightLength := math.Sqrt(lx*lx + ly*ly + lz*lz)
	lx, ly, lz = lx/lightLength, ly/lightLength, lz/lightLength

	diffuse := math.Max(0, nx*lx+ny*ly+nz*lz)
	return surfaceColor(value, 0.5+0.6*diffuse)
}

type surface3dRenderer struct {
	chart *surface3d
	image *canvas.Raster
	size  fyne.Size
	img   *image.RGBA
	zbuf  []float32
}

func (r *surface3dRenderer) Destroy() {}

func (r *surface3dRenderer) Layout(size fyne.Size) {
	r.size = size
	r.image.Resize(size)
	r.image.Move(fyne.NewPos(0, 0))
}

func (r *surface3dRenderer) MinSize() fyne.Size {
	return fyne.NewSize(320, 240)
}

func (r *surface3dRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.image}
}

func (r *surface3dRenderer) Refresh() {
	r.image.Refresh()
}

type surfaceVertex struct {
	x, y  float64
	depth float64
	value float64
}

func (r *surface3dRenderer) raster(w, h int) image.Image {
	if w <= 1 || h <= 1 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}

	if r.img == nil || r.img.Bounds().Dx() != w || r.img.Bounds().Dy() != h {
		r.img = image.NewRGBA(image.Rect(0, 0, w, h))
		r.zbuf = make([]float32, w*h)
	} else {
		for i := range r.img.Pix {
			r.img.Pix[i] = 0
		}
	}
	for i := range r.zbuf {
		r.zbuf[i] = math.MaxFloat32
	}

	const grid = 30
	if w < 2 || h < 2 {
		return image.NewAlpha(image.Rect(0, 0, 1, 1))
	}
	width, height := float64(w), float64(h)
	vertices := make([]surfaceVertex, grid*grid)

	for j := 0; j < grid; j++ {
		y := -1 + 2*float64(j)/float64(grid-1)
		for i := 0; i < grid; i++ {
			x := -1 + 2*float64(i)/float64(grid-1)
			value := surfaceValue(r.chart.equation, x, y, r.chart.phase)
			// the height goes up: X and Y are the ground plane, Y is the height axis
			sx, sy, depth := r.chart.camera3d.project(x, value*surfaceHeight, y, width, height)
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

			color := surfaceShade(r.chart.equation, x, y, r.chart.phase,
				(a.value+b.value+c.value+d.value)/4)

			r.triangle(w, h, a, b, c, color)
			r.triangle(w, h, a, c, d, color)
		}
	}

	return r.img
}

// triangle fills a triangle in the image, with a depth test.
func (r *surface3dRenderer) triangle(w, h int, a, b, c surfaceVertex, col color.NRGBA) {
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

			pixel := index * 4
			r.img.Pix[pixel] = col.R
			r.img.Pix[pixel+1] = col.G
			r.img.Pix[pixel+2] = col.B
			r.img.Pix[pixel+3] = 0xff
		}
	}
}
