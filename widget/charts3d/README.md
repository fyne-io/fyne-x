# Charts 3D

Pseudo 3D charts for [Fyne](https://fyne.io): a scatter chart and a surface
chart. Both use a small software 3D pipeline (orbit camera and projection), so no
GPU or extra dependency is needed.

The charts are rotated with a drag, zoomed with the mouse wheel and reset with a
double click.

![3D scatter](img/scatter.png)

## Scatter

```go
chart := charts3d.NewScatter(charts3d.WithPointRadius(4))
chart.SetSeries(
	charts3d.Series{Name: "Adelie", Samples: []charts3d.Point3{{X: 1, Y: 0.6, Z: -0.2}}},
	charts3d.Series{Name: "Gentoo", Samples: gentoo, Color: color.NRGBA{R: 0x2a, G: 0x9d, B: 0x8f, A: 0xff}},
)
```

![3D scatter](img/scatter.png)

## Surface

The equation returns the height at a position of the normalized square, from
-1 to 1 on both axes:

```go
chart := charts3d.NewSurface(
	charts3d.WithEquation(func(x, y float64) float64 {
		return math.Sin(3*x) * math.Cos(3*y)
	}),
	charts3d.WithResolution(30),
	charts3d.WithHeightScale(0.4),
)
```

Call `SetEquation` to animate the surface, for example with a phase in the
closure.

`SetAutoRotate(5 * time.Second)` spins the surface around the vertical axis, one
full turn per duration, and is useful to check the rendering speed:

```go
chart.SetAutoRotate(5 * time.Second) // 0 stops the rotation
```

![3D surface](img/surface.png)

## Interaction

| Gesture | Action |
|---|---|
| drag | rotate the scene |
| mouse wheel | zoom |
| double click | reset the camera |

The camera can also be set in code with `SetCamera(yaw, pitch, distance)` and
`ResetCamera()`.

## Tooltips and hover

`WithTooltip()` shows the coordinates of the point or of the surface cell under
the pointer:

```go
scatter := charts3d.NewScatter(charts3d.WithTooltip())
scatter.SetTooltip(true) // or at runtime
```

The value is only shown when the pointer is on a point (for the scatter) or on
the surface. Use `WithHover` to get a callback without a tooltip, or
`WithTooltipFormatter` to change the text:

```go
surface := charts3d.NewSurface(charts3d.WithHover(func(info charts3d.HoverInfo) {
	log.Printf("x=%.2f y=%.2f z=%.2f", info.X, info.Y, info.Z)
}))
```

## Rotation modes

Two modes are available for the automatic rotation:

- `charts3d.RotateY` (default): the chart spins around its vertical axis, the
  plane keeps its horizon and the light stays fixed;
- `charts3d.RotateView`: the whole view turns, and the light follows the camera.

```go
chart.SetRotationMode(charts3d.RotateView)
// or at creation
chart := charts3d.NewSurface(charts3d.WithRotation(charts3d.RotateView))
```

## Options

| Option | Default | Description |
|---|---|---|
| `WithPointRadius` | 4 | Radius of the scatter points |
| `WithCamera` | widget default | Initial yaw, pitch and distance |
| `WithResolution` | 30 | Number of cells of the surface grid |
| `WithHeightScale` | 0.38 | Scale applied to the surface heights |
| `WithEquation` | small wave | Equation of the surface |
| `WithTooltip` | false | Tooltip with the value under the pointer |
| `WithTooltipFormatter` | default | Custom text for the tooltip |
| `WithHover` | none | Callback called with the value under the pointer |

## Demo

```sh
go run ./cmd/charts
```
