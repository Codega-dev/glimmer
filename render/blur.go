package render

import (
	"image"
	"sync"
)

// blurPasses is the number of box-blur passes BlurImage runs per axis; three
// passes approximate a Gaussian closely enough for a backdrop.
const blurPasses = 3

// blurDirectRadiusMax is the largest radius BlurImage blurs at full
// resolution. Above it the image is downscaled by an integer factor, blurred
// and scaled back, so the per-pixel work stays bounded for large radii.
const blurDirectRadiusMax = 8

// BlurImage returns a blurred copy of src carrying src.Bounds(). It runs three
// box-blur passes per axis over premultiplied RGBA, so a transparent pixel
// contributes nothing and never darkens its neighbours; a sample past an edge
// is the edge pixel itself.
//
// A radius of 0 or less returns a new copy of src; an empty src returns an
// empty image with its bounds. When the radius is above blurDirectRadiusMax
// the image is downscaled by an integer factor, blurred and scaled back with
// bilinear interpolation; the factor and the scaling use integer arithmetic
// only, so the output is byte-identical on every run and machine.
func BlurImage(src image.Image, radius int) *image.RGBA {
	b := src.Bounds()
	if b.Empty() {
		return &image.RGBA{Rect: b}
	}
	if radius <= 0 {
		return copyImage(src, b)
	}
	f := 1
	if radius > blurDirectRadiusMax {
		f = (radius + 11) / 12
		if f < 2 {
			f = 2
		}
	}
	pre := premultiply(src, b)
	if f > 1 {
		small := boxDownscale(pre, f)
		rSmall := radius / f
		if rSmall < 1 {
			rSmall = 1
		}
		boxBlurPasses(small, max(1, rSmall/blurPasses))
		pre = upscaleBilinear(small, b)
	} else {
		boxBlurPasses(pre, max(1, radius/blurPasses))
	}
	return unpremultiply(pre)
}

// blurKey identifies one cached blur result: the source image's identity and
// the radius.
type blurKey struct {
	src    image.Image
	radius int
}

// blurCache memoises BlurredImage results. Like gradientLayers it holds at
// most blurCacheMax entries and is cleared wholesale when full.
var (
	blurMu    sync.Mutex
	blurCache = map[blurKey]*image.RGBA{}
	blurCount int
)

const blurCacheMax = 16

// BlurredImage returns BlurImage(src, radius) behind a cache keyed by the
// source image's identity and the radius, holding at most blurCacheMax
// results and cleared wholesale when full. It is safe for concurrent use; an
// src whose dynamic type is not comparable is blurred without caching.
//
// A cached src must not be mutated: the cache keys on the image value and
// hands back the same result for the same key, so a changed picture is a new
// image value.
func BlurredImage(src image.Image, radius int) *image.RGBA {
	blurMu.Lock()
	defer blurMu.Unlock()
	if !srcCacheable(src) {
		return BlurImage(src, radius)
	}
	k := blurKey{src: src, radius: radius}
	if d, ok := blurCache[k]; ok {
		return d
	}
	d := BlurImage(src, radius)
	if blurCount >= blurCacheMax {
		clear(blurCache)
		blurCount = 0
	}
	blurCache[k] = d
	blurCount++
	return d
}

// srcCacheable reports whether src's dynamic type is comparable, so it can
// key the cache. Indexing a map with a non-comparable key panics, so the
// check probes with a lookup and recovers rather than reaching for reflect,
// which the framework discipline keeps out of glimmer's APIs. Callers must
// hold blurMu: the probe reads blurCache.
func srcCacheable(src image.Image) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	_, ok = blurCache[blurKey{src: src}]
	return ok
}

// copyImage returns a new *image.RGBA of src's pixels over src's bounds.
func copyImage(src image.Image, b image.Rectangle) *image.RGBA {
	w, h := b.Dx(), b.Dy()
	d := &image.RGBA{Rect: b, Pix: make([]byte, 4*w*h), Stride: 4 * w}
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r32, g32, b32, a32 := src.At(x, y).RGBA()
			d.Pix[i+0] = byte((r32 + 128) / 257)
			d.Pix[i+1] = byte((g32 + 128) / 257)
			d.Pix[i+2] = byte((b32 + 128) / 257)
			d.Pix[i+3] = byte((a32 + 128) / 257)
			i += 4
		}
	}
	return d
}

// premultiply returns src as premultiplied 8-bit RGBA over src's bounds, so a
// blur pass averages transparent pixels as zero instead of as their raw
// colour.
func premultiply(src image.Image, b image.Rectangle) *image.RGBA {
	w, h := b.Dx(), b.Dy()
	d := &image.RGBA{Rect: b, Pix: make([]byte, 4*w*h), Stride: 4 * w}
	i := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r32, g32, b32, a32 := src.At(x, y).RGBA()
			a8 := int((a32 + 128) / 257)
			d.Pix[i+0] = byte((int(r32)*a8 + 32767) / 65535)
			d.Pix[i+1] = byte((int(g32)*a8 + 32767) / 65535)
			d.Pix[i+2] = byte((int(b32)*a8 + 32767) / 65535)
			d.Pix[i+3] = byte(a8)
			i += 4
		}
	}
	return d
}

// unpremultiply divides premultiplied channels back by alpha, in place. A
// fully transparent pixel keeps its zero channels.
func unpremultiply(d *image.RGBA) *image.RGBA {
	b := d.Rect
	for ly := 0; ly < b.Dy(); ly++ {
		base := ly * d.Stride
		for lx := 0; lx < b.Dx(); lx++ {
			i := base + lx*4
			a := int(d.Pix[i+3])
			if a == 0 {
				d.Pix[i+0], d.Pix[i+1], d.Pix[i+2] = 0, 0, 0
				continue
			}
			for c := 0; c < 3; c++ {
				d.Pix[i+c] = byte((int(d.Pix[i+c])*255 + a/2) / a)
			}
		}
	}
	return d
}

// boxDownscale averages f×f blocks of pre into an image of
// ((w+f-1)/f, (h+f-1)/f); the edge blocks average only the pixels that exist.
func boxDownscale(pre *image.RGBA, f int) *image.RGBA {
	w, h := pre.Rect.Dx(), pre.Rect.Dy()
	sw, sh := (w+f-1)/f, (h+f-1)/f
	d := &image.RGBA{Rect: image.Rect(0, 0, sw, sh), Pix: make([]byte, 4*sw*sh), Stride: 4 * sw}
	for j := 0; j < sh; j++ {
		y0 := j * f
		y1 := min(y0+f, h)
		for i := 0; i < sw; i++ {
			x0 := i * f
			x1 := min(x0+f, w)
			n := (y1 - y0) * (x1 - x0)
			half := n / 2
			for c := 0; c < 4; c++ {
				sum := 0
				for yy := y0; yy < y1; yy++ {
					base := yy * pre.Stride
					for xx := x0; xx < x1; xx++ {
						sum += int(pre.Pix[base+xx*4+c])
					}
				}
				d.Pix[(j*sw+i)*4+c] = byte((sum + half) / n)
			}
		}
	}
	return d
}

// upscaleBilinear scales small back to dst's size with endpoint-aligned
// bilinear interpolation, in integer arithmetic only.
func upscaleBilinear(small *image.RGBA, dst image.Rectangle) *image.RGBA {
	w, h := dst.Dx(), dst.Dy()
	sw, sh := small.Rect.Dx(), small.Rect.Dy()
	out := &image.RGBA{Rect: dst, Pix: make([]byte, 4*w*h), Stride: 4 * w}
	for ly := 0; ly < h; ly++ {
		sy0, fy, dy := mapCoord(ly, h, sh)
		sy1 := min(sy0+1, sh-1)
		base0 := sy0 * small.Stride
		base1 := sy1 * small.Stride
		wy0 := int64(dy - fy)
		wy1 := int64(fy)
		den := int64(dy)
		for lx := 0; lx < w; lx++ {
			sx0, fx, dx := mapCoord(lx, w, sw)
			sx1 := min(sx0+1, sw-1)
			wx0 := int64(dx - fx)
			wx1 := int64(fx)
			den *= int64(dx)
			i00 := base0 + sx0*4
			i01 := base0 + sx1*4
			i10 := base1 + sx0*4
			i11 := base1 + sx1*4
			o := (ly*w + lx) * 4
			for c := 0; c < 4; c++ {
				num := int64(small.Pix[i00+c])*wx0*wy0 +
					int64(small.Pix[i01+c])*wx1*wy0 +
					int64(small.Pix[i10+c])*wx0*wy1 +
					int64(small.Pix[i11+c])*wx1*wy1
				out.Pix[o+c] = byte((num + den/2) / den)
			}
			den /= int64(dx)
		}
	}
	return out
}

// mapCoord maps output coordinate i of an n-pixel axis onto an m-pixel
// source, endpoint-aligned: i 0 lands on source 0 and i n-1 on source m-1.
// It returns the source pixel, the fractional offset and the denominator.
func mapCoord(i, n, m int) (pos, frac, denom int) {
	if n == 1 {
		return 0, 0, 1
	}
	num := i * (m - 1)
	return num / (n - 1), num % (n - 1), n - 1
}

// boxBlurPasses runs blurPasses horizontal+vertical box-blur passes of the
// given radius over d in place.
func boxBlurPasses(d *image.RGBA, pass int) {
	w, h := d.Rect.Dx(), d.Rect.Dy()
	colA := make([]int32, 4*w)
	colB := make([]int32, 4*w)
	rowA := make([]int32, 4*h)
	rowB := make([]int32, 4*h)
	for i := 0; i < blurPasses; i++ {
		for ly := 0; ly < h; ly++ {
			readRow(d, ly, colA)
			boxBlurAxis(colA, colB, w, pass)
			writeRow(d, ly, colB)
		}
		for lx := 0; lx < w; lx++ {
			readCol(d, lx, rowA)
			boxBlurAxis(rowA, rowB, h, pass)
			writeCol(d, lx, rowB)
		}
	}
}

// boxBlurAxis box-blurs one channel-interleaved line of n pixels with a
// window of 2k+1, samples past either edge as the edge pixel, and rounds
// half up. src and dst must not alias.
func boxBlurAxis(src, dst []int32, n, k int) {
	if n == 0 {
		return
	}
	if k < 1 {
		k = 1
	}
	win := 2*k + 1
	half := win / 2
	for c := 0; c < 4; c++ {
		sum := 0
		for j := -k; j <= k; j++ {
			sum += int(src[clampIdx(j, n)*4+c])
		}
		dst[c] = int32((sum + half) / win)
		for i := 1; i < n; i++ {
			sum += int(src[clampIdx(i+k, n)*4+c]) - int(src[clampIdx(i-1-k, n)*4+c])
			dst[i*4+c] = int32((sum + half) / win)
		}
	}
}

func clampIdx(i, n int) int {
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

func readRow(d *image.RGBA, ly int, buf []int32) {
	base := ly * d.Stride
	for lx := 0; lx < d.Rect.Dx(); lx++ {
		i := base + lx*4
		buf[lx*4+0] = int32(d.Pix[i])
		buf[lx*4+1] = int32(d.Pix[i+1])
		buf[lx*4+2] = int32(d.Pix[i+2])
		buf[lx*4+3] = int32(d.Pix[i+3])
	}
}

func writeRow(d *image.RGBA, ly int, buf []int32) {
	base := ly * d.Stride
	for lx := 0; lx < d.Rect.Dx(); lx++ {
		i := base + lx*4
		d.Pix[i] = byte(buf[lx*4+0])
		d.Pix[i+1] = byte(buf[lx*4+1])
		d.Pix[i+2] = byte(buf[lx*4+2])
		d.Pix[i+3] = byte(buf[lx*4+3])
	}
}

func readCol(d *image.RGBA, lx int, buf []int32) {
	for ly := 0; ly < d.Rect.Dy(); ly++ {
		i := ly*d.Stride + lx*4
		buf[ly*4+0] = int32(d.Pix[i])
		buf[ly*4+1] = int32(d.Pix[i+1])
		buf[ly*4+2] = int32(d.Pix[i+2])
		buf[ly*4+3] = int32(d.Pix[i+3])
	}
}

func writeCol(d *image.RGBA, lx int, buf []int32) {
	for ly := 0; ly < d.Rect.Dy(); ly++ {
		i := ly*d.Stride + lx*4
		d.Pix[i] = byte(buf[ly*4+0])
		d.Pix[i+1] = byte(buf[ly*4+1])
		d.Pix[i+2] = byte(buf[ly*4+2])
		d.Pix[i+3] = byte(buf[ly*4+3])
	}
}