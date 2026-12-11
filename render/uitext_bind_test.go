package render

import (
	"bytes"
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
)

// bindStrings are the strings the binding tests measure and paint: mixed case
// with a descender, digits and punctuation, and a long run that kerning and
// rounding would expose.
var bindStrings = []string{"Hello Ag 0123", "Jan 2026", "Description text here"}

// paintPix paints one run on a fresh CPU surface and returns its bytes, so two
// draw paths can be compared byte for byte.
func paintPix(draw func(dst canvas.Surface)) []byte {
	s := canvas.NewCPUSurface(220, 48)
	draw(s)
	return append([]byte(nil), s.Image().Pix...)
}

// TestDefaultFaceFollowsBoundSizes: with sizes bound, every default-face draw,
// measure, caret and metric reads the bound FontSize exactly as a TextAttr of
// that size would, and unbinding restores the reference ems to the pixel.
func TestDefaultFaceFollowsBoundSizes(t *testing.T) {
	t.Cleanup(func() { SetUITextSizes(0, 0) })
	SetUITextSizes(0, 0)

	refWidths := make([]int, len(bindStrings))
	refSmall := make([]int, len(bindStrings))
	refPix := make([][]byte, len(bindStrings))
	for i, s := range bindStrings {
		refWidths[i] = MeasureUITextWidth(s)
		refSmall[i] = MeasureUITextWidthSmall(s)
		refPix[i] = paintPix(func(d canvas.Surface) { DrawUIText(d, s, 4, 30, color.Black) })
		// The reference widths are the 12px / 11px faces themselves.
		if want := faceAdvanceWidth(gotextFace(FamilySans, baseEmLogicalPx, WeightRegular, false), s); refWidths[i] != want {
			t.Fatalf("unbound MeasureUITextWidth(%q) = %d, want the 12px face's %d", s, refWidths[i], want)
		}
		if want := faceAdvanceWidth(gotextFace(FamilySans, baseEmSmallLogicalPx, WeightRegular, false), s); refSmall[i] != want {
			t.Fatalf("unbound MeasureUITextWidthSmall(%q) = %d, want the 11px face's %d", s, refSmall[i], want)
		}
	}

	SetUITextSizes(20, 17)
	body := TextAttr{FontSize: 20, Proportional: true}
	small := TextAttr{FontSize: 17, Proportional: true}

	if h, a := RichTextMetrics(body); UITextHeight != h || UITextBaseline != a {
		t.Errorf("bound UITextHeight/Baseline = %d/%d, want FontSize 20's %d/%d", UITextHeight, UITextBaseline, h, a)
	}
	if h, a := RichTextMetrics(small); UITextHeightSmall != h || UITextBaselineSmall != a {
		t.Errorf("bound UITextHeightSmall/BaselineSmall = %d/%d, want FontSize 17's %d/%d", UITextHeightSmall, UITextBaselineSmall, h, a)
	}
	if got, want := UIEm(), emForHeight(20); math.Abs(got-want) > 1e-9 {
		t.Errorf("UIEm() = %v, want emForHeight(20) = %v", got, want)
	}
	bold := body
	bold.Bold = true
	for _, s := range bindStrings {
		if got, want := MeasureUITextWidth(s), MeasureRichText(s, body); got != want {
			t.Errorf("MeasureUITextWidth(%q) = %d, want FontSize 20's %d", s, got, want)
		}
		if got, want := MeasureUITextWidthSmall(s), MeasureRichText(s, small); got != want {
			t.Errorf("MeasureUITextWidthSmall(%q) = %d, want FontSize 17's %d", s, got, want)
		}
		if got, want := MeasureUITextWidthBold(s), MeasureRichText(s, bold); got != want {
			t.Errorf("MeasureUITextWidthBold(%q) = %d, want bold FontSize 20's %d", s, got, want)
		}
		if offs, want := UITextCaretOffsets(s), RichTextCaretOffsets(s, body); !slices.Equal(offs, want) {
			t.Errorf("UITextCaretOffsets(%q) = %v, want FontSize 20's %v", s, offs, want)
		}
		if fit, want := FitUITextWithEllipsis(s, 40), FitRichTextWithEllipsis(s, 40, body); fit != want {
			t.Errorf("FitUITextWithEllipsis(%q, 40) = %q, want FontSize 20's %q", s, fit, want)
		}
		if a, b := paintPix(func(d canvas.Surface) { DrawUIText(d, s, 4, 30, color.Black) }),
			paintPix(func(d canvas.Surface) { DrawRichStyledText(d, s, 4, 30, color.Black, body) }); !bytes.Equal(a, b) {
			t.Errorf("DrawUIText(%q) differs from FontSize 20's DrawRichStyledText", s)
		}
		if a, b := paintPix(func(d canvas.Surface) { DrawUITextSmall(d, s, 4, 30, color.Black) }),
			paintPix(func(d canvas.Surface) { DrawRichStyledText(d, s, 4, 30, color.Black, small) }); !bytes.Equal(a, b) {
			t.Errorf("DrawUITextSmall(%q) differs from FontSize 17's DrawRichStyledText", s)
		}
		if a, b := paintPix(func(d canvas.Surface) { DrawUITextBold(d, s, 4, 30, color.Black) }),
			paintPix(func(d canvas.Surface) { DrawRichStyledText(d, s, 4, 30, color.Black, bold) }); !bytes.Equal(a, b) {
			t.Errorf("DrawUITextBold(%q) differs from bold FontSize 20's DrawRichStyledText", s)
		}
		struck := body
		struck.Strikethrough = true
		if a, b := paintPix(func(d canvas.Surface) { DrawUITextStruck(d, s, 4, 30, color.Black) }),
			paintPix(func(d canvas.Surface) { DrawRichStyledText(d, s, 4, 30, color.Black, struck) }); !bytes.Equal(a, b) {
			t.Errorf("DrawUITextStruck(%q) differs from struck FontSize 20's DrawRichStyledText", s)
		}
	}
	// A run with no FontSize reads as the bound body size.
	if got, want := EnsureAttrDefaults(TextAttr{Proportional: true}).FontSize, 20; got != want {
		t.Errorf("EnsureAttrDefaults FontSize = %d, want the bound body size %d", got, want)
	}

	SetUITextSizes(0, 0)
	if UITextHeight != 16 || UITextBaseline != 12 || UITextHeightSmall != 15 || UITextBaselineSmall != 11 {
		t.Errorf("unbound metrics = %d/%d/%d/%d, want 16/12/15/11",
			UITextHeight, UITextBaseline, UITextHeightSmall, UITextBaselineSmall)
	}
	if UIEm() != BaseEm() {
		t.Errorf("unbound UIEm() = %v, want BaseEm() %v", UIEm(), BaseEm())
	}
	if got := EnsureAttrDefaults(TextAttr{}).FontSize; got != basicTextHeightLogical {
		t.Errorf("unbound EnsureAttrDefaults FontSize = %d, want %d", got, basicTextHeightLogical)
	}
	for i, s := range bindStrings {
		if got := MeasureUITextWidth(s); got != refWidths[i] {
			t.Errorf("unbound MeasureUITextWidth(%q) = %d, want %d", s, got, refWidths[i])
		}
		if got := MeasureUITextWidthSmall(s); got != refSmall[i] {
			t.Errorf("unbound MeasureUITextWidthSmall(%q) = %d, want %d", s, got, refSmall[i])
		}
		if got := paintPix(func(d canvas.Surface) { DrawUIText(d, s, 4, 30, color.Black) }); !bytes.Equal(got, refPix[i]) {
			t.Errorf("unbound DrawUIText(%q) differs from the reference paint", s)
		}
	}
}

// TestBindingLeavesFontSizeUnitsAlone: the binding moves only the default UI
// face; the FontSize reference, the mono face and the scaled-text API stay put.
func TestBindingLeavesFontSizeUnitsAlone(t *testing.T) {
	t.Cleanup(func() { SetUITextSizes(0, 0) })
	type snap struct {
		em16, baseEm               float64
		basicH, basicB, ref        int
		lineAt15, baseAt15, scaled int
	}
	take := func() snap {
		return snap{
			em16:     emForHeight(16),
			baseEm:   BaseEm(),
			basicH:   BasicTextHeight,
			basicB:   BasicTextBaseline,
			ref:      basicTextHeightLogical,
			lineAt15: UILineHeightAtScale(1.5),
			baseAt15: UIBaselineAtScale(1.5),
			scaled:   MeasureUITextScaled("Description text here", 0.75, FamilySans, WeightRegular, false),
		}
	}
	SetUITextSizes(0, 0)
	want := take()
	for _, sz := range [][2]int{{16, 15}, {20, 17}, {0, 0}} {
		SetUITextSizes(sz[0], sz[1])
		if got := take(); got != want {
			t.Errorf("SetUITextSizes(%d, %d): FontSize units moved: %+v, want %+v", sz[0], sz[1], got, want)
		}
	}
	// Scale 1 of the scaled API stays the reference em, not the bound Body.
	SetUITextSizes(20, 17)
	if got, want := UILineHeightAtScale(1), faceTextHeight(gotextFace(FamilySans, BaseEm(), WeightRegular, false)); got != want {
		t.Errorf("bound UILineHeightAtScale(1) = %d, want the reference em's %d", got, want)
	}
}

// TestBindingSurvivesUIScale: SetUIScale re-derives the bound ems, so the
// default face keeps reading the bound FontSize at the new scale.
func TestBindingSurvivesUIScale(t *testing.T) {
	t.Cleanup(func() {
		SetUIScale(1)
		SetUITextSizes(0, 0)
	})
	SetUITextSizes(20, 17)
	SetUIScale(2)
	if h, a := RichTextMetrics(TextAttr{FontSize: 20, Proportional: true}); UITextHeight != h || UITextBaseline != a {
		t.Errorf("scale 2: UITextHeight/Baseline = %d/%d, want FontSize 20's %d/%d", UITextHeight, UITextBaseline, h, a)
	}
	if h, _ := RichTextMetrics(TextAttr{FontSize: 17, Proportional: true}); UITextHeightSmall != h {
		t.Errorf("scale 2: UITextHeightSmall = %d, want FontSize 17's %d", UITextHeightSmall, h)
	}
	if got, want := UIEm(), emForHeight(20); math.Abs(got-want) > 1e-9 {
		t.Errorf("scale 2: UIEm() = %v, want %v", got, want)
	}
	SetUIScale(1)
	if h, _ := RichTextMetrics(TextAttr{FontSize: 20, Proportional: true}); UITextHeight != h {
		t.Errorf("back at scale 1: UITextHeight = %d, want FontSize 20's %d", UITextHeight, h)
	}
}
