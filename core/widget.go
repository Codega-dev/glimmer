// Package core defines glimmer's widget contract: the Widget interface,
// BaseWidget skeleton, Layout interface, SizeHints, and event types. It is
// the lowest layer above render and theme that every widget subpackage
// depends on. core deliberately holds no concrete widgets, no rendering
// helpers, and no system integration — only the framework primitives.
package core

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/internal/measured"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/undo"
)

// Widget is the UI element interface.
//
// **invariant:** Base() returns the non-nil *BaseWidget embedded in the
// implementing type; callers may call Base().* without a nil check.
// Children() returns only widgets whose Parent() is this widget.
type Widget interface {
	ID() string
	Parent() Widget
	SetParent(Widget)
	Update()
	Repaint()
	Bounds() render.Rect
	Children() []Widget
	AddChild(Widget)
	RemoveChild(Widget)
	Measure(c render.Constraints) render.Size
	Layout(r render.Rect)
	Draw(s canvas.Surface)
	SetStyle(s *render.Style)
	Style() *render.Style
	Base() *BaseWidget
}

// DesignActivatable is implemented by widgets that expose an in-place editor a
// design surface can trigger (e.g. on double-click) even while the widget is
// Inert. ColorField opens its HSV color picker; a project widget instead
// opens its source. A host canvas type-asserts this.
//
// **invariant:** DesignActivate opens an editor without mutating the widget's
// value itself — any change flows through the widget's normal change signal.
type DesignActivatable interface {
	// DesignActivate opens the widget's editor at design time.
	DesignActivate()
}

// BaseWidget provides a minimal retained widget implementation.
//
// **invariant:** id is non-empty for every BaseWidget created via
// NewBaseWidget; visible and enabled are both true at construction and
// change only via SetVisible / SetEnabled.
type BaseWidget struct {
	id string
	// self is the outer concrete widget that embeds this BaseWidget.
	// Container widgets register it from their constructor via SetSelf
	// (typically `w.SetSelf(w)`). AddChild / InsertChild / SetChildren
	// use it as the SetParent target for new children — without it,
	// children would get the embedded *BaseWidget as their Parent()
	// and the dispatcher's parent-walks would miss interface
	// implementations that live on the outer struct (CursorTransformer,
	// DropTarget, ScreenSpaceTransformer, ...).
	//
	// Constructors that don't call SetSelf get the embedded BaseWidget
	// as the parent fallback, which is the historical pre-self
	// behaviour. SetSelf is opt-in but every container widget should
	// use it; the conformance test enforces that for widgets that
	// implement interfaces requiring the outer type.
	self         Widget
	parent       Widget
	children     []Widget
	bounds       render.Rect
	visible      bool
	enabled      bool
	access       Access
	needsRepaint bool
	cacheSurface canvas.Surface
	cacheW       int
	cacheH       int
	// cacheBorrowed records that CacheImage handed cacheSurface out (the dnd
	// drag ghost paints through it), so replacing or unmounting the widget
	// must not release it; it is left to the garbage collector.
	cacheBorrowed bool
	style         *render.Style
	// derivedStyle is chrome the widget resolved for *itself* from its own
	// state — a Button's variant × hover/pressed/disabled, say. It is a
	// separate slot from style because SetStyle is the *owner's* channel: a
	// widget that installed its state chrome through SetStyle destroyed
	// whatever styling its owner had asked for on the next state change (and
	// on every layout pass), silently. Explicit overlays derived overlays the
	// theme — see paintStyle.
	derivedStyle *render.Style
	layout       Layout

	// alignMemo remembers the alignment insets the last Measure found, so a
	// parent row asking this widget for them at the width it was measured at
	// does not measure the subtree again. lastAlign keeps the most recent
	// measurement's answer for the same pass even when something deep called
	// ForgetMeasures during it, so a remembered and a forgetful tree lay out
	// alike. See AlignInsets.
	alignMemo   measured.Memo[SizeHints]
	lastAlignW  int
	lastAlignT  int
	lastAlignB  int
	lastAlignOK bool

	// colorBindCancels holds the cancel funcs for every live token→color
	// binding this widget owns: the automatic Style binding (SetStyle) and any
	// explicit BindColor registrations. FireUnmount invokes them all so a
	// detached widget stops re-resolving on theme changes. styleBindCancel is
	// tracked separately so SetStyle can cancel just its own prior hook when the
	// style is replaced, without disturbing BindColor registrations.
	styleBindCancel  func()
	colorBindCancels []func()

	// resolvedStyle memoises theme.ResolveStyle(b.style, themeStyle) for
	// the most recent (b.style, themeStyle) pair so per-frame Draws don't
	// pay the full merge + clone cost every tick. The cache is keyed on
	// pointer identity — both b.style and theme styles are stable until
	// SetStyle / SetTheme runs, at which point one of the input pointers
	// changes and the cache transparently rebuilds.
	resolvedStyle      *render.Style
	resolvedExplicit   *render.Style
	resolvedDerived    *render.Style
	resolvedThemeStyle *render.Style

	// paintOut memoises paintStyle's explicit-over-derived merge on the same
	// pointer-identity terms.
	paintOut      *render.Style
	paintExplicit *render.Style
	paintDerived  *render.Style

	// history is the page-scoped undo timeline this widget participates
	// in. Set by SetHistory and propagated to descendants on AddChild /
	// InsertChild / SetChildren when the descendant has no history of
	// its own. nil means "not enrolled" — History() falls back to a
	// parent walk.
	//
	// This field is the PAGE history (document-level undo). Widgets
	// that own internal mutable state (TextInput, Slider, ColorPicker,
	// ...) keep a separate widget-local history on the widget itself;
	// the local-history field is not on BaseWidget.
	history *undo.History

	// Focusable widgets receive keyboard focus on left-click and become the
	// target for OnKeyDown/OnKeyUp/OnTextInput events.
	Focusable bool

	// StyleRole tags this widget for variant descendant styling
	// (catalog.DescendantRule): a consumer building children in code tags
	// each one ("rule-field", "rule-message"), and a variant's
	// Descendants list styles every matching role through the named
	// child's registered FieldSpecs. Empty matches nothing. Roles are
	// consumer-scoped by convention — prefix them ("rule-", "cell-") so
	// two consumers sharing a subtree never collide.
	StyleRole string

	// SkipTabStop removes a focusable widget from the Tab/Shift+Tab order
	// without giving up click-to-focus: the HTML tabindex="-1" equivalent.
	// Static text (labels) sets it — every caption as a tab stop would
	// make keyboard navigation crawl, while click-drag selection with
	// keyboard copy still works after the click focuses the label.
	SkipTabStop bool

	// Resizable widgets paint a small SE-corner handle and accept a drag on
	// it that mutates Hints.Preferred.W/H — for runtime panel-resize UX
	// (think VS Code's draggable panel corners). The handle lives inside
	// bounds, which means it visually overlaps the bottom-right of the
	// widget's content; that's acceptable for panel-shaped widgets but
	// undesirable for widgets with their own corner content.
	Resizable bool

	// Inert makes the widget hit-transparent: HitTest never returns it as the
	// target, so pointer events fall through to the nearest non-inert ancestor.
	// Its descendants are still hit-tested (a container can be inert while its
	// children remain interactive). Used by design surfaces (the host canvas)
	// to make placed widgets selectable instead of triggering their own
	// behavior — the widget stays fully interactive when not on a canvas.
	Inert bool

	// PrintBreakBefore starts a fresh printed sheet before this widget when
	// the current sheet already holds content; PrintBreakAfter starts one
	// after it (except after the final block). Tier-1 pagination hints for
	// the print pipeline (print DefaultHint) — screen layout
	// ignores them. Persisted and editable like any other Tier-1 bool.
	PrintBreakBefore bool
	PrintBreakAfter  bool

	// Hints constrains how this widget should be measured and how layouts
	// should distribute leftover space to it.
	Hints SizeHints

	// shape selects the widget's corner-shape family. A widget derives its
	// actual corner radius from this role plus its size via theme.ShapeRadius.
	// The zero value is render.ShapeInherit: a widget that doesn't pin its own
	// family follows the theme's global Shape token, so one theme control can
	// restyle every general surface. Intrinsic shapes (chip=Pill, avatar=Pill)
	// pin their family with SetShape. Un-migrated widgets that paint from a
	// style-table BorderRadius and never read Shape() are unaffected.
	shape render.ShapeRole

	// Event callback fields. The dispatcher fires these on hit-tested widgets.
	// Mouse and key events bubble up the parent chain until a handler sets
	// the event's Handled field. Hover/Focus/TextInput do not bubble.
	OnMouseDown   func(*MouseEvent)
	OnMouseUp     func(*MouseEvent)
	OnClick       func(*MouseEvent)
	OnDoubleClick func(*MouseEvent)
	OnContextMenu func(*MouseEvent)
	// OnLongPress is called on the nearest widget, from the long-pressed
	// target upward, that sets it, only when no OnContextMenu handler marked
	// the long-press handled; it does not bubble further.
	OnLongPress func(*MouseEvent)
	OnMouseMove func(*MouseMoveEvent)
	OnHover     func(*HoverEvent)
	OnWheel     func(*WheelEvent)
	// OnPinch is called while two fingers pinch over the widget; the event
	// bubbles up the parent chain until handled, like OnWheel.
	OnPinch     func(*PinchEvent)
	OnKeyDown   func(*KeyEvent)
	OnKeyUp     func(*KeyEvent)
	OnTextInput func(rune)
	OnFocus     func(*FocusEvent)
	OnAppear    func()
	OnDisappear func()
	OnUnmount   func()

	// OnUpdate, when set, runs every frame from Update — the per-frame hook a
	// widget with no bespoke Update override uses to drain an async source's
	// Poll on the UI goroutine (a record-scope container pumping its
	// RecordSource, mirroring the OnUpdate that Label/Badge already carry).
	// Widgets that override Update (Label, Badge, Tree) keep their own field
	// and are responsible for running it themselves.
	OnUpdate func()
}

func NewBaseWidget(id string) *BaseWidget {
	return &BaseWidget{id: id, visible: true, enabled: true, needsRepaint: true}
}

func (b *BaseWidget) ID() string         { return b.id }
func (b *BaseWidget) Parent() Widget     { return b.parent }
func (b *BaseWidget) SetParent(p Widget) { b.parent = p }

func (b *BaseWidget) Update() {
	if b.OnUpdate != nil {
		b.OnUpdate()
	}
}
func (b *BaseWidget) Base() *BaseWidget { return b }
func (b *BaseWidget) IsVisible() bool   { return b.visible && b.access != AccessHidden }
func (b *BaseWidget) IsEnabled() bool   { return b.enabled }

// SetSelf records the outer concrete Widget that embeds this
// BaseWidget. Container widgets call this once at construction —
// typically `w.SetSelf(w)` immediately after `NewBaseWidget` — so
// child SetParent calls (from AddChild / InsertChild / SetChildren)
// see the outer type. See the BaseWidget.self doc comment for the
// rationale.
func (b *BaseWidget) SetSelf(w Widget) {
	b.self = w
	// Re-bind any attached container-binding layout so cells parented before
	// self was registered (or before SetLayout) get reparented to the outer
	// widget. Makes registration order irrelevant.
	if binder, ok := b.layout.(containerBinder); ok {
		binder.BindContainer(b.parentSelf())
	}
}

// parentSelf returns the widget that should be installed as the
// parent of newly-added children: the registered outer self when
// SetSelf was called, the embedded BaseWidget otherwise.
func (b *BaseWidget) parentSelf() Widget {
	if b.self != nil {
		return b.self
	}
	return b
}

// Repaint marks this widget for re-rasterisation and bubbles to ancestors,
// invalidating any composite caches a parent might layer on top of its
// children. Use Repaint when the change might affect a parent's chrome
// or when you're not sure whether a bubble is needed (Add/Remove child,
// SetVisible, layout-affecting changes).
func (b *BaseWidget) Repaint() {
	invalidate(b.id, "repaint")
	b.needsRepaint = true
	if b.parent != nil {
		b.parent.Repaint()
	}
}

// RepaintSelf marks this widget for re-rasterisation without bubbling
// to ancestors. Use it when the change is purely internal — a hover/hot
// index, a focus blink, an animation tick, a selection toggle — i.e.
// the visual delta is contained inside this widget's own surface cache.
// Parents do not redraw their own chrome based on a child's interior
// state, so bubbling those repaints up to the root is wasted work
// (especially per-frame animation Updates that touch the root every tick).
func (b *BaseWidget) RepaintSelf() {
	invalidate(b.id, "self")
	b.needsRepaint = true
}
func (b *BaseWidget) Bounds() render.Rect { return b.bounds }

// SetBounds replaces the widget's bounds, marking the widget for repaint when
// they actually changed. Used by widget subpackages from their Layout()
// override.
//
// The equality check matters: a host may re-run layout every frame (ebiten calls
// Game.Layout once per tick), and dirtying an unmoved widget would re-rasterise
// the entire tree at the frame rate. A widget whose *content* changed marks
// itself through Repaint/RepaintSelf; geometry is what this reports on.
func (b *BaseWidget) SetBounds(r render.Rect) {
	if b.bounds != r {
		if b.bounds.W == r.W && b.bounds.H == r.H {
			invalidatePlace(b.id, "bounds")
		} else {
			invalidate(b.id, "bounds")
		}
		b.needsRepaint = true
	}
	b.bounds = r
}

// Shape returns the widget's corner-shape family. SetShape sets it; widgets
// read it at draw time and resolve a radius from it via theme.ShapeRadius.
func (b *BaseWidget) Shape() render.ShapeRole     { return b.shape }
func (b *BaseWidget) SetShape(s render.ShapeRole) { b.shape = s }

// SetVisible toggles the widget's visibility flag. Read with IsVisible.
func (b *BaseWidget) SetVisible(v bool) {
	if b.visible != v {
		invalidate(b.id, "visible")
	}
	b.visible = v
}

// ProbeVisible sets the visibility flag without marking the widget, for a container
// that tries arrangements of its children while it measures them. Such a container
// runs every frame, and marking a child it hides and shows again would keep the
// window from ever going idle. It does drop what containers remember of their
// measurements, since a hidden child takes no room.
//
// **invariant:** the caller leaves the flag as it found it, or makes the change
// known with SetVisible.
func (b *BaseWidget) ProbeVisible(v bool) {
	if b.visible != v {
		ForgetMeasures()
	}
	b.visible = v
}

// SetEnabled toggles the widget's enabled flag. Read with IsEnabled.
func (b *BaseWidget) SetEnabled(e bool) {
	if b.enabled != e {
		invalidate(b.id, "enabled")
	}
	b.enabled = e
}

// clearRepaint drops the widget's repaint flag without touching the frame
// dirty state; the frame does this after baking the widget into its cache.
func (b *BaseWidget) clearRepaint() { b.needsRepaint = false }

// ClearSubtreeRepaint clears the repaint flag on w and every descendant. A
// frame calls it after baking a subtree into its cache, so the next frame
// sees a clean subtree and reuses the cache. Only the owner of the
// subtree's rendering may call it — no other consumer reads these flags.
func ClearSubtreeRepaint(w Widget) {
	if w == nil {
		return
	}
	w.Base().clearRepaint()
	for _, ch := range w.Children() {
		ClearSubtreeRepaint(ch)
	}
}

// NeedsRepaint reports whether the widget is currently flagged for repaint.
func (b *BaseWidget) NeedsRepaint() bool { return b.needsRepaint }

// LayoutEngine returns the layout strategy attached via SetLayout, or nil.
// (The name avoids conflict with the Layout(r Rect) method that performs
// the layout pass.)
func (b *BaseWidget) LayoutEngine() Layout { return b.layout }

// CacheImage returns the cached chrome surface from the most recent
// DrawCachedSelf call, or nil if the widget hasn't been drawn yet. Used by
// the drag controller to render a translucent ghost while the user drags.
func (b *BaseWidget) CacheImage() canvas.Surface {
	if b.cacheSurface != nil {
		b.cacheBorrowed = true
	}
	return b.cacheSurface
}

// DropCachedSelf forgets the cached layer (the surface, and its recorded
// size) so the next DrawCachedSelf allocates afresh. It does nothing when
// there is no layer. Call it when the widget has stopped painting through
// the cache — e.g. its background and border now paint no pixel, so keeping
// a full-size layer of transparent pixels would waste memory for nothing.
func (b *BaseWidget) DropCachedSelf() {
	if b.cacheSurface == nil {
		return
	}
	b.releaseCachedSelf()
}

// releaseCachedSelf releases the cached layer and forgets it. A layer handed
// out through CacheImage is not released: the drag controller's ghost may
// still be compositing it, so that one is left to the garbage collector.
func (b *BaseWidget) releaseCachedSelf() {
	if b.cacheSurface != nil && !b.cacheBorrowed {
		canvas.ReleaseLayer(b.cacheSurface)
	}
	b.cacheSurface = nil
	b.cacheW = 0
	b.cacheH = 0
	b.cacheBorrowed = false
}

// ClearChildren removes every child permanently: each child gets FireUnmount
// and its parent link is cut, in child order, before the children slice is
// emptied. It is terminal — a cleared child is not coming back; use
// DetachChildren when the caller will re-attach the same widgets. Marks the
// widget for repaint.
func (b *BaseWidget) ClearChildren() {
	for _, c := range b.children {
		if c == nil {
			continue
		}
		FireUnmount(c)
		c.SetParent(nil)
	}
	b.children = b.children[:0]
	b.Repaint()
}

// SetChildren replaces the children slice wholesale. Used by tests and by
// container widgets that fully manage their child set. Every child of the old
// slice that is not present in children (by identity) is unmounted and
// detached; a child present in both slices is left untouched (attached, never
// unmounted). Nil entries in children are skipped.
func (b *BaseWidget) SetChildren(children []Widget) {
	for _, old := range b.children {
		if old == nil || containsWidget(children, old) {
			continue
		}
		FireUnmount(old)
		old.SetParent(nil)
	}
	b.children = children
	parent := b.parentSelf()
	for _, c := range children {
		if c != nil {
			c.SetParent(parent)
			propagateHistory(b, c)
		}
	}
	b.Repaint()
}

func containsWidget(list []Widget, w Widget) bool {
	for _, c := range list {
		if c == w {
			return true
		}
	}
	return false
}

func (b *BaseWidget) Children() []Widget {
	if b.layout != nil {
		if owner, ok := b.layout.(LayoutChildrenOwner); ok {
			return append(append([]Widget{}, b.children...), owner.LayoutChildren()...)
		}
	}
	return b.children
}

// LayoutInputs is what this widget's layout is handed: its own visible
// children, the AddChild set — never a layout's own cells. A layout that owns
// cells (GridLayout) already holds them, so handing Children() to it would lay
// each cell out twice. A container that runs its layout itself
// (inputs.Container) feeds it from here, exactly as Measure and Layout do.
func (b *BaseWidget) LayoutInputs() []Widget {
	return visibleChildren(b.children)
}

// LayoutChildrenOwner is implemented by layouts (like GridLayout) that own
// widgets directly rather than receiving them through the container's
// AddChild path.
//
// **invariant:** LayoutChildren returns every widget the layout owns, so the
// tree walkers (Children, hit-testing) see them as the container's children.
type LayoutChildrenOwner interface {
	LayoutChildren() []Widget
}

// OutOfFlow is implemented by a widget that takes no part in its parent's
// layout: the parent does not measure it, does not give it a slot or a gap,
// and does not call Layout on it. The widget itself owns its bounds.
//
// **invariant:** a widget returning true from OutOfFlow() is excluded from
// layout by VisibleChildren / LayoutInputs and by the no-layout default
// stack, but remains a visible child for drawing, hit-testing and the tree
// walk; its bounds are whatever the widget itself set.
type OutOfFlow interface {
	OutOfFlow() bool
}

func isOutOfFlow(c Widget) bool {
	if c == nil {
		return false
	}
	if o, ok := c.(OutOfFlow); ok && o.OutOfFlow() {
		return true
	}
	return false
}

// visibleChildren returns the children that should participate in layout —
// hidden ones (SetVisible(false)) and out-of-flow ones (OutOfFlow) are
// collapsed: they contribute no size and receive no slot. Returns the input
// slice unchanged when none are hidden or out of flow so the common case
// allocates nothing.
func visibleChildren(children []Widget) []Widget {
	skip := false
	for _, c := range children {
		if c != nil && (!c.Base().IsVisible() || isOutOfFlow(c)) {
			skip = true
			break
		}
	}
	if !skip {
		return children
	}
	out := make([]Widget, 0, len(children))
	for _, c := range children {
		if c != nil && c.Base().IsVisible() && !isOutOfFlow(c) {
			out = append(out, c)
		}
	}
	return out
}

// VisibleChildren returns the children that participate in layout — hidden ones
// (SetVisible(false)) and out-of-flow ones (OutOfFlow) are dropped. Containers that OVERRIDE Measure/Arrange (so
// they don't inherit BaseWidget's filtering) must pass their children through
// this to honor the collapse contract (see layout.TestHiddenChildCollapses).
// The common all-visible case returns the input slice unchanged and allocates
// nothing, so it's a no-op wherever nothing is hidden or out of flow.
func VisibleChildren(children []Widget) []Widget { return visibleChildren(children) }

// CollapseHiddenBounds parks every hidden child at a zero-size rect at origin so
// its stale bounds neither linger on screen nor violate a layout's bounds-
// containment invariant. Out-of-flow children are visible and own their bounds,
// so they are left untouched. Containers that override Layout call this after
// arranging their visible children (BaseWidget.Layout does the same inline).
func CollapseHiddenBounds(children []Widget, origin render.Rect) {
	for _, ch := range children {
		if ch != nil && !ch.Base().IsVisible() && !isOutOfFlow(ch) {
			ch.Layout(render.Rect{X: origin.X, Y: origin.Y, W: 0, H: 0})
		}
	}
}

func (b *BaseWidget) AddChild(w Widget) {
	if w == nil {
		return
	}
	b.children = append(b.children, w)
	w.SetParent(b.parentSelf())
	propagateHistory(b, w)
	b.Repaint()
}

func (b *BaseWidget) RemoveChild(w Widget) {
	if w == nil {
		return
	}
	for i, c := range b.children {
		if c == w {
			b.children = append(b.children[:i], b.children[i+1:]...)
			// Terminal teardown for the detached subtree before its parent
			// link is cut, so OnUnmount handlers can still walk their children.
			FireUnmount(w)
			w.SetParent(nil)
			b.Repaint()
			return
		}
	}
}

// DetachChild removes w from the children slice and cuts its parent link
// without firing FireUnmount. It is the operation for a widget that will be
// attached again (here or elsewhere), so its OnUnmount handlers have not run
// and its theme bindings stay live. A w that is not a child is a no-op. Marks
// the widget for repaint.
func (b *BaseWidget) DetachChild(w Widget) {
	if w == nil {
		return
	}
	for i, c := range b.children {
		if c == w {
			b.children = append(b.children[:i], b.children[i+1:]...)
			w.SetParent(nil)
			b.Repaint()
			return
		}
	}
}

// DetachChildren detaches every child the same way DetachChild does — parent
// link cut, no FireUnmount — empties the children slice and returns the
// detached children in order. Use it when the caller is about to re-attach the
// same widgets; use ClearChildren when the children are being discarded.
func (b *BaseWidget) DetachChildren() []Widget {
	if len(b.children) == 0 {
		return nil
	}
	out := make([]Widget, len(b.children))
	copy(out, b.children)
	for _, c := range out {
		if c != nil {
			c.SetParent(nil)
		}
	}
	b.children = b.children[:0]
	b.Repaint()
	return out
}

// InsertChild splices w into the children slice at index. index is clamped to
// [0, len(b.children)] so callers can pass len(...) for an append, or 0 for
// a prepend, without bounds checks. Mirrors AddChild semantics for parent
// linkage and repaint.
func (b *BaseWidget) InsertChild(w Widget, index int) {
	if w == nil {
		return
	}
	if index < 0 {
		index = 0
	}
	if index > len(b.children) {
		index = len(b.children)
	}
	b.children = append(b.children, nil)
	copy(b.children[index+1:], b.children[index:])
	b.children[index] = w
	w.SetParent(b.parentSelf())
	propagateHistory(b, w)
	b.Repaint()
}

// SetHistory enrolls the widget in h, the page-scoped undo timeline. The
// history is propagated to descendants whose own history is nil — both
// the children currently attached and any future children added via
// AddChild / InsertChild / SetChildren. Children that already have a
// non-nil history are NOT overwritten (explicit assignment beats
// inheritance).
//
// Pass nil to detach this widget. Detach does NOT clear children's
// histories; descendants keep what they have unless explicitly cleared.
// (Closing a tab in the host disposes the document and the History along
// with it; the widgets are gone, so the descendants don't matter.)
func (b *BaseWidget) SetHistory(h *undo.History) {
	b.history = h
	if h == nil {
		return
	}
	for _, c := range b.children {
		if c != nil {
			propagateHistory(b, c)
		}
	}
}

// History returns this widget's page-scoped history. If the local field
// is nil, walks up the parent chain looking for a set ancestor. Returns
// nil if no ancestor has one.
//
// Most calls hit the local field directly because AddChild propagates
// at attach time. The walk-up is a fallback for widgets whose ancestor
// receives SetHistory after the children have been attached.
func (b *BaseWidget) History() *undo.History {
	if b.history != nil {
		return b.history
	}
	if b.parent != nil {
		return b.parent.Base().History()
	}
	return nil
}

// propagateHistory copies parent.history onto child.history when child
// has no history of its own. Recurses into the child's descendants
// because a previously-detached subtree may carry nil through several
// levels.
func propagateHistory(parent *BaseWidget, child Widget) {
	if parent == nil || child == nil || parent.history == nil {
		return
	}
	cb := child.Base()
	if cb == nil || cb.history != nil {
		return
	}
	cb.history = parent.history
	for _, gc := range cb.children {
		if gc != nil {
			propagateHistory(cb, gc)
		}
	}
}

// Default Measure returns the layout's natural size (plus the container's
// own Style.Padding) when a layout is attached, otherwise zero. Widgets that
// override Measure should call ClampToHints on their content size to apply
// Hints + constraints consistently.
func (b *BaseWidget) Measure(c render.Constraints) render.Size {
	natural := render.Size{}
	alignTop, alignBottom := 0, 0
	askedW := c.MaxW
	mark := measured.TakeMark()
	stored := false
	if b.layout != nil {
		// Measure children within our OWN capped width, not the looser incoming
		// constraint. A fixed/max-width container that will be laid out narrower
		// than the constraint must compute a wrapping child's height-for-width at
		// the width it actually gets — otherwise the child wraps to fewer lines
		// here than it paints, the reported height is too short, and the content
		// clips below the container's bottom edge.
		if b.Hints.Max.W > 0 && (c.MaxW <= 0 || b.Hints.Max.W < c.MaxW) {
			c.MaxW = b.Hints.Max.W
		}
		st := render.StyleOrDefault(b.paintStyle())
		inner := DeductPadding(c, st.Padding)
		kids := b.LayoutInputs()
		if am, ok := b.layout.(AlignMeasurer); ok {
			sz, top, bottom := am.MeasureAligned(kids, inner)
			natural = sz.Add(st.Padding)
			alignTop, alignBottom = top, bottom
			stored = true
		} else {
			sz := b.layout.Measure(kids, inner)
			natural = sz.Add(st.Padding)
		}
	}
	out := ClampSize(natural, b.Hints, c)
	if stored {
		b.lastAlignW, b.lastAlignT, b.lastAlignB, b.lastAlignOK = askedW, alignTop, alignBottom, true
		if mark.Current() {
			b.alignMemo.Remember(c, b.Hints, 0, measured.Answer{
				Size:        out,
				AlignTop:    alignTop,
				AlignBottom: alignBottom,
			})
		}
	}
	return out
}

// AlignInsets reports this widget's alignment insets when it is an unpainted
// wrapper around a HorizontalLayout: the row's insets plus this widget's
// padding when the row keeps any. A widget that paints a background or border
// is its own alignment box and reports 0, 0.
func (b *BaseWidget) AlignInsets(width int) (top, bottom int) {
	li, ok := b.layout.(AlignInsetter)
	if !ok {
		return 0, 0
	}
	if ps := b.paintStyle(); ps != nil && ps.PaintsBackgroundBorder() {
		return 0, 0
	}
	if ans, ok := b.alignMemo.Remembered(width, b.Hints, 0); ok {
		top, bottom = ans.AlignTop, ans.AlignBottom
	} else if b.lastAlignOK && b.lastAlignW == width {
		top, bottom = b.lastAlignT, b.lastAlignB
	} else {
		st := render.StyleOrDefault(b.paintStyle())
		innerW := width
		if width > 0 {
			innerW = max(0, width-st.Padding.Left-st.Padding.Right)
		}
		top, bottom = li.AlignInsets(b.LayoutInputs(), innerW)
	}
	if top == 0 && bottom == 0 {
		return 0, 0
	}
	st := render.StyleOrDefault(b.paintStyle())
	return top + st.Padding.Top, bottom + st.Padding.Bottom
}

// ClampToHints applies the widget's Hints and the supplied Constraints to a
// natural content size. Widgets call this from their own Measure override so
// clamping logic stays in one place.
func (b *BaseWidget) ClampToHints(natural render.Size, c render.Constraints) render.Size {
	return ClampSize(natural, b.Hints, c)
}

// SetMinSize / SetMaxSize / SetPreferredSize / SetStretch are convenience
// setters for the Hints field.
func (b *BaseWidget) SetMinSize(w, h int)       { setHint(&b.Hints.Min, render.Size{W: w, H: h}) }
func (b *BaseWidget) SetMaxSize(w, h int)       { setHint(&b.Hints.Max, render.Size{W: w, H: h}) }
func (b *BaseWidget) SetPreferredSize(w, h int) { setHint(&b.Hints.Preferred, render.Size{W: w, H: h}) }
func (b *BaseWidget) SetStretch(h, v int) {
	setHint(&b.Hints.StretchH, h)
	setHint(&b.Hints.StretchV, v)
}

// setHint writes one size hint and, when it changed, drops what containers remember
// of their measurements. It does not mark the frame: the setters never have, so a
// caller that wants the change on screen repaints.
func setHint[T comparable](field *T, v T) {
	if *field != v {
		*field = v
		ForgetMeasures()
	}
}

// SetGridSpan sets how many columns the widget spans in an auto-fit grid
// (layout.NewAutoGridLayout): 0 or 1 is one column, SpanFull is the whole row,
// and a larger count than the grid has columns clamps to the row. The author of
// the parent's file sets it on the child, like SetStretch. Only the auto-fit
// grid reads it.
func (b *BaseWidget) SetGridSpan(n int) { setHint(&b.Hints.Span, n) }

// GridSpan reports the span set with SetGridSpan (0 when unset).
func (b *BaseWidget) GridSpan() int { return b.Hints.Span }

// SetStackAlignH sets the horizontal alignment for stack layout. The zero
// value is StackAlignStretch, which gives the child the inner area's extent
// on the horizontal axis, capped at Hints.Max when it is above zero, placed
// at the start. Callers should trigger a relayout after calling this.
func (b *BaseWidget) SetStackAlignH(a StackAlign) { setHint(&b.Hints.StackAlignH, a) }

// StackAlignH reports the horizontal alignment set with SetStackAlignH.
func (b *BaseWidget) StackAlignH() StackAlign { return b.Hints.StackAlignH }

// SetStackAlignV sets the vertical alignment for stack layout. The zero
// value is StackAlignStretch, which gives the child the inner area's extent
// on the vertical axis, capped at Hints.Max when it is above zero, placed
// at the start. Callers should trigger a relayout after calling this.
func (b *BaseWidget) SetStackAlignV(a StackAlign) { setHint(&b.Hints.StackAlignV, a) }

// StackAlignV reports the vertical alignment set with SetStackAlignV.
func (b *BaseWidget) StackAlignV() StackAlign { return b.Hints.StackAlignV }

// SetFixedSize pins the widget to an exact size on each axis by setting both
// the min and max hint for that axis. A zero value leaves that axis
// unconstrained (intrinsic / auto), so SetFixedSize(200, 0) fixes width to
// 200px and lets height size to content. This is the "Fixed" sizing mode the host emits; widgets that want a fixed size in code use it too.
//
// A fixed Container (inputs.Container) keeps exactly that size: its Measure
// reports the fixed size, and on a fixed axis whose Overflow is left at its
// default it clips content that is larger and scrolls it, with a scrollbar
// only while the content overflows. An Overflow set on the axis (Visible,
// Hidden, Auto, Scroll) wins.
func (b *BaseWidget) SetFixedSize(w, h int) {
	if w > 0 {
		setHint(&b.Hints.Min.W, w)
		setHint(&b.Hints.Max.W, w)
	}
	if h > 0 {
		setHint(&b.Hints.Min.H, h)
		setHint(&b.Hints.Max.H, h)
	}
}

// Default Layout stores bounds and lays out children using attached layout if
// present. Bounds are stored through SetBounds, so an unchanged rect leaves the
// widget clean — see SetBounds for why a re-layout must not imply a repaint.
func (b *BaseWidget) Layout(r render.Rect) {
	b.SetBounds(r)
	if b.layout != nil {
		st := render.StyleOrDefault(b.paintStyle())
		inner := render.Rect{
			X: r.X + st.Padding.Left,
			Y: r.Y + st.Padding.Top,
			W: max(0, r.W-st.Padding.Left-st.Padding.Right),
			H: max(0, r.H-st.Padding.Top-st.Padding.Bottom),
		}
		b.layout.Arrange(b.LayoutInputs(), inner)
	} else {
		// Default: position children stacked at top-left
		y := r.Y
		for _, ch := range b.children {
			if !ch.Base().IsVisible() || isOutOfFlow(ch) {
				continue
			}
			sz := ch.Measure(render.Constraints{MinW: 0, MinH: 0, MaxW: r.W, MaxH: r.H})
			ch.Layout(render.Rect{X: r.X, Y: y, W: sz.W, H: sz.H})
			y += sz.H
		}
	}
	// Collapse hidden children to a zero rect at the origin so their stale
	// bounds neither linger on screen nor violate the layout's bounds-
	// containment invariant.
	CollapseHiddenBounds(b.children, r)
}

// Draw paints the widget's background and border from the explicit style
// overlaid on the derived style (see paintStyle), then draws its children
// clipped to its bounds. A bare BaseWidget with no explicit style still paints
// whatever SetDerivedStyle installed — the derived style is not decoration,
// it is part of what Draw paints.
//
// **invariant:** a bare BaseWidget paints its background and border from the
// explicit style overlaid on the derived style; a style which paints nothing
// costs no layer (no cached surface is kept for it).
func (b *BaseWidget) Draw(s canvas.Surface) {
	if b.paintStyle().PaintsBackgroundBorder() {
		b.DrawCachedSelf(s, func(layer canvas.Surface) {
			render.DrawBackgroundBorder(layer, b.paintStyle(), render.Rect{X: 0, Y: 0, W: b.bounds.W, H: b.bounds.H})
		})
	} else {
		b.DropCachedSelf()
	}
	DrawChildrenClipped(s, b.bounds, b.Children())
	if b.Resizable {
		render.DrawRuntimeResizeHandle(s, b.bounds, theme.Active().Tokens.Primary)
	}
}

// DrawChildrenClipped renders children into a SubImage clipped to bounds so a
// child whose Layout was clamped narrower than its natural content can't
// paint past its parent's edge. When bounds is empty we skip drawing entirely.
//
// Children whose own bounds don't overlap the clip are culled — skipped before
// Draw, not merely pixel-clipped by the SubImage. That relies on the layout
// containment invariant (a child paints only within its bounds), the same
// invariant HitTest assumes; a widget that paints outside its bounds would be
// wrongly culled. For a large scrolled/panned surface this turns an O(children)
// subtree walk into O(visible children).
func DrawChildrenClipped(s canvas.Surface, bounds render.Rect, children []Widget) {
	if len(children) == 0 {
		return
	}
	if bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	clip := image.Rect(bounds.X, bounds.Y, bounds.X+bounds.W, bounds.Y+bounds.H)
	sub := s.SubSurface(clip)
	for _, ch := range children {
		if ch == nil || !ch.Base().IsVisible() {
			continue
		}
		if !ch.Base().Bounds().Overlaps(bounds) {
			continue
		}
		ch.Draw(sub)
	}
}

func (b *BaseWidget) SetStyle(s *render.Style) {
	b.style = s
	b.invalidateStyleCache()
	b.bindStyleTokens()
	b.Repaint()
}
func (b *BaseWidget) Style() *render.Style { return b.style }

// SetDerivedStyle installs the chrome a widget resolved for itself from its own
// (variant × hover/pressed/checked/disabled). It is the widget's channel,
// not the caller's: an explicit style set through SetStyle still overlays it, so
// re-deriving on every state change and every layout pass no longer discards the
// owner's styling. Widget code that used to call SetStyle on itself calls this.
//
// **invariant:** a bare BaseWidget paints its background and border from the
// explicit style overlaid on the derived style, so a derived-only swatch still
// shows its colour.
func (b *BaseWidget) SetDerivedStyle(s *render.Style) {
	b.derivedStyle = s
	b.invalidateStyleCache()
	b.Repaint()
}

// DerivedStyle returns the widget's own state-derived chrome (nil when the
// widget doesn't derive one). Widgets compare against it to decide whether a
// re-derived style actually changed before installing it.
func (b *BaseWidget) DerivedStyle() *render.Style { return b.derivedStyle }

func (b *BaseWidget) invalidateStyleCache() {
	b.resolvedStyle = nil
	b.resolvedExplicit = nil
	b.resolvedDerived = nil
	b.resolvedThemeStyle = nil
	b.paintOut = nil
	b.paintExplicit = nil
	b.paintDerived = nil
}

// paintStyle merges the owner's explicit style over the widget's derived chrome.
// Either being nil returns the other untouched, so a widget with only one of the
// two pays no merge and hands back a stable pointer.
func (b *BaseWidget) paintStyle() *render.Style {
	if b.derivedStyle == nil {
		return b.style
	}
	if b.style == nil {
		return b.derivedStyle
	}
	if b.paintOut != nil && b.paintExplicit == b.style && b.paintDerived == b.derivedStyle {
		return b.paintOut
	}
	b.paintOut = theme.ResolveStyle(b.style, b.derivedStyle)
	b.paintExplicit = b.style
	b.paintDerived = b.derivedStyle
	return b.paintOut
}

// bindStyleTokens resolves any token reference carried in the current style's
// *Token fields into the matching literal color, and — when at least one is
// present — registers a theme-change hook that re-resolves them on a live
// SetTheme and repaints. The prior hook (if any) is cancelled first so replacing
// the style never leaks a binding. Unresolvable refs leave the existing literal
// untouched (never transparent black).
func (b *BaseWidget) bindStyleTokens() {
	if b.styleBindCancel != nil {
		b.styleBindCancel()
		b.styleBindCancel = nil
	}
	s := b.style
	if s == nil {
		return
	}
	hasBox := func(bt render.BoxTokens) bool {
		return bt.Left != "" || bt.Top != "" || bt.Right != "" || bt.Bottom != ""
	}
	if s.BackgroundColorToken == "" && s.TextColorToken == "" &&
		s.BorderColorToken == "" && s.GradientStartToken == "" && s.GradientEndToken == "" &&
		!hasBox(s.PaddingTokens) && !hasBox(s.MarginTokens) {
		return
	}
	resolve := func() {
		if c, ok := theme.ResolveColorRef(s.BackgroundColorToken); ok {
			s.BackgroundColor = &c
		}
		if c, ok := theme.ResolveColorRef(s.TextColorToken); ok {
			s.TextColor = &c
		}
		if c, ok := theme.ResolveColorRef(s.BorderColorToken); ok {
			s.BorderColor = &c
		}
		if s.BackgroundGradient != nil {
			if c, ok := theme.ResolveColorRef(s.GradientStartToken); ok {
				s.BackgroundGradient.Start = c
			}
			if c, ok := theme.ResolveColorRef(s.GradientEndToken); ok {
				s.BackgroundGradient.End = c
			}
		}
		tk := theme.Active().Tokens
		resolveBox := func(bt render.BoxTokens, box *render.Box) {
			if v, ok := theme.ParseSpaceValue(bt.Left); ok {
				box.Left = v.Resolve(tk)
			}
			if v, ok := theme.ParseSpaceValue(bt.Top); ok {
				box.Top = v.Resolve(tk)
			}
			if v, ok := theme.ParseSpaceValue(bt.Right); ok {
				box.Right = v.Resolve(tk)
			}
			if v, ok := theme.ParseSpaceValue(bt.Bottom); ok {
				box.Bottom = v.Resolve(tk)
			}
		}
		resolveBox(s.PaddingTokens, &s.Padding)
		resolveBox(s.MarginTokens, &s.Margin)
		// Drop the memoised resolution so the new literals take effect.
		b.invalidateStyleCache()
	}
	resolve()
	b.styleBindCancel = theme.SubscribeThemeChange(func() {
		resolve()
		b.Repaint()
	})
}

// BindColor binds a color slot (any setter — e.g. a widget's SetTextColor) to a
// theme token: it resolves ref now, calls apply, and re-applies on every live
// SetTheme until the widget is unmounted. ref is a theme.ColorRef
// ("token:<palette>/<swatch>"); a literal value is not a valid ref and is
// ignored (callers pass literals straight to the setter instead). The
// registration is cancelled automatically by FireUnmount, so a detached widget
// stops re-resolving. Used for color.RGBA widget *properties*; Style colors bind
// automatically via SetStyle.
func (b *BaseWidget) BindColor(apply func(color.RGBA), ref string) {
	if apply == nil || !theme.IsColorRef(ref) {
		return
	}
	resolve := func() {
		if c, ok := theme.ResolveColorRef(ref); ok {
			apply(c)
		}
	}
	resolve()
	cancel := theme.SubscribeThemeChange(resolve)
	b.colorBindCancels = append(b.colorBindCancels, cancel)
}

// AddUnmountCancel registers a cleanup func invoked by FireUnmount, alongside
// the automatic color-binding teardown. A widget that manages its own removable
// theme hook (e.g. ColorField tracking a token ref) uses this so its hook is
// released when the widget is permanently removed.
func (b *BaseWidget) AddUnmountCancel(cancel func()) {
	if cancel != nil {
		b.colorBindCancels = append(b.colorBindCancels, cancel)
	}
}

// cancelColorBindings tears down every live token→color binding this widget
// owns. Called from FireUnmount so a permanently-removed widget stops resolving
// theme changes (and releases the closures it captured).
func (b *BaseWidget) cancelColorBindings() {
	if b.styleBindCancel != nil {
		b.styleBindCancel()
		b.styleBindCancel = nil
	}
	for _, c := range b.colorBindCancels {
		if c != nil {
			c()
		}
	}
	b.colorBindCancels = nil
}

// EffectiveStyle returns the style the widget actually paints with: the
// theme-resolved style memoised by the last ResolveStyle (i.e. the explicit
// override merged over the widget's derived chrome and its themed defaults), or
// that explicit-over-derived merge when the widget hasn't resolved a themed
// style yet. Use this — not Style() — when you need the *rendered* appearance
// (e.g. a property panel seeding its background swatch from what the user actually
// sees, or a Button reading the padding it will paint), since Style() reports
// only what the owner pinned and is nil whenever the colour comes from the
// widget's own variant or from the theme.
func (b *BaseWidget) EffectiveStyle() *render.Style {
	if b.resolvedStyle != nil {
		return b.resolvedStyle
	}
	return b.paintStyle()
}

// ResolveStyle returns this widget's paint style — the owner's explicit style
// over the widget's derived chrome — merged with the supplied theme fallback,
// memoised against the input pointers so a Draw running every frame doesn't
// repeat the full ResolveStyle + StyleOrDefault work each tick. Callers should
// prefer this method over rolling the merge themselves, both for the cache and
// because it is the one place the explicit → derived → theme order lives.
func (b *BaseWidget) ResolveStyle(themeStyle *render.Style) *render.Style {
	if b.resolvedStyle != nil && b.resolvedExplicit == b.style &&
		b.resolvedDerived == b.derivedStyle && b.resolvedThemeStyle == themeStyle {
		return b.resolvedStyle
	}
	b.resolvedStyle = render.StyleOrDefault(theme.ResolveStyle(b.paintStyle(), themeStyle))
	b.resolvedExplicit = b.style
	b.resolvedDerived = b.derivedStyle
	b.resolvedThemeStyle = themeStyle
	return b.resolvedStyle
}

// SetLayout attaches l and repaints. A layout that also implements the
// unexported containerBinder (GridLayout) receives a back-pointer to the
// container here; that protocol is internal to layout attachment, so a
// layout outside core implements only Layout (and LayoutChildrenOwner when
// it owns widgets directly).
func (b *BaseWidget) SetLayout(l Layout) {
	b.layout = l
	if binder, ok := l.(containerBinder); ok {
		binder.BindContainer(b.parentSelf())
	}
	b.Repaint()
}

// SetLayoutCrossAlign sets the CrossAlign on the currently attached layout,
// if that layout implements CrossAlignSetter (HorizontalLayout, VerticalLayout).
// No-op when no layout is set or the layout doesn't support CrossAlign.
func (b *BaseWidget) SetLayoutCrossAlign(align Align) {
	if setter, ok := b.layout.(CrossAlignSetter); ok {
		setter.SetCrossAlign(align)
	}
}

// containerBinder lets a Layout receive a back-pointer to its container the
// moment it's attached. Used by GridLayout (and any layout that needs to
// resolve coordinates against its host) so layouts can answer queries that
// require the container reference without forcing every layout caller to
// pass it explicitly.
type containerBinder interface {
	BindContainer(Widget)
}

// maxCacheDim caps the per-widget offscreen cache surface. A widget sized
// larger than the GPU texture limit — e.g. a fat-fingered fixed size in the
// host — can't be backed by a single Ebiten image: the atlas allocator
// panics ("image being put on an atlas is too big"). Clamping degrades a
// pathological size to a clipped render instead of crashing the whole app.
//
// 8192 clears every realistic widget (even a tall scroll-content background)
// while staying within the texture limit of any modern GPU (DirectX FL10+ /
// OpenGL 3+ guarantee ≥ 8192), so the clamp only bites pathological sizes.
// Shared with render.getCachedBackgroundBorderSurface so a widget's cache layer
// and its background surface clamp to the same bound (else they'd disagree on
// an over-tall widget).
const maxCacheDim = render.MaxSurfaceDim

// clampCacheDim caps a cache-surface request at maxCacheDim per axis.
func clampCacheDim(w, h int) (int, int) {
	if w > maxCacheDim {
		w = maxCacheDim
	}
	if h > maxCacheDim {
		h = maxCacheDim
	}
	return w, h
}

// DrawCachedSelf renders the widget's chrome via a per-widget surface cache.
// The painter callback receives a layer image whose top-left is (0,0); the
// final image is then translated to the widget's bounds. Widgets call this
// from Draw() to avoid re-rasterising static chrome every frame.
func (b *BaseWidget) DrawCachedSelf(s canvas.Surface, painter func(layer canvas.Surface)) {
	if b.bounds.W <= 0 || b.bounds.H <= 0 {
		return
	}
	cw, ch := clampCacheDim(b.bounds.W, b.bounds.H)
	// Only a size change forces a new layer; a plain repaint clears the existing
	// one in place. That distinction is the whole point: on the GPU backend a
	// layer is a texture that ebiten frees only when the GC collects its
	// pointer-sized wrapper, so reallocating one per repaint grows resident
	// memory far faster than the GC has any reason to run. The layer is created
	// from s, which is what matches it to s's backend — a tree is drawn by one
	// backend for its lifetime, so the layer stays valid across frames.
	if b.cacheSurface == nil || b.cacheW != cw || b.cacheH != ch {
		if b.cacheSurface != nil && !b.cacheBorrowed {
			canvas.ReleaseLayer(b.cacheSurface)
		}
		b.cacheW = cw
		b.cacheH = ch
		b.cacheSurface = s.NewLayer(cw, ch)
		b.cacheBorrowed = false
		b.needsRepaint = true
		frameGen.Add(1) // a picture, not a size: measurements hold
	}
	if b.needsRepaint {
		noteRaster(b.id)
		b.cacheSurface.Clear()
		if painter != nil {
			painter(b.cacheSurface)
		}
		b.needsRepaint = false
	}
	s.DrawSurface(b.cacheSurface, image.Pt(b.bounds.X, b.bounds.Y))
}

// FindByID walks the widget tree from root looking for a widget with the
// given ID. Returns nil when no match is found. Walks both AddChild children
// and any layout-owned widgets so callers can resolve named slots regardless
// of the currently-active tab.
func FindByID(root Widget, id string) Widget {
	if root == nil {
		return nil
	}
	if root.ID() == id {
		return root
	}
	var children []Widget
	if owner, ok := root.(AllChildrenOwner); ok {
		children = owner.AllChildren()
	} else {
		children = root.Children()
	}
	for _, c := range children {
		if w := FindByID(c, id); w != nil {
			return w
		}
	}
	return nil
}

// AllChildrenOwner is implemented by widgets that hold multiple child sets
// (TabView pages, Stacked overlays) and want FindByID and FireUnmount to
// consider all of them. A widget author who keeps children outside
// AddChild implements it.
//
// **invariant:** AllChildren returns every child across all of the widget's
// child sets, including those Children() hides (inactive pages).
type AllChildrenOwner interface {
	AllChildren() []Widget
}

// ChildAcceptor is implemented by a widget whose willingness to host children
// depends on how it is configured rather than on its type. A radio group is the
// motivating case: the Card variant's tiles embed widgets, while the Ring and
// Segmented variants have no content slot at all, so the same Go type is a
// container in one configuration and a leaf in another.
//
// A design surface asks this before treating a widget as a drop target. Without
// it the answer comes from the type alone and a drop lands in a widget that can
// never show it — accepted by the model, invisible on screen.
//
// A widget that does not implement this is judged by its type, which is the
// right answer for every container whose capacity does not vary.
//
// **invariant:** while AcceptsChildren reports false, AddChild is a no-op — the
// widget never quietly takes a child it cannot show.
type ChildAcceptor interface {
	// AcceptsChildren reports whether this widget, as currently configured, can
	// host a child handed to AddChild.
	AcceptsChildren() bool
}

// ChildHost is implemented by a container that keeps its children in its own
// fields — a TabView's rail and page stack, a Dialog's body host, a Splitter's
// two panes — rather than in the child list [BaseWidget] manages.
//
// Every widget embedding BaseWidget already answers AddChild / InsertChild /
// RemoveChild through promotion, and those promoted methods write to a list a
// slot container never lays out or draws. A container that overrides AddChild
// and stops there therefore *silently swallows* whatever InsertChild or
// RemoveChild is handed: the child is attached to nothing, or can never be
// detached. Declaring ChildHost is how a container states that all three route
// to the same place, and HonorsChildIndex is how it says whether the caller's
// index means anything.
//
// Tooling that mirrors a live widget tree in its own model (the host's document) asks for this rather than pattern-matching on concrete
// types: a container that appends must be mirrored by an append, or the model
// and the screen disagree about child order. A plain BaseWidget host does not
// implement ChildHost — absence means "BaseWidget's own list, index honoured".
//
// **invariant:** a child passed to AddChild or InsertChild is reachable from
// Children() (or AllChildren(), for a host that hides inactive children), and
// is not reachable after RemoveChild.
type ChildHost interface {
	Widget
	AddChild(w Widget)
	InsertChild(w Widget, index int)
	RemoveChild(w Widget)
	// HonorsChildIndex reports whether InsertChild places the child at the
	// requested slot. A container addressed by slot (Splitter's panes, a
	// Dialog's body, an Accordion's body) returns true; one whose children are
	// a rail or a stack it appends to (TabView, DockArea) returns false, and a
	// caller mirroring the tree must append to match.
	HonorsChildIndex() bool
}

// FireAppear calls OnAppear on w (if set) then propagates to each child
// returned by w.Children(). Because StackedWidget.Children() returns only the
// active page, propagation naturally reaches only the visible subtree.
func FireAppear(w Widget) {
	if w == nil {
		return
	}
	if w.Base().OnAppear != nil {
		w.Base().OnAppear()
	}
	for _, c := range w.Children() {
		FireAppear(c)
	}
}

// FireDisappear is the symmetric counterpart to FireAppear: it calls
// OnDisappear down the *visible* subtree (Children()) when a widget is hidden —
// a StackedWidget fires it on the page it switches away from. The widget may
// reappear later (OnAppear fires again), so OnDisappear is for *pausing*
// transient work — polling, animation, a server refresh timer. For releasing
// resources that must not be recreated on the next show (a goroutine, a file
// handle), use OnUnmount, which is terminal.
func FireDisappear(w Widget) {
	if w == nil {
		return
	}
	if w.Base().OnDisappear != nil {
		w.Base().OnDisappear()
	}
	for _, c := range w.Children() {
		FireDisappear(c)
	}
}

// FireUnmount calls OnUnmount down the *entire* subtree (AllChildren(), so a
// removed StackedWidget tears down its inactive pages too, not just the visible
// one) when a widget is permanently removed from the tree — RemoveChild fires
// it. Unlike OnDisappear this is terminal: the widget is not coming back, so
// it's the place to release what a constructor acquired (stop a goroutine,
// close a handle) without the caller having to remember to tear it down.
func FireUnmount(w Widget) {
	if w == nil {
		return
	}
	if w.Base().OnUnmount != nil {
		w.Base().OnUnmount()
	}
	// Release any live token→color bindings so a detached widget stops
	// re-resolving on theme changes (internal cleanup, distinct from the
	// consumer-facing OnUnmount above).
	w.Base().cancelColorBindings()
	w.Base().releaseCachedSelf()
	children := w.Children()
	if owner, ok := w.(AllChildrenOwner); ok {
		children = owner.AllChildren()
	}
	for _, c := range children {
		FireUnmount(c)
	}
}
