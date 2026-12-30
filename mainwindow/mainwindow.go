package mainwindow

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/emoji"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/internal/measured"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/resize"
	"github.com/ricochet2200/glimmer/theme"

	"github.com/hajimehoshi/ebiten/v2"
)

// MainWindow holds the root widget and all runtime services for a glimmer
// application. It wires the dispatcher to popup, overlay, dnd, and resize
// layers so the complete input and rendering pipeline is ready immediately.
//
// **invariant:** after NewMainWindow returns, all four layers are attached to
// the dispatcher — popup.ShowPopup, overlay.PushOverlay, and dnd drag events
// are functional without any additional setup by the caller.
type MainWindow struct {
	Root       core.Widget
	dispatcher *dispatch.Dispatcher

	// drawn / laid remember what the last DrawRootIfChanged and
	// LayoutIfChanged produced, so an unchanged frame can be skipped.
	drawn, laid frameStamp
	stats       FrameStats

	// themeHook cancels this window's theme-change subscription. Close calls
	// it so a host that replaces its MainWindow (tests do this repeatedly)
	// never accumulates one subscription per window built.
	themeHook func()
}

// frameStamp is what a frame was produced from: the invalidation count
// snapshotted before the work, the target size, and the root. A frame whose
// inputs all match the stamp would come out identical, so it is skipped.
type frameStamp struct {
	valid bool
	gen   uint64
	w, h  int
	root  core.Widget
}

func (s frameStamp) matches(gen uint64, w, h int, root core.Widget) bool {
	return s.valid && s.gen == gen && s.w == w && s.h == h && s.root == root
}

// FrameStats counts the frames DrawRootIfChanged painted and skipped and the
// layout passes LayoutIfChanged ran and skipped since the last TakeFrameStats.
// A host's perf report reads it: an idle window should show nearly every
// frame skipped.
type FrameStats struct {
	Drawn, DrawSkipped     int
	LaidOut, LayoutSkipped int
}

// TakeFrameStats returns the counts accumulated since the previous call and
// resets them.
func (m *MainWindow) TakeFrameStats() FrameStats {
	s := m.stats
	m.stats = FrameStats{}
	return s
}

// NewMainWindow creates a MainWindow for root, attaches all subsystem layers,
// installs the dispatcher as the package-level singleton, and subscribes a
// theme-change hook so the tree repaints on palette switches. A host that
// replaces its MainWindow (building a new one in place of an old one) must
// call Close on the old window first, or the old window's hook keeps firing
// (and keeps the old root reachable) for the life of the process.
//
// Text shows the machine's own emoji from here on, unless the host set another
// source, or nil for none, with canvas.SetEmojiSource.
func NewMainWindow(root core.Widget) *MainWindow {
	installEbitenInput()
	canvas.SetDefaultEmojiSource(emoji.System())

	d := dispatch.NewDispatcher()
	dispatch.SetActiveDispatcher(d)

	popupLayer := popup.NewLayer()
	overlayLayer := overlay.NewLayer()
	dragLayer := dnd.NewController()
	resizeLayer := resize.NewHandler(d.CaptureMouse, d.ReleaseMouse)

	d.AttachPopupLayer(popupLayer)
	d.AttachOverlayLayer(overlayLayer)
	d.AttachDragLayer(dragLayer)
	d.AttachResizeLayer(resizeLayer)

	mw := &MainWindow{Root: root, dispatcher: d}
	mw.themeHook = theme.SubscribeThemeChange(func() { mw.invalidateTree() })
	return mw
}

// Close cancels this window's theme-change subscription and fires OnUnmount
// down the whole Root subtree. A host that replaces its MainWindow calls
// Close on the old one first.
func (m *MainWindow) Close() {
	if m.themeHook != nil {
		m.themeHook()
		m.themeHook = nil
	}
	if m.Root != nil {
		core.FireUnmount(m.Root)
	}
}

func (m *MainWindow) invalidateTree() {
	if m.Root == nil {
		return
	}
	repaintAll(m.Root)
	// Overlays and dialogs shown outside the root's tree are detached from
	// their structural parent (Dialog.Show sets no parent and calls
	// overlay.PushOverlay), so the Root walk cannot reach them. Repaint every
	// registered widget overlay too; overlay.Widgets() returns dialogs as well
	// as other overlays.
	for _, w := range overlay.Widgets() {
		repaintAll(w)
	}
}

func repaintAll(w core.Widget) {
	w.Repaint()
	children := w.Children()
	if owner, ok := w.(core.AllChildrenOwner); ok {
		children = owner.AllChildren()
	}
	for _, ch := range children {
		repaintAll(ch)
	}
}

// Dispatcher returns the input dispatcher associated with this window.
func (m *MainWindow) Dispatcher() *dispatch.Dispatcher { return m.dispatcher }

// MeasureAndLayout is the unconditional layout pass: it measures and lays out
// the root for the given size every time it is called. A host that is asked
// for layout every tick should call LayoutIfChanged instead, which runs this
// only when the size, the root or the widget tree changed. Being unconditional, it
// also drops the measurements containers remember (core.ForgetMeasures), so a
// change nobody marked shows.
func (m *MainWindow) MeasureAndLayout(width, height int) {
	core.ForgetMeasures()
	m.layoutPass(width, height)
}

func (m *MainWindow) layoutPass(width, height int) {
	if m.Root == nil {
		return
	}
	_ = m.Root.Measure(render.Constraints{MinW: 0, MinH: 0, MaxW: width, MaxH: height})
	m.Root.Layout(render.Rect{X: 0, Y: 0, W: width, H: height})
}

// LayoutIfChanged runs a layout pass only when the frame could lay out
// differently from the last pass: the size or root changed, or something was
// invalidated since (core.FrameGeneration). A host whose driver asks for
// layout every tick — ebiten calls Game.Layout once per frame — calls this
// instead of MeasureAndLayout so an idle window does no layout work.
//
// The generation is snapshotted before the pass, so a pass that itself moves
// widgets (bounds changes invalidate) is followed by one more pass, and layout
// settles the way the per-frame relayout it replaces did. Every pass measures afresh,
// except that the pass after a scroll step uses what that step measured.
func (m *MainWindow) LayoutIfChanged(width, height int) {
	gen := core.FrameGeneration()
	if m.laid.matches(gen, width, height, m.Root) {
		m.stats.LayoutSkipped++
		return
	}
	m.laid = frameStamp{valid: true, gen: gen, w: width, h: height, root: m.Root}
	m.stats.LaidOut++
	measured.StartPass()
	m.layoutPass(width, height)
}

// DrawRootIfChanged draws the frame only when it could differ from the last
// one it drew: the screen size or root changed, or something was invalidated
// since (core.FrameGeneration). It reports whether it drew.
//
// The host must call ebiten.SetScreenClearedEveryFrame(false) so a skipped
// frame keeps the previous image on screen; this clears the screen itself
// before each frame it does draw. The generation is snapshotted before
// drawing, so invalidations raised while drawing (a first-time cache layer)
// cost one extra frame rather than being lost.
func (m *MainWindow) DrawRootIfChanged(screen *ebiten.Image) bool {
	b := screen.Bounds()
	gen := core.FrameGeneration()
	if m.drawn.matches(gen, b.Dx(), b.Dy(), m.Root) {
		m.stats.DrawSkipped++
		return false
	}
	m.drawn = frameStamp{valid: true, gen: gen, w: b.Dx(), h: b.Dy(), root: m.Root}
	m.stats.Drawn++
	screen.Clear()
	m.DrawRoot(screen)
	return true
}

// DrawRoot draws the full widget tree then paints all overlays (popups, menus,
// tooltips, dialogs, drag ghost) on top.
func (m *MainWindow) DrawRoot(screen *ebiten.Image) {
	// The ebiten screen is the one place we cross from the GPU target into the
	// backend-agnostic Surface seam: everything below draws through canvas.Surface.
	m.DrawSurface(gpu.NewEbitenSurface(screen))
}

// DrawSurface is the frame the live window paints, targeting any Surface. A
// harness passes a CPU surface to photograph the running app — the same tree,
// the same overlays, the same order — so what it captures is what the window
// shows rather than a re-implementation of it. DrawRoot is this with the screen
// wrapped.
func (m *MainWindow) DrawSurface(s canvas.Surface) {
	if m.Root == nil {
		return
	}
	m.Root.Draw(s)
	if m.dispatcher != nil {
		m.dispatcher.DrawOverlays(s)
	}
}

// UpdateRoot drains one frame of input through the dispatcher and then runs
// each widget's per-frame Update (caret blink, animations, etc.).
func (m *MainWindow) UpdateRoot() {
	if m.Root == nil {
		return
	}
	if m.dispatcher != nil {
		m.dispatcher.DispatchFrame(m.Root)
	}
	visited := map[core.Widget]bool{}
	updateWidgetTree(m.Root, visited)
	// Overlays and popups detach from Root when they are shown, so the walk
	// above cannot reach them through the tree. Without this an animating
	// control inside a dialog or a popover — a progress ripple, a text caret —
	// never advances: the state flips but nothing moves, which reads as a dead
	// control. A widget the Root walk already visited is not walked again, so
	// an overlay/popup widget that is also in the Root tree is updated once.
	for _, w := range overlay.Widgets() {
		if visited[w] {
			continue
		}
		updateWidgetTree(w, visited)
	}
	for _, w := range popup.Widgets() {
		if visited[w] {
			continue
		}
		updateWidgetTree(w, visited)
	}
}

func updateWidgetTree(w core.Widget, visited map[core.Widget]bool) {
	if w == nil || visited[w] {
		return
	}
	visited[w] = true
	w.Update()
	for _, child := range w.Children() {
		updateWidgetTree(child, visited)
	}
}
