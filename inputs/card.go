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

// CardVariant selects the card's surface treatment, following Material 3's three card
// styles (https://m3.material.io/components/cards).
type CardVariant int

const (
	// CardElevated is Material 3's default: a filled tone that also casts a shadow, so
	// the card reads as lifted off the page.
	CardElevated CardVariant = iota
	// CardFilled is a flat filled surface with no shadow — a grouping that
	// stays in the plane of the page.
	CardFilled
	// CardOutlined is a flat surface with a hairline and no shadow, for when a
	// tonal difference would be too heavy.
	CardOutlined
)

// Card is an Material 3 card: a surface that groups related content into a stack of
// slots — an optional media band, a headline, supporting text, a free body,
// and an actions row — any of which may be empty.
//
// It is backed by [Container], which already paints Material 3 tonal surfaces (fill,
// elevation, shadow, hairline, padding, shape). Card adds the anatomy and the
// selection behaviour on top and paints nothing of its own: hover raises the
// elevation the way Material 3 raises a hovered card, and the selected state pins the
// Container's border to Primary. A theme edit therefore cascades through
// Container without Card knowing about it.
//
// Selection is deliberately owner-driven. A Selectable card reports clicks and
// renders whatever selected state it is told to; it does not select itself,
// because in the single-select grid this exists for, a card that selected
// itself would briefly disagree with the group that owns the choice.
//
// A card may also carry a leading widget (SetLeading): laid out at the
// card's leading edge, inside its padding, as tall as the slot stack, with
// the stack beside it taking the rest of the width — a coloured stripe, say.
// It is composition only: the card lays the widget out and paints nothing
// for it. With no leading widget the card lays out exactly as it would
// without the feature.
//
// An Image in the media slot bleeds: it spans the card's full width at the
// top, eating the padding on every side but the bottom, and clips itself to
// the card's top corners — all four when it is the only visible slot, the
// band then being the whole card. The border ring is re-asserted over the
// band from the same resolved style. The band needs no leading widget, a
// visible media slot, and no scrollbar; without them the slot stays padded
// like any other, and any widget that cannot clip (everything but Image)
// stays padded even in the media slot.
//
// Variants shipped: Elevated (default), Filled, Outlined.
//
// **invariant:** the slot order is media, headline, supporting, body,
// actions — an unset slot contributes no child at all; the body slot, which
// callers fill directly through `Body()`, is always mounted and is hidden
// while it holds no child, so an empty slot costs no space and leaves no gap
// behind. Without a leading widget the slots are the card's own children;
// with one the card's children are the leading widget and then the slot
// stack (<id>-stack, a Plain column holding the slots in that order). The
// leading widget is never part of the slot order.
// **invariant:** AddChild, InsertChild, RemoveChild and SetContent address the body slot,
// never the card's own child list nor the leading widget; the actions row is
// set only through SetActions and the leading widget only through
// SetLeading.
// **invariant:** Card paints only through Container's style fields; every
// colour and dimension it resolves comes from theme tokens, re-read each frame
// so a live theme edit cascades. The one exception: a bleeding media band
// covers the ring Container paints, so Card re-asserts that ring with
// canvas.DrawRoundedFrame from the same resolved style.
type Card struct {
	*Container

	// CardVariant selects the surface treatment. apply derives the embedded
	// Container's Variant from it each frame, so set this one (SetCardVariant)
	// rather than Container.Variant.
	CardVariant CardVariant

	// Selectable makes the card an option: it takes hover chrome and reports
	// Clicked. The owner decides what is selected — see SetSelected.
	Selectable bool

	// GapUnits is the space between stacked slots, in SpacingBase grid units.
	// Zero means the standard card-slot gap (theme.GapUnitDefault).
	GapUnits float64

	// RestElevation and HoverElevation are Material 3 elevation levels. Zero means
	// "the variant's own" — a genuinely flat elevated card is just CardFilled.
	RestElevation  int
	HoverElevation int

	// SelectedBorderUnits is the selected ring's width in grid units.
	SelectedBorderUnits float64

	// Fill, BorderColor and BorderWidth are the card's own slots, each zero
	// for "follow the variant, and the selection ring when selected". apply
	// pushes them onto the Container that paints the card, the same way it
	// already owns the Container's Variant and Elevation — a card without them had nothing a
	// variant's FieldOverrides could reach, because every value the Container
	// held was overwritten on the next frame anyway.
	Fill        theme.ColorValue
	BorderColor theme.ColorValue
	BorderWidth theme.DimValue

	selected bool
	hot      bool
	lastGap  int
	// lastLeading is whether the layouts lastGap built were the leading
	// arrangement (a row of the leading widget and the stack).
	lastLeading bool
	// cardLayout is the non-leading slot layout, installed by apply on the
	// first non-leading pass and kept: it delegates to a VerticalLayout while
	// no media bleeds and runs the full-bleed geometry itself otherwise.
	cardLayout *cardLayout

	clicked core.Publisher[struct{}]

	media      core.Widget
	headline   *Label
	supporting *Label
	body       *Container
	actions    *Container

	// leading is the widget at the card's leading edge (SetLeading), nil for
	// none. stack holds the slots while leading is set; it is built on the
	// first SetLeading and kept.
	leading core.Widget
	stack   *Container
}

// NewCard returns an elevated card with every slot empty.
func NewCard(id string) *Card {
	c := &Card{
		Container:           NewContainer(id),
		GapUnits:            theme.GapUnitDefault,
		SelectedBorderUnits: 0.5,
	}
	// The card's slots see the Card, not its Container, as their Parent().
	c.SetSelf(c)
	c.body = NewContainer(id + "-body")
	c.body.variant = theme.ContainerPlain
	// A container with no layout engine never positions what it holds, so the
	// body needs one from the start — a caller adding a child to an empty slot
	// should not have to know that.
	c.body.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	c.SetLayoutCrossAlign(core.AlignStretch)
	// A card that can be crushed below this stops reading as a card; the
	// widget owns that floor rather than leaving it to whatever lays it out.
	c.SetMinSize(theme.Active().Tokens.Space(24), theme.Active().Tokens.Space(12))
	c.installCardHandlers()
	c.rebuild()
	return c
}

// SetCardVariant selects the surface treatment and repaints. It is the typed
// setter for CardVariant (the embedded Container keeps its own Variant).
func (c *Card) SetCardVariant(v CardVariant) {
	if c.CardVariant == v {
		return
	}
	c.CardVariant = v
	c.Repaint()
}

// SetMedia puts a widget in the leading media band — usually an Image. Pass nil
// to clear it. A widget that leaves the slot while bleeding has its corner
// radii reset — the band is the card's only full-bleed treatment.
func (c *Card) SetMedia(w core.Widget) {
	if old, ok := c.media.(cornerRadiiSetter); ok {
		old.SetCornerRadii(render.Corners{})
	}
	c.media = w
	c.rebuild()
}

// cornerRadiiSetter is implemented by widgets whose painting can be clipped to
// per-corner radii (Image). Only such a widget's media band bleeds.
type cornerRadiiSetter interface {
	SetCornerRadii(render.Corners)
}

// mediaBleeds reports whether the card's media band spans the full card width
// at the top: the slot holds a corner-radii widget, there is no leading widget
// taking the row, the media is visible, and no scrollbar eats the gutter the
// band would bleed into.
func (c *Card) mediaBleeds() bool {
	if c.leading != nil || c.media == nil {
		return false
	}
	if !c.media.Base().IsVisible() {
		return false
	}
	if _, ok := c.media.(cornerRadiiSetter); !ok {
		return false
	}
	return !c.scroll.showX && !c.scroll.showY
}

// syncMediaRadii points the media band's corner radii at the card's shape: a
// bleeding band takes the card's top corners, and the bottom ones too when it
// is the only visible slot (the band is then the whole card). Square
// otherwise. Media that cannot clip is left alone.
func (c *Card) syncMediaRadii() {
	m, ok := c.media.(cornerRadiiSetter)
	if !ok {
		return
	}
	if !c.mediaBleeds() {
		m.SetCornerRadii(render.Corners{})
		return
	}
	b := c.Bounds()
	radius := theme.ShapeRadius(c.Shape(), b.W, b.H)
	radii := render.Corners{TL: radius, TR: radius}
	if len(core.VisibleChildren(c.Children())) == 1 {
		radii.BR = radius
		radii.BL = radius
	}
	m.SetCornerRadii(radii)
}

// SetHeadline sets the card's title line. An empty string removes it.
func (c *Card) SetHeadline(text string) {
	if text == "" {
		c.headline = nil
		c.rebuild()
		return
	}
	if c.headline == nil {
		c.headline = NewLabel(c.ID()+"-headline", text)
		// Material 3 names this size "card title" outright.
		c.headline.Typography = theme.UITextStyleSubtitle
	} else {
		c.headline.SetText(text)
	}
	c.rebuild()
}

// SetSupporting sets the explanatory line under the headline. An empty string
// removes it.
func (c *Card) SetSupporting(text string) {
	if text == "" {
		c.supporting = nil
		c.rebuild()
		return
	}
	if c.supporting == nil {
		c.supporting = NewLabel(c.ID()+"-supporting", text)
		c.supporting.Typography = theme.UITextStyleBody
		c.supporting.Wrap = true
	} else {
		c.supporting.SetText(text)
	}
	c.rebuild()
}

// Headline returns the card's title line, empty when it has none.
func (c *Card) Headline() string {
	if c.headline == nil {
		return ""
	}
	return c.headline.Text
}

// Supporting returns the card's explanatory line, empty when it has none.
func (c *Card) Supporting() string {
	if c.supporting == nil {
		return ""
	}
	return c.supporting.Text
}

// Body is the free content area between the supporting text and the actions
// row. It is addressable at all times but takes part in layout only while it
// holds a child: an empty body is hidden so it costs no space and leaves no
// gap behind, and filling it directly shows it again on the next frame.
func (c *Card) Body() *Container { return c.body }

// AddChild appends w to the body, the card's free content slot. The card's
// own child list holds only its slots and is rebuilt by every slot setter,
// so a child filed there directly would sit after the actions row and
// vanish on the next rebuild. Satisfies [core.ChildHost].
func (c *Card) AddChild(w core.Widget) { c.body.AddChild(w) }

// InsertChild places w at index among the body's children, routed to the
// body exactly like AddChild. Satisfies [core.ChildHost].
func (c *Card) InsertChild(w core.Widget, index int) { c.body.InsertChild(w, index) }

// RemoveChild detaches w from the body when present. Satisfies
// [core.ChildHost].
func (c *Card) RemoveChild(w core.Widget) { c.body.RemoveChild(w) }

// HonorsChildIndex reports true: the body is an ordinary ordered child list.
// Satisfies [core.ChildHost].
func (c *Card) HonorsChildIndex() bool { return true }

// SetContent makes w the body's only child, routed to the body exactly like
// AddChild (see Container.SetContent). The card's own slots are untouched.
func (c *Card) SetContent(w core.Widget) { c.body.SetContent(w) }

// SetActions puts widgets in the trailing actions row — normally Buttons.
// Passing none removes the row.
func (c *Card) SetActions(ws ...core.Widget) {
	if len(ws) == 0 {
		c.actions = nil
		c.rebuild()
		return
	}
	if c.actions == nil {
		c.actions = NewContainer(c.ID() + "-actions")
		c.actions.variant = theme.ContainerPlain
	}
	c.actions.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	kids := make([]core.Widget, 0, len(ws))
	kids = append(kids, ws...)
	c.actions.SetChildren(kids)
	c.rebuild()
}

// SetLeading puts w at the card's leading edge: laid out inside the card's
// padding, as tall as the slot stack, with the stack beside it taking the
// rest of the width. The card adds no painting for it — w paints itself
// (a Container with a fill makes a stripe). Pass nil to clear it; a card
// with no leading widget lays out exactly as one that never had one.
func (c *Card) SetLeading(w core.Widget) {
	if c.leading == w {
		return
	}
	c.leading = w
	if w != nil && c.stack == nil {
		c.stack = NewContainer(c.ID() + "-stack")
		c.stack.variant = theme.ContainerPlain
		c.stack.SetStretch(1, 0)
	}
	c.rebuild()
}

// Leading returns the card's leading widget, nil when it has none.
func (c *Card) Leading() core.Widget { return c.leading }

// Selected reports whether the card is currently the chosen one.
func (c *Card) Selected() bool { return c.selected }

// SetSelected sets the card's selected chrome. The owner of a group of cards
// calls this — see the type comment.
func (c *Card) SetSelected(v bool) {
	if c.selected == v {
		return
	}
	c.selected = v
	c.Repaint()
}

// SubscribeClicked registers fn for clicks on a Selectable card, returning the
// unsubscribe.
func (c *Card) SubscribeClicked(fn func()) func() {
	return c.clicked.Subscribe(func(struct{}) { fn() })
}

// rebuild re-seats the slots in their fixed order. An unset slot contributes
// nothing, so no empty gap survives it. Slots moving between the card and its
// stack are detached first so the move is not mistaken for a discard; a slot
// cleared from its field is unmounted terminally.
func (c *Card) rebuild() {
	kids := make([]core.Widget, 0, 5)
	if c.media != nil {
		kids = append(kids, c.media)
	}
	if c.headline != nil {
		kids = append(kids, c.headline)
	}
	if c.supporting != nil {
		kids = append(kids, c.supporting)
	}
	kids = append(kids, c.body)
	if c.actions != nil {
		kids = append(kids, c.actions)
	}
	var cardKids, stackKids []core.Widget
	if c.leading == nil {
		cardKids = kids
	} else {
		// The slots move into the stack before the card lists the stack, so
		// no slot is ever a child of both.
		cardKids = []core.Widget{c.leading, c.stack}
		stackKids = kids
	}
	contains := func(list []core.Widget, w core.Widget) bool {
		for _, x := range list {
			if x == w {
				return true
			}
		}
		return false
	}
	inFinal := func(w core.Widget) bool {
		return contains(cardKids, w) || contains(stackKids, w)
	}
	if c.stack != nil {
		for _, ch := range append([]core.Widget(nil), c.stack.Children()...) {
			if inFinal(ch) && !contains(stackKids, ch) {
				c.stack.DetachChild(ch)
			}
		}
	}
	for _, ch := range append([]core.Widget(nil), c.Children()...) {
		if c.stack != nil && ch == core.Widget(c.stack) && !contains(cardKids, ch) {
			// The stack is persistent: when no leading widget needs it,
			// keep it alive for the next rebuild.
			c.DetachChild(ch)
			continue
		}
		if inFinal(ch) && !contains(cardKids, ch) {
			c.DetachChild(ch)
		}
	}
	c.SetChildren(cardKids)
	if c.stack != nil {
		c.stack.SetChildren(stackKids)
	}
}

// installCardHandlers adds hover and click on top of the scroll handlers
// Container installed for itself — chained, not replaced, or an overflowing
// card would stop scrolling.
func (c *Card) installCardHandlers() {
	prevHover := c.OnHover
	c.OnHover = func(ev *core.HoverEvent) {
		if prevHover != nil {
			prevHover(ev)
		}
		if !c.Selectable || c.hot == ev.Entered {
			return
		}
		c.hot = ev.Entered
		c.Repaint()
	}

	prevUp := c.OnMouseUp
	c.OnMouseUp = func(ev *core.MouseEvent) {
		if prevUp != nil {
			prevUp(ev)
		}
		if !c.Selectable || ev.Button != core.MouseButtonLeft || ev.Handled {
			return
		}
		c.clicked.Publish(struct{}{})
		ev.Handled = true
	}
}

// surfaceVariant maps the card's variant onto the Container treatment that
// paints it.
func (c *Card) surfaceVariant() theme.ContainerVariant {
	if c.CardVariant == CardOutlined {
		return theme.ContainerOutlined
	}
	// Elevated and Filled are the same surface at different elevations; the
	// Filled container derives both its tone and its shadow from that.
	return theme.ContainerFilled
}

// elevation resolves the Material 3 elevation level for the card's current state.
func (c *Card) elevation() int {
	rest, hover := c.RestElevation, c.HoverElevation
	if rest == 0 && c.CardVariant == CardElevated {
		rest = 1
	}
	if hover == 0 {
		hover = rest + 2
	}
	if c.hot && c.Selectable {
		return hover
	}
	return rest
}

// apply syncs the card's own fields down onto the Container that paints it.
// Called at the top of Measure, Layout, and Draw so a theme edit or a state
// change lands on the next frame without the card caching resolved values.
func (c *Card) apply() {
	tok := theme.Active().Tokens

	elev := c.elevation()
	c.Container.variant = c.surfaceVariant()
	c.Container.Elevation = theme.DimValue{Literal: elev}

	// A Filled card at rest is not elevated, so the plain elevation-0 tone
	// (Surface) would vanish on a Surface parent. It takes the tone two ladder
	// steps from the surface behind it instead, re-read every frame so a theme
	// change or a re-parent lands at once.
	var rest color.RGBA
	if c.CardVariant == CardFilled && elev == 0 {
		rest = tok.SurfaceTwoStepsFrom(surfaceBehind(c))
	}
	if rest != c.Container.restFill {
		c.Container.restFill = rest
		c.Container.Repaint()
	}

	// Zero means "follow the variant", which is what restores the Outlined
	// hairline and leaves the others borderless. Selection supplies the ring
	// where the card's own fields do not.
	border, width := c.BorderColor, c.BorderWidth
	if c.selected {
		if border.IsZero() {
			border = theme.TokenColor(theme.ColorPrimary)
		}
		if width.IsZero() {
			w := tok.Space(c.SelectedBorderUnits)
			// conformance:ignore custom-spacing -- 1px floor keeps the selection ring visible on a zero grid
			if w < 1 {
				w = 1
			}
			width = theme.DimValue{Literal: w}
		}
	}
	c.Container.Fill = c.Fill
	c.Container.BorderColor = border
	c.Container.BorderWidth = width

	if gap, lead := tok.Space(c.GapUnits), c.leading != nil; gap != c.lastGap || lead != c.lastLeading {
		c.lastGap, c.lastLeading = gap, lead
		if lead {
			// The leading widget and the stack side by side, both stretched
			// to the row's height, so the leading widget spans the stack.
			row := layout.NewHorizontalLayout(gap)
			row.SetCrossAlign(core.AlignStretch)
			c.SetLayout(row)
			c.stack.SetLayout(layout.NewVerticalLayout(gap))
			c.stack.SetLayoutCrossAlign(core.AlignStretch)
		} else {
			if c.cardLayout == nil {
				c.cardLayout = &cardLayout{
					card:       c,
					crossAlign: core.AlignStretch,
					vl:         layout.NewVerticalLayout(gap),
				}
			} else {
				c.cardLayout.vl.Spacing = gap
			}
			c.SetLayout(c.cardLayout)
		}
	}

	want := len(c.body.Children()) > 0
	if c.body.IsVisible() != want {
		c.body.SetVisible(want)
	}
}

func (c *Card) Measure(cs render.Constraints) render.Size {
	c.apply()
	return c.Container.Measure(cs)
}

func (c *Card) Layout(r render.Rect) {
	c.apply()
	c.Container.Layout(r)
}

func (c *Card) Draw(s canvas.Surface) {
	c.apply()
	c.syncMediaRadii()
	bleeding := c.mediaBleeds()
	c.clipToBounds = bleeding
	c.Container.Draw(s)
	if bleeding {
		c.redrawRing(s)
	}
}

// redrawRing re-asserts the border ring over a bleeding media band: the band
// paints after the card's own background and covers the ring Container drew,
// so the ring is stamped again from the same resolved style. This is the one
// place Card paints beyond Container's style fields (see the type invariant).
func (c *Card) redrawRing(s canvas.Surface) {
	st := c.Container.resolveStyle()
	if st.BorderWidth <= 0 || st.BorderColor == nil {
		return
	}
	b := c.Bounds()
	radius := theme.ShapeRadius(c.Shape(), b.W, b.H)
	canvas.DrawRoundedFrame(s, image.Rect(b.X, b.Y, b.Right(), b.Bottom()), radius, st.BorderWidth, *st.BorderColor)
}

// effFill, effBorderColor and effBorderWidth report the override when set and
// otherwise the value the Container actually resolved, so the property panel shows a
// concrete, theme-bound slot before anything is overridden. apply runs first
// because the Container's own derivation depends on the variant the card just
// pushed onto it.
func (c *Card) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	c.apply()
	return c.Container.effFill()
}

func (c *Card) effBorderColor() theme.ColorValue {
	if !c.BorderColor.IsZero() {
		return c.BorderColor
	}
	c.apply()
	return c.Container.effBorderColor()
}

func (c *Card) effBorderWidth() theme.DimValue {
	if !c.BorderWidth.IsZero() {
		return c.BorderWidth
	}
	c.apply()
	return c.Container.effBorderWidth()
}

// cardLayout is the card's non-leading slot layout. While no media band bleeds
// it is exactly a VerticalLayout — every call delegates, spacing = the card
// gap. With a bleeding band the first slot spans the card's full width at the
// top, eating the padding on every side but the bottom (the media widget
// clips it to the card's top corners itself), and the remaining slots stack
// below it inside the padding — the gap between them, none above the first.
type cardLayout struct {
	card *Card
	vl   *layout.VerticalLayout
	// crossAlign mirrors the delegated layout's alignment and is honoured by
	// the bleed path's cross placement (AlignStretch, the default, is what
	// NewCard sets).
	crossAlign core.Align
}

// SetCrossAlign forwards to the delegated VerticalLayout and is stored for the
// bleed path (core.CrossAlignSetter).
func (cl *cardLayout) SetCrossAlign(align core.Align) {
	cl.crossAlign = align
	cl.vl.SetCrossAlign(align)
}

// Padding is zero: the card's padding is already deducted from the constraints
// and area the engine receives, and the bleed path re-adds it to span the band.
func (cl *cardLayout) Padding() render.Box { return render.Box{} }

func (cl *cardLayout) Measure(children []core.Widget, c render.Constraints) render.Size {
	if !cl.card.mediaBleeds() {
		return cl.vl.Measure(children, c)
	}
	pad := cl.card.EffectivePadding()
	// The band is measured at the width the card itself takes, padding
	// included; every slot still reports its width at the plain inner
	// constraint, as the delegated VerticalLayout would.
	mb := c
	if c.MaxW > 0 {
		mb.MaxW = c.MaxW + pad.Left + pad.Right
	}
	mh := cl.card.media.Measure(mb).H
	w, restH, nRest := 0, 0, 0
	for _, ch := range children {
		sz := ch.Measure(c)
		if sz.W > w {
			w = sz.W
		}
		if ch == cl.card.media {
			continue
		}
		restH += sz.H
		nRest++
	}
	if nRest > 1 {
		restH += cl.vl.Spacing * (nRest - 1)
	}
	return render.Size{W: w, H: mh + restH}
}

func (cl *cardLayout) MinSize(children []core.Widget) render.Size {
	if !cl.card.mediaBleeds() {
		return cl.vl.MinSize(children)
	}
	// The bleed drops the gap that sat above the first non-media slot.
	sz := cl.vl.MinSize(children)
	if len(children) > 1 {
		sz.H -= cl.vl.Spacing
	}
	return sz
}

func (cl *cardLayout) Arrange(children []core.Widget, area render.Rect) {
	cl.card.syncMediaRadii()
	if !cl.card.mediaBleeds() {
		cl.vl.Arrange(children, area)
		return
	}
	pad := cl.card.EffectivePadding()
	gap := cl.vl.Spacing
	mw := area.W + pad.Left + pad.Right
	mh := cl.card.media.Measure(render.Constraints{MaxW: mw, MaxH: area.H}).H
	cl.card.media.Layout(render.Rect{
		X: area.X - pad.Left,
		Y: area.Y - pad.Top,
		W: mw,
		H: mh,
	})
	y := area.Y + mh
	for _, ch := range children {
		if ch == cl.card.media {
			continue
		}
		sz := ch.Measure(render.Constraints{MaxW: area.W, MaxH: area.H})
		offX, spanW := core.ApplyAlignCross(sz.W, area.W, ch.Base().Hints.Max.W, cl.crossAlign)
		ch.Layout(render.Rect{X: area.X + offX, Y: y, W: spanW, H: sz.H})
		y += sz.H + gap
	}
}
