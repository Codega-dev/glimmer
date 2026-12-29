package canvas

import (
	"math"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/font"
	"github.com/go-text/typesetting/harfbuzz"
	"github.com/ricochet2200/glimmer/render/fonts"
)

// This file decides which characters of a line the fallback font draws. The
// fallback is Inter, cut to Greek and common technical signs; it steps in only
// where the chosen face has no glyph. The CPU, PDF and GPU text paths all split
// a line with SplitFallback and place the glyphs by the same rules, so they
// measure and draw alike. The split also sets emoji apart, which are pictures
// (see emoji.go).

// The weights the fallback ships in. Medium stands in for every lighter weight.
const (
	fallbackMedium   = 500
	fallbackSemiBold = 600
	fallbackBold     = 700
)

// FallbackCut is one file of the fallback font.
type FallbackCut struct {
	// File is the embedded file's name and Name the font's name in a PDF.
	File, Name string
	// Weight is the weight the file is drawn at.
	Weight int
	// Oblique asks for the upright file sheared by ObliqueSkew, because the
	// slanted file exists in one weight only.
	Oblique bool
}

// FallbackCutFor returns the fallback file that stands beside text of the given
// weight and slant: the nearest of the weights shipped. Slanted text of
// semi-bold weight or more shears the upright file, so it keeps its weight.
func FallbackCutFor(weight int, italic bool) FallbackCut {
	switch {
	case weight >= (fallbackSemiBold+fallbackBold)/2:
		return FallbackCut{File: "InterFallback-Bold.ttf", Name: "Inter", Weight: fallbackBold, Oblique: italic}
	case weight >= (fallbackMedium+fallbackSemiBold)/2:
		return FallbackCut{File: "InterFallback-SemiBold.ttf", Name: "Inter", Weight: fallbackSemiBold, Oblique: italic}
	case italic:
		return FallbackCut{File: "InterFallback-MediumItalic.ttf", Name: "Inter-Italic", Weight: fallbackMedium}
	default:
		return FallbackCut{File: "InterFallback-Medium.ttf", Name: "Inter", Weight: fallbackMedium}
	}
}

// Bytes returns the TrueType bytes of the cut.
//
// **invariant:** every cut FallbackCutFor names is embedded; a missing file is
// a build defect and panics rather than returning nil bytes.
func (c FallbackCut) Bytes() []byte {
	b := fonts.Optional(c.File)
	if b == nil {
		panic("canvas: missing embedded font " + c.File)
	}
	return b
}

// fallbackSource is the parsed file of cut, parsed on first use.
func fallbackSource(cut FallbackCut) *gtSource {
	return cachedSource(cut.File, cut.Name, cut.Bytes())
}

// fallbackFont is the font every coverage question is asked of; all cuts hold
// the same characters.
var fallbackFont = sync.OnceValue(func() *font.Font {
	return fallbackSource(FallbackCutFor(fallbackMedium, false)).face.Font
})

// fallbackFloor is the lowest character the fallback can supply, the first
// combining mark. fallbackLead is the least first byte of its UTF-8 form and of
// every character above it.
const (
	fallbackFloor = 0x0300
	fallbackLead  = 0xCC
)

// TextRun is a stretch of a line that one font draws, or one emoji.
type TextRun struct {
	Text string
	// Start is the byte offset of Text in the line.
	Start int
	// Fallback is true when the fallback font draws the run.
	Fallback bool
	// Emoji is true when the run is one emoji, drawn as its EmojiImage.
	Emoji bool
}

// SplitFallback splits s into runs drawn by the chosen font f and by the
// fallback font. It returns nil when f draws all of s, the usual case, and s is
// then shaped whole.
//
// A letter and the marks and invisible characters after it stay in one run. The
// fallback takes a cluster f cannot draw if it has every character of it; a
// Greek word with one such cluster goes to the fallback whole, so a word is
// never set in two typefaces. Anything neither font has stays with f, which
// draws its missing-glyph box. Spaces stay with f too.
//
// An emoji is a run of its own when an EmojiSource is installed and has it: a
// character shown as an emoji unless told otherwise, one followed by U+FE0F, a
// flag, a keycap, and the sequences built from them. A sign that a font draws
// (✓ ™ →) stays text unless U+FE0F follows it.
//
// **Ensures:** the runs join up to s, and no two neighbours share a font.
// Bytes that are not UTF-8 count as U+FFFD, in Text and in Start.
func SplitFallback(f *font.Font, s string) []TextRun {
	if f == nil {
		return nil
	}
	emoji := activeEmojis()
	if !needsSplit(f, s, emoji != nil) {
		return nil
	}
	if !utf8.ValidString(s) {
		s = string([]rune(s))
	}
	var runs []TextRun
	add := func(from, to int, fallback bool) {
		if n := len(runs); n > 0 && !runs[n-1].Emoji && runs[n-1].Fallback == fallback {
			runs[n-1].Text = s[runs[n-1].Start:to]
			return
		}
		runs = append(runs, TextRun{Text: s[from:to], Start: from, Fallback: fallback})
	}
	for at := 0; at < len(s); {
		if emoji != nil {
			if end := emojiEnd(s, at); end > at && emoji.drawsCluster(f, s[at:end]) {
				runs = append(runs, TextRun{Text: s[at:end], Start: at, Emoji: true})
				at = end
				continue
			}
		}
		word := greekWordEnd(s, at)
		if word > at && clusterFallback(f, s[at:word]) {
			add(at, word, true)
			at = word
			continue
		}
		// Not a Greek word, or not one the fallback has in full.
		for first := true; first || at < word; first = false {
			end := clusterEnd(s, at)
			add(at, end, clusterFallback(f, s[at:end]))
			at = end
		}
	}
	if len(runs) == 1 && !runs[0].Fallback && !runs[0].Emoji {
		return nil
	}
	return runs
}

// needsSplit reports whether s has a character f lacks and the fallback has or,
// with emoji on, one that can make an emoji.
func needsSplit(f *font.Font, s string, emoji bool) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < fallbackLead {
			continue
		}
		for _, r := range s[i:] {
			if emoji && marksEmoji(r) || lacks(f, r) && !lacks(fallbackFont(), r) {
				return true
			}
		}
		return false
	}
	return false
}

// lacks reports whether drawing r with f would show the missing-glyph box. The
// shaper hides invisible characters and makes every space from the plain one,
// so those are never lacking.
func lacks(f *font.Font, r rune) bool {
	if _, ok := f.NominalGlyph(r); ok {
		return false
	}
	return !harfbuzz.IsDefaultIgnorable(r) && !(unicode.Is(unicode.Zs, r) && r != '\u1680')
}

// extendsCluster reports whether r belongs to the character before it: a mark,
// a variation selector, or another character that draws nothing.
func extendsCluster(r rune) bool {
	return unicode.Is(unicode.M, r) || harfbuzz.IsDefaultIgnorable(r)
}

// clusterEnd is where the cluster that starts at byte at of s ends.
func clusterEnd(s string, at int) int {
	_, n := utf8.DecodeRuneInString(s[at:])
	for end := at + n; ; end += n {
		var r rune
		if r, n = utf8.DecodeRuneInString(s[end:]); n == 0 || !extendsCluster(r) {
			return end
		}
	}
}

// greekWordEnd is where the run of Greek letters that starts at byte at of s
// ends, or at when none starts there.
func greekWordEnd(s string, at int) int {
	for at < len(s) {
		r, _ := utf8.DecodeRuneInString(s[at:])
		if !unicode.Is(unicode.Greek, r) || !unicode.IsLetter(r) {
			break
		}
		at = clusterEnd(s, at)
	}
	return at
}

// clusterFallback reports whether the fallback draws s: f lacks some of it and
// the fallback none.
func clusterFallback(f *font.Font, s string) bool {
	missing := false
	for _, r := range s {
		if r < fallbackFloor && !harfbuzz.IsDefaultIgnorable(r) {
			return false
		}
		if lacks(fallbackFont(), r) {
			return false
		}
		missing = missing || lacks(f, r)
	}
	return missing
}

// CellOf returns the advance every character of a fixed-width face takes, or 0
// for a proportional one. advance measures one string in the face.
func CellOf(f *font.Font, advance func(string) float64) float64 {
	if f == nil || lacks(f, 'i') || lacks(f, 'M') {
		return 0
	}
	cell := advance("M")
	if cell <= 0 || advance("i") != cell {
		return 0
	}
	return cell
}

// FitCell places a fallback cluster of natural advance adv in a fixed-width
// cell: squeeze is the factor its width is drawn at and lead the space before
// it. A cluster wider than the cell is narrowed to fit and keeps its height; a
// narrower one is centred.
func FitCell(adv, cell float64) (squeeze, lead float64) {
	if adv > cell {
		return cell / adv, 0
	}
	return 1, (cell - adv) / 2
}

// fallback is the face that draws the runs f has no glyphs for, at f's size and
// the nearest weight and slant.
func (f *goTextFace) fallback() *goTextFace {
	f.fbOnce.Do(func() {
		cut := FallbackCutFor(f.weight, f.italic)
		f.fb = newGoTextFace(fallbackSource(cut), f.sizePx, cut.Weight, f.italic)
		f.fb.oblique = cut.Oblique
		f.cell = CellOf(f.src.face.Font, func(s string) float64 {
			adv := 0.0
			f.shapeRun(s, 0, false, func(g glyphInstance) { adv += fixToF64(g.xAdv) })
			return adv
		})
	})
	return f.fb
}

// shapeFallback shapes one fallback run of a line in f, calling fn for each
// glyph. Beside a fixed-width face every cluster takes one cell.
func (f *goTextFace) shapeFallback(run TextRun, outlines bool, fn func(glyphInstance)) {
	fb := f.fallback()
	if f.cell == 0 {
		fb.shapeRun(run.Text, run.Start, outlines, fn)
		return
	}
	var cluster []glyphInstance
	flush := func() {
		adv := 0.0
		for _, g := range cluster {
			adv += fixToF64(g.xAdv)
		}
		if adv > 0 {
			squeeze, lead := FitCell(adv, f.cell)
			pen := 0.0   // within the cluster at its natural width
			shown := 0.0 // where the glyphs handed on have brought the pen
			for i := range cluster {
				g := &cluster[i]
				natural := fixToF64(g.xAdv)
				g.xOff = f64ToFix(math.Round((lead+squeeze*(pen+fixToF64(g.xOff))-shown)*64) / 64)
				pen += natural
				g.xAdv = 0
				if i == 0 {
					g.xAdv = f64ToFix(f.cell)
					shown = f.cell
				}
				g.squeeze = squeeze
				for j := range g.segs {
					for k := range g.segs[j].Args {
						g.segs[j].Args[k].X *= float32(squeeze)
					}
				}
			}
		}
		for _, g := range cluster {
			fn(g)
		}
		cluster = cluster[:0]
	}
	fb.shapeRun(run.Text, run.Start, outlines, func(g glyphInstance) {
		if len(cluster) > 0 && cluster[0].startByte != g.startByte {
			flush()
		}
		cluster = append(cluster, g)
	})
	flush()
}

// FaceStyle returns the weight and slant a CPU face draws with, so a backend
// that pairs it with a face of its own picks the same fallback cut. ok is false
// for any other face.
func FaceStyle(f Face) (weight int, italic, ok bool) {
	g, ok := f.(*goTextFace)
	if !ok {
		return 0, false, false
	}
	return g.weight, g.italic, true
}
