package canvas

import (
	"strings"
	"sync"

	"github.com/go-text/typesetting/font"
	"github.com/ricochet2200/glimmer/render/fonts"
)

// Family selects one of glimmer's three bundled typefaces (render.Family is an
// alias of it). Sans is the UI/body face (Geist), Mono the code face
// (Geist Mono), Serif the heading face (Roboto Serif).
type Family int

const (
	FamilySans Family = iota
	FamilyMono
	FamilySerif
)

// TypefaceName returns the human-facing name of the bundled typeface backing
// the family, for display in type-scale browsers and property panels.
func (f Family) TypefaceName() string {
	switch f {
	case FamilyMono:
		return "Geist Mono"
	case FamilySerif:
		return "Roboto Serif"
	default:
		return "Geist"
	}
}

// BundledFont returns the file name and TrueType bytes of the bundled cut of fam
// (italic selects the italic file). It is the one place the family→file table
// and the embedded lookup live; the CPU, GPU and PDF backends all build on it.
//
// **invariant:** every Family value resolves to an embedded font; a missing
// file is a build defect and panics rather than returning nil bytes.
func BundledFont(fam Family, italic bool) (name string, ttf []byte) {
	name = familyFile(fam, italic)
	ttf = fonts.Optional(name)
	if ttf == nil {
		panic("canvas: missing embedded font " + name)
	}
	return name, ttf
}

func familyFile(fam Family, italic bool) string {
	switch fam {
	case FamilyMono:
		if italic {
			return "GeistMono-Italic-Variable.ttf"
		}
		return "GeistMono-Variable.ttf"
	case FamilySerif:
		if italic {
			return "RobotoSerif-Italic-Variable.ttf"
		}
		return "RobotoSerif-Variable.ttf"
	default:
		if italic {
			return "Geist-Italic-Variable.ttf"
		}
		return "Geist-Variable.ttf"
	}
}

// SingleLine is what a line break means to every single-baseline text call in
// glimmer — Surface.DrawText, Face.Advance, Face.CaretOffsets: it is drawn and
// measured as one space. Those calls take ONE baseline, so a break has nowhere
// to go; left to the shapers it went somewhere wrong instead, and differently
// per backend (ebiten's text.Draw restarts each line at the origin with zero
// line spacing, overstriking every line onto the first; the CPU shaper runs
// through the break as a glyph). Widgets that lay out multiple lines split
// the text themselves and call once per line; a widget that wants a different
// single-line reading (Label collapses to the first line plus an ellipsis)
// rewrites the text before it reaches these calls.
//
// The mapping is rune for rune ("\r\n" becomes two spaces) so it preserves
// rune count: CaretOffsets indexes stay valid against the caller's original
// string. Every character that Unicode counts as a line break is one, as it is
// for ebiten: text pasted from a word processor has vertical tabs. Returns s
// itself when it holds no break.
func SingleLine(s string) string {
	for i := 0; i < len(s); i++ {
		// The lead bytes of U+0085 and of U+2028 and U+2029, before a closer look.
		if c := s[i]; c >= '\n' && c <= '\r' || c == 0xC2 || c == 0xE2 {
			if strings.ContainsAny(s[i:], lineBreaks) {
				return breakReplacer.Replace(s)
			}
			return s
		}
	}
	return s
}

// nextLine is U+0085. It is never drawn, so it is no literal for TestGlyphConformance.
const nextLine = string(rune(0x85))

const lineBreaks = "\n\v\f\r" + nextLine + "\u2028\u2029"

var breakReplacer = strings.NewReplacer("\n", " ", "\v", " ", "\f", " ", "\r", " ", nextLine, " ", "\u2028", " ", "\u2029", " ")

// Face is a backend-neutral text face: it carries the layout metrics a widget
// needs — line height, baseline ascent, pen advance — so measurement is the same
// regardless of which Surface ultimately draws the glyphs. Get a face from a
// surface with Surface.NewFace (per-backend), or a CPU face directly with
// NewCPUFace / NewUIFace / NewMonoFace / NewSerifFace.
//
// The CPU face is go-text backed and honours the variable **wght** axis, so a
// bold request renders as a real heavier cut (regular weight was the old
// x/image/opentype limitation, now removed). Metrics match the ebiten/go-text
// backend to the pixel because both drive the same go-text version.
//
// **invariant:** Advance and CaretOffsets measure s as one line — a line break
// counts as one space (SingleLine) — on every backend, so they agree with what
// Surface.DrawText paints for the same s.
type Face interface {
	// Height is the line height in pixels (ceil(ascent+descent)), matching
	// render's faceTextHeight convention (line gap excluded).
	Height() int
	// Ascent is the baseline's offset from the line's top, in pixels.
	Ascent() int
	// Advance is the pen advance of s in pixels.
	Advance(s string) int
	// CapHeight is the baseline-to-cap-top distance in pixels (for optically
	// centring all-caps / numeric runs).
	CapHeight() int
	// CaretOffsets returns len([]rune(s))+1 cumulative pixel X offsets: element i
	// is the pen X just before rune i (element 0 == 0), the last is the full
	// advance. Kerning-aware and rune-accurate, for caret placement / hit-testing.
	CaretOffsets(s string) []int
}

// DualFace pairs a pure-Go CPU face with an optional backend (GPU) face for the
// SAME font, so one resolver result draws correctly on whichever surface it
// lands on: each Surface.DrawText unwraps the half it can render (CPUSurface →
// CPU, EbitenSurface → GPU). Metrics delegate to the CPU half, which measures
// identically to the GPU half (both drive the same go-text version), so render
// can measure a DualFace without knowing the target backend.
//
// A host font registry — which holds the raw font bytes — builds these for
// custom fonts: the CPU half from a canvas.FaceSource parsed once per font
// file, the GPU half from the backend's own face wrapper. That is what
// makes a custom font render as its real face headless, not just on the GPU.
//
// **invariant:** CPU is non-nil. GPU may be nil (headless), which makes DrawText
// a no-op on a GPU surface for this face.
type DualFace struct {
	CPU Face // pure-Go go-text face; always present
	GPU Face // backend (e.g. ebiten) face; nil headless
}

func (d *DualFace) Height() int                 { return d.CPU.Height() }
func (d *DualFace) Ascent() int                 { return d.CPU.Ascent() }
func (d *DualFace) Advance(s string) int        { return d.CPU.Advance(s) }
func (d *DualFace) CapHeight() int              { return d.CPU.CapHeight() }
func (d *DualFace) CaretOffsets(s string) []int { return d.CPU.CaretOffsets(s) }

// --- bundled font sources (parsed once) -------------------------------------

var (
	srcMu    sync.Mutex
	srcCache = map[string]*gtSource{} // font-file name → parsed source
)

func bundledSource(fam Family, italic bool) *gtSource {
	name, b := BundledFont(fam, italic)
	return cachedSource(name, "", b)
}

// cachedSource parses the embedded font file once. pdfName is the source's name
// in a PDF, "" when the face's family gives it.
func cachedSource(file, pdfName string, b []byte) *gtSource {
	srcMu.Lock()
	defer srcMu.Unlock()
	if s, ok := srcCache[file]; ok {
		return s
	}
	s, err := newGTSource(b)
	if err != nil {
		panic("canvas: parse " + file + ": " + err.Error())
	}
	s.name = pdfName
	srcCache[file] = s
	return s
}

// --- face cache -------------------------------------------------------------

type cpuFaceKey struct {
	fam    Family
	sizePx float64
	weight int
	italic bool
}

// faceCacheMax bounds the face cache. The key holds the exact size, and a zoom
// can ask for a new one every frame; when full the least recently used face is
// evicted, so the sizes in current use survive instead of the whole cache
// rebuilding in one frame.
const faceCacheMax = 512

// cpuFaceEntry is one cached face and the tick it was last used. The entry is
// allocated only on insert, so a cache hit updates lastUsed without allocating.
type cpuFaceEntry struct {
	face     *goTextFace
	lastUsed uint64
}

var faceCache = struct {
	mu    sync.Mutex
	clock uint64
	m     map[cpuFaceKey]*cpuFaceEntry
}{m: map[cpuFaceKey]*cpuFaceEntry{}}

// cpuFaceFor returns a cached CPU face for (family, size, weight, italic).
//
// **Ensures:** the face has exactly the size asked for, so what it measures and
// draws never depends on which sizes were asked for before.
func cpuFaceFor(fam Family, sizePx float64, weight int, italic bool) *goTextFace {
	if sizePx <= 0 {
		sizePx = 14
	}
	if weight <= 0 {
		weight = 400
	}
	key := cpuFaceKey{fam: fam, sizePx: sizePx, weight: weight, italic: italic}
	faceCache.mu.Lock()
	defer faceCache.mu.Unlock()
	if e, ok := faceCache.m[key]; ok {
		faceCache.clock++
		e.lastUsed = faceCache.clock
		return e.face
	}
	f := newGoTextFace(bundledSource(fam, italic), sizePx, weight, italic)
	if len(faceCache.m) >= faceCacheMax {
		var (
			victim     cpuFaceKey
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
	faceCache.m[key] = &cpuFaceEntry{face: f, lastUsed: faceCache.clock}
	return f
}

// NewCPUFace builds a pure-Go Face from TrueType/OpenType bytes at sizePx (em
// size in pixels), regular weight. The headless CPU backend's custom-font
// constructor. For weighted or repeated faces of one file, parse once with
// ParseFaceSource and build from the source.
func NewCPUFace(ttf []byte, sizePx float64) (Face, error) {
	src, err := ParseFaceSource(ttf)
	if err != nil {
		return nil, err
	}
	return src.Face(sizePx, 400, false), nil
}

// FaceSource is one parsed font file — one physical cut (family + slant).
// Parse it once with ParseFaceSource, then build every size/weight face of
// that file from it with Face, ObliqueFace and SlantedFace.
//
// Shaping already locks gtSource.mu, so faces built from one source are safe
// to measure and draw together from any goroutine.
//
// **invariant:** every face built from a FaceSource shapes through the same
// parsed font, so building a face never parses.
type FaceSource struct{ src *gtSource }

// ParseFaceSource parses ttf once and returns the source every face of that
// file is built from. It is the one call that parses; Face, ObliqueFace and
// SlantedFace never do.
func ParseFaceSource(ttf []byte) (*FaceSource, error) {
	src, err := newGTSource(ttf)
	if err != nil {
		return nil, err
	}
	return &FaceSource{src: src}, nil
}

// FaceSourceFromFont builds a source over an already-parsed go-text *font.Font
// — the tables ebiten already parsed for the GPU side — instead of parsing
// ttf a second time. The *font.Font is shared read-only with whoever parsed
// it: go-text documents that "All its methods are read-only and a `*Font`
// object is thus safe for concurrent use". The source's *font.Face is its own
// (built with font.NewFace), so shaping state (variations, caches) never leaks
// into the sharer's face. ttf is kept as the source's raw bytes for embedding.
func FaceSourceFromFont(f *font.Font, ttf []byte) *FaceSource {
	return &FaceSource{src: newGTSourceFromFace(font.NewFace(f), ttf)}
}

// Face builds a pure-Go, variable-weight Face from this source at sizePx /
// weight (the wght axis).
func (s *FaceSource) Face(sizePx float64, weight int, italic bool) Face {
	return newGoTextFace(s.src, sizePx, weight, italic)
}

// ObliqueFace builds a pure-Go Face over this source's upright bytes that
// draws sheared by ObliqueSkew (faux italic) with advances identical to the
// un-sheared face. Registries use it on the degrade path when no slanted
// cut exists and ObliqueAllowed permits synthesis; real italic cuts always
// take newGoTextFace over the italic file instead.
func (s *FaceSource) ObliqueFace(sizePx float64, weight int) Face {
	f := newGoTextFace(s.src, sizePx, weight, true)
	f.oblique = true
	return f
}

// SlantedFace builds a pure-Go Face over this source's variable-font bytes
// when the file carries an fvar slnt axis, shaping italic runs at the given
// slant value (from SlntRange — the file's minimum). The host's own slant
// mechanism: real slanted outlines and advances, needing no gate and no
// shear. Registries prefer it over oblique synthesis whenever the axis
// exists; a separate italic file still wins over both.
func (s *FaceSource) SlantedFace(sizePx float64, weight int, slant float32) Face {
	f := newGoTextFace(s.src, sizePx, weight, true)
	f.slant = slant
	return f
}

// NewFace returns a CPU face over the bundled family fam at sizePx / weight /
// slant. Unlike the retired x/image face this honours weight.
func (s *CPUSurface) NewFace(fam Family, sizePx float64, weight int, italic bool) Face {
	return CPUFace(fam, sizePx, weight, italic)
}

// CPUFace returns a bundled CPU face WITHOUT going through a Surface — it always
// draws on the pure-Go backend and no-ops on the GPU backend (which type-asserts
// its own face). The render text path uses it as the headless fallback for a
// custom-font run whose real face only exists on the GPU, so the run stays
// visible (in the bundled family) when rendered off-GPU.
func CPUFace(fam Family, sizePx float64, weight int, italic bool) Face {
	return cpuFaceFor(fam, sizePx, weight, italic)
}

// NewUIFace, NewMonoFace and NewSerifFace return CPU faces over glimmer's bundled
// typefaces (Geist / Geist Mono / Roboto Serif) at sizePx, regular weight — the
// headless counterparts of render's Sans / Mono / Serif families.
func NewUIFace(sizePx float64) Face    { return CPUFace(FamilySans, sizePx, 400, false) }
func NewMonoFace(sizePx float64) Face  { return CPUFace(FamilyMono, sizePx, 400, false) }
func NewSerifFace(sizePx float64) Face { return CPUFace(FamilySerif, sizePx, 400, false) }
