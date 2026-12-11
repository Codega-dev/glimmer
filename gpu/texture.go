package gpu

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// This file is the only place in glimmer that creates an ebiten image.
// Every render target glimmer hands out is an unmanaged ebiten image: a
// managed render target shares an atlas page that doubles up to
// 16384 x 16384 and never shrinks, and 512 MB for a 52 MB image was
// measured on 2026-11-27. Source images stay managed so their draws batch.

// NewRenderTarget returns a w×h unmanaged ebiten image for use as a glimmer
// render target. An unmanaged image gets a texture of its own size (rounded
// up to powers of two by the driver layer) that is freed with the image,
// instead of sharing an atlas page that doubles up to 16384 x 16384 and never
// shrinks; 512 MB for a 52 MB image was measured on 2026-11-27. A glimmer
// render target is an unmanaged ebiten image, and this file is the only place
// glimmer creates an ebiten image.
func NewRenderTarget(w, h int) *ebiten.Image {
	return ebiten.NewImageWithOptions(image.Rect(0, 0, w, h), &ebiten.NewImageOptions{Unmanaged: true})
}

// newSourceTexture uploads src as a managed image. A source stays managed so
// that icon and glyph draws batch on the shared source page.
func newSourceTexture(src image.Image) *ebiten.Image {
	return ebiten.NewImageFromImage(src)
}

// newWhiteTexel builds the 3×3 managed white image EbitenSurface's batched
// rect fills draw against. It stays managed: it is a source texel, never a
// render target.
func newWhiteTexel() *ebiten.Image {
	return ebiten.NewImage(3, 3)
}
