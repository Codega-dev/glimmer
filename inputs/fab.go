package inputs

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Extended FAB padding (Material 3 spec): 16dp leading edge to icon, 12dp icon-to-label
// gap, 20dp trailing label to edge.
const (
	fabExtLeadPadMult  = 4
	fabExtIconGapMult  = 3
	fabExtTrailPadMult = 5
	fabExtHMult        = 14 // Extended FAB height = same as FABSizeMedium
)

// FAB is a Floating Action Button — a circular or pill-shaped primary action
// affordance backed by an icon and an optional text label.
//
// FAB variants (mirrors MUI Fab `color` prop / Material 3 FAB container-color roles):
//   - FABSurface:   SurfaceHigh bg, Primary icon (default)
//   - FABPrimary:   Primary bg, OnPrimary icon
//   - FABSecondary: SecondaryContainer bg, OnSecondaryContainer icon
//   - FABTertiary:  TertiaryContainer bg, OnTertiaryContainer icon
//
// FAB sizes (mirrors MUI Fab `size` prop / Material 3 FAB size variants):
//   - FABSizeMedium: 56dp × 56dp (default)
//   - FABSizeSmall:  40dp × 40dp
//   - FABSizeLarge:  96dp × 96dp
//
// Corner shape is the Soft role: the radius scales continuously with the FAB's
// size (see theme.ShapeRadius), so each size gets a proportionate rounding
// without a per-size token mapping.
//
// Extended FAB: set via SetLabel — icon on the leading edge, label text on the
// trailing, fixed 56dp height (Soft corners, same role as the circular form).
//
// **invariant:** the resolved style cache (inherited from the embedded Button)
// is rebuilt on every FABVariant, FABSize, or Extended-state change; the
// BorderRadius in each state style matches the current configuration.
type FAB struct {
	*Button
	FABVariant theme.FABVariant
	FABSize    theme.FABSize
	extended   string // non-empty → Extended FAB mode (pill + text)
}

// NewFAB creates a FAB with the given icon. FABSurface + FABSizeMedium are the
// defaults. Call SetFABVariant, SetFABSize, or SetLabel to customise.
func NewFAB(id, iconName string) *FAB {
	f := &FAB{Button: NewButton(id, "")}
	f.Button.hugWidth = false
	// Pin the Button variant to Filled so the embedded Button keeps its
	// pre-default-change geometry (Filled's leading-icon trim): FAB paints
	// through styleFor, but applySize still reads Variant. Pixel-identical.
	f.Button.SetVariant(theme.ButtonFilled)
	// FAB uses the Soft shape role: the corner radius scales continuously with
	// the FAB's size (Small/Medium/Large/Extended) instead of the former
	// bespoke size→token mapping. The base Button derives the draw-time radius
	// from bounds; buildStyles seeds the same role from the intrinsic size so
	// the pre-layout style is already correct.
	f.SetShape(render.Soft)
	f.Button.IconName = iconName
	f.Button.styleFor = func(t *theme.Theme) buttonStyles {
		return f.buildStyles(t)
	}
	f.rebuildMinSize()
	f.Button.rebuildResolvedStyles()
	f.Button.applyVisualState()
	return f
}

// buildStyles derives per-state styles from the FABVariants color table and
// applies the correct BorderRadius for the current size and Extended state.
func (f *FAB) buildStyles(t *theme.Theme) buttonStyles {
	base := fabStylesForVariant(t.Tokens, f.FABVariant)
	radius := f.currentRadius(t)
	apply := func(s *render.Style) *render.Style {
		if s == nil {
			return nil
		}
		clone := *s
		clone.BorderRadius = radius
		return &clone
	}
	return buttonStyles{
		Normal:   apply(base.Normal),
		Hover:    apply(base.Hover),
		Pressed:  apply(base.Pressed),
		Disabled: apply(base.Disabled),
	}
}

// currentRadius resolves the Soft shape role from the FAB's intrinsic drawn
// size — the diameter for circular FABs, or the extended-FAB width × height for
// the pill-less rounded extended form. The base Button re-derives the same role
// from actual bounds at draw time; this seeds the pre-layout style.
func (f *FAB) currentRadius(*theme.Theme) int {
	w, h := f.diameter(), f.diameter()
	if f.extended != "" {
		w = f.Bounds().W
		if w <= 0 {
			w = fabExtH() // before layout; width is unknown, use the height as a floor
		}
		h = fabExtH()
	}
	return theme.ShapeRadius(f.Shape(), w, h)
}

func (f *FAB) diameter() int {
	switch f.FABSize {
	case theme.FABSizeSmall:
		return 40
	case theme.FABSizeLarge:
		return 96
	default:
		return 56
	}
}

// variantIconColor returns the Material 3-canonical icon colour for the
// current FAB variant. Used as the icon-colour default when the
// resolved style table doesn't carry an explicit TextColor.
func (f *FAB) variantIconColor() color.RGBA {
	tk := theme.Active().Tokens
	switch f.FABVariant {
	case theme.FABPrimary:
		return tk.OnPrimary
	default:
		return tk.Primary
	}
}

// resolvedIconSize maps each FAB size to the icon token that keeps the
// icon:container ratio roughly constant (~42%) across sizes: Small→IconUnitMd
// (20/40 = 50%), Medium→IconUnitLg (24/56 ≈ 43%), Large→IconUnitXL (40/96 ≈ 42%).
func (f *FAB) resolvedIconSize() int {
	tok := theme.Active().Tokens
	switch f.FABSize {
	case theme.FABSizeSmall:
		return tok.Space(theme.IconUnitMd)
	case theme.FABSizeLarge:
		return tok.Space(theme.IconUnitXL)
	default:
		return tok.Space(theme.IconUnitLg)
	}
}

func (f *FAB) rebuildMinSize() {
	if f.extended != "" {
		f.Button.SetMinSize(0, fabExtH())
	} else {
		d := f.diameter()
		f.Button.SetMinSize(d, d)
	}
}

// SetLabel switches to Extended FAB mode (non-empty text) or back to circular
// mode (empty string).
func (f *FAB) SetLabel(text string) {
	f.extended = text
	f.rebuildMinSize()
	f.Button.rebuildResolvedStyles()
	f.Button.applyVisualState()
	f.Repaint()
}

// ExtendedLabel returns the Extended FAB label, or "" in circular mode.
func (f *FAB) ExtendedLabel() string { return f.extended }

// SetFABVariant changes the color scheme and rebuilds styles.
func (f *FAB) SetFABVariant(v theme.FABVariant) {
	f.FABVariant = v
	f.Button.rebuildResolvedStyles()
	f.Button.applyVisualState()
}

// SetFABSize changes the size variant, updates min size, and rebuilds styles.
func (f *FAB) SetFABSize(s theme.FABSize) {
	f.FABSize = s
	f.rebuildMinSize()
	f.Button.rebuildResolvedStyles()
	f.Button.applyVisualState()
}

// UseCellVariant is a no-op: the FAB keeps the footprint its own FABSize
// chooses. Button's in-cell density shrink (a Medium button would fill the
// row and touch both dividers) does not describe a FAB, so the Tree's cell
// variant leaves it alone.
func (f *FAB) UseCellVariant() {}

func (f *FAB) Measure(c render.Constraints) render.Size {
	if f.extended != "" {
		iconSz := f.resolvedIconSize()
		textW := render.MeasureUITextWidth(f.extended)
		w := fabExtLeadPad() + iconSz + fabExtIconGap() + textW + fabExtTrailPad()
		return f.ClampToHints(render.Size{W: w, H: fabExtH()}, c)
	}
	d := f.diameter()
	return f.ClampToHints(render.Size{W: d, H: d}, c)
}

func (f *FAB) Draw(s canvas.Surface) {
	b := f.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	st := f.EffectiveStyle()
	if st != nil && st.Elevation > 0 {
		render.DrawElevationShadowRounded(s, b, st.BorderRadius, st.Elevation)
	}
	if st != nil {
		render.DrawBackgroundBorder(s, st, b)
	}

	iconSz := f.resolvedIconSize()
	var icon image.Image
	if f.IconName != "" {
		icon = theme.Active().ResolveIcon(f.IconName, iconSz)
	}

	// Default per the FAB variant. Material 3 / MUI both intend FABSurface
	// to render its icon in Primary so the action reads as the
	// primary affordance on a neutral surface; FABPrimary uses
	// OnPrimary because its background is already the solid Primary
	// colour. Only fall back to OnSurface when
	// neither the variant nor the resolved style produces a
	// usable colour — that path shouldn't fire in practice but
	// guards against a partial-theme regression.
	iconCol := f.variantIconColor()
	if st != nil && st.TextColor != nil {
		iconCol = *st.TextColor
	}

	drawIcon := func(x, y int) {
		if icon == nil {
			return
		}
		tint := color.RGBA{iconCol.R, iconCol.G, iconCol.B, 255}
		s.DrawImageRectTinted(icon, image.Rect(x, y, x+icon.Bounds().Dx(), y+icon.Bounds().Dy()), tint)
	}

	if f.extended != "" {
		// Extended FAB: icon flush to leading edge, label text to its right.
		iconH := iconSz
		iy := b.Y + (b.H-iconH)/2
		drawIcon(b.X+fabExtLeadPad(), iy)
		tb := f.extendedTextBox(icon)
		ty := tb.Y + (tb.H-render.UITextHeight)/2 + render.UITextBaseline
		render.DrawUIText(s, f.extended, tb.X, ty, iconCol)
	} else {
		// Circular/rounded-square: icon centered.
		if icon != nil {
			iw := icon.Bounds().Dx()
			ih := icon.Bounds().Dy()
			drawIcon(b.X+(b.W-iw)/2, b.Y+(b.H-ih)/2)
		}
	}
}

func fabExtLeadPad() int  { return theme.Active().Tokens.Space(fabExtLeadPadMult) }
func fabExtIconGap() int  { return theme.Active().Tokens.Space(fabExtIconGapMult) }
func fabExtTrailPad() int { return theme.Active().Tokens.Space(fabExtTrailPadMult) }
func fabExtH() int        { return theme.Active().Tokens.Space(fabExtHMult) }

// extendedTextBox is the rect an extended FAB lays its label out in: from past
// the leading pad and the icon (when one resolved) to the trailing pad, over
// the full height. Draw starts the label at its X and centres it vertically;
// PaintedText reports it.
func (f *FAB) extendedTextBox(icon image.Image) render.Rect {
	b := f.Bounds()
	x := b.X + fabExtLeadPad()
	if icon != nil {
		x += icon.Bounds().Dx() + fabExtIconGap()
	}
	return render.Rect{X: x, Y: b.Y, W: b.Right() - fabExtTrailPad() - x, H: b.H}
}
