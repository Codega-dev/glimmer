package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ChipVariant selects the chip's surface style. Filled (default) is the
// Material 3 filled pill; Outlined draws a 1dp border with a transparent fill
// (MUI's `variant="outlined"`); Soft and Label are pale pills with dark ink.
// Every variant is a pill. New values are appended, so a saved ordinal keeps
// its meaning.
type ChipVariant int

const (
	// ChipFilled is the emphasis chip: the Color role's saturated fill under
	// its on-colour (the neutral Default role: an OnSurface wash under
	// OnSurface). A pill.
	ChipFilled ChipVariant = iota
	// ChipOutlined is the filter chip: a transparent body under a 1dp ring,
	// the ring and label in the role's On*Container shade (the neutral
	// Default role: an Outline ring and OnSurfaceVariant label). A pill, like
	// every variant.
	ChipOutlined
	// ChipSoft is the status chip: the Color role's pale *Container fill
	// under its On*Container ink, no ring — a status that reads at a glance
	// without shouting. It is the recommended status chip in tables, at
	// ChipSizeSmall. The neutral Default role paints the OnSurface wash under
	// OnSurface. A pill.
	ChipSoft
	// ChipLabel is the tag chip: palette slot Slot's categorical tone — its
	// Soft fill under its Ink, no ring — so a tag's hue means the same thing
	// as the chart series and avatar of that slot, and never reads as a
	// status. Color is ignored. A pill; build one with NewLabelChip.
	ChipLabel
)

// ChipSize selects density. Medium (default) is 32dp — MUI's Chip height at
// glimmer's 13px text base, which keeps it visibly more compact than a Button;
// Small is 24dp with tighter padding (MUI's `size="small"`).
type ChipSize int

const (
	ChipSizeMedium ChipSize = iota
	ChipSizeSmall
)

// Chip is a compact label, optionally with a leading icon and a trailing delete
// affordance. Backed by [Button] for the pill + label + state-layer machinery; the
// only chip-specific rendering left here is the trailing delete-X overlay (which lives
// inside the chip's own bounds rather than as a separate widget).
//
// A chip's height is its own; width may still stretch. A chip in a
// stretch layout keeps its size-token height instead of filling the row.
//
// Variants supported (mirrors https://mui.com/material-ui/react-chip/):
//   - ChipVariant: Filled (default), Outlined, Soft or Label. Every variant
//     is a pill (radius = height/2).
//   - ChipSize: Medium (32dp) or Small (24dp).
//   - Color: the WidgetColor role. Defaults to WidgetColorDefault — the
//     neutral tone (MUI's color="default"): an OnSurface wash at
//     render.SoftContainerOpacity, visible on whatever surface the chip sits
//     on. Set an explicit role (Primary, Error, …) to tint the filled
//     background, the soft fill, or the outlined border + text. A status
//     colour drawn as text or a border on a surface (Outlined, Soft) is the
//     role's On*Container shade; the saturated role is only ever a fill.
//   - Slot: the categorical palette slot a Label chip wears.
//   - Clickable: shows a state-layer on hover and fires Clicked on a
//     mouse-up outside the delete region.
//   - Deletable: renders an X on the right; a click in that region
//     fires Deleted instead of Clicked.
//   - Icon: a material icon name shown in the left slot (MUI's `icon`
//     prop), wired through Button's Label.IconName. Setting the embedded
//     Button's IconName / SetIconName is the same as setting Icon (it is
//     adopted on the next frame).
//   - Enabled: the embedded Button.Enabled (set it with SetEnabled); false
//     dims chrome and suppresses input via the existing button machinery.
//   - Checkable (promoted from Button): a click toggles the chip's selected
//     state (Checked / SetChecked) before Clicked publishes, so a wire reads
//     Checked() from the Clicked handler. Clickable must also be set for a
//     click to reach the chip. A selected chip, in any ChipVariant, paints
//     the role's fill under its on-colour (Primary / OnPrimary for the
//     neutral Default role), draws no outline (one active signal), and leads
//     with theme.IconCheck in place of its own Icon; an explicit Fill /
//     TextColor still wins. A chip with an Icon keeps its label in place
//     when selected; one without grows by the icon slot.
//
// The builtin "Filter" variant (the Material 3 filter chip) pins an Outlined,
// Clickable, Checkable chip: outlined at rest, filled with a leading check
// once selected — "Mine / Open / This week" shows which filters are on.
//
// ChipVariant and ChipSize are named for the chip so they do not shadow the
// embedded Button's Variant and Size, which stay reachable on the chip.
//
// **invariant:** Deletable and Clickable are independent — a chip can
// be both, neither, or one. Clicks in the delete area fire Deleted;
// clicks elsewhere fire Clicked only when Clickable is true.
type Chip struct {
	*Button

	ChipVariant  ChipVariant
	ChipSize     ChipSize
	autoShape    render.ShapeRole
	autoShapeSet bool
	// HeightUnits overrides the chip's pill height, in SpacingBase grid units
	// (pixel height = theme.Space(HeightUnits)). 0 = auto: the ChipSize picks the
	// default (Small = 6 units / 24dp, Medium = 8 units / 32dp). Set it — or a
	// variant's FieldOverride — for a bespoke chip height.
	HeightUnits float64
	Color       WidgetColor

	// Slot is the categorical palette slot (0-9; any other value wraps
	// modulo theme.CategoricalCount, as theme.Tokens.CategoricalTone wraps
	// it) whose tone a Label chip wears. Only the ChipLabel variant reads it.
	Slot int

	// Fill, TextColor and BorderColor are the three slots the chip paints,
	// each zero for "follow Color and ChipVariant". They are what a variant
	// overrides: the Color enum picks a role pair from the theme, and these
	// pick a colour outright when no role fits.
	Fill        theme.ColorValue
	TextColor   theme.ColorValue
	BorderColor theme.ColorValue

	Clickable bool
	Deletable bool
	Icon      string

	deleted core.Publisher[struct{}]

	hotDelete bool

	// autoMaxH is a vestige of the height pin Measure used to write: it
	// keeps a caller's own SetMaxSize from being mistaken for a pin
	// Layout should ignore. Measure now clears it.
	autoMaxH int

	// autoMinW is the Min.W this chip last floored itself to (its natural
	// content width). Measure re-floors a Min.W that still equals it, so a chip
	// that loses its ✕ or icon shrinks back instead of keeping the old width.
	autoMinW int
	// floorMinW is the Min.W in force before the chip first raised it to
	// autoMinW; it is restored before re-measuring the natural width, since
	// that measure clamps to the current min and would never shrink.
	floorMinW int

	// shrinkToFit, when true, makes the chip give way in a stretch layout: its
	// Min.W is not raised to the natural content width (the chip's own floor
	// stays), and its Max.W tracks the natural content width so it never grows
	// past its text. Used by the kanban tile's label chips; off everywhere
	// else. Unexported so the catalog, field schema and consumers never see it.
	shrinkToFit bool
	// autoMaxW is the Max.W this chip last pinned itself to in shrinkToFit
	// mode (its natural content width, floored at Min.W). Measure re-pins a
	// Max.W that still equals it (after lifting it back to 0 first, so a
	// relabelled chip follows its new width); a caller's own Max.W that
	// differs from this value is kept.
	autoMaxW int

	// styledFor is what applyChipStyles last styled the Button from; an
	// unchanged key skips the restyle (see applyChipStyles).
	styledFor chipStyleKey
	styled    bool
}

// chipStyleKey is everything applyChipStyles reads. The corner radius is
// deliberately not part of it: it derives from the chip's drawn size, so
// keying on it restyles (and repaints, bubbling to the root) on the first
// pass after every layout. Button's sizedStyle memo already owns the
// shape-role radius per bounds and only reinstalls the style when it
// actually changed — the chip leaves BorderRadius unset and lets that path
// derive it.
type chipStyleKey struct {
	theme               *theme.Theme
	color               WidgetColor
	variant             ChipVariant
	slot                int
	fill, text, border  color.RGBA
	pad                 render.Box
	clickable, disabled bool
	checked             bool
	icon                string
	dims                chipDims
	buttonVariant       theme.ButtonVariant
}

// chipDims captures per-Size geometry, scaled from MUI's Chip to glimmer's
// 13px text base so the pill stays compact and clearly reads as a chip
// rather than a button. Edge padding is not here — it is themed; see
// contentPad / edgeGap.
type chipDims struct {
	height     int
	iconSize   int
	deleteSize int
	gap        int // text ↔ trailing-✕ gap
}

func (c *Chip) dims() chipDims {
	tok := theme.Active().Tokens
	h := tok.Space(c.heightUnits())
	if c.ChipSize == ChipSizeSmall {
		return chipDims{height: h, iconSize: 14, deleteSize: 16, gap: tok.Space(theme.GapUnitTight)}
	}
	return chipDims{height: h, iconSize: 18, deleteSize: 18, gap: tok.Space(theme.GapUnitTight)}
}

// heightUnits resolves the chip's height multiple: the explicit HeightUnits when
// set, else the ChipSize default (Small = 6, Medium = 8 grid units).
func (c *Chip) heightUnits() float64 {
	if c.HeightUnits > 0 {
		return c.HeightUnits
	}
	if c.ChipSize == ChipSizeSmall {
		return 6
	}
	return 8
}

// contentPad is the flat label-to-edge inset, themed (Material 3 SpacingSm). Used for
// the label against the chip's left/right ends.
func (c *Chip) contentPad() int {
	if v := theme.Active().Tokens.Space(theme.InsetUnitSm); v > 0 {
		return v
	}
	return 8
}

// padLeft / padRight are the chip's themed content insets. padRight reserves
// the trailing-✕ zone (label↔✕ gap, the glyph, then a flat edge inset) when
// Deletable so the label never runs under the delete affordance. Both are the
// single source shared by the label style (applyChipStyles) and the ✕ geometry
// (deleteRect / labelExtent).
func (c *Chip) padLeft() int { return c.contentPad() }

func (c *Chip) padRight() int {
	if !c.Deletable {
		return c.contentPad()
	}
	d := c.dims()
	return d.gap + d.deleteSize + c.contentPad()
}

// ConsumesCellClick reports whether this chip, sitting in a Tree cell, owns its
// own click. A chip is an interactive in-cell control only when it is Clickable
// or Deletable; a plain decorative badge (a status / type chip with neither)
// must let the press fall through to the Tree so the row still selects and — on
// a RowDragAlways tree — stays grabbable. This overrides the promoted
// Button.ConsumesCellClick, which is unconditionally true (a chip embeds Button
// but is not always a button).
func (c *Chip) ConsumesCellClick() bool { return c.Clickable || c.Deletable }

// UseCellVariant is a no-op: the chip keeps the footprint its own ChipSize
// and HeightUnits choose. Button's in-cell density shrink (a Medium button
// would fill the row and touch both dividers) does not describe a pill, so
// the Tree's cell variant leaves the chip alone.
func (c *Chip) UseCellVariant() {}

// labelExtent is the width of the chip's label content — leading icon + gap +
// text — measured with the current label style and stripped of the chip's
// padding. deleteRect uses it to bind the ✕ to the label's real trailing edge.
func (c *Chip) labelExtent() int {
	w := c.Button.Label.Measure(render.Constraints{}).W - c.padLeft() - c.padRight()
	if w < 0 {
		w = 0
	}
	return w
}

// deleteRect returns the absolute screen rect of the trailing delete
// affordance, or the zero Rect when the chip is not Deletable.
func (c *Chip) deleteRect() render.Rect {
	if !c.Deletable {
		return render.Rect{}
	}
	d := c.dims()
	b := c.Bounds()
	// Bind the ✕ to the label's trailing edge — leading inset + label content +
	// the single label↔✕ gap — rather than pinning it to the pill's right inset.
	// This keeps [icon|label|✕] a shrink-wrapped group so the ✕ stays a fixed
	// gap from the label even when the chip is laid out wider than its natural
	// content (a stretched or fixed-width chip). At natural width x equals the
	// old right-inset slot, so tight chips are unchanged.
	x := b.X + c.padLeft() + c.Label.centreShift(c.Label.themedStyle()) + c.labelExtent() + d.gap
	// A chip forced narrower than its content would push the ✕ past the pill;
	// clamp it back to the reserved right-edge slot so it stays inside bounds.
	if maxX := b.X + b.W - c.contentPad() - d.deleteSize; x > maxX {
		x = maxX
	}
	return render.Rect{
		X: x,
		Y: b.Y + (b.H-d.deleteSize)/2,
		W: d.deleteSize,
		H: d.deleteSize,
	}
}

// syncShape applies the pill shape role for every ChipVariant, then applies
// it if autoShape is unset or matches — a shape the caller set via SetShape
// is kept.
func (c *Chip) syncShape() {
	role := render.Pill
	if !c.autoShapeSet || c.Shape() == c.autoShape {
		c.SetShape(role)
		c.autoShape = role
		c.autoShapeSet = true
	}
}

// NewChip constructs a filled, non-clickable, non-deletable chip with
// the given label. Set Clickable / Deletable / Icon / ChipVariant /
// ChipSize / Color on the returned widget to configure further.
func NewChip(id, label string) *Chip {
	btn := NewButton(id, label)
	// ButtonText has the most permissive theme defaults (no border, no
	// background); chip's per-state styles override the rest below.
	btn.Variant = theme.ButtonText
	btn.hugWidth = false

	c := &Chip{Button: btn, Color: WidgetColorDefault}
	c.syncShape()

	bw := btn.Base()
	// Override Button's ButtonH-based min with the shorter Material 3 chip height.
	// Floor at the *small* chip height so a ChipSizeSmall chip can still shrink
	// below the medium height — the per-size height is enforced by Measure
	// (dims().height); this min only stops an external layout from collapsing
	// the chip further.
	chipMin := theme.Active().Tokens.Space(6) // small chip height, 24dp at the default grid
	bw.SetMinSize(chipMin, chipMin)
	// Wrap Button's mouse handlers so a click inside the delete-X hit
	// region fires Deleted instead of routing through TriggerClick.
	// Enabled and Chip.Clickable gate everything.
	origMouseDown := bw.OnMouseDown
	bw.OnMouseDown = func(ev *core.MouseEvent) {
		if !c.Enabled || ev.Button != core.MouseButtonLeft {
			return
		}
		if c.Deletable && c.pointInDelete(ev.Pos.X, ev.Pos.Y) {
			return
		}
		if !c.Clickable {
			return
		}
		if origMouseDown != nil {
			origMouseDown(ev)
		}
	}
	origMouseUp := bw.OnMouseUp
	bw.OnMouseUp = func(ev *core.MouseEvent) {
		if origMouseUp != nil {
			origMouseUp(ev)
		}
	}
	origClick := bw.OnClick
	bw.OnClick = func(ev *core.MouseEvent) {
		if !c.Enabled || ev.Button != core.MouseButtonLeft {
			return
		}
		if c.Deletable && c.pointInDelete(ev.Pos.X, ev.Pos.Y) {
			c.deleted.Publish(struct{}{})
			ev.Handled = true
			return
		}
		if !c.Clickable {
			return
		}
		if origClick != nil {
			origClick(ev)
		}
	}
	// A click on a Checkable chip toggles its selected state (Button's
	// TriggerClick) before Clicked publishes; selecting a chip without an Icon
	// grows it by the check's slot, so relayout the ancestors.
	btn.SubscribeClicked(func() {
		if c.Checkable {
			c.Repaint()
		}
	})
	origMove := bw.OnMouseMove
	bw.OnMouseMove = func(ev *core.MouseMoveEvent) {
		newHot := c.Deletable && c.pointInDelete(ev.Pos.X, ev.Pos.Y)
		if newHot != c.hotDelete {
			c.hotDelete = newHot
			c.RepaintSelf()
		}
		if origMove != nil {
			origMove(ev)
		}
	}
	origHover := bw.OnHover
	bw.OnHover = func(ev *core.HoverEvent) {
		if !ev.Entered && c.hotDelete {
			c.hotDelete = false
			c.RepaintSelf()
		}
		if origHover != nil {
			origHover(ev)
		}
	}
	return c
}

// NewLabelChip constructs a tag: a Small chip in the ChipLabel variant wearing
// palette slot slot (wrapped modulo theme.CategoricalCount), so a tag is one
// line — NewLabelChip("tag", "backend", 2).
func NewLabelChip(id, text string, slot int) *Chip {
	c := NewChip(id, text)
	c.ChipVariant = ChipLabel
	c.ChipSize = ChipSizeSmall
	c.Slot = slot
	return c
}

// SubscribeClicked registers fn for click notifications. Inherits
// Button's Clicked publisher; Chip's wrapper around bw.OnClick gates
// the dispatch on Clickable + Enabled + outside-delete-region.
func (c *Chip) SubscribeClicked(fn func()) func() {
	return c.Button.SubscribeClicked(fn)
}

// SubscribeDeleted registers fn for delete notifications (mouse click
// landing inside the trailing X hit region).
func (c *Chip) SubscribeDeleted(fn func()) func() {
	return c.deleted.Subscribe(func(struct{}) { fn() })
}

// SetChipVariant selects the chip's surface style and repaints. It is the
// typed setter for ChipVariant (the embedded Button keeps SetVariant for its
// own Variant).
func (c *Chip) SetChipVariant(v ChipVariant) {
	if c.ChipVariant == v {
		return
	}
	c.ChipVariant = v
	c.RepaintSelf()
}

// SetChipSize selects the chip's density and repaints its ancestors, since a
// size change moves the chip's measured height. It is the typed setter for
// ChipSize (the embedded Button keeps SetSize for its own Size).
func (c *Chip) SetChipSize(sz ChipSize) {
	if c.ChipSize == sz {
		return
	}
	c.ChipSize = sz
	c.Repaint()
}

// pointInDelete reports whether absolute coord (x, y) falls in the
// trailing delete-X hit region.
func (c *Chip) pointInDelete(x, y int) bool {
	r := c.deleteRect()
	if r.W == 0 {
		return false
	}
	return x >= r.X && x < r.Right() && y >= r.Y && y < r.Bottom()
}

func (c *Chip) Measure(cs render.Constraints) render.Size {
	c.applyChipStyles()
	// The chip's height is dims().height, but Max.H is left unpinned: a
	// stretch row caps a child at Max.H and places it at the band's top
	// edge, so pinning it here would leave the chip 4px above the row's
	// centre beside a taller sibling. Leaving Max.H free lets the row
	// grant the full band, and Layout centres the chip in any taller
	// rect it is granted. A caller's own Max.H still wins — it caps
	// Layout's target height there.
	if bw := c.Base(); bw.Hints.Max.H == 0 || bw.Hints.Max.H == c.autoMaxH {
		bw.Hints.Max.H = 0
		c.autoMaxH = 0
	}
	// Width comes from the underlying Button/Label, which already accounts
	// for the leading icon, label text, and per-side padding — applyChipStyles
	// reserves the trailing delete affordance inside the right padding. Height
	// is fixed by the chip's size token, not the measured text height.
	//
	// A chip is a shrink-wrapped label with an ellipsis: forced narrower than
	// its content it ellipsises ("text" → "tex…") with the hover tooltip from
	// the shared overflow seam. So floor the
	// intrinsic min WIDTH at the natural content width (measured unconstrained,
	// so a tight parent can't feed back a pre-clipped width) — a squeezing
	// parent, e.g. a Tree column, then reads a min that keeps the label whole
	// instead of the fixed square set in NewChip. The min HEIGHT stays as-is so
	// a small chip can still shrink below the medium height. Width may still be
	// laid out wider than natural (a fixed / stretched chip).
	//
	// A min this chip set itself tracks the content both ways (a dropped ✕
	// shrinks it): it is lowered back to the prior floor before the natural
	// measure, which clamps to the current min. A caller's own min is kept.
	if c.shrinkToFit {
		// Shrink-to-fit: never raise Min.W to the natural width, so the chip
		// can give way in a stretch layout; its own floor (Space(6) or a
		// caller's smaller min) stays in force. Max.W tracks the natural
		// content width (floored at Min.W) so a stretch layout never grows
		// the chip past its text; on a relabel the cap follows the new width.
		// Lift a cap this chip wrote itself before measuring, mirroring the
		// autoMinW lowering above, so a longer label is not clamped to the
		// old cap. A caller's own Max.W (one that differs from autoMaxW) is
		// kept.
		if bw := c.Base(); c.autoMaxW > 0 && bw.Hints.Max.W == c.autoMaxW {
			bw.Hints.Max.W = 0
		}
		natural := c.Button.Measure(render.Constraints{}).W
		if bw := c.Base(); bw.Hints.Max.W == 0 || bw.Hints.Max.W == c.autoMaxW {
			cap := natural
			if cap < bw.Hints.Min.W {
				cap = bw.Hints.Min.W
			}
			bw.Hints.Max.W = cap
			c.autoMaxW = cap
		}
	} else {
		if bw := c.Base(); c.autoMinW > 0 && bw.Hints.Min.W == c.autoMinW {
			bw.Hints.Min.W = c.floorMinW
		}
		natural := c.Button.Measure(render.Constraints{}).W
		if bw := c.Base(); bw.Hints.Min.W < natural {
			// Never floor above an explicit Max (a fixed / stretched chip stays
			// capped — Min must not exceed Max, and that chip opted into clipping
			// its content to a pinned width). Only widen the min for the common
			// unbounded chip.
			if bw.Hints.Max.W == 0 || natural <= bw.Hints.Max.W {
				c.floorMinW = bw.Hints.Min.W
				bw.Hints.Min.W = natural
				c.autoMinW = natural
			}
		}
	}
	sz := c.Button.Measure(cs)
	return c.ClampToHints(render.Size{W: sz.W, H: c.dims().height}, cs)
}

func (c *Chip) Layout(r render.Rect) {
	c.applyChipStyles()
	// A stretch row grants the chip the full band, taller than its own
	// height; centre the chip in any taller rect it is granted instead
	// of hugging the top, so its frame lines up with the row's other
	// items. A caller's own Max.H caps the target height.
	wantH := c.dims().height
	if maxH := c.Base().Hints.Max.H; maxH > 0 && maxH < wantH && maxH != c.autoMaxH {
		wantH = maxH
	}
	if r.H > wantH {
		r.Y += (r.H - wantH) / 2
		r.H = wantH
	}
	c.Button.Layout(r)
}

func (c *Chip) Draw(s canvas.Surface) {
	c.applyChipStyles()
	c.Button.Draw(s)
	if c.Deletable {
		c.drawDeleteX(s)
	}
}

// applyChipStyles syncs the underlying Button's NormalStyle / HoverStyle
// / PressStyle and Label.IconName from the current chip fields. Called
// before every Measure / Layout / Draw so callers can mutate the public
// fields directly and see the change on the next frame (same as the
// historical Chip's behaviour).
func (c *Chip) applyChipStyles() {
	c.syncShape()
	// A name written to the embedded Button (IconName / SetIconName) is an
	// accepted spelling of Icon: adopt it when Icon is empty, before dims and
	// the style key read c.Icon, so one code path below sizes and draws it.
	if c.Icon == "" && c.Button.Label.IconName != "" {
		c.Icon = c.Button.Label.IconName
	}
	tok := theme.Active().Tokens
	d := c.dims()

	dFill, dText, dBorder := chipChrome(theme.Active(), c.Color, c.ChipVariant, c.Slot)
	fillCol := c.Fill.Or(dFill)
	textCol := c.TextColor.Or(dText)
	borderCol := c.BorderColor.Or(dBorder)
	// The neutral Default role's Filled / Soft body is a translucent OnSurface
	// wash (neutralWash). Its states add their state-layer opacity to the
	// wash's own on OnSurface: render.ApplyStateLayer over a translucent fill
	// would mix OnSurface into OnSurface and change nothing, and
	// HoverColor / PressedColor would shift the hue of a wash.
	neutral := c.Color == WidgetColorDefault && c.Fill.IsZero() &&
		(c.ChipVariant == ChipFilled || c.ChipVariant == ChipSoft)

	// Chip body: the corner radius is the pill shape role for every
	// variant. Button's sizedStyle memo derives
	// the pixel radius from the drawn size, so the chip leaves BorderRadius
	// unset below rather than baking bounds into the styles (which would
	// restyle and repaint on the first pass after every layout). A flat
	// contentPad is correct — the icon / ✕ sit clear of the rounded ends.
	// padRight reserves the trailing-✕ zone when Deletable (see padRight); the
	// same helpers feed deleteRect so the label style and the ✕ geometry agree.
	pad := render.Box{Left: c.padLeft(), Right: c.padRight()}

	// Runs before every Measure, Layout and Draw; restyling the Button
	// rebuilds its resolved styles and repaints it, so an unchanged chip
	// must not — or every chip re-rasterises, and dirties its ancestors,
	// several times a frame.
	key := chipStyleKey{
		theme: theme.Active(), color: c.Color, variant: c.ChipVariant, slot: c.Slot,
		fill: fillCol, text: textCol, border: borderCol, pad: pad,
		clickable: c.Clickable, disabled: !c.Enabled, checked: c.selected(), icon: c.Icon, dims: d,
		buttonVariant: c.Button.Variant,
	}
	if c.styled && c.styledFor == key {
		return
	}
	c.styledFor, c.styled = key, true

	switch c.ChipVariant {
	case ChipOutlined:
		// The 1dp outline is the resting signal, shared with the Button
		// outlined variant (outlinedRestingWidth) — a literal here would
		// also trip the single-active-signal gate, which requires the
		// checked state below to be fill-only.
		normal := &render.Style{
			BackgroundColor: &fillCol,
			BorderColor:     &borderCol,
			BorderWidth:     outlinedRestingWidth,
			TextColor:       &textCol,
			Padding:         pad,
		}
		c.Button.NormalStyle = normal
		if c.Clickable && c.Enabled {
			hover := *normal
			h := render.WithOpacity(borderCol, render.StateHoverOpacity)
			hover.BackgroundColor = &h
			c.Button.HoverStyle = &hover
			press := *normal
			p := render.WithOpacity(borderCol, render.StatePressedOpacity)
			press.BackgroundColor = &p
			c.Button.PressStyle = &press
		} else {
			c.Button.HoverStyle = normal
			c.Button.PressStyle = normal
		}
	default: // ChipFilled, ChipSoft, ChipLabel: a fill, no ring
		fill := fillCol
		normal := &render.Style{
			BackgroundColor: &fill,
			BorderColor:     &borderCol,
			TextColor:       &textCol,
			Padding:         pad,
		}
		c.Button.NormalStyle = normal
		if c.Clickable && c.Enabled {
			hoverFill := render.HoverColor(fill)
			pressFill := render.PressedColor(fill)
			if neutral {
				hoverFill = neutralWash(tok, render.StateHoverOpacity)
				pressFill = neutralWash(tok, render.StatePressedOpacity)
			}
			hover := *normal
			hover.BackgroundColor = &hoverFill
			c.Button.HoverStyle = &hover
			press := *normal
			press.BackgroundColor = &pressFill
			c.Button.PressStyle = &press
		} else {
			c.Button.HoverStyle = normal
			c.Button.PressStyle = normal
		}
	}

	// The selected state (a Checkable chip that is Checked) is fill-only, in
	// every variant: the role's saturated fill under its on-colour — the
	// Filled look, with the neutral Default role taking Primary / OnPrimary,
	// since a neutral selected chip would not read as selected — and no
	// outline, so a selected chip carries one active signal. The resting
	// outline above stays for the unchecked chip. Explicit Fill / TextColor
	// overrides still win. Hover / pressed are the Filled branch's
	// HoverColor / PressedColor of that fill.
	selFill, selText := chipSelectedTones(theme.Active(), c.Color)
	selFill = c.Fill.Or(selFill)
	selText = c.TextColor.Or(selText)
	selHover := render.HoverColor(selFill)
	selPress := render.PressedColor(selFill)
	c.Button.CheckedStyle = &render.Style{
		BackgroundColor: &selFill,
		TextColor:       &selText,
		BorderWidth:     0,
		Padding:         pad,
	}
	c.Button.CheckedHoverStyle = &render.Style{
		BackgroundColor: &selHover,
		TextColor:       &selText,
		BorderWidth:     0,
		Padding:         pad,
	}
	c.Button.CheckedPressStyle = &render.Style{
		BackgroundColor: &selPress,
		TextColor:       &selText,
		BorderWidth:     0,
		Padding:         pad,
	}

	c.Button.Label.IconName = ""
	c.Button.Label.Icon = nil
	c.Button.Label.IconTint = true
	// A selected chip leads with the check glyph in place of its own Icon
	// (the Material 3 filter chip); unselected, its Icon shows again. The
	// icon slot is the same size either way, so a chip with an Icon keeps its
	// label where it was, and one without grows by the slot (Measure reads
	// this same Label).
	if name := c.leadingIcon(); name != "" {
		c.Button.Label.Icon = theme.Active().ResolveIcon(name, d.iconSize)
	}
	c.Button.SetSize(theme.ButtonSizeMedium)
	c.Button.SetVariant(c.Button.Variant)
}

// drawDeleteX paints the trailing delete affordance — the shared inline "✕"
// glyph (see drawClearGlyph) plus its hover state-layer. Lives directly inside
// the chip's bounds (not as a child widget) so the hit region matches the
// visual; the glyph colour follows the chip's text colour.
func (c *Chip) drawDeleteX(s canvas.Surface) {
	fg := theme.Active().Tokens.OnSurface
	if st := c.Button.EffectiveStyle(); st != nil && st.TextColor != nil {
		fg = *st.TextColor
	}
	drawClearGlyph(s, c.deleteRect(), fg, c.hotDelete, !c.Enabled)
}

// chipChrome derives the resting fill / text / border from the chip's colour
// role, its variant and (Label only) its palette slot, read from theme th:
//   - Filled: the role's fill under its on-colour;
//   - Outlined: no body (the surface behind shows), border and text in the
//     role's On*Container shade — a status colour used as text or a border
//     is never the saturated role, which falls below contrast as text;
//   - Soft: the role's *Container fill under its On*Container ink;
//   - Label: palette slot slot's Soft fill under its Ink; wc is ignored.
//
// statusTones resolves the role. Its neutral Default role (the NewChip
// default) is an OnSurface wash at render.SoftContainerOpacity under
// OnSurface, so an unstyled chip reads as MUI's color="default" on any
// surface rather than a saturated Primary pill or an invisible SurfaceHigh
// one.
//
// The neutral outlined form's text is deliberately decoupled from its border:
// it keeps the muted Outline stroke but paints its label (and, via IconTint,
// its leading icon) in the fuller OnSurfaceVariant so it doesn't read
// half-disabled. Coloured roles keep text == border.
func chipChrome(th *theme.Theme, wc WidgetColor, variant ChipVariant, slot int) (fill, text, border color.RGBA) {
	t := th.Tokens
	if variant == ChipLabel {
		tone := th.CategoricalTone(slot)
		return tone.Soft, tone.Ink, color.RGBA{}
	}
	roleFill, on, soft, onSoft := statusTones(t, wc)
	switch variant {
	case ChipOutlined:
		border, text = onSoft, onSoft
		if wc == WidgetColorDefault {
			border, text = t.Outline, t.OnSurfaceVariant
		}
		// An outlined chip's body is the surface behind it, not a colour.
		return color.RGBA{}, text, border
	case ChipSoft:
		return soft, onSoft, color.RGBA{}
	default: // ChipFilled
		return roleFill, on, color.RGBA{}
	}
}

// chipSelectedTones is the selected chip's fill and on-colour for role wc:
// the role's Filled pair, except the neutral Default role, which takes
// Primary / OnPrimary — a neutral wash would not read as selected.
func chipSelectedTones(th *theme.Theme, wc WidgetColor) (fill, text color.RGBA) {
	if wc == WidgetColorDefault {
		return th.Tokens.Primary, th.Tokens.OnPrimary
	}
	fill, text, _ = chipChrome(th, wc, ChipFilled, 0)
	return fill, text
}

// selected reports whether the chip paints its selected state: it is
// Checkable and Checked.
func (c *Chip) selected() bool { return c.Checkable && c.Checked() }

// leadingIcon is the icon name the chip leads with: theme.IconCheck while
// selected, else its own Icon (empty for none).
func (c *Chip) leadingIcon() string {
	if c.selected() {
		return theme.IconCheck
	}
	return c.Icon
}

// SetChecked selects or deselects the chip and relayouts its ancestors, since
// selecting a chip without an Icon grows it by the check's icon slot. It
// shadows the embedded Button's SetChecked, which only restyles.
func (c *Chip) SetChecked(checked bool) {
	if c.Checked() == checked {
		return
	}
	c.Button.SetChecked(checked)
	c.Repaint()
}

// Checked reports whether the chip is selected. It restates the embedded
// Button's Checked so Chip declares the Checked/SetChecked pair itself, which
// is what the catalog's Checked field and garnish's widget schema bind to.
func (c *Chip) Checked() bool { return c.Button.Checked() }

// effFill, effTextColor and effBorderColor report the override when set and
// otherwise recover the derived colour as a token, so the property panel shows a
// concrete slot before anything is overridden.
func (c *Chip) effFill() theme.ColorValue {
	if !c.Fill.IsZero() {
		return c.Fill
	}
	fill, _, _ := chipChrome(theme.Active(), c.Color, c.ChipVariant, c.Slot)
	return theme.ColorValueForColor(fill)
}

func (c *Chip) effTextColor() theme.ColorValue {
	if !c.TextColor.IsZero() {
		return c.TextColor
	}
	_, text, _ := chipChrome(theme.Active(), c.Color, c.ChipVariant, c.Slot)
	return theme.ColorValueForColor(text)
}

func (c *Chip) effBorderColor() theme.ColorValue {
	if !c.BorderColor.IsZero() {
		return c.BorderColor
	}
	_, _, border := chipChrome(theme.Active(), c.Color, c.ChipVariant, c.Slot)
	return theme.ColorValueForColor(border)
}
