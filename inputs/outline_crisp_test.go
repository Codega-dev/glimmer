package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// These tests pin that an Outlined chip and an Outlined button — both of which
// route their border through RenderBackgroundBorder's see-through-fill branch
// — render a 1px border with whole-pixel coverage: the outermost pixel row and
// column of each straight edge carry the full border colour, and the pixel just
// inside is untouched. Before the branch switched from DrawRoundedOutline to
// DrawRoundedFrame, the width-1 stroke centred its ink on the boundary, so each
// edge got two half-covered columns and the outer pixel read as a washed
// half-blend over the transparent fill.
//
// Runs on the pure-Go CPU backend, so pixel readback is always available. The
// chip's body is the transparent fill over whatever is behind it, so the
// surface is pre-painted with the surface token to give the border a stable
// backdrop to composite over (mirroring the opaque-path coverage the button's
// fill would provide).

func crispBorderOver(t *testing.T, w, h int, border color.RGBA, draw func(s canvas.Surface)) {
	crispBorderOverSides(t, w, h, true, border, draw)
}

// crispBorderOverSides is crispBorderOver with the left/right edge probes
// optional: a pill (radius = height/2) has no straight run on its sides —
// the mid-height side pixel sits on the arc, where AA blends the border
// toward the backdrop — so a pill-shaped widget is probed top and bottom
// only, where its straight runs are.
func crispBorderOverSides(t *testing.T, w, h int, sides bool, border color.RGBA, draw func(s canvas.Surface)) {
	t.Helper()
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), themeActiveSurface())
	draw(s)
	img := s.Image()

	xmid := w / 2
	ymid := h / 2
	cases := []struct {
		name string
		x, y int
	}{
		{"top", xmid, 0},
		{"bottom", xmid, h - 1},
	}
	if sides {
		cases = append(cases,
			struct {
				name string
				x, y int
			}{"left", 0, ymid},
			struct {
				name string
				x, y int
			}{"right", w - 1, ymid},
		)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			px := img.RGBAAt(tc.x, tc.y)
			if px.A == 0 {
				t.Errorf("%s edge pixel (%d,%d) is transparent, want full border %v", tc.name, tc.x, tc.y, border)
			} else if lookChannelDiff(unpremul(px), border) > 2 {
				t.Errorf("%s edge pixel (%d,%d)=%#v, want border %v (whole-pixel coverage)", tc.name, tc.x, tc.y, unpremul(px), border)
			}
		})
	}
	// Just inside the top edge: inside the ring, must be the backdrop only.
	if got := img.RGBAAt(xmid, 1); lookChannelDiff(got, themeActiveSurface()) > 2 {
		t.Errorf("pixel just inside top edge (%d,1)=%#v, want backdrop %v", xmid, got, themeActiveSurface())
	}
}

// unpremul restores straight colour from a premultiplied pixel.
func unpremul(px color.RGBA) color.RGBA {
	if px.A == 0 {
		return px
	}
	a := uint32(px.A)
	return color.RGBA{
		R: uint8(uint32(px.R) * 255 / a),
		G: uint8(uint32(px.G) * 255 / a),
		B: uint8(uint32(px.B) * 255 / a),
		A: 255,
	}
}

func themeActiveSurface() color.RGBA {
	return theme.Active().Tokens.Surface
}

func TestOutlinedChipBorderCrisp(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(boolName(dark), func(t *testing.T) {
			tok := installLookTheme(t, dark)
			border := tok.Outline
			chip := NewChip("c", "label")
			chip.SetChipVariant(ChipOutlined)
			chip.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 32})
			// The resting border is the token Outline (see chipChrome).
			if got := chip.Button.EffectiveStyle(); got == nil || got.BorderColor == nil || *got.BorderColor != border {
				t.Fatalf("outlined chip border = %v, want %v", gotBorder(got), border)
			}
			// A pill's sides are arcs, not straight runs, so probe only
			// the top and bottom straight runs.
			crispBorderOverSides(t, 120, 32, false, border, chip.Draw)
		})
	}
}

func TestOutlinedButtonBorderCrisp(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(boolName(dark), func(t *testing.T) {
			tok := installLookTheme(t, dark)
			border := tok.Outline
			btn := NewButton("b", "button")
			btn.SetVariant(theme.ButtonOutlined)
			btn.SetSize(theme.ButtonSizeMedium)
			btn.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 40})
			if got := btn.EffectiveStyle(); got == nil || got.BorderColor == nil || *got.BorderColor != border {
				t.Fatalf("outlined button border = %v, want %v", gotBorder(got), border)
			}
			crispBorderOver(t, 120, 40, border, btn.Draw)
		})
	}
}

func boolName(dark bool) string {
	if dark {
		return "dark"
	}
	return "light"
}

func gotBorder(st *render.Style) color.RGBA {
	if st == nil || st.BorderColor == nil {
		return color.RGBA{}
	}
	return *st.BorderColor
}
