package charts3d

import (
	"fyne.io/x/fyne/widget/internal/charttip"
)

// Option configures a 3D chart at creation.
type Option func(*options)

// options holds the settings shared by the 3D charts.
type options struct {
	pointRadius float32
	resolution  int
	heightScale float64
	camera      camera
	equation    Equation
	hover       func(HoverInfo)
	tooltip     bool
	tooltipText func(HoverInfo) string
	tip         *charttip.Tip
}

// defaultScatterOptions returns the options of a scatter chart.
func defaultScatterOptions() options {
	return options{
		pointRadius: 4,
		camera:      camera{yaw: -0.75, pitch: 0.5, distance: 5.5, scale: 0.58},
	}
}

// defaultSurfaceOptions returns the options of a surface chart.
func defaultSurfaceOptions() options {
	return options{
		resolution:  30,
		heightScale: 0.38,
		camera:      camera{yaw: 0, pitch: 0.62, distance: 5, scale: 0.75},
	}
}

// WithRotation sets the rotation mode of the chart.
func WithRotation(mode RotationMode) Option {
	return func(o *options) { o.camera.mode = mode }
}

// WithPointRadius sets the radius of the scatter points.
func WithPointRadius(radius float32) Option {
	return func(o *options) { o.pointRadius = radius }
}

// WithCamera sets the initial angles and distance of the camera.
func WithCamera(yaw, pitch, distance float64) Option {
	return func(o *options) {
		o.camera.yaw = yaw
		o.camera.pitch = pitch
		o.camera.distance = distance
	}
}

// WithResolution sets the number of cells of a surface, on each axis.
func WithResolution(count int) Option {
	return func(o *options) { o.resolution = count }
}

// WithHeightScale sets the scale applied to the surface equation, so the relief
// stays readable.
func WithHeightScale(scale float64) Option {
	return func(o *options) { o.heightScale = scale }
}

// WithHover registers a function called when the pointer moves over a value of
// the chart.
func WithHover(handler func(HoverInfo)) Option {
	return func(o *options) { o.hover = handler }
}

// WithTooltip shows a tooltip with the value under the pointer.
func WithTooltip() Option {
	return func(o *options) { o.tooltip = true }
}

// WithTooltipFormatter shows a tooltip with a custom text for the value under
// the pointer.
func WithTooltipFormatter(format func(HoverInfo) string) Option {
	return func(o *options) {
		o.tooltip = true
		o.tooltipText = format
	}
}

// WithEquation sets the equation of a surface.
func WithEquation(equation Equation) Option {
	return func(o *options) { o.equation = equation }
}
