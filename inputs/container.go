package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/internal/measured"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Container is a layout host that paints a styled background and arranges its
// children inside the variant's padding. It differs from a raw core.BaseWidget
// in that Measure / core.Layout / Draw all consult the Variant-derived style —
// so the Material 3 padding actually pushes children inward instead of just changing the
// painted ring. Colours/dimensions come from per-widget style fields (Fill /
// TextColor / BorderColor / BorderWidth / Elevation) overlaid on the Variant
// default; see resolveStyle.
//
// The Filled variant follows Material 3 tonal elevation: a single Elevation field drives
// both the fill tone (theme.SurfaceAtElevation) and the drop shadow, so a raised
// container both lightens and casts a shadow. Elevation 0 is a flat card;
// Outlined is a flat surface with a hairline; Plain is chrome-free.
//
// Scrolling is a property, not a separate widget: set OverflowX / OverflowY to
// Auto/Scroll/Hidden and the container clips overflowing content to its viewport,
// reserves a scrollbar gutter, and accepts wheel + thumb-drag scrolling (the role
// the former ScrollArea widget filled). OverflowVisible preserves the historical
// unclipped, overflow-propagating behaviour. The default (OverflowDefault)
// follows the size: an axis whose size the author fixed (SetFixedSize, so
// Min = Max) keeps exactly that size, clips, and scrolls when its content is
// larger; any other axis is Visible. EffectiveOverflowX / EffectiveOverflowY
// report the mode an axis actually runs in.
//
// **invariant:** Measure never reports more than a positive Hints.Max on
// either axis.
// **invariant:** a fixed axis with Overflow Default clips and scrolls when its
// content is larger, and reserves no gutter while the content fits.
// **invariant:** the variant (SetVariant / Variant) is one of the declared theme.ContainerVariant
// constants; it selects the DERIVED base appearance (fill / border / elevation /
// padding), computed fresh each frame from live tokens so a theme edit cascades.
// **invariant:** in source mode (SetSource with a non-nil source) the
// container's children are exactly the loaded rows' template instances in
// row order; the binding owns child membership until SetSource(nil, nil).
type Container struct {
	*core.BaseWidget
	variant theme.ContainerVariant

	// Style fields. Each overlays the colour/dimension the Variant would otherwise
	// derive: a zero value means "follow Variant"; a set value pins that slot to a
	// theme token or a literal. This is Container's realisation of the framework's
	// unified "every colour/dimension a widget paints is a token-defaulted,
	// overridable field" model — the same one Alert uses (see orDerive). It
	// replaced the theme.ContainerStyles table: the widget now owns the values it
	// paints, and a variant restyles by overriding these fields.
	Fill theme.ColorValue // surface fill (derives per Variant)
	// FillGradient is a token-bound linear gradient fill. With two or more
	// stops it paints instead of Fill, resolved against the active theme's
	// tokens on every draw so a token-bound stop follows a theme switch;
	// border, elevation, Frost and the corner shape still apply. With fewer
	// than two stops it is ignored and the Container paints exactly as with
	// it unset. EffectiveFill keeps reporting the solid fill.
	FillGradient theme.GradientValue
	TextColor    theme.ColorValue // text tone (derives OnSurface)
	BorderColor  theme.ColorValue // ring colour; paints only when the border width is > 0 (derives Outline)
	BorderWidth  theme.DimValue   // ring width (derives 1 for Outlined, 0 otherwise)
	Elevation    theme.DimValue   // Material 3 elevation: drives Filled's fill tone AND drop shadow (derives 0)

	// Frost is a backdrop blur, in spacing grid units: the blur radius is
	// theme.Active().Tokens.Space(float64(Frost)); 0 or less is off. When it is
	// on, Draw finds the image the Container sits over — the nearest earlier
	// sibling *Image whose DisplayedRect intersects the Container's bounds,
	// else the nearest ancestor whose resolved style has a BackgroundImage with
	// a fit other than Tile — and paints the matching region of its blurred
	// copy (render.BlurredImage, computed once and cached) clipped to the
	// Container's own shape, before the normal background (Fill, border,
	// elevation) is painted over it: a translucent Fill gives the tint, an
	// opaque one hides the frost. Parts of the Container outside the image's
	// displayed rect get no frost; with no image found, a Tile background, or a
	// zero displayed rect, it paints exactly as with Frost 0.
	//
	// The limit: Frost frosts the photo the Container sits on — an Image
	// sibling or a style BackgroundImage — not arbitrary widgets painted behind
	// it. A Label or another Container under a frosted Container stays sharp.
	Frost int

	// restFill, when set (non-zero), replaces the Filled variant's elevation-0
	// tone. Card sets it for a Filled card at rest so the card reads two ladder
	// steps from the surface behind it (theme.Tokens.SurfaceTwoStepsFrom); a
	// plain Container never sets it. The Fill field still wins over it.
	restFill color.RGBA

	// OverflowX / OverflowY control horizontal / vertical scrolling. NewContainer
	// starts both at OverflowDefault, which follows the size (see
	// EffectiveOverflowX). See the Overflow constants.
	OverflowX, OverflowY Overflow

	// createPub broadcasts the Create signal — the insert seam of a
	// bound container, and the twin of Tree.Create. A data binding subscribes
	// to read the composer's widgets, run the insert, then reload; a connector
	// wires a Button's Clicked to Create(). Publishing with no subscribers is
	// a no-op. Subscribe via SubscribeCreate. The composer itself is normally
	// the SetTrailing slot, which is the one child a row rebuild won't sweep.
	createPub core.Publisher[struct{}]

	scroll      ScrollState
	lastContent render.Size // natural content size from the last scrolled Layout
	rows        *rowBinding // non-nil = source mode; see source.go
	dataTick    int
	dataErr     *DataError
	trailing    core.Widget // pinned last child in source mode; see SetTrailing
	// clipToBounds, set by a subclass whose content bleeds past the viewport
	// (Card's media band), keeps Draw's child clip at the widget bounds instead
	// of the scroll viewport, which excludes the padding a bleed spans.
	clipToBounds bool

	// frostLayer is the retained scratch layer the rounded-corner frost path
	// rasterises into before stamping it (drawFrost); the square path draws
	// straight to the surface. Recreated only when the clip size changes,
	// mirroring Image.clipLayer.
	frostLayer canvas.Surface

	// authoredMin is Hints.Min as a caller last set it; publishedMin is the
	// value Measure last wrote there. Keeping both lets each Measure re-derive
	// the content floor from scratch — a container whose children shrank must be
	// able to shrink again — without ever erasing a min the caller asked for.
	// See applyContentMin.
	authoredMin  render.Size
	publishedMin render.Size

	// measured answers a Measure this layout pass has already asked. See Measure.
	measured measured.Memo[core.SizeHints]

	// lastAlign is the most recent measurement's alignment insets at the width
	// asked, kept for the same pass even when a descendant called
	// ForgetMeasures during the measurement (so the Memo declined to store it).
	lastAlignW  int
	lastAlignT  int
	lastAlignB  int
	lastAlignOK bool
}

func NewContainer(id string) *Container {
	c := &Container{
		BaseWidget: core.NewBaseWidget(id),
		OverflowX:  OverflowDefault,
		OverflowY:  OverflowDefault,
	}
	// Children see the Container, not its embedded BaseWidget, as their
	// Parent(), so an ancestor walk (surfaceBehind) can read its surface. A
	// type that embeds Container (Card, the kanban lanes) re-registers itself.
	c.SetSelf(c)
	c.installScrollHandlers()
	return c
}

// Variant reports the chrome shape the derived appearance follows.
func (c *Container) Variant() theme.ContainerVariant { return c.variant }

// SetVariant switches the chrome shape. Appearance is derived fresh each
// frame, so a repaint is all it takes.
func (c *Container) SetVariant(v theme.ContainerVariant) {
	c.variant = v
	c.Repaint()
}

// authoredMinNow is Hints.Min as the caller authored it, without the content
// floor Measure publishes into it (applyContentMin): the authored base while
// Hints.Min still holds the value Measure last published, else Hints.Min
// itself, which a caller has written since.
func (c *Container) authoredMinNow() render.Size {
	if c.Hints.Min == c.publishedMin {
		return c.authoredMin
	}
	return c.Hints.Min
}

// axisFixed reports whether the author fixed the container's size on one
// axis: the authored minimum equals a positive Hints.Max there (SetFixedSize).
// It reads the authored minimum, never the published content floor, so a
// max-only container whose content floor reaches its cap is not mistaken for
// a fixed one.
func (c *Container) axisFixed(horizontal bool) bool {
	mn := c.authoredMinNow()
	if horizontal {
		return c.Hints.Max.W > 0 && mn.W == c.Hints.Max.W
	}
	return c.Hints.Max.H > 0 && mn.H == c.Hints.Max.H
}

// effectiveOverflow resolves one axis's field: an explicit value as it is;
// OverflowDefault as Auto on an author-fixed axis, else Visible.
func (c *Container) effectiveOverflow(o Overflow, horizontal bool) Overflow {
	if o != OverflowDefault {
		return o
	}
	if c.axisFixed(horizontal) {
		return OverflowAuto
	}
	return OverflowVisible
}

// EffectiveOverflowX is the mode the horizontal axis runs in: OverflowX when
// it is set to anything but OverflowDefault; else OverflowAuto when the author
// fixed the width (SetFixedSize) and OverflowVisible otherwise. Measure,
// Layout, Draw and ExpandForPrint all read this, never the raw field.
//
// **invariant:** never returns OverflowDefault.
func (c *Container) EffectiveOverflowX() Overflow { return c.effectiveOverflow(c.OverflowX, true) }

// EffectiveOverflowY is EffectiveOverflowX for the vertical axis: OverflowY
// when set, else OverflowAuto on an author-fixed height, else OverflowVisible.
//
// **invariant:** never returns OverflowDefault.
func (c *Container) EffectiveOverflowY() Overflow { return c.effectiveOverflow(c.OverflowY, false) }

// derivedX / derivedY report whether the axis's Auto came from
// OverflowDefault rather than from the author. A derived Auto fits before it
// scrolls: its content is measured bounded on the axis, and its gutter is
// reserved only while the content is larger than the viewport.
func (c *Container) derivedX() bool { return c.OverflowX == OverflowDefault && c.axisFixed(true) }
func (c *Container) derivedY() bool { return c.OverflowY == OverflowDefault && c.axisFixed(false) }

// absorbsAny reports whether either axis clips + absorbs overflow.
func (c *Container) absorbsAny() bool {
	return c.EffectiveOverflowX().absorbs() || c.EffectiveOverflowY().absorbs()
}

// scrollsAny reports whether either axis is interactively scrollable.
func (c *Container) scrollsAny() bool {
	return c.EffectiveOverflowX().scrolls() || c.EffectiveOverflowY().scrolls()
}

// ScrollsX reports whether horizontal overflow is interactively scrollable
// (effective mode Auto/Scroll, including a fixed width left at Default):
// content past the viewport's left/right edge is reachable by scrolling, not
// clipped away. Exported so layout checkers (pagecheck) can tell a scrollable
// overflow from a real containment violation without re-implementing the
// overflow vocabulary.
func (c *Container) ScrollsX() bool { return c.EffectiveOverflowX().scrolls() }

// ScrollsY reports whether vertical overflow is interactively scrollable
// (effective mode Auto/Scroll, including a fixed height left at Default):
// content past the viewport's top/bottom edge is reachable by scrolling, not
// clipped away.
func (c *Container) ScrollsY() bool { return c.EffectiveOverflowY().scrolls() }

// installScrollHandlers wires wheel + thumb-drag input into the embedded
// ScrollState. The handlers no-op unless an axis is interactively scrollable, so
// a plain (OverflowVisible) Container behaves exactly as before.
func (c *Container) installScrollHandlers() {
	c.OnWheel = func(ev *core.WheelEvent) {
		if !c.scrollsAny() {
			return
		}
		step := theme.Active().Tokens.Space(theme.ScrollStepUnits)
		if c.scroll.Wheel(ev.DX, ev.DY, step) {
			c.relayoutScrolled()
			ev.Handled = true // consumed; otherwise it bubbles to an outer scroll
		}
	}
	c.OnMouseDown = func(ev *core.MouseEvent) {
		if !c.scrollsAny() || ev.Button != core.MouseButtonLeft {
			return
		}
		if c.scroll.PressInGutter(ev.Pos) {
			c.relayoutScrolled()
			dispatch.CaptureMouse(c)
			ev.Handled = true
		}
	}
	c.OnMouseUp = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft && c.scroll.Dragging() {
			c.scroll.EndDrag()
			dispatch.ReleaseMouseFor(c)
		}
	}
	c.OnMouseMove = func(ev *core.MouseMoveEvent) {
		if c.scroll.Dragging() {
			// A button release that arrived as a move (no routed MouseUp) still
			// ends the drag AND must release capture, or every later event keeps
			// routing here and the rest of the UI freezes.
			if !ev.Buttons.IsPressed(core.MouseButtonLeft) {
				c.scroll.EndDrag()
				dispatch.ReleaseMouseFor(c)
				return
			}
			if c.scroll.DragTo(ev.Pos) {
				c.relayoutScrolled()
			}
			return
		}
		if c.scrollsAny() && c.scroll.Hover(ev.Pos) {
			c.RepaintSelf()
		}
	}
	c.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered && c.scroll.ClearHover() {
			c.RepaintSelf()
		}
	}
}

// relayoutScrolled repaints and re-arranges children at the current scroll offset.
// The repaint comes first: it makes containers forget their measurements, so after
// the layout it would throw away the ones the frame's own layout pass can use.
func (c *Container) relayoutScrolled() {
	c.Repaint()
	c.Layout(c.Bounds())
	measured.Scrolled()
}

// ScrollOffset returns the current scroll offset in pixels (x, y).
func (c *Container) ScrollOffset() (x, y int) { return c.scroll.OffsetX, c.scroll.OffsetY }

// ScrollTo sets the scroll offset in pixels, clamps it to the scrollable range,
// and re-arranges. Components for an OverflowVisible axis have no effect.
func (c *Container) ScrollTo(x, y int) {
	c.placeRows()
	c.scroll.OffsetX, c.scroll.OffsetY = x, y
	c.scroll.Clamp()
	c.scroll.noteScrolled()
	c.relayoutScrolled()
}

// ScrollBy implements core.Scroller through the Container's ScrollState: it
// applies what it can of (dx, dy), relayouts only when an offset moved, and
// returns the unapplied remainder for outward chaining.
func (c *Container) ScrollBy(dx, dy int) (restX, restY int) {
	if dx == 0 && dy == 0 {
		return 0, 0
	}
	if !c.scrollsAny() {
		return dx, dy
	}
	c.placeRows()
	beforeX, beforeY := c.scroll.OffsetX, c.scroll.OffsetY
	restX, restY = c.scroll.ScrollBy(dx, dy)
	if c.scroll.OffsetX != beforeX || c.scroll.OffsetY != beforeY {
		c.relayoutScrolled()
	}
	return restX, restY
}

// CanScroll implements core.Scroller. A Container scrolls at any point in its
// area, so at is ignored; the ScrollState answers by axis and direction.
func (c *Container) CanScroll(_ render.Point, dx, dy int) bool {
	if !c.scrollsAny() {
		return false
	}
	return c.scroll.CanScroll(dx, dy)
}

// InScrollbar implements core.ScrollbarHit: p is in a visible scrollbar gutter
// of a container that scrolls on at least one axis.
func (c *Container) InScrollbar(p render.Point) bool {
	return c.scrollsAny() && c.scroll.InGutter(p)
}

var (
	_ core.Scroller     = (*Container)(nil)
	_ core.ScrollbarHit = (*Container)(nil)
)

// SetFollowEnd turns follow-end on or off for vertical scrolling (off by
// default). While on and the view is at the end, content growth keeps the view
// at the end in the same layout pass; scrolling away from the end (wheel,
// thumb drag, track click, ScrollTo) releases it and scrolling back re-engages
// it. Turning it on engages it. It is behaviour, not a layout property, so
// the catalog lists it as the FollowEnd feature.
func (c *Container) SetFollowEnd(on bool) {
	c.scroll.SetFollowEnd(on)
	c.relayoutScrolled()
}

// FollowEnd reports whether follow-end mode is on.
func (c *Container) FollowEnd() bool { return c.scroll.FollowEnd() }

// containerAppearance is the Variant-derived base look before any style-field
// override: text tone, border width, resting elevation, and padding (px). The
// surface FILL is derived separately (variantFill) because the Filled variant's
// tone tracks the RESOLVED elevation — which the Elevation field may override —
// so it can't be pinned per-variant here. Border COLOUR is always Outline (it
// paints only when the width is > 0). Colours read live tokens so a theme edit
// cascades — this replaced the theme.ContainerStyles table.
func (c *Container) containerAppearance() (text color.RGBA, borderW, elevation, pad int) {
	tok := &theme.Active().Tokens
	p := tok.Space(theme.InsetUnitLg)
	switch c.variant {
	case theme.ContainerOutlined:
		// conformance:ignore custom-spacing -- Outlined hairline ring is fixed at 1px by design
		return tok.OnSurface, 1, 0, p
	case theme.ContainerPlain:
		// Chrome-free layout host: no border/elevation/padding.
		return tok.OnSurface, 0, 0, 0
	default: // ContainerFilled
		return tok.OnSurface, 0, 0, p
	}
}

// variantFill is the Variant-derived surface fill at the given RESOLVED elevation.
// Filled climbs the tonal-elevation ladder (theme.SurfaceAtElevation) so a raised
// container also reads lighter; Outlined sits on the flat resting Surface; Plain
// is transparent (chrome-free layout host). A Filled container at elevation 0
// with restFill set (a Filled Card) paints restFill instead.
func (c *Container) variantFill(elevation int) color.RGBA {
	tok := &theme.Active().Tokens
	switch c.variant {
	case theme.ContainerPlain:
		return color.RGBA{}
	case theme.ContainerOutlined:
		return tok.Surface
	default: // ContainerFilled
		if elevation <= 0 && c.restFill != (color.RGBA{}) {
			return c.restFill
		}
		return tok.SurfaceAtElevation(elevation)
	}
}

// surfaceToner is a paper that can say what tone it paints behind its
// descendants. ok is false when it paints nothing opaque (a Plain container,
// a translucent fill), so the walk looks further up. Container implements it
// (and so does Card, which embeds one); other papers can join without a type
// switch in surfaceBehind.
type surfaceToner interface {
	surfaceTone() (color.RGBA, bool)
}

// frameDrawer is a paper that may already draw a visible frame around its content.
type frameDrawer interface{ drawsFrame() bool }

// drawsFrame reports whether the container paints a visible frame: a border,
// a resolved elevation above 0, or an opaque fill that differs from the surface
// behind it. Plain, translucent, and same-as-surface containers report false.
// Card inherits it by embedding Container.
func (c *Container) drawsFrame() bool {
	_, borderW, _, _ := c.containerAppearance()
	width := borderW
	if !c.BorderWidth.IsZero() {
		width = c.BorderWidth.Resolve(theme.Active().Tokens)
	}
	if width > 0 {
		return true
	}
	if c.resolvedElevation() > 0 {
		return true
	}
	f := c.EffectiveFill()
	return f.A == 0xff && f != surfaceBehind(c)
}

// surfaceTone reports the container's resolved fill when it is opaque.
func (c *Container) surfaceTone() (color.RGBA, bool) {
	f := c.EffectiveFill()
	return f, f.A == 0xff
}

// surfaceBehind is the surface tone w sits on: the resolved fill of the first
// ancestor that paints an opaque surface (a Container, or a Card through the
// Container it embeds). With no such ancestor it is the ground
// (SurfaceDim), which is what every canvas and page paints.
//
// Dialog does not join the walk: a card inside a dialog steps from the ground,
// which still differs from the dialog's SurfaceHigh paper.
func surfaceBehind(w core.Widget) color.RGBA {
	for p := w.Parent(); p != nil; p = p.Parent() {
		if st, ok := p.(surfaceToner); ok {
			if c, opaque := st.surfaceTone(); opaque {
				return c
			}
		}
	}
	return theme.Active().Tokens.SurfaceDim
}

// resolvedElevation is the elevation the container actually paints with: the
// Elevation override when set, else the Variant's resting level (0). Both the
// fill tone and the drop shadow read from it.
func (c *Container) resolvedElevation() int {
	_, _, baseElev, _ := c.containerAppearance()
	if !c.Elevation.IsZero() {
		return c.Elevation.Resolve(theme.Active().Tokens)
	}
	return baseElev
}

// resolveStyle builds the render.Style Draw / Measure / Layout paint and space
// with: the Variant-derived appearance, each slot overlaid by its style field
// when set, then merged under any per-instance render.Style (SetStyle still wins,
// for the legacy node.Props["style"] path during the transition).
func (c *Container) resolveStyle() *render.Style {
	tok := &theme.Active().Tokens
	text, borderW, _, pad := c.containerAppearance()

	width := borderW
	if !c.BorderWidth.IsZero() {
		width = c.BorderWidth.Resolve(*tok)
	}
	elev := c.resolvedElevation()
	fillC := c.Fill.Or(c.variantFill(elev))
	textC := c.TextColor.Or(text)
	st := &render.Style{
		BackgroundColor: &fillC,
		TextColor:       &textC,
		BorderWidth:     width,
		Elevation:       elev,
		Padding:         render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad},
	}
	if width > 0 {
		bc := c.BorderColor.Or(tok.Outline)
		st.BorderColor = &bc
	}
	if !c.FillGradient.IsZero() {
		g := c.FillGradient.Resolve(*tok)
		st.BackgroundGradient = &g
	}
	return c.ResolveStyle(st)
}

// EffectivePadding is the padding the container lays its children out with — the
// Variant-derived padding overlaid by any per-instance style. The container owns
// its padding now (it is not on the widget's Style() nor in a theme table), so a
// consumer that needs it — the host canvas computing drop zones — reads it
// here rather than guessing from theme.Container.Default.
func (c *Container) EffectivePadding() render.Box {
	if c.Style() == nil && c.DerivedStyle() == nil {
		// Measure asks this of every container in the tree, so the common case
		// builds no style to read one field of it.
		_, _, _, pad := c.containerAppearance()
		return render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}
	}
	return c.resolveStyle().Padding
}

// EffectiveFill is the background colour the container actually paints — the
// Fill override when set, else the Variant-derived surface fill (transparent
// for ContainerPlain). Exposed for the same reason as EffectivePadding: a
// consumer needs the resolved value, not the raw Fill field, which is zero
// while the container follows its Variant. The conformance page-checker reads
// it to tell whether a nested container repeats its parent's background.
func (c *Container) EffectiveFill() color.RGBA {
	if st := c.resolveStyle(); st.BackgroundColor != nil {
		return *st.BackgroundColor
	}
	return color.RGBA{}
}

// The eff* accessors report each style slot's EFFECTIVE authored value — the
// override when set, else the Variant-derived value recovered as a theme token.
// They back the catalog Get closures so the Variants editor / property panel always
// show a concrete, token-bound value (never a blank) even while the field is
// unset; editing one writes an override. Mirrors Alert's eff* accessors.
func (c *Container) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	return theme.ColorValueForColor(c.variantFill(c.resolvedElevation()))
}

func (c *Container) effText() theme.ColorValue {
	if !c.TextColor.IsZero() {
		return c.TextColor
	}
	text, _, _, _ := c.containerAppearance()
	return theme.ColorValueForColor(text)
}

func (c *Container) effBorderColor() theme.ColorValue {
	if !c.BorderColor.IsZero() {
		return c.BorderColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.Outline)
}

func (c *Container) effBorderWidth() theme.DimValue {
	if !c.BorderWidth.IsZero() {
		return c.BorderWidth
	}
	_, bw, _, _ := c.containerAppearance()
	return theme.DimValue{Literal: bw}
}

func (c *Container) effElevation() theme.DimValue {
	if !c.Elevation.IsZero() {
		return c.Elevation
	}
	_, _, elev, _ := c.containerAppearance()
	return theme.DimValue{Literal: elev}
}

// Measure overrides core.BaseWidget.Measure so the container's natural size
// includes the themed padding. core.BaseWidget reads only b.Style().Padding,
// which skips the theme — meaning a theme-defined padding never grew
// the parent and children butted up against the parent's outer edge.
//
// The container also propagates its children's intrinsic minimum upward:
// if children (after clampSize already enforced their own Hints.Min)
// produced a content size larger than the constraint's MaxW/MaxH would
// allow, the container reports the natural content size rather than the
// clamped one on every axis whose effective mode does not absorb overflow
// (Visible). That lets a descendant's Hints.Min reach all the way up
// through nested containers to whichever ancestor can actually grow
// (or, when no one can, leaves the overflow visible so the user notices
// the panel is too narrow rather than getting silently squashed fields).
// The put-back never passes a positive Hints.Max: a fixed or capped axis
// keeps its size whatever the mode, so a fixed 240 x 140 box holding 248px
// of content reports 240 x 140 — in a row too, where its siblings stretch to
// the row's height and would otherwise take the 248.
//
// An axis left at OverflowDefault whose size the author fixed runs as a
// derived Auto (EffectiveOverflowY) that fits before it scrolls: its content
// is measured bounded at the box, and the scrollbar gutter is added to the
// report only when the content is larger than the box on that axis (the
// vertical gutter widens an unfixed width; a fixed width keeps its size). An
// explicit Auto / Scroll reserves the gutter up front, as it always has.
//
// Measure also gives the container an INTRINSIC minimum of its own, aggregated
// from its children through the layout engine (Layout.MinSize) and grown by the
// themed padding. A parent layout's shrink pass takes space only from stretch
// children, each clamped at its Hints.Min, so this is the floor a stretch
// container may be squeezed to; a non-stretch container keeps its natural size
// and is never squeezed at all. Without it a stretch container reported
// Hints.Min = 0, so the shrink pass had nothing to clamp against and could
// squeeze it to nothing; its own child then took the squeezed size through
// cross-axis stretch and ended up far below the min it owns. A container owns
// its size hints like any other widget (CLAUDE.md), and what it needs is what
// its content needs.
//
// The answer is remembered until something changes (measured.Memo), because one
// layout pass asks a nested container the same question once for every level above
// it. The minimum it published then is published again with it.
//
// **invariant:** Measure never reports more than a positive Hints.Max on
// either axis.
// **invariant:** a fixed axis with Overflow Default clips and scrolls when its
// content is larger, and reserves no gutter while the content fits.
func (c *Container) Measure(con render.Constraints) render.Size {
	if c.waitingData() || c.failedData() {
		h := 8 * theme.Active().Tokens.Space(8)
		if con.MaxH > 0 && h > con.MaxH {
			h = con.MaxH
		}
		return c.ClampToHints(render.Size{W: con.MaxW, H: h}, con)
	}
	hints := c.Hints
	hints.Min = c.authoredMinNow()
	mode := int(c.OverflowX)<<8 | int(c.OverflowY)
	out := c.measured.Measure(con, hints, mode, func() measured.Answer {
		size, top, bottom := c.measure(con)
		c.lastAlignW, c.lastAlignT, c.lastAlignB, c.lastAlignOK = con.MaxW, top, bottom, true
		return measured.Answer{Size: size, Min: c.Hints.Min, AlignTop: top, AlignBottom: bottom}
	})
	if c.Hints.Min != out.Min {
		// Remembered, so the last minimum published was for other constraints.
		c.authoredMin = hints.Min
		c.Hints.Min, c.publishedMin = out.Min, out.Min
	}
	return out.Size
}

// measure is Measure without the memory. It also reports the row's alignment
// insets when its layout measures them alongside the size.
func (c *Container) measure(con render.Constraints) (render.Size, int, int) {
	ex, ey := c.EffectiveOverflowX(), c.EffectiveOverflowY()
	natural := render.Size{}
	alignTop, alignBottom := 0, 0
	if c.LayoutEngine() == nil {
		// No layout engine: fall back to the stacked-top-left extent
		// arrange lays children out with, plus padding, so a bare
		// container holding children measures its content instead of zero.
		// An empty container keeps zero natural size so its hints alone
		// decide (an accent bar's MinSize, not padding).
		if len(core.VisibleChildren(c.Children())) > 0 {
			pad := c.EffectivePadding()
			inner := core.DeductPadding(con, pad)
			natural = c.measureContent(render.Rect{W: inner.MaxW, H: inner.MaxH}).Add(pad)
		}
	} else if true {
		pad := c.EffectivePadding()
		// Measure children within our own capped width (see BaseWidget.Measure):
		// a fixed/max-width container laid out narrower than the incoming
		// constraint must compute a wrapping child's height at the width it
		// actually gets, or the height is too short and content clips.
		if mx := c.Hints.Max.W; mx > 0 && (con.MaxW <= 0 || mx < con.MaxW) {
			con.MaxW = mx
		}
		inner := core.DeductPadding(con, pad)
		dx, dy := c.derivedX(), c.derivedY()
		// A derived Auto measures its content bounded at the box on that axis,
		// the viewport layoutScrolled will give it.
		if dy {
			mh := core.DeductPadding(render.Constraints{MaxH: c.Hints.Max.H}, pad).MaxH
			if inner.MaxH <= 0 || mh < inner.MaxH {
				inner.MaxH = mh
			}
		}
		// Content wraps inside the viewport, which the scrollbar gutters of
		// scrollable axes narrow (layoutScrolled), so measure at that width. An
		// explicit Auto / Scroll reserves its gutter up front; a derived Auto
		// only once its content overflows (below).
		tok := &theme.Active().Tokens
		barW := tok.Space(theme.ScrollbarUnits)
		gutter := tok.ScrollbarGutter(barW)
		gutterY := ey.scrolls() && !dy
		gutterX := ex.scrolls() && !dx
		if gutterY && inner.MaxW > 0 {
			inner.MaxW = max(0, inner.MaxW-gutter)
		}
		if gutterX && inner.MaxH > 0 {
			inner.MaxH = max(0, inner.MaxH-gutter)
		}
		// The limit stays for content that scrolls, too: a child that takes whatever
		// height it is offered has the container ask for that height.
		kids := c.LayoutInputs()
		measureKids := func(cc render.Constraints) render.Size {
			if am, ok := c.LayoutEngine().(core.AlignMeasurer); ok {
				sz, top, bottom := am.MeasureAligned(kids, cc)
				alignTop, alignBottom = top, bottom
				return sz
			}
			alignTop, alignBottom = 0, 0
			return c.LayoutEngine().Measure(kids, cc)
		}
		sz := measureKids(inner)
		padW, padH := pad.Left+pad.Right, pad.Top+pad.Bottom
		// Fit before scroll: the derived gutter appears only when the content is
		// larger than the box, and the content is measured again inside it (Y
		// first, then X, as layoutScrolled does).
		for range 2 {
			if dy && !gutterY && sz.H+padH > c.Hints.Max.H {
				gutterY = true
				if inner.MaxW > 0 {
					inner.MaxW = max(0, inner.MaxW-gutter)
					sz = measureKids(inner)
				}
			}
			if dx && !gutterX && sz.W+padW > c.Hints.Max.W {
				gutterX = true
				if inner.MaxH > 0 {
					inner.MaxH = max(0, inner.MaxH-gutter)
					sz = measureKids(inner)
				}
			}
		}
		natural = sz.Add(pad)
		if gutterY {
			natural.W += gutter
		}
		if gutterX {
			natural.H += gutter
		}
		// After Measure, not before: children that derive their own min during
		// Measure (ComboBox, TextInput, nested Containers) have only just
		// published it.
		c.applyContentMin(c.LayoutEngine().MinSize(kids).Add(pad))
	}
	result := c.ClampToHints(natural, con)
	// A scrollable / clipping axis ABSORBS its overflow — report the viewport
	// (clamped) size and keep the excess inside, rather than propagating the
	// natural extent up to an ancestor that would grow to fit it.
	if !ex.absorbs() && natural.W > result.W {
		result.W = natural.W
	}
	if !ey.absorbs() && natural.H > result.H {
		result.H = natural.H
	}
	// Whatever the mode, an authored Max is the ceiling: the put-back above
	// restores a descendant's floor only up to it.
	if mx := c.Hints.Max.W; mx > 0 && result.W > mx {
		result.W = mx
	}
	if mx := c.Hints.Max.H; mx > 0 && result.H > mx {
		result.H = mx
	}
	return result, alignTop, alignBottom
}

// paintsBackgroundOrBorder reports whether the container paints any
// background or border of its own; a variant-derived Plain container paints
// none, while Outlined and Filled (or any overriding style) do. It is the
// container's own answer to "am I my own alignment box".
func (c *Container) paintsBackgroundOrBorder() bool {
	if c.Style() != nil || c.DerivedStyle() != nil {
		return c.resolveStyle().PaintsBackgroundBorder()
	}
	if !c.FillGradient.IsZero() {
		return true
	}
	_, borderW, _, _ := c.containerAppearance()
	if !c.BorderWidth.IsZero() {
		borderW = c.BorderWidth.Resolve(theme.Active().Tokens)
	}
	if borderW > 0 && c.BorderColor.Or(theme.Active().Tokens.Outline).A != 0 {
		return true
	}
	return c.Fill.Or(c.variantFill(c.resolvedElevation())).A != 0
}

// AlignInsets forwards the row's alignment insets when this container is an
// unpainted wrapper around a HorizontalLayout, adding its padding when the row
// keeps any: the contained fields then line up with a sibling control as if
// the container were not there. A container that paints a background or
// border is its own alignment box and reports 0, 0.
func (c *Container) AlignInsets(width int) (top, bottom int) {
	li, ok := c.LayoutEngine().(core.AlignInsetter)
	if !ok {
		return 0, 0
	}
	if c.paintsBackgroundOrBorder() {
		return 0, 0
	}
	hints := c.Hints
	hints.Min = c.authoredMinNow()
	mode := int(c.OverflowX)<<8 | int(c.OverflowY)
	if ans, ok := c.measured.Remembered(width, hints, mode); ok {
		top, bottom = ans.AlignTop, ans.AlignBottom
	} else if c.lastAlignOK && c.lastAlignW == width {
		top, bottom = c.lastAlignT, c.lastAlignB
	} else {
		pad := c.EffectivePadding()
		innerW := max(0, width-pad.Left-pad.Right)
		if width <= 0 {
			innerW = 0
		}
		top, bottom = li.AlignInsets(c.LayoutInputs(), innerW)
	}
	if top == 0 && bottom == 0 {
		return 0, 0
	}
	pad := c.EffectivePadding()
	return top + pad.Top, bottom + pad.Bottom
}

// applyContentMin republishes Hints.Min as the larger of the caller's own
// minimum and the floor content demands. It re-derives rather than ratchets:
// flooring Hints.Min in place would leave a container that once held tall
// content unable to shrink after the content went away, so the derived part is
// recomputed each pass from the authored base.
//
// Hints is an exported field that callers (and the host) write directly, so
// an external write is detected by Hints.Min having moved since the value this
// method last published, rather than by intercepting a setter.
//
// An axis whose effective mode absorbs its overflow keeps the content floor to
// itself — a scrolling container's whole job is to be smaller than its
// content — and a derived floor never pushes past an authored Max, which
// would defeat a fixed size (SetFixedSize pins Min == Max).
//
// **invariant:** the published Hints.Min never exceeds a positive Hints.Max
// unless the caller authored it so, and it never decides whether an axis is
// fixed: axisFixed reads the authored base, so a max-only container whose
// content floor reaches its cap keeps the same effective mode every pass.
func (c *Container) applyContentMin(content render.Size) {
	ex, ey := c.EffectiveOverflowX(), c.EffectiveOverflowY()
	if c.Hints.Min != c.publishedMin {
		c.authoredMin = c.Hints.Min
	}
	out := c.authoredMin
	if !ex.absorbs() {
		w := content.W
		if mx := c.Hints.Max.W; mx > 0 && w > mx {
			w = mx
		}
		if w > out.W {
			out.W = w
		}
	}
	if !ey.absorbs() {
		h := content.H
		if mx := c.Hints.Max.H; mx > 0 && h > mx {
			h = mx
		}
		if h > out.H {
			out.H = h
		}
	}
	c.Hints.Min = out
	c.publishedMin = out
}

// core.Layout overrides core.BaseWidget.Layout for the same reason: it has to
// arrange children inside the themed padding, not the explicit-style
// padding only. With this in place, dropping a child into a Container
// leaves a visible padding rim where the parent can still be clicked.
func (c *Container) Layout(r render.Rect) {
	// SetBounds marks the repaint, and only when the rect actually moved. The
	// unconditional RepaintSelf() that used to sit here was redundant
	// back when SetBounds always dirtied; kept after that changed, it would have
	// re-rasterised every container on every layout pass — once per frame under a
	// host like ebiten, whose Game.Layout runs per tick.
	c.SetBounds(r)
	c.layoutDataError()
	if c.rows != nil {
		c.rows.unplaced = false
	}
	st := c.resolveStyle()
	inner := render.Rect{
		X: r.X + st.Padding.Left,
		Y: r.Y + st.Padding.Top,
		W: max(0, r.W-st.Padding.Left-st.Padding.Right),
		H: max(0, r.H-st.Padding.Top-st.Padding.Bottom),
	}
	if c.absorbsAny() {
		c.layoutScrolled(inner)
	} else {
		c.arrange(inner)
	}
	// Collapse hidden children so their stale bounds don't linger or leak layout
	// space (mirrors BaseWidget.Layout). VisibleChildren already drops them from
	// the arrange paths above; this parks their bounds at zero.
	core.CollapseHiddenBounds(c.Children(), r)
}

// arrange lays children out within area using the attached layout engine, or a
// stacked-top-left fallback when none is set.
func (c *Container) arrange(area render.Rect) {
	if c.LayoutEngine() != nil {
		c.LayoutEngine().Arrange(c.LayoutInputs(), area)
		return
	}
	y := area.Y
	for _, ch := range core.VisibleChildren(c.Children()) {
		sz := ch.Measure(render.Constraints{MinW: 0, MinH: 0, MaxW: area.W, MaxH: area.H})
		ch.Layout(render.Rect{X: area.X, Y: y, W: sz.W, H: sz.H})
		y += sz.H
	}
}

// measureContent returns the children's natural content extent within the
// viewport. An axis whose explicit mode absorbs is measured unbounded so
// scrollable content can exceed the viewport; a derived Auto (OverflowDefault
// on a fixed axis) is measured bounded at the viewport, so content that can
// fit the box (a wrapping Label) does, and only content whose floor is larger
// than the box overflows it.
func (c *Container) measureContent(vp render.Rect) render.Size {
	unboundedX := c.EffectiveOverflowX().absorbs() && !c.derivedX()
	unboundedY := c.EffectiveOverflowY().absorbs() && !c.derivedY()
	if c.LayoutEngine() != nil {
		con := render.Constraints{MaxW: vp.W, MaxH: vp.H}
		if unboundedX {
			con.MaxW = 0
		}
		if unboundedY {
			con.MaxH = 0
		}
		return c.LayoutEngine().Measure(c.LayoutInputs(), con)
	}
	w, h := 0, 0
	mw := vp.W
	if unboundedX {
		mw = 0
	}
	for _, ch := range core.VisibleChildren(c.Children()) {
		sz := ch.Measure(render.Constraints{MaxW: mw})
		if sz.W > w {
			w = sz.W
		}
		h += sz.H
	}
	return render.Size{W: w, H: h}
}

// layoutScrolled arranges children into a virtual content rect translated by the
// scroll offset, reserving scrollbar gutters and updating the ScrollState.
//
// The gutter is Tokens.ScrollbarGutter(barW): the bar plus a tight gap
// (Space(GapUnitTight)), so the painted bar sits that gap clear of the content
// and content never touches it.
//
// An explicit Auto / Scroll reserves its gutter whether or not the bar shows.
// A derived Auto (OverflowDefault on a fixed axis) fits before it scrolls: the
// content is measured once without the gutter and, when it is taller than the
// viewport, the viewport is narrowed by the vertical gutter and the content
// measured again; then the horizontal axis the same way.
func (c *Container) layoutScrolled(inner render.Rect) {
	ex, ey := c.EffectiveOverflowX(), c.EffectiveOverflowY()
	dx, dy := c.derivedX(), c.derivedY()
	tok := theme.Active().Tokens
	barW := tok.Space(theme.ScrollbarUnits)
	gutter := tok.ScrollbarGutter(barW)
	// Reserve a gutter for interactively-scrollable axes (Auto/Scroll). Hidden
	// clips but shows no bar, so it reserves nothing.
	vp := inner
	gutterY := ey.scrolls() && !dy
	gutterX := ex.scrolls() && !dx
	if gutterY {
		vp.W = max(0, vp.W-gutter)
	}
	if gutterX {
		vp.H = max(0, vp.H-gutter)
	}
	content := c.measureContent(vp)
	for range 2 {
		if dy && !gutterY && content.H > vp.H {
			gutterY = true
			vp.W = max(0, vp.W-gutter)
			content = c.measureContent(vp)
		}
		if dx && !gutterX && content.W > vp.W {
			gutterX = true
			vp.H = max(0, vp.H-gutter)
			content = c.measureContent(vp)
		}
	}
	c.lastContent = content
	// Virtual extent: grow only on absorbed axes that overflow.
	cw, ch := vp.W, vp.H
	if ex.absorbs() && content.W > cw {
		cw = content.W
	}
	if ey.absorbs() && content.H > ch {
		ch = content.H
	}
	showY := ey == OverflowScroll || (ey == OverflowAuto && ch > vp.H)
	showX := ex == OverflowScroll || (ex == OverflowAuto && cw > vp.W)
	c.scroll.SetMetrics(vp, render.Size{W: cw, H: ch}, barW, showX, showY)
	area := render.Rect{X: vp.X - c.scroll.OffsetX, Y: vp.Y - c.scroll.OffsetY, W: cw, H: ch}
	if c.LayoutEngine() != nil {
		c.LayoutEngine().Arrange(c.LayoutInputs(), area)
		return
	}
	// No layout engine: stack children along the scroll axis and FILL the cross
	// axis to the viewport — matching the former ScrollArea, which laid its single
	// content child at the viewport's cross extent so the content stretches across
	// the panel instead of collapsing to its natural width.
	horizontal := ex.absorbs() && !ey.absorbs()
	x, y := area.X, area.Y
	for _, ch := range core.VisibleChildren(c.Children()) {
		sz := ch.Measure(render.Constraints{MaxW: area.W, MaxH: area.H})
		if horizontal {
			ch.Layout(render.Rect{X: x, Y: area.Y, W: sz.W, H: area.H})
			x += sz.W
		} else {
			ch.Layout(render.Rect{X: area.X, Y: y, W: area.W, H: sz.H})
			y += sz.H
		}
	}
}

// Draw paints the container: the elevation shadow straight onto s, the frost
// (when Frost > 0) onto s clipped to its shape, the background and border
// through the cached self layer, then the children
// clipped to the viewport — or to the widget bounds when clipToBounds is set,
// for content that bleeds past the viewport (Card's media band) — then the
// scrollbars, and the resize handle. A style which paints no background and no
// border costs no layer: any held layer is dropped and DrawCachedSelf is
// skipped.
//
// **invariant:** the painted background and border come from resolveStyle
// (the Variant-derived appearance overlaid by the style fields and any
// per-instance style); a style which paints nothing costs no layer.
func (c *Container) Draw(s canvas.Surface) {
	if c.rows != nil && c.waitingData() {
		c.drawDataWaiting(s)
		return
	}
	if c.rows != nil && c.failedData() {
		c.drawDataError(s)
		return
	}
	c.placeRows()
	st := c.resolveStyle()
	w, h := c.Bounds().W, c.Bounds().H
	// Soft role: the corner radius is derived from the container's size rather
	// than the style-table value, so two same-size panels match and a small
	// panel rounds less than a large one.
	shaped := *st
	shaped.BorderRadius = theme.ShapeRadius(c.Shape(), w, h)
	if shaped.Elevation > 0 {
		// Drawn straight to the surface, not the cached self layer: that layer is
		// clipped to the widget bounds and can't hold an outset shadow. Passing the
		// resolved radius keeps the shadow following the rounded corners. Mirrors
		// Button.Draw. Filled derives its raised fill tone from the same elevation.
		render.DrawElevationShadowRounded(s, c.Bounds(), shaped.BorderRadius, shaped.Elevation)
	}
	if c.Frost > 0 {
		// Under the background: the frost is painted onto s first, then the
		// fill/border layer lands on top, so a translucent Fill tints it and an
		// opaque one hides it.
		c.drawFrost(s, shaped.BorderRadius)
	}
	if shaped.PaintsBackgroundBorder() {
		c.DrawCachedSelf(s, func(layer canvas.Surface) {
			render.DrawBackgroundBorder(layer, &shaped, render.Rect{X: 0, Y: 0, W: w, H: h})
		})
	} else {
		c.DropCachedSelf()
	}
	clip := c.Bounds()
	if c.absorbsAny() {
		// Content (e.g. a Tree/List) may have grown between frames; re-run layout
		// so the new extent is reachable and the scrollbar reflects it.
		if c.measureContent(c.scroll.viewport) != c.lastContent {
			c.Layout(c.Bounds())
		}
		if !c.clipToBounds {
			clip = c.scroll.viewport // exclude the gutter so content can't paint under the bar
		}
	}
	core.DrawChildrenClipped(s, clip, c.Children())
	if c.scrollsAny() {
		c.scroll.DrawScrollbars(s)
	}
	if c.Resizable {
		render.DrawRuntimeResizeHandle(s, c.Bounds(), theme.Active().Tokens.Primary)
	}
}

// drawFrost paints the blurred copy of the image the Container sits over,
// clipped to the Container's own rounded shape, onto s. It runs before the
// background is painted, so the Fill tints the frost when translucent. The
// square-clip fast path draws straight to the surface; the rounded path
// rasterises into the retained frostLayer and stamps it clipped to the shape.
func (c *Container) drawFrost(s canvas.Surface, shapeRadius int) {
	radius := theme.Active().Tokens.Space(float64(c.Frost))
	if radius <= 0 {
		return
	}
	src, dr, ok := c.frostTarget()
	if !ok {
		return
	}
	blurred := render.BlurredImage(src, radius)
	cb := c.Bounds()
	clipR := dr.Intersect(image.Rect(cb.X, cb.Y, cb.Right(), cb.Bottom()))
	if clipR.Empty() {
		return
	}
	// The Container's radius lands on a corner of the clip only where the clip
	// reaches that corner of the Container; elsewhere the frost edge is square
	// (the image's displayed rect cuts it).
	cbMin := image.Pt(cb.X, cb.Y)
	cbMax := image.Pt(cb.Right(), cb.Bottom())
	tl, tr, br, bl := 0, 0, 0, 0
	if clipR.Min.Eq(cbMin) {
		tl = shapeRadius
	}
	if image.Pt(clipR.Max.X, clipR.Min.Y).Eq(image.Pt(cbMax.X, cbMin.Y)) {
		tr = shapeRadius
	}
	if clipR.Max.Eq(cbMax) {
		br = shapeRadius
	}
	if image.Pt(clipR.Min.X, clipR.Max.Y).Eq(image.Pt(cbMin.X, cbMax.Y)) {
		bl = shapeRadius
	}
	if tl|tr|br|bl == 0 {
		s.SubSurface(clipR).DrawImageRect(blurred, dr)
		return
	}
	if c.frostLayer == nil || c.frostLayer.Bounds().Dx() != clipR.Dx() || c.frostLayer.Bounds().Dy() != clipR.Dy() {
		c.frostLayer = s.NewLayer(clipR.Dx(), clipR.Dy())
	}
	c.frostLayer.Clear()
	c.frostLayer.DrawImageRect(blurred, dr.Sub(clipR.Min))
	var clip canvas.Path
	clip.RoundedRectCorners(clipR, tl, tr, br, bl)
	s.DrawSurfaceClipped(c.frostLayer, clipR.Min, &clip)
}

// frostTarget finds the image the Container sits over and the rectangle it is
// displayed in, in the same (page) coordinates as the Container's bounds: the
// nearest earlier sibling *Image whose DisplayedRect intersects the
// Container's bounds, else the nearest ancestor whose resolved style has a
// BackgroundImage with a fit other than Tile. ok is false when there is no
// such image or its displayed rect is empty.
//
// Both bounds live in page coordinates — a child of a scrolled ancestor is
// laid out at the viewport minus the scroll offset — so intersecting them
// needs no separate scroll compensation.
func (c *Container) frostTarget() (image.Image, image.Rectangle, bool) {
	cb := c.Bounds()
	if cb.W <= 0 || cb.H <= 0 {
		return nil, image.Rectangle{}, false
	}
	cbImg := image.Rect(cb.X, cb.Y, cb.Right(), cb.Bottom())
	// Nearest earlier sibling Image (earlier = painted below).
	if p := c.Parent(); p != nil {
		kids := p.Children()
		for i, k := range kids {
			// sameWidget, not pointer equality: an outer widget that embeds
			// this Container (a Card) registers itself as the child, so the
			// parent's children hold the outer value, not this one.
			if !sameWidget(k, core.Widget(c)) {
				continue
			}
			for j := i - 1; j >= 0; j-- {
				img, ok := kids[j].(*Image)
				if !ok || !kids[j].Base().IsVisible() {
					continue
				}
				d := img.DisplayedRect()
				dr := image.Rect(d.X, d.Y, d.Right(), d.Bottom())
				if !dr.Empty() && dr.Overlaps(cbImg) {
					return img.Source, dr, true
				}
			}
			break
		}
	}
	// Nearest ancestor with a non-Tile BackgroundImage. The ancestor paints it
	// in widget-local coordinates (bounds inset by the border width, then
	// fitted), stamped at the ancestor's bounds; FittedImageRect reproduces the
	// fit and the translation back to page coordinates.
	for a := c.Parent(); a != nil; a = a.Parent() {
		var st *render.Style
		if ac, ok := a.(*Container); ok {
			st = ac.resolveStyle()
		} else {
			st = a.Style()
		}
		if st == nil || st.BackgroundImage == nil || st.BackgroundImageFit == render.BackgroundTile {
			continue
		}
		img := st.BackgroundImage
		ab := a.Bounds()
		bw := st.BorderWidth
		inner := image.Rect(bw, bw, ab.W-bw, ab.H-bw)
		if inner.Dx() <= 0 || inner.Dy() <= 0 {
			continue
		}
		fit := render.FittedImageRect(img, image.Rect(0, 0, inner.Dx(), inner.Dy()), st.BackgroundImageFit)
		dr := fit.Add(image.Pt(ab.X+inner.Min.X, ab.Y+inner.Min.Y))
		if dr.Empty() {
			continue
		}
		return img, dr, true
	}
	return nil, image.Rectangle{}, false
}

// SetContent makes w the container's only child. It is how a host places a
// widget it knows only at runtime into a Container declared in Build: the
// Container keeps its place, its style and its id in the document, and the
// host swaps what it holds. Rows go through SetSource instead, and a choice
// among widgets known when Build runs is declared there, the default visible
// and the rest hidden, with code toggling visibility.
//
// **invariant:** after SetContent(w) with a non-nil w, w is the container's
// only child. Every earlier child is removed through RemoveChild, so each is
// unmounted and unparented exactly as RemoveChild does it.
// **invariant:** SetContent(nil) leaves the container with no children.
// **invariant:** SetContent(w) when w is already the only child changes
// nothing: no remove, no unmount, no repaint. SetContent(nil) on an empty
// container likewise changes nothing.
// **invariant:** w is added through AddChild, so its parent link, history and
// the repaint that requests layout are the ones AddChild gives. A type that
// routes its children elsewhere (Card's body) routes SetContent there too.
// **invariant:** SetContent ends source mode: a SetSource binding is torn
// down and a SetTrailing pin is cleared, since the container now holds
// exactly w.
func (c *Container) SetContent(w core.Widget) {
	kids := c.Base().Children()
	if c.rows == nil {
		if w == nil && len(kids) == 0 {
			return
		}
		if w != nil && len(kids) == 1 && kids[0] == w {
			return
		}
	}
	if c.rows != nil {
		c.rows.teardown()
		c.rows = nil
	}
	c.trailing = nil
	c.removeAllChildren()
	if w != nil {
		c.AddChild(w)
	}
}
