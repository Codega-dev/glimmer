package canvas

import (
	"bytes"
	"image"
	"image/color"
	"testing"
)

// A single-baseline draw of text holding a line break paints the same pixels
// as the text with the break replaced by a space — nothing overstruck onto
// the first line, nothing run through the break as a glyph. This is the bug
// that kept resurfacing widget by widget (a description with paragraphs handed
// to a TextInput, a multi-line cell in a tree) whenever a caller took the
// baseline contract at its word; the fix lives at the seam so no widget has to
// remember it.
func TestDrawText_LineBreakPaintsAsOneLine(t *testing.T) {
	face := NewUIFace(14)
	paint := func(s string) []byte {
		surf := NewCPUSurface(200, 40)
		surf.DrawText(s, face, image.Pt(4, 24), color.Black)
		return surf.Image().Pix
	}
	broken := paint("first line\nsecond line\r\nthird\vand\u2028last")
	oneLine := paint("first line second line  third and last")
	if !bytes.Equal(broken, oneLine) {
		t.Fatal("text with line breaks does not paint as the one line the baseline contract promises")
	}
	// And it is not the degenerate case where nothing painted at all.
	if bytes.Equal(broken, NewCPUSurface(200, 40).Image().Pix) {
		t.Fatal("nothing was painted")
	}
}

// Metrics agree with paint: a break measures as a space, and CaretOffsets keeps
// one stop per rune of the ORIGINAL string, so a caller indexing by its own
// rune positions is never off by one after a "\r\n".
func TestFaceMetrics_LineBreakMeasuresAsASpace(t *testing.T) {
	face := NewUIFace(14)
	if a, b := face.Advance("ab\ncd"), face.Advance("ab cd"); a != b {
		t.Fatalf("Advance: with break %d, with space %d", a, b)
	}
	broken := face.CaretOffsets("ab\r\ncd")
	if len(broken) != len([]rune("ab\r\ncd"))+1 {
		t.Fatalf("CaretOffsets must keep one stop per original rune, got %d", len(broken))
	}
	spaced := face.CaretOffsets("ab  cd")
	for i := range broken {
		if broken[i] != spaced[i] {
			t.Fatalf("CaretOffsets diverge at %d: %v vs %v", i, broken, spaced)
		}
	}
}

func TestSingleLine_PreservesRuneCountAndUnbrokenStrings(t *testing.T) {
	if got := SingleLine("plain"); got != "plain" {
		t.Fatalf("unbroken string changed: %q", got)
	}
	in := "a\r\nb\nc\rd\ve\ff\u0085g\u2028h\u2029 – é"
	got := SingleLine(in)
	if got != "a  b c d e f g h  – é" {
		t.Fatalf("SingleLine(%q) = %q", in, got)
	}
	if len([]rune(got)) != len([]rune(in)) {
		t.Fatal("rune count changed")
	}
}
