package canvas

import (
	"bytes"
	"errors"
	"fmt"
	"image"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
)

// Image size limits for DecodeImage. A header can declare far more pixels
// than the file holds; a 16384-pixel side and 64 million pixels in total
// bound the allocation before any pixels are decoded.
const (
	// MaxImageSide is the largest width or height DecodeImage accepts.
	MaxImageSide = 16384
	// MaxImagePixels is the largest width times height DecodeImage accepts.
	MaxImagePixels = 64_000_000
)

// ErrImageTooLarge is returned by DecodeImage when a header declares an
// image over MaxImageSide or MaxImagePixels. The returned error wraps it,
// so test with errors.Is.
var ErrImageTooLarge = errors.New("canvas: image too large")

// DecodeImage reads an encoded image from data after checking its header:
// an image wider or taller than MaxImageSide, or larger than MaxImagePixels
// in total, is refused with an error wrapping ErrImageTooLarge without
// decoding its pixels. It registers the formats glimmer's callers decode:
// PNG, JPEG, GIF, BMP, TIFF and WebP.
func DecodeImage(data []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if cfg.Width > MaxImageSide || cfg.Height > MaxImageSide || cfg.Width*cfg.Height > MaxImagePixels {
		return nil, fmt.Errorf("%w: %dx%d", ErrImageTooLarge, cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	return img, nil
}
