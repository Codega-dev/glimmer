package gpu

import (
	"image/color"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

// TestDotSpritesFitTheirSheet checks that no quad reads another disc's pixels
// or past the sheet: each sprite's box, with the pixel linear filtering reads,
// is its own.
func TestDotSpritesFitTheirSheet(t *testing.T) {
	sprites, w, h := layoutDotSprites()
	right := float32(0)
	for i, sp := range sprites {
		reach := sp.r + 2
		if sp.x-reach < right || sp.x+reach > float32(w) || sp.y-reach < 0 || sp.y+reach > float32(h) {
			t.Errorf("sprite %d (%+v) leaves its cell in a %dx%d sheet", i, sp, w, h)
		}
		right = sp.x + reach
	}
}

// TestSpriteForScalesDownOnly checks the choice of disc: never enlarged, and
// never shrunk to half or less from a radius of 1 up.
func TestSpriteForScalesDownOnly(t *testing.T) {
	for r := float32(1); r <= 32; r += 0.25 {
		i, ok := spriteFor(r)
		if !ok {
			t.Fatalf("no sprite for radius %v", r)
		}
		if k := r / dotSpriteRadii[i]; k > 1 || k <= 0.5 {
			t.Errorf("radius %v drawn at %v of its sprite", r, k)
		}
	}
	if _, ok := spriteFor(33); ok {
		t.Error("a dot larger than the sheet's largest disc got a sprite")
	}
}

// TestAppendDotQuad checks a quad's place, texture and premultiplied colour.
func TestAppendDotQuad(t *testing.T) {
	sp := dotSprite{x: 20, y: 10, r: 4}
	vs, is := appendDotQuad(make([]ebiten.Vertex, 4), nil, canvas.Dot{X: 100, Y: 50, R: 3, Color: color.RGBA{R: 0xff, A: 0x80}}, sp)
	if len(vs) != 8 || len(is) != 6 || is[0] != 4 || is[5] != 7 {
		t.Fatalf("%d vertices, indices %v; want 4 more, from 4", len(vs), is)
	}
	a, c := vs[4], vs[6]
	if a.DstX != 96.25 || c.DstX != 103.75 || a.DstY != 46.25 || a.SrcX != 15 || c.SrcY != 15 {
		t.Errorf("quad from %+v to %+v", a, c)
	}
	if math.Abs(float64(a.ColorR-a.ColorA)) > 1e-6 || a.ColorG != 0 {
		t.Errorf("colour %v %v %v %v is not premultiplied", a.ColorR, a.ColorG, a.ColorB, a.ColorA)
	}
}

// TestFillDotsAnySize guards the batching: small, off-surface, empty and
// larger-than-the-sheet dots in one call, more than 16-bit indices reach.
func TestFillDotsAnySize(t *testing.T) {
	s := NewEbitenSurface(ebiten.NewImage(64, 64))
	col := color.RGBA{R: 0xff, A: 0xff}
	dots := make([]canvas.Dot, 40_000)
	for i := range dots {
		dots[i] = canvas.Dot{X: float32(i % 80), Y: float32(i % 64), R: float32(i%5) + 0.5, Color: col}
	}
	dots[20_000].R = 50
	dots[0].R = 0
	s.FillDots(dots)
	s.FillDots(nil)
	if len(dotIS)%6 != 0 || len(dotVS) != len(dotIS)/6*4 {
		t.Errorf("%d vertices for %d indices", len(dotVS), len(dotIS))
	}
}
