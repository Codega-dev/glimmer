package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// applyStepperPolishTheme installs a synthetic theme with distinct,
// fully-opaque role colours so connector and disc pixels can be told apart
// on a CPU surface. (withStepperTheme leaves every token zero, which would
// make OutlineVariant indistinguishable from the transparent background;
// the themes package cannot be imported here without an import cycle.)
func applyStepperPolishTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{
		Primary:             color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
		OnPrimary:           color.RGBA{R: 0x38, G: 0x1e, B: 0x72, A: 0xff},
		OnSurface:           color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff},
		OnSurfaceVariant:    color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
		Outline:             color.RGBA{R: 0x93, G: 0x8f, B: 0x99, A: 0xff},
		OutlineVariant:      color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		Surface:             color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
		SurfaceHighest:      color.RGBA{R: 0x36, G: 0x34, B: 0x3b, A: 0xff},
		Error:               color.RGBA{R: 0xf2, G: 0xb8, B: 0xb5, A: 0xff},
		OnError:             color.RGBA{R: 0x60, G: 0x14, B: 0x11, A: 0xff},
		SpacingBase:         4,
		MotionDurationShort: 6,
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// connectorRow returns the vertical centre row of the connector leaving step
// i (the indicator centre row, covered by the 2px connector bar).
func connectorRow(s *Stepper, i int) int {
	ib := s.nodes[i].indicator.Bounds()
	return ib.Y + ib.H/2
}

// TestStepper_HorizontalConnectorClearsLabels pins the connector clearance:
// in the default label-beside layout every connector starts at least
// Space(2) after the previous label box and ends at least Space(2) before
// the next indicator, so the line never touches a label or hides under the
// next step's glow bloom.
func TestStepper_HorizontalConnectorClearsLabels(t *testing.T) {
	applyStepperPolishTheme(t)
	tok := theme.Active().Tokens
	gap := tok.Space(2)

	s := NewStepper("clr")
	s.AddStep("Account", nil)
	s.AddStep("Payment", nil)
	s.AddStep("Review", nil)

	const W = 560
	sz := s.Measure(render.Constraints{MaxW: W, MaxH: 400})
	if sz.H < 1 {
		sz.H = 1
	}
	s.Layout(render.Rect{X: 0, Y: 0, W: W, H: sz.H})

	surf := canvas.NewCPUSurface(W, sz.H)
	s.Draw(surf)
	img := surf.Image()

	connCol := tok.OutlineVariant
	for i := 0; i+1 < len(s.nodes); i++ {
		labelRight := s.nodes[i].Bounds().Right()
		nextIndX := s.nodes[i+1].indicator.Bounds().X
		cy := connectorRow(s, i)

		for x := labelRight; x < labelRight+gap; x++ {
			if px := img.RGBAAt(x, cy); px.A != 0 {
				t.Errorf("pair %d: painted pixel %v at x=%d, want %d background px after label right %d",
					i, px, x, gap, labelRight)
				break
			}
		}
		for x := nextIndX - gap; x < nextIndX; x++ {
			if px := img.RGBAAt(x, cy); px.A != 0 {
				t.Errorf("pair %d: painted pixel %v at x=%d, want %d background px before indicator x=%d",
					i, px, x, gap, nextIndX)
				break
			}
		}
		found := false
		for x := labelRight + gap; x < nextIndX-gap; x++ {
			if img.RGBAAt(x, cy) == connCol {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("pair %d: no connector-coloured pixel between x=%d and x=%d on row %d",
				i, labelRight+gap, nextIndX-gap, cy)
		}
	}
}

// TestStepper_NarrowestGapStillDrawsConnector pins the minimum-gap budget:
// at a width that forces the minimum inter-node gap, every connector span
// (after both Space(2) clearances) is still positive and at least Space(2)
// wide, so no connector is silently skipped.
func TestStepper_NarrowestGapStillDrawsConnector(t *testing.T) {
	applyStepperPolishTheme(t)
	tok := theme.Active().Tokens
	gap := tok.Space(2)

	s := NewStepper("narrow")
	s.AddStep("Account", nil)
	s.AddStep("Payment", nil)
	s.AddStep("Review", nil)

	// Starve the layout so it clamps to the minimum gap.
	s.Measure(render.Constraints{MaxW: 50, MaxH: 400})
	s.Layout(render.Rect{X: 0, Y: 0, W: 50, H: 120})

	pairGap := s.nodes[1].Bounds().X - s.nodes[0].Bounds().Right()
	if pairGap != tok.Space(6) {
		t.Fatalf("starved inter-node gap = %d, want the Space(6) minimum %d", pairGap, tok.Space(6))
	}
	for i := 0; i+1 < len(s.nodes); i++ {
		x0 := s.nodes[i].Bounds().Right() + gap
		x1 := s.nodes[i+1].indicator.Bounds().X - gap
		if span := x1 - x0; span < tok.Space(2) {
			t.Errorf("pair %d: connector span %d < Space(2) (%d) — dropped at the narrowest layout", i, span, tok.Space(2))
		}
	}

	// And the line is really painted, not just geometrically positive: size
	// the surface to the full rail extent (the starved nodes overflow the
	// 50px box) and check the middle of each span.
	totalW := s.nodes[len(s.nodes)-1].Bounds().Right() + 8
	surf := canvas.NewCPUSurface(totalW, 120)
	s.Draw(surf)
	img := surf.Image()
	connCol := tok.OutlineVariant
	for i := 0; i+1 < len(s.nodes); i++ {
		x0 := s.nodes[i].Bounds().Right() + gap
		x1 := s.nodes[i+1].indicator.Bounds().X - gap
		mid := (x0 + x1) / 2
		cy := connectorRow(s, i)
		if px := img.RGBAAt(mid, cy); px != connCol {
			t.Errorf("pair %d: middle of span (%d,%d) = %v, want connector %v", i, mid, cy, px, connCol)
		}
	}
}

// TestStepper_DisabledDiscIsWash pins the disabled disc: an OnSurface wash
// at DisabledContainerOpacity (not the brightest SurfaceHighest tile), with
// dimmed content — and a completed+disabled step keeps its check.
func TestStepper_DisabledDiscIsWash(t *testing.T) {
	applyStepperPolishTheme(t)
	tok := theme.Active().Tokens

	s := NewStepper("dis")
	s.AddStep("Account", nil)
	s.AddStep("Payment", nil)
	s.AddStep("Review", nil)
	s.SetStepDisabled(2, true)

	n := s.nodes[2]
	st := n.indicator.Style()
	if st == nil || st.BackgroundColor == nil {
		t.Fatal("disabled step indicator has no style background")
	}
	wantBg := render.WithOpacity(tok.OnSurface, render.DisabledContainerOpacity)
	if *st.BackgroundColor != wantBg {
		t.Errorf("disabled disc bg = %v, want OnSurface wash %v", *st.BackgroundColor, wantBg)
	}
	if *st.BackgroundColor == tok.SurfaceHighest {
		t.Errorf("disabled disc bg is SurfaceHighest %v — the brightest tile on the page", tok.SurfaceHighest)
	}
	if st.TextColor == nil {
		t.Fatal("disabled step indicator has no style text colour")
	}
	if wantFg := render.DisabledContent(tok.OnSurface); *st.TextColor != wantFg {
		t.Errorf("disabled disc fg = %v, want %v", *st.TextColor, wantFg)
	}
	if !n.indicator.IsVisible() {
		t.Error("disabled disc without a check or icon is hidden — the step stays identifiable")
	}

	// A completed+disabled step keeps its check (dimmed, not dropped).
	s.SetStepCompleted(2, true)
	if n.indicator.Icon != theme.IconCheck {
		t.Errorf("completed+disabled step icon = %q, want the kept check %q", n.indicator.Icon, theme.IconCheck)
	}
	st = n.indicator.Style()
	if st == nil || st.BackgroundColor == nil || *st.BackgroundColor != wantBg {
		t.Errorf("completed+disabled disc bg = %v, want the same wash %v", st, wantBg)
	}
}
