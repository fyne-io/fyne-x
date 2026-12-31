package sidebar

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// NewSideScroll wraps content in a vertical scroll for the side panel. A
// horizontal drag on the content closes the sidebar, while a vertical drag
// scrolls the content. This keeps the swipe-to-close gesture available over
// buttons and lists on mobile.
//
// Widgets that need horizontal drags themselves, such as entries or sliders,
// should stay outside of this scroll.
func (s *Sidebar) NewSideScroll(content fyne.CanvasObject) fyne.CanvasObject {
	scroll := container.NewVScroll(emptyObject(content))
	return container.NewStack(scroll, newScrollSwipe(s, scroll))
}

// scrollSwipe sits above the scroll and decides on the first movement whether
// the gesture belongs to the sidebar or to the scroll.
type scrollSwipe struct {
	widget.BaseWidget

	sidebar *Sidebar
	scroll  fyne.CanvasObject
	rect    *canvas.Rectangle

	decided    bool
	horizontal bool
	travel     fyne.Delta
}

var _ fyne.Draggable = (*scrollSwipe)(nil)

func newScrollSwipe(s *Sidebar, scroll fyne.CanvasObject) *scrollSwipe {
	swipe := &scrollSwipe{
		sidebar: s,
		scroll:  scroll,
		rect:    canvas.NewRectangle(color.Transparent),
	}
	swipe.ExtendBaseWidget(swipe)
	return swipe
}

func (s *scrollSwipe) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.rect)
}

func (s *scrollSwipe) Dragged(ev *fyne.DragEvent) {
	if !s.decided {
		s.travel.DX += ev.Dragged.DX
		s.travel.DY += ev.Dragged.DY

		absX := max(s.travel.DX, -s.travel.DX)
		absY := max(s.travel.DY, -s.travel.DY)
		if absX == 0 && absY == 0 {
			return
		}
		s.horizontal = absX >= absY
		s.decided = true

		// Send the movement accumulated while deciding, otherwise the first
		// pixels of the gesture are lost.
		first := *ev
		if s.horizontal {
			first.Dragged = fyne.NewDelta(s.travel.DX, 0)
			s.sidebar.drag(&first)
		} else {
			first.Dragged = fyne.NewDelta(0, s.travel.DY)
			if draggable, ok := s.scroll.(fyne.Draggable); ok {
				draggable.Dragged(&first)
			}
		}
		return
	}

	if s.horizontal {
		s.sidebar.drag(ev)
		return
	}
	if draggable, ok := s.scroll.(fyne.Draggable); ok {
		draggable.Dragged(ev)
	}
}

func (s *scrollSwipe) DragEnd() {
	if !s.decided {
		s.travel = fyne.NewDelta(0, 0)
		return
	}

	if s.horizontal {
		s.sidebar.endDrag()
	} else if draggable, ok := s.scroll.(fyne.Draggable); ok {
		draggable.DragEnd()
	}

	s.decided = false
	s.horizontal = false
	s.travel = fyne.NewDelta(0, 0)
}
