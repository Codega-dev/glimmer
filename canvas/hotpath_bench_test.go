package canvas

import (
	"image"
	"image/color"
	"testing"
)

// BenchmarkDrawSurfaceClipped is one clipped 64×64 blit onto a 1920×1080
// surface: the rounded-corner gradient seam, once per gradient-filled widget
// per frame.
func BenchmarkDrawSurfaceClipped(b *testing.B) {
	dst := NewCPUSurface(1920, 1080)
	src := NewCPUSurface(64, 64)
	src.FillRect(image.Rect(0, 0, 64, 64), color.RGBA{0, 0, 255, 255})
	clip := &Path{}
	clip.MoveTo(908, 500)
	clip.LineTo(956, 500)
	clip.QuadTo(964, 500, 964, 508)
	clip.LineTo(964, 556)
	clip.QuadTo(964, 564, 956, 564)
	clip.LineTo(908, 564)
	clip.QuadTo(900, 564, 900, 556)
	clip.LineTo(900, 508)
	clip.QuadTo(900, 500, 908, 500)
	clip.Close()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dst.DrawSurfaceClipped(src, image.Pt(900, 500), clip)
	}
}
