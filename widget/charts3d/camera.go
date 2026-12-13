package charts3d

import (
	"math"
)

// RotationMode is the way an automatic rotation turns the chart.
type RotationMode uint8

const (
	// RotateY spins the scene around the vertical axis of the chart: the plane
	// keeps its horizon, the light stays fixed in the scene.
	RotateY RotationMode = iota
	// RotateView orbits the camera around the scene: the whole view turns, the
	// light follows the camera.
	RotateView
)

// camera is the orbit camera shared by the 3D widgets.
type camera struct {
	yaw      float64
	pitch    float64
	distance float64
	scale    float64
	mode     RotationMode
}

// project projects a point of the normalized space, where the data spans roughly
// [-1, 1], to the screen.
func (c *camera) project(nx, ny, nz, width, height float64) (x, y, depth float64) {
	cosPitch, sinPitch := math.Cos(c.pitch), math.Sin(c.pitch)
	cosYaw, sinYaw := math.Cos(c.yaw), math.Sin(c.yaw)

	var x2, y1, z2 float64
	if c.mode == RotateView {
		// view rotation: the pitch tilts the scene first, then the yaw turns it
		// around the vertical axis of the view, so the whole image rotates
		y1 = ny*cosPitch - nz*sinPitch
		z1 := ny*sinPitch + nz*cosPitch
		x2 = nx*cosYaw + z1*sinYaw
		z2 = -nx*sinYaw + z1*cosYaw
	} else {
		// Y rotation: the yaw spins the scene around the vertical axis of the
		// chart first, then the pitch tilts it, so the plane keeps its horizon
		x1 := nx*cosYaw + nz*sinYaw
		z1 := -nx*sinYaw + nz*cosYaw
		y1 = ny*cosPitch - z1*sinPitch
		z2 = ny*sinPitch + z1*cosPitch
		x2 = x1
	}

	// the camera looks from +Z toward the scene: a point with a positive depth
	// along the view axis is closer and must appear bigger
	factor := 3.2 / (c.distance - z2)
	fraction := c.scale
	if fraction == 0 {
		fraction = 0.8
	}
	scale := math.Min(width, height) * fraction
	return width/2 + x2*factor*scale, height/2 - y1*factor*scale, -z2
}

// rotate updates the angles from a drag, keeping the pitch in the limits.
func (c *camera) rotate(dx, dy float64) {
	c.yaw += dx * 0.006
	c.pitch += dy * 0.006
	c.pitch = math.Max(-1.45, math.Min(1.45, c.pitch))
}

// zoom updates the distance from a scroll event.
func (c *camera) zoom(dy float64) {
	c.distance *= 1 - dy*0.05
	c.distance = math.Max(2.5, math.Min(12, c.distance))
}
