package sidebar

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func newTestSidebarWith(t *testing.T, content, side fyne.CanvasObject, width, height float32) (*Sidebar, *sidebarRenderer, fyne.Canvas) {
	t.Helper()

	test.NewApp()
	s := New(content, side)
	s.SetWidth(200)

	window := test.NewWindow(s)
	t.Cleanup(window.Close)
	window.SetPadded(false)
	window.Resize(fyne.NewSize(width, height))

	return s, test.WidgetRenderer(s).(*sidebarRenderer), fyne.CurrentApp().Driver().CanvasForObject(s)
}

func newTestSidebar(t *testing.T, width, height float32) (*Sidebar, *sidebarRenderer) {
	t.Helper()

	s, r, _ := newTestSidebarWith(t, widget.NewLabel("content"), widget.NewLabel("side"), width, height)
	return s, r
}

func TestSidebar_RendererCreatedBeforeSize(t *testing.T) {
	test.NewApp()
	s := New(widget.NewLabel("content"), widget.NewLabel("side"))
	// Changing a property creates the renderer before the widget has a size.
	s.SetWidth(200)
	assert.False(t, s.modeInitialized)

	window := test.NewWindow(s)
	t.Cleanup(window.Close)
	window.SetPadded(false)
	window.Resize(fyne.NewSize(700, 300))

	assert.True(t, s.modeInitialized)
	assert.True(t, s.Collapsed())
}

func TestSidebar_Docked(t *testing.T) {
	tests := []struct {
		name       string
		side       Side
		sidePos    fyne.Position
		contentPos fyne.Position
	}{
		{"left", Left, fyne.NewPos(0, 0), fyne.NewPos(200, 0)},
		{"right", Right, fyne.NewPos(800, 0), fyne.NewPos(0, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, r := newTestSidebar(t, 1000, 300)
			s.SetSide(tt.side)

			assert.False(t, s.Collapsed())
			assert.Equal(t, tt.sidePos, r.side.Position())
			assert.Equal(t, fyne.NewSize(200, 300), r.side.Size())
			assert.Equal(t, tt.contentPos, r.content.Position())
			assert.Equal(t, fyne.NewSize(800, 300), r.content.Size())
			assert.False(t, r.scrim.Visible())
		})
	}
}

func TestSidebar_AutoCollapse(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)

	assert.True(t, s.Collapsed())
	assert.False(t, r.side.Visible())
	assert.Equal(t, fyne.NewPos(0, 0), r.content.Position())
	assert.Equal(t, fyne.NewSize(700, 300), r.content.Size())
}

func TestSidebar_Overlay(t *testing.T) {
	tests := []struct {
		name     string
		side     Side
		sidePos  fyne.Position
		scrimPos fyne.Position
	}{
		{"left", Left, fyne.NewPos(0, 0), fyne.NewPos(200, 0)},
		{"right", Right, fyne.NewPos(500, 0), fyne.NewPos(0, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, r := newTestSidebar(t, 700, 300)
			s.SetSide(tt.side)
			s.Toggle()

			assert.False(t, s.Collapsed())
			assert.True(t, r.side.Visible())
			assert.True(t, r.scrim.Visible())
			assert.Equal(t, tt.sidePos, r.side.Position())
			assert.Equal(t, fyne.NewSize(200, 300), r.side.Size())
			// the content stays full width below the overlay
			assert.Equal(t, fyne.NewSize(700, 300), r.content.Size())
			assert.Equal(t, tt.scrimPos, r.scrim.Position())
			assert.Equal(t, fyne.NewSize(500, 300), r.scrim.Size())
		})
	}
}

func TestSidebar_OverlayTapCloses(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)
	s.Toggle()

	test.Tap(r.scrim)

	assert.True(t, s.Collapsed())
	assert.False(t, r.side.Visible())
	assert.False(t, r.scrim.Visible())
}

func TestSidebar_ManualCollapse(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)

	s.SetCollapsed(true)

	assert.True(t, s.Collapsed())
	assert.False(t, r.side.Visible())
	assert.Equal(t, fyne.NewSize(1000, 300), r.content.Size())

	s.Toggle()

	assert.False(t, s.Collapsed())
	assert.True(t, r.side.Visible())
	assert.Equal(t, fyne.NewSize(800, 300), r.content.Size())
}

func TestSidebar_WidenRestoresDockedPanel(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)
	assert.True(t, s.Collapsed())

	s.Resize(fyne.NewSize(900, 300))

	assert.False(t, s.Collapsed())
	assert.True(t, r.side.Visible())
	assert.Equal(t, fyne.NewSize(700, 300), r.content.Size())
}

func TestSidebar_BreakpointChange(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)

	s.SetBreakpoint(1200)

	assert.True(t, s.Collapsed())
	assert.False(t, r.side.Visible())

	s.SetBreakpoint(500)

	assert.False(t, s.Collapsed())
	assert.True(t, r.side.Visible())
}

func TestSidebar_CollapseDisabled(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)

	s.SetAutoCollapse(false)

	assert.False(t, s.Collapsed())
	assert.True(t, r.side.Visible())
	assert.Equal(t, fyne.NewSize(500, 300), r.content.Size())
}

func TestSidebar_AnimationsEnabled(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)
	assert.True(t, s.AnimationsEnabled())

	s.SetAnimationsEnabled(false)
	assert.False(t, s.AnimationsEnabled())

	s.SetCollapsed(true)
	assert.False(t, s.animating)
	assert.Nil(t, s.animation)
	assert.Equal(t, float32(0), s.dockedProgress)
	assert.False(t, r.side.Visible())

	s.SetCollapsed(false)
	assert.False(t, s.animating)
	assert.Nil(t, s.animation)
	assert.Equal(t, float32(1), s.dockedProgress)
	assert.True(t, r.side.Visible())
}

func TestSidebar_DisableAnimationsSnaps(t *testing.T) {
	s, _ := newTestSidebar(t, 1000, 300)
	s.animating = true
	s.dockedProgress = 0.5

	s.SetAnimationsEnabled(false)

	assert.False(t, s.animating)
	assert.Equal(t, float32(1), s.dockedProgress)
}

func TestSidebar_DisableAnimationsNarrow(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)
	s.Toggle()
	assert.False(t, s.Collapsed())

	s.animating = true
	s.animProgress = 0.5
	s.SetAnimationsEnabled(false)

	assert.False(t, s.animating)
	assert.Equal(t, float32(1), s.animProgress)

	s.SetCollapsed(true)

	assert.False(t, s.animating)
	assert.False(t, r.side.Visible())
}

func TestSidebar_DockedAnimationProgress(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)

	s.dockedProgress = 0.5
	r.Layout(s.Size())

	assert.Equal(t, float32(-100), r.side.Position().X)
	assert.Equal(t, fyne.NewPos(100, 0), r.content.Position())
	assert.Equal(t, fyne.NewSize(900, 300), r.content.Size())
}

func TestSidebar_OverlayAnimationProgress(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)

	s.animating = true
	s.animScrim = true
	s.animProgress = 0.5
	r.Layout(s.Size())

	assert.Equal(t, float32(-100), r.side.Position().X)
	assert.Equal(t, fyne.NewPos(100, 0), r.scrim.Position())
	assert.Equal(t, fyne.NewSize(600, 300), r.scrim.Size())
}

func TestSidebar_SwipeOpen(t *testing.T) {
	tests := []struct {
		name    string
		side    Side
		start   fyne.Position
		delta   float32
		sidePos fyne.Position
	}{
		{"left", Left, fyne.NewPos(5, 150), 400, fyne.NewPos(0, 0)},
		{"right", Right, fyne.NewPos(695, 150), -400, fyne.NewPos(500, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, r := newTestSidebar(t, 700, 300)
			s.SetSide(tt.side)
			canvas := fyne.CurrentApp().Driver().CanvasForObject(s)

			test.Drag(canvas, tt.start, tt.delta, 0)

			assert.False(t, s.Collapsed())
			assert.True(t, r.side.Visible())
			assert.Equal(t, tt.sidePos, r.side.Position())
		})
	}
}

func TestSidebar_SwipeProgressive(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)

	r.edge.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(60, 0)})

	assert.True(t, s.dragging)
	assert.True(t, r.side.Visible())
	assert.Equal(t, float32(-140), r.side.Position().X)
	assert.Equal(t, fyne.NewSize(700, 300), r.content.Size())

	// Less than a third of the panel: it goes back to its closed state.
	r.edge.DragEnd()

	assert.True(t, s.Collapsed())
	assert.False(t, r.side.Visible())
}

func TestSidebar_SwipeClose(t *testing.T) {
	tests := []struct {
		name  string
		side  Side
		start fyne.Position
		delta float32
	}{
		{"left from content", Left, fyne.NewPos(500, 150), -400},
		{"left from panel", Left, fyne.NewPos(100, 150), -400},
		{"right from content", Right, fyne.NewPos(100, 150), 400},
		{"right from panel", Right, fyne.NewPos(600, 150), 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, r := newTestSidebar(t, 700, 300)
			s.SetSide(tt.side)
			s.Toggle()
			canvas := fyne.CurrentApp().Driver().CanvasForObject(s)

			test.Drag(canvas, tt.start, tt.delta, 0)

			assert.True(t, s.Collapsed())
			assert.False(t, r.side.Visible())
			assert.False(t, r.scrim.Visible())
		})
	}
}

func TestSidebar_SwipeCloseOverButton(t *testing.T) {
	s, _, canvas := newTestSidebarWith(t, widget.NewLabel("content"), container.NewVBox(
		widget.NewButton("Menu item", func() {}),
	), 700, 300)
	s.Toggle()

	test.Drag(canvas, fyne.NewPos(100, 30), -400, 0)

	assert.True(t, s.Collapsed())
}

func TestSidebar_PanelTaps(t *testing.T) {
	tests := []struct {
		name  string
		build func(tapped *bool) (fyne.CanvasObject, fyne.CanvasObject)
		want  bool
	}{
		{
			"block content taps",
			func(tapped *bool) (fyne.CanvasObject, fyne.CanvasObject) {
				button := widget.NewButton("content", func() { *tapped = true })
				return container.NewStack(button), widget.NewLabel("side")
			},
			false,
		},
		{
			"keep side widgets interactive",
			func(tapped *bool) (fyne.CanvasObject, fyne.CanvasObject) {
				button := widget.NewButton("side action", func() { *tapped = true })
				return widget.NewLabel("content"), container.NewStack(button)
			},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tapped := false
			content, side := tt.build(&tapped)
			s, _, canvas := newTestSidebarWith(t, content, side, 700, 300)
			s.Toggle()

			test.TapCanvas(canvas, fyne.NewPos(100, 150))

			assert.Equal(t, tt.want, tapped)
		})
	}
}

func TestSidebar_EdgeTapPassesThrough(t *testing.T) {
	tapped := false
	content := container.NewStack(widget.NewButton("content", func() {
		tapped = true
	}))
	_, _, canvas := newTestSidebarWith(t, content, widget.NewLabel("side"), 700, 300)

	// The edge area is draggable only, so a tap reaches the content below.
	test.TapCanvas(canvas, fyne.NewPos(5, 150))

	assert.True(t, tapped)
}

func TestSidebar_ScrollBlockedBehindOverlay(t *testing.T) {
	content := tallScroll()
	s, _, canvas := newTestSidebarWith(t, content, widget.NewLabel("side"), 700, 300)
	s.Toggle()

	test.Scroll(canvas, fyne.NewPos(100, 150), 0, -100)

	assert.Equal(t, float32(0), content.Offset.Y)
}

func TestSidebar_ScrollInPanel(t *testing.T) {
	side := tallScroll()
	s, _, canvas := newTestSidebarWith(t, widget.NewLabel("content"), side, 700, 300)
	s.Toggle()

	test.Scroll(canvas, fyne.NewPos(100, 150), 0, -100)

	assert.NotEqual(t, float32(0), side.Offset.Y)
}

func TestSidebar_SwipeDisabled(t *testing.T) {
	s, r := newTestSidebar(t, 700, 300)

	s.SetSwipeEnabled(false)

	assert.False(t, r.edge.Visible())
}

func TestSidebar_SetContent(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)
	label := widget.NewLabel("new content")

	s.SetContent(label)

	assert.Same(t, label, s.Content())
	assert.Same(t, label, r.content.Objects[0])
}

func TestSidebar_SetSideContent(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)
	label := widget.NewLabel("new side")

	s.SetSideContent(label)

	assert.Same(t, label, s.SideContent())
	assert.Same(t, label, r.side.Objects[0])
}

func tallContent() fyne.CanvasObject {
	items := make([]fyne.CanvasObject, 0, 50)
	for i := 0; i < 50; i++ {
		items = append(items, widget.NewLabel(fmt.Sprintf("Item %d", i)))
	}
	return container.NewVBox(items...)
}

func tallScroll() *container.Scroll {
	return container.NewVScroll(tallContent())
}

func TestSideScroll_SwipeCloses(t *testing.T) {
	s, _, canvas := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	s.SetSideContent(s.NewSideScroll(container.NewVBox(
		widget.NewButton("Menu item", func() {}),
	)))
	s.Toggle()

	test.Drag(canvas, fyne.NewPos(100, 150), -400, 0)

	assert.True(t, s.Collapsed())
}

func TestSideScroll_NilContent(t *testing.T) {
	s, _, _ := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	s.SetSideContent(s.NewSideScroll(nil))
	s.Toggle()

	assert.NotNil(t, s.SideContent())
}

func TestSideScroll_WheelPassesToScroll(t *testing.T) {
	s, _, canvas := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	side := s.NewSideScroll(tallContent())
	s.SetSideContent(side)
	s.Toggle()

	stack := side.(*fyne.Container)
	scroll := stack.Objects[0].(*container.Scroll)
	test.Scroll(canvas, fyne.NewPos(100, 150), 0, -100)

	assert.NotEqual(t, float32(0), scroll.Offset.Y)
}

func TestSideScroll_KeepsButtonsTappable(t *testing.T) {
	tapped := false
	button := widget.NewButton("Menu item", func() {
		tapped = true
	})
	s, _, canvas := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	s.SetSideContent(s.NewSideScroll(button))
	s.Toggle()

	test.TapCanvas(canvas, fyne.NewPos(100, 20))

	assert.True(t, tapped)
}

type fakeScroll struct {
	widget.BaseWidget

	dragged bool
	ended   bool
}

func (f *fakeScroll) CreateRenderer() fyne.WidgetRenderer {
	return nil
}

func (f *fakeScroll) Dragged(*fyne.DragEvent) {
	f.dragged = true
}

func (f *fakeScroll) DragEnd() {
	f.ended = true
}

func newFakeScrollSwipe(t *testing.T) (*Sidebar, *fakeScroll, *scrollSwipe) {
	t.Helper()

	s, _, _ := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	s.Toggle()

	scroll := &fakeScroll{}
	scroll.ExtendBaseWidget(scroll)
	return s, scroll, newScrollSwipe(s, scroll)
}

func TestScrollSwipe(t *testing.T) {
	tests := []struct {
		name      string
		delta     fyne.Delta
		decided   bool
		dragged   bool
		ended     bool
		collapsed bool
	}{
		{"empty drag", fyne.NewDelta(0, 0), false, false, false, false},
		{"vertical drag", fyne.NewDelta(0, -60), true, true, true, false},
		{"horizontal drag", fyne.NewDelta(-100, 0), true, false, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, scroll, swipe := newFakeScrollSwipe(t)

			swipe.Dragged(&fyne.DragEvent{Dragged: tt.delta})
			assert.Equal(t, tt.decided, swipe.decided)
			assert.Equal(t, tt.dragged, scroll.dragged)
			if tt.decided {
				// A second event goes through the already-decided branch.
				swipe.Dragged(&fyne.DragEvent{Dragged: tt.delta})
			}

			swipe.DragEnd()
			assert.Equal(t, tt.ended, scroll.ended)
			assert.Equal(t, tt.collapsed, s.Collapsed())
		})
	}
}

func TestSideScroll_VerticalDragScrolls(t *testing.T) {
	s, _, _ := newTestSidebarWith(t, widget.NewLabel("content"), nil, 700, 300)
	side := s.NewSideScroll(tallContent())
	s.SetSideContent(side)
	s.Toggle()

	stack := side.(*fyne.Container)
	scroll := stack.Objects[0].(*container.Scroll)
	var draggable fyne.CanvasObject = scroll
	if _, ok := draggable.(fyne.Draggable); !ok {
		t.Skip("the scroll is draggable on mobile builds only")
	}
	swipe := stack.Objects[1].(*scrollSwipe)

	swipe.Dragged(&fyne.DragEvent{Dragged: fyne.NewDelta(0, -100)})
	swipe.DragEnd()

	assert.NotEqual(t, float32(0), scroll.Offset.Y)
}

func TestSidebar_MinSize(t *testing.T) {
	s, r := newTestSidebar(t, 1000, 300)
	contentMin := r.content.MinSize()

	// The panel can become an overlay, so only the content defines the minimum.
	assert.Equal(t, contentMin, r.MinSize())

	s.SetAutoCollapse(false)
	s.SetCollapsed(false)

	expected := fyne.NewSize(contentMin.Width+200, contentMin.Height)
	assert.Equal(t, expected, r.MinSize())
}
