package render

import (
	"image"
	"image/color"
)

// BackgroundFit selects how a Style's BackgroundImage is scaled into the
// painted rect. Mirrors the inputs.Image fit vocabulary so the two read the
// same way; the zero value is BackgroundCover (the common "fill the surface"
// case).
type BackgroundFit int

const (
	// BackgroundCover scales the image to cover the whole rect, cropping the
	// overflow on the longer axis (CSS background-size: cover).
	BackgroundCover BackgroundFit = iota
	// BackgroundContain scales the image to fit entirely inside the rect,
	// letterboxing the shorter axis (CSS background-size: contain).
	BackgroundContain
	// BackgroundStretch distorts the image to exactly fill the rect.
	BackgroundStretch
	// BackgroundTile repeats the image at its natural size across the rect.
	BackgroundTile
)

// Style holds visual configuration for a widget. Fields are pointers so nil
// means "inherit".
type Style struct {
	BackgroundColor    *color.RGBA
	BackgroundGradient *Gradient
	// BackgroundImage, when non-nil, paints an image over the background fill
	// (color/gradient still show through transparent pixels), clipped to the
	// widget's rounded shape. It is the resolved, decoded image; the path it
	// was loaded from is a consumer concern (e.g. the host style props), kept
	// out of render so this layer stays below image loading.
	BackgroundImage    image.Image
	BackgroundImageFit BackgroundFit
	TextColor          *color.RGBA
	// StackedLabelColor, when set, tints the label text of an icon-above
	// (stacked) layout independently of TextColor, which stays on the icon. The
	// nav-rail cell uses this: the icon sits inside a selected pill (TextColor =
	// OnSurface) while the label sits on the bare rail below it and
	// wants a neutral tone (OnSurface / OnSurfaceVariant). nil = label follows
	// TextColor as usual.
	StackedLabelColor *color.RGBA
	Padding           Box
	Margin            Box
	BorderWidth       int
	BorderColor       *color.RGBA
	BorderRadius      int
	// Per-corner overrides. When any is nonzero, all four are used and
	// BorderRadius is ignored. Zero means a sharp corner for that position.
	BorderRadiusTL int
	BorderRadiusTR int
	BorderRadiusBL int
	BorderRadiusBR int
	// Elevation is the Material 3 elevation level (0–5). When > 0 a shadow is drawn
	// behind the widget's background. 0 = no shadow (flat surface).
	Elevation int

	// Token bindings. When non-empty, the matching color field is a live
	// reference to a theme token (a theme.ColorRef like "token:Theme/Primary")
	// rather than a fixed literal: core.BaseWidget.SetStyle resolves it into the
	// literal field above and re-resolves it on a theme change. The drawing layer
	// ignores these strings entirely — it always paints the resolved literal — so
	// render stays below theme and never resolves a token itself.
	BackgroundColorToken string
	TextColorToken       string
	BorderColorToken     string
	GradientStartToken   string
	GradientEndToken     string

	// Padding/Margin side tokens. A non-empty side is a live spacing value
	// ("space:3" or a raw "12") that core.BaseWidget.SetStyle resolves into the
	// matching Padding/Margin side and re-resolves on a theme change. As with the
	// colour tokens, the drawing layer ignores these — it paints the resolved Box —
	// so render stays below theme.
	PaddingTokens BoxTokens
	MarginTokens  BoxTokens
}

// BoxTokens carries a per-side spacing reference for Style.PaddingTokens /
// MarginTokens. An empty side keeps whatever literal is already in the matching Box
// side, exactly as an empty *ColorToken keeps the literal colour.
type BoxTokens struct{ Left, Top, Right, Bottom string }

// effectiveCorners returns (tl, tr, bl, br) for rendering. If any per-corner
// field is nonzero the four per-corner values are returned; otherwise the
// uniform BorderRadius is distributed to all four.
func (s *Style) effectiveCorners() (tl, tr, bl, br int) {
	if s.BorderRadiusTL|s.BorderRadiusTR|s.BorderRadiusBL|s.BorderRadiusBR != 0 {
		return s.BorderRadiusTL, s.BorderRadiusTR, s.BorderRadiusBL, s.BorderRadiusBR
	}
	r := s.BorderRadius
	return r, r, r, r
}

func NewDefaultStyle() *Style {
	return &Style{
		BackgroundColor: &color.RGBA{R: 0x00, G: 0x00, B: 0x00, A: 0x00},
		TextColor:       &color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
	}
}

// CloneForWrite implements a shallow copy-on-write helper; callers should
// assign the result back.
func (s *Style) CloneForWrite() *Style {
	if s == nil {
		return NewDefaultStyle()
	}
	copy := *s
	return &copy
}

// GradientStop is one colour stop in a multi-stop gradient.
type GradientStop struct {
	Offset float64
	Color  color.RGBA
}

// Gradient describes a simple linear gradient from Start to End.
type Gradient struct {
	Start color.RGBA
	End   color.RGBA
	// Direction: "vertical" (default) or "horizontal"
	Direction string
	// Stops, when non-empty, makes this a multi-stop angled gradient: Stops
	// are interpolated along the gradient line at Angle and Start, End,
	// Direction and the style's GradientStartToken/GradientEndToken have no
	// effect. When empty the gradient is the two-stop shorthand
	// [Start@0, End@1] (vertical = 180, horizontal = 90) painted exactly as
	// before.
	Stops []GradientStop
	// Angle is the gradient angle in degrees, CSS convention: 0 = to top,
	// 90 = to right, 180 = to bottom. Used only when Stops is non-empty.
	Angle float64
}

// Fill is a surface paint: a solid Color, a Gradient (when Gradient != nil), or
// an Image (when Image != nil). It mirrors a CSS background — a widget
// background is a fill — e.g. the value a GradientEditor assembles, what a
// background chooser emits, and a Style's background. Precedence when more than
// one is set: Image over Gradient over Color. ImagePath carries the source the
// image was loaded from so a consumer can persist it (render itself only paints
// the resolved Image).
type Fill struct {
	Color     color.RGBA
	Gradient  *Gradient
	Image     image.Image
	ImagePath string
	ImageFit  BackgroundFit
}

// IsGradient reports whether the fill paints a gradient rather than a solid.
func (f Fill) IsGradient() bool { return f.Gradient != nil }

// IsImage reports whether the fill paints an image.
func (f Fill) IsImage() bool { return f.Image != nil }

// ApplyTo writes the fill into a Style's background fields, clearing the others
// so only one paint kind is active (Image over Gradient over Color). An image
// fill keeps its color as the backdrop behind transparent pixels.
func (f Fill) ApplyTo(s *Style) {
	if f.Image != nil {
		s.BackgroundImage = f.Image
		s.BackgroundImageFit = f.ImageFit
		c := f.Color
		s.BackgroundColor = &c
		s.BackgroundGradient = nil
		return
	}
	s.BackgroundImage = nil
	if f.Gradient != nil {
		g := *f.Gradient
		s.BackgroundGradient = &g
		s.BackgroundColor = nil
		return
	}
	c := f.Color
	s.BackgroundColor = &c
	s.BackgroundGradient = nil
}

// StyleOrDefault returns a non-nil Style pointer for safe reads.
func StyleOrDefault(s *Style) *Style {
	if s == nil {
		return NewDefaultStyle()
	}
	return s
}

// StylePaintKey is the part of a Style that DrawBackgroundBorder paints from,
// captured by value. Two styles with equal keys paint identical backgrounds,
// whatever their pointers — which is what a raster cache of a background needs,
// since widgets often rebuild an equal Style (and so a new pointer) per frame.
type StylePaintKey struct {
	Background, Border       color.RGBA
	HasBackground, HasBorder bool
	HasGradient              bool
	// Gradient is a canonical, comparable key for the gradient (empty when
	// HasGradient is false). Stored as a string because render.Gradient now
	// carries a slice (Stops) and is therefore not comparable, while
	// StylePaintKey must stay usable as a map key by chrome caches.
	Gradient                 string
	Image                    image.Image
	Fit                      BackgroundFit
	BorderWidth              int
	TL, TR, BL, BR           int
}

// PaintKey returns s's StylePaintKey; a nil style yields the zero key, which
// paints nothing.
func (s *Style) PaintKey() StylePaintKey {
	if s == nil {
		return StylePaintKey{}
	}
	k := StylePaintKey{Image: s.BackgroundImage, Fit: s.BackgroundImageFit, BorderWidth: s.BorderWidth}
	if s.BackgroundColor != nil {
		k.Background, k.HasBackground = *s.BackgroundColor, true
	}
	if s.BorderColor != nil {
		k.Border, k.HasBorder = *s.BorderColor, true
	}
	if s.BackgroundGradient != nil {
		k.HasGradient = true
		k.Gradient = gradientPaintKey(*s.BackgroundGradient)
	}
	k.TL, k.TR, k.BL, k.BR = s.effectiveCorners()
	return k
}
