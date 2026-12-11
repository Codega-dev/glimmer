package inputs

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Spacer is an empty widget that pushes siblings apart by claiming the layout's
// leftover space. It is direction-agnostic: a single Spacer adapts to its parent
// layout's main axis — it grabs leftover width in a HorizontalLayout (the former
// HSpacer) and leftover height in a VerticalLayout (the former VSpacer). In any
// other parent it stretches both axes. There is no separate H/V spacer widget.
//
// **invariant:** Draw is a no-op at runtime (InDesigner == false). When
// InDesigner is true it paints a coil "spring" along each axis the spacer
// stretches on — thin and centred on the cross axis so a cross-stretched
// spacer never reads as a tall/wide box; the canvas sets InDesigner on every
// Spacer it instantiates.
type Spacer struct {
	*core.BaseWidget
	// InDesigner enables a dashed border + directional-arrow placeholder so
	// the spacer is visible while authoring. Always false at runtime.
	InDesigner bool
}

func NewSpacer(id string) *Spacer {
	s := &Spacer{BaseWidget: core.NewBaseWidget(id)}
	s.SetStretch(1, 1) // fallback; adaptToParent narrows to the parent's main axis
	return s
}

// adaptToParent sets the stretch (and thus the design-time spring axis) to the
// arranging layout's main axis: a HorizontalLayout → stretch X only, a
// VerticalLayout → stretch Y only, anything else (or none) → both.
// Runs on every Measure so a spacer re-parented into a different layout adapts.
func (s *Spacer) adaptToParent() {
	sh, sv := 1, 1
	switch s.arrangingLayout().(type) {
	case *layout.HorizontalLayout:
		sh, sv = 1, 0
	case *layout.VerticalLayout:
		sh, sv = 0, 1
	}
	s.Hints.StretchH, s.Hints.StretchV = sh, sv
}

// arrangingLayout returns the layout engine that actually distributes this
// spacer among its siblings. It walks up past pass-through wrappers — ancestors
// that expose no layout engine of their own (LayoutEngine()==nil) and merely
// fill their slot with a single child — because such a wrapper does not define
// the spacer's fill axis; the nearest ancestor that genuinely arranges children
// does. This keeps the spacer correct under a host that wraps every widget
// in its own per-widget node (the spacer's immediate Parent() is then the
// wrapper, not the row/column the user authored). Returns nil if no ancestor
// arranges children.
func (s *Spacer) arrangingLayout() core.Layout {
	for p := s.Parent(); p != nil; p = p.Parent() {
		if eng := p.Base().LayoutEngine(); eng != nil {
			return eng
		}
	}
	return nil
}

func (s *Spacer) Measure(c render.Constraints) render.Size {
	s.adaptToParent()
	return s.ClampToHints(render.Size{}, c)
}

func (s *Spacer) Draw(surf canvas.Surface) {
	if !s.InDesigner {
		return
	}
	b := s.Bounds()
	if b.W < 4 || b.H < 4 {
		return
	}
	// Spacer is host-mode chrome, not body-text grade. Use the
	// theme's Primary token (the same accent that drives selection
	// rings and drop indicators) so the placeholder reads as "host
	// affordance, not real widget border." The earlier choice of
	// Outline read as a warm gray that shifted toward maroon at small
	// scales and competed with body content for visual weight.
	//
	// Always paint exactly one spring: vertical only when the spacer
	// claims the vertical axis alone (a VerticalLayout parent, where
	// adaptToParent set StretchV without StretchH), horizontal in every
	// other case — including the 2D-stretch fallback, which still claims
	// both axes for layout but would read as a box if both springs drew.
	// Keying off the stretch hints (set each Measure) rather than the live
	// parent keeps this correct in the host, where the spacer's draw-
	// time parent isn't the authoring layout.
	vertical := s.Hints.StretchV > 0 && s.Hints.StretchH == 0
	DrawSpacerPlaceholder(surf, b, !vertical, vertical, theme.Active().Tokens.Primary)
}

// DrawSpacerPlaceholder paints the host-mode chrome for a Spacer: a
// coil "spring" drawn along each axis the spacer stretches on. H and V
// indicate which axes the spacer claims; when neither is set both springs
// render so the indicator stays neutral.
//
// The spring is intentionally NOT a filled box. A spacer is cross-stretched
// to its row/column height by the layout, so a full-bounds region would read
// as a tall (or wide) box that looks like it's growing the layout — even
// though the spacer contributes zero size. The spring is anchored between two
// end plates and coils with a FIXED, centred cross-axis amplitude, so a
// cross-stretched spacer only ever shows a thin spring that says "this pushes
// along one axis," never a box.
func DrawSpacerPlaceholder(surf canvas.Surface, b render.Rect, h, v bool, col color.RGBA) {
	if h || (!h && !v) {
		drawSpring(surf, b, true, col)
	}
	if v || (!h && !v) {
		drawSpring(surf, b, false, col)
	}
}

// drawSpring renders a coil between two anchor plates along the main axis
// (horizontal when horizontal=true), centred on the cross axis with a fixed
// amplitude so it never grows to fill a cross-stretched spacer.
func drawSpring(surf canvas.Surface, b render.Rect, horizontal bool, col color.RGBA) {
	const (
		amp      = 6.0 // half cross-axis thickness of the coil
		postHalf = 9.0 // half-length of the end anchor plates
		coilStep = 9.0 // peak-to-peak spacing of the coil along the main axis
		lead     = 4.0 // straight run from each plate before the coil starts
		stroke   = float32(1.5)
	)

	// Main-axis full extent and cross-axis centre. The margin shrinks for a
	// narrow spacer so a thin one still shows its anchor plates + a connector
	// instead of vanishing.
	var mainStart, mainEnd, crossMid, crossExtent float64
	if horizontal {
		mainStart, mainEnd = float64(b.X), float64(b.X+b.W)
		crossMid = float64(b.Y) + float64(b.H)/2
		crossExtent = float64(b.H)
	} else {
		mainStart, mainEnd = float64(b.Y), float64(b.Y+b.H)
		crossMid = float64(b.X) + float64(b.W)/2
		crossExtent = float64(b.W)
	}
	margin := 6.0
	if lim := (mainEnd - mainStart) * 0.2; margin > lim {
		margin = lim
	}
	mainLo, mainHi := mainStart+margin, mainEnd-margin
	a := amp
	if lim := crossExtent/2 - 2; a > lim {
		a = lim
	}
	ph := postHalf
	if ph > crossExtent/2 {
		ph = crossExtent / 2
	}
	if a < 2 || mainHi-mainLo < 4 {
		return
	}
	pt := func(main, crossOff float64) (float32, float32) {
		if horizontal {
			return float32(main), float32(crossMid + crossOff)
		}
		return float32(crossMid + crossOff), float32(main)
	}
	line := func(mA, cA, mB, cB float64) {
		x1, y1 := pt(mA, cA)
		x2, y2 := pt(mB, cB)
		render.DrawAALine(surf, float64(x1), float64(y1), float64(x2), float64(y2), float64(stroke), col)
	}

	// Anchor plates at each end.
	line(mainLo, -ph, mainLo, ph)
	line(mainHi, -ph, mainHi, ph)

	coilLo, coilHi := mainLo+lead, mainHi-lead
	if coilHi-coilLo < coilStep {
		line(mainLo, 0, mainHi, 0) // too short to coil — straight connector
		return
	}
	// Straight leads from the plates to the coil.
	line(mainLo, 0, coilLo, 0)
	line(coilHi, 0, mainHi, 0)

	// Smooth sinusoidal coil between coilLo and coilHi — a rounded spring
	// rather than a sharp zigzag. The half-wave width is a fixed token pitch,
	// not a multiple of the amplitude: decoupling pitch from the amplitude
	// clamp gives rounder loops that read as a spring (not a tight AC sine) and
	// keeps horizontal and vertical springs matched. An integer number of
	// half-waves makes it start and end on the centre line so the straight
	// leads meet it cleanly.
	span := coilHi - coilLo
	halfWaveW := float64(theme.Active().Tokens.Space(4)) // 16dp decorative half-wave
	halfWaves := int(math.Round(span / halfWaveW))
	if halfWaves < 2 {
		halfWaves = 2
	}
	const sampleStep = 1.5 // px between curve samples — fine enough to read as a smooth arc
	prevM, prevC := coilLo, 0.0
	for m := coilLo + sampleStep; m < coilHi; m += sampleStep {
		cOff := a * math.Sin(math.Pi*float64(halfWaves)*(m-coilLo)/span)
		line(prevM, prevC, m, cOff)
		prevM, prevC = m, cOff
	}
	line(prevM, prevC, coilHi, 0)
}
