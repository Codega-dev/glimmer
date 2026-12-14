package inputs

import (
	"image"
	"image/color"
	"strconv"
	"unicode/utf8"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// BadgeVariant picks the visual: a small dot ("something is here") or a
// numeric pill ("3 unread").
type BadgeVariant int

const (
	BadgeDot   BadgeVariant = iota // small filled circle, no text
	BadgeCount                     // pill with the count
)

// Default geometry — overridable via SetSize. The count is the Material 3
// large badge (16px); the dot is the Material 3 small badge (6px). The dot
// renders via render.DrawFilledCircle (true distance check + AA rim) so
// it stays round at this size — the rounded-rect rasterizer collapses
// to a blobby square when the corner radius equals the box's half-extent.
// The count uses the one-point-smaller UI face (render.UIFaceSmall) so
// the digit reads as a subscript next to the host label rather than
// competing with it for weight.
const (
	defaultDotSizeMult   = 1.5  // diameter of the dot variant
	defaultCountHMult    = 4    // pill height for the count variant: the Material 3 large badge, 16dp
	defaultCountPadXMult = 0.75 // horizontal padding inside the count pill
)

// Badge is a small status indicator anchored to a host widget. It paints
// its own visual; the host (TabView, icon button, etc.) decides where to
// place it relative to its own bounds. Inspired by MUI Badge — supports a
// Dot variant (binary) and a Count variant (numeric, hides on zero).
//
// Setting Icon switches the badge to icon mode: it paints the named
// semantic glyph (resolved through theme.IconProvider) tinted with the
// badge's Fill instead of the dot / count shape. An icon differs in shape, not only hue, so a status stays
// legible to a colour-blind reader — pair Icon with Fill conditions (e.g.
// status eq running → check_circle + success tone, eq failing → warning +
// error tone) and one badge covers every state of a roster row.
//
// **invariant:** when Variant == BadgeCount and Count == 0, Draw paints
// nothing — matching MUI Badge's invisible-on-zero behavior. SetVisible
// can override this either way.
// **invariant:** Color() resolves to Tokens.Primary for BadgeDot and
// Tokens.Error for BadgeCount when nil — the typical Material 3 defaults. Callers
// wanting a different tone (e.g. an Error dot for an unsaved-file mark)
// call SetColor.
// **invariant:** when Icon != "", Draw paints the resolved glyph tinted
// with resolveColor and ignores Variant / Count — icon mode is orthogonal,
// so conditions can swap shape (Icon) and tone (Fill) independently.
type Badge struct {
	*core.BaseWidget

	Variant BadgeVariant
	Count   int // for BadgeCount; 0 hides the pill
	Max     int // optional cap; 0 = no cap. "Max+" if Count > Max.

	// Icon is a semantic icon name (e.g. theme.IconWarning) painted tinted
	// with the badge Fill instead of the dot / count shape. Empty means
	// dot / count behaviour. It is a catalog FieldIcon, so conditions can
	// drive it per state alongside Fill.
	Icon string

	// iconSize overrides the raster size (px, square) of Icon. Zero uses
	// the dense-row icon multiple (theme.IconUnitSm), so a status glyph
	// reads at table density without per-instance tuning.
	iconSize int

	// updatePub is published once per frame from Update — a
	// data-binding value-sink drains its async source's Poll here (mirrors
	// Label). Subscribe via SubscribeUpdate. No subscribers is a no-op.
	updatePub core.Publisher[struct{}]

	// Fill is the dot / pill colour, zero for "follow the variant" — Primary
	// for a dot, Error for a count. It replaces a *color.RGBA that meant the
	// same thing by nil-ness but could not be reached by a variant's
	// FieldOverrides, nor bound to a token, so a colour set there survived a
	// theme change unchanged.
	Fill theme.ColorValue

	// TextColor colors the Count variant's digits; zero follows OnError.
	// Only the count variant paints text — dot and icon modes never read
	// it. A catalog FieldColor, conditionable like the rest.
	TextColor theme.ColorValue

	dotSize int
	countH  int
}

// badgeFill is the resting colour of the indicator. A dot is the "something is
// here" mark, so it takes the theme's attention colour, as MUI Badge does; a
// count typically surfaces an unread or alert total, so it takes Error.
func badgeFill(t theme.Tokens, variant BadgeVariant) color.RGBA {
	if variant == BadgeDot {
		return t.Primary
	}
	return t.Error
}

// effFill reports the override when set, else recovers the variant-derived
// colour as a token so the property panel shows a concrete slot.
func (b *Badge) effFill() theme.ColorValue {
	if !b.Fill.IsZero() {
		return b.Fill
	}
	return theme.ColorValueForColor(badgeFill(theme.Active().Tokens, b.Variant))
}

// effTextColor reports the count-digit colour: the property panel style override
// first, then TextColor, else OnError recovered as a token.
func (b *Badge) effTextColor() theme.ColorValue {
	if s := b.Style(); s != nil && s.TextColor != nil {
		return theme.ColorValueForColor(*s.TextColor)
	}
	if !b.TextColor.IsZero() {
		return b.TextColor
	}
	return theme.ColorValueForColor(theme.Active().Tokens.OnError)
}

// Update publishes once per frame so a bound Badge drains its source's Poll on
// the UI goroutine. No subscribers is a no-op.
func (b *Badge) Update() {
	b.updatePub.Publish(struct{}{})
}

// SubscribeUpdate registers fn to fire once per frame from Update (the
// per-frame poll hook a data binding uses). Returns a handle that
// unsubscribes fn when called.
func (b *Badge) SubscribeUpdate(fn func()) func() {
	return b.updatePub.Subscribe(func(struct{}) { fn() })
}

// NewBadge constructs a Badge in Dot mode by default. Toggle to BadgeCount
// via SetCount or by writing the Variant + Count fields directly.
func NewBadge(id string) *Badge {
	b := &Badge{
		BaseWidget: core.NewBaseWidget(id),
		Variant:    BadgeDot,
		dotSize:    defaultDotSize(),
		countH:     defaultCountH(),
	}
	b.SetShape(render.Pill)
	return b
}

// SetCount switches the badge to BadgeCount with the given value and
// repaints. Pass 0 to hide via the BadgeCount-zero invariant.
func (b *Badge) SetCount(n int) {
	b.Variant = BadgeCount
	b.Count = n
	b.RepaintSelf()
}

// SetDot switches the badge to BadgeDot and repaints.
func (b *Badge) SetDot() {
	b.Variant = BadgeDot
	b.RepaintSelf()
}

// SetIconSize overrides the raster size (px, square) of the Icon glyph.
// Pass 0 to keep the current size.
func (b *Badge) SetIconSize(px int) {
	if px > 0 {
		b.iconSize = px
	}
	b.Repaint()
}

// iconPx is the size (px) the Icon glyph resolves at: the override when
// set, else the dense-row icon multiple so a status glyph reads at table
// density.
func (b *Badge) iconPx() int {
	if b.iconSize > 0 {
		return b.iconSize
	}
	return theme.Active().Tokens.Space(theme.IconUnitSm)
}

// resolveIcon returns the Icon glyph rasterised at iconPx through the theme
// seam (an unknown name draws the missing-icon glyph), or nil when no icon
// is set or no provider is installed.
func (b *Badge) resolveIcon() image.Image {
	if b.Icon == "" {
		return nil
	}
	return theme.Active().ResolveIcon(b.Icon, b.iconPx())
}

// Color returns the explicit color override resolved against the active theme,
// or nil when the variant default applies. It is the pointer-shaped view of
// Fill that predates the style-field model, kept because badgelayer and the
// shot suites read it; new code sets Fill.
func (b *Badge) Color() *color.RGBA {
	if b.Fill.IsZero() {
		return nil
	}
	c := b.Fill.Resolve(theme.Active().Tokens)
	return &c
}

// SetColor sets an explicit color override and repaints. The colour is stored
// as a literal ColorValue, so a caller that wants it to follow the theme
// assigns a token to Fill instead.
func (b *Badge) SetColor(c color.RGBA) {
	b.Fill = theme.LiteralColor(c)
	b.RepaintSelf()
}

// SetSize overrides the dot diameter and the count pill height. Pass 0 for
// either to keep the default.
func (b *Badge) SetSize(dotPx, countHPx int) {
	if dotPx > 0 {
		b.dotSize = dotPx
	}
	if countHPx > 0 {
		b.countH = countHPx
	}
	b.Repaint()
}

func (b *Badge) Measure(c render.Constraints) render.Size {
	return b.ClampToHints(b.naturalSize(), c)
}

func (b *Badge) Layout(r render.Rect) {
	b.SetBounds(r)
}

// naturalSize returns the badge's intrinsic size for its current variant
// and count. For BadgeCount with hidden state (count == 0), reports a
// zero size so layouts ignore it. In icon mode the size is the square
// glyph box.
//
// **invariant:** a count of one glyph is a circle (W == H == countH) whenever
// the glyph fits inside it; the horizontal padding only widens a multi-glyph
// count into a pill. The small face is the theme's Label role, so a digit's
// advance moves with BaseFontSize; the single-digit shape does not.
func (b *Badge) naturalSize() render.Size {
	if !b.shouldDraw() {
		return render.Size{}
	}
	if b.Icon != "" {
		px := b.iconPx()
		return render.Size{W: px, H: px}
	}
	if b.Variant == BadgeDot {
		return render.Size{W: b.dotSize, H: b.dotSize}
	}
	text := b.countText()
	inkW := render.MeasureUITextWidthSmall(text)
	w := inkW + 2*defaultCountPadX()
	if w < b.countH || (utf8.RuneCountInString(text) == 1 && inkW < b.countH) {
		w = b.countH // keep small counts squarish; a lone digit stays a circle
	}
	return render.Size{W: w, H: b.countH}
}

// NaturalSize exposes the intrinsic size for hosts that need to position
// the badge relative to their own bounds (e.g. TabView's button corners).
func (b *Badge) NaturalSize() render.Size { return b.naturalSize() }

// shouldDraw centralises the BadgeCount-zero invariant + Visible check.
// Icon mode ignores the count hiding — a status glyph shows whenever the
// widget is visible.
func (b *Badge) shouldDraw() bool {
	if !b.IsVisible() {
		return false
	}
	if b.Icon != "" {
		return true
	}
	if b.Variant == BadgeCount && b.Count == 0 {
		return false
	}
	return true
}

func (b *Badge) countText() string {
	if b.Max > 0 && b.Count > b.Max {
		return strconv.Itoa(b.Max) + "+"
	}
	return strconv.Itoa(b.Count)
}

func (b *Badge) resolveColor() color.RGBA {
	// Style().BackgroundColor is set by the host's "Background" style
	// field and takes highest precedence so the host can override the
	// dot/pill color without touching the Color field.
	if s := b.Style(); s != nil && s.BackgroundColor != nil {
		return *s.BackgroundColor
	}
	return b.Fill.Or(badgeFill(theme.Active().Tokens, b.Variant))
}

func (b *Badge) Draw(s canvas.Surface) {
	if !b.shouldDraw() || b.Bounds().IsEmpty() {
		return
	}
	col := b.resolveColor()
	bounds := b.Bounds()
	nat := b.naturalSize()
	if b.Icon != "" {
		// Icon mode: a provider glyph is a white-with-alpha mask by
		// contract (icons.Set forces RGB=A), so tint it with the badge
		// Fill like Label tints IconName with its text colour. Centre
		// the glyph in bounds; an unknown name draws the missing-icon
		// glyph through the theme seam.
		img := b.resolveIcon()
		if img == nil {
			return
		}
		iw, ih := img.Bounds().Dx(), img.Bounds().Dy()
		x := bounds.X + (bounds.W-iw)/2
		y := bounds.Y + (bounds.H-ih)/2
		dst := image.Rect(x, y, x+iw, y+ih)
		s.DrawImageRectTinted(img, dst, color.RGBA{R: col.R, G: col.G, B: col.B, A: 0xff})
		return
	}
	if b.Variant == BadgeDot {
		// True filled circle (centre-distance + AA rim) — the rounded-rect
		// rasterizer would degenerate to a blobby square at this scale
		// because the corner-circle centres collapse onto one pixel when
		// radius == half-extent.
		// Pin to the top of bounds: the dot sits at y=0 within the cell
		// regardless of how tall the parent made the allocation.
		r := float64(nat.W) / 2
		cx := float64(bounds.X) + float64(bounds.W)/2
		cy := float64(bounds.Y) + r
		render.DrawFilledCircle(s, cx, cy, r, col)
		return
	}
	// Count variant — pill with centred digits, or a true filled circle
	// when the natural size is square (single digit). The square case is
	// the common one ("3", "7") and previously rasterized as a blobby
	// square for the same reason BadgeDot did before the DrawFilledCircle
	// fix; route those through the AA circle path. Wider counts
	// ("12", "99+") stay on the rounded-pill path.
	// Pin the pill to the top of its allocated bounds.
	pill := b.countPillRect()
	if nat.W == nat.H {
		cx := float64(pill.X) + float64(pill.W)/2
		cy := float64(pill.Y) + float64(pill.H)/2
		render.DrawFilledCircle(s, cx, cy, float64(pill.W)/2, col)
	} else {
		render.DrawRoundedFilled(s, pill, theme.ShapeRadius(b.Shape(), pill.W, pill.H), col)
	}
	text := b.countText()
	// Centre digits by advance (horizontal) and cap height (vertical).
	// Digits have no descender, so the face's nominal ascent/descent would
	// sit them visually low; placing the baseline so the cap box is centred
	// lands them optically centred. (Was BoundString ink bounds under the
	// old x/image faces; cap height is the GoTextFace equivalent for digits.)
	inkW := render.MeasureUITextWidthSmall(text)
	capH := render.UICapHeightSmall()
	tx := pill.X + (pill.W-inkW)/2
	ty := pill.Y + (pill.H+capH)/2 // baseline: cap box [ty-capH, ty] centred in the pill
	textCol := b.effTextColor().Resolve(theme.Active().Tokens)
	render.DrawUITextSmall(s, text, tx, ty, textCol)
}

func defaultDotSize() int   { return theme.Active().Tokens.Space(defaultDotSizeMult) }
func defaultCountH() int    { return theme.Active().Tokens.Space(defaultCountHMult) }
func defaultCountPadX() int { return theme.Active().Tokens.Space(defaultCountPadXMult) }

// countPillRect is the pill a Count badge paints its digits in: the full width
// of its bounds at the natural height, pinned to the top. Shared by Draw and
// PaintedText.
func (b *Badge) countPillRect() render.Rect {
	bounds := b.Bounds()
	return render.Rect{X: bounds.X, Y: bounds.Y, W: bounds.W, H: b.naturalSize().H}
}
