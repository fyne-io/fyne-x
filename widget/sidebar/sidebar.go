// Package sidebar provides an adaptive sidebar composite widget.
//
// A Sidebar displays a main content and a side panel. The panel can be placed
// on the left or the right, has a fixed width and can be collapsed. When the
// widget becomes narrower than a breakpoint, the panel is hidden and the
// application shows its own button to open it again. In that narrow mode the
// panel is displayed over the content instead of moving it aside.
//
// The content and the side panel can be any CanvasObject, so a scroll
// container, a list or a form can be used directly.
//
// The application provides its own button to show or hide the panel, usually
// in the content header, by calling [Sidebar.Toggle]. In narrow mode a swipe
// from the edge of the content reveals the panel progressively, and a swipe on
// the dimmed content or on the panel closes it. Use [Sidebar.SetSwipeEnabled]
// to turn that gesture off.
//
// A scrollable side content keeps its own drag gesture on mobile: dragging on
// it scrolls instead of closing the panel. Use [Sidebar.NewSideScroll] for a
// scroll that gives horizontal drags back to the sidebar.
//
// Showing and hiding the panel is animated, including when the window crosses
// the breakpoint. Use [Sidebar.SetAnimationsEnabled] to make transitions
// immediate for this sidebar; animations also follow
// [fyne.Settings.ShowAnimations].
//
// Example:
//
//	main := container.NewBorder(toolbar, nil, nil, nil, page)
//
//	view := sidebar.New(main, nil)
//	view.SetSideContent(view.NewSideScroll(widget.NewList(...)))
//	view.SetWidth(260)
//	view.SetBreakpoint(800)
//	window.SetContent(view)
package sidebar

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

const (
	defaultWidth      = 280
	defaultBreakpoint = 800

	animationDuration = 200 * time.Millisecond
)

// Side is the edge of the content where the sidebar is displayed.
type Side int

const (
	// Left displays the sidebar on the left of the content.
	Left Side = iota
	// Right displays the sidebar on the right of the content.
	Right
)

// Sidebar is a composite widget that shows a main content and a side panel.
//
// Create it with [New] and change its behaviour with the Set methods. Like any
// Fyne widget, call the methods from the Fyne goroutine. From another
// goroutine, wrap the call in [fyne.Do].
type Sidebar struct {
	widget.BaseWidget

	content  fyne.CanvasObject
	side     fyne.CanvasObject
	renderer *sidebarRenderer

	sidePosition      Side
	width             float32
	breakpoint        float32
	autoCollapse      bool
	swipeEnabled      bool
	animationsEnabled bool

	collapsed   bool
	narrow      bool
	overlayOpen bool

	modeInitialized bool
	dockedProgress  float32

	dragging     bool
	dragProgress float32
	dragOpened   bool

	animating     bool
	animateDocked bool
	animScrim     bool
	animProgress  float32
	animation     *fyne.Animation
}

// New creates a new Sidebar showing content in the main area and side in the
// panel. The panel is displayed on the left, with a width of 280 and a
// breakpoint of 800. A nil object is replaced by an empty transparent area.
func New(content, side fyne.CanvasObject) *Sidebar {
	s := &Sidebar{
		content:           emptyObject(content),
		side:              emptyObject(side),
		width:             defaultWidth,
		breakpoint:        defaultBreakpoint,
		autoCollapse:      true,
		swipeEnabled:      true,
		animationsEnabled: true,

		dockedProgress: 1,
	}
	s.ExtendBaseWidget(s)
	return s
}

// CreateRenderer returns the renderer of this widget.
//
// Implements: fyne.Widget
func (s *Sidebar) CreateRenderer() fyne.WidgetRenderer {
	r := &sidebarRenderer{sidebar: s}
	r.content = container.NewStack(s.content)
	r.side = container.NewStack(s.side)
	r.sideBackground = canvas.NewRectangle(theme.ColorForWidget(theme.ColorNameOverlayBackground, s))
	r.scrimColor = scrimColor(s)
	r.scrimRect = canvas.NewRectangle(r.scrimColor)
	r.scrim = newOverlayArea(r.scrimRect, s, func() { s.SetCollapsed(true) })
	r.edgeRect = canvas.NewRectangle(color.Transparent)
	r.edge = newEdgeArea(r.edgeRect, s)
	r.panel = newOverlayArea(canvas.NewRectangle(color.Transparent), s, nil)
	r.separator = canvas.NewRectangle(theme.ColorForWidget(theme.ColorNameSeparator, s))

	r.objects = []fyne.CanvasObject{
		r.content,
		r.edge,
		r.scrim,
		r.panel,
		r.sideBackground,
		r.side,
		r.separator,
	}
	r.Layout(s.Size())

	s.renderer = r
	return r
}

// Collapsed reports the target state of the sidebar. It returns true when the
// panel is hidden or is being hidden. In narrow mode it reports true when the
// overlay is closed.
func (s *Sidebar) Collapsed() bool {
	return !s.visible()
}

// SetCollapsed hides or shows the sidebar. In narrow mode the sidebar is shown
// as an overlay above the content. The change is animated.
func (s *Sidebar) SetCollapsed(collapsed bool) {
	if s.narrow {
		from := s.overlayFraction()
		if s.overlayOpen == !collapsed && !s.animating {
			return
		}
		s.overlayOpen = !collapsed
		s.animate(from, visibleFraction(!collapsed), false, true)
		s.layoutCurrent()
		return
	}

	from := s.dockedProgress
	if s.collapsed == collapsed && !s.animating {
		return
	}
	s.collapsed = collapsed
	s.animate(from, visibleFraction(!collapsed), true, false)
	s.layoutCurrent()
}

// Toggle switches the sidebar between its opened and collapsed states.
func (s *Sidebar) Toggle() {
	s.SetCollapsed(!s.Collapsed())
}

// Side returns the edge where the sidebar is displayed.
func (s *Sidebar) Side() Side {
	return s.sidePosition
}

// SetSide changes the edge where the sidebar is displayed.
func (s *Sidebar) SetSide(side Side) {
	if s.sidePosition == side {
		return
	}
	s.sidePosition = side
	s.Refresh()
}

// Width returns the width of the sidebar when it is docked.
func (s *Sidebar) Width() float32 {
	return s.width
}

// SetWidth sets the width of the sidebar when it is docked. Values lower than
// one are raised to one.
func (s *Sidebar) SetWidth(width float32) {
	width = max(width, 1)
	if s.width == width {
		return
	}
	s.width = width
	s.Refresh()
}

// Breakpoint returns the width below which the sidebar collapses.
func (s *Sidebar) Breakpoint() float32 {
	return s.breakpoint
}

// SetBreakpoint sets the width below which the sidebar collapses. When the
// auto collapse is disabled the breakpoint is ignored.
func (s *Sidebar) SetBreakpoint(width float32) {
	width = max(width, 1)
	if s.breakpoint == width {
		return
	}
	s.breakpoint = width
	s.Refresh()
}

// AutoCollapse reports whether the sidebar collapses when the widget is
// narrower than its breakpoint.
func (s *Sidebar) AutoCollapse() bool {
	return s.autoCollapse
}

// SetAutoCollapse enables or disables the automatic collapse below the
// breakpoint. When disabled the sidebar keeps the width you gave it and the
// content shrinks next to it.
func (s *Sidebar) SetAutoCollapse(enabled bool) {
	if s.autoCollapse == enabled {
		return
	}
	s.autoCollapse = enabled
	s.Refresh()
}

// AnimationsEnabled reports whether the sidebar transitions are animated.
func (s *Sidebar) AnimationsEnabled() bool {
	return s.animationsEnabled
}

// SetAnimationsEnabled enables or disables the animated transitions for this
// sidebar. When disabled, showing and hiding the panel and crossing the
// breakpoint apply immediately. The swipe gesture remains direct.
//
// This is an additional switch on top of [fyne.Settings.ShowAnimations]: the
// sidebar animates only when both are enabled.
func (s *Sidebar) SetAnimationsEnabled(enabled bool) {
	if s.animationsEnabled == enabled {
		return
	}
	s.animationsEnabled = enabled
	if enabled {
		return
	}

	// Jump to the target state of a transition that may be running.
	s.stopAnimation()
	if s.narrow {
		s.animProgress = visibleFraction(s.overlayOpen)
	} else {
		s.dockedProgress = visibleFraction(!s.collapsed)
	}
	s.layoutCurrent()
}

// SwipeEnabled reports whether a swipe from the edge opens the overlay.
func (s *Sidebar) SwipeEnabled() bool {
	return s.swipeEnabled
}

// SetSwipeEnabled enables or disables the swipe gesture that reveals the
// sidebar when it is collapsed. The gesture is enabled by default.
func (s *Sidebar) SetSwipeEnabled(enabled bool) {
	if s.swipeEnabled == enabled {
		return
	}
	s.swipeEnabled = enabled
	s.Refresh()
}

// Content returns the main content of the sidebar.
func (s *Sidebar) Content() fyne.CanvasObject {
	return s.content
}

// SetContent replaces the main content of the sidebar.
func (s *Sidebar) SetContent(content fyne.CanvasObject) {
	s.content = emptyObject(content)
	if s.renderer != nil {
		s.renderer.setContent(s.renderer.content, s.content)
	}
	s.Refresh()
}

// SideContent returns the content of the side panel.
func (s *Sidebar) SideContent() fyne.CanvasObject {
	return s.side
}

// SetSideContent replaces the content of the side panel.
func (s *Sidebar) SetSideContent(side fyne.CanvasObject) {
	s.side = emptyObject(side)
	if s.renderer != nil {
		s.renderer.setContent(s.renderer.side, s.side)
	}
	s.Refresh()
}

func (s *Sidebar) visible() bool {
	if s.narrow {
		return s.overlayOpen
	}
	return !s.collapsed
}

func (s *Sidebar) scrimVisible() bool {
	switch {
	case s.dragging:
		return true
	case s.animating && !s.animateDocked:
		return s.animScrim
	default:
		return s.overlayOpen
	}
}

func (s *Sidebar) overlayFraction() float32 {
	switch {
	case s.dragging:
		return min(max(s.dragProgress, 0), 1)
	case s.animating && !s.animateDocked:
		return min(max(s.animProgress, 0), 1)
	case s.overlayOpen:
		return 1
	default:
		return 0
	}
}

func (s *Sidebar) updateMode(size fyne.Size) {
	if size.Width <= 0 {
		// The theme and the content can create the renderer before the widget
		// gets its real size. Do not record the layout mode in that case.
		return
	}

	narrow := s.autoCollapse && size.Width < s.breakpoint

	if !s.modeInitialized {
		s.modeInitialized = true
		s.narrow = narrow
		if narrow {
			s.dockedProgress = 0
		}
		return
	}
	if narrow == s.narrow {
		return
	}

	s.narrow = narrow
	s.dragging = false
	s.dragProgress = 0
	if narrow {
		from := s.dockedProgress
		s.dockedProgress = 0
		s.overlayOpen = false
		s.animate(from, 0, false, false)
		return
	}

	from := s.overlayFraction()
	s.overlayOpen = false
	s.collapsed = false
	s.dockedProgress = from
	s.animate(from, 1, true, false)
}

func (s *Sidebar) animate(from, to float32, docked, scrim bool) {
	s.stopAnimation()

	from = min(max(from, 0), 1)
	to = min(max(to, 0), 1)
	app := fyne.CurrentApp()
	if from == to || s.renderer == nil || app == nil || !s.animationsEnabled || !app.Settings().ShowAnimations() {
		if docked {
			s.dockedProgress = to
		} else {
			s.animProgress = to
		}
		return
	}

	s.animating = true
	s.animateDocked = docked
	s.animScrim = scrim
	s.animProgress = from
	if docked {
		s.dockedProgress = from
	}

	anim := fyne.NewAnimation(animationDuration, func(value float32) {
		progress := from + (to-from)*value
		if docked {
			s.dockedProgress = progress
		} else {
			s.animProgress = progress
		}

		if value >= 1 {
			s.animating = false
			s.animation = nil
			if docked {
				s.dockedProgress = to
			} else {
				s.animProgress = to
			}
		}
		s.layoutCurrent()
	})
	anim.Curve = fyne.AnimationEaseOut
	s.animation = anim
	anim.Start()
}

func (s *Sidebar) stopAnimation() {
	if s.animation != nil {
		s.animation.Stop()
		s.animation = nil
	}
	s.animating = false
}

func (s *Sidebar) layoutCurrent() {
	if s.renderer == nil {
		return
	}
	s.renderer.Layout(s.Size())
	canvas.Refresh(s)
}

func (s *Sidebar) panelWidth() float32 {
	return min(max(s.width, 1), max(s.Size().Width, 1))
}

func visibleFraction(visible bool) float32 {
	if visible {
		return 1
	}
	return 0
}

func (s *Sidebar) drag(ev *fyne.DragEvent) {
	if !s.narrow {
		return
	}
	panelWidth := s.panelWidth()
	if panelWidth <= 0 {
		return
	}

	if !s.dragging {
		from := s.overlayFraction()
		s.stopAnimation()
		s.dragging = true
		s.dragOpened = s.overlayOpen
		s.dragProgress = from
	}

	delta := ev.Dragged.DX
	if s.sidePosition == Right {
		delta = -delta
	}
	s.dragProgress = min(max(s.dragProgress+delta/panelWidth, 0), 1)
	s.layoutCurrent()
}

func (s *Sidebar) endDrag() {
	if !s.dragging {
		return
	}

	opened := s.dragProgress > 0.35
	if s.dragOpened {
		opened = s.dragProgress > 0.65
	}

	s.dragging = false
	s.dragProgress = 0
	s.overlayOpen = opened
	s.Refresh()
}

func emptyObject(object fyne.CanvasObject) fyne.CanvasObject {
	if object != nil {
		return object
	}
	return canvas.NewRectangle(color.Transparent)
}

type sidebarRenderer struct {
	sidebar        *Sidebar
	scrim          *overlayArea
	content        *fyne.Container
	side           *fyne.Container
	sideBackground *canvas.Rectangle
	scrimRect      *canvas.Rectangle
	edgeRect       *canvas.Rectangle
	edge           *edgeArea
	panel          *overlayArea
	separator      *canvas.Rectangle
	objects        []fyne.CanvasObject
	scrimColor     color.NRGBA
}

// Layout positions the content, the side panel and the overlay objects.
//
// Implements: fyne.WidgetRenderer
func (r *sidebarRenderer) Layout(size fyne.Size) {
	s := r.sidebar
	s.updateMode(size)

	panelWidth := min(max(s.width, 1), max(size.Width, 1))
	panelPos := fyne.NewPos(0, 0)
	if s.sidePosition == Right {
		panelPos.X = size.Width - panelWidth
	}

	r.content.Resize(size)
	r.content.Move(fyne.NewPos(0, 0))

	if !s.narrow {
		progress := min(max(s.dockedProgress, 0), 1)
		sideWidth := panelWidth * progress
		visible := sideWidth > 0

		pos := fyne.NewPos(sideWidth-panelWidth, 0)
		if s.sidePosition == Right {
			pos.X = size.Width - sideWidth
		}

		setVisible(r.edge, false)
		setVisible(r.scrim, false)
		setVisible(r.panel, false)
		setVisible(r.side, visible)
		setVisible(r.sideBackground, visible)
		setVisible(r.separator, visible)

		r.side.Resize(fyne.NewSize(panelWidth, size.Height))
		r.side.Move(pos)
		r.sideBackground.Resize(fyne.NewSize(panelWidth, size.Height))
		r.sideBackground.Move(pos)

		if visible {
			contentWidth := max(size.Width-sideWidth, 0)
			if s.sidePosition == Left {
				r.content.Move(fyne.NewPos(sideWidth, 0))
			}
			r.content.Resize(fyne.NewSize(contentWidth, size.Height))

			thickness := theme.SizeForWidget(theme.SizeNameSeparatorThickness, s)
			separatorX := size.Width - sideWidth
			if s.sidePosition == Left {
				separatorX = max(sideWidth-thickness, 0)
			}
			r.separator.Move(fyne.NewPos(separatorX, 0))
			r.separator.Resize(fyne.NewSize(thickness, size.Height))
		}

		return
	}

	reveal := panelWidth * s.overlayFraction()
	open := reveal > 0

	if s.sidePosition == Left {
		panelPos.X = reveal - panelWidth
	} else {
		panelPos.X = size.Width - reveal
	}

	setVisible(r.side, open)
	setVisible(r.sideBackground, open)
	setVisible(r.panel, open)
	setVisible(r.separator, false)

	r.side.Resize(fyne.NewSize(panelWidth, size.Height))
	r.side.Move(panelPos)
	r.sideBackground.Resize(fyne.NewSize(panelWidth, size.Height))
	r.sideBackground.Move(panelPos)
	// The panel area sits below the sidebar content. It swallows taps and
	// turns a drag on the panel into a close gesture.
	r.panel.Resize(fyne.NewSize(panelWidth, size.Height))
	r.panel.Move(panelPos)

	showScrim := open && s.scrimVisible()
	setVisible(r.scrim, showScrim)
	if showScrim {
		contentWidth := max(size.Width-reveal, 0)
		scrimPos := fyne.NewPos(0, 0)
		if s.sidePosition == Left {
			scrimPos.X = reveal
		}
		r.scrim.Resize(fyne.NewSize(contentWidth, size.Height))
		r.scrim.Move(scrimPos)
		r.scrimRect.FillColor = withAlpha(r.scrimColor, float32(r.scrimColor.A)*reveal/panelWidth)
	}

	swipe := s.swipeEnabled && !open
	setVisible(r.edge, swipe)
	if swipe {
		edgeWidth := min(theme.SizeForWidget(theme.SizeNameInlineIcon, s), size.Width)
		edgePos := fyne.NewPos(0, 0)
		if s.sidePosition == Right {
			edgePos.X = size.Width - edgeWidth
		}
		r.edge.Resize(fyne.NewSize(edgeWidth, size.Height))
		r.edge.Move(edgePos)
	}

}

// MinSize returns the smallest size the sidebar can occupy. When the sidebar
// can collapse the content alone defines the minimum, because the panel is
// shown as an overlay.
//
// Implements: fyne.WidgetRenderer
func (r *sidebarRenderer) MinSize() fyne.Size {
	s := r.sidebar
	minSize := r.content.MinSize()

	if !s.autoCollapse && !s.collapsed {
		minSize.Width += s.width
		minSize.Height = max(minSize.Height, r.side.MinSize().Height)
	}

	return minSize
}

// Objects returns the objects of the sidebar.
//
// Implements: fyne.WidgetRenderer
func (r *sidebarRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

// Refresh updates the themed objects and lays them out again.
//
// Implements: fyne.WidgetRenderer
func (r *sidebarRenderer) Refresh() {
	s := r.sidebar
	r.sideBackground.FillColor = theme.ColorForWidget(theme.ColorNameOverlayBackground, s)
	r.scrimColor = scrimColor(s)
	r.separator.FillColor = theme.ColorForWidget(theme.ColorNameSeparator, s)

	r.Layout(s.Size())
	canvas.Refresh(s)
}

// Destroy stops a running animation.
//
// Implements: fyne.WidgetRenderer
func (r *sidebarRenderer) Destroy() {
	r.sidebar.stopAnimation()
	if r.sidebar.renderer == r {
		r.sidebar.renderer = nil
	}
}

func (r *sidebarRenderer) setContent(holder *fyne.Container, object fyne.CanvasObject) {
	holder.RemoveAll()
	holder.Add(object)
}

func setVisible(object fyne.CanvasObject, visible bool) {
	if visible {
		object.Show()
		return
	}
	object.Hide()
}

func scrimColor(w fyne.Widget) color.NRGBA {
	return color.NRGBAModel.Convert(theme.ColorForWidget(theme.ColorNameShadow, w)).(color.NRGBA)
}

func withAlpha(c color.NRGBA, alpha float32) color.NRGBA {
	c.A = uint8(min(max(alpha, 0), 255))
	return c
}

// overlayArea is an invisible or dimmed layer above the content. It blocks
// taps when needed and follows a drag to move the sidebar.
type overlayArea struct {
	widget.BaseWidget

	rect      *canvas.Rectangle
	onTapped  func()
	onDragged func(*fyne.DragEvent)
	onDragEnd func()
}

var (
	_ fyne.Tappable   = (*overlayArea)(nil)
	_ fyne.Draggable  = (*overlayArea)(nil)
	_ fyne.Scrollable = (*overlayArea)(nil)
)

func newOverlayArea(rect *canvas.Rectangle, s *Sidebar, tapped func()) *overlayArea {
	a := &overlayArea{
		rect:      rect,
		onTapped:  tapped,
		onDragged: s.drag,
		onDragEnd: s.endDrag,
	}
	a.ExtendBaseWidget(a)
	return a
}

func (a *overlayArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(a.rect)
}

func (a *overlayArea) Tapped(*fyne.PointEvent) {
	if a.onTapped != nil {
		a.onTapped()
	}
}

func (a *overlayArea) Dragged(ev *fyne.DragEvent) {
	if a.onDragged != nil {
		a.onDragged(ev)
	}
}

func (a *overlayArea) DragEnd() {
	if a.onDragEnd != nil {
		a.onDragEnd()
	}
}

// Scrolled stops a scroll event from reaching the content behind the overlay.
// Scrollable widgets inside the sidebar stay above this layer and keep their
// own scrolling.
func (a *overlayArea) Scrolled(*fyne.ScrollEvent) {}

// edgeArea is the invisible strip along the edge of the content. It only
// handles drags, so taps and clicks still reach the content below.
type edgeArea struct {
	widget.BaseWidget

	rect      *canvas.Rectangle
	onDragged func(*fyne.DragEvent)
	onDragEnd func()
}

var _ fyne.Draggable = (*edgeArea)(nil)

func newEdgeArea(rect *canvas.Rectangle, s *Sidebar) *edgeArea {
	a := &edgeArea{
		rect:      rect,
		onDragged: s.drag,
		onDragEnd: s.endDrag,
	}
	a.ExtendBaseWidget(a)
	return a
}

func (a *edgeArea) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(a.rect)
}

func (a *edgeArea) Dragged(ev *fyne.DragEvent) {
	if a.onDragged != nil {
		a.onDragged(ev)
	}
}

func (a *edgeArea) DragEnd() {
	if a.onDragEnd != nil {
		a.onDragEnd()
	}
}
