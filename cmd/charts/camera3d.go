package main

import "math"

// camera3d is the orbit camera shared by the 3D demos.
type camera3d struct {
	yaw      float64
	pitch    float64
	distance float64
	scale    float64 // fraction of the smallest side used by the projection
}

// project projects a point of the normalized space, where the data spans roughly
// [-1, 1], to the screen.
func (c *camera3d) project(nx, ny, nz, width, height float64) (x, y, depth float64) {
	// turntable model: the pitch tilts the object on the screen axis, then the
	// yaw spins it around the vertical axis. Doing the pitch first keeps the
	// vertical drag intuitive whatever the current yaw is.
	cosPitch, sinPitch := math.Cos(c.pitch), math.Sin(c.pitch)
	y1 := ny*cosPitch - nz*sinPitch
	z1 := ny*sinPitch + nz*cosPitch

	cosYaw, sinYaw := math.Cos(c.yaw), math.Sin(c.yaw)
	x2 := nx*cosYaw + z1*sinYaw
	z2 := -nx*sinYaw + z1*cosYaw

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
func (c *camera3d) rotate(dx, dy float64) {
	c.yaw += dx * 0.006
	c.pitch += dy * 0.006
	c.pitch = math.Max(-1.45, math.Min(1.45, c.pitch))
}

// zoom updates the distance from a scroll event.
func (c *camera3d) zoom(dy float64) {
	c.distance *= 1 - dy*0.05
	c.distance = math.Max(2.5, math.Min(12, c.distance))
}
