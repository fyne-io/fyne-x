package layout

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

var _ fyne.Layout = (*ResponsiveLayout)(nil)

// ResponsiveLayout is the layout that will adapt objects with the responsive rules.
// Each object is laid out with a width ratio depending on the container size
// breakpoint. Ratios are configured with SetRatios, objects without configuration
// use the full width for every breakpoint.
//
// See NewResponsiveLayout for details.
type ResponsiveLayout struct {
	ratios []objectRatios
}

// objectRatios stores the ratios of one object, one per breakpoint.
type objectRatios struct {
	object fyne.CanvasObject
	ratios []float32
}

// Layout will place the size and place the objects following the configured responsive rules.
//
// Implements: fyne.Layout
func (resp *ResponsiveLayout) Layout(objects []fyne.CanvasObject, containerSize fyne.Size) {
	// yes, it may happen
	if len(objects) == 0 || objects[0] == nil {
		return
	}

	// For each object, place it at the right position (currentPos) and resize it.
	var (
		currentPos             = fyne.Position{X: 0, Y: 0} // current position
		shouldCount    bool    = true                      // should we count the number of object in the same line ?
		lineHeight     float32                             // to know the height of the current line
		appliedPadding int                                 // number of padding applied in the current line
	)

	for currentIndex, currentObject := range objects {
		if currentObject == nil || !currentObject.Visible() {
			continue
		}

		if shouldCount {
			// calculate the number of object that can be placed in the same line
			// starting from the current object
			appliedPadding = resp.computeElementInLine(objects[currentIndex:], containerSize)
			shouldCount = false
		}

		// resize the object width using the number of applied paddings
		// and place it at the right position
		currentObject.Resize(
			currentObject.Size().Add(fyne.NewSize(
				theme.Padding()/float32(appliedPadding-1),
				0,
			)),
		)
		currentObject.Move(currentPos)

		// next element X position is the current X + the current width + padding
		currentPos.X += currentObject.Size().Width + theme.Padding()

		lineHeight = float32(math.Max(
			float64(lineHeight),
			float64(currentObject.Size().Height),
		))
		// Manage end of line, the next position overflows, so go to next line.
		if currentPos.X >= containerSize.Width {
			currentPos.X = 0                             // back to left
			currentPos.Y += lineHeight + theme.Padding() // move to the next line
			lineHeight = 0
			shouldCount = true
		}
	}
}

// MinSize return the minimum size of the layout.
//
// Implements: fyne.Layout
func (resp *ResponsiveLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) == 0 {
		return fyne.NewSize(0, 0)
	}

	var h, w, maxHeight float32
	currentY := objects[0].Position().Y

	for _, o := range objects {
		if o == nil || !o.Visible() {
			continue
		}
		// the min width is the max of one item in the container
		w = theme.Padding() + float32(math.Max(
			float64(o.MinSize().Width),
			float64(w),
		))

		// but the height is the sum of all items in the container of the same line
		if o.Position().Y == currentY {
			maxHeight = float32(math.Max(
				float64(maxHeight),
				float64(o.MinSize().Height),
			))
		} else {
			h += maxHeight + theme.Padding()
			maxHeight = o.MinSize().Height
			currentY = o.Position().Y
		}
	}
	h += maxHeight
	return fyne.NewSize(w, h)
}

// calcSize calculate the size to apply to the object based on the container size.
func (resp *ResponsiveLayout) calcSize(o fyne.CanvasObject, containerSize fyne.Size) fyne.Size {
	objectSize := o.MinSize()

	// adapt object width from the configuration
	width := responsiveBreakpoint(containerSize.Width)
	ratios := resp.ratioFor(o)
	var factor float32
	switch {
	case width <= ExtraSmall:
		factor = ratios[0] // extra small
	case width <= Small:
		factor = ratios[1] // small
	case width <= Medium:
		factor = ratios[2] // medium
	case width <= Large:
		factor = ratios[3] // large
	default:
		factor = ratios[4] // extra large
	}

	// resize the object width using the factor
	objectSize.Width = (factor * containerSize.Width) - theme.Padding()
	return objectSize
}

// computeElementInLine resize the objects in the same line and return the number of object contained in the line.
func (resp *ResponsiveLayout) computeElementInLine(objects []fyne.CanvasObject, containerSize fyne.Size) int {
	var lineWidth float32
	count := 1
	for _, o := range objects {
		size := resp.calcSize(o, containerSize)
		o.Resize(size)
		lineWidth += size.Width + theme.Padding()
		if lineWidth > containerSize.Width {
			break
		}
		count++
	}
	return count
}

// SetRatios defines how much of the container width the object should take for each
// breakpoint, in this order: extra small, small, medium, large and extra large.
// Ratios must be greater than 0 and lower than or equal to 1.
//
// Missing ratios reuse the previous one, and the first ratio defaults to 1.
// For example, SetRatios(obj, .5) makes the object half of the container width at
// every breakpoint, while SetRatios(obj, 1, .5) makes it full width for extra small
// and half width for larger sizes.
//
// Calling SetRatios again for the same object replaces its configuration.
func (resp *ResponsiveLayout) SetRatios(object fyne.CanvasObject, ratios ...float32) {
	normalized := normalizeRatios(ratios)
	for i, cfg := range resp.ratios {
		if cfg.object == object {
			resp.ratios[i].ratios = normalized
			return
		}
	}
	resp.ratios = append(resp.ratios, objectRatios{object: object, ratios: normalized})
}

// Ratios returns the ratios configured for the object, one per breakpoint, or nil
// if the object has no configuration.
func (resp *ResponsiveLayout) Ratios(object fyne.CanvasObject) []float32 {
	for _, cfg := range resp.ratios {
		if cfg.object == object {
			return cfg.ratios
		}
	}
	return nil
}

// ratioFor returns the ratio configuration of the object, or the full width
// configuration if the object has not been configured.
func (resp *ResponsiveLayout) ratioFor(object fyne.CanvasObject) []float32 {
	for _, cfg := range resp.ratios {
		if cfg.object == object {
			return cfg.ratios
		}
	}
	return fullWidthRatios
}

// normalizeRatios validates the ratios and returns a slice with exactly one ratio
// per breakpoint, propagating the last provided ratio to the missing ones.
func normalizeRatios(ratios []float32) []float32 {
	if len(ratios) > len(breakpoints) {
		fyne.LogError("Too many responsive ratios", fmt.Errorf(
			"responsive: you declared %d ratios, only the first %d will be used",
			len(ratios), len(breakpoints)))
		ratios = ratios[:len(breakpoints)]
	}

	for _, ratio := range ratios {
		if ratio <= 0 || ratio > 1 {
			panic(fmt.Errorf("responsive: ratio must be > 0 and <= 1, got: %f", ratio))
		}
	}

	normalized := make([]float32, len(breakpoints))
	for i := range normalized {
		switch {
		case i < len(ratios):
			normalized[i] = ratios[i]
		case i == 0:
			normalized[i] = 1
		default:
			normalized[i] = normalized[i-1]
		}
	}
	return normalized
}

// breakpoints lists the breakpoints in the order the ratios are declared.
var breakpoints = [...]responsiveBreakpoint{ExtraSmall, Small, Medium, Large, ExtraLarge}

// fullWidthRatios is the default configuration: all breakpoints use the full container width.
var fullWidthRatios = []float32{1, 1, 1, 1, 1}

// NewResponsiveLayout returns a responsive layout that will adapt objects with the
// responsive rules. Objects are laid out with the full container width until a ratio
// is configured with SetRatios.
//
// Example:
//
//	layout := NewResponsiveLayout()
//	layout.SetRatios(label, 1, .5, .25) // 100% for extra small, 50% for small, 25% for medium and above
//	container := fynecontainer.New(layout, label, button) // button uses 100% for every size
func NewResponsiveLayout() *ResponsiveLayout {
	return &ResponsiveLayout{}
}

// responsiveBreakpoint is a integer representing a breakpoint size as defined in Bootstrap.
//
// See: https://getbootstrap.com/docs/4.0/layout/overview/#responsive-breakpoints
type responsiveBreakpoint float32

const (
	// ExtraSmall is below the smallest breakpoint (mobile vertical).
	ExtraSmall responsiveBreakpoint = 576

	// Small is the smallest breakpoint (mobile vertical).
	Small responsiveBreakpoint = 768

	// Medium is the medium breakpoint (mobile horizontal, tablet vertical).
	Medium responsiveBreakpoint = 992

	// Large is the largest breakpoint (tablet horizontal, small desktop).
	Large responsiveBreakpoint = 1200

	// ExtraLarge is the largest breakpoint (large desktop).
	ExtraLarge responsiveBreakpoint = Large + 1

	// XS is an alias for ExtraSmall
	XS responsiveBreakpoint = ExtraSmall

	// SM is an alias for Small
	SM responsiveBreakpoint = Small

	// MD is an alias for Medium
	MD responsiveBreakpoint = Medium

	// LG is an alias for Large
	LG responsiveBreakpoint = Large

	// XL is an alias for ExtraLarge
	XL responsiveBreakpoint = ExtraLarge
)
