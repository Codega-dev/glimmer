package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Expand/collapse indicator icon names — Material Symbols.
const (
	accordionChevronExpandedIcon  = "expand_more"
	accordionChevronCollapsedIcon = "chevron_right"
	accordionChevronIconSizeMult  = 6
)

// MUI Accordion sizing tokens.
const (
	accordionHeaderHeightMult = 12
	accordionHPadMult         = theme.InsetUnitLg
	accordionChevronWMult     = 6
)

// AccordionIconPosition selects whether the optional header icon is
// drawn on the leading edge (before the title) or the trailing edge
// (after the title, before the chevron). Mirrors MUI Accordion's
// approach of pairing a Summary with an `<Avatar>` or `<Icon>` on
// either side of the label text.
type AccordionIconPosition int

const (
	AccordionIconStart AccordionIconPosition = iota
	AccordionIconEnd
)

// AccordionVariant selects the section's outer chrome: soft rounded corners
// (the default), flush square edges for stacking sections with a shared
// border collapse (MUI's `square` prop), or no chrome at all (Bare).
type AccordionVariant int

const (
	// AccordionRounded is the default soft-cornered section.
	AccordionRounded AccordionVariant = iota
	// AccordionSquare removes the border radius so the section sits flush
	// with adjacent elements.
	AccordionSquare
	// AccordionBare is a disclosure with no chrome: no outline, no fill, no
	// header/body divider. The header has no padding and is exactly one line
	// of its text tall; its text is the body-text size (the header Label's
	// typography is Inherit, not Title) in the muted OnSurfaceVariant tone,
	// and the chevron is sized to that line and sits just after the title
	// rather than at the far edge. The default body is flush: no surface and
	// no inset but Space(1) above it, separating it from the header. This is
	// the look chat products give reasoning ("Thinking") and other inline
	// show-more sections.
	AccordionBare
)

// Accordion is a header + body group: clicking the header (which carries
// a chevron) toggles whether the body widget is visible. Useful for
// property panel sections, side panels, and disclosure-style UIs. The body is
// any core.Widget — typically a Container holding the section's content.
//
// **invariant:** Body() never returns nil — NewAccordion seeds an empty
// vertical-layout Container so the section is always a valid drop target
// (the host can drag children onto a fresh accordion without the
// caller wiring SetBody first). Replace via SetBody for custom bodies.
type Accordion struct {
	*core.BaseWidget
	// Title is the header text. Exported because it is a catalog field
	// edited in place; the runtime header Label is kept in sync from Draw via
	// applyHeaderText.
	Title string

	// IconName is an optional Material icon rendered in the header next
	// to the title. Empty for "no icon". Pulled from theme.Active().Icons
	// at draw time; missing-icon errors fall back to a no-op.
	IconName string

	// IconPosition controls which side of the title the icon sits on.
	// Defaults to AccordionIconStart (leading edge — MUI's typical
	// Summary-with-Avatar layout).
	IconPosition AccordionIconPosition

	// Expanded controls whether the body is shown. Exported so the
	// property panel can toggle it; SetExpanded is the preferred setter
	// (fires the Toggled publisher), but a direct write also works.
	Expanded bool

	// Compact shrinks the header band to chip scale (a Space multiple,
	// not the 48px section default) for rows that behave like chips with
	// bodies — chat tool rows. Set before layout; SetCompact re-pads the
	// header when flipped later. Not catalog-exposed: density is a
	// caller-owned presentation choice, like the chat rows that use it.
	Compact bool

	// Variant selects the outer chrome (rounded corners or flush square
	// edges). Zero value AccordionRounded.
	variant AccordionVariant

	// DisableGutters, when true, suppresses the expansion margin that MUI
	// adds above/below an expanded accordion to lift it away from siblings.
	// Glimmer does not implement the expansion margin yet, so this field is
	// stored and catalog-exposed for forward compatibility.
	DisableGutters bool

	// Style fields. Each overlays the colour/dimension Draw would otherwise
	// derive from the active theme: a zero value means "follow the theme";
	// a set value pins that slot to a theme token or a literal. This is the
	// accordion's realisation of the framework's unified "every
	// colour/dimension a widget paints is a token-defaulted, overridable
	// field" model (see Container) — the surface the host's Style
	// section and the Rounded/Square variants' InspectorFields expose.
	Fill        theme.ColorValue // header + outer fill (derives SurfaceDim)
	TextColor   theme.ColorValue // header title tone (derives the title scale colour, else OnSurface)
	BorderColor theme.ColorValue // outer ring + header/body divider (derives OutlineVariant)
	BorderWidth theme.DimValue   // outer ring width in px (derives 1)

	header *Label
	body   core.Widget
	// autoBody is the default body NewAccordion seeds, nil once SetBody
	// replaces it. The variant styles it (Bare is flush, the framed variants
	// inset it); a caller's own body keeps the caller's styling.
	autoBody *Container
	// autoBodyVariant is the Container variant autoBody was built with, which
	// the framed variants restore after Bare switched it to Plain.
	autoBodyVariant theme.ContainerVariant
	headerHot       bool
	toggled         core.Publisher[bool]

	// headerActions is the optional caller-owned action slot in the header,
	// trailing the title and leading the chevron. Nil until the first
	// Set/Add call so accordions without actions behave exactly as before.
	// The group is hidden whenever it holds no buttons.
	headerActions *ButtonGroup

	// revealed tracks the expand/collapse animation: 0 = fully collapsed,
	// 1 = fully expanded. Update() advances it toward target each frame
	// over MotionDurationShort. The body is laid out at full natural size
	// whenever revealed > 0; Draw clips the visible portion to
	// bodyHeight * revealed so the section animates open / closed without
	// requiring a parent re-layout per frame.
	revealed float64
}

// SubscribeToggled registers fn to be called when the section expands or collapses.
// The argument is true when expanded. Returns a handle that unsubscribes fn when called.
func (c *Accordion) SubscribeToggled(fn func(bool)) func() {
	return c.toggled.Subscribe(fn)
}

// Variant reports the outer chrome (Rounded / Square).
func (c *Accordion) Variant() AccordionVariant { return c.variant }

// SetVariant switches the outer chrome. Bare also changes the header: its
// text drops from the Title style to the inherited body-text size, and the
// framed variants restore Title when leaving Bare; a caller that wants
// another header style sets Header().Typography after SetVariant. The
// default body is restyled to match (styleAutoBody).
func (c *Accordion) SetVariant(v AccordionVariant) {
	if c.variant == v {
		return
	}
	wasBare := c.variant == AccordionBare
	c.variant = v
	if v == AccordionBare {
		c.header.Typography = theme.UITextStyleInherit
	} else if wasBare && c.header.Typography == theme.UITextStyleInherit {
		c.header.Typography = theme.UITextStyleTitle
	}
	c.styleAutoBody()
	c.padHeader()
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// The eff* accessors report each style slot's EFFECTIVE authored value — the
// override when set, else the theme-derived value recovered as a token-bound
// ColorValue / literal DimValue. They back the catalog Get closures so the
// Variants editor / property panel always show a concrete value (never a blank)
// even while the field is unset; editing one writes an override. Mirrors
// Container's eff* accessors.
func (c *Accordion) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	if c.variant == AccordionBare {
		return theme.ColorValueForColor(color.RGBA{})
	}
	return theme.ColorValueForColor(theme.Active().Tokens.SurfaceDim)
}

func (c *Accordion) effText() theme.ColorValue {
	if !c.TextColor.IsZero() {
		return c.TextColor
	}
	if c.variant == AccordionBare {
		return theme.ColorValueForColor(theme.Active().Tokens.OnSurfaceVariant)
	}
	if tc := theme.Active().Tokens.UITextStyles[theme.UITextStyleTitle].Color; tc.A > 0 {
		return theme.ColorValueForColor(tc)
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OnSurface)
}

func (c *Accordion) effBorderColor() theme.ColorValue {
	if !c.BorderColor.IsZero() {
		return c.BorderColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OutlineVariant)
}

func (c *Accordion) effBorderWidth() theme.DimValue {
	if !c.BorderWidth.IsZero() {
		return c.BorderWidth
	}
	return theme.DimValue{Literal: 1} // conformance:ignore custom-spacing -- hairline border width is fixed at 1px by design
}

// headerHeight is the header band: the 48px section default, the compact
// chip-scale band when Compact is set, or (Bare) one line of the header's
// text.
func (c *Accordion) headerHeight() int {
	if c.variant == AccordionBare {
		return c.headerLineHeight()
	}
	if c.Compact {
		if h := theme.Active().Tokens.Space(8); h > 0 {
			return h
		}
		return 32 // conformance:ignore custom-spacing -- fixed 32px fallback keeps the compact band when the theme grid is zero
	}
	return accordionHeaderHeight()
}

// SetCompact flips the compact header density, re-padding the header and
// re-laying out at the current bounds so the new band takes effect at once.
func (c *Accordion) SetCompact(compact bool) {
	if c.Compact == compact {
		return
	}
	c.Compact = compact
	c.padHeader()
	if b := c.Bounds(); b.W > 0 && b.H > 0 {
		c.Layout(b)
	}
	c.Repaint()
}

// padHeader centres the title text in the current header band, deriving
// the centring from the header's own typography — label-scaled headers
// (chat tool/thinking rows) centre on the label line height, not the
// section-title one, so the text never rides high with extra space below.
func (c *Accordion) padHeader() {
	if c.variant == AccordionBare {
		// No padding: the text starts at the section's edge and the band is
		// the text line. The right inset reserves the chevron beside the
		// title, so a truncating title never runs under it.
		c.header.SetStyle(&render.Style{Padding: render.Box{Right: accordionBareChevronGap() + c.headerLineHeight()}})
		return
	}
	scale := c.header.Typography
	if scale == theme.UITextStyleInherit {
		scale = theme.UITextStyleTitle
	}
	titleH, _ := theme.UITextMetrics(scale)
	vpad := (c.headerHeight() - titleH) / 2
	if vpad < 0 {
		vpad = 0
	}
	c.header.SetStyle(&render.Style{
		Padding: render.Box{
			Left:   accordionHPad(),
			Right:  accordionHPad() + accordionChevronW(),
			Top:    vpad,
			Bottom: vpad,
		},
	})
}

// headerLineHeight is one line of the header's text in its own typography
// (Inherit is the default UI face), the line the Bare header is exactly as
// tall as.
func (c *Accordion) headerLineHeight() int {
	if c.header.Typography != theme.UITextStyleInherit {
		h, _ := theme.UITextMetrics(c.header.Typography)
		return h
	}
	return render.UITextHeight
}

// styleAutoBody styles the seeded default body for the current variant.
// Bare's body is a Plain Container: no surface, no inset, the separation
// from the header line being the accordion's own bodyGap. The framed
// variants keep the constructor's Container with transparent chrome (they
// paint their own outer frame and header/body divider, so a default
// Container's tonal fill + outline + rounded corners would double-stamp, and
// rounded top corners looked disconnected from the flush rectangular header
// above them) and inset the content: accordionHPad left and right, Space(2)
// above and below.
func (c *Accordion) styleAutoBody() {
	if c.autoBody == nil {
		return
	}
	if c.variant == AccordionBare {
		c.autoBody.SetVariant(theme.ContainerPlain)
		c.autoBody.SetStyle(nil)
		return
	}
	c.autoBody.SetVariant(c.autoBodyVariant)
	tk := theme.Active().Tokens
	transparent := color.RGBA{}
	c.autoBody.SetStyle(&render.Style{
		BackgroundColor: &transparent,
		BorderColor:     &transparent,
		BorderWidth:     0,
		BorderRadius:    0,
		Padding:         render.Box{Left: accordionHPad(), Right: accordionHPad(), Top: tk.Space(theme.InsetUnitSm), Bottom: tk.Space(theme.InsetUnitSm)},
	})
}

// NewAccordion builds a section initially expanded with the given title.
// A default empty vertical-layout Container body is seeded so the section
// is always a valid drop target — callers that want a custom body should
// call SetBody to replace it.
func NewAccordion(id, title string) *Accordion {
	c := &Accordion{
		BaseWidget: core.NewBaseWidget(id),
		Title:      title,
		Expanded:   true,
		revealed:   1, // start fully expanded
	}
	c.SetStretch(1, 0)

	c.header = NewLabel(id+"_hdr", title)
	// The header reads as a UI title (Material 3 titleMedium: larger, semibold) rather
	// than body text, so a section heading stands out from its content.
	c.header.Typography = theme.UITextStyleTitle
	c.header.SetStretch(1, 0)
	c.padHeader()
	c.header.SetParent(c)
	c.header.OnMouseDown = func(ev *core.MouseEvent) {
		if ev.Button == core.MouseButtonLeft {
			c.Toggle()
			// Don't mark ev.Handled — design-time wrappers (the host's
			// CanvasNode) need the click to bubble so they can select
			// the Accordion. In production there's no listening ancestor
			// so bubbling is harmless.
		}
	}
	c.header.OnHover = func(ev *core.HoverEvent) {
		c.headerHot = ev.Entered
		c.header.Repaint()
		c.Repaint()
	}

	// Seed an empty body so the section is always a valid drop target;
	// AddChild used to lazy-create this on first child, but the host's
	// canvas needs Body() to be non-nil to compute drop rectangles for
	// the very first child the user drags in. styleAutoBody gives it the
	// variant's transparent chrome and inset.
	def := NewContainer(id + "_body_auto")
	def.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	c.SetBody(def)
	c.autoBody = def
	c.autoBodyVariant = def.Variant()
	c.styleAutoBody()

	return c
}

// applyHeaderIcon syncs Accordion.IconName / IconPosition onto the
// underlying header Label so it picks up Label's existing icon
// resolution and rendering. Called from Draw so property panel edits to
// either field land on the next frame without an explicit setter call.
func (c *Accordion) applyHeaderIcon() {
	if c.header == nil {
		return
	}
	if c.IconName == "" {
		c.header.IconName = ""
		c.header.EndIconName = ""
		c.header.IconTint = false
		return
	}
	c.header.IconTint = true
	if c.IconPosition == AccordionIconEnd {
		c.header.IconName = ""
		c.header.EndIconName = c.IconName
	} else {
		c.header.IconName = c.IconName
		c.header.EndIconName = ""
	}
}

// SetBody installs w as the accordion's body. Replaces any previous
// body, which is detached from the parent chain.
func (c *Accordion) SetBody(w core.Widget) {
	if c.body != nil {
		c.body.SetParent(nil)
	}
	c.body = w
	c.autoBody = nil
	if w != nil {
		w.SetParent(c)
	}
	c.Repaint()
}

// AddChild forwards children to the body container. NewAccordion seeds
// a default vertical-layout Container body, but a caller may have
// replaced it with nil via SetBody — in that case auto-create a fresh
// default so host drops still land somewhere.
func (c *Accordion) AddChild(w core.Widget) {
	c.ensureBody()
	c.body.AddChild(w)
}

// ensureBody seeds a default vertical-layout Container body if none is set, so
// AddChild and SetLayout always have a content host to route to.
func (c *Accordion) ensureBody() {
	if c.body == nil {
		def := NewContainer(c.ID() + "_body_auto")
		def.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
		c.SetBody(def)
	}
}

// SetLayout routes the layout engine to the body container, so a SetLayout call
// in a .glimmer.go — and the host's layout editor — arranges the section's
// content. The header and reveal animation stay the accordion's own job. This
// mirrors Dialog's body-host routing and is what lets the Accordion opt in to
// the host layout editor (via the host's hostsLayout hook).
func (c *Accordion) SetLayout(l core.Layout) {
	c.ensureBody()
	if b, ok := c.body.(interface{ SetLayout(core.Layout) }); ok {
		b.SetLayout(l)
	}
}

// SetLayoutCrossAlign routes the body container's cross-axis alignment, paired
// with SetLayout so the Accordion satisfies the host's layout-host contract.
func (c *Accordion) SetLayoutCrossAlign(a core.Align) {
	c.ensureBody()
	if b, ok := c.body.(interface{ SetLayoutCrossAlign(core.Align) }); ok {
		b.SetLayoutCrossAlign(a)
	}
}

// InsertChild places w at index among the body's children, routed to the body
// host exactly like AddChild. Without this override the promoted
// BaseWidget.InsertChild would file the child under the accordion itself, which
// Children() never returns and Layout never arranges — the child would simply
// disappear. A body that can't take an indexed insert gets an append.
func (c *Accordion) InsertChild(w core.Widget, index int) {
	c.ensureBody()
	if ins, ok := c.body.(interface {
		InsertChild(core.Widget, int)
	}); ok {
		ins.InsertChild(w, index)
		return
	}
	c.body.AddChild(w)
}

// HonorsChildIndex reports true: the body is an ordinary ordered child list.
// Satisfies [core.ChildHost].
func (c *Accordion) HonorsChildIndex() bool { return true }

// RemoveChild detaches w from the body when present.
func (c *Accordion) RemoveChild(w core.Widget) {
	if c.body != nil {
		c.body.RemoveChild(w)
	}
}

// Body returns the currently installed body widget (may be nil).
func (c *Accordion) Body() core.Widget { return c.body }

// Header returns the clickable header label. Exposed so callers can style
// it (e.g. give it a different background) without a special-case API.
func (c *Accordion) Header() *Label { return c.header }

// SetTitle updates the Title field and forces the underlying header
// Label to re-paint. Equivalent to writing `c.Title = t` followed by a
// repaint.
func (c *Accordion) SetTitle(t string) {
	c.Title = t
	if c.header != nil {
		c.header.Text = t
		c.header.Repaint()
	}
}

// SetExpanded sets the expansion state directly. Fires SubscribeToggled
// callbacks when the state actually changes.
func (c *Accordion) SetExpanded(v bool) {
	if c.Expanded == v {
		return
	}
	c.Expanded = v
	c.toggled.Publish(v)
	c.Repaint()
}

// Toggle flips the expansion state.
func (c *Accordion) Toggle() { c.SetExpanded(!c.Expanded) }

// HeaderAction is one caller-specified header button: what it says and what
// it shows. It mirrors ReviewPanel's ReviewAction — the label names the
// action, Icon is an optional Material icon applied via SetStartIcon
// ("" for text only), Variant overrides the group's default when non-zero.
// Presses are observed on the returned *Button (SubscribeClicked) — action
// presses never expand or collapse the section.
type HeaderAction struct {
	ID      string
	Label   string
	Icon    string
	Variant theme.ButtonVariant
}

// ensureHeaderActions lazily builds the header slot: small text buttons with
// breathing room (independent rounding, not the connected segmented look —
// header actions are independent commands, not a selection). Callers keep
// full control through the per-action Variant override.
func (c *Accordion) ensureHeaderActions() *ButtonGroup {
	if c.headerActions == nil {
		g := NewButtonGroup(c.ID()+"_actions", theme.ButtonText)
		g.SetSize(theme.ButtonSizeSmall)
		g.Gap = theme.Active().Tokens.Space(theme.GapUnitTight)
		g.SetParent(c)
		g.Base().SetVisible(false)
		c.headerActions = g
	}
	return c.headerActions
}

// AddHeaderAction appends one button to the header slot without clearing the
// others. If a button with the same ID already exists it is returned as-is —
// re-adding must not stack a second subscription. Presses are consumed by
// the button (observe with SubscribeClicked on the return): the section
// never toggles.
func (c *Accordion) AddHeaderAction(a HeaderAction) *Button {
	g := c.ensureHeaderActions()
	if existing, ok := core.FindByID(c, a.ID).(*Button); ok {
		return existing
	}
	btn := c.addHeaderActionLocked(a)
	g.Base().SetVisible(true)
	c.Repaint()
	return btn
}

// addHeaderActionLocked creates one header action button. Caller owns
// clearing and visibility.
func (c *Accordion) addHeaderActionLocked(a HeaderAction) *Button {
	g := c.headerActions
	btn := g.AddActionButton(a.ID, a.Label, nil)
	if a.Icon != "" {
		btn.SetStartIcon(a.Icon)
	}
	if a.Variant != theme.ButtonVariant(0) {
		btn.SetVariant(a.Variant)
	}
	return btn
}

// HeaderActions exposes the slot itself for layout assertions. Nil until the
// first Add call.
func (c *Accordion) HeaderActions() *ButtonGroup { return c.headerActions }

// AccordionGroup composes multiple Accordions and (when Exclusive is true)
// keeps at most one expanded at a time. Adding sections via AddSection
// wires up the toggled-listener so opening one collapses any other open
// section in the group. Mirrors MUI's expansion-controlled-accordion
// pattern; equivalent to nesting AccordionSummary/AccordionDetails under
// a parent that owns the active-panel state.
//
// **invariant:** when Exclusive is true, at most one section in Sections
// has Expanded()==true; switching that on for one section auto-collapses
// any other section that was open.
type AccordionGroup struct {
	*core.BaseWidget
	// Sections is the ordered list of accordions in the group. Use
	// AddSection to append; direct slice mutation skips the wiring.
	Sections []*Accordion
	// Exclusive enforces single-open mode (the MUI default for
	// expansion-controlled groups). When false the group is just a
	// vertical stack of independent accordions — equivalent to a vertical
	// layout, but keeps the "this is a panel set" semantic.
	Exclusive bool
	// Spacing is the vertical gap between sections in pixels. Material 3 prefers
	// flush stacking (0); set this when sections need breathing room.
	Spacing int

	subs []func()
}

// NewAccordionGroup builds an empty single-open group.
func NewAccordionGroup(id string) *AccordionGroup {
	g := &AccordionGroup{
		BaseWidget: core.NewBaseWidget(id),
		Exclusive:  true,
	}
	g.SetStretch(1, 0)
	return g
}

// AddSection appends a section. When Exclusive, opening this section will
// collapse any other section that was already open. The toggled-listener
// is stored so that future SetExclusive(false) calls can detach it.
func (g *AccordionGroup) AddSection(a *Accordion) {
	if a == nil {
		return
	}
	a.SetParent(g)
	idx := len(g.Sections)
	g.Sections = append(g.Sections, a)
	unsub := a.SubscribeToggled(func(expanded bool) {
		if !expanded || !g.Exclusive {
			return
		}
		for i, sib := range g.Sections {
			if i == idx || sib == nil {
				continue
			}
			if sib.Expanded {
				sib.SetExpanded(false)
			}
		}
	})
	g.subs = append(g.subs, unsub)
}

// SetExclusive switches the single-open enforcement on or off. When
// turning it on while multiple sections are already expanded, the first
// expanded section wins; the rest are collapsed.
func (g *AccordionGroup) SetExclusive(v bool) {
	if g.Exclusive == v {
		return
	}
	g.Exclusive = v
	if !v {
		return
	}
	seenExpanded := false
	for _, s := range g.Sections {
		if !s.Expanded {
			continue
		}
		if seenExpanded {
			s.SetExpanded(false)
		} else {
			seenExpanded = true
		}
	}
}

// Children exposes each section so layout / hit-test walks reach them.
func (g *AccordionGroup) Children() []core.Widget {
	out := make([]core.Widget, 0, len(g.Sections))
	for _, s := range g.Sections {
		if s != nil {
			out = append(out, s)
		}
	}
	return out
}

func (g *AccordionGroup) Measure(c render.Constraints) render.Size {
	w, h := 0, 0
	for i, s := range g.Sections {
		sz := s.Measure(c)
		if sz.W > w {
			w = sz.W
		}
		h += sz.H
		if i > 0 {
			h += g.Spacing
		}
	}
	return g.ClampToHints(render.Size{W: w, H: h}, c)
}

func (g *AccordionGroup) Layout(r render.Rect) {
	g.SetBounds(r)
	y := r.Y
	for i, s := range g.Sections {
		sz := s.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		s.Layout(render.Rect{X: r.X, Y: y, W: r.W, H: sz.H})
		y += sz.H
		if i+1 < len(g.Sections) {
			y += g.Spacing
		}
	}
}

func (g *AccordionGroup) Update() {
	for _, s := range g.Sections {
		s.Update()
	}
}

func (g *AccordionGroup) Draw(surf canvas.Surface) {
	for _, s := range g.Sections {
		s.Draw(surf)
	}
}

// Update advances the expand/collapse animation toward the current target
// (1 when expanded, 0 when collapsed) over MotionDurationShort frames.
func (c *Accordion) Update() {
	target := 0.0
	if c.Expanded {
		target = 1.0
	}
	if c.revealed == target {
		return
	}
	dur := theme.Active().Tokens.MotionDurationShort
	if dur <= 0 {
		dur = 6
	}
	step := 1.0 / float64(dur)
	if c.revealed < target {
		c.revealed += step
		if c.revealed >= target {
			c.revealed = target
		}
	} else {
		c.revealed -= step
		if c.revealed <= target {
			c.revealed = target
		}
	}
	c.Repaint()
}

// Children exposes the header always, the action slot whenever it holds
// buttons, and the body whenever the body still has any visible footprint
// (revealed > 0) so the body keeps participating in hit-testing and
// per-frame updates while the collapse animation runs out. The slot's
// buttons carry their own bounds, disjoint from the header label, so action
// clicks hit the buttons and never reach the label's toggle handler.
func (c *Accordion) Children() []core.Widget {
	out := []core.Widget{c.header}
	if c.headerActions != nil && c.headerActions.Base().IsVisible() {
		out = append(out, c.headerActions)
	}
	if c.body != nil && (c.Expanded || c.revealed > 0) {
		out = append(out, c.body)
	}
	return out
}

// AllChildren returns the header plus the action slot and body regardless
// of expanded state. core.FindByID walks this so an ID-based lookup
// resolves widgets inside collapsed sections (tests, hot-reload, command
// targeting all rely on this), mirroring StackedWidget's hidden-page
// semantics.
func (c *Accordion) AllChildren() []core.Widget {
	out := []core.Widget{c.header}
	if c.headerActions != nil {
		out = append(out, c.headerActions)
	}
	if c.body != nil {
		out = append(out, c.body)
	}
	return out
}

func (c *Accordion) Measure(con render.Constraints) render.Size {
	natural := render.Size{W: 0, H: c.headerHeight()}
	hSz := c.header.Measure(con)
	if hSz.W > natural.W {
		natural.W = hSz.W
	}
	// The slot sits beside the title, so its width adds to the header's —
	// the title truncates before the two can overlap (see Layout).
	if c.headerActions != nil && c.headerActions.Base().IsVisible() {
		aSz := c.headerActions.Measure(con)
		natural.W += aSz.W
		if h := c.headerHeight(); h > natural.H {
			natural.H = h
		}
	}
	if c.Expanded && c.body != nil {
		bSz := c.body.Measure(con)
		if bSz.W > natural.W {
			natural.W = bSz.W
		}
		natural.H += c.bodyGap() + bSz.H
	}
	return c.ClampToHints(natural, con)
}

func (c *Accordion) Layout(r render.Rect) {
	// No blanket repaint: SetBounds dirties on geometry change, the
	// expand/collapse animation repaints from Update, Toggle repaints via
	// SetExpanded, and children dirty themselves. An unconditional repaint
	// here re-rasterised every accordion at the frame rate.
	c.SetBounds(r)
	headerH := c.headerHeight()
	if headerH > r.H {
		headerH = r.H
	}
	// Carve the slot out of the header band trailing edge: right-aligned
	// against the chevron zone, vertically centred. The header label keeps
	// the remainder, and its own right padding (which reserves the chevron)
	// then ends its text exactly at the slot's leading edge.
	actionsW := 0
	if c.headerActions != nil && c.headerActions.Base().IsVisible() {
		aSz := c.headerActions.Measure(render.Constraints{MaxW: r.W, MaxH: headerH})
		actionsW = min(aSz.W, max(0, r.W-accordionHPad()*2-accordionChevronW()))
		actionsH := min(aSz.H, headerH)
		if actionsW > 0 && actionsH > 0 {
			c.headerActions.Layout(render.Rect{
				X: r.X + r.W - accordionHPad() - accordionChevronW() - actionsW,
				Y: r.Y + (headerH-actionsH)/2,
				W: actionsW,
				H: actionsH,
			})
		}
	}
	c.header.Layout(render.Rect{X: r.X, Y: r.Y, W: max(0, r.W-actionsW), H: headerH})
	// Lay out the body at its full allocated height whenever it is at all
	// visible (expanded, or mid-collapse with revealed > 0). Draw applies
	// the per-frame clip to the visible fraction.
	if c.body != nil && (c.Expanded || c.revealed > 0) {
		c.body.Layout(render.Rect{
			X: r.X,
			Y: r.Y + headerH + c.bodyGap(),
			W: r.W,
			H: max(0, r.H-headerH-c.bodyGap()),
		})
	} else if c.body != nil {
		// Not laid out (collapsed with the animation drained): drop any
		// stale bounds so raw-bounds walks (canvas drop resolution) never
		// resolve the hidden body. Children() already hides it from the
		// dispatcher; this makes the widget honest for everyone else too.
		c.body.Base().SetBounds(render.Rect{})
	}
}

func (c *Accordion) Draw(s canvas.Surface) {
	r := c.Bounds()
	tok := theme.Active().Tokens
	headerH := c.headerHeight()
	if headerH > r.H {
		headerH = r.H
	}

	// Header surface — fill the row with the Fill slot (which derives
	// SurfaceDim) so the body's background doesn't bleed up
	// underneath the header, and apply an OnSurface state
	// layer on hover (MUI accordion summary hover tint).
	if c.variant == AccordionBare {
		c.drawBare(s, headerH)
		return
	}
	if fillC := c.Fill.Or(tok.SurfaceDim); fillC.A > 0 {
		s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+headerH), fillC)
	}
	if c.headerHot {
		hot := render.HoverColor(tok.SurfaceDim)
		s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+headerH), hot)
	}

	// Route the optional header icon onto the underlying Label slots so
	// it picks up Label's existing icon-resolution path (theme.Active().Icons,
	// IconTint, layout offsets). Sync each Draw so property panel edits to
	// IconName / IconPosition take effect on the next frame.
	c.applyHeaderIcon()
	// The header title follows the TextColor slot; zero keeps the Label's
	// own theme derivation, so an unstyled accordion paints exactly as before.
	if c.header != nil {
		c.header.TextColor = c.TextColor
	}

	c.header.Draw(s)

	// Header slot between the title and the chevron. Drawn after the label
	// so its buttons paint above the header surface.
	if c.headerActions != nil && c.headerActions.Base().IsVisible() {
		c.headerActions.Draw(s)
	}

	// Right-edge chevron, vertically centred in the header.
	iconName := accordionChevronExpandedIcon
	if !c.Expanded {
		iconName = accordionChevronCollapsedIcon
	}
	img := theme.Active().ResolveIcon(iconName, accordionChevronIconSize())
	icx := r.Right() - accordionHPad() - accordionChevronIconSize()/2
	icy := r.Y + headerH/2
	render.DrawIcon(s, img, icx, icy, tok.OnSurfaceVariant)

	if c.body != nil && c.revealed > 0 {
		// Header/body divider — fades with the animation so it doesn't
		// double-stamp during a collapse. Tinted by the BorderColor slot
		// (which derives OutlineVariant).
		if divC := c.BorderColor.Or(tok.OutlineVariant); divC.A > 0 && c.revealed >= 0.5 {
			s.FillRect(image.Rect(r.X, r.Y+headerH-1, r.X+r.W, r.Y+headerH), divC) // conformance:ignore custom-spacing -- hairline divider offset is fixed at 1px by design
		}
		// Clip the body's draw region to revealed * available height so
		// the section animates open / closed instead of popping. Body is
		// already laid out at full height in Layout, so it will simply
		// draw clipped from the top.
		bodyH := r.H - headerH
		visibleH := int(float64(bodyH) * c.revealed)
		if visibleH > 0 {
			clip := image.Rect(r.X, r.Y+headerH, r.X+r.W, r.Y+headerH+visibleH)
			sub := s.SubSurface(clip)
			c.body.Draw(sub)
		}
	}

	// Outer border drawn last so body content never paints over it. Tinted
	// by the BorderColor slot (which derives OutlineVariant) and weighed by
	// the BorderWidth slot (which derives 1).
	borderC := c.BorderColor.Or(tok.OutlineVariant)
	borderW := 1 // conformance:ignore custom-spacing -- hairline border default is fixed at 1px by design
	if !c.BorderWidth.IsZero() {
		borderW = c.BorderWidth.Resolve(tok)
	}
	if borderC.A > 0 && borderW > 0 {
		if c.variant == AccordionSquare {
			s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+borderW), borderC)
			s.FillRect(image.Rect(r.X, r.Bottom()-borderW, r.X+r.W, r.Bottom()), borderC)
			s.FillRect(image.Rect(r.X, r.Y, r.X+borderW, r.Y+r.H), borderC)
			s.FillRect(image.Rect(r.Right()-borderW, r.Y, r.Right(), r.Y+r.H), borderC)
		} else {
			render.DrawRoundedOutline(s, r, theme.ShapeRadius(c.Shape(), r.W, r.H), borderW, borderC)
		}
	}
}

// drawBare paints the Bare variant: no band, divider or outline; the Fill
// slot, when set, still fills the header line. The title takes the muted
// derived tone (the TextColor slot wins), brightening to OnSurface while
// hovered; the chevron, one text line square, follows the title text after
// accordionBareChevronGap.
func (c *Accordion) drawBare(s canvas.Surface, headerH int) {
	r := c.Bounds()
	tok := theme.Active().Tokens
	if fillC := c.Fill.Or(color.RGBA{}); fillC.A > 0 {
		s.FillRect(image.Rect(r.X, r.Y, r.X+r.W, r.Y+headerH), fillC)
	}
	c.applyHeaderIcon()
	textC := c.TextColor.Or(tok.OnSurfaceVariant)
	if c.headerHot {
		textC = tok.OnSurface
	}
	c.header.TextColor = theme.LiteralColor(textC)
	c.header.Draw(s)
	if c.headerActions != nil && c.headerActions.Base().IsVisible() {
		c.headerActions.Draw(s)
	}
	iconName := accordionChevronExpandedIcon
	if !c.Expanded {
		iconName = accordionChevronCollapsedIcon
	}
	size := c.headerLineHeight()
	hb := c.header.Bounds()
	// The header's natural width ends with the chevron's reserve, so the
	// chevron's left edge is that width less its own size.
	left := min(hb.X+c.header.Measure(render.Constraints{}).W, hb.Right()) - size
	render.DrawIcon(s, theme.Active().ResolveIcon(iconName, size), left+size/2, r.Y+headerH/2, textC)
	if c.body != nil && c.revealed > 0 {
		top := r.Y + headerH + c.bodyGap()
		if visibleH := int(float64(r.Bottom()-top) * c.revealed); visibleH > 0 {
			c.body.Draw(s.SubSurface(image.Rect(r.X, top, r.X+r.W, top+visibleH)))
		}
	}
}

// bodyGap is the space between the header and the body: Space(1) for Bare,
// whose header has no padding and whose body has no inset, and none for the
// framed variants, whose body inset already separates the two.
func (c *Accordion) bodyGap() int {
	if c.variant == AccordionBare {
		return theme.Active().Tokens.Space(theme.GapUnitTight)
	}
	return 0
}

// accordionBareChevronGap is the space between a Bare header's title and
// its chevron.
func accordionBareChevronGap() int { return theme.Active().Tokens.Space(theme.GapUnitTight) }

func accordionChevronIconSize() int { return theme.Active().Tokens.Space(accordionChevronIconSizeMult) }
func accordionHeaderHeight() int    { return theme.Active().Tokens.Space(accordionHeaderHeightMult) }
func accordionHPad() int            { return theme.Active().Tokens.Space(accordionHPadMult) }
func accordionChevronW() int        { return theme.Active().Tokens.Space(accordionChevronWMult) }
