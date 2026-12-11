package render

import (
	"image/color"
	"testing"
)

// TestDrawRichStyledText_WidthMatchesMeasure guards the paint-vs-measure
// invariant: the advance DrawRichStyledText paints a run at must equal the
// advance the editor measures it at (MeasureUITextScaled), or inline runs
// (e.g. a code chip mid-paragraph) drift from the surrounding text. The
// regression this catches: at the editor's fractional document scale
// (15/12) the FontSize→em path rounds and diverges; EmPx carries the exact
// em so the two agree. A nil layer yields the computed advance without
// drawing (no background, so no DrawRect).
func TestDrawRichStyledText_WidthMatchesMeasure(t *testing.T) {
	const s = "**invariant:**"
	scale := 15.0 / 12.0
	em := BaseEm() * scale

	for _, fam := range []Family{FamilySans, FamilyMono, FamilySerif} {
		paintW := DrawRichStyledText(nil, s, 0, 0, color.Black,
			TextAttr{EmPx: em, Proportional: true, Family: fam})
		measW := MeasureUITextScaled(s, scale, fam, WeightRegular, false)
		if paintW != measW {
			t.Errorf("fam=%d: paint width %d != measure width %d (em %.3f)", fam, paintW, measW, em)
		}
	}
}

// TestMeasureRichText_MatchesDrawWidth: the measurement a Label uses for a
// styled attr must equal the advance DrawRichStyledText paints — otherwise
// the label clips its last glyph. Covers the variant-label case (mono,
// FontSize set, the token-panel regression) and proportional.
func TestMeasureRichText_MatchesDrawWidth(t *testing.T) {
	cases := []TextAttr{
		{FontSize: 12}, // variant label (mono path)
		{FontSize: 18}, // larger variant
		{Proportional: true, Family: FamilySans, FontSize: 13},  // proportional body
		{Proportional: true, Family: FamilySerif, FontSize: 22}, // serif heading
		{Proportional: true, Family: FamilySans, Bold: true},    // bold sans
	}
	for _, s := range []string{"OnSurfaceVariant", "SurfaceHighest", "DropIndicator", "Primary"} {
		for _, a := range cases {
			measured := MeasureRichText(s, a)
			drawn := DrawRichStyledText(nil, s, 0, 0, color.Black, a)
			if measured != drawn {
				t.Errorf("attr=%+v s=%q: MeasureRichText=%d != draw width=%d", a, s, measured, drawn)
			}
		}
	}
}
