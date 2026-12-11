package inputs

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// SkeletonVariant selects the placeholder shape.
type SkeletonVariant int

const (
	SkeletonText        SkeletonVariant = iota // single-line text placeholder
	SkeletonRectangular                        // rectangular block
	SkeletonRounded                            // rounded rectangle
	SkeletonCircular                           // circle (e.g. avatar)
)

// SkeletonAnimation selects the shimmer style. Mirrors MUI's `animation`.
type SkeletonAnimation int

const (
	SkeletonAnimationPulse SkeletonAnimation = iota
	SkeletonAnimationWave
	SkeletonAnimationNone
)

// Skeleton is a loading-state placeholder used while the real widget's
// content is fetching.
//
// Variants supported (mirrors https://mui.com/material-ui/react-skeleton/):
//   - Variant: Text (default) / Rectangular / Rounded / Circular.
//   - Animation: Pulse (default) / Wave / None.
//   - Width / Height: explicit pixel size. 0 → fill the constraint axis.
//     WidthUnits / HeightUnits size the axes as Space multiples instead; a
//     positive unit value wins over its pixel field on that axis.
//
// **invariant:** when Animation is None the skeleton renders a constant-
// opacity grey; otherwise tick advances each Update() and the draw colour
// modulates accordingly.
type Skeleton struct {
	*core.BaseWidget

	Variant   SkeletonVariant
	Animation SkeletonAnimation
	Width     int
	Height    int

	// WidthUnits / HeightUnits give the size as a multiple of the theme's
	// Space unit (pixels = theme.Active().Tokens.Space(units)). A value above
	// 0 wins over Width / Height on that axis; 0 leaves Width / Height in
	// charge.
	WidthUnits  float64
	HeightUnits float64

	// Fill is the colour the shimmer modulates, zero for "follow the theme".
	// It sets the TINT, not the opacity: the animation band still applies on
	// top, so an overridden skeleton pulses the way every other one does
	// instead of becoming a flat block of whatever colour was set.
	Fill theme.ColorValue

	tick int
}

// skeletonBase is the colour a placeholder is a faded version of. The opacity
// band that makes it read as a placeholder rather than as content is applied
// over it at the draw site, and is a theme token in its own right.
func skeletonBase(t theme.Tokens) color.RGBA { return t.OnSurface }

// effFill reports the override when set, else recovers the derived colour as a
// token so the property panel shows a concrete slot.
func (s *Skeleton) effFill() theme.ColorValue {
	if !s.Fill.IsZero() {
		return s.Fill
	}
	return theme.ColorValueForColor(skeletonBase(theme.Active().Tokens))
}

func NewSkeleton(id string) *Skeleton {
	s := &Skeleton{
		BaseWidget: core.NewBaseWidget(id),
	}
	return s
}

// Update advances the animation tick used by Pulse / Wave variants.
func (s *Skeleton) Update() {
	if s.Animation == SkeletonAnimationNone || !core.Shown(s) {
		return
	}
	s.tick++
	s.RepaintSelf()
}

func (s *Skeleton) Measure(c render.Constraints) render.Size {
	w := s.Width
	h := s.Height
	if s.WidthUnits > 0 {
		w = theme.Active().Tokens.Space(s.WidthUnits)
	}
	if s.HeightUnits > 0 {
		h = theme.Active().Tokens.Space(s.HeightUnits)
	}
	switch s.Variant {
	case SkeletonText:
		if h <= 0 {
			h = render.UITextHeight
		}
		if w <= 0 {
			w = 120
		}
	case SkeletonCircular:
		if h <= 0 {
			h = 40
		}
		if w <= 0 {
			w = h
		}
	default:
		if h <= 0 {
			h = 60
		}
		if w <= 0 {
			w = 200
		}
	}
	return s.ClampToHints(render.Size{W: w, H: h}, c)
}

func (s *Skeleton) Layout(r render.Rect) {
	// SetBounds dirties on a geometry change; no blanket repaint (hosts
	// re-run Layout every frame).
	s.SetBounds(r)
}

func (s *Skeleton) Draw(surf canvas.Surface) {
	tok := theme.Active().Tokens
	// MUI's Skeleton paints `alpha(text.primary, 0.11)`; that reads reliably
	// in a browser but washes out at small PNG scales. The resting fill sits
	// at the mean of the theme's Skeleton opacity band so it stays clearly a
	// placeholder while remaining lighter than real content.
	base := s.Fill.Or(skeletonBase(tok))
	restOpacity := (tok.SkeletonOpacityMin + tok.SkeletonOpacityMax) / 2
	baseCol := render.WithOpacity(base, restOpacity)
	col := baseCol

	// Pulse: oscillate opacity across the theme's Skeleton band so even the
	// dimmest frame keeps a legible floor (SkeletonOpacityMin).
	if s.Animation == SkeletonAnimationPulse {
		phase := float64(s.tick%60) / 60.0
		t := phase * 2
		if t > 1 {
			t = 2 - t
		}
		col = render.WithOpacity(base, tok.SkeletonOpacityMin+(tok.SkeletonOpacityMax-tok.SkeletonOpacityMin)*t)
	}

	s.DrawCachedSelf(surf, func(layer canvas.Surface) {
		b := render.Rect{X: 0, Y: 0, W: s.Bounds().W, H: s.Bounds().H}
		var radius int
		switch s.Variant {
		case SkeletonText:
			radius = b.H / 2
		case SkeletonCircular:
			radius = b.W / 2
			if b.H < b.W {
				radius = b.H / 2
			}
		case SkeletonRounded:
			radius = theme.ShapeRadius(s.Shape(), b.W, b.H)
		default:
			radius = 0
		}
		render.DrawRoundedFilled(layer, b, radius, col)

		// Wave: paint a translucent vertical band that sweeps left→right
		// across the placeholder. Approximates MUI's CSS shimmer; one
		// strip per frame is cheap enough to fit the per-frame budget.
		if s.Animation == SkeletonAnimationWave && b.W > 0 {
			cycle := 90
			phase := float64(s.tick%cycle) / float64(cycle)
			bandW := b.W / 3
			if bandW < 16 {
				bandW = 16
			}
			x := int(phase*float64(b.W+bandW)) - bandW
			band := render.Rect{X: x, Y: 0, W: bandW, H: b.H}
			highlight := render.WithOpacity(tok.SurfaceDim, render.SkeletonShimmerOpacity)
			render.DrawRoundedFilled(layer, band, radius, highlight)
		}
	})
}
