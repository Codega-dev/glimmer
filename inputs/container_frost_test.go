package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Frost tests render headless on the CPU rasterizer (test truth) under the
// Light theme. The backdrop is a striped image the size of the scene, so a
// Cover fit paints it 1:1: outside a frosted card the stripe edges are
// pixel-sharp, and inside the card the same region arrives blurred — the
// difference between the two is the frost, not resampling.

const (
	frostSceneW = 200
	frostSceneH = 120
	frostCardW  = 80
	frostCardH  = 40
	// frostMargin keeps the sampled region clear of the card's rounded-corner
	// arc and edge anti-aliasing (the shape radius is 8 at these sizes).
	frostMargin = 10
	// frostBlurMax is the largest adjacent-pixel difference tolerated inside
	// the card: the radius-16 blur of 8px stripes leaves the tinted surface
	// nearly flat, while a sharp stripe edge jumps the full token contrast.
	frostBlurMax = 48
)

// frostStripes builds the striped backdrop: vertical 8px stripes alternating
// two existing theme tokens (Primary and OnPrimary), built at render time so
// the test follows the active theme and adds no colour of its own.
func frostStripes() image.Image {
	tok := theme.Active().Tokens
	img := image.NewRGBA(image.Rect(0, 0, frostSceneW, frostSceneH))
	for x := 0; x < frostSceneW; x++ {
		col := tok.Primary
		if (x/8)%2 == 1 {
			col = tok.OnPrimary
		}
		for y := 0; y < frostSceneH; y++ {
			img.Set(x, y, col)
		}
	}
	return img
}

// frostTint is the translucent Surface fill a frosted card wears: it tints
// the frost without hiding it.
func frostTint() theme.ColorValue {
	tok := theme.Active().Tokens.Surface
	return theme.LiteralColor(color.RGBA{R: tok.R, G: tok.G, B: tok.B, A: 0x99})
}

// frostCard builds the frosted card: a Filled container, Frost set, the
// translucent tint, and a fixed size so the stack centres it predictably.
func frostCard(frost int) *inputs.Container {
	card := inputs.NewContainer("frost-card")
	card.SetVariant(theme.ContainerFilled)
	card.Fill = frostTint()
	card.Frost = frost
	card.SetMinSize(frostCardW, frostCardH)
	return card
}

// frostStack renders the shared scene: a stack holding the striped Image
// (stretch, filling the stack) and a card centred over it, and returns the
// CPU pixels. The card is laid out by the stack at
// ((W-cardW)/2, (H-cardH)/2, cardW, cardH).
func frostStack(t *testing.T, card core.Widget) *image.RGBA {
	t.Helper()
	theme.SetTheme(themes.Light())
	root := inputs.NewContainer("frost-root")
	root.SetVariant(theme.ContainerPlain)
	root.SetLayout(layout.NewStackLayout())
	img := inputs.NewImage("frost-img", frostStripes())
	img.SetVariant(inputs.FitCover)
	root.AddChild(img)
	card.Base().SetStackAlignH(core.StackAlignCenter)
	card.Base().SetStackAlignV(core.StackAlignCenter)
	root.AddChild(card)
	root.Measure(render.Constraints{MaxW: frostSceneW, MaxH: frostSceneH})
	root.Layout(render.Rect{X: 0, Y: 0, W: frostSceneW, H: frostSceneH})
	s := canvas.NewCPUSurface(frostSceneW, frostSceneH)
	root.Draw(s)
	return s.Image()
}

// stripeContrast is the per-channel jump a sharp stripe edge makes between
// the two backdrop tokens.
func stripeContrast() int {
	tok := theme.Active().Tokens
	a, b := tok.Primary, tok.OnPrimary
	return max(abs(int(a.R)-int(b.R)), abs(int(a.G)-int(b.G)), abs(int(a.B)-int(b.B)))
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// maxAdjacentDiff is the largest per-channel difference between horizontally
// adjacent pixels over [x0, x1) × [y0, y1) — a sharp stripe edge scores the
// full token contrast there, a blurred region stays near flat.
func maxAdjacentDiff(img *image.RGBA, x0, x1, y0, y1 int) int {
	top := 0
	for y := y0; y < y1; y++ {
		for x := x0; x < x1-1; x++ {
			a, b := img.RGBAAt(x, y), img.RGBAAt(x+1, y)
			d := max(abs(int(a.R)-int(b.R)), abs(int(a.G)-int(b.G)), abs(int(a.B)-int(b.B)), abs(int(a.A)-int(b.A)))
			if d > top {
				top = d
			}
		}
	}
	return top
}

// assertFrostBlur checks the frost contract around a card at (cardX, cardY)
// sized cardW x cardH: inside the card (clear of its edges) no adjacent
// pixel pair jumps more than frostBlurMax — the stripes are blurred — while
// the bands outside the card on the same rows carry at least one sharp edge
// (a jump of at least two thirds of the stripe contrast).
func assertFrostBlur(t *testing.T, img *image.RGBA, cardX, cardY, cardW, cardH int) {
	t.Helper()
	rows := [2]int{cardY + frostMargin, cardY + cardH - frostMargin}
	inside := maxAdjacentDiff(img, cardX+frostMargin, cardX+cardW-frostMargin, rows[0], rows[1])
	if inside > frostBlurMax {
		t.Errorf("stripes are not blurred inside the card: max adjacent diff %d > %d", inside, frostBlurMax)
	}
	sharpThresh := stripeContrast() * 2 / 3
	left := maxAdjacentDiff(img, 0, cardX-frostMargin, rows[0], rows[1])
	right := maxAdjacentDiff(img, cardX+cardW+frostMargin, frostSceneW, rows[0], rows[1])
	outside := max(left, right)
	if outside < sharpThresh {
		t.Errorf("no sharp stripe edge outside the card: max adjacent diff %d < %d (left %d, right %d)", outside, sharpThresh, left, right)
	}
}

// TestFrostBlursOnlyInsideCard: a frosted card over a striped Image in a
// stack shows no sharp stripe edge inside the card and sharp edges outside
// it (CPU render).
func TestFrostBlursOnlyInsideCard(t *testing.T) {
	img := frostStack(t, frostCard(4))
	cardX := (frostSceneW - frostCardW) / 2
	cardY := (frostSceneH - frostCardH) / 2
	assertFrostBlur(t, img, cardX, cardY, frostCardW, frostCardH)
}

// TestFrostFollowsCardPosition: the frost samples the image under the card,
// so moving the card 20px moves the sampled region 20px. Rendered twice —
// card at x=60 and card at x=80 — the strip both cards cover must be
// byte-identical (the same image content at the same page coordinates), the
// strip the first card covered at its left edge must turn from blurred to
// sharp, and the strip the second card newly covers must turn from sharp to
// blurred.
func TestFrostFollowsCardPosition(t *testing.T) {
	renderAt := func(frost, cardX int) *image.RGBA {
		theme.SetTheme(themes.Light())
		root := inputs.NewContainer("follow-root")
		root.SetVariant(theme.ContainerPlain)
		img := inputs.NewImage("follow-img", frostStripes())
		img.SetVariant(inputs.FitCover)
		root.AddChild(img)
		card := frostCard(frost)
		root.AddChild(card)
		root.Layout(render.Rect{X: 0, Y: 0, W: frostSceneW, H: frostSceneH})
		// The stack arrange is only a starting point; the test pins the
		// exact rects so the two renders differ by the card's position and
		// nothing else.
		img.Layout(render.Rect{X: 0, Y: 0, W: frostSceneW, H: frostSceneH})
		cardY := (frostSceneH - frostCardH) / 2
		card.Layout(render.Rect{X: cardX, Y: cardY, W: frostCardW, H: frostCardH})
		s := canvas.NewCPUSurface(frostSceneW, frostSceneH)
		root.Draw(s)
		return s.Image()
	}

	first := renderAt(4, 60)  // card [60, 140)
	second := renderAt(4, 80) // card [80, 160)
	rows := [2]int{(frostSceneH-frostCardH)/2 + frostMargin, (frostSceneH+frostCardH)/2 - frostMargin}

	// The strip both cards cover: identical bytes — the sampled image
	// region and the tint land on the same page coordinates in both frames.
	for y := rows[0]; y < rows[1]; y++ {
		for x := 88; x < 132; x++ {
			if a, b := first.RGBAAt(x, y), second.RGBAAt(x, y); a != b {
				t.Fatalf("overlap pixel (%d,%d) differs after moving the card 20px: %v vs %v", x, y, a, b)
			}
		}
	}

	// The strip the first card covered at its left edge ([60,80)): blurred
	// under card one, sharp stripe edge once card two moved off it.
	if d := maxAdjacentDiff(first, 64, 76, rows[0], rows[1]); d > frostBlurMax {
		t.Errorf("left strip under the first card is not blurred: max adjacent diff %d > %d", d, frostBlurMax)
	}
	if d := maxAdjacentDiff(second, 64, 76, rows[0], rows[1]); d < stripeContrast()*2/3 {
		t.Errorf("left strip is still blurred after the card moved off it: max adjacent diff %d", d)
	}

	// The strip the second card newly covers ([140,160)): sharp under card
	// one, blurred once card two arrives.
	if d := maxAdjacentDiff(first, 144, 156, rows[0], rows[1]); d < stripeContrast()*2/3 {
		t.Errorf("right strip under the first card is not sharp: max adjacent diff %d", d)
	}
	if d := maxAdjacentDiff(second, 144, 156, rows[0], rows[1]); d > frostBlurMax {
		t.Errorf("right strip is not blurred under the moved card: max adjacent diff %d > %d", d, frostBlurMax)
	}
}

// TestFrostOverBackgroundImage: a frosted card inside a Container whose
// style carries a striped BackgroundImage (Cover) is blurred inside the
// card — the frost finds the ancestor's background image, not a sibling.
func TestFrostOverBackgroundImage(t *testing.T) {
	theme.SetTheme(themes.Light())
	root := inputs.NewContainer("bg-root")
	root.SetVariant(theme.ContainerPlain)
	root.SetStyle(&render.Style{
		BackgroundImage:    frostStripes(),
		BackgroundImageFit: render.BackgroundCover,
	})
	root.SetLayout(layout.NewStackLayout())
	card := frostCard(4)
	card.Base().SetStackAlignH(core.StackAlignCenter)
	card.Base().SetStackAlignV(core.StackAlignCenter)
	root.AddChild(card)
	root.Measure(render.Constraints{MaxW: frostSceneW, MaxH: frostSceneH})
	root.Layout(render.Rect{X: 0, Y: 0, W: frostSceneW, H: frostSceneH})
	s := canvas.NewCPUSurface(frostSceneW, frostSceneH)
	root.Draw(s)

	img := s.Image()
	cardX := (frostSceneW - frostCardW) / 2
	cardY := (frostSceneH - frostCardH) / 2
	assertFrostBlur(t, img, cardX, cardY, frostCardW, frostCardH)
}

// TestFrostWithoutImageIsPlain: with no image below, and over a Tile
// background, the card renders byte-identical to the same Container with
// Frost 0 — there is nothing to frost, so the frost path must be a no-op.
func TestFrostWithoutImageIsPlain(t *testing.T) {
	theme.SetTheme(themes.Light())

	renderPlain := func(frost, tileBG int) *image.RGBA {
		root := inputs.NewContainer("plain-root")
		root.SetVariant(theme.ContainerPlain)
		if tileBG == 1 {
			root.SetStyle(&render.Style{
				BackgroundImage:    frostStripes(),
				BackgroundImageFit: render.BackgroundTile,
			})
			root.SetLayout(layout.NewStackLayout())
		}
		card := frostCard(frost)
		if tileBG == 1 {
			card.Base().SetStackAlignH(core.StackAlignCenter)
			card.Base().SetStackAlignV(core.StackAlignCenter)
		}
		root.AddChild(card)
		root.Layout(render.Rect{X: 0, Y: 0, W: frostSceneW, H: frostSceneH})
		s := canvas.NewCPUSurface(frostSceneW, frostSceneH)
		root.Draw(s)
		return s.Image()
	}

	// No image below: the frost finds no target.
	assertIdenticalPixels(t, renderPlain(4, 0), renderPlain(0, 0), "no image below")
	// Over a Tile background: a tile has no single displayed rect, so the
	// frost skips it and paints exactly as with Frost 0.
	assertIdenticalPixels(t, renderPlain(4, 1), renderPlain(0, 1), "over a Tile background")
}

// assertIdenticalPixels fails with the first differing pixel when two
// renders are not byte-identical.
func assertIdenticalPixels(t *testing.T, a, b *image.RGBA, what string) {
	t.Helper()
	if a.Rect != b.Rect || a.Stride != b.Stride {
		t.Fatalf("%s: surfaces differ in geometry: %v vs %v", what, a.Rect, b.Rect)
	}
	for y := a.Rect.Min.Y; y < a.Rect.Max.Y; y++ {
		for x := a.Rect.Min.X; x < a.Rect.Max.X; x++ {
			if ca, cb := a.RGBAAt(x, y), b.RGBAAt(x, y); ca != cb {
				t.Fatalf("%s: pixel (%d,%d) = %v with Frost 4, %v with Frost 0", what, x, y, ca, cb)
			}
		}
	}
}

// TestCardFrost: a Card (which embeds *Container, so Frost is promoted to
// it) with Frost 4 over a striped Image in a stack is blurred inside the
// card. The card's outer self is what the stack holds as its child, so the
// sibling scan resolves the card through its Base, not the embedded
// Container pointer.
func TestCardFrost(t *testing.T) {
	theme.SetTheme(themes.Light())
	card := inputs.NewCard("frost-card-widget")
	card.SetCardVariant(inputs.CardFilled)
	card.Fill = frostTint()
	card.Frost = 4
	// The card floors itself at Space(24) x Space(12) — 96x48 at the
	// default base of 4 — and the stack centres it there.
	const cardW, cardH = 96, 48
	img := frostStack(t, card)
	assertFrostBlur(t, img, (frostSceneW-cardW)/2, (frostSceneH-cardH)/2, cardW, cardH)
}
