package canvas

import (
	"image"
	"image/color"
	"math"
	"strings"
	"sync"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"github.com/go-text/typesetting/font"
	"golang.org/x/image/draw"
)

// This file draws emoji. An emoji is a picture, not an outline a text font has,
// so the pictures come from an EmojiSource installed once per process.
// SplitFallback gives each emoji a run of its own, and the CPU, PDF and GPU
// text paths place it by one EmojiBox, so a line is as wide on every surface and
// platform whatever the pictures look like.

// EmojiSource supplies the pictures of emoji. Package emoji has the one that
// reads the machine's own emoji font.
//
// **invariant:** both methods answer the same for the same cluster every time.
// canvas remembers the answers and never makes two calls at once.
type EmojiSource interface {
	// HasEmoji reports whether the source can draw cluster, one emoji with
	// everything that belongs to it: a skin tone, a variation selector, a flag's
	// two letters, a family's members and joiners. Measuring text asks this, so
	// it is quicker than drawing the picture.
	HasEmoji(cluster string) bool
	// EmojiPicture returns the picture of cluster, or nil. It is scaled to every
	// size text is set in and goes into a PDF as it is; EmojiPictureSize is a
	// good side for both. A picture that is not square is centred in a square.
	EmojiPicture(cluster string) image.Image
}

// EmojiPictureSize is the side in pixels an EmojiSource draws its pictures at:
// sharp at the largest heading and in print, where 12 point text shows it at
// more than 800 dots to the inch.
const EmojiPictureSize = 160

// emojiStore is an installed source and what it has answered.
//
// **invariant:** src never changes; installing another source makes another
// store, which is how a face knows that the widths it remembers are out of date.
type emojiStore struct {
	src EmojiSource // nil when emoji are off
	gen uint64

	mu       sync.Mutex // guards the rest and every call of src
	has      map[string]bool
	pictures lru[string, *image.RGBA]
	scaled   lru[emojiKey, *image.RGBA]
}

// emojiKey names a picture at one size.
type emojiKey struct {
	cluster string
	side    int
}

// Bounds of what a store remembers. A picture at EmojiPictureSize takes 100 kB,
// one at the size of text a few.
const (
	emojiAnswersMax  = 4096
	emojiPicturesMax = 64
	emojiScaledMax   = 512
)

// emojis is the store in use, nil until a source is set.
var (
	emojis   atomic.Pointer[emojiStore]
	emojiGen atomic.Uint64
)

func newEmojiStore(src EmojiSource) *emojiStore {
	gen := uint64(0) // text without emoji measures the same whenever that is
	if src != nil {
		gen = emojiGen.Add(1)
	}
	return &emojiStore{
		src:      src,
		gen:      gen,
		has:      map[string]bool{},
		pictures: lru[string, *image.RGBA]{max: emojiPicturesMax},
		scaled:   lru[emojiKey, *image.RGBA]{max: emojiScaledMax},
	}
}

// SetEmojiSource installs the source every surface draws emoji from, for the
// whole process. nil turns emoji off: they are then drawn like any character no
// font has. Set it before the first text is measured; a widget laid out earlier
// keeps its size until it is laid out again.
func SetEmojiSource(src EmojiSource) { emojis.Store(newEmojiStore(src)) }

// SetDefaultEmojiSource installs src unless a source was set before, nil
// included, so a host's own choice stands whenever it is made.
func SetDefaultEmojiSource(src EmojiSource) {
	if emojis.Load() == nil {
		emojis.CompareAndSwap(nil, newEmojiStore(src))
	}
}

// EmojiGeneration is another number for each source installed, and 0 while there
// is none. A cache of measured or laid out text holds it beside what it
// remembers, because the same text may be of another width with another source.
func EmojiGeneration() uint64 {
	if st := emojis.Load(); st != nil {
		return st.gen
	}
	return 0
}

// activeEmojis returns the store when it has a source.
func activeEmojis() *emojiStore {
	if st := emojis.Load(); st != nil && st.src != nil {
		return st
	}
	return nil
}

// draws reports whether the source has cluster.
func (st *emojiStore) draws(cluster string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	has, known := st.has[cluster]
	if !known {
		has = st.src.HasEmoji(cluster)
		if len(st.has) >= emojiAnswersMax {
			clear(st.has)
		}
		st.has[strings.Clone(cluster)] = has
	}
	return has
}

// picture returns the source's picture of cluster, square, or nil.
func (st *emojiStore) picture(cluster string) *image.RGBA {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.pictureLocked(cluster)
}

func (st *emojiStore) pictureLocked(cluster string) *image.RGBA {
	if pic, ok := st.pictures.get(cluster); ok {
		return pic
	}
	pic := squarePicture(st.src.EmojiPicture(cluster))
	st.pictures.put(strings.Clone(cluster), pic)
	return pic
}

// squarePicture copies img into the middle of a square, or returns nil when
// there is nothing to draw.
func squarePicture(img image.Image) *image.RGBA {
	if img == nil || img.Bounds().Empty() {
		return nil
	}
	b := img.Bounds()
	side := max(b.Dx(), b.Dy())
	out := image.NewRGBA(image.Rect(0, 0, side, side))
	at := image.Pt((side-b.Dx())/2, (side-b.Dy())/2)
	draw.Draw(out, image.Rectangle{Min: at, Max: at.Add(b.Size())}, img, b.Min, draw.Src)
	return out
}

// EmojiImage returns the picture of cluster side pixels wide and high, or nil
// when the source has none. The same image comes back while it is in use, so a
// backend can key a texture on it; callers only read it.
func EmojiImage(cluster string, side int) *image.RGBA {
	st := activeEmojis()
	if st == nil || side <= 0 {
		return nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	key := emojiKey{cluster: cluster, side: side}
	if pic, ok := st.scaled.get(key); ok {
		return pic
	}
	pic := st.pictureLocked(cluster)
	if pic != nil && pic.Rect.Dx() != side {
		small := image.NewRGBA(image.Rect(0, 0, side, side))
		draw.CatmullRom.Scale(small, small.Rect, pic, pic.Rect, draw.Src, nil)
		pic = small
	}
	key.cluster = strings.Clone(cluster)
	st.scaled.put(key, pic)
	return pic
}

// Proportions of an emoji, in ems. They are those the systems draw their own
// emoji with beside text, and they come from here rather than from the font, so
// that a line breaks in the same place on every platform.
const (
	emojiAdvanceEm = 1.25  // the room it takes in a line
	emojiSideEm    = 1.15  // the side of the picture
	emojiMiddleEm  = 0.375 // the picture's middle above the baseline: half a capital
)

// EmojiBox is where an emoji goes in a line.
type EmojiBox struct {
	// Advance is the pen advance and Lead the space before the picture, in
	// pixels.
	Advance, Lead float64
	// Side is the width and height of the picture and Rise its top above the
	// baseline, in whole pixels.
	Side, Rise int
}

// EmojiBoxFor returns the box of an emoji in text of sizePx. cell is the cell of
// a fixed-width face, or 0 (see CellOf): there an emoji takes one cell, as every
// character does, and is made small enough for it.
func EmojiBoxFor(sizePx, cell float64) EmojiBox {
	adv, side := emojiAdvanceEm*sizePx, emojiSideEm*sizePx
	if cell > 0 {
		adv, side = cell, min(side, cell)
	}
	b := EmojiBox{
		Advance: math.Round(adv*64) / 64, // what a shaped advance can hold
		Side:    max(1, int(math.Round(side))),
	}
	b.Lead = (b.Advance - float64(b.Side)) / 2
	b.Rise = int(math.Round(emojiMiddleEm*sizePx + float64(b.Side)/2))
	return b
}

// Characters that make a sequence an emoji.
const (
	emojiSelector  = '\ufe0f' // asks for the emoji of a character that is also text
	textSelector   = '\ufe0e' // asks for the text
	joiner         = '\u200d'
	keycap         = '\u20e3' // after a digit and the selector
	emojiLowest    = 0x231A   // the first character that is an emoji unasked
	flagLetterLow  = 0x1F1E6
	flagLetterHigh = 0x1F1FF
	skinToneLow    = 0x1F3FB
	skinToneHigh   = 0x1F3FF
)

// emojiPresentation holds the characters shown as emoji unless the text asks
// otherwise (Emoji_Presentation in Unicode's emoji-data.txt). Blocks kept for
// emoji alone are listed whole, so that new ones need no change here: whether
// there is a picture is the source's to say.
var emojiPresentation = &unicode.RangeTable{
	R16: []unicode.Range16{
		{0x231A, 0x231B, 1}, {0x23E9, 0x23EC, 1}, {0x23F0, 0x23F0, 1}, {0x23F3, 0x23F3, 1},
		{0x25FD, 0x25FE, 1}, {0x2614, 0x2615, 1}, {0x2648, 0x2653, 1}, {0x267F, 0x267F, 1},
		{0x2693, 0x2693, 1}, {0x26A1, 0x26A1, 1}, {0x26AA, 0x26AB, 1}, {0x26BD, 0x26BE, 1},
		{0x26C4, 0x26C5, 1}, {0x26CE, 0x26CE, 1}, {0x26D4, 0x26D4, 1}, {0x26EA, 0x26EA, 1},
		{0x26F2, 0x26F3, 1}, {0x26F5, 0x26F5, 1}, {0x26FA, 0x26FA, 1}, {0x26FD, 0x26FD, 1},
		{0x2705, 0x2705, 1}, {0x270A, 0x270B, 1}, {0x2728, 0x2728, 1}, {0x274C, 0x274C, 1},
		{0x274E, 0x274E, 1}, {0x2753, 0x2755, 1}, {0x2757, 0x2757, 1}, {0x2795, 0x2797, 1},
		{0x27B0, 0x27B0, 1}, {0x27BF, 0x27BF, 1}, {0x2B1B, 0x2B1C, 1}, {0x2B50, 0x2B50, 1},
		{0x2B55, 0x2B55, 1},
	},
	R32: []unicode.Range32{
		{0x1F004, 0x1F004, 1}, {0x1F0CF, 0x1F0CF, 1}, {0x1F18E, 0x1F18E, 1}, {0x1F191, 0x1F19A, 1},
		{0x1F1E6, 0x1F1FF, 1}, {0x1F201, 0x1F201, 1}, {0x1F21A, 0x1F21A, 1}, {0x1F22F, 0x1F22F, 1},
		{0x1F232, 0x1F236, 1}, {0x1F238, 0x1F23A, 1}, {0x1F250, 0x1F251, 1}, {0x1F300, 0x1F320, 1},
		{0x1F32D, 0x1F335, 1}, {0x1F337, 0x1F37C, 1}, {0x1F37E, 0x1F393, 1}, {0x1F3A0, 0x1F3CA, 1},
		{0x1F3CF, 0x1F3D3, 1}, {0x1F3E0, 0x1F3F0, 1}, {0x1F3F4, 0x1F3F4, 1}, {0x1F3F8, 0x1F43E, 1},
		{0x1F440, 0x1F440, 1}, {0x1F442, 0x1F4FC, 1}, {0x1F4FF, 0x1F53D, 1}, {0x1F54B, 0x1F54E, 1},
		{0x1F550, 0x1F567, 1}, {0x1F57A, 0x1F57A, 1}, {0x1F595, 0x1F596, 1}, {0x1F5A4, 0x1F5A4, 1},
		{0x1F5FB, 0x1F64F, 1}, {0x1F680, 0x1F6C5, 1}, {0x1F6CC, 0x1F6CC, 1}, {0x1F6D0, 0x1F6D2, 1},
		{0x1F6D5, 0x1F6DF, 1}, {0x1F6EB, 0x1F6EC, 1}, {0x1F6F4, 0x1F6FF, 1}, {0x1F7E0, 0x1F7EB, 1},
		{0x1F7F0, 0x1F7F0, 1}, {0x1F90C, 0x1F93A, 1}, {0x1F93C, 0x1F945, 1}, {0x1F947, 0x1F9FF, 1},
		{0x1FA70, 0x1FAFF, 1},
	},
}

// marksEmoji reports whether r can make the cluster it is in an emoji. A line
// without such a character holds none.
func marksEmoji(r rune) bool {
	switch {
	case r < emojiLowest, r > 0x2B55 && r < 0xFE0F, r > 0xFE0F && r < 0x1F004:
		return false
	}
	return r == emojiSelector || unicode.Is(emojiPresentation, r)
}

// emojiEnd is where the emoji that starts at byte at of s ends, or at when none
// starts there. The end is that of the grapheme cluster (UAX #29), so a caret
// never stops inside an emoji.
func emojiEnd(s string, at int) int {
	first, n := utf8.DecodeRuneInString(s[at:])
	end := at + n
	next, n := utf8.DecodeRuneInString(s[end:])
	switch {
	case first >= '0' && first <= '9' || first == '#' || first == '*':
		if mark, _ := utf8.DecodeRuneInString(s[end+n:]); next != emojiSelector || mark != keycap {
			return at
		}
	case first >= flagLetterLow && first <= flagLetterHigh:
		if next < flagLetterLow || next > flagLetterHigh {
			return at
		}
		end += n
	case next == textSelector:
		return at
	case next == emojiSelector:
		if first != '©' && first != '®' && !pictographic(first) {
			return at
		}
	case isSkinTone(next) && pictographic(first):
	case !unicode.Is(emojiPresentation, first):
		return at
	}
	for joined := false; ; end += n {
		var r rune
		r, n = utf8.DecodeRuneInString(s[end:])
		if n == 0 || !extendsEmoji(r) && !(joined && pictographic(r)) {
			return end
		}
		joined = r == joiner
	}
}

func isSkinTone(r rune) bool { return r >= skinToneLow && r <= skinToneHigh }

// extendsEmoji reports whether r belongs to the emoji before it.
func extendsEmoji(r rune) bool {
	return r == joiner || isSkinTone(r) || unicode.Is(unicode.M, r) ||
		r >= 0xE0020 && r <= 0xE007F // the letters of a region's flag
}

// pictographic reports whether r is in a block of signs an emoji is made from.
func pictographic(r rune) bool {
	return r >= 0x203C && r <= 0x2BFF || r >= 0x3030 && r <= 0x3299 || r >= 0x1F000 && r <= 0x1FAFF
}

// drawsCluster reports whether cluster, an emoji by its characters, is drawn as
// one beside f. Text that a font draws and that does not ask for the emoji stays
// text.
func (st *emojiStore) drawsCluster(f *font.Font, cluster string) bool {
	if !strings.ContainsRune(cluster, emojiSelector) && (!lacksAny(f, cluster) || !lacksAny(fallbackFont(), cluster)) {
		return false
	}
	return st.draws(cluster)
}

func lacksAny(f *font.Font, s string) bool {
	for _, r := range s {
		if lacks(f, r) {
			return true
		}
	}
	return false
}

// emojiGlyph is the shaped form of an emoji run: no outline, and the advance of
// its box.
func (f *goTextFace) emojiGlyph(run TextRun) glyphInstance {
	return glyphInstance{
		face:      f,
		emoji:     run.Text,
		xAdv:      f64ToFix(f.emojiBox().Advance),
		startByte: run.Start,
		endByte:   run.Start + len(run.Text),
		squeeze:   1,
	}
}

// emojiBox is the box of an emoji beside f's text.
func (f *goTextFace) emojiBox() EmojiBox {
	f.fallback() // finds the cell
	return EmojiBoxFor(f.sizePx, f.cell)
}

// drawEmoji composites the picture of cluster onto dst with the pen at (penX,
// penY), at the opacity of alpha. The picture keeps its own colours.
func (f *goTextFace) drawEmoji(dst *image.RGBA, clip image.Rectangle, cluster string, penX, penY float64, alpha uint8) {
	box := f.emojiBox()
	pic := EmojiImage(cluster, box.Side)
	if pic == nil {
		return
	}
	at := image.Pt(int(math.Round(penX+box.Lead)), int(math.Round(penY))-box.Rise)
	r := pic.Rect.Add(at).Intersect(clip)
	draw.DrawMask(dst, r, pic, r.Min.Sub(at), image.NewUniform(color.Alpha{A: alpha}), image.Point{}, draw.Over)
}

// lru is a map that holds at most max entries and drops the one unused longest.
// The zero value with max set is ready to use.
type lru[K comparable, V any] struct {
	max   int
	clock uint64
	m     map[K]*lruEntry[V]
}

type lruEntry[V any] struct {
	value    V
	lastUsed uint64
}

func (c *lru[K, V]) get(key K) (V, bool) {
	e, ok := c.m[key]
	if !ok {
		var none V
		return none, false
	}
	c.clock++
	e.lastUsed = c.clock
	return e.value, true
}

func (c *lru[K, V]) put(key K, value V) {
	if c.m == nil {
		c.m = map[K]*lruEntry[V]{}
	}
	if _, ok := c.m[key]; !ok && len(c.m) >= c.max {
		var victim K
		oldest := uint64(math.MaxUint64)
		for k, e := range c.m {
			if e.lastUsed < oldest {
				victim, oldest = k, e.lastUsed
			}
		}
		delete(c.m, victim)
	}
	c.clock++
	c.m[key] = &lruEntry[V]{value: value, lastUsed: c.clock}
}
