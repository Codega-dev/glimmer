package gpu

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

// dotSpriteRadii are the discs of the dot sheet. A dot is drawn from the
// smallest disc at least as large as itself, so a sprite is only ever scaled
// down, by less than half for a radius of 1 or more, which linear filtering
// samples without aliasing.
var dotSpriteRadii = [...]float32{1, 2, 4, 8, 16, 32}

// dotSpritePad is the transparent margin round each disc: the pixel the
// anti-aliased edge spreads over plus one the linear filter reads.
const dotSpritePad = 2

// dotSprite is one disc of the sheet: its centre and radius in sheet pixels.
type dotSprite struct{ x, y, r float32 }

// The dot sheet is one managed source texture, so every batch is one draw
// call. It is built on the first FillDots, inside the game loop, and lives as
// long as the process.
var (
	dotSheet   *ebiten.Image
	dotSprites [len(dotSpriteRadii)]dotSprite
	dotVS      []ebiten.Vertex
	dotIS      []uint32
)

// layoutDotSprites places the discs side by side and returns the sheet size.
func layoutDotSprites() (sprites [len(dotSpriteRadii)]dotSprite, w, h int) {
	for i, r := range dotSpriteRadii {
		half := int(r) + dotSpritePad
		sprites[i] = dotSprite{x: float32(w + half), y: float32(half), r: r}
		w += 2 * half
		h = max(h, 2*half)
	}
	return sprites, w, h
}

// ensureDotSheet rasterises the discs with the CPU rasteriser and uploads
// them once.
func ensureDotSheet() {
	if dotSheet != nil {
		return
	}
	sprites, w, h := layoutDotSprites()
	sheet := canvas.NewCPUSurface(w, h)
	for _, sp := range sprites {
		canvas.DrawFilledCircle(sheet, float64(sp.x), float64(sp.y), float64(sp.r), color.White)
	}
	dotSprites = sprites
	dotSheet = newSourceTexture(sheet.Image())
}

// spriteFor returns the sheet's disc for a dot of radius r, and false when r
// is larger than every disc.
func spriteFor(r float32) (int, bool) {
	for i, sr := range dotSpriteRadii {
		if r <= sr {
			return i, true
		}
	}
	return 0, false
}

// FillDots implements canvas.DotSurface: every dot is a textured quad, and a
// run of dots is one draw call. A dot larger than the sheet's largest disc is
// one path, between the runs, so the order holds.
func (s *EbitenSurface) FillDots(dots []canvas.Dot) {
	if s.dst.Bounds().Empty() {
		return
	}
	ensureDotSheet()
	clip := s.dst.Bounds()
	x0, y0 := float32(clip.Min.X), float32(clip.Min.Y)
	x1, y1 := float32(clip.Max.X), float32(clip.Max.Y)
	vs, is := dotVS[:0], dotIS[:0]
	op := &ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha, Filter: ebiten.FilterLinear}
	flush := func() {
		if len(is) > 0 {
			s.dst.DrawTriangles32(vs, is, dotSheet, op)
		}
		vs, is = vs[:0], is[:0]
	}
	for _, d := range dots {
		if d.R <= 0 || d.Color.A == 0 ||
			d.X+d.R+1 < x0 || d.X-d.R-1 > x1 || d.Y+d.R+1 < y0 || d.Y-d.R-1 > y1 {
			continue
		}
		i, ok := spriteFor(d.R)
		if !ok {
			flush()
			canvas.DrawFilledCircle(s, float64(d.X), float64(d.Y), float64(d.R), d.Color)
			continue
		}
		vs, is = appendDotQuad(vs, is, d, dotSprites[i])
	}
	flush()
	dotVS, dotIS = vs, is
}

// appendDotQuad appends the quad that draws d from sp: the disc and the one
// pixel its anti-aliased edge spreads over, scaled together.
func appendDotQuad(vs []ebiten.Vertex, is []uint32, d canvas.Dot, sp dotSprite) ([]ebiten.Vertex, []uint32) {
	src := sp.r + 1
	dst := src * d.R / sp.r
	// Straight alpha to the premultiplied multiplier of a white disc.
	a := float32(d.Color.A) / 255
	v := ebiten.Vertex{
		ColorR: float32(d.Color.R) / 255 * a,
		ColorG: float32(d.Color.G) / 255 * a,
		ColorB: float32(d.Color.B) / 255 * a,
		ColorA: a,
	}
	base := uint32(len(vs))
	for _, c := range [4][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}} {
		v.DstX, v.DstY = d.X+c[0]*dst, d.Y+c[1]*dst
		v.SrcX, v.SrcY = sp.x+c[0]*src, sp.y+c[1]*src
		vs = append(vs, v)
	}
	return vs, append(is, base, base+1, base+2, base, base+2, base+3)
}

// Compile-time assertion that EbitenSurface offers the batched dots.
var _ canvas.DotSurface = (*EbitenSurface)(nil)
