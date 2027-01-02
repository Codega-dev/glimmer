package dialogs

import (
	"image"
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// MUI-inspired section heights. dlgTitleH covers the title row including its
// top/bottom padding. dlgActionsH covers the footer button row. The gap between
// adjacent action buttons, and between the content and the action row, is
// dlgActionGap() (the GapUnitDefault role); the trailing button's box is inset
// from the right edge by Padding so it aligns with the content column, except a
// trailing Text action whose label is pulled out to the inset (see Layout).
const (
	// dlgBtnH is the Material 3 medium-button height in the actions footer, in
	// SpacingBase multiples: it tracks the medium inputs.Button height floor
	// (buttonMinHeightUnits, 10 units = 40px) so dlgActionsH() equals
	// actionsBandH() for a default action button.
	dlgBtnHMult = 10

	// dlgActionsHNoTitle() is the footer band height when the dialog has no
	// title. Reserves dlgContentTopPad below the action button so the bottom
	// margin matches the top margin, producing equal outer whitespace.

	// Dialog geometry below is in SpacingBase multiples (see dlgSpace).
	// dlgScrollInsetMult is the breathing room between scrolled content and
	// the title/footer dividers at each end of the scrolled extent: at
	// scroll 0 the first line sits this far below the title divider, and at
	// max scroll the last line sits this far above the footer divider.
	dlgScrollInsetMult = 4
)

// unboundedW is the MaxW passed to Measure when a child may take any width.
const unboundedW = math.MaxInt32

// dlgSpace resolves a spacing multiple against the active theme tokens.
func dlgSpace(mult float64) int { return theme.Active().Tokens.Space(mult) }

// dlgScrollbarW is the width of the in-dialog scrollbar drawn in the
// right-padding zone when body content overflows: the theme's scrollbar
// width like every other scroller.
func dlgScrollbarW() int { return dlgSpace(theme.ScrollbarUnits) }

// dlgTitleH is the band height of a one-line title, measured from the Title text role: the
// 24px top pad, the Title role's line height and the 16px gap under the title
// (the Material 3 16dp gap), resolved at call time so a theme change
// re-measures the band.
func dlgTitleH() int {
	line, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	return dlgTitleTopPad() + line + dlgSpace(4)
}

// dlgTitleTopPad is the top padding above the title text's line box: the
// InsetUnitXL role, so the title line starts 24px below the card top.
func dlgTitleTopPad() int { return dlgSpace(theme.InsetUnitXL) }

// dlgActionGap is the gap between adjacent action buttons, between header
// actions, and above the action row (content to actions): the GapUnitDefault role.
func dlgActionGap() int { return dlgSpace(theme.GapUnitDefault) }

// dlgEdgeInset is the space below the action buttons in both titled and
// untitled dialogs: the InsetUnitXL role, so the bottom margin matches the
// 24px top and side insets.
func dlgEdgeInset() int { return dlgSpace(theme.InsetUnitXL) }

// dlgContentTopPad is the vertical padding added above the content area when
// the dialog has no title: the same 24px as the edge inset, so the whitespace
// above the body text and below the action button is symmetric.
func dlgContentTopPad() int { return dlgEdgeInset() }

// bodyTopPad is the space above the body of this dialog: none under a title,
// which brings its own. An edge-anchored banner uses its horizontal Padding for
// it too, so all four sides match (MUI's p:2 on cookie banners), and so does a
// full-screen dialog with no Padding, whose content reaches every edge.
func (d *Dialog) bodyTopPad() int {
	v := d.effectiveVariant()
	switch {
	case d.Title != "":
		return 0
	case v.anchored(), v == DialogFullScreen && d.Padding == 0:
		return d.Padding
	default:
		return dlgContentTopPad()
	}
}

// dlgActionsH is the footer band height when the dialog has a title: the
// action gap above the button plus the button plus the edge inset below.
func dlgActionsH() int { return dlgActionGap() + dlgBtnH() + dlgEdgeInset() }
func dlgBtnH() int     { return dlgSpace(dlgBtnHMult) }

// dlgScreenMargin is the minimum gap between the dialog and the screen edge
// when the content would otherwise grow past it: the ScreenMarginUnits role
// (16px per side).
func dlgScreenMargin() int { return dlgSpace(theme.ScreenMarginUnits) }

// dlgWheelStep is the per-tick scroll amount for mouse-wheel events in
// scrollable dialogs: the ScrollStepUnits role.
func dlgWheelStep() int { return dlgSpace(theme.ScrollStepUnits) }

// dlgScrollInset is the breathing room between scrolled content and the
// title/footer dividers at each end of the scrolled extent.
func dlgScrollInset() int { return dlgSpace(dlgScrollInsetMult) }

// overflowing reports whether the body content exceeds the visible body
// region, i.e. the dialog is actually scrolling. Overflow is still tested as
// contentH > bodyRect.H so a dialog that fits is untouched.
func (d *Dialog) overflowing() bool {
	return d.Scrollable && d.contentH > d.bodyRect.H
}

// scrollExtent is the total scrolled height: the natural content height plus
// an inset at each end so the first/last line never sits flush under a
// divider. Only an overflowing scrollable dialog gets the inset; anything
// that fits keeps the bare content height.
func (d *Dialog) scrollExtent() int {
	if d.overflowing() {
		return d.contentH + 2*dlgScrollInset()
	}
	return d.contentH
}

// scrollBodyBy applies dy to scrollY using the wheel-event sign convention
// (positive dy moves the view up) and returns the part of dy it could not
// apply. It performs the guard, clamp and re-layout shared by OnWheel and
// ScrollBy; ScrollBy converts to and from the Scroller sign convention.
func (d *Dialog) scrollBodyBy(dy int) int {
	if !d.open || !d.Scrollable || d.contentH <= d.bodyRect.H {
		return dy
	}
	before := d.scrollY
	d.scrollY -= dy
	maxScroll := d.scrollExtent() - d.bodyRect.H
	if d.scrollY < 0 {
		d.scrollY = 0
	}
	if d.scrollY > maxScroll {
		d.scrollY = maxScroll
	}
	if body := d.effectiveContent(); body != nil {
		body.Layout(render.Rect{
			X: d.bodyRect.X,
			Y: d.bodyRect.Y + dlgScrollInset() - d.scrollY,
			W: d.bodyRect.W,
			H: d.contentH,
		})
	}
	d.Repaint()
	return dy - (before - d.scrollY)
}

// ScrollBy implements core.Scroller over the dialog body. The horizontal axis
// is not scrollable, so its whole delta is returned unapplied. The vertical
// axis uses the Scroller sign convention (positive dy moves the offset down).
func (d *Dialog) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	return dx, -d.scrollBodyBy(-dy)
}

// ScrollOffset returns the current body scroll offset in pixels (x, y).
func (d *Dialog) ScrollOffset() (x, y int) { return 0, d.scrollY }

// CanScroll implements core.Scroller. The dialog scrolls vertically only, and
// only when it is open, Scrollable, and overflowing.
func (d *Dialog) CanScroll(at render.Point, dx, dy int) bool {
	_ = at
	if !d.open || !d.Scrollable || d.contentH <= d.bodyRect.H {
		return false
	}
	if dx == 0 && dy == 0 {
		return false
	}
	maxScroll := d.scrollExtent() - d.bodyRect.H
	if maxScroll < 0 {
		maxScroll = 0
	}
	if dy != 0 && render.ClampInt(d.scrollY+dy, 0, maxScroll) != d.scrollY {
		return true
	}
	return false
}

var _ core.Scroller = (*Dialog)(nil)

// dlgActionsHNoTitle is the footer band height when the dialog has no title:
// action gap above the button plus dlgContentTopPad below it.
func dlgActionsHNoTitle() int { return dlgActionGap() + dlgBtnH() + dlgContentTopPad() }

// dlgMinW is the minimum dialog width, in SpacingBase multiples.
const dlgMinWMult = 70

func dlgMinW() int { return dlgSpace(dlgMinWMult) }

// dlgThumbMinH is the minimum scrollbar thumb height, in multiples.
const dlgThumbMinHMult = 4

// DialogMaxWidth selects a named breakpoint cap for the dialog's width.
// Mirrors MUI's Dialog `maxWidth` prop. Use SetMaxWidthPx to override with
// a literal pixel cap. None disables the cap (the dialog grows to fit
// content, the legacy behaviour).
type DialogMaxWidth int

const (
	DialogMaxWidthNone DialogMaxWidth = iota
	DialogMaxWidthXS                  // 444 px
	DialogMaxWidthSM                  // 600 px
	DialogMaxWidthMD                  // 960 px
	DialogMaxWidthLG                  // 1280 px
	DialogMaxWidthXL                  // 1920 px
)

// pxForVariant returns the pixel cap for a named MaxWidth variant, or 0
// for None.
func (v DialogMaxWidth) pxForVariant() int {
	switch v {
	case DialogMaxWidthXS:
		return 444
	case DialogMaxWidthSM:
		return 600
	case DialogMaxWidthMD:
		return 960
	case DialogMaxWidthLG:
		return 1280
	case DialogMaxWidthXL:
		return 1920
	default:
		return 0
	}
}

// DialogVariant selects the dialog's presentation: a centred floating modal,
// a full-viewport surface, or an edge-anchored banner. It is the dialog's
// realisation of the framework's Variant convention (see AlertVariant and
// CardVariant).
type DialogVariant int

const (
	// DialogCentered is the default floating modal: centred, rounded, capped
	// by the MaxWidth selector, with a scrim behind it.
	DialogCentered DialogVariant = iota
	// DialogFullScreen covers the viewport with square corners and no scrim.
	DialogFullScreen
	// DialogAnchorTop snaps to the top edge at full width (banner chrome).
	DialogAnchorTop
	// DialogAnchorBottom snaps to the bottom edge at full width.
	DialogAnchorBottom
)

// anchored reports whether the variant docks to a screen edge.
func (v DialogVariant) anchored() bool {
	return v == DialogAnchorTop || v == DialogAnchorBottom
}

// Dialog is a modal overlay. When Visible it blocks events from reaching
// the rest of the tree (via mouse capture) and ESC dismisses. Rendering
// escapes to the overlay layer when visible, so the dialog can be attached
// anywhere in the tree (it still must be in the tree for focus/keyboard
// routing). Dialog is intentionally not a DismissibleOverlay — pushing one
// auto-closes any open dropdown/menu/tooltip but does not close other
// dialogs, allowing nested-dialog stacking.
//
// Structure mirrors MUI's Dialog layout:
//   - Title (optional): drawn in a header band; a title wider than the card
//     wraps and the band grows by a line for each wrapped line.
//   - Content: the body widget, padded horizontally by Padding on each side.
//   - Actions (optional): widgets drawn right-aligned in a fixed-height footer.
//     Add them via AddAction, which also links their parent pointer so event
//     bubbling reaches this dialog's OnMouseDown (which consumes all inside-dialog clicks).
//
// **invariant:** open reflects whether the dialog is currently shown; scrollY
// is clamped to [0, max(0, scrollExtent-bodyRect.H)] whenever it is mutated.
type Dialog struct {
	*core.BaseWidget
	Title   string
	Content core.Widget
	Actions []core.Widget

	// Fill is the dialog card's surface; BackdropColor is the scrim behind it.
	// A zero value follows the theme.
	Fill          theme.ColorValue
	BackdropColor theme.ColorValue

	surfaceStyle    *render.Style
	surfaceStyleKey dialogSurfaceKey
	// HeaderActions are widgets pinned to the trailing (right) edge of the
	// title band — the Material 3 / MUI close-icon slot. Add via AddHeaderAction; the
	// caller supplies the widget (a Button wired to Close) because the
	// dialogs package can't import inputs. Right-aligned, vertically centred in
	// the title band, laid out and hit-tested like Actions.
	HeaderActions []core.Widget
	// Padding is the dialog's per-instance inset in pixels: content sits this
	// far from each card edge, and the footer band reserves it below the
	// action buttons. It stays an int pixel value (rather than a SpaceValue)
	// because garnish's generated widget schema reads and writes it; the
	// default is the InsetUnitXL role resolved at construction.
	Padding                int
	DismissOnBackdropClick bool

	// MaxWidthVariant caps the dialog width to one of the MUI breakpoint
	// presets (XS=444px / SM=600px / MD=960px / LG=1280px / XL=1920px).
	// Use MaxWidthPx for a literal pixel cap; MaxWidthPx wins when both
	// are set. None / 0 means "no cap" — the dialog grows to fit content.
	MaxWidthVariant DialogMaxWidth
	MaxWidthPx      int

	// Scrollable, when true (the default), caps the dialog height to the
	// available screen and scrolls Content vertically when its natural
	// height overflows. Mirrors MUI's `scroll="paper"` (the default).
	// Set to false to disable scrolling and let the dialog grow off-screen
	// (legacy behaviour).
	Scrollable bool

	// BackdropBlur, when true, paints the modal backdrop with a stacked-
	// alpha blur approximation instead of the flat scrim. Opacity comes
	// from Tokens.DialogBackdropOpacity (Material 3 / MUI default 0.50). Ebiten
	// has no native blur, so this is a cheap multi-pass alpha rather than
	// a true Gaussian — but it reads as soft on most surfaces.
	BackdropBlur bool

	// Variant selects the dialog's presentation (centred modal, full-screen,
	// or edge-anchored banner). Zero value DialogCentered. No Size field:
	// the MaxWidthVariant / MaxWidthPx pair already is the size selector.
	Variant DialogVariant

	// FullWidth, when true, stretches the dialog to its maxWidth cap (or
	// the full available viewport width when no cap is set). Mirrors MUI's
	// fullWidth prop — commonly paired with MaxWidthVariant to produce a
	// consistently-wide dialog regardless of content width.
	FullWidth bool

	// HideBackdrop, when true, suppresses the scrim behind the dialog
	// surface. Mirrors MUI's hideBackdrop prop; used for non-modal dialogs
	// that float above the page without blocking interaction.
	HideBackdrop bool

	// DesignMode, when true, makes the dialog paint its surface (background,
	// title, body, action band) inline at its Bounds via Draw — instead of
	// the no-op Draw + overlay-only DrawOverlay used at runtime. It also makes
	// Measure return the full dialog box and Children expose the body/actions
	// even while closed, so a host can lay the dialog out as a normal
	// widget (e.g. the root of a dialog-authoring page). It suppresses all
	// modal machinery: no scrim, no mouse capture, no PushOverlay, no
	// parent-detach. Pure render/layout toggle — adds no runtime state.
	DesignMode bool

	open bool
	// prevFocus remembers the widget that held keyboard focus before this
	// dialog took it in Show, so Close can give focus back. prevFocusTop is
	// the top of that widget's tree at Show time, used to decide whether it
	// is still attached to a live tree at Close time.
	prevFocus    core.Widget
	prevFocusTop core.Widget
	bgClicker    *DialogBackdrop
	dismissed    core.Publisher[struct{}]
	scrollY      int             // current scroll offset in px
	wheel        core.WheelSteps // the part of a pixel the wheel has asked for so far
	contentH     int             // last measured natural content height
	bodyRect     render.Rect

	// screenW/screenH are the screen size Show was given. Kept so the frame can
	// be re-sized against the same screen when the content changes height —
	// a shown dialog is detached, so nothing else will hand it a screen size
	// again until it is re-Shown.
	screenW, screenH int

	// laidGen is the frame generation Update last laid the open dialog out at.
	// laidTitleH is the title band height the last Layout used, so Update
	// re-sizes an open dialog whose title now wraps to another line count.
	laidTitleH int
	laidGen    uint64

	// bodyHost is the lazily-created container that holds children added via
	// AddChild and is arranged by the layout passed to SetLayout — this is
	// what makes a Dialog usable as its own layout host (Vertical/Horizontal/
	// Grid/…) rather than a single-Content frame. nil until the first
	// AddChild/SetLayout call. An explicit SetContent still wins over it; see
	// effectiveContent.
	bodyHost *core.BaseWidget

	// host remembers a tree anchor (the dialog's structural parent, captured
	// in Show before the parent is cleared, and in Layout for the design-mode
	// case) so the nullary Open() can size the modal to the screen. A runtime
	// dialog is out of flow, so Layout is not called by its parent to capture
	// it; without Show's capture a wired Open() after the first Show would
	// have no parent chain to measure against.
	host core.Widget
}

// OutOfFlow reports whether the dialog takes no part in its parent's layout.
// At runtime the dialog owns its screen-space bounds, so it takes no slot or
// gap from its parent. In design mode it keeps its slot and paints inline.
func (d *Dialog) OutOfFlow() bool { return !d.DesignMode }

// IsOpen reports whether the dialog is currently shown.
func (d *Dialog) IsOpen() bool { return d.open }

// ScreenSize reports the screen dimensions the dialog was last shown with
// (the size passed to Show). Nested modals size themselves from it so their
// scrim covers the same screen even when their host is dialog content rather
// than the screen itself. Zero when never shown.
func (d *Dialog) ScreenSize() (w, h int) { return d.screenW, d.screenH }

// SetDesignMode toggles inline (design-surface) rendering. See the DesignMode
// field. Exposed as a method so a host can flip it through a narrow
// interface without importing this package's concrete type.
func (d *Dialog) SetDesignMode(v bool) { d.DesignMode = v }

// ScreenRooted satisfies dispatch.ScreenRooted: the dialog frame and
// every descendant Content / Action widget is laid out in screen-space
// (Show → Layout positions everything in screen pixels), independent of
// the structural parent chain.
func (d *Dialog) ScreenRooted() bool { return true }

// SetOpen toggles the open state without managing capture or overlay
// state. Most callers should use Show()/Close() which also handle capture
// and overlay registration.
func (d *Dialog) SetOpen(v bool) { d.open = v }

// SubscribeDismissed registers fn to be called each time the dialog is hidden.
// Returns a handle that unsubscribes fn when called.
func (d *Dialog) SubscribeDismissed(fn func()) func() {
	return d.dismissed.Subscribe(func(struct{}) { fn() })
}

// AddAction appends w to the Actions footer and sets its parent to this dialog
// so that event bubbling reaches the dialog's OnMouseDown handler.
func (d *Dialog) AddAction(w core.Widget) {
	d.Actions = append(d.Actions, w)
	w.SetParent(d)
}

// AddHeaderAction appends w to the title band's trailing edge (the close-icon
// slot) and links its parent so event bubbling reaches this dialog. Supply an
// icon-variant Button wired to Close(); the dialog positions and hit-tests it.
func (d *Dialog) AddHeaderAction(w core.Widget) {
	d.HeaderActions = append(d.HeaderActions, w)
	w.SetParent(d)
}

// layoutHeaderActions positions the header-action widgets right-aligned in the
// title band, vertically centred. Called from Layout after the body/footer.
func (d *Dialog) layoutHeaderActions(r render.Rect) {
	if len(d.HeaderActions) == 0 {
		return
	}
	bandH := d.titleBandH(r.W)
	if d.Title == "" {
		bandH = dlgTitleTopPad() + dlgBtnH()
	}
	x := r.X + r.W - d.Padding
	for i := len(d.HeaderActions) - 1; i >= 0; i-- {
		w := d.HeaderActions[i]
		sz := w.Measure(render.Constraints{MaxW: r.W})
		x -= sz.W
		y := r.Y + (bandH-sz.H)/2
		w.Layout(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
		x -= dlgActionGap()
	}
}

// actionsBandH returns the footer band height for the current Actions list,
// scaled to the tallest action's measured height. Compact action buttons
// (e.g. SizeSmall) collapse the band the same way they would in a
// hand-built footer — the band stays a fixed margin (the action gap above,
// the edge inset below, or the content top pad below when no title) around
// the actual button height instead of reserving the medium-button height
// unconditionally.
func (d *Dialog) actionsBandH() int {
	if len(d.Actions) == 0 {
		return 0
	}
	maxH := 0
	for _, a := range d.Actions {
		sz := a.Measure(render.Constraints{MaxW: unboundedW})
		if sz.H > maxH {
			maxH = sz.H
		}
	}
	if maxH == 0 {
		maxH = dlgBtnH()
	}
	if d.Title == "" {
		// Mirror dlgActionsHNoTitle(): action gap above + button + content top pad below.
		return dlgActionGap() + maxH + dlgContentTopPad()
	}
	// Mirror dlgActionsH(): action gap above + button + edge inset below.
	return dlgActionGap() + maxH + dlgEdgeInset()
}

// DialogBackdrop is the full-screen scrim behind the dialog content. It's
// distinct from Dialog so the dispatcher can capture clicks on it without
// interfering with the dialog's own children.
//
// **invariant:** DialogBackdrop has no independent state; its parent is
// always the Dialog that owns it, set at Dialog construction.
type DialogBackdrop struct{ *core.BaseWidget }

func NewDialog(id string) *Dialog {
	d := &Dialog{
		BaseWidget:             core.NewBaseWidget(id),
		Padding:                theme.Active().Tokens.Space(theme.InsetUnitXL),
		DismissOnBackdropClick: true,
		Scrollable:             true,
		MaxWidthVariant:        DialogMaxWidthSM,
	}
	d.Focusable = true
	d.bgClicker = &DialogBackdrop{BaseWidget: core.NewBaseWidget(id + "_backdrop")}
	d.OnKeyDown = func(ev *core.KeyEvent) {
		if ev.Key == core.KeyEscape {
			d.Close()
			ev.Handled = true
		}
	}
	// Consume all clicks so they don't bubble past the dialog to widgets
	// underneath. Outside-bounds clicks also dismiss when DismissOnBackdropClick
	// is set.
	d.OnMouseDown = func(ev *core.MouseEvent) {
		// Use ev.ScreenPos rather than ev.Pos: ev.Pos is transformed
		// through any CursorTransformer ancestors (e.g. ScrollArea), but
		// d.Bounds() is always screen-space (set by Show). ScreenPos is
		// populated by the dispatcher with the raw screen-space cursor.
		if !d.Bounds().ContainsPoint(ev.ScreenPos) && d.DismissOnBackdropClick {
			d.Close()
		}
		ev.Handled = true
	}
	// Wheel scrolling for the body region. Only meaningful when
	// Scrollable is true and Content overflows the body. The sign
	// convention matches ScrollArea: ev.DY > 0 (wheel forward) scrolls
	// the view up; ev.DY < 0 (wheel backward) scrolls the view down.
	d.OnWheel = func(ev *core.WheelEvent) {
		if !d.open || !d.Scrollable || d.contentH <= d.bodyRect.H {
			return
		}
		d.scrollBodyBy(d.wheel.Take(ev.DY * float64(dlgWheelStep())))
		ev.Handled = true
	}
	return d
}

// effectiveMaxWidth returns the configured pixel cap, preferring
// MaxWidthPx over MaxWidthVariant. Returns 0 when no cap is set.
func (d *Dialog) effectiveMaxWidth() int {
	if d.MaxWidthPx > 0 {
		return d.MaxWidthPx
	}
	return d.MaxWidthVariant.pxForVariant()
}

// effectiveVariant returns the presentation the render path paints.
func (d *Dialog) effectiveVariant() DialogVariant {
	return d.Variant
}

// SetVariant switches the dialog's presentation.
func (d *Dialog) SetVariant(v DialogVariant) {
	d.Variant = v
	d.Repaint()
}

// SetContent attaches the inner widget shown inside the dialog frame. An
// explicit Content takes precedence over any layout-host children (see
// effectiveContent), so this is the way to install a single bespoke body
// widget (e.g. a ColorWheelChooser) regardless of AddChild/SetLayout use.
func (d *Dialog) SetContent(w core.Widget) {
	if d.Content != nil {
		d.Content.SetParent(nil)
	}
	d.Content = w
	if w != nil {
		w.SetParent(d)
	}
	d.Repaint()
}

// ensureBodyHost lazily creates the internal body container so AddChild /
// SetLayout have something to populate. The host is parented to the dialog
// so screen-space layout and hit-testing flow through normally.
func (d *Dialog) ensureBodyHost() {
	if d.bodyHost == nil {
		d.bodyHost = core.NewBaseWidget(d.ID() + "_body")
		d.bodyHost.SetParent(d)
	}
}

// AddChild adds w to the dialog body, making the Dialog a layout host: the
// children are arranged by the layout set via SetLayout (defaulting to the
// top-left stack a bare BaseWidget uses). Overrides BaseWidget.AddChild so a
// host or caller can compose a multi-widget body without first wrapping
// it in a Container. An explicit SetContent still wins (see effectiveContent).
func (d *Dialog) AddChild(w core.Widget) {
	d.ensureBodyHost()
	d.bodyHost.AddChild(w)
	d.Repaint()
}

// InsertChild places w at index among the dialog body's children. Routed to the
// body host for the same reason as AddChild: the dialog's own BaseWidget child
// list is never laid out or drawn, so a promoted BaseWidget.InsertChild would
// silently swallow the child. A host that drops a widget above an existing
// one in a dialog body needs the index honoured, not an append.
func (d *Dialog) InsertChild(w core.Widget, index int) {
	d.ensureBodyHost()
	d.bodyHost.InsertChild(w, index)
	d.Repaint()
}

// RemoveChild takes w back out of the dialog body. The counterpart to AddChild
// / InsertChild — without it the promoted BaseWidget.RemoveChild searches the
// unused list and leaves the child stranded in the body forever.
func (d *Dialog) RemoveChild(w core.Widget) {
	if d.bodyHost != nil {
		d.bodyHost.RemoveChild(w)
	}
	d.BaseWidget.RemoveChild(w)
	d.Repaint()
}

// HonorsChildIndex reports true: the body host is an ordinary ordered child
// list, so InsertChild's index is the slot the child lands in. Satisfies
// [core.ChildHost].
func (d *Dialog) HonorsChildIndex() bool { return true }

// SetLayout sets the layout engine that arranges the dialog body's children.
// Routes to the internal body host rather than the dialog's own BaseWidget
// (whose layout is unused — Layout positions the title/body/actions bands by
// hand). This is what lets a Dialog be configured like a Container.
func (d *Dialog) SetLayout(l core.Layout) {
	d.ensureBodyHost()
	d.bodyHost.SetLayout(l)
}

// SetLayoutCrossAlign forwards the cross-axis alignment to the body host's
// layout, mirroring SetLayout's routing.
func (d *Dialog) SetLayoutCrossAlign(align core.Align) {
	d.ensureBodyHost()
	d.bodyHost.SetLayoutCrossAlign(align)
}

// effectiveContent returns the widget that fills the body region: the
// explicit Content when one was set via SetContent, otherwise the internal
// layout-host container holding AddChild'd children, otherwise nil. Every
// body measure/layout/draw path goes through this so the two body modes
// (single Content vs layout-arranged children) share one code path.
func (d *Dialog) effectiveContent() core.Widget {
	if d.Content != nil {
		return d.Content
	}
	if d.bodyHost != nil {
		return d.bodyHost
	}
	return nil
}

// Show makes the dialog visible and captures the mouse so events to the
// rest of the tree are blocked. Pass screen size so the backdrop covers
// everything; pass content size for centering.
//
// When MaxWidthVariant or MaxWidthPx is set the dialog width is capped to
// the resolved value (still no narrower than 280px). When Scrollable is
// true (the default) and the content's natural height exceeds the screen,
// the dialog height caps at `screenH - dlgScreenMargin()*2 - title -
// actions` and the body scrolls vertically via mouse-wheel.
func (d *Dialog) Show(screenW, screenH int) {
	d.open = true
	d.scrollY = 0

	// Detach from any structural parent. A modal dialog is logically
	// rooted at the application screen — Show positions its frame and
	// children in screen-space, paint goes through PushOverlay, focus
	// goes through SetFocus. Leaving a structural parent in place is the
	// systemic bug: cursorInWidgetSpace would walk descendants' parent
	// chain through that parent and apply any CursorTransformer it
	// finds (a ScrollArea, a Graph node), corrupting ev.Pos for every
	// handler inside Content. None of the dialog's responsibilities
	// actually need a structural parent.
	if p := d.Parent(); p != nil {
		d.host = p
	}
	d.SetParent(nil)

	d.screenW, d.screenH = screenW, screenH
	d.sizeToScreen()

	// Push first: any open DismissibleOverlay's DismissOverlay runs in the
	// process, and those typically call ReleaseMouse on themselves. If we
	// captured first, the dismissed overlay would wipe our capture and
	// clicks on the new dialog's children would miss — exactly the
	// rename-from-context-menu bug.
	overlay.PushOverlay(d)
	dispatch.CaptureMouse(d)
	if dispatcher := dispatch.ActiveDispatcher(); dispatcher != nil {
		d.prevFocus = dispatcher.Focused()
		d.prevFocusTop = d.prevFocus
		for d.prevFocusTop != nil && d.prevFocusTop.Parent() != nil {
			d.prevFocusTop = d.prevFocusTop.Parent()
		}
		dispatcher.SetFocus(d)
	}
	d.Repaint()
}

// sizeToScreen positions and sizes the dialog frame against the remembered
// screen size and lays it out. Split out of Show so it can be re-run when the
// content changes height (see Update) without repeating Show's one-time modal
// side effects — pushing the overlay, capturing the mouse, taking focus.
// The body's height is measured at the frame's final width, so text that
// wraps there is counted.
func (d *Dialog) sizeToScreen() {
	screenW, screenH := d.screenW, d.screenH

	if d.bgClicker != nil {
		d.bgClicker.SetBounds(render.Rect{X: 0, Y: 0, W: screenW, H: screenH})
	}

	if d.effectiveVariant() == DialogFullScreen {
		d.Layout(render.Rect{X: 0, Y: 0, W: screenW, H: screenH})
		return
	}

	// Use a larger actions band when there is no title so the button has
	// the same outer margin below it as dlgContentTopPad() has above the body.
	actionsH := d.actionsBandH()
	// Top body padding when no title (mirrors MUI's DialogContent 24px top pad).
	bodyTopPad := d.bodyTopPad()

	if d.effectiveVariant().anchored() {
		// Edge-anchored: full width, height driven by content, no MaxWidth cap.
		sz := render.Size{}
		if body := d.effectiveContent(); body != nil {
			sz = body.Measure(render.Constraints{MaxW: screenW - d.Padding*2})
		}
		d.contentH = sz.H
		dlgH := d.titleBandH(screenW) + bodyTopPad + sz.H + actionsH
		y := 0
		if d.effectiveVariant() == DialogAnchorBottom {
			y = screenH - dlgH
		}
		d.Layout(render.Rect{X: 0, Y: y, W: screenW, H: dlgH})
		return
	}

	// Width cap: explicit MaxWidth* override, otherwise fit-to-screen.
	maxW := screenW - dlgScreenMargin()*2
	if cap := d.effectiveMaxWidth(); cap > 0 && cap < maxW {
		maxW = cap
	}

	contentW, contentH := dlgMinW(), 40
	if body := d.effectiveContent(); body != nil {
		sz := body.Measure(render.Constraints{
			MaxW: maxW - d.Padding*2,
			MaxH: 0, // unconstrained vertically; we cap below for scroll.
		})
		contentW, contentH = sz.W, sz.H
	}

	dlgW := contentW + d.Padding*2
	if dlgW < dlgMinW() {
		dlgW = dlgMinW()
	}
	if dlgW > maxW || d.FullWidth {
		dlgW = maxW
	}

	if body := d.effectiveContent(); body != nil {
		if bodyW := dlgW - d.Padding*2; bodyW != maxW-d.Padding*2 {
			contentH = body.Measure(render.Constraints{MaxW: bodyW}).H
		}
	}
	d.contentH = contentH

	titleH := d.titleBandH(dlgW)

	// Height cap: when Scrollable, never grow past screen-margin so the
	// content scrolls within a fixed body region instead of running
	// off-screen.
	maxBodyH := screenH - dlgScreenMargin()*2 - titleH - bodyTopPad - actionsH
	if maxBodyH < 0 {
		maxBodyH = 0
	}
	bodyH := contentH
	if d.Scrollable && bodyH > maxBodyH {
		bodyH = maxBodyH
	}
	dlgH := titleH + bodyTopPad + bodyH + actionsH

	d.Layout(render.Rect{
		X: (screenW - dlgW) / 2,
		Y: (screenH - dlgH) / 2,
		W: dlgW,
		H: dlgH,
	})
}

// Open is the nullary, wireable show: it sizes the modal to the screen from the
// remembered tree anchor (or the dialog's current parent chain) and shows it.
// A connector wires a Button's Clicked to Open() the way it wires Reload(); use
// Show directly when the caller already has the screen size.
// OpenForShot opens the dialog for a picture tool at the resting open
// frame. It uses Show, the same call live code uses, so the shot shows
// the real open chrome.
func (d *Dialog) OpenForShot(screenW, screenH int) {
	d.Show(screenW, screenH)
}

var _ catalog.ShotOpener = (*Dialog)(nil)

func (d *Dialog) Open() {
	anchor := d.host
	if anchor == nil {
		anchor = d
	}
	d.Show(ScreenOf(anchor))
}

// ScreenOf returns the size of the screen w lives on, for a caller of Show or
// one that fits itself to the screen; a plain dialog has OpenIn. The top of a
// tree is laid out at the screen's size, except a surface that floats: Show
// detaches a dialog, so it is the top of its own tree, with the bounds of its
// card, or none once closed. A top with a ScreenSize method answers with the
// screen it was last shown on. Where the top has no size yet, w's own stands in.
func ScreenOf(w core.Widget) (screenW, screenH int) {
	root := core.RootOf(w)
	if d, ok := root.(interface{ ScreenSize() (w, h int) }); ok {
		if screenW, screenH = d.ScreenSize(); screenW > 0 && screenH > 0 {
			return screenW, screenH
		}
	}
	b := root.Bounds()
	if b.W == 0 || b.H == 0 {
		b = w.Bounds()
	}
	return b.W, b.H
}

// OpenIn shows the dialog sized to the screen that host lives on. Use it when
// the dialog was built detached — e.g. a freshly-constructed dialog page opened
// from a signal — so it has no parent chain of its own for Open to derive
// screen bounds from; host supplies one. It walks to the top of host's tree
// (the screen-rooted ancestor) and shows at those dimensions. A nil host falls
// back to Open (self-anchored).
func (d *Dialog) OpenIn(host core.Widget) {
	if host == nil {
		d.Open()
		return
	}
	d.Show(ScreenOf(host))
}

// Close is the wireable dismiss, the pair of Open: it dismisses the dialog and
// releases capture. Show(w, h) is the sized primitive Open calls.
func (d *Dialog) Close() {
	if !d.open {
		return
	}
	d.open = false
	// Use ReleaseMouseFor so a buried capture entry (this dialog with
	// another overlay stacked above it) still gets cleaned up. Plain
	// ReleaseMouse would pop whatever is at the top — wrong when the
	// dialog being hidden isn't the most-recently-captured widget.
	dispatch.ReleaseMouseFor(d)
	overlay.PopOverlay(d)
	d.dismissed.Publish(struct{}{})
	d.restoreFocus()
	d.Repaint()
	// Without a place it takes no clicks from the page that has it as a child. Show gives
	// it one, which a listener of the dismissal may have done already.
	if !d.open {
		d.SetBounds(render.Rect{})
	}
}

// restoreFocus gives keyboard focus back to the widget that held it before
// this dialog was shown, when that widget is still attached to a live tree
// and visible. If it has been removed (or is no longer visible) focus is
// cleared. A dialog that is not the current focus owner does not steal
// focus back.
func (d *Dialog) restoreFocus() {
	prev := d.prevFocus
	top := d.prevFocusTop
	d.prevFocus = nil
	d.prevFocusTop = nil
	if prev == nil {
		return
	}
	dispatcher := dispatch.ActiveDispatcher()
	if dispatcher == nil {
		return
	}
	cur := dispatcher.Focused()
	// Only restore when this dialog (or one of its descendants) still owns
	// focus; otherwise focus moved elsewhere on purpose and must stay.
	owner := false
	if cur == d {
		owner = true
	} else if cur != nil {
		c := cur
		for c != nil && c.Parent() != nil {
			c = c.Parent()
		}
		if c == d {
			owner = true
		}
	}
	if !owner {
		return
	}
	// Attached to a live tree: its top must match the top recorded at Show.
	nowTop := prev
	for nowTop != nil && nowTop.Parent() != nil {
		nowTop = nowTop.Parent()
	}
	if nowTop != top {
		dispatcher.SetFocus(nil)
		return
	}
	if !prev.Base().IsVisible() {
		dispatcher.SetFocus(nil)
		return
	}
	dispatcher.SetFocus(prev)
}

// Measure returns the full dialog box (title band + body content + actions
// band) when DesignMode is set, so a host can size the dialog as an
// ordinary widget. At runtime Measure is unused — Show sizes the modal from
// the content directly — so it falls through to the BaseWidget default.
func (d *Dialog) Measure(c render.Constraints) render.Size {
	if !d.DesignMode {
		return d.BaseWidget.Measure(c)
	}
	bodyTopPad := d.bodyTopPad()
	actionsH := d.actionsBandH()

	contentW, contentH := dlgMinW(), 40
	maxW := c.MaxW
	if maxW <= 0 {
		maxW = unboundedW
	}
	if cap := d.effectiveMaxWidth(); cap > 0 && cap < maxW {
		maxW = cap
	}
	if body := d.effectiveContent(); body != nil {
		sz := body.Measure(render.Constraints{MaxW: maxW - d.Padding*2})
		contentW, contentH = sz.W, sz.H
	}
	w := contentW + d.Padding*2
	if w < dlgMinW() {
		w = dlgMinW()
	}
	if w > maxW {
		w = maxW
	}
	return render.Size{W: w, H: d.titleBandH(w) + bodyTopPad + contentH + actionsH}
}

// opticalPadder is implemented by an action widget whose container is
// invisible (a Text button): it reports how far its label sits inside its
// box, so the dialog can pull the box outward and land the label on the
// inset. Declared here (rather than importing inputs) so the dialog reads
// the pad through this small interface.
type opticalPadder interface{ OpticalPad() int }

func (d *Dialog) Layout(r render.Rect) { // Remember a tree anchor while we're laid out as a child (before Show
	// detaches us), so a wired Open() can size to the screen later.
	if p := d.Parent(); p != nil {
		d.host = p
	}
	d.SetBounds(r)

	titleH := d.titleBandH(r.W)
	d.laidTitleH = titleH
	actionsH := d.actionsBandH()
	bodyTopPad := d.bodyTopPad()

	d.bodyRect = render.Rect{
		X: r.X + d.Padding,
		Y: r.Y + titleH + bodyTopPad,
		W: r.W - d.Padding*2,
		H: r.H - titleH - bodyTopPad - actionsH,
	}
	if body := d.effectiveContent(); body != nil {
		// Re-measure so contentH stays current after a parent re-layout
		// (e.g. window resize while the dialog is open). Without this,
		// scroll math from a stale contentH can over- or under-shoot.
		if d.Scrollable {
			sz := body.Measure(render.Constraints{MaxW: d.bodyRect.W, MaxH: 0})
			d.contentH = sz.H
		}
		layoutH := d.bodyRect.H
		bodyY := d.bodyRect.Y
		if d.Scrollable && d.contentH > d.bodyRect.H {
			layoutH = d.contentH
			// Inset the scrolled content at both ends of its travel so the
			// first/last line clears the title/footer dividers; the viewport
			// itself still reaches the dividers.
			bodyY += dlgScrollInset()
		}
		// Clamp scroll offset so the content stays in range after a resize.
		if d.scrollY > 0 {
			max := d.scrollExtent() - d.bodyRect.H
			if max < 0 {
				max = 0
			}
			if d.scrollY > max {
				d.scrollY = max
			}
		}
		body.Layout(render.Rect{
			X: d.bodyRect.X,
			Y: bodyY - d.scrollY,
			W: d.bodyRect.W,
			H: layoutH,
		})
	}

	// Actions: right-aligned inside the footer band, each button at natural
	// width. The trailing button's box is inset by Padding so it lines up with
	// the content column's edge — except a trailing Text action, whose label
	// is pulled out to the inset (see opticalPadder). Each button is pinned
	// at its own measured height — Small / Medium / Large action buttons
	// produce a correspondingly compact or roomy band.
	if len(d.Actions) > 0 {
		maxBtnH := 0
		btnSizes := make([]render.Size, len(d.Actions))
		for i, btn := range d.Actions {
			sz := btn.Measure(render.Constraints{MaxW: r.W})
			btnSizes[i] = sz
			if sz.H > maxBtnH {
				maxBtnH = sz.H
			}
		}
		var ay int
		if d.Title == "" {
			// Pin the bottom of the tallest action dlgContentTopPad() from the
			// dialog bottom so the outer whitespace matches the top.
			ay = r.Y + r.H - dlgContentTopPad() - maxBtnH
		} else {
			// Pin the bottom of the tallest action dlgEdgeInset() from the
			// dialog bottom so it matches the other three insets.
			ay = r.Y + r.H - dlgEdgeInset() - maxBtnH
		}
		x := r.X + r.W - d.Padding
		// A trailing action with an invisible container (a Text button)
		// reports its label inset through opticalPadder: start the row that
		// far out so the label's right edge lands on the inset. (A leading
		// Text action in a left-aligned row would mirror this; the row is
		// right-aligned today, so there is no left-side shift.)
		if len(d.Actions) > 0 {
			if op, ok := d.Actions[len(d.Actions)-1].(opticalPadder); ok {
				x += op.OpticalPad()
			}
		}
		for i := len(d.Actions) - 1; i >= 0; i-- {
			btn := d.Actions[i]
			sz := btnSizes[i]
			x -= sz.W
			// Centre this action vertically against the tallest sibling so
			// mixed-size action rows still align on a common baseline.
			by := ay + (maxBtnH-sz.H)/2
			btn.Layout(render.Rect{X: x, Y: by, W: sz.W, H: sz.H})
			x -= dlgActionGap()
		}
	}

	d.layoutHeaderActions(r)
}

func (d *Dialog) Children() []core.Widget {
	if !d.open && !d.DesignMode {
		return nil
	}
	return d.AllChildren()
}

// AllChildren returns the body, action buttons and header actions whether or not
// the dialog is open. Children() hides them while closed so the dispatcher never
// routes an event into an invisible modal; AllChildren is the view that ignores
// visibility, which is what core.FindByID walks — a page wires up a widget inside
// a dialog before the dialog has ever been shown, and it has to be findable then.
func (d *Dialog) AllChildren() []core.Widget {
	var children []core.Widget
	if body := d.effectiveContent(); body != nil {
		children = append(children, body)
	}
	children = append(children, d.Actions...)
	children = append(children, d.HeaderActions...)
	return children
}

// Update lays the open dialog out again when anything changed since the last
// pass, and re-sizes its frame when the content's natural height did.
//
// A shown dialog is out of flow (and detached from the widget tree), so nothing lays it out again
// after Show — but its content keeps changing height: a wizard swaps to a
// taller step, a tree expands a group, an async fetch fills a list, a
// validation message appears. contentH is what decides whether the wheel
// scrolls at all, so a stale one leaves the dialog unscrollable with its
// content running off the bottom of the screen, and the only cure was whatever
// unrelated action happened to re-Show it. A change that keeps the height needs
// placing too: a table that swaps its rows for as many others builds new cells,
// and a cell nobody lays out has no bounds and draws nothing.
//
// The cost is one Measure of the content per frame while the dialog is open.
// That is the same measurement Layout already does, and a dialog is a bounded
// surface; taking it every frame is cheaper than making every caller remember
// to announce that its content grew. The layout runs only when the frame
// generation moved, the rule MainWindow.LayoutIfChanged has for the root, so
// an untouched dialog lets the window idle.
func (d *Dialog) Update() {
	d.BaseWidget.Update()
	if !d.open || d.bodyRect.IsEmpty() {
		return
	}
	body := d.effectiveContent()
	if body == nil {
		return
	}
	gen := core.FrameGeneration()
	b := d.Bounds()
	if d.Scrollable {
		// Content may grow without a word, so what its containers remember does not do.
		core.ForgetMeasures()
	}
	if retitled := d.titleBandH(b.W) != d.laidTitleH; retitled ||
		d.Scrollable && body.Measure(render.Constraints{MaxW: d.bodyRect.W, MaxH: 0}).H != d.contentH {
		// Re-size the frame, not just the body: content that grew but still fits
		// should make the dialog taller and re-centre it, and only content that
		// overruns the screen should start scrolling.
		d.sizeToScreen()
		d.Repaint()
	} else if gen != d.laidGen {
		d.Layout(d.Bounds())
	}
	d.laidGen = gen
}

// Draw paints the dialog inline at its Bounds when DesignMode is set;
// otherwise it is a no-op — at runtime the dialog and its content paint in
// DrawOverlay so they appear above every other widget regardless of tree
// position.
func (d *Dialog) Draw(s canvas.Surface) {
	if d.DesignMode {
		d.drawSurface(s)
	}
}

// DrawOverlay paints the backdrop, then the surface, title, content, and
// action buttons from the dispatcher's overlay pass.
func (d *Dialog) DrawOverlay(s canvas.Surface) {
	if !d.open {
		return
	}
	if d.bgClicker != nil && !d.HideBackdrop && d.effectiveVariant() != DialogFullScreen {
		if d.BackdropBlur {
			d.drawBlurredBackdrop(s)
		} else {
			scrim := d.BackdropColor.Or(dialogScrim(theme.Active().Tokens))
			render.DrawBackgroundBorder(s, &render.Style{BackgroundColor: &scrim}, d.bgClicker.Bounds())
		}
	}
	d.drawSurface(s)
}

// dialogSurfaceKey is what the derived dialog card depends on, so the memo
// rebuilds exactly when one of them moves.
type dialogSurfaceKey struct {
	fill color.RGBA
	pad  int
}

// dialogScrim is the backdrop wash behind a modal: the Scrim token at the Material 3
// modal opacity.
func dialogScrim(t theme.Tokens) color.RGBA {
	return render.WithOpacity(t.Scrim, render.ScrimOpacity)
}

// dialogSurfaceTone is the dialog card's fill — the top of the elevation
// hierarchy, so the highest surface role.
func dialogSurfaceTone(t theme.Tokens) color.RGBA { return t.SurfaceHigh }

// surfaceChrome derives the dialog card with the widget's own style fields
// overlaid, rebuilt only when something it depends on moves: ResolveStyle keys
// its cache on the pointer it is handed, so a freshly built Style every frame
// would re-resolve every frame.
func (d *Dialog) surfaceChrome() *render.Style {
	t := theme.Active().Tokens
	col := d.Fill.Or(dialogSurfaceTone(t))
	pad := d.Padding
	key := dialogSurfaceKey{fill: col, pad: pad}
	if d.surfaceStyle == nil || d.surfaceStyleKey != key {
		c := col
		d.surfaceStyle = &render.Style{
			BackgroundColor: &c,
			BorderRadius:    theme.RadiusXL,
			Elevation:       3,
			Padding:         render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad},
		}
		d.surfaceStyleKey = key
	}
	return d.surfaceStyle
}

// effFill / effBackdropColor report what the property panel should show: the
// override when set, else the derived default recovered to its theme token.
func (d *Dialog) effFill() theme.ColorValue {
	if !d.Fill.IsZero() {
		return d.Fill
	}
	return theme.ColorValueForColor(dialogSurfaceTone(theme.Active().Tokens))
}

func (d *Dialog) effBackdropColor() theme.ColorValue {
	if !d.BackdropColor.IsZero() {
		return d.BackdropColor
	}
	return theme.ColorValueForColor(dialogScrim(theme.Active().Tokens))
}

// drawSurface paints the dialog surface, title band, scroll affordances,
// body, and action buttons at the dialog's current Bounds. Shared by the
// runtime overlay pass (DrawOverlay, which first paints the backdrop scrim)
// and the design-mode inline pass (Draw, when DesignMode is set).
func (d *Dialog) drawSurface(s canvas.Surface) {
	st := d.ResolveStyle(d.surfaceChrome())
	// Clone before mutating: ResolveStyle may return the shared theme-style
	// pointer directly, and mutating it would corrupt the theme for all
	// subsequent dialogs rendered in the same process.
	clone := *st
	st = &clone
	b := d.Bounds()
	// Full-screen and edge-anchored dialogs have no border radius (the widget
	// declining to round); non-modal floating dialogs keep their gently
	// rounded corners derived from the Shape role.
	if d.effectiveVariant() != DialogCentered {
		st.BorderRadius = 0
		st.BorderRadiusTL, st.BorderRadiusTR, st.BorderRadiusBL, st.BorderRadiusBR = 0, 0, 0, 0
		if d.effectiveVariant().anchored() {
			st.BorderWidth = 0 // draw single-edge separator below
		}
	} else {
		st.BorderRadius = theme.ShapeRadius(d.Shape(), b.W, b.H)
		st.BorderRadiusTL, st.BorderRadiusTR, st.BorderRadiusBL, st.BorderRadiusBR = 0, 0, 0, 0
		// A floating modal declares an elevation but DrawBackgroundBorder can't
		// paint the halo (its cache is clipped to the surface rect), so cast the
		// declared shadow here — the difference between "floating dialog" and
		// "flat panel". Full-screen / edge-anchored dialogs aren't floating.
		render.DrawElevationShadowRounded(s, b, st.BorderRadius, st.Elevation)
		// In dark the shadow is black on near-black and the paper has no edge,
		// so a floating dialog takes a faint 1px OutlineVariant ring, drawn by
		// the style. Light keeps its shadow alone; a style that already sets a
		// border keeps it.
		if tk := theme.Active().Tokens; theme.IsDarkGround(tk) && st.BorderWidth == 0 {
			oc := tk.OutlineVariant
			st.BorderColor = &oc
			// conformance:ignore custom-spacing -- the dark paper outline is a 1px hairline by design
			st.BorderWidth = 1
		}
	}
	render.DrawBackgroundBorder(s, st, b)

	r := d.Bounds()
	// Edge-anchored: draw a 1px OutlineVariant line along the anchored edge
	// instead of a full-perimeter border (mirrors MUI's borderTopWidth:1 cookie banner).
	if d.effectiveVariant() == DialogAnchorBottom {
		s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+1), theme.Active().Tokens.OutlineVariant)
	} else if d.effectiveVariant() == DialogAnchorTop {
		s.FillRect(image.Rect(r.X, r.Y+r.H-1, r.X+r.W, r.Y+r.H), theme.Active().Tokens.OutlineVariant)
	}

	// Title band — the Title text role (theme.UITextStyleTitle); the line box
	// top sits 24px below the card top (ty = dlgTitleTopPad + the role's
	// ascent, so the baseline is pinned from the line top, not from the
	// card top).
	if d.Title != "" {
		col := theme.Active().Tokens.OnSurface
		if st.TextColor != nil {
			col = *st.TextColor
		}
		attr := theme.UIText(theme.UITextStyleTitle)
		_, ascent := theme.UITextMetrics(theme.UITextStyleTitle)
		tr := d.titleRect()
		line, _ := theme.UITextMetrics(theme.UITextStyleTitle)
		for i, text := range d.titleLines(r.W) {
			render.DrawRichStyledText(s, text, tr.X, tr.Y+i*line+ascent, col, attr)
		}
	}

	// Scrollable dividers and scrollbar — only when content overflows (Material 3).
	if d.Scrollable && d.contentH > d.bodyRect.H {
		tk := theme.Active().Tokens
		divCol := tk.OutlineVariant
		titleH := d.titleBandH(r.W)
		actionsH := 0
		if len(d.Actions) > 0 {
			// The divider sits at the top of the footer band the layout used,
			// so it meets the action band even for non-default button heights.
			actionsH = d.actionsBandH()
		}
		if titleH > 0 {
			s.FillRect(image.Rect(r.X, r.Y+titleH, r.X+r.W, r.Y+titleH+1), divCol)
		}
		if actionsH > 0 {
			s.FillRect(image.Rect(r.X, r.Y+r.H-actionsH, r.X+r.W, r.Y+r.H-actionsH+1), divCol)
		}

		// Vertical scrollbar in the right-padding zone, in the colours every
		// scrollbar shares (Theme.ScrollbarColors).
		trackCol2, thumbCol2, _ := theme.Active().ScrollbarColors()
		trackX := r.X + r.W - (d.Padding+dlgScrollbarW())/2
		trackH := d.bodyRect.H
		extent := d.scrollExtent()
		thumbH := trackH * trackH / extent
		if thumbH < dlgSpace(dlgThumbMinHMult) {
			thumbH = dlgSpace(dlgThumbMinHMult)
		}
		thumbY := 0
		if maxS := extent - d.bodyRect.H; maxS > 0 {
			thumbY = (trackH - thumbH) * d.scrollY / maxS
		}
		s.FillRect(image.Rect(trackX, d.bodyRect.Y, trackX+dlgScrollbarW(), d.bodyRect.Y+trackH), trackCol2)
		thumbRect := render.Rect{X: trackX + 1, Y: d.bodyRect.Y + thumbY, W: dlgScrollbarW() - 2, H: thumbH}
		render.DrawRoundedFilled(s, thumbRect, theme.ScrollbarThumbRadius(thumbRect.W, thumbRect.H), thumbCol2)
	}

	if body := d.effectiveContent(); body != nil {
		// Clip the body to bodyRect so content overflow during a scroll
		// doesn't bleed over the title or actions bands.
		if d.Scrollable && d.contentH > d.bodyRect.H && d.bodyRect.W > 0 && d.bodyRect.H > 0 {
			clip := image.Rect(
				d.bodyRect.X, d.bodyRect.Y,
				d.bodyRect.X+d.bodyRect.W, d.bodyRect.Y+d.bodyRect.H,
			)
			sub := s.SubSurface(clip)
			body.Draw(sub)
		} else {
			body.Draw(s)
		}
	}
	for _, action := range d.Actions {
		action.Draw(s)
	}
	for _, ha := range d.HeaderActions {
		ha.Draw(s)
	}
}

// drawBlurredBackdrop approximates a Gaussian backdrop blur with three
// stacked translucent rects of slightly different alphas. Ebiten has no
// native blur shader; this is the cheap-but-believable substitute.
// Opacity is read from Tokens.DialogBackdropOpacity (0..1).
func (d *Dialog) drawBlurredBackdrop(s canvas.Surface) {
	r := d.bgClicker.Bounds()
	tk := theme.Active().Tokens
	// Same scrim the plain backdrop derives, and the same BackdropColor field,
	// so the two paths cannot drift. The alpha is set per layer below, so this
	// takes the Scrim tone rather than dialogScrim's finished opacity.
	scrim := d.BackdropColor.Or(tk.Scrim)
	op := tk.DialogBackdropOpacity
	if op <= 0 {
		op = 0.50
	}
	// Three layers: heavy base + two soft passes that mimic a wider blur
	// kernel. Total alpha ≈ op when stacked, distributed 60/25/15.
	base := scrim
	for _, frac := range []float64{0.60, 0.25, 0.15} {
		base.A = uint8(255 * op * frac)
		s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+r.H), base)
	}
}

// titleRect is the box the title's lines paint in: dlgTitleTopPad below the
// card top, inset by Padding on both sides, one Title-role line tall per
// wrapped line. Draw sets the first baseline at its top plus the role's
// ascent. Shared by drawSurface and PaintedText.
func (d *Dialog) titleRect() render.Rect {
	r := d.Bounds()
	h, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	return render.Rect{X: r.X + d.Padding, Y: r.Y + dlgTitleTopPad(), W: d.titleW(r.W), H: h * max(1, len(d.titleLines(r.W)))}
}

// titleW is the width the title may use in a card cardW wide: the card less
// the Padding on both sides and the header actions beside it.
func (d *Dialog) titleW(cardW int) int {
	w := cardW - 2*d.Padding
	for _, a := range d.HeaderActions {
		w -= a.Measure(render.Constraints{MaxW: cardW}).W + dlgActionGap()
	}
	return max(0, w)
}

// titleLines is the title wrapped to a card cardW wide, nil with no title.
func (d *Dialog) titleLines(cardW int) []string {
	if d.Title == "" {
		return nil
	}
	attr := theme.UIText(theme.UITextStyleTitle)
	lines, _ := render.WrapRunes([]rune(d.Title), max(1, d.titleW(cardW)),
		func(s string) int { return render.MeasureRichText(s, attr) },
		func(s string) []int { return render.RichTextPrefixOffsets(s, attr) })
	return lines
}

// titleBandH is the title band's height in a card cardW wide: dlgTitleH for
// one line and one more Title-role line for each further wrapped line, 0 with
// no title.
func (d *Dialog) titleBandH(cardW int) int {
	n := len(d.titleLines(cardW))
	if n == 0 {
		return 0
	}
	line, _ := theme.UITextMetrics(theme.UITextStyleTitle)
	return dlgTitleH() + (n-1)*line
}
