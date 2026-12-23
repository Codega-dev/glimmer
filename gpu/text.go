package gpu

import (
	"bytes"
	"image"
	"image/color"
	"math"
	"sync"
	"unicode/utf8"

	"github.com/go-text/typesetting/font"
	"github.com/hajimehoshi/ebiten/v2"
	text "github.com/hajimehoshi/ebiten/v2/text/v2"

	"github.com/ricochet2200/glimmer/canvas"
)

// This file is the ebiten (GPU) text path: it draws through ebiten's text/v2,
// which shapes with go-text/typesetting and caches a per-size glyph atlas — the
// battle-tested live-app renderer. Its metrics match canvas's pure-Go go-text
// engine to the pixel (same go-text version, same wght axis), so a widget
// measured with a canvas face and drawn on the GPU never diverges.

const (
	weightRegular = 400
	baseEmPx      = 14
)

var (
	wghtTag = text.MustParseTag("wght")
	ligaTag = text.MustParseTag("liga")
)

var (
	srcMu    sync.Mutex
	srcCache = map[string]*text.GoTextFaceSource{}
)

func bundledSource(fam canvas.Family, italic bool) *text.GoTextFaceSource {
	return cachedSource(canvas.BundledFont(fam, italic))
}

// cachedSource parses the embedded font file name, whose bytes are b, once.
func cachedSource(name string, b []byte) *text.GoTextFaceSource {
	srcMu.Lock()
	defer srcMu.Unlock()
	if s, ok := srcCache[name]; ok {
		return s
	}
	s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		panic("gpu: parse " + name + ": " + err.Error())
	}
	srcCache[name] = s
	return s
}

// faceKey names a face of a bundled family, or of the fallback font when
// fallback holds its file.
type faceKey struct {
	fallback string
	fam      canvas.Family
	sizePx   float64
	weight   int
	italic   bool
}

// faceCacheMax bounds the face cache, which keys on the exact size; when full
// the least recently used face is evicted, as on the CPU backend, so the sizes
// in current use survive instead of the whole cache rebuilding in one frame.
const faceCacheMax = 512

// gpuFaceEntry is one cached face and the tick it was last used. The entry is
// allocated only on insert, so a cache hit updates lastUsed without allocating.
type gpuFaceEntry struct {
	face     *text.GoTextFace
	lastUsed uint64
}

var faceCache = struct {
	mu    sync.Mutex
	clock uint64
	m     map[faceKey]*gpuFaceEntry
}{m: map[faceKey]*gpuFaceEntry{}}

// gotextFace returns a cached GoTextFace for (family, pixel size, weight,
// italic). Discretionary ligatures are disabled so glyphs map 1:1 to runes (the
// caret model places one stop per rune). Faces are cached because GoTextFace
// builds a per-size glyph atlas. The size is the one asked for, never one a
// cache rounded, so the glyphs match the CPU face the text was measured with.
func gotextFace(fam canvas.Family, sizePx float64, weight int, italic bool) *text.GoTextFace {
	if sizePx <= 0 {
		sizePx = baseEmPx
	}
	if weight <= 0 {
		weight = weightRegular
	}
	key := faceKey{fam: fam, sizePx: sizePx, weight: weight, italic: italic}
	return cachedFace(key, func() *text.GoTextFaceSource { return bundledSource(fam, italic) })
}

// cachedFace returns the face of key, built over the source src gives on first
// use.
func cachedFace(key faceKey, src func() *text.GoTextFaceSource) *text.GoTextFace {
	faceCache.mu.Lock()
	defer faceCache.mu.Unlock()
	if e, ok := faceCache.m[key]; ok {
		faceCache.clock++
		e.lastUsed = faceCache.clock
		return e.face
	}
	f := customFace(src(), key.sizePx, key.weight)
	if len(faceCache.m) >= faceCacheMax {
		var (
			victim     faceKey
			oldest     uint64
			haveVictim bool
		)
		for k, e := range faceCache.m {
			if !haveVictim || e.lastUsed < oldest {
				victim, oldest, haveVictim = k, e.lastUsed, true
			}
		}
		if haveVictim {
			delete(faceCache.m, victim)
		}
	}
	faceCache.clock++
	faceCache.m[key] = &gpuFaceEntry{face: f, lastUsed: faceCache.clock}
	return f
}

// customFace builds a GoTextFace from arbitrary font bytes at sizePx / weight /
// slant — the host's custom-font path. The source parse is the caller's to
// cache; this is called by NewEbitenFaceBytes which hosts wrap in their registry.
func customFace(src *text.GoTextFaceSource, sizePx float64, weight int) *text.GoTextFace {
	if sizePx <= 0 {
		sizePx = baseEmPx
	}
	if weight <= 0 {
		weight = weightRegular
	}
	f := &text.GoTextFace{Source: src, Size: sizePx}
	f.SetVariation(wghtTag, float32(weight))
	f.SetFeature(ligaTag, 0)
	return f
}

// ebitenFace is the GPU canvas.Face: it wraps a GoTextFace and reports metrics
// through go-text, so measuring against it matches what the widget draws (same
// shaper, kerning, wght axis). Oblique shears the draw transform about the
// baseline (see EbitenSurface.DrawText) with advances untouched, so measure
// and paint agree exactly as on the CPU backend.
//
// weight and italic choose the cut of the fallback font that draws characters
// f lacks; zero values stand for regular upright text.
type ebitenFace struct {
	f       *text.GoTextFace
	oblique bool
	weight  int
	italic  bool
}

func (e *ebitenFace) Height() int { return faceTextHeight(e.f) }
func (e *ebitenFace) Ascent() int { return faceAscentPx(e.f) }
func (e *ebitenFace) Advance(s string) int {
	if s == "" {
		return 0
	}
	s = canvas.SingleLine(s)
	if line := e.layout(s); line != nil {
		return int(math.Round(line.advance))
	}
	return int(math.Round(text.Advance(s, e.f)))
}

func (e *ebitenFace) CapHeight() int {
	h := int(math.Round(e.f.Metrics().CapHeight))
	if h < 1 {
		h = e.Ascent()
	}
	return h
}

func (e *ebitenFace) CaretOffsets(s string) []int { return faceCaretOffsets(e, s) }

// GoTextFace exposes the wrapped face for callers that still need the ebiten
// text/v2 face directly (advanced layout, previews).
func (e *ebitenFace) GoTextFace() *text.GoTextFace { return e.f }

func faceAscent(f *text.GoTextFace) float64 { return f.Metrics().HAscent }

func faceTextHeight(f *text.GoTextFace) int {
	m := f.Metrics()
	h := int(math.Ceil(m.HAscent + m.HDescent))
	if h < 1 {
		h = 1
	}
	return h
}

func faceAscentPx(f *text.GoTextFace) int { return int(math.Round(faceAscent(f))) }

// faceCaretOffsets places one caret stop per rune of s. It only reads the
// layout e.layout returns (see mixedLine's invariant): a cached line's
// byteX map is shared and never written here.
func faceCaretOffsets(e *ebitenFace, s string) []int {
	s = canvas.SingleLine(s)
	runes := []rune(s)
	out := make([]int, len(runes)+1)
	if len(runes) == 0 {
		return out
	}
	var byteX map[int]float64
	var advance float64
	if line := e.layout(s); line != nil {
		byteX, advance = line.byteX, line.advance
	} else {
		byteX, advance = glyphOrigins(s, e.f), text.Advance(s, e.f)
	}
	b := 0
	pen := 0.0
	for i, r := range runes {
		if x, ok := byteX[b]; ok {
			pen = x
		}
		out[i] = int(math.Round(pen))
		b += utf8.RuneLen(r)
	}
	out[len(runes)] = int(math.Round(advance))
	return out
}

// glyphOrigins maps the byte each cluster of s starts at to its pen position.
func glyphOrigins(s string, f *text.GoTextFace) map[int]float64 {
	glyphs := text.AppendGlyphs(nil, s, f, nil)
	byteX := make(map[int]float64, len(glyphs))
	for _, g := range glyphs {
		if _, seen := byteX[g.StartIndexInBytes]; !seen {
			byteX[g.StartIndexInBytes] = g.OriginX
		}
	}
	return byteX
}

// NewEbitenFace returns a canvas.Face over one of the bundled families at
// sizePx / weight (the wght axis) / slant — the live-app face constructor.
func NewEbitenFace(fam canvas.Family, sizePx float64, weight int, italic bool) canvas.Face {
	return &ebitenFace{f: gotextFace(fam, sizePx, weight, italic), weight: weight, italic: italic}
}

// NewEbitenFaceBytes returns a canvas.Face over custom font bytes at sizePx /
// weight — a host custom-font path (the host's font store). Each call parses the
// bytes, so hosts should cache the returned Face by (bytes, size, weight).
func NewEbitenFaceBytes(raw []byte, sizePx float64, weight int, italic bool) (canvas.Face, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return &ebitenFace{f: customFace(src, sizePx, weight), weight: weight, italic: italic}, nil
}

// FaceSourceOf builds a CPU canvas.FaceSource over the go-text font an ebiten
// GoTextFaceSource already parsed, so the CPU side never parses the file a
// second time. It reports false when src's UnsafeInternal is not a go-text
// *font.Face (ebiten changed it) — the caller falls back to parsing. ttf is
// kept as the source's raw bytes for embedding.
func FaceSourceOf(src *text.GoTextFaceSource, ttf []byte) (*canvas.FaceSource, bool) {
	if src == nil {
		return nil, false
	}
	f, ok := src.UnsafeInternal().(*font.Face)
	if !ok || f == nil || f.Font == nil {
		return nil, false
	}
	return canvas.FaceSourceFromFont(f.Font, ttf), true
}

// WrapGoTextFace adapts an already-built ebiten text/v2 face into a canvas.Face.
// Host font registries (e.g. a host font store) that manage their own
// GoTextFaceSource cache use this to hand render a canvas.Face without this
// package re-parsing the font bytes — the resolved face draws on the GPU and
// no-ops on a CPU surface.
func WrapGoTextFace(f *text.GoTextFace) canvas.Face { return &ebitenFace{f: f} }

// WrapGoTextFaceOblique adapts an already-built face over UPRIGHT bytes into
// an oblique-shearing canvas.Face. Registries use it on the degrade path when
// no slanted cut exists and canvas.ObliqueAllowed permits synthesis; real
// italic sources always take WrapGoTextFace over the italic file instead.
func WrapGoTextFaceOblique(f *text.GoTextFace) canvas.Face {
	return &ebitenFace{f: f, oblique: true, italic: true}
}

// NewFace satisfies canvas.Surface: an ebiten face over the bundled family, at
// full weight fidelity (the wght axis).
func (s *EbitenSurface) NewFace(fam canvas.Family, sizePx float64, weight int, italic bool) canvas.Face {
	return NewEbitenFace(fam, sizePx, weight, italic)
}

// DrawText draws str with its baseline origin at dot, in colour c, using face.
// The face must be a gpu ebiten face (NewFace / NewEbitenFace / the resolver);
// a foreign (CPU) face no-ops — text falls to the CPU backend instead.
// An oblique face shears about the baseline (ascenders lean right, the
// baseline itself is unmoved), so slanted runs keep the advances measure
// reported.
func (s *EbitenSurface) DrawText(str string, face canvas.Face, dot image.Point, c color.Color) {
	df, dual := face.(*canvas.DualFace)
	if dual {
		face = df.GPU
	}
	ef, ok := face.(*ebitenFace)
	if !ok || str == "" {
		return
	}
	str = canvas.SingleLine(str)
	if dual {
		// The line was measured with the CPU half, which knows its weight.
		if weight, italic, ok := canvas.FaceStyle(df.CPU); ok {
			styled := *ef
			styled.weight, styled.italic = weight, italic
			ef = &styled
		}
	}
	if line := ef.layout(str); line != nil {
		s.drawLine(line, ef, dot, c)
		return
	}
	asc := faceAscentPx(ef.f)
	op := &text.DrawOptions{}
	if ef.oblique {
		op.GeoM = obliqueGeoM(dot, asc)
	} else {
		op.GeoM.Translate(float64(dot.X), float64(dot.Y)-float64(asc))
	}
	op.ColorScale.ScaleWithColor(canvas.Premultiply(c))
	// text.Draw would take a '\n' as a line break with the zero LineSpacing set
	// here — every line overstruck onto the first. The contract is one line.
	text.Draw(s.dst, str, ef.f, op)
}

// obliqueGeoM maps layout-space text (baseline at y=asc) to device space
// with the baseline at dot, sheared by canvas.ObliqueSkew about the
// baseline: x' = x + skew*(asc-y) + dot.X, y' = y + dot.Y - asc. Points
// on the baseline are translated only; ascenders shift right; horizontal
// distances are preserved, so advances measured un-sheared stay exact.
func obliqueGeoM(dot image.Point, asc int) ebiten.GeoM {
	var m ebiten.GeoM
	m.SetElement(0, 0, 1)
	m.SetElement(0, 1, -canvas.ObliqueSkew)
	m.SetElement(0, 2, canvas.ObliqueSkew*float64(asc)+float64(dot.X))
	m.SetElement(1, 0, 0)
	m.SetElement(1, 1, 1)
	m.SetElement(1, 2, float64(dot.Y)-float64(asc))
	return m
}
