package icons

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"sort"
	"sync"
	"sync/atomic"

	xdraw "golang.org/x/image/draw"
)

// IconSet is the runtime view of one icon family. Implementations are
// safe to call concurrently; rasterize results are memoised internally.
//
// **invariant:** Get never panics on an unknown name (it returns nil), and the
// image returned for a given (name, size) is never mutated by the set.
type IconSet interface {
	Name() string
	Get(name string, sizePx int) image.Image
	Register(name string, svg []byte) error
	Names() []string
}

// rasterizeHook, when non-nil, rasterizes an SVG into a tintable mask.
// Set by the icons/svg leaf's init via RegisterRasterizer; without
// the leaf, SVG sources cannot rasterize (built-in icons still resolve
// through their pre-rasterized fallbacks — see RegisterImage).
var rasterizeHook func(svg []byte, sizePx int) (*image.RGBA, error)

// RegisterRasterizer installs the SVG rasterizer. Called by the
// icons/svg leaf's init; hosts wiring the leaf explicitly never
// call this directly (the blank import is the wiring).
func RegisterRasterizer(f func(svg []byte, sizePx int) (*image.RGBA, error)) {
	rasterizeHook = f
}

// Set wraps a static map of name→SVG bytes (typically populated from a
// //go:embed FS by a subpackage's init) plus pre-rasterized fallbacks and a
// rasterize cache. It implements IconSet.
//
// The fallbacks are what keep the base icon registry free of encoding/xml:
// built-in icons ship as encoded PNG masks (see RegisterPNG) decoded on first
// Get into pre-rasterized masks (see RegisterImage) that Get
// scales with golang.org/x/image/draw, so resolving them never parses SVG.
// The oksvg-backed rasterizer lives in the icons/svg leaf and
// handles only custom-registered SVGs (and crisper re-rasterization when
// linked).
//
// rasterCacheBytesMax bounds the bytes of the cached rasters of one Set (see
// the Set invariant below), counted as 4 bytes per pixel. A continuous zoom
// asks for a new size on each step; without the bound every step leaves a
// raster of every visible icon in memory for the life of the process. It is a
// var so tests can lower it.
var rasterCacheBytesMax = 16 << 20 // 16 MiB per Set

// rasterBytes is the byte cost of one sizePx×sizePx raster, counted as
// 4 bytes per pixel.
func rasterBytes(sizePx int) int { return sizePx * sizePx * 4 }

// rasterCacheTick orders cache-entry lastUsed values for LRU eviction. It is
// an atomic so a cache hit can refresh its entry without a write lock and
// without allocating.
var rasterCacheTick atomic.Uint64

// cacheEntry is one cached raster with its byte cost and the tick it was last
// used. The entry is allocated only on insert, so a cache hit updates
// lastUsed through the atomic without allocating.
type cacheEntry struct {
	img      image.Image
	bytes    int
	lastUsed atomic.Uint64
}

// rasterCacheBytesMax bounds the total cached bytes: after any Get the cached
// rasters of a Set never exceed it. Insertion evicts the least recently used
// entries until the total fits, and a raster larger than the whole limit is
// returned but not cached.
//
// **invariant:** the decoded mask and every cached raster of a name derive from what is registered under that name, and re-registering evicts both.
//
// **invariant:** the cached rasters of a Set never exceed rasterCacheBytesMax
// bytes (16 MiB by default, 4 bytes per pixel) after any Get: insertion
// evicts the least recently used entries until the total fits, and a raster
// larger than the whole limit is returned but not cached. The limit is on
// bytes, not entries, because one 512 px raster weighs as much as hundreds of
// 24 px ones.
type Set struct {
	name string

	mu         sync.RWMutex
	svgs       map[string][]byte        // name → SVG source
	imgs       map[string]image.Image   // name → pre-rasterized fallback mask
	pngs       map[string][]byte        // name → encoded PNG fallback mask, decoded on first Get
	cache      map[cacheKey]*cacheEntry // (name, size) → rasterised image
	totalBytes int                      // sum of the cached entries' bytes; guarded by mu
}

type cacheKey struct {
	name string
	size int
}

// dropNameLocked deletes every cached raster of name and lowers totalBytes.
// Callers hold s.mu for writing.
func (s *Set) dropNameLocked(name string) {
	for k := range s.cache {
		if k.name == name {
			s.totalBytes -= s.cache[k].bytes
			delete(s.cache, k)
		}
	}
}

// NewSet returns an empty Set with the given family name. Subpackages
// typically call this in an init-time builder and then Register every
// embedded asset.
func NewSet(name string) *Set {
	return &Set{
		name:  name,
		svgs:  map[string][]byte{},
		imgs:  map[string]image.Image{},
		pngs:  map[string][]byte{},
		cache: map[cacheKey]*cacheEntry{},
	}
}

// Name returns the family name (e.g. "material").
func (s *Set) Name() string { return s.name }

// Register adds an SVG under name. With the svg leaf linked, subsequent Get
// calls for that name rasterize it; without the leaf, Get falls back to a
// pre-rasterized image when one was registered via RegisterImage, else nil.
// Re-registering an existing name replaces the source and invalidates any
// cached rasterisations of it.
func (s *Set) Register(name string, svg []byte) error {
	if name == "" {
		return fmt.Errorf("icons: empty name")
	}
	if len(svg) == 0 {
		return fmt.Errorf("icons: empty svg for %q", name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.svgs[name] = append([]byte(nil), svg...)
	s.dropNameLocked(name)
	return nil
}

// RegisterImage adds a pre-rasterized tintable mask under name: a white
// with-alpha image (RGB == A, premultiplied) that Get scales to the
// requested size. Built-in icons register these so they resolve without the
// svg leaf; custom art registered only via Register needs the leaf to
// resolve. Re-registering evicts cached scalings of the name.
func (s *Set) RegisterImage(name string, img image.Image) error {
	if name == "" {
		return fmt.Errorf("icons: empty name")
	}
	if img == nil {
		return fmt.Errorf("icons: nil image for %q", name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.imgs[name] = img
	s.dropNameLocked(name)
	return nil
}

// RegisterPNG adds an encoded PNG fallback mask under name without decoding
// it: the bytes are decoded into a mask the first time Get resolves the name,
// and that decoded mask is then reused for later sizes. Built-in icon sets
// register these so linking the set costs no PNG decodes until the icons are
// drawn. Re-registering evicts cached scalings of the name and its decoded
// mask, as RegisterImage does.
func (s *Set) RegisterPNG(name string, png []byte) error {
	if name == "" {
		return fmt.Errorf("icons: empty name")
	}
	if len(png) == 0 {
		return fmt.Errorf("icons: empty png for %q", name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pngs[name] = append([]byte(nil), png...)
	delete(s.imgs, name)
	s.dropNameLocked(name)
	return nil
}

// Names returns the sorted list of registered icon names.
func (s *Set) Names() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	seen := make(map[string]bool, len(s.svgs)+len(s.imgs)+len(s.pngs))
	for n := range s.svgs {
		seen[n] = true
	}
	for n := range s.imgs {
		seen[n] = true
	}
	for n := range s.pngs {
		seen[n] = true
	}
	out := make([]string, 0, len(seen))
	for n := range seen {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// Get returns the icon rasterised at sizePx. Result is cached; subsequent
// calls with the same (name, size) return the same image.Image. Returns
// nil if the icon is unknown or rasterisation fails (notably: an SVG-only
// name without the svg leaf linked).
func (s *Set) Get(name string, sizePx int) image.Image {
	if sizePx <= 0 {
		sizePx = 24
	}
	key := cacheKey{name: name, size: sizePx}
	s.mu.RLock()
	if e := s.cache[key]; e != nil {
		// A hit stays allocation-free: the tick lives in an atomic, so no
		// map write or entry allocation happens here.
		e.lastUsed.Store(rasterCacheTick.Add(1))
		s.mu.RUnlock()
		return e.img
	}
	svg := s.svgs[name]
	fallback := s.imgs[name]
	var pngBytes []byte
	if fallback == nil {
		pngBytes = s.pngs[name]
	}
	hook := rasterizeHook
	s.mu.RUnlock()
	var img image.Image
	if svg != nil && hook != nil {
		rgba, err := hook(svg, sizePx)
		if err == nil && rgba != nil {
			img = rgba
		}
	}
	if img == nil && fallback == nil && pngBytes != nil {
		// Glimmer's own embedded icon assets: this decode stays direct.
		if decoded, err := png.Decode(bytes.NewReader(pngBytes)); err == nil && decoded != nil {
			s.mu.Lock()
			if cur := s.imgs[name]; cur != nil {
				// Another goroutine decoded first — keep that one.
				fallback = cur
			} else if curBytes, ok := s.pngs[name]; ok && bytes.Equal(curBytes, pngBytes) {
				s.imgs[name] = decoded
				fallback = decoded
			}
			s.mu.Unlock()
		}
	}
	if img == nil && fallback != nil {
		img = scaledMask(fallback, sizePx)
	}
	if img == nil {
		return nil
	}
	s.mu.Lock()
	if existing := s.cache[key]; existing != nil {
		// A racing goroutine beat us to it — keep the existing instance
		// so identity tests stay stable.
		s.mu.Unlock()
		return existing.img
	}
	n := rasterBytes(sizePx)
	if n <= rasterCacheBytesMax {
		tick := rasterCacheTick.Add(1)
		s.cache[key] = &cacheEntry{img: img, bytes: n}
		s.cache[key].lastUsed.Store(tick)
		s.totalBytes += n
		s.evictLocked()
	}
	s.mu.Unlock()
	return img
}

// evictLocked deletes least recently used cached rasters until the total fits
// rasterCacheBytesMax. Callers hold s.mu for writing.
func (s *Set) evictLocked() {
	for s.totalBytes > rasterCacheBytesMax {
		var victimKey cacheKey
		var victimTick uint64 = ^uint64(0)
		first := true
		for k, e := range s.cache {
			if t := e.lastUsed.Load(); first || t < victimTick {
				victimKey, victimTick, first = k, t, false
			}
		}
		if first {
			return // nothing left to evict
		}
		s.totalBytes -= s.cache[victimKey].bytes
		delete(s.cache, victimKey)
	}
}

// scaledMask scales a white-with-alpha mask to the requested square size.
// The result is a fresh *image.RGBA; callers cache it. Scaling uses
// CatmullRom (via x/image/draw) so a 96px fallback stays crisp down to 16px.
func scaledMask(src image.Image, sizePx int) image.Image {
	b := src.Bounds()
	if b.Dx() == sizePx && b.Dy() == sizePx {
		// Normalize to a fresh RGBA so callers never mutate the registered
		// fallback through the cache.
		dst := image.NewRGBA(image.Rect(0, 0, sizePx, sizePx))
		xdraw.Copy(dst, image.Point{}, src, b, xdraw.Src, nil)
		return dst
	}
	dst := image.NewRGBA(image.Rect(0, 0, sizePx, sizePx))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	return dst
}
