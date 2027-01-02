package inputs

import (
	"image/color"
	"strings"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Placement is an MUI-style anchoring direction for a tooltip relative to its
// anchor (parent) widget. Bottom is the default, matching MUI Tooltip.
type Placement int

const (
	PlacementBottom Placement = iota
	PlacementTop
	PlacementLeft
	PlacementRight
)

// ToolTipVariant selects the Material 3 tooltip type. Plain is the default inverse-
// surface chip (short text, transient). Rich is the Surface card
// with an optional subhead and action buttons (interactive, persistent while
// hovered, dismissed on click-outside) — see https://m3.material.io/components/tooltips.
type ToolTipVariant int

const (
	ToolTipPlain ToolTipVariant = iota
	ToolTipRich
)

// arrowSize / anchorGap read the themed geometry tokens (with Material 3 defaults)
// so widget code carries no magic numbers.
func arrowSize() int {
	if n := theme.Active().Tokens.TooltipArrowSize; n > 0 {
		return n
	}
	return theme.Active().Tokens.Space(tooltipArrowMult)
}

func anchorGap() int {
	if n := theme.Active().Tokens.TooltipAnchorGap; n > 0 {
		return n
	}
	return theme.Active().Tokens.Space(tooltipGapMult)
}

// ToolTip is the MUI-style hover popup. The popup appears after HoverDelay
// frames of continuous hover on the anchor widget and disappears on hover-
// leave. Position is anchored to the parent widget's bounds (not the cursor),
// using Placement to choose top/right/bottom/left.
//
// Attach via AttachToolTip(parent, "text"). The returned widget can be added
// anywhere in the tree — its rendering escapes to the overlay layer when
// visible, so tree position doesn't matter.
//
// **invariant:** parent is set at construction and never changes; visible
// and hoverFrame are driven by frame-level events and must not be mutated
// outside the update loop.
type ToolTip struct {
	*core.BaseWidget
	Text string

	// Fill / TextColor overlay the variant-derived tooltip tones; a zero value
	// follows the theme.
	Fill      theme.ColorValue
	TextColor theme.ColorValue

	plainChrome toolTipChromeMemo
	richChrome  toolTipChromeMemo

	HoverDelay int
	// LeaveDelay is how many frames after hover-leave to wait before
	// dismissing. Defaults to Tokens.TooltipLeaveDelay (which itself
	// defaults to 0, matching MUI's non-interactive behaviour). Set to a
	// positive value when the tooltip contains links the user might want
	// to mouse onto.
	LeaveDelay int
	// DisableFocusListener mirrors MUI's prop of the same name. When true,
	// keyboard focus on the anchor does NOT show the tooltip. A focus that
	// came of a pointer press never does (see dispatch.FocusVisible). Defaults
	// false so accessibility comes for free.
	DisableFocusListener bool
	Placement            Placement
	Arrow                bool // when true, draw a triangle pointing at the anchor
	MaxWidth             int  // 0 = Tokens.TooltipMaxWidth (300) for plain, TooltipRichMaxWidth (320) for rich

	// Variant selects plain (default) vs the Material 3 rich tooltip. In rich mode
	// Text is the supporting paragraph; Subhead and Actions add the title
	// line and the bottom action-button row. A rich tooltip renders as an
	// interactive Surface card on the popup layer (its actions are
	// clickable; it dismisses on click-outside).
	Variant ToolTipVariant
	// Subhead is the rich tooltip's optional title line (ignored when plain).
	Subhead string
	// Actions are the rich tooltip's optional bottom-row buttons (ignored
	// when plain). They are real widgets — wire their click handlers as usual.
	Actions []core.Widget

	parent      core.Widget
	shotAnchor  core.Widget      // anchor created by OpenForShot for a picture tool
	anchorProxy *core.BaseWidget // synthetic anchor for DrawAnchored
	visible     bool
	// muted keeps a hosted tooltip dormant: hover and focus on the anchor
	// show nothing. Only the overflow seam sets it (overflowTip.retrack), for
	// a tip whose anchor currently has nothing to explain.
	muted      bool
	hoverFrame int
	leaveFrame int // 0 = not pending dismiss; > 0 counts down to hide

	// richPopup is the live rich-tooltip card while visible; nil otherwise.
	// Only used when Variant == ToolTipRich.
	richPopup *richTooltipPopup
}

func NewToolTip(id, text string) *ToolTip {
	// hoverFrame=-1 sentinel means "not currently hovering". A naked tooltip
	// (no AttachToolTip) must stay dormant — guarded by TestToolTip_NakedStaysHidden.
	t := &ToolTip{
		BaseWidget: core.NewBaseWidget(id),
		Text:       text,
		HoverDelay: 30,
		Placement:  PlacementBottom,
		hoverFrame: -1,
	}
	return t
}

// AttachTo wires t to anchor: hover (after HoverDelay frames) and keyboard
// focus on anchor show it, leaving hides it — exactly what AttachToolTip
// does for the tooltip it builds. Use it for a ToolTip declared in a
// .glimmer.go. Attaching a second time to the same anchor is a no-op;
// attaching to another anchor is not supported (the earlier anchor's
// handlers stay chained), so call it once.
func (t *ToolTip) AttachTo(anchor core.Widget) {
	if t.parent == anchor {
		return
	}
	t.parent = anchor
	bw := anchor.Base()
	prevHover := bw.OnHover
	bw.OnHover = func(ev *core.HoverEvent) {
		if prevHover != nil {
			prevHover(ev)
		}
		if ev.Entered {
			// Touch hovers and focuses whatever it presses, but cannot hover:
			// a hover enter must not start the hover count while hover is
			// unavailable. The long-press callback below is the touch path.
			if core.HoverAvailable() {
				t.hoverFrame = 0
				t.leaveFrame = 0 // cancel any pending dismiss
			} else {
				t.hoverFrame = -1
			}
		} else {
			t.hoverFrame = -1
			// Rich tooltips manage their own dismissal in updateRich (which
			// keeps the card open while the cursor moves onto it); a plain
			// tooltip hides immediately (or after LeaveDelay).
			if t.Variant != ToolTipRich {
				t.scheduleHide()
			}
		}
	}
	prevFocus := bw.OnFocus
	bw.OnFocus = func(ev *core.FocusEvent) {
		if prevFocus != nil {
			prevFocus(ev)
		}
		if t.DisableFocusListener || t.muted {
			return
		}
		if ev.Gained {
			if core.HoverAvailable() && dispatch.FocusVisible() {
				t.setVisible(true)
				t.leaveFrame = 0
			}
		} else if t.Variant != ToolTipRich {
			t.scheduleHide()
		}
		// Rich: updateRich dismisses once the cursor leaves and focus is lost.
	}
	prevLongPress := bw.OnLongPress
	bw.OnLongPress = func(ev *core.MouseEvent) {
		if prevLongPress != nil {
			prevLongPress(ev)
		}
		t.setVisible(true)
		t.leaveFrame = 0
	}
}

// AttachToolTip wires hover callbacks on parent so the tooltip appears after
// HoverDelay frames of continuous hover. Also wires focus callbacks so the
// tooltip shows on keyboard focus (a11y), unless DisableFocusListener is
// set on the returned tooltip. Returns the tooltip so the caller can
// adjust Placement / Arrow / MaxWidth / LeaveDelay before adding to the tree.
func AttachToolTip(parent core.Widget, text string) *ToolTip {
	tt := NewToolTip(parent.Base().ID()+"_tooltip", text)
	tt.AttachTo(parent)
	return tt
}

// AttachRichToolTip wires an Material 3 rich tooltip on parent: a Surface
// card with an optional subhead, a supporting paragraph, and optional action
// buttons. Unlike the plain tooltip it is interactive — the actions are
// clickable and the card stays open while hovered — and it dismisses on
// click-outside. Returns the tooltip so the caller can tune Placement /
// MaxWidth / HoverDelay before adding it to the tree.
func AttachRichToolTip(parent core.Widget, subhead, supporting string, actions ...core.Widget) *ToolTip {
	tt := AttachToolTip(parent, supporting)
	tt.Variant = ToolTipRich
	tt.Subhead = subhead
	tt.Actions = actions
	// Give the user time to move from the anchor onto the card by default;
	// updateRich keeps it open while either is hovered.
	if tt.LeaveDelay == 0 {
		tt.LeaveDelay = 18 // ~300ms at 60fps
	}
	return tt
}

// scheduleHide either hides immediately (LeaveDelay == 0) or arms the
// frame countdown that Update() advances.
func (t *ToolTip) scheduleHide() {
	d := t.LeaveDelay
	if d == 0 {
		d = theme.Active().Tokens.TooltipLeaveDelay
	}
	if d <= 0 {
		t.setVisible(false)
		return
	}
	t.leaveFrame = d
}

func (t *ToolTip) Update() {
	if t.Variant == ToolTipRich {
		t.updateRich()
		return
	}
	// Pending leave-delay countdown: dismiss when it hits zero.
	if t.leaveFrame > 0 {
		t.leaveFrame--
		if t.leaveFrame == 0 {
			t.setVisible(false)
		}
	}
	if t.hoverFrame < 0 {
		return
	}
	t.hoverFrame++
	if !t.visible && !t.muted && t.hoverFrame >= t.HoverDelay {
		t.setVisible(true)
	}
}

// updateRich drives a rich tooltip's lifecycle. It shows after HoverDelay
// frames of anchor hover, then stays open while the cursor is over the anchor
// or the card (or the anchor is focused) — making the card reachable so its
// actions can be clicked — and dismisses after the leave delay once neither
// is true. Click-outside dismissal is handled separately by the popup layer.
func (t *ToolTip) updateRich() {
	if !t.visible {
		if t.hoverFrame >= 0 {
			t.hoverFrame++
			if t.hoverFrame >= t.HoverDelay {
				t.setVisible(true)
			}
		}
		return
	}
	if t.cursorOverRich() {
		t.leaveFrame = 0
		return
	}
	d := t.LeaveDelay
	if d == 0 {
		d = theme.Active().Tokens.TooltipLeaveDelay
	}
	if d <= 0 {
		d = 1
	}
	if t.leaveFrame == 0 {
		t.leaveFrame = d
	}
	t.leaveFrame--
	if t.leaveFrame <= 0 {
		t.setVisible(false)
	}
}

// cursorOverRich reports whether the cursor is over the rich card or its
// anchor (or the anchor holds a focus that is shown) — the conditions that keep the card open.
func (t *ToolTip) cursorOverRich() bool {
	cx, cy := core.CursorPosition()
	pt := render.Point{X: cx, Y: cy}
	if t.richPopup != nil && t.richPopup.Bounds().ContainsPoint(pt) {
		return true
	}
	if t.parent != nil {
		if dispatch.WidgetToScreenRect(t.parent, t.parent.Bounds()).Rect().ContainsPoint(pt) {
			return true
		}
		if dispatch.FocusVisible() && dispatch.Focused() == t.parent {
			return true
		}
	}
	return false
}

// setVisible toggles t.visible and keeps the overlay/popup registration in
// sync. Plain tooltips paint on the (paint-only) overlay layer; rich tooltips
// run on the popup layer so their action buttons are hit-tested and a
// click-outside dismisses them.
func (t *ToolTip) setVisible(v bool) {
	if t.visible == v {
		return
	}
	t.visible = v
	if t.Variant == ToolTipRich {
		if v {
			t.richPopup = newRichTooltipPopup(t)
			popup.ShowPopup(t.richPopup)
		} else if t.richPopup != nil {
			popup.DismissPopup(t.richPopup) // fires OnDismiss → clears richPopup
		}
		t.Repaint()
		return
	}
	if v {
		overlay.PushOverlay(t)
	} else {
		overlay.PopOverlay(t)
	}
	t.Repaint()
}

// DismissOverlay hides the tooltip when another overlay is pushed.
func (t *ToolTip) DismissOverlay() { t.setVisible(false) }

// Visible reports whether the tooltip popup is currently displayed.
func (t *ToolTip) Visible() bool { return t.visible }

// Open forces the tooltip visible immediately, bypassing the hover delay.
// Companion to Close for programmatic control and for headless callers
// (widget-shots, previews) without a dispatcher to drive the hover path.
func (t *ToolTip) Open() { t.setVisible(true) }

// Close hides the tooltip immediately. Companion to Open.
func (t *ToolTip) Close() { t.setVisible(false) }

// OpenForShot shows the tooltip for a picture tool at the resting open
// frame. It uses Open, the same call live code uses. When the tooltip has
// no anchor yet, it attaches to a Button placed in the shot box so the
// bubble has a real anchor and the anchor is drawn too.
func (t *ToolTip) OpenForShot(screenW, screenH int) {
	if t.parent == nil {
		anchor := t.shotAnchorWidget(screenW, screenH)
		t.shotAnchor = anchor
		t.AddChild(anchor)
		t.AttachTo(anchor)
	}
	t.Open()
}

// shotAnchorWidget builds the anchor OpenForShot uses for a picture tool
// with no anchor of its own, placed in the shot box.
func (t *ToolTip) shotAnchorWidget(screenW, screenH int) *Button {
	for {
		if b, ok := t.shotAnchor.(*Button); ok {
			return b
		}
		anchor := NewButton(t.ID()+"_shot_anchor", "Anchor")
		sz := anchor.Measure(render.Constraints{MaxW: screenW, MaxH: screenH})
		ax := max(0, (screenW-sz.W)/2)
		ay := max(0, (screenH-sz.H)/2-32)
		anchor.Layout(render.Rect{X: ax, Y: ay, W: sz.W, H: sz.H})
		return anchor
	}
}

var _ catalog.ShotOpener = (*ToolTip)(nil)

// DrawAnchored paints the plain tooltip chip for text, anchored to anchor (a
// screen-space rect), directly to screen — no overlay/popup-layer registration.
// A caller that already owns a popup-layer draw pass and needs a transient tip
// on top of it uses this: a Menu row whose label is ellipsised paints the full
// label here, from inside its own popover draw, so the chip lands ABOVE the
// menu rather than under it on the (lower) overlay layer. The caller decides
// visibility (typically: cursor over a truncated row) and calls this every
// frame it should show. Plain variant only; Placement / Arrow / MaxWidth on the
// tooltip still apply.
func (t *ToolTip) DrawAnchored(s canvas.Surface, anchor render.Rect, text string) {
	if text == "" {
		return
	}
	if t.anchorProxy == nil {
		t.anchorProxy = core.NewBaseWidget(t.ID() + "_proxy")
	}
	t.anchorProxy.SetBounds(anchor)
	t.parent = t.anchorProxy
	t.Text = text
	t.visible = true
	t.DrawOverlay(s)
}

// toolTipChrome derives a tooltip's chrome. The plain variant is the Material 3
// inverse-surface chip — a hairline float so the transient chip lifts off the
// surface like the menu and dropdown overlays instead of reading pasted-flat.
// The rich variant is a Surface card with a medium corner and roomier padding;
// its supporting text is OnSurfaceVariant, and the subhead overrides to
// OnSurface at the draw site.
func toolTipChrome(t theme.Tokens, rich bool) *render.Style {
	if rich {
		fill, text := t.Surface, t.OnSurfaceVariant
		return &render.Style{
			BackgroundColor: &fill,
			TextColor:       &text,
			BorderRadius:    theme.RadiusMd,
			Elevation:       2,
			Padding: render.Box{
				Left: t.Space(theme.InsetUnitLg), Top: t.Space(theme.InsetUnitMd),
				Right: t.Space(theme.InsetUnitLg), Bottom: t.Space(theme.InsetUnitMd),
			},
		}
	}
	fill, text := t.InverseSurface, t.InverseOnSurface
	return &render.Style{
		BackgroundColor: &fill,
		TextColor:       &text,
		// Material 3's extra-small tooltip corner (2dp), not a field curve.
		BorderRadius: theme.RadiusXS,
		Elevation:    1,
		Padding: render.Box{
			Left: t.Space(theme.InsetUnitSm), Top: t.Space(1),
			Right: t.Space(theme.InsetUnitSm), Bottom: t.Space(1),
		},
	}
}

// toolTipChromeKey is what the derived chrome depends on, so the memo rebuilds
// exactly when one of them moves.
type toolTipChromeKey struct{ fill, text color.RGBA }

// toolTipChromeMemo caches one variant's derived chrome against its key.
type toolTipChromeMemo struct {
	style *render.Style
	key   toolTipChromeKey
}

// toolTipTones are the fill and text a tooltip variant resolves to. They are
// split out from the full chrome so the memo key can be computed without
// building a Style on every frame.
func toolTipTones(t theme.Tokens, rich bool) (fill, text color.RGBA) {
	if rich {
		return t.Surface, t.OnSurfaceVariant
	}
	return t.InverseSurface, t.InverseOnSurface
}

// chromeFor returns the derived chrome for one variant with the widget's own
// style fields overlaid, rebuilt only when something it depends on moves:
// ResolveStyle keys its cache on the pointer it is handed, so a freshly built
// Style every frame would re-resolve every frame.
func (t *ToolTip) chromeFor(rich bool) *render.Style {
	tok := theme.Active().Tokens
	dFill, dText := toolTipTones(tok, rich)
	key := toolTipChromeKey{fill: t.Fill.Or(dFill), text: t.TextColor.Or(dText)}

	memo := &t.plainChrome
	if rich {
		memo = &t.richChrome
	}
	if memo.style == nil || memo.key != key {
		st := toolTipChrome(tok, rich)
		st.BackgroundColor = &key.fill
		st.TextColor = &key.text
		memo.style, memo.key = st, key
	}
	return memo.style
}

func (t *ToolTip) themedStyle() *render.Style {
	return t.ResolveStyle(t.chromeFor(false))
}

func (t *ToolTip) richStyle() *render.Style {
	return t.ResolveStyle(t.chromeFor(true))
}

// effFill / effText report what the property panel should show for the tooltip's
// current variant: the override when set, else the derived default recovered
// to its theme token.
func (t *ToolTip) effFill() theme.ColorValue {
	if !t.Fill.IsZero() {
		return t.Fill
	}
	fill, _ := toolTipTones(theme.Active().Tokens, t.Variant == ToolTipRich)
	return theme.ColorValueForColor(fill)
}

func (t *ToolTip) effText() theme.ColorValue {
	if !t.TextColor.IsZero() {
		return t.TextColor
	}
	_, text := toolTipTones(theme.Active().Tokens, t.Variant == ToolTipRich)
	return theme.ColorValueForColor(text)
}

// effectiveMaxWidth returns the configured wrap width or the theme default.
func (t *ToolTip) effectiveMaxWidth() int {
	if t.MaxWidth > 0 {
		return t.MaxWidth
	}
	if w := theme.Active().Tokens.TooltipMaxWidth; w > 0 {
		return w
	}
	return tooltipPlainMaxPx // Material 3 / MUI Tooltip default
}

// layout returns the tooltip body rect (excluding the arrow) plus the wrapped
// text lines. Pass screenW/screenH = 0 to skip viewport clamping (used by
// Measure, which doesn't know the viewport).
func (t *ToolTip) layout(screenW, screenH int) (rect render.Rect, lines []string) {
	st := t.themedStyle()
	innerMax := t.effectiveMaxWidth() - st.Padding.Left - st.Padding.Right
	if innerMax < 0 {
		innerMax = 0
	}
	lines = wrapUIText(t.Text, innerMax)
	contentW := 0
	for _, l := range lines {
		if w := render.MeasureUITextWidth(l); w > contentW {
			contentW = w
		}
	}
	bodyW := contentW + st.Padding.Left + st.Padding.Right
	bodyH := len(lines)*render.UITextHeight + st.Padding.Top + st.Padding.Bottom

	gap := anchorGap()
	if t.Arrow {
		gap = arrowSize() + tooltipArrowEmbedPx
	}

	var anchor render.Rect
	if t.parent != nil {
		anchor = t.parent.Bounds()
	}
	if anchor.W == 0 && anchor.H == 0 {
		// Tooltip became visible without a sized parent. Park at top-left so
		// it's at least visible for debugging.
		// conformance:ignore custom-spacing -- debug fallback position, not layout spacing
		rect = render.Rect{X: 4, Y: 4, W: bodyW, H: bodyH}
		return
	}

	var x, y int
	switch t.Placement {
	case PlacementTop:
		x = anchor.X + (anchor.W-bodyW)/2
		y = anchor.Y - bodyH - gap
	case PlacementLeft:
		x = anchor.X - bodyW - gap
		y = anchor.Y + (anchor.H-bodyH)/2
	case PlacementRight:
		x = anchor.Right() + gap
		y = anchor.Y + (anchor.H-bodyH)/2
	default: // PlacementBottom
		x = anchor.X + (anchor.W-bodyW)/2
		y = anchor.Bottom() + gap
	}

	if screenW > 0 {
		if x+bodyW > screenW {
			x = screenW - bodyW
		}
		if x < 0 {
			x = 0
		}
	}
	if screenH > 0 {
		if y+bodyH > screenH {
			y = screenH - bodyH
		}
		if y < 0 {
			y = 0
		}
	}
	rect = render.Rect{X: x, Y: y, W: bodyW, H: bodyH}
	return
}

func (t *ToolTip) Measure(c render.Constraints) render.Size {
	if !t.visible || t.Text == "" {
		return render.Size{}
	}
	r, _ := t.layout(0, 0)
	return render.Size{W: r.W, H: r.H}
}

// Draw paints the anchor OpenForShot created for a picture tool; otherwise
// it is a no-op and the tooltip paints in DrawOverlay.
func (t *ToolTip) Draw(s canvas.Surface) {
	if t.shotAnchor != nil {
		t.shotAnchor.Draw(s)
	}
}

// DrawOverlay paints the tooltip from the dispatcher's overlay pass. Rich
// tooltips live on the popup layer in the running app (drawn there, not here),
// so this branch only serves headless callers — widget-shots / previews — that
// invoke DrawOverlay directly to render the open card.
func (t *ToolTip) DrawOverlay(s canvas.Surface) {
	if t.Variant == ToolTipRich {
		if t.visible && t.richPopup != nil {
			t.richPopup.Draw(s)
		}
		return
	}
	if !t.visible || t.Text == "" {
		return
	}
	sw, sh := s.Bounds().Dx(), s.Bounds().Dy()
	r, lines := t.layout(sw, sh)
	if r.W <= 0 || r.H <= 0 {
		return
	}
	st := t.themedStyle()
	surfSt := *st
	surfSt.BorderRadius = theme.ShapeRadius(t.Shape(), r.W, r.H)
	render.DrawElevationShadowRounded(s, r, surfSt.BorderRadius, st.Elevation)
	render.DrawBackgroundBorder(s, &surfSt, r)

	tok := theme.Active().Tokens
	bgCol := tok.InverseSurface
	if st.BackgroundColor != nil {
		bgCol = *st.BackgroundColor
	}
	textCol := t.textColor(st)

	if t.Arrow && t.parent != nil {
		drawTooltipArrow(s, r, t.parent.Bounds(), t.Placement, bgCol)
	}

	tb := tooltipTextBox(r, st, lines)
	y := tb.Y + render.UITextBaseline
	for _, line := range lines {
		render.DrawUIText(s, line, tb.X, y, textCol)
		y += render.UITextHeight
	}
}

// textColor is the plain tooltip's text colour: the style's TextColor, else
// InverseOnSurface.
func (t *ToolTip) textColor(st *render.Style) color.RGBA {
	if st.TextColor != nil {
		return *st.TextColor
	}
	return theme.Active().Tokens.InverseOnSurface
}

// tooltipTextBox is the rect a plain tooltip's wrapped lines paint in: the
// card r inset by the style's padding, one UI text line per line. Shared by
// DrawOverlay and PaintedText.
func tooltipTextBox(r render.Rect, st *render.Style, lines []string) render.Rect {
	return render.Rect{
		X: r.X + st.Padding.Left,
		Y: r.Y + st.Padding.Top,
		W: r.W - st.Padding.Left - st.Padding.Right,
		H: len(lines) * render.UITextHeight,
	}
}

// wrapUIText breaks s into lines that each fit within maxW pixels using the
// proportional UI face. Returns a single line when maxW <= 0 or when s
// already fits. Words longer than maxW are not split — they overflow the
// configured max width rather than being broken mid-word.
func wrapUIText(s string, maxW int) []string {
	if maxW <= 0 || render.MeasureUITextWidth(s) <= maxW {
		return []string{s}
	}
	words := strings.Fields(s)
	if len(words) == 0 {
		return []string{s}
	}
	lines := make([]string, 0, 2)
	cur := words[0]
	for _, w := range words[1:] {
		candidate := cur + " " + w
		if render.MeasureUITextWidth(candidate) <= maxW {
			cur = candidate
			continue
		}
		lines = append(lines, cur)
		cur = w
	}
	lines = append(lines, cur)
	return lines
}

// drawTooltipArrow paints a filled triangle whose apex sits at the tooltip
// edge facing the anchor and points toward the anchor. The apex is biased
// toward the anchor's center so the arrow visually connects when the body
// got nudged by a screen-edge clamp.
func drawTooltipArrow(s canvas.Surface, body, anchor render.Rect, p Placement, col color.RGBA) {
	sz := arrowSize()
	centerX := body.X + body.W/2
	centerY := body.Y + body.H/2
	if p == PlacementBottom || p == PlacementTop {
		ax := anchor.X + anchor.W/2
		if ax >= body.X+sz && ax <= body.Right()-sz {
			centerX = ax
		}
	} else {
		ay := anchor.Y + anchor.H/2
		if ay >= body.Y+sz && ay <= body.Bottom()-sz {
			centerY = ay
		}
	}
	var apex, base0, base1 [2]float64
	switch p {
	case PlacementTop: // tooltip above anchor; apex points DOWN
		apex = [2]float64{float64(centerX), float64(body.Bottom() + sz)}
		base0 = [2]float64{float64(centerX - sz), float64(body.Bottom())}
		base1 = [2]float64{float64(centerX + sz), float64(body.Bottom())}
	case PlacementLeft: // tooltip left of anchor; apex points RIGHT
		apex = [2]float64{float64(body.Right() + sz), float64(centerY)}
		base0 = [2]float64{float64(body.Right()), float64(centerY - sz)}
		base1 = [2]float64{float64(body.Right()), float64(centerY + sz)}
	case PlacementRight: // tooltip right of anchor; apex points LEFT
		apex = [2]float64{float64(body.X - sz), float64(centerY)}
		base0 = [2]float64{float64(body.X), float64(centerY - sz)}
		base1 = [2]float64{float64(body.X), float64(centerY + sz)}
	default: // PlacementBottom: tooltip below anchor; apex points UP
		apex = [2]float64{float64(centerX), float64(body.Y - sz)}
		base0 = [2]float64{float64(centerX - sz), float64(body.Y)}
		base1 = [2]float64{float64(centerX + sz), float64(body.Y)}
	}
	render.DrawAAFilledTriangle(s, apex, base0, base1, col)
}

// richTooltipPopup is the interactive Material 3 rich-tooltip card rendered on the
// popup layer. It stacks the subhead, supporting text, and action buttons,
// paints the Surface card (medium corner + elevation) from its style,
// and repositions next to the anchor each frame. The subhead and supporting
// text are pre-wrapped and drawn directly (Label has no working wrap);
// the action buttons are real child widgets so they hit-test and stay clickable.
//
// **invariant:** Bounds() is in screen coordinates (the popup-layer contract);
// the card is not parented under the anchor, so no CursorTransformer applies.
type richTooltipPopup struct {
	*core.BaseWidget
	tt           *ToolTip
	subheadLines []string
	bodyLines    []string
	actionRow    *core.BaseWidget // nil when the tooltip has no actions
}

func newRichTooltipPopup(tt *ToolTip) *richTooltipPopup {
	p := &richTooltipPopup{BaseWidget: core.NewBaseWidget(tt.ID() + "_rich"), tt: tt}
	p.SetSelf(p) // the action row's chain must end at the card, not its BaseWidget
	p.SetStyle(tt.richStyle())
	st := render.StyleOrDefault(tt.richStyle())
	innerMax := p.effectiveMaxWidth() - st.Padding.Left - st.Padding.Right
	if innerMax < 0 {
		innerMax = 0
	}
	if tt.Subhead != "" {
		p.subheadLines = wrapUIText(tt.Subhead, innerMax)
	}
	if tt.Text != "" {
		p.bodyLines = wrapUIText(tt.Text, innerMax)
	}
	if len(tt.Actions) > 0 {
		row := core.NewBaseWidget(p.ID() + "_actions")
		row.SetSelf(p) // the actions' chain must end at the card, not the row
		row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
		for _, a := range tt.Actions {
			row.AddChild(a)
		}
		p.actionRow = row
		p.AddChild(row)
	}
	return p
}

// ScreenRooted marks the card as living in screen space (popup-layer contract).
func (p *richTooltipPopup) ScreenRooted() bool { return true }

// effectiveMaxWidth returns the rich card's wrap/cap width (Material 3: 320dp).
func (p *richTooltipPopup) effectiveMaxWidth() int {
	if p.tt.MaxWidth > 0 {
		return p.tt.MaxWidth
	}
	if w := theme.Active().Tokens.TooltipRichMaxWidth; w > 0 {
		return w
	}
	return tooltipRichMaxPx
}

// cardSize returns the card's natural size from the wrapped text lines plus
// the optional action row, capped at the rich max width.
func (p *richTooltipPopup) cardSize() render.Size {
	st := render.StyleOrDefault(p.Style())
	tok := theme.Active().Tokens

	contentW := 0
	for _, lines := range [][]string{p.subheadLines, p.bodyLines} {
		for _, l := range lines {
			if w := render.MeasureUITextWidth(l); w > contentW {
				contentW = w
			}
		}
	}

	h := len(p.subheadLines) * render.UITextHeight
	if len(p.bodyLines) > 0 {
		if h > 0 {
			h += tok.Space(theme.GapUnitTight) // subhead → supporting text
		}
		h += len(p.bodyLines) * render.UITextHeight
	}
	if p.actionRow != nil {
		rowSz := p.actionRow.Measure(render.Constraints{MaxW: p.effectiveMaxWidth()})
		if rowSz.W > contentW {
			contentW = rowSz.W
		}
		if h > 0 {
			h += tok.Space(theme.GapUnitDefault) // supporting text → actions row
		}
		h += rowSz.H
	}

	w := contentW + st.Padding.Left + st.Padding.Right
	if mx := p.effectiveMaxWidth(); w > mx {
		w = mx
	}
	return render.Size{W: w, H: h + st.Padding.Top + st.Padding.Bottom}
}

// position places the card next to the anchor in screen coordinates (clamped
// to the viewport when screenW/H are known; 0 = skip) and lays out the action
// row pinned to the card's bottom-left.
func (p *richTooltipPopup) position(screenW, screenH int) {
	sz := p.cardSize()
	var anchor render.Rect
	if p.tt.parent != nil {
		anchor = dispatch.WidgetToScreenRect(p.tt.parent, p.tt.parent.Bounds()).Rect()
	}
	gap := anchorGap()
	var x, y int
	switch p.tt.Placement {
	case PlacementTop:
		x = anchor.X + (anchor.W-sz.W)/2
		y = anchor.Y - sz.H - gap
	case PlacementLeft:
		x = anchor.X - sz.W - gap
		y = anchor.Y + (anchor.H-sz.H)/2
	case PlacementRight:
		x = anchor.Right() + gap
		y = anchor.Y + (anchor.H-sz.H)/2
	default: // PlacementBottom
		x = anchor.X + (anchor.W-sz.W)/2
		y = anchor.Bottom() + gap
	}
	if screenW > 0 {
		if x+sz.W > screenW {
			x = screenW - sz.W
		}
		if x < 0 {
			x = 0
		}
	}
	if screenH > 0 {
		if y+sz.H > screenH {
			y = screenH - sz.H
		}
		if y < 0 {
			y = 0
		}
	}
	p.SetBounds(render.Rect{X: x, Y: y, W: sz.W, H: sz.H})
	if p.actionRow != nil {
		st := render.StyleOrDefault(p.Style())
		rowSz := p.actionRow.Measure(render.Constraints{MaxW: sz.W})
		p.actionRow.Layout(render.Rect{
			X: x + st.Padding.Left,
			Y: y + sz.H - st.Padding.Bottom - rowSz.H,
			W: rowSz.W,
			H: rowSz.H,
		})
	}
}

// Draw paints the card background (Surface + elevation + medium
// corner) directly to screen so the elevation shadow isn't clipped, then the
// subhead (bold OnSurface), the supporting text (OnSurfaceVariant), and the
// action row.
func (p *richTooltipPopup) Draw(s canvas.Surface) {
	p.position(s.Bounds().Dx(), s.Bounds().Dy())
	st := render.StyleOrDefault(p.Style())
	b := p.Bounds()
	surfSt := *st
	surfSt.BorderRadius = theme.ShapeRadius(p.tt.Shape(), b.W, b.H)
	render.DrawElevationShadowRounded(s, b, surfSt.BorderRadius, st.Elevation)
	render.DrawBackgroundBorder(s, &surfSt, b)

	tok := theme.Active().Tokens
	subhead, body := p.textBoxes()
	baseY := subhead.Y + render.UITextBaseline
	for _, l := range p.subheadLines {
		render.DrawUITextBold(s, l, subhead.X, baseY, tok.OnSurface)
		baseY += render.UITextHeight
	}
	x := body.X
	baseY = body.Y + render.UITextBaseline
	for _, l := range p.bodyLines {
		render.DrawUIText(s, l, x, baseY, tok.OnSurfaceVariant)
		baseY += render.UITextHeight
	}
	if p.actionRow != nil {
		p.actionRow.Draw(s)
	}
}

// OnDismiss resets the owning tooltip's state when the card closes (by
// click-outside, programmatic dismiss, or dispatcher tear-down).
func (p *richTooltipPopup) OnDismiss() {
	p.tt.visible = false
	p.tt.hoverFrame = -1
	p.tt.leaveFrame = 0
	if p.tt.richPopup == p {
		p.tt.richPopup = nil
	}
}

// Fallbacks, in Space multiples, for themes that leave the tooltip tokens unset.
const (
	// tooltipArrowMult matches the theme default TooltipArrowSize (1 unit);
	// the arrow is widget-private geometry drawn from that size.
	tooltipArrowMult = 1
	tooltipGapMult   = theme.GapUnitTight
)

// tooltipArrowEmbedPx is the fixed 2px the arrow overlaps into the tooltip
// body edge: private arrow-drawing geometry, not a spacing role, so it stays
// fixed while the anchor gap scales with the theme.
const tooltipArrowEmbedPx = 2

// tooltipPlainMaxPx and tooltipRichMaxPx are the fixed Material 3 wrap caps
// (300dp plain, 320dp rich): sizes, not spacing, used only when the theme
// leaves the corresponding tokens unset.
const (
	tooltipPlainMaxPx = 300
	tooltipRichMaxPx  = 320
)

// textBoxes returns the rects the rich card's subhead and supporting text
// paint in: the card inset by its padding, the subhead lines first, then — a
// tight gap below when both show — the body lines. Shared by Draw and
// PaintedText.
func (p *richTooltipPopup) textBoxes() (subhead, body render.Rect) {
	st := render.StyleOrDefault(p.Style())
	tok := theme.Active().Tokens
	b := p.Bounds()
	x := b.X + st.Padding.Left
	w := b.W - st.Padding.Left - st.Padding.Right
	subhead = render.Rect{X: x, Y: b.Y + st.Padding.Top, W: w, H: len(p.subheadLines) * render.UITextHeight}
	y := subhead.Y + subhead.H
	if len(p.subheadLines) > 0 && len(p.bodyLines) > 0 {
		y += tok.Space(theme.GapUnitTight)
	}
	body = render.Rect{X: x, Y: y, W: w, H: len(p.bodyLines) * render.UITextHeight}
	return subhead, body
}
