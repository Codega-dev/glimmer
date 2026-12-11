package render

import "testing"

// TestRichTextCaretOffsets_MatchMeasureAndDiffersFromUI locks the two
// guarantees the editable-label caret relies on: (1) the last rune-boundary
// offset equals MeasureRichText, so the caret/selection geometry agrees with
// the drawn advance by construction; (2) for a face that differs from the
// default UI face, the offsets differ from UITextCaretOffsets — i.e. routing a
// variant label's caret through the UI offsets really would drift.
func TestRichTextCaretOffsets_MatchMeasureAndDiffersFromUI(t *testing.T) {
	attr := EnsureAttrDefaults(TextAttr{Proportional: true, Family: FamilySans, FontSize: 26})
	s := "caret alignment"

	offs := RichTextCaretOffsets(s, attr)
	if got, want := offs[len(offs)-1], MeasureRichText(s, attr); got != want {
		t.Errorf("last caret offset = %d, want MeasureRichText %d", got, want)
	}

	ui := UITextCaretOffsets(s)
	if offs[len(offs)-1] == ui[len(ui)-1] {
		t.Fatal("setup: variant face must differ from the UI face")
	}

	// Column-at maps a click in the variant face: a click at the styled end
	// resolves to the last column, where the UI-face mapping would land short.
	last := len([]rune(s))
	if got := RichTextColumnAt(s, offs[len(offs)-1], attr); got != last {
		t.Errorf("RichTextColumnAt at styled end = %d, want last column %d", got, last)
	}
}
