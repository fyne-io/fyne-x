// Package charts3d provides pseudo 3D charts for Fyne: a scatter chart and a
// surface chart.
//
// Both charts use a small software 3D pipeline: the points or the surface cells
// are projected with an orbit camera and drawn in a raster image. The charts are
// rotated with a drag, zoomed with the mouse wheel and reset with a double click.
// With WithTooltip, the coordinates of the value under the pointer are shown.
//
//	scatter := charts3d.NewScatter(charts3d.WithPointRadius(4))
//	scatter.SetSeries(
//		charts3d.Series{Name: "Adelie", Samples: []charts3d.Point3{{X: 181, Y: 3.7, Z: 2}}},
//	)
package charts3d
