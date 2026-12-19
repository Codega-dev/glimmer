package canvas

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/ricochet2200/glimmer/render/fonts"
)

const greekAlphabet = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΣΤΥΦΧΨΩαβγδεζηθικλμνξοπρσςτυφχψωάέήίόύώϊϋΐΰΆΈΉΊΌΎΏϕϑϵ"

// The signs documents use, by whether either font has them.
const (
	signsDrawn   = "λμΔκϕ⁻≤≥≈√∑→↔✓●■▶⚠℞⁰⁴⁺₀₁₂⇒↑↓≠∞∫∂∏±×°µ"
	signsMissing = "✕⋮⏱❗✔∇∈∉∩∪⊂⊆∧∨∀∃∝∠⊥∥≡≪≫⌀∘✘☐☑☒"
)

// invisibles draw nothing and take no width.
var invisibles = []rune{0x200E, 0x200B, 0xFEFF, 0xFE0F}

// styles are the faces the bundled families give at one size.
func styles() map[string]*goTextFace {
	out := map[string]*goTextFace{}
	for name, fam := range map[string]Family{"sans": FamilySans, "serif": FamilySerif, "mono": FamilyMono} {
		for _, weight := range []int{400, 600, 700} {
			for _, italic := range []bool{false, true} {
				out[fmt.Sprintf("%s %d italic=%v", name, weight, italic)] = cpuFaceFor(fam, 20, weight, italic)
			}
		}
	}
	return out
}

// boxes counts the missing-glyph boxes s is drawn with, and glyphs its glyphs.
func boxes(f *goTextFace, s string) (boxes, glyphs int) {
	f.shapeGlyphs(s, false, func(g glyphInstance) {
		glyphs++
		if g.gid == 0 {
			boxes++
		}
	})
	return boxes, glyphs
}

// TestFallbackFontCoversGreek draws Greek and the signs in every bundled face.
func TestFallbackFontCoversGreek(t *testing.T) {
	for name, f := range styles() {
		t.Run(name, func(t *testing.T) {
			for _, r := range greekAlphabet + signsDrawn {
				if n, _ := boxes(f, string(r)); n != 0 {
					t.Errorf("%c (%U) draws the missing-glyph box", r, r)
				}
				if f.Advance(string(r)) <= 0 {
					t.Errorf("%c (%U) has no width", r, r)
				}
			}
			for _, word := range []string{"μορφή", "Ωμέγα", "α\u0301λφα"} {
				if n, _ := boxes(f, word); n != 0 {
					t.Errorf("%q draws %d missing-glyph boxes", word, n)
				}
			}
			for _, line := range []string{"ΔE ≤ 2.0", "α-synuclein at 10 µm", "a κ b ϕ c"} {
				checkLine(t, f, line)
			}
		})
	}
	if got := MissingUIGlyphs(greekAlphabet + signsDrawn); len(got) != 0 {
		t.Errorf("MissingUIGlyphs reports %q, which are drawn", string(got))
	}
}

// checkLine holds the measured width, the carets and the drawn glyphs of one
// line to each other.
func checkLine(t *testing.T, f *goTextFace, line string) {
	t.Helper()
	offs := f.CaretOffsets(line)
	if len(offs) != len([]rune(line))+1 {
		t.Fatalf("%q: %d carets", line, len(offs))
	}
	if offs[len(offs)-1] != f.Advance(line) {
		t.Errorf("%q: last caret %d, advance %d", line, offs[len(offs)-1], f.Advance(line))
	}
	if !slices.IsSorted(offs) {
		t.Errorf("%q: carets go backwards: %v", line, offs)
	}
	// Two bars the line apart stand as far apart as the line measures.
	bars := func(s string) int {
		c := NewCPUSurface(600, 60)
		c.DrawText(s, f, image.Pt(10, 40), color.Black)
		return inkRight(c.Image())
	}
	if f.oblique || f.italic {
		return // the bar leans; its right edge is no measure
	}
	want := inkRight(drawnBar(f)) + f.Advance(line)
	if got := bars(line + "|"); got < want-2 || got > want+2 {
		t.Errorf("%q: the bar after it ends at %d, want about %d", line, got, want)
	}
}

func drawnBar(f *goTextFace) *image.RGBA {
	c := NewCPUSurface(600, 60)
	c.DrawText("|", f, image.Pt(10, 40), color.Black)
	return c.Image()
}

// inkRight is the column of the rightmost inked pixel.
func inkRight(img *image.RGBA) int {
	b := img.Bounds()
	for x := b.Max.X - 1; x >= 0; x-- {
		for y := b.Min.Y; y < b.Max.Y; y++ {
			if img.RGBAAt(x, y).A > 100 {
				return x
			}
		}
	}
	return -1
}

// TestFallbackLeavesCoveredTextAlone: a line the face covers is never split, and
// shapes exactly as the face alone shapes it.
func TestFallbackLeavesCoveredTextAlone(t *testing.T) {
	for name, f := range styles() {
		for _, s := range []string{"", "AVATAR To. Wave 0123", "Größe – “naïve” … €", "e\u0301", "a\u200bb\u200e\ufeffc\ufe0f", "x\u2009y\u00a0z"} {
			if runs := SplitFallback(f.src.face.Font, s); runs != nil {
				t.Errorf("%s: %q is split: %v", name, s, runs)
			}
			var split, whole []glyphInstance
			f.shapeGlyphs(s, true, func(g glyphInstance) { split = append(split, g) })
			f.shapeRun(s, 0, true, func(g glyphInstance) { whole = append(whole, g) })
			if fmt.Sprint(split) != fmt.Sprint(whole) {
				t.Errorf("%s: %q shapes differently", name, s)
			}
		}
	}
	// Geist has these Greek letters itself.
	if runs := SplitFallback(bundledSource(FamilySans, false).face.Font, "λ μ Ω Λ π ω"); runs != nil {
		t.Errorf("letters Geist has are split off: %v", runs)
	}
}

// BenchmarkSplitFallbackCovered is what the split costs text it leaves alone.
func BenchmarkSplitFallbackCovered(b *testing.B) {
	f := bundledSource(FamilySans, false).face.Font
	for b.Loop() {
		SplitFallback(f, "A line of plain words, as long as most labels are")
	}
}

// TestSplitFallbackKeepsWordsAndClusters checks which characters change font.
func TestSplitFallbackKeepsWordsAndClusters(t *testing.T) {
	for _, c := range []struct {
		fam  Family
		s    string
		want string // the runs, the fallback's in brackets
	}{
		{FamilySans, "μορφή of λ", "[μορφή] of λ"},
		{FamilySans, "ΔE λ", "[Δ]E λ"},
		{FamilySans, "α-λ", "[α]-λ"},
		{FamilySans, "κ ϕ", "[κ] [ϕ]"},
		{FamilySans, "λ\u0301έ", "[λ\u0301έ]"},
		{FamilySans, "a ⚠\ufe0f b", "a [⚠\ufe0f] b"},
		{FamilySans, "\u200e\ufeffΔ\u200bx", "\u200e\ufeff[Δ\u200b]x"},
		{FamilySans, "✔\ufe0f ✓", "✔\ufe0f [✓]"},
		{FamilySans, "Δ\xff", "[Δ]\ufffd"},
		{FamilySans, "\xffΔ", "\ufffd[Δ]"},
		{FamilySerif, "x ≤ y → π", "x [≤] y [→] [π]"},
	} {
		got := ""
		for _, r := range SplitFallback(bundledSource(c.fam, false).face.Font, c.s) {
			if r.Fallback {
				got += "[" + r.Text + "]"
			} else {
				got += r.Text
			}
		}
		if got != c.want {
			t.Errorf("%q splits as %q, want %q", c.s, got, c.want)
		}
	}
}

// TestMissingSignsAreStillReported: what neither font has draws a box, and is
// reported, in every weight.
func TestMissingSignsAreStillReported(t *testing.T) {
	if got := string(MissingUIGlyphs("Δ " + signsMissing)); got != signsMissing {
		t.Errorf("reported %q, want %q", got, signsMissing)
	}
	for name, f := range styles() {
		for _, r := range signsMissing {
			if n, _ := boxes(f, string(r)); n != 1 && strings.HasPrefix(name, "sans") {
				t.Errorf("%s: %c (%U) draws %d boxes, want 1", name, r, r, n)
			}
		}
	}
}

// TestInvisibleCharactersTakeNoRoom puts each between letters and after signs,
// in the chosen font and in the fallback.
func TestInvisibleCharactersTakeNoRoom(t *testing.T) {
	for name, f := range styles() {
		for _, r := range invisibles {
			for _, s := range []string{"ab%sc", "%sab", "⚠%s", "έ%sα", "a%sΔ", "●%s"} {
				with, without := fmt.Sprintf(s, string(r)), fmt.Sprintf(s, "")
				if n, _ := boxes(f, with); n != 0 {
					t.Errorf("%s: %+q draws a missing-glyph box", name, with)
				}
				if a, b := f.Advance(with), f.Advance(without); a != b {
					t.Errorf("%s: %+q is %d wide, without it %d", name, with, a, b)
				}
				if got := MissingUIGlyphs(with); len(got) != 0 {
					t.Errorf("%+q: reported %U", with, got)
				}
			}
		}
		if n, _ := boxes(f, "a\u2009κ"); n != 0 || f.Advance("a\u2009b") <= f.Advance("ab") {
			t.Errorf("%s: a thin space has a box or no width", name)
		}
	}
}

// TestFallbackKeepsToTheCell: beside a fixed-width face every character takes
// one cell, with its ink inside it.
func TestFallbackKeepsToTheCell(t *testing.T) {
	for name, f := range styles() {
		if !strings.HasPrefix(name, "mono") {
			continue
		}
		cell := 0.0
		f.shapeRun("0", 0, false, func(g glyphInstance) { cell = fixToF64(g.xAdv) })
		for _, line := range []string{"ΔE ≤ 2.0 α-b", "μορφή", "Ωμέγα", "κ✓⚠ϕ", "ψω\u0301"} {
			clusters := 0
			for _, r := range line {
				if !extendsCluster(r) {
					clusters++
				}
			}
			adv := 0.0
			f.shapeGlyphs(line, true, func(g glyphInstance) {
				for _, sg := range g.segs {
					if x := float64(sg.Args[0].X) + fixToF64(g.xOff); g.face != f && g.xAdv > 0 && (x < -1.5 || x > cell+1.5) {
						t.Errorf("%s: %q: a point at %.1f is outside the cell of %.1f", name, line, x, cell)
					}
				}
				adv += fixToF64(g.xAdv)
			})
			if adv != cell*float64(clusters) {
				t.Errorf("%s: %q is %v wide, want %d cells of %v", name, line, adv, clusters, cell)
			}
		}
	}
	if sans := cpuFaceFor(FamilySans, 20, 400, false); sans.fallback() == nil || sans.cell != 0 {
		t.Errorf("a proportional face has a cell of %v", sans.cell)
	}
}

// TestFallbackCuts: heavier text gets a heavier fallback, slanted text a slanted
// one, every cut holds the same characters, and together they stay small.
func TestFallbackCuts(t *testing.T) {
	ink := func(weight int) int {
		c := NewCPUSurface(200, 80)
		c.DrawText("κβγ", cpuFaceFor(FamilySans, 48, weight, false), image.Pt(5, 60), color.Black)
		sum := 0
		for i := 3; i < len(c.Image().Pix); i += 4 {
			sum += int(c.Image().Pix[i])
		}
		return sum
	}
	if r, s, b := ink(400), ink(600), ink(700); r >= s || s >= b {
		t.Errorf("ink at 400, 600 and 700 = %d, %d, %d, want it to grow", r, s, b)
	}
	total, files := 0, map[string]bool{}
	for _, weight := range []int{0, 300, 400, 500, 600, 700, 900} {
		for _, italic := range []bool{false, true} {
			cut := FallbackCutFor(weight, italic)
			face := fallbackSource(cut).face
			for r := rune(0x20); r < 0x3000; r++ {
				_, want := fallbackFont().NominalGlyph(r)
				if _, got := face.NominalGlyph(r); got != want {
					t.Fatalf("%s: %U in the font is %v, in the others %v", cut.File, r, got, want)
				}
			}
			if slanted := cut.Oblique || strings.Contains(cut.File, "Italic"); slanted != italic {
				t.Errorf("weight %d italic=%v gives %+v", weight, italic, cut)
			}
			if !files[cut.File] {
				files[cut.File] = true
				total += len(fonts.Optional(cut.File))
			}
		}
	}
	if total >= 150_000 {
		t.Errorf("the fallback files hold %d bytes, want under 150,000", total)
	}
}

// TestFallbackFromManyGoroutines shapes and draws mixed lines at once, through
// faces that share their sources and build their fallback on first use. It is
// for the race detector.
func TestFallbackFromManyGoroutines(t *testing.T) {
	want := newGoTextFace(bundledSource(FamilySans, false), 17, 400, false).Advance("ΔE α-b μορφή")
	faces := []*goTextFace{
		newGoTextFace(bundledSource(FamilySans, false), 17, 400, false),
		newGoTextFace(bundledSource(FamilySans, false), 17, 400, false),
	}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			f := faces[i%len(faces)]
			if got := f.Advance("ΔE α-b μορφή"); got != want {
				t.Errorf("advance = %d, want %d", got, want)
			}
			if n, _ := boxes(f, "ΔE α-b μορφή"); n != 0 {
				t.Errorf("%d missing-glyph boxes", n)
			}
			NewCPUSurface(200, 40).DrawText("ΔE α-b μορφή", f, image.Pt(5, 30), color.Black)
		}()
	}
	wg.Wait()
}

// TestPDFFallbackText writes lines the fallback has a part in: the text reads
// back as it was written, and every glyph sits where the shaper put it.
func TestPDFFallbackText(t *testing.T) {
	for name, f := range styles() {
		t.Run(name, func(t *testing.T) {
			for _, want := range []string{"ΔE ≤ 2.0", "α-synuclein at 10 µm", "μορφή Ωμέγα!", "a ⚠\ufe0f b\u200bκ", "✔ κ"} {
				doc := NewPDFDocument(600, 100, 72) // one point a pixel
				doc.AddPage().DrawText(want, f, image.Pt(10, 50), color.Black)
				var buf bytes.Buffer
				if err := doc.Write(&buf); err != nil {
					t.Fatal(err)
				}
				r := parsePDF(t, buf.Bytes())
				if got := r.pageText(0); got != want {
					t.Errorf("copied %+q, want %+q", got, want)
				}
				fonts := map[pdfRef]*readFont{}
				r.checkPage(0, r.pages()[0], fonts)
				embedded := ""
				for ref := range fonts {
					embedded += string(r.get(ref).dict()["BaseFont"].(pdfName)) + " "
				}
				if !strings.Contains(embedded, "+Inter") {
					t.Errorf("%q: the fallback is not embedded, only %s", want, embedded)
				}
				var starts []float64
				pen := 10.0
				f.shapeGlyphs(want, false, func(g glyphInstance) {
					starts = append(starts, pen+fixToF64(g.xOff))
					pen += fixToF64(g.xAdv)
				})
				for i, x := range r.glyphStarts(0) {
					if d := x - starts[i]; d < -0.1 || d > 0.1 {
						t.Errorf("%q: glyph %d is at %.2f, want %.2f", want, i, x, starts[i])
					}
				}
			}
		})
	}
}

// glyphStarts is where a reader puts each glyph of sheet i: the text position,
// the widths and the adjustments, all under the horizontal scale.
func (f *readPDF) glyphStarts(i int) []float64 {
	page := f.get(pdfRef(f.pages()[i])).dict()
	fonts := page["Resources"].(pdfDict)["Font"].(pdfDict)
	var out []float64
	var widths pdfArray
	var size, x float64
	scale := 1.0
	for _, op := range f.operations(f.data(f.get(page["Contents"]))) {
		switch op.name {
		case "Tf":
			desc := f.get(f.get(fonts[op.args[0].(pdfName)]).dict()["DescendantFonts"].(pdfArray)[0]).dict()
			widths, size = desc["W"].(pdfArray)[1].(pdfArray), op.args[1].(float64)
		case "Tz":
			scale = op.args[0].(float64) / 100
		case "Td":
			x = op.args[0].(float64)
		case "Tm":
			x = op.args[4].(float64)
		case "TJ":
			for _, el := range op.args[0].(pdfArray) {
				switch el := el.(type) {
				case float64:
					x -= el / 1000 * size * scale
				case pdfBytes:
					for ; len(el) > 0; el = el[2:] {
						out = append(out, x)
						x += widths[int(el[0])<<8|int(el[1])].(float64) / 1000 * size * scale
					}
				}
			}
		}
	}
	return out
}
