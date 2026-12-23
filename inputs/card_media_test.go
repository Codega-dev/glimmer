package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var mediaTestCol = color.RGBA{R: 0xff, A: 0xff}

// cardShapeRadius is the radius the card's shape gives its current bounds.
func cardShapeRadius(c *Card) int {
	b := c.Bounds()
	return theme.ShapeRadius(c.Shape(), b.W, b.H)
}

// TestCardImageMediaBleeds pins the full-bleed geometry: the media band spans
// the card's full width at the top, eating the padding on every side but the
// bottom, the first slot below starts where the padding would have put it, and
// the band takes the card's top corners only.
func TestCardImageMediaBleeds(t *testing.T) {
	r := render.Rect{X: 10, Y: 20, W: 320, H: 400}
	img := NewImage("m-img", solidCornersTestImage(200, 120, mediaTestCol))
	c := NewCard("m-card")
	c.SetShape(render.Soft)
	c.SetMedia(img)
	c.SetHeadline("Headline")
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)

	pad := c.EffectivePadding()
	if got, want := img.Bounds(), (render.Rect{X: r.X, Y: r.Y, W: r.W, H: 120}); got != want {
		t.Errorf("media band at %v, want the full-bleed %v", got, want)
	}
	hl := core.FindByID(c, "m-card-headline")
	if hl == nil {
		t.Fatal("no headline slot")
	}
	wantX, wantY, wantW := r.X+pad.Left, r.Y+pad.Top+120, r.W-pad.Left-pad.Right
	if got := hl.Bounds(); got.X != wantX || got.Y != wantY || got.W != wantW {
		t.Errorf("headline at %v, want x/y/w %d/%d/%d (below the band, inside the padding)",
			got, wantX, wantY, wantW)
	}
	R := cardShapeRadius(c)
	if R < 4 {
		t.Fatalf("card shape radius %d too small to test", R)
	}
	if got := img.CornerRadii(); got != (render.Corners{TL: R, TR: R}) {
		t.Errorf("media radii %v, want the card's top corners {%d %d 0 0}", got, R, R)
	}
}

// TestCardNonImageMediaStaysPadded pins the gate: a media widget that cannot
// clip (a Label) stays inside the padding like any other slot, and the slot
// below it keeps the standard gap.
func TestCardNonImageMediaStaysPadded(t *testing.T) {
	r := render.Rect{X: 0, Y: 0, W: 320, H: 400}
	lbl := NewLabel("m-lbl", "Media")
	c := NewCard("m-card2")
	c.SetMedia(lbl)
	c.SetHeadline("Headline")
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)

	pad := c.EffectivePadding()
	innerW := r.W - pad.Left - pad.Right
	lblH := lbl.Measure(render.Constraints{MaxW: innerW}).H
	if got, want := lbl.Bounds(), (render.Rect{X: pad.Left, Y: pad.Top, W: innerW, H: lblH}); got != want {
		t.Errorf("label media at %v, want the padded %v", got, want)
	}
	gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
	hl := core.FindByID(c, "m-card2-headline")
	if got, want := hl.Bounds().Y, pad.Top+lblH+gap; got != want {
		t.Errorf("headline y = %d, want %d (padded stack below the label)", got, want)
	}
}

// TestCardSelectedRingOverMedia pins the ring re-assertion: the selection ring
// (Primary, SelectedBorderUnits wide) survives the media band painting over it
// — the ring rows stay Primary and the first band row below is the media.
func TestCardSelectedRingOverMedia(t *testing.T) {
	applyDefaultTheme(t)
	r := render.Rect{X: 0, Y: 0, W: 320, H: 400}
	img := NewImage("m-img-ring", solidCornersTestImage(200, 120, mediaTestCol))
	c := NewCard("m-card3")
	c.SetShape(render.Soft)
	c.SetMedia(img)
	c.SetHeadline("Headline")
	c.SetSelected(true)
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)

	ringW := theme.Active().Tokens.Space(c.SelectedBorderUnits)
	if ringW < 1 {
		ringW = 1
	}
	primary := theme.TokenColor(theme.ColorPrimary).Resolve(theme.Active().Tokens)
	s := canvas.NewCPUSurface(r.W, r.H)
	c.Draw(s)
	got := s.Image()
	for y := 0; y < ringW; y++ {
		if px := got.RGBAAt(r.W/2, y); px != primary {
			t.Fatalf("ring pixel (%d,%d) = %v, want Primary %v", r.W/2, y, px, primary)
		}
	}
	if px := got.RGBAAt(r.W/2, ringW); px != mediaTestCol {
		t.Errorf("pixel below the ring (%d,%d) = %v, want the media %v", r.W/2, ringW, px, mediaTestCol)
	}
}

// TestCardMediaOnlyRoundsAllCorners pins the single-slot rule: with the media
// band the only visible slot it takes all four corners, and the clip is real —
// the corner bands show the card fill, the centre the media.
func TestCardMediaOnlyRoundsAllCorners(t *testing.T) {
	r := render.Rect{X: 0, Y: 0, W: 320, H: 400}
	img := NewImage("m-img-only", solidCornersTestImage(200, 120, mediaTestCol))
	c := NewCard("m-card4")
	c.SetShape(render.Soft)
	c.SetMedia(img)
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)

	R := cardShapeRadius(c)
	if R < 8 {
		t.Fatalf("card shape radius %d too small to test the corner bands", R)
	}
	if got := img.CornerRadii(); got != (render.Corners{TL: R, TR: R, BR: R, BL: R}) {
		t.Errorf("media radii %v, want all four %d", got, R)
	}
	s := canvas.NewCPUSurface(r.W, r.H)
	c.Draw(s)
	got := s.Image()
	// The band is 120 tall at the top of the card; its corner pixels fall
	// outside the arcs and show the card fill, the centre the media.
	for _, p := range [][2]int{{1, 1}, {r.W - 2, 1}, {1, 118}, {r.W - 2, 118}} {
		if px := got.RGBAAt(p[0], p[1]); px == mediaTestCol {
			t.Errorf("corner pixel (%d,%d) = %v, want the card fill (clipped)", p[0], p[1], px)
		}
	}
	if px := got.RGBAAt(r.W/2, 60); px != mediaTestCol {
		t.Errorf("centre pixel (%d,%d) = %v, want the media %v", r.W/2, 60, px, mediaTestCol)
	}
}

// TestCardMediaRadiiResetOnReplace pins the reset: a media widget that leaves
// the slot while bleeding gives its radii back, and clearing the slot leaves
// nothing behind.
func TestCardMediaRadiiResetOnReplace(t *testing.T) {
	r := render.Rect{X: 0, Y: 0, W: 320, H: 400}
	img := NewImage("m-img-replace", solidCornersTestImage(200, 120, mediaTestCol))
	c := NewCard("m-card5")
	c.SetShape(render.Soft)
	c.SetMedia(img)
	c.SetHeadline("Headline")
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)
	R := cardShapeRadius(c)
	if got := img.CornerRadii(); got != (render.Corners{TL: R, TR: R}) {
		t.Fatalf("bleeding media radii %v, want {%d %d 0 0}", got, R, R)
	}
	c.SetMedia(NewLabel("m-lbl-replace", "Other"))
	if got := img.CornerRadii(); got != (render.Corners{}) {
		t.Errorf("replaced media radii %v, want reset to zero", got)
	}
	c.SetMedia(nil)
	if got := img.CornerRadii(); got != (render.Corners{}) {
		t.Errorf("cleared media radii %v, want still zero", got)
	}
}

// TestCardLeadingMediaDoesNotBleed pins the leading gate: with a leading
// widget the media slot sits inside the stack, padded, and the radii the band
// took before the leading widget arrived are given back.
func TestCardLeadingMediaDoesNotBleed(t *testing.T) {
	r := render.Rect{X: 0, Y: 0, W: 320, H: 400}
	img := NewImage("m-img-lead", solidCornersTestImage(200, 120, mediaTestCol))
	c := NewCard("m-card6")
	c.SetShape(render.Soft)
	c.SetMedia(img)
	c.SetHeadline("Headline")
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)
	s := canvas.NewCPUSurface(r.W, r.H)
	c.Draw(s)
	if got := img.CornerRadii(); got.TL == 0 {
		t.Fatalf("media band not bleeding before the leading widget: radii %v", got)
	}
	if img.Bounds().X != r.X {
		t.Fatalf("media band at %v, want the bleed at x=%d", img.Bounds(), r.X)
	}

	stripe := NewContainer("stripe")
	stripe.SetMinSize(theme.Active().Tokens.Space(1), 0)
	c.SetLeading(stripe)
	c.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	c.Layout(r)
	c.Draw(s)
	if img.Bounds().X <= r.X {
		t.Errorf("media at %v with a leading widget, want it inside the padding", img.Bounds())
	}
	if got := img.CornerRadii(); got != (render.Corners{}) {
		t.Errorf("media radii %v with a leading widget, want reset to zero", got)
	}
}
