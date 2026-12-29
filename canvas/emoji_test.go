package canvas

import (
	"bytes"
	"image"
	"image/color"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-text/typesetting/segmenter"
)

// fakeEmojis draws every emoji but those in lacks as one green square, and
// counts what it is asked.
type fakeEmojis struct {
	lacks       []string
	asked, drew int
}

var fakeGreen = color.RGBA{G: 0xff, A: 0xff}

func (s *fakeEmojis) HasEmoji(cluster string) bool {
	s.asked++
	return !slices.Contains(s.lacks, cluster)
}

func (s *fakeEmojis) EmojiPicture(string) image.Image {
	s.drew++
	img := image.NewRGBA(image.Rect(0, 0, EmojiPictureSize, EmojiPictureSize))
	for y := 10; y < EmojiPictureSize-10; y++ {
		for x := 10; x < EmojiPictureSize-10; x++ {
			img.SetRGBA(x, y, fakeGreen)
		}
	}
	return img
}

// withEmojis installs src for one test.
func withEmojis(t *testing.T, src EmojiSource) {
	t.Helper()
	before := emojis.Load()
	SetEmojiSource(src)
	t.Cleanup(func() { emojis.Store(before) })
}

const (
	family    = "👨\u200d👩\u200d👧"
	flagNO    = "🇳🇴"
	thumbDark = "👍🏿"
	keycap1   = "1\ufe0f\u20e3"
	scotland  = "🏴\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F"
	heartFire = "❤\ufe0f\u200d🔥"
)

// TestEmojiEndIsAClusterEnd: an emoji is found whole, and ends where the
// grapheme cluster does, which is where carets stop.
func TestEmojiEndIsAClusterEnd(t *testing.T) {
	for _, s := range []string{"😀", family, flagNO, thumbDark, keycap1, scotland, heartFire, "⚠\ufe0f", "™\ufe0f", "☝🏽", "⭐", "👁\ufe0f\u200d🗨\ufe0f"} {
		for _, after := range []string{"", "a", " ", "😀", "\u200b", flagNO} {
			line := s + after
			if got := emojiEnd(line, 0); got != len(s) {
				t.Errorf("%+q: the emoji ends at %d, want %d", line, got, len(s))
			}
			var seg segmenter.Segmenter
			seg.Init([]rune(line))
			it := seg.GraphemeIterator()
			it.Next()
			if got := string(it.Grapheme().Text); got != s {
				t.Errorf("%+q: the first grapheme is %+q, not the emoji", line, got)
			}
		}
	}
	for _, s := range []string{"a", "1", "#", "1\ufe0f", "✓", "™", "→", "⚠", "😀\ufe0e", "\U0001F1F3", "é\ufe0f", "中", "\u200d"} {
		if got := emojiEnd(s, 0); got != 0 {
			t.Errorf("%+q is taken for an emoji %d bytes long", s, got)
		}
	}
}

// split writes the runs of s with emoji in braces and the fallback's in brackets.
func split(fam Family, s string) string {
	runs := SplitFallback(bundledSource(fam, false).face.Font, s)
	if runs == nil {
		return s
	}
	var out strings.Builder
	for _, r := range runs {
		switch {
		case r.Emoji:
			out.WriteString("{" + r.Text + "}")
		case r.Fallback:
			out.WriteString("[" + r.Text + "]")
		default:
			out.WriteString(r.Text)
		}
	}
	return out.String()
}

// TestSplitFallbackSetsEmojiApart checks which characters become pictures.
func TestSplitFallbackSetsEmojiApart(t *testing.T) {
	withEmojis(t, &fakeEmojis{lacks: []string{"🦖"}})
	for s, want := range map[string]string{
		"plain":                   "plain",
		"a 😀 b":                   "a {😀} b",
		"😀😀":                      "{😀}{😀}",
		family + "Δ" + flagNO:     "{" + family + "}[Δ]{" + flagNO + "}",
		"1" + keycap1 + "1":       "1{" + keycap1 + "}1",
		"✓ ™ © → ⚠":               "[✓] ™ © → [⚠]",
		"™\ufe0f ⚠\ufe0f":         "{™\ufe0f} {⚠\ufe0f}",
		"😀\ufe0e":                 "😀\ufe0e",
		"a 🦖":                     "a 🦖",
		thumbDark + "\u200bκ\xff": "{" + thumbDark + "}\u200b[κ]\ufffd",
		"μ" + "ορφή" + heartFire:  "[μορφή]{" + heartFire + "}",
	} {
		if got := split(FamilySans, s); got != want {
			t.Errorf("%+q splits as %+q, want %+q", s, got, want)
		}
	}
	if got := string(MissingUIGlyphs("😀 " + family + " 🦖")); got != "🦖" {
		t.Errorf("MissingUIGlyphs reports %q, want only the emoji without a picture", got)
	}

	withEmojis(t, nil)
	if got := split(FamilySans, "a 😀 Δ"); got != "a 😀 [Δ]" {
		t.Errorf("without a source the line splits as %q", got)
	}
}

// TestPlainTextAsksForNoEmoji: the source is not touched by a line without one.
func TestPlainTextAsksForNoEmoji(t *testing.T) {
	src := &fakeEmojis{}
	withEmojis(t, src)
	for _, s := range []string{"plain words 123 #1 *", "Größe – “naïve” … €", "✓ ™ → ⚠", "μορφή", "中文字"} {
		SplitFallback(bundledSource(FamilySans, false).face.Font, s)
	}
	if src.asked != 0 {
		t.Errorf("the source was asked %d times", src.asked)
	}
	f := bundledSource(FamilySans, false).face.Font
	if n := testing.AllocsPerRun(100, func() { SplitFallback(f, "a line of plain words – and a dash") }); n != 0 {
		t.Errorf("a line without emoji costs %v allocations", n)
	}
}

// TestEmojiMeasures: an emoji is 1.25 em wide in every face, a cell beside a
// fixed-width one, and carets stand only at its two sides.
func TestEmojiMeasures(t *testing.T) {
	withEmojis(t, &fakeEmojis{})
	for name, f := range styles() {
		want := 25 // of 20 pixels
		if strings.HasPrefix(name, "mono") {
			want = f.Advance("M")
		}
		for _, s := range []string{"😀", family, flagNO, thumbDark, keycap1, scotland} {
			if got := f.Advance(s); got != want {
				t.Errorf("%s: %+q is %d wide, want %d", name, s, got, want)
			}
			offs := f.CaretOffsets(s)
			for i, x := range offs[:len(offs)-1] {
				if x != 0 {
					t.Errorf("%s: %+q has a caret at %d before rune %d", name, s, x, i)
				}
			}
			checkLine(t, f, "a "+s+" b"+s)
		}
	}
}

// TestSettingEmojisMeasuresAgain: a face forgets the widths another source gave,
// and a default never takes a host's choice away.
func TestSettingEmojisMeasuresAgain(t *testing.T) {
	withEmojis(t, nil)
	f := cpuFaceFor(FamilySans, 20, 400, false)
	boxed, boxedCarets := f.Advance("😀"), f.CaretOffsets("😀")
	SetDefaultEmojiSource(&fakeEmojis{})
	if got := f.Advance("😀"); got != boxed {
		t.Errorf("a default source replaced nil: %d wide, want %d", got, boxed)
	}
	SetEmojiSource(&fakeEmojis{})
	if got := f.Advance("😀"); got != 25 || boxed == 25 {
		t.Errorf("%d wide with a source and %d without, want 25 and another", got, boxed)
	}
	if got := f.CaretOffsets("😀"); slices.Equal(got, boxedCarets) || got[1] != 25 {
		t.Errorf("carets %v with a source, %v without", got, boxedCarets)
	}
	emojis.Store(nil)
	SetDefaultEmojiSource(&fakeEmojis{})
	if got := f.Advance("😀"); got != 25 {
		t.Errorf("a default source is not used where none was set: %d wide", got)
	}
}

// TestEmojiImageIsKept: a picture is asked for once, and one size of it is one
// image, which textures are keyed on.
func TestEmojiImageIsKept(t *testing.T) {
	src := &fakeEmojis{}
	withEmojis(t, src)
	a, b := EmojiImage("😀", 20), EmojiImage("😀", 31)
	if a == nil || b == nil || a.Rect.Dx() != 20 || b.Rect.Dx() != 31 {
		t.Fatalf("images of the wrong size: %v %v", a, b)
	}
	if EmojiImage("😀", 20) != a {
		t.Error("the same size is another image the second time")
	}
	if src.drew != 1 {
		t.Errorf("the source drew %d times, want once", src.drew)
	}
	for i := range 2 * emojiScaledMax {
		EmojiImage("😀", i%300+1)
		EmojiImage(string(rune(0x1F300+i%200)), 9)
	}
	st := emojis.Load()
	if n := len(st.scaled.m); n > emojiScaledMax {
		t.Errorf("%d sizes are kept, want at most %d", n, emojiScaledMax)
	}
	if n := len(st.pictures.m); n > emojiPicturesMax {
		t.Errorf("%d pictures are kept, want at most %d", n, emojiPicturesMax)
	}
}

// TestEmojiDrawnOnTheCPU: the picture stands in its box in its own colours,
// inside the clip, as opaque as the text.
func TestEmojiDrawnOnTheCPU(t *testing.T) {
	withEmojis(t, &fakeEmojis{})
	f := cpuFaceFor(FamilySans, 40, 400, false)
	box := EmojiBoxFor(40, 0)
	mid := image.Pt(10+int(box.Lead)+box.Side/2, 60-box.Rise+box.Side/2)

	s := NewCPUSurface(100, 100)
	s.DrawText("😀", f, image.Pt(10, 60), color.RGBA{R: 0xff, A: 0xff})
	if got := s.Image().RGBAAt(mid.X, mid.Y); got != fakeGreen {
		t.Errorf("the middle of the emoji is %v, want the picture's %v", got, fakeGreen)
	}
	if r := inkRight(s.Image()); r < 10 || r > 10+int(box.Advance) {
		t.Errorf("the emoji ends at %d, outside its advance", r)
	}

	s = NewCPUSurface(100, 100)
	s.DrawText("😀", f, image.Pt(10, 60), color.NRGBA{R: 0xff, A: 0x80})
	if got := s.Image().RGBAAt(mid.X, mid.Y); got.A != 0x80 || got.G != 0x80 || got.R != 0 {
		t.Errorf("half as opaque it is %v", got)
	}

	s = NewCPUSurface(100, 100)
	s.SubSurface(image.Rect(0, 0, mid.X, 100)).DrawText("😀", f, image.Pt(10, 60), color.Black)
	if in, out := s.Image().RGBAAt(mid.X-1, mid.Y), s.Image().RGBAAt(mid.X, mid.Y); in.A == 0 || out.A != 0 {
		t.Errorf("at the clip's edge: %v inside and %v outside", in, out)
	}
}

// TestPDFEmoji: a picture is stored once with its transparency, placed where the
// raster backends place it, and its characters are in the text.
func TestPDFEmoji(t *testing.T) {
	withEmojis(t, &fakeEmojis{})
	doc := NewPDFDocument(400, 200, 96)
	page := doc.AddPage()
	page.DrawText("one 😀 "+family+" end", page.NewFace(FamilySans, 16, 400, false), image.Pt(20, 60), color.Black)
	page.DrawText("😀", page.NewFace(FamilyMono, 30, 700, false), image.Pt(20, 120), color.Black)
	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatal(err)
	}
	pdf := parsePDF(t, buf.Bytes())
	images, masks := 0, 0
	for _, o := range pdf.objects {
		if o.dict()["Subtype"] == pdfName("Image") {
			images++
			if o.dict()["SMask"] != nil {
				masks++
			}
		}
	}
	// The fake draws every emoji alike, so all of them are one image and a mask.
	if images != 2 || masks != 1 {
		t.Errorf("%d image objects, %d with a mask; want 2 and 1", images, masks)
	}
	raw := inflatePDF(t, buf.Bytes())
	if n := strings.Count(raw, " Do Q"); n != 3 {
		t.Errorf("%d pictures are drawn, want 3", n)
	}
	if n, m := strings.Count(raw, "3 Tr"), strings.Count(raw, "0 Tr"); n != 3 || m != 3 {
		t.Errorf("unseen text is begun %d times and ended %d, want 3 each", n, m)
	}

	tool, err := exec.LookPath("pdftotext")
	if err != nil {
		return
	}
	path := filepath.Join(t.TempDir(), "emoji.pdf")
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	text, err := exec.Command(tool, path, "-").Output()
	if err != nil {
		t.Fatal(err)
	}
	if want := "one 😀 " + family + " end"; !strings.Contains(string(text), want) {
		t.Errorf("a reader extracts %+q, want %+q in it", text, want)
	}
}
