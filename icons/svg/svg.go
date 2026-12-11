package svg

import (
	"bytes"
	"fmt"
	"image"

	"github.com/ricochet2200/glimmer/icons/svg/internal/oksvg"
	"github.com/srwiley/rasterx"

	"github.com/ricochet2200/glimmer/icons"
)

func init() {
	// Opt SVG rasterization back in: without this import icons.Set
	// resolves built-ins from fallbacks and custom SVGs resolve nil.
	icons.RegisterRasterizer(rasterize)
}

// rasterize draws the SVG into an alpha-premultiplied RGBA image at the
// given size, then forces the RGB channels to match alpha. The result is
// pure white wherever the icon is opaque, falling to transparent where
// it isn't — i.e. a tintable mask. Callers (typically a glimmer widget)
// recolor it at draw time via canvas.Surface.DrawImageRectTinted.
//
// The SVG is fitted to the requested square (width and height = sizePx)
// regardless of its declared viewBox so callers don't need to know
// whether the source uses Material Symbols' 0 -960 960 960 viewBox or
// the older 0 0 24 24 one.
func rasterize(svg []byte, sizePx int) (*image.RGBA, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svg), oksvg.IgnoreErrorMode)
	if err != nil {
		return nil, fmt.Errorf("oksvg parse: %w", err)
	}
	// Build the viewport transform manually instead of calling icon.SetTarget.
	// SetTarget composes Translate(x-VB.X, y-VB.Y).Scale(s,s), which applies
	// the translate AFTER the scale — so the translate magnitudes need to
	// already be in target units. They aren't, which silently misplaces every
	// SVG whose viewBox has a non-zero origin (notably Material Symbols at
	// viewBox="0 -960 960 960" — content ends up 960px below the target rect,
	// fully clipped, producing a blank mask). The matrix below maps source
	// (sx,sy) → target (sx-VB.X)*scaleW, (sy-VB.Y)*scaleH correctly.
	scaleW := float64(sizePx) / icon.ViewBox.W
	scaleH := float64(sizePx) / icon.ViewBox.H
	icon.Transform = rasterx.Identity.
		Translate(-icon.ViewBox.X*scaleW, -icon.ViewBox.Y*scaleH).
		Scale(scaleW, scaleH)
	rgba := image.NewRGBA(image.Rect(0, 0, sizePx, sizePx))
	scanner := rasterx.NewScannerGV(sizePx, sizePx, rgba, rgba.Bounds())
	dasher := rasterx.NewDasher(sizePx, sizePx, scanner)
	icon.Draw(dasher, 1.0)
	// Force RGB = A on every pixel so the result is white-with-alpha
	// (premultiplied), which is the correct source format for a ColorScale
	// tint multiply at draw time. Material SVGs default to fill=black, so
	// this conversion lets a single rasterised mask serve any tint.
	for i := 0; i < len(rgba.Pix); i += 4 {
		a := rgba.Pix[i+3]
		rgba.Pix[i] = a
		rgba.Pix[i+1] = a
		rgba.Pix[i+2] = a
	}
	return rgba, nil
}
