package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// AvatarVariant selects the outline shape.
type AvatarVariant int

const (
	AvatarCircular AvatarVariant = iota
	AvatarRounded
	AvatarSquare
)

// Avatar shows a small portrait — initials, an icon, or both — inside a
// circular, rounded-square, or square frame.
//
// Variants supported (mirrors https://mui.com/material-ui/react-avatar/):
//   - Variant: Circular (default) / Rounded (8dp corners) / Square.
//   - Size: pixel diameter; defaults to 40 (MUI's avatar default).
//   - Label: initials (1–2 chars usually) painted centred when Icon is "" or
//     names no known glyph.
//   - Icon: material icon name painted centred when it resolves; an unknown
//     name yields to Label, and with no Label draws the missing-icon glyph.
//
// An icon Avatar doubles as MUI's "icon in a coloured frame" badge: set
// Icon + Variant, then SetStyle to override colours — Style().BackgroundColor
// is the frame fill, Style().TextColor the icon tint, and (Rounded only)
// Style().BorderRadius the corner radius. Those overrides round-trip through
// the host, so reach for an icon Avatar instead of hand-rolling a
// Container + icon Label.
//
// Image support (MUI's `src`) is deliberately omitted — glimmer has a
// separate Image widget; compose it inside a Container with Avatar styling
// if you need a photo.
//
// **invariant:** Either Label or Icon is rendered (not both): Icon wins when it resolves;
// an unresolved Icon yields to Label, and with no Label the missing-icon glyph is drawn.
type Avatar struct {
	*core.BaseWidget

	Label   string
	Icon    string
	Variant AvatarVariant
	Size    int

	// Fill and TextColor are the frame and the glyph, each zero for "follow
	// the derivation": Fill falls through to the label's stable hash tone (or
	// Primary), TextColor to whatever contrasts with the fill that resolved.
	//
	// Fill replaces a [4]uint8 quad that meant the same thing by convention —
	// zero alpha was "auto" — and could not be reached by a variant's
	// FieldOverrides, shown in the property panel, or bound to a token, so a colour
	// set there survived a theme change unchanged.
	Fill      theme.ColorValue
	TextColor theme.ColorValue

	// AutoColorOff disables the hash-from-label background and uses
	// Primary instead. Set this when you want every avatar in a
	// list to share the theme's Primary fill.
	AutoColorOff bool

	// Ring and RingUnits paint a separating ring INSIDE Size: the whole
	// avatar shape is filled with Ring (zero = the theme's Surface), then the
	// avatar's own fill is painted inset by tk.Space(RingUnits) on every side,
	// and the initials or icon are sized from that inner frame. RingUnits 0
	// (the default) draws no ring and renders exactly as an avatar without
	// these fields. An overlapping stack (AvatarGroup) sets both so each
	// circle reads as cut out of the one below.
	//
	// **invariant:** RingUnits 0 paints nothing for the ring; the drawn
	// pixels equal those of the same avatar with Ring unset.
	Ring      theme.ColorValue
	RingUnits float64

	// autoMin is the Hints.Min value this avatar set for itself last, so
	// syncMin can tell an owner's own SetMinSize apart from a stale value
	// the avatar wrote before a direct Size write.
	autoMin int
}

// avatarFill is the resting frame colour: the label's stable hash tone, so a
// row of avatars reads as distinct people, or Primary when there is no label to
// hash or the caller turned the autocolour off.
func avatarFill(t theme.Tokens, label string, autoColorOff bool) color.RGBA {
	if autoColorOff || label == "" {
		return t.Primary
	}
	return avatarLabelColor(t, label)
}

// avatarLabelColor is the colour a non-empty label picks from the hash tones:
// the frame fill of an avatar labelled label. It is the one place a label
// becomes that colour — the Kanban tile's colour stripe reads it too, so a
// value and an avatar with the same text share a colour.
func avatarLabelColor(t theme.Tokens, label string) color.RGBA {
	return avatarToneAt(t, hashLabel(label)).fill
}

// avatarFg is the glyph colour for a resolved fill. On the label's own hash
// tone it is that tone's ink (the palette Ink on a Soft tone, the Strong hue
// moved to 4.5:1 on a second-strength tone). On any other fill — the Primary
// fallback, or a Fill or Style override — it is whichever of OnPrimary and
// OnSurface has the higher WCAG contrast ratio against the fill (ties go to
// OnSurface): it takes the fill rather than deriving one because an override
// has to be contrasted against too, or a custom frame gets the default's
// foreground.
func avatarFg(t theme.Tokens, label string, autoColorOff bool, fill color.RGBA) color.RGBA {
	if !autoColorOff && label != "" {
		if tone := avatarToneAt(t, hashLabel(label)); tone.fill == fill {
			return tone.ink
		}
	}
	return avatarContrastFg(t, fill)
}

// avatarContrastFg is the glyph colour for a fill that is not a hash tone:
// whichever of OnPrimary and OnSurface has the higher WCAG contrast ratio
// against the fill, ties going to OnSurface.
func avatarContrastFg(t theme.Tokens, fill color.RGBA) color.RGBA {
	if contrastRatio(t.OnPrimary, fill) > contrastRatio(t.OnSurface, fill) {
		return t.OnPrimary
	}
	return t.OnSurface
}

// effFill and effTextColor report the override when set and otherwise recover
// the derived colour as a token, so the property panel shows a concrete, theme-bound
// slot before anything has been overridden.
func (a *Avatar) effFill() theme.ColorValue {
	if !a.Fill.IsZero() {
		return a.Fill
	}
	return theme.ColorValueForColor(avatarFill(theme.Active().Tokens, a.Label, a.AutoColorOff))
}

// effRing reports the ring colour: the override when set, else the Surface
// token the zero value means.
func (a *Avatar) effRing() theme.ColorValue {
	if !a.Ring.IsZero() {
		return a.Ring
	}
	return theme.TokenColor(theme.ColorSurface)
}

// ringPx is the ring width in pixels for a painted frame of side sz: zero
// when RingUnits is zero, and never more than leaves a 1px inner frame.
func (a *Avatar) ringPx(t theme.Tokens, sz int) int {
	if a.RingUnits <= 0 {
		return 0
	}
	px := t.Space(a.RingUnits)
	if max := (sz - 1) / 2; px > max {
		px = max
	}
	if px < 0 {
		px = 0
	}
	return px
}

// drawCaptionInitials paints the initials in the bold Caption role,
// centred in the inner frame of side sz at (ox, oy).
func (a *Avatar) drawCaptionInitials(layer canvas.Surface, ox, oy, sz int, fg color.RGBA) {
	attr := theme.UIText(theme.UITextStyleCaption)
	attr.Bold, attr.Weight = true, render.WeightBold
	h, ascent := render.RichTextMetrics(attr)
	tw := render.MeasureRichText(a.Label, attr)
	render.DrawRichStyledText(layer, a.Label, ox+(sz-tw)/2, oy+(sz-h)/2+ascent, fg, attr)
}

func (a *Avatar) effTextColor() theme.ColorValue {
	if !a.TextColor.IsZero() {
		return a.TextColor
	}
	tok := theme.Active().Tokens
	return theme.ColorValueForColor(avatarFg(tok, a.Label, a.AutoColorOff, a.Fill.Or(avatarFill(tok, a.Label, a.AutoColorOff))))
}

// avatarToneCount is the number of hash-from-label tones: the theme's ten
// categorical palette hues (theme.CategoricalTone) at two strengths.
//   - Tones 0-9 are slot k's Soft fill with its Ink — the same pair a label
//     tag of that slot paints.
//   - Tones 10-19 are slot k-10's Strong hue mixed into Surface at
//     render.SoftContainerOpacity (0.16) times avatarWashSecondLight (x3 =
//     0.48) in light or avatarWashSecondDark (x1 = 0.16) in dark, with the
//     Strong hue moved toward black (light) or white (dark) until it reads
//     render.TextContrastMin on that fill.
//
// Measured against the built-in themes (WCAG ratio against Surface, then
// initials on the tone): light Soft tones are 1.25-1.31:1 with Ink at
// >= 5.01:1, light second-strength tones 1.64-1.82:1 with ink at >= 4.51:1;
// dark Soft tones are 1.45-1.66:1 with Ink at >= 5.00:1, dark
// second-strength tones 1.30-1.42:1 with ink at >= 4.64:1. Plan 630 found
// that a deep second wash cannot meet 4.5:1 in dark with any token (0.48
// drops OnSurface to about 3.3:1), so the dark second strength stays lighter
// than the first.
const avatarToneCount = 2 * theme.CategoricalCount

// avatarWashSecondLight / avatarWashSecondDark are the second-strength
// multipliers of SoftContainerOpacity in light / dark.
const (
	avatarWashSecondLight = 3.0
	avatarWashSecondDark  = 1.0
)

// avatarTone is one hash-from-label tone: the frame fill and the initials
// ink drawn on it.
type avatarTone struct {
	fill, ink color.RGBA
}

// avatarToneAt derives hash tone k (0 <= k < avatarToneCount) from the
// tokens' categorical palette: tone k uses palette slot k mod
// CategoricalCount, Soft + Ink below CategoricalCount and the second
// strength from it on (see avatarToneCount).
func avatarToneAt(t theme.Tokens, k int) avatarTone {
	ct := t.CategoricalTone(k % theme.CategoricalCount)
	if k < theme.CategoricalCount {
		return avatarTone{fill: ct.Soft, ink: ct.Ink}
	}
	second := avatarWashSecondLight
	if theme.IsDarkGround(t) {
		second = avatarWashSecondDark
	}
	fill := render.MixRGB(t.Surface, ct.Strong, render.SoftContainerOpacity*second)
	ink := render.TowardContrast(ct.Strong, theme.CategoricalToward(t), render.TextContrastMin, fill)
	return avatarTone{fill: fill, ink: ink}
}

// avatarTones is the full set of hash-from-label tones, in hash order, so
// tests can check every tone the hash can reach.
func avatarTones(t theme.Tokens) [avatarToneCount]avatarTone {
	var out [avatarToneCount]avatarTone
	for k := range out {
		out[k] = avatarToneAt(t, k)
	}
	return out
}

// hashLabel folds a string into the avatarTones index range. Stable
// across runs so the same initials always yield the same colour.
func hashLabel(s string) int {
	h := uint32(2166136261)
	for _, r := range s {
		h = (h ^ uint32(r)) * 16777619
	}
	return int(h % uint32(avatarToneCount))
}

func NewAvatar(id, label string) *Avatar {
	a := &Avatar{
		BaseWidget: core.NewBaseWidget(id),
		Label:      label,
		Size:       40,
	}
	// An avatar is a fixed circle sized by Size; the intrinsic minimum is
	// derived from Size on every Measure/Layout (see syncMin), so a direct
	// Size write never leaves a stale minimum behind.
	return a
}

// SetSize sets the avatar's diameter in pixels, syncs the intrinsic minimum
// to match, and repaints. Size stays a plain field for generated Build() code
// that writes fields directly; Measure and Layout call syncMin so a direct
// Size write converges on the same minimum.
func (a *Avatar) SetSize(px int) {
	a.Size = px
	sz := a.effectiveSize()
	a.Hints.Min = render.Size{W: sz, H: sz}
	a.autoMin = sz
	a.Repaint()
}

// syncMin keeps the intrinsic minimum in step with effectiveSize() for direct
// Size writes: when the current minimum is zero (never set) or is the value
// this avatar set last time, it is rewritten to the current size. An owner's
// own SetMinSize is never overwritten.
func (a *Avatar) syncMin() {
	sz := a.effectiveSize()
	if (a.Hints.Min.W == 0 && a.Hints.Min.H == 0) ||
		(a.Hints.Min.W == a.autoMin && a.Hints.Min.H == a.autoMin) {
		a.Hints.Min = render.Size{W: sz, H: sz}
		a.autoMin = sz
	}
}

// SetLabel sets the initials/label text and repaints. Icon still takes
// precedence over Label when set. This is the uniform setter a data
// binding's value-sink writes through.
func (a *Avatar) SetLabel(s string) {
	a.Label = s
	a.Repaint()
}

func (a *Avatar) effectiveSize() int {
	if a.Size > 0 {
		return a.Size
	}
	return 40
}

func (a *Avatar) Measure(c render.Constraints) render.Size {
	a.syncMin()
	sz := a.effectiveSize()
	return a.ClampToHints(render.Size{W: sz, H: sz}, c)
}

func (a *Avatar) Layout(r render.Rect) {
	a.syncMin()
	// SetBounds dirties on a geometry change; no blanket repaint (hosts
	// re-run Layout every frame).
	a.SetBounds(r)
}

func (a *Avatar) Draw(s canvas.Surface) {
	tok := theme.Active().Tokens
	st := a.Style()
	ox, oy, sz, ring := a.frameGeom(tok)
	a.DrawCachedSelf(s, func(layer canvas.Surface) {
		// Local copies: the ring below insets them for the inner frame.
		ox, oy, sz := ox, oy, sz
		bounds := render.Rect{X: ox, Y: oy, W: sz, H: sz}

		// Radius per variant: Circular is the Pill role (a full circle, the
		// avatar's intrinsic identity), Rounded is a general rounded surface that
		// follows the theme's global Shape (ShapeInherit). Rounded still honours an
		// explicit Style().BorderRadius so Avatar can match a specific badge corner
		// radius. The shape follows Variant rather than a separate Shape knob, so
		// the host isn't given two competing corner controls.
		radius := 0
		switch a.Variant {
		case AvatarCircular:
			radius = theme.ShapeRadius(render.Pill, sz, sz)
		case AvatarRounded:
			radius = theme.ShapeRadius(render.ShapeInherit, sz, sz)
			if st != nil && st.BorderRadius > 0 {
				radius = st.BorderRadius
			}
		}

		// Resolve background. Priority: an explicit Style().BackgroundColor
		// (the host-round-trippable override — lets Avatar serve as the
		// reusable "icon in a coloured frame" badge), then the Fill field, then
		// the derivation.
		fillCol, fg := a.resolvedColors(tok)
		// The ring, when set, fills the whole shape in the ring colour; the
		// avatar's own frame and its content then live in the inset inner
		// frame. With no ring the inner frame is the whole frame, so the
		// paint below is exactly the ringless avatar's.
		if ring > 0 {
			render.DrawRoundedFilled(layer, bounds, radius, a.Ring.Or(tok.Surface))
			ox += ring
			oy += ring
			sz -= 2 * ring
			bounds = render.Rect{X: ox, Y: oy, W: sz, H: sz}
			if radius -= ring; radius < 0 {
				radius = 0
			}
		}
		render.DrawRoundedFilled(layer, bounds, radius, fillCol)

		// Foreground content. A resolving Icon wins over Label; an unknown Icon
		// yields to the initials, and with no Label draws the missing-icon
		// glyph through the seam. The default contrasts with whatever fill
		// resolved to, so an overridden frame gets a legible glyph rather
		// than the default's.
		if a.Icon != "" && theme.Active().KnownIcon(a.Icon) {
			iconSz := sz / 2
			if img := theme.Active().ResolveIcon(a.Icon, iconSz); img != nil {
				ix := ox + (sz-img.Bounds().Dx())/2
				iy := oy + (sz-img.Bounds().Dy())/2
				layer.DrawImageRectTinted(img,
					image.Rect(ix, iy, ix+img.Bounds().Dx(), iy+img.Bounds().Dy()),
					color.RGBA{fg.R, fg.G, fg.B, 255})
			}
		} else if a.Label != "" {
			// Centre the label horizontally; offset vertically by baseline.
			// Initials carry the avatar's identity — draw them bold so they hold
			// their own against the saturated fill, and measure bold so centring
			// stays exact.
			if ring > 0 && sz < 2*render.UITextHeight {
				// A small ringed avatar sits in an overlapping stack, the
				// next circle laid over its trailing edge: its inner frame
				// is under twice the Body line, so its initials read the
				// smaller Caption role (the same for every label) and stay
				// clear of that circle. A ringless avatar, or a ringed one
				// large enough, keeps the Body-size initials.
				a.drawCaptionInitials(layer, ox, oy, sz, fg)
			} else {
				tw := render.MeasureUITextWidthBold(a.Label)
				tx := ox + (sz-tw)/2
				ty := oy + (sz-render.UITextHeight)/2 + render.UITextBaseline
				render.DrawUITextBold(layer, a.Label, tx, ty, fg)
			}
		} else if a.Icon != "" {
			// Unknown Icon with no Label to yield to: the missing-icon
			// glyph, centred like an icon.
			iconSz := sz / 2
			if img := theme.Active().ResolveIcon(a.Icon, iconSz); img != nil {
				ix := ox + (sz-img.Bounds().Dx())/2
				iy := oy + (sz-img.Bounds().Dy())/2
				layer.DrawImageRectTinted(img,
					image.Rect(ix, iy, ix+img.Bounds().Dx(), iy+img.Bounds().Dy()),
					color.RGBA{fg.R, fg.G, fg.B, 255})
			}
		}
	})
}

// frameGeom returns the avatar's square frame in layer-local coordinates (its
// offset ox, oy and side sz) and the ring width inset from it. When the layout
// shrinks the bounds below the natural avatar size, the painted frame scales
// down to fit instead of letting the layer clip the bottom-right — content over
// chrome, at the cost of a smaller initial / icon glyph. Inside larger bounds
// (e.g. an AlignStretch row cell) the frame is centred: the layer is
// bounds-sized, so every painted coordinate is offset by the slack. Shared by
// Draw and PaintedText.
func (a *Avatar) frameGeom(tok theme.Tokens) (ox, oy, sz, ring int) {
	sz = a.effectiveSize()
	b := a.Bounds()
	if b.W > 0 && b.W < sz {
		sz = b.W
	}
	if b.H > 0 && b.H < sz {
		sz = b.H
	}
	if b.W > sz {
		ox = (b.W - sz) / 2
	}
	if b.H > sz {
		oy = (b.H - sz) / 2
	}
	return ox, oy, sz, a.ringPx(tok, sz)
}

// resolvedColors returns the frame fill and the foreground (initials / icon)
// colour Draw paints. Fill priority: an explicit Style().BackgroundColor (the
// host-round-trippable override — lets Avatar serve as the reusable "icon in a
// coloured frame" badge), then the Fill field, then the derivation. The
// foreground default contrasts with whatever fill resolved to, so an
// overridden frame gets a legible glyph rather than the default's.
func (a *Avatar) resolvedColors(tok theme.Tokens) (fill, fg color.RGBA) {
	st := a.Style()
	fill = a.Fill.Or(avatarFill(tok, a.Label, a.AutoColorOff))
	if st != nil && st.BackgroundColor != nil {
		fill = *st.BackgroundColor
	}
	fg = a.TextColor.Or(avatarFg(tok, a.Label, a.AutoColorOff, fill))
	if st != nil && st.TextColor != nil {
		fg = *st.TextColor
	}
	return fill, fg
}
