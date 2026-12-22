package gpu

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// This file holds the GPU backend's two reuse pools. Both exist for the same
// reason: an *ebiten.Image is a texture, and ebiten reclaims a dropped one via
// runtime.AddCleanup — so the Go GC, which sees a pointer-sized wrapper and not
// the megabytes of texture behind it, feels no pressure and runs no sooner.
// Allocating textures per frame therefore grows resident memory without bound
// between collections. Anything allocated on the draw path gets pooled here.
//
// Both pools are unsynchronised because ebiten draws on a single goroutine and
// neither pool's live range spans a callback into widget code.
//
// A render target handed out here is also unmanaged: a managed image shares
// an atlas page that doubles up to 16384 x 16384 and never shrinks. Every
// allocation goes through NewRenderTarget in texture.go, the only file that
// creates ebiten images.

// scratch is the reusable work texture behind DrawSurfaceClipped. It grows to
// the largest region asked for and is never shrunk — the peak is bounded by the
// window size, and a clipped composite happens often enough that holding one
// window-sized texture beats reallocating one per call.
var scratch *ebiten.Image

// acquireScratch returns a cleared w×h drawing target whose origin is (0,0),
// backed by the shared scratch texture. The result is only valid until the next
// acquireScratch call.
func acquireScratch(w, h int) *ebiten.Image {
	if w <= 0 || h <= 0 {
		return NewRenderTarget(1, 1)
	}
	if scratch == nil || scratch.Bounds().Dx() < w || scratch.Bounds().Dy() < h {
		gw, gh := w, h
		if scratch != nil {
			gw = max(gw, scratch.Bounds().Dx())
			gh = max(gh, scratch.Bounds().Dy())
			scratch.Deallocate()
		}
		scratch = NewRenderTarget(gw, gh)
	}
	sub := scratch.SubImage(image.Rect(0, 0, w, h)).(*ebiten.Image)
	sub.Clear()
	return sub
}

// maxSourceTextures caps the source-image texture cache. Past it the least
// recently used entry is evicted and its texture deallocated, so entries in
// current use survive instead of the whole cache rebuilding in one frame.
const maxSourceTextures = 512

// sourceTextureEntry is one cached upload and the tick it was last used. The
// entry is allocated only on insert, so a cache hit updates lastUsed without
// allocating.
type sourceTextureEntry struct {
	img      *ebiten.Image
	lastUsed uint64
}

// sourceTextures memoises the GPU upload of a non-ebiten source image, keyed on
// the source's identity. Without it, every DrawImageRect/DrawImageRectTinted of
// an icon re-uploads the same pixels into a brand-new texture — once per icon
// per repaint.
//
// Keying on identity assumes a source image's pixels do not change under a
// stable pointer. Every glimmer widget that generates an image (the colour
// wheel's ring and triangle, the alpha slider's wash, the icon rasteriser)
// allocates a fresh image when its content changes rather than overwriting one
// in place, which is what makes that assumption hold. A caller that mutates an
// image it has already drawn must hand over a new image, not the same one.
var sourceTextures = map[any]*sourceTextureEntry{}

// sourceTextureClock orders sourceTextures accesses for LRU eviction.
var sourceTextureClock uint64

// sourceTexture returns the *ebiten.Image for src, uploading and caching it on
// first use. Only the standard pointer-backed image types are cached — a value
// type could be uncomparable and panic as a map key, and pointer identity is
// what makes the cache sound in the first place.
func sourceTexture(src image.Image) *ebiten.Image {
	var key any
	switch s := src.(type) {
	case *image.RGBA:
		key = s
	case *image.NRGBA:
		key = s
	case *image.RGBA64:
		key = s
	case *image.NRGBA64:
		key = s
	case *image.Gray:
		key = s
	case *image.Gray16:
		key = s
	case *image.Alpha:
		key = s
	case *image.Paletted:
		key = s
	case *image.YCbCr:
		key = s
	default:
		return newSourceTexture(src)
	}
	if e, ok := sourceTextures[key]; ok {
		sourceTextureClock++
		e.lastUsed = sourceTextureClock
		return e.img
	}
	if len(sourceTextures) >= maxSourceTextures {
		var (
			victim     any
			oldest     uint64
			haveVictim bool
		)
		for k, e := range sourceTextures {
			if !haveVictim || e.lastUsed < oldest {
				victim, oldest, haveVictim = k, e.lastUsed, true
			}
		}
		if haveVictim {
			sourceTextures[victim].img.Deallocate()
			delete(sourceTextures, victim)
		}
	}
	sourceTextureClock++
	img := newSourceTexture(src)
	sourceTextures[key] = &sourceTextureEntry{img: img, lastUsed: sourceTextureClock}
	return img
}
