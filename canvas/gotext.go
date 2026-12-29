package canvas

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"
	"unicode/utf8"

	"github.com/go-text/typesetting/di"
	"github.com/go-text/typesetting/font"
	fot "github.com/go-text/typesetting/font/opentype"
	"github.com/go-text/typesetting/shaping"
	"golang.org/x/image/math/fixed"
	xvector "golang.org/x/image/vector"
)

// This file is the pure-Go text engine: it shapes with go-text/typesetting and
// rasterises glyph outlines with golang.org/x/image/vector — the exact pipeline
// ebiten's text/v2 runs internally, minus ebiten. Because it drives the *same*
// go-text version the live app shapes with, its metrics (ascent, advance, caret
// offsets) match the GPU backend to the pixel, and — unlike the retired
// x/image/opentype face — it honours the variable **wght** axis, so bold renders
// as a real heavier cut on the headless CPU backend.

var (
	wghtTag = fot.MustNewTag("wght")
	slntTag = fot.MustNewTag("slnt")
	ligaTag = fot.MustNewTag("liga")
)

func f64ToFix(x float64) fixed.Int26_6 { return fixed.Int26_6(x * (1 << 6)) }
func fixToF64(x fixed.Int26_6) float64 { return float64(x) / (1 << 6) }

// gtSource is a parsed variable font — one physical cut (family + slant). Its
// unscaled horizontal metrics are read once; the wght axis is applied per shape.
// A source is shared across every size/weight face built from it, so shaping
// (which mutates SetVariations on the shared *font.Face) holds mu.
type gtSource struct {
	mu       sync.Mutex
	face     *font.Face
	upem     float64
	ascentU  float64 // font units, > 0
	descentU float64 // font units, > 0
	capU     float64 // font units
	raw      []byte
	name     string // the font's name in a PDF; "" names it by its content
}

func newGTSource(raw []byte) (*gtSource, error) {
	f, err := font.ParseTTF(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	return newGTSourceFromFace(f, raw), nil
}

// newGTSourceFromFace builds a parsed source over an already-parsed face,
// reading the same unscaled metrics newGTSource reads. The caller owns the
// face; shaping through it stays under the source lock.
func newGTSourceFromFace(face *font.Face, raw []byte) *gtSource {
	s := &gtSource{face: face, upem: float64(face.Upem()), raw: raw}
	if s.upem <= 0 {
		s.upem = 1000
	}
	if h, ok := face.FontHExtents(); ok {
		s.ascentU = float64(h.Ascender)
		s.descentU = float64(-h.Descender)
	}
	s.capU = float64(face.LineMetric(font.CapHeight))
	return s
}

// goTextFace is a pure-Go Face at a fixed family-source / size / weight / slant.
// It implements canvas.Face and adds the richer metrics (cap height, caret
// offsets) and the CPU glyph blit the headless backend needs.
//
// Oblique shears upright outlines by ObliqueSkew at draw time with advances
// untouched: measure (Advance, CaretOffsets) never sees it, so the caret
// and wrapping stay pixel-aligned with the slanted paint. Registries set it
// on the degrade path when no slanted cut exists; real italic cuts always
// take the bundledSource italic file instead and leave it false.
//
// The raw source bytes and the shaping parameters are exported through
// Descriptor so a GPU backend can rebuild an equivalent ebiten face without a
// second font parse in this package.
type goTextFace struct {
	src    *gtSource
	sizePx float64
	weight int
	italic bool
	// oblique synthesizes slant for an upright source. Never set alongside
	// a real italic source (bundledSource picks the italic file instead).
	oblique bool
	// slant is an fvar slnt-axis value to shape with (0 = none). The
	// file's own host slant — strictly better than shearing, needing
	// no gate — applied alongside weight on every shape. Never combined
	// with oblique: registries prefer the axis and shear only when no
	// axis exists.
	slant float32

	ascent    int
	height    int
	capHeight int

	advMu    sync.Mutex
	advCache map[string]int

	caretMu    sync.Mutex
	caretCache map[string][]int
	caretRunes int // total offsets held, for the size bound

	// The EmojiGeneration each memo was filled in; another one empties it.
	advEmoji, caretEmoji uint64

	// The face for characters src lacks, built on first need, and the cell
	// width they keep to (0 when the face is proportional). See fallback.
	fbOnce sync.Once
	fb     *goTextFace
	cell   float64
}

// advanceCacheMax bounds the per-face measured-width memo. Measuring is pure —
// (face, string) → width — and a layout pass re-measures the same strings every
// time it runs: a wrapping Label alone measures one prefix per rune on every
// Measure, and a drag that reflows the tree re-runs that per mouse move. The
// cache is cleared wholesale when it fills rather than evicted entry by entry;
// the working set is a screen's worth of strings, and a burst that overflows it
// (an editor retyping a long paragraph) is better off starting clean than
// paying LRU bookkeeping on every measure.
const advanceCacheMax = 8192

func (f *goTextFace) cachedAdvance(s string) (int, bool) {
	f.advMu.Lock()
	defer f.advMu.Unlock()
	if gen := EmojiGeneration(); gen != f.advEmoji {
		f.advCache, f.advEmoji = nil, gen
	}
	w, ok := f.advCache[s]
	return w, ok
}

func (f *goTextFace) putAdvance(s string, w int) {
	f.advMu.Lock()
	defer f.advMu.Unlock()
	if f.advCache == nil {
		f.advCache = make(map[string]int)
	}
	if len(f.advCache) >= advanceCacheMax {
		f.advCache = make(map[string]int)
	}
	f.advCache[s] = w
}

func newGoTextFace(src *gtSource, sizePx float64, weight int, italic bool) *goTextFace {
	if sizePx <= 0 {
		sizePx = 14
	}
	if weight <= 0 {
		weight = 400
	}
	scale := sizePx / src.upem
	h := int(math.Ceil((src.ascentU + src.descentU) * scale))
	if h < 1 {
		h = 1
	}
	cap := int(math.Round(src.capU * scale))
	if cap < 1 {
		cap = int(math.Round(src.ascentU * scale))
	}
	return &goTextFace{
		src:       src,
		sizePx:    sizePx,
		weight:    weight,
		italic:    italic,
		ascent:    int(math.Round(src.ascentU * scale)),
		height:    h,
		capHeight: cap,
	}
}

func (f *goTextFace) Height() int { return f.height }
func (f *goTextFace) Ascent() int { return f.ascent }

func (f *goTextFace) Advance(s string) int {
	if s == "" {
		return 0
	}
	s = SingleLine(s)
	if w, ok := f.cachedAdvance(s); ok {
		return w
	}
	var a fixed.Int26_6
	f.shapeGlyphs(s, false, func(g glyphInstance) { a += g.xAdv })
	w := int(math.Round(fixToF64(a)))
	f.putAdvance(s, w)
	return w
}

// CapHeight is the baseline-to-cap-top distance in pixels (for optically
// centring all-caps / numeric runs).
func (f *goTextFace) CapHeight() int { return f.capHeight }

// CaretOffsets returns len([]rune(s))+1 cumulative pixel X offsets: element i is
// the pen X just before rune i (0 == 0), the last is the full advance. Derived
// from shaped cluster origins, so it is kerning-aware and rune-accurate (with
// ligatures disabled a rune sharing a cluster inherits the previous pen).
// The returned slice is a copy: it is memoised, and a caller that wrote through
// it would corrupt every later reader of the same string.
func (f *goTextFace) CaretOffsets(s string) []int {
	s = SingleLine(s)
	if off, ok := f.cachedCaretOffsets(s); ok {
		return off
	}
	out := f.shapeCaretOffsets(s)
	f.putCaretOffsets(s, out)
	return append([]int(nil), out...)
}

// caretCacheMaxRunes bounds the per-face caret-offset memo by total offsets
// held, not entry count: an entry is one int per rune, so a few very long
// paragraphs cost what thousands of labels do. Like the advance memo it clears
// wholesale rather than evicting — the working set is the text currently on
// screen, and a burst that overflows it is better off starting clean.
const caretCacheMaxRunes = 1 << 18

func (f *goTextFace) cachedCaretOffsets(s string) ([]int, bool) {
	f.caretMu.Lock()
	defer f.caretMu.Unlock()
	if gen := EmojiGeneration(); gen != f.caretEmoji {
		f.caretCache, f.caretRunes, f.caretEmoji = nil, 0, gen
	}
	off, ok := f.caretCache[s]
	if !ok {
		return nil, false
	}
	return append([]int(nil), off...), true
}

func (f *goTextFace) putCaretOffsets(s string, off []int) {
	f.caretMu.Lock()
	defer f.caretMu.Unlock()
	if f.caretCache == nil {
		f.caretCache = make(map[string][]int)
	}
	if f.caretRunes+len(off) > caretCacheMaxRunes {
		f.caretCache = make(map[string][]int)
		f.caretRunes = 0
	}
	f.caretCache[s] = off
	f.caretRunes += len(off)
}

func (f *goTextFace) shapeCaretOffsets(s string) []int {
	runes := []rune(s)
	out := make([]int, len(runes)+1)
	if len(runes) == 0 {
		return out
	}
	// Map byte index of a cluster start → pen X (device px) at that cluster.
	byteX := map[int]float64{}
	pen := 0.0
	f.shapeGlyphs(s, false, func(g glyphInstance) {
		if _, seen := byteX[g.startByte]; !seen {
			byteX[g.startByte] = pen
		}
		pen += fixToF64(g.xAdv)
	})
	b := 0
	cur := 0.0
	for i, r := range runes {
		if x, ok := byteX[b]; ok {
			cur = x
		}
		out[i] = int(math.Round(cur))
		b += utf8.RuneLen(r)
	}
	out[len(runes)] = int(math.Round(pen))
	return out
}

// outlineData reads a glyph's contours, or reports absent when the caller is
// measuring and has no use for them.
func outlineData(want bool, face *font.Face, gid font.GID) (font.GlyphOutline, bool) {
	if !want {
		return font.GlyphOutline{}, false
	}
	data, ok := face.GlyphData(gid).(font.GlyphOutline)
	return data, ok
}

// glyphInstance is one positioned glyph produced by shaping, with its outline
// already scaled to device pixels (y-down) under the source's variation lock.
// gid carries the font glyph ID for vector backends (PDF text showing); PDF
// emission needs the ID alongside the shaped position, which rune-to-glyph
// mapping alone cannot provide once shaping substitutes or reorders.
// face is the face gid belongs to, the fallback's where that one steps in.
// An emoji has no outline and no gid: emoji holds its characters.
type glyphInstance struct {
	face               *goTextFace
	segs               []fot.Segment // device px, y-down (empty for spaces/control)
	gid                font.GID
	xAdv, yAdv         fixed.Int26_6
	xOff, yOff         fixed.Int26_6
	startByte, endByte int
	squeeze            float64 // the width segs is drawn at, 1 unless a cell narrowed it
	emoji              string
}

// forEachGlyph shapes s at this face's weight and calls fn for each glyph in
// visual order, outlines included — the drawing path.
func (f *goTextFace) forEachGlyph(s string, fn func(glyphInstance)) {
	f.shapeGlyphs(s, true, fn)
}

// shapeGlyphs is forEachGlyph with the outline fetch made optional. Pulling a
// glyph's contours and scaling every control point costs more than the shaping
// that produced the glyph, and the measuring callers (Advance, CaretOffsets)
// only ever read advances — so they pass outlines=false and skip that work
// entirely. Shaping and outline extraction happen under the source lock, so the
// wght axis in effect while outlines are read always matches this face — even
// though sibling faces share the underlying *font.Face.
//
// A line with characters the face lacks is shaped run by run, those characters
// in the fallback face or as emoji. One source lock is held at a time.
func (f *goTextFace) shapeGlyphs(s string, outlines bool, fn func(glyphInstance)) {
	runs := SplitFallback(f.src.face.Font, s)
	if runs == nil {
		f.shapeRun(s, 0, outlines, fn)
		return
	}
	for _, r := range runs {
		switch {
		case r.Emoji:
			fn(f.emojiGlyph(r))
		case r.Fallback:
			f.shapeFallback(r, outlines, fn)
		default:
			f.shapeRun(r.Text, r.Start, outlines, fn)
		}
	}
}

// shapeRun shapes s with this face alone. start is the byte offset of s in its
// line, which the glyphs' byte ranges count from.
func (f *goTextFace) shapeRun(s string, start int, outlines bool, fn func(glyphInstance)) {
	runes := []rune(s)
	if len(runes) == 0 {
		return
	}
	scale := f.sizePx / f.src.upem

	f.src.mu.Lock()
	defer f.src.mu.Unlock()
	f.src.face.SetVariations(f.src.variations(f.weight, f.slant))

	input := shaping.Input{
		Text:         runes,
		RunStart:     0,
		RunEnd:       len(runes),
		Direction:    di.DirectionLTR,
		Face:         f.src.face,
		FontFeatures: []shaping.FontFeature{{Tag: ligaTag, Value: 0}},
		Size:         f64ToFix(f.sizePx),
	}
	// Byte index for each rune index (the shaper reports cluster in rune units).
	byteOf := make([]int, len(runes)+1)
	bi := start
	for i, r := range runes {
		byteOf[i] = bi
		bi += utf8.RuneLen(r)
	}
	byteOf[len(runes)] = bi

	var seg shaping.Segmenter
	for _, in := range seg.Split(input, &singleFontmap{face: f.src.face}) {
		shaperMu.Lock()
		out := shaper.Shape(in)
		shaperMu.Unlock()
		for i := range out.Glyphs {
			g := out.Glyphs[i]
			var segs []fot.Segment
			if data, ok := outlineData(outlines, f.src.face, g.GlyphID); ok && len(data.Segments) > 0 {
				segs = make([]fot.Segment, len(data.Segments))
				for j, sg := range data.Segments {
					segs[j] = sg
					for k := range sg.Args {
						segs[j].Args[k].X = sg.Args[k].X * float32(scale)
						segs[j].Args[k].Y = -sg.Args[k].Y * float32(scale)
					}
				}
			}
			cluster := g.ClusterIndex
			if cluster < 0 {
				cluster = 0
			}
			if cluster > len(runes) {
				cluster = len(runes)
			}
			fn(glyphInstance{
				face:      f,
				squeeze:   1,
				segs:      segs,
				gid:       g.GlyphID,
				xAdv:      g.XAdvance,
				yAdv:      g.YAdvance,
				xOff:      g.XOffset,
				yOff:      g.YOffset,
				startByte: byteOf[cluster],
				endByte:   byteOf[min(cluster+g.RuneCount, len(runes))],
			})
		}
	}
}

// pdfGlyph is one shaped glyph for vector (PDF) emission: the font glyph ID
// plus advances and offsets in device pixels, with the source runes of its
// cluster for the ToUnicode map. Shaped through the same path as drawing,
// so positions match the raster backends.
type pdfGlyph struct {
	face       *goTextFace // the face gid belongs to
	squeeze    float64     // the width it is drawn at
	gid        uint32
	xAdv, xOff float64
	runes      []rune
	emoji      string // see glyphInstance
}

// shapePDF shapes s at this face's size and weight without outlines,
// returning one entry per glyph in visual order. When several glyphs draw one
// cluster (a letter and its accent) the first carries the runes, so the text
// reads once.
func (f *goTextFace) shapePDF(s string) []pdfGlyph {
	var out []pdfGlyph
	last := -1 // where the cluster before began
	f.shapeGlyphs(s, false, func(g glyphInstance) {
		var rs []rune
		if g.startByte != last && g.startByte < g.endByte && g.startByte >= 0 && g.endByte <= len(s) {
			rs = []rune(s[g.startByte:g.endByte])
		}
		last = g.startByte
		out = append(out, pdfGlyph{
			face:    g.face,
			squeeze: g.squeeze,
			gid:     uint32(g.gid),
			xAdv:    fixToF64(g.xAdv),
			xOff:    fixToF64(g.xOff),
			runes:   rs,
			emoji:   g.emoji,
		})
	})
	return out
}

// drawString composites s onto dst with its baseline origin at (penX, penY) in
// colour c, confined to clip. Each glyph outline is filled into a per-glyph AA
// coverage mask and blitted source-over — the same scanline rasteriser ebiten
// uses, so corners stay smooth. An oblique face shears about the baseline,
// so ascenders lean right while the pen (and every advance) is untouched. An
// emoji is its picture, upright and in its own colours, as opaque as c is.
func (f *goTextFace) drawString(dst *image.RGBA, clip image.Rectangle, s string, penX, penY int, c color.Color) {
	src := image.NewUniform(Premultiply(c))
	penXf, penYf := float64(penX), float64(penY)
	f.forEachGlyph(s, func(g glyphInstance) {
		if len(g.segs) > 0 {
			gx := penXf + fixToF64(g.xOff)
			gy := penYf - fixToF64(g.yOff)
			if g.face.oblique {
				rasterGlyphOblique(dst, clip, g.segs, gx, gy, float64(penY), src)
			} else {
				rasterGlyph(dst, clip, g.segs, gx, gy, src)
			}
		}
		if g.emoji != "" {
			_, _, _, a := c.RGBA()
			f.drawEmoji(dst, clip, g.emoji, penXf, penYf, uint8(a>>8))
		}
		penXf += fixToF64(g.xAdv)
		penYf -= fixToF64(g.yAdv)
	})
}

// rasterGlyphOblique fills device-space segments sheared about the
// baseline: x shifts right by ObliqueSkew per pixel of height above
// baselineY, so the slant reads as italic while horizontal pen advances —
// computed from the un-sheared outlines — stay exactly what measure
// reported. The bounding box is computed after the shear so slanted
// ascenders are never clipped.
func rasterGlyphOblique(dst *image.RGBA, clip image.Rectangle, segs []fot.Segment, gx, gy, baselineY float64, src image.Image) {
	sheared := make([]fot.Segment, len(segs))
	for i, sg := range segs {
		cp := sg // Args is a [3] array: struct copy duplicates it
		n := 1
		switch sg.Op {
		case fot.SegmentOpQuadTo:
			n = 2
		case fot.SegmentOpCubeTo:
			n = 3
		}
		for k := 0; k < n; k++ {
			// args are glyph-space (scaled, y-down); device y is gy+arg.
			cp.Args[k].X += float32(ObliqueSkew * (baselineY - (gy + float64(sg.Args[k].Y))))
		}
		sheared[i] = cp
	}
	rasterGlyph(dst, clip, sheared, gx, gy, src)
}

// rasterGlyph fills device-space (y-down) segments translated by (gx, gy) into a
// tight AA mask, then composites it through src, clipped to clip.
func rasterGlyph(dst *image.RGBA, clip image.Rectangle, segs []fot.Segment, gx, gy float64, src image.Image) {
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, sg := range segs {
		n := 1
		switch sg.Op {
		case fot.SegmentOpQuadTo:
			n = 2
		case fot.SegmentOpCubeTo:
			n = 3
		}
		for i := 0; i < n; i++ {
			x, y := gx+float64(sg.Args[i].X), gy+float64(sg.Args[i].Y)
			minX, minY = math.Min(minX, x), math.Min(minY, y)
			maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
		}
	}
	if math.IsInf(minX, 1) {
		return
	}
	ix, iy := int(math.Floor(minX)), int(math.Floor(minY))
	// +1 is ebiten's guard against dropping the last coverage row/column.
	w := int(math.Ceil(maxX)) - ix + 1
	h := int(math.Ceil(maxY)) - iy + 1
	if w <= 0 || h <= 0 {
		return
	}
	box := image.Rect(ix, iy, ix+w, iy+h)
	if box.Intersect(clip).Empty() {
		return
	}
	bx, by := gx-float64(ix), gy-float64(iy)
	ras := xvector.NewRasterizer(w, h)
	for _, sg := range segs {
		switch sg.Op {
		case fot.SegmentOpMoveTo:
			ras.MoveTo(float32(bx)+sg.Args[0].X, float32(by)+sg.Args[0].Y)
		case fot.SegmentOpLineTo:
			ras.LineTo(float32(bx)+sg.Args[0].X, float32(by)+sg.Args[0].Y)
		case fot.SegmentOpQuadTo:
			ras.QuadTo(
				float32(bx)+sg.Args[0].X, float32(by)+sg.Args[0].Y,
				float32(bx)+sg.Args[1].X, float32(by)+sg.Args[1].Y,
			)
		case fot.SegmentOpCubeTo:
			ras.CubeTo(
				float32(bx)+sg.Args[0].X, float32(by)+sg.Args[0].Y,
				float32(bx)+sg.Args[1].X, float32(by)+sg.Args[1].Y,
				float32(bx)+sg.Args[2].X, float32(by)+sg.Args[2].Y,
			)
		}
	}
	ras.ClosePath()
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	ras.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	r := box.Intersect(clip)
	draw.DrawMask(dst, r, src, image.Point{}, mask, r.Min.Sub(box.Min), draw.Over)
}

// shaper is shared; HarfbuzzShaper holds scratch buffers, so every use takes
// shaperMu. Shaping is already serialised on the UI goroutine, which makes the
// lock uncontended and cheap; the per-face locks above (gtSource.mu, advMu,
// caretMu) exist for the headless harness's parallel tests, which shape from
// several goroutines at once.
var shaper shaping.HarfbuzzShaper

// shaperMu serialises every use of shaper.
var shaperMu sync.Mutex

// singleFontmap resolves every rune to the one face: SplitFallback has already
// cut the line into runs of one font.
type singleFontmap struct{ face *font.Face }

func (s *singleFontmap) ResolveFace(r rune) *font.Face { return s.face }
