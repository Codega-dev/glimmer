package editors

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const rowBoundsWidth = 380

// longDoc is a document far taller than any variant's row cap.
func longDoc() string {
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "Paragraph number %d of a long document.\n\n", i)
	}
	return b.String()
}

// chromeH is the vertical padding Measure adds around the document.
func chromeH(e *Editor) int {
	st := e.themedStyle()
	return st.Padding.Top + st.Padding.Bottom
}

func measureRowBounds(t *testing.T, e *Editor) render.Size {
	t.Helper()
	return e.Measure(render.Constraints{MaxW: rowBoundsWidth})
}

// TestRowBounds_FieldFloorsAtMinRows proves the "fixed minimum" half: a Field
// holding one short line still reserves its variant's MinRows, so a form's
// long-text field reads as a text area rather than a single-line input.
func TestRowBounds_FieldFloorsAtMinRows(t *testing.T) {
	e := NewEditorFromSource("e", "one short line", MarkdownFlavor{})
	defer e.Close()

	got := measureRowBounds(t, e).H
	want := 3*e.rowHeight() + chromeH(e)
	if got != want {
		t.Errorf("one-line Field natural height = %d, want %d (3 rows + chrome)", got, want)
	}
}

// TestRowBounds_FieldGrowsWithContent proves the "grow with content" half
// between the bounds: extra paragraphs make the field taller, and it stays
// under the cap.
func TestRowBounds_FieldGrowsWithContent(t *testing.T) {
	short := NewEditorFromSource("short", "one short line", MarkdownFlavor{})
	defer short.Close()
	grown := NewEditorFromSource("grown", "line one\n\nline two\n\nline three\n\nline four\n\nline five", MarkdownFlavor{})
	defer grown.Close()

	sh := measureRowBounds(t, short).H
	gh := measureRowBounds(t, grown).H
	if gh <= sh {
		t.Errorf("five-paragraph Field height %d should exceed one-line height %d", gh, sh)
	}
	if cap := 12*grown.rowHeight() + chromeH(grown); gh > cap {
		t.Errorf("five-paragraph Field height %d exceeds the 12-row cap %d", gh, cap)
	}
}

// TestRowBounds_FieldCapsAndScrollsInternally is the regression this policy
// exists for: before the cap, a Field's natural height WAS the whole document,
// so it grew without bound as the user typed and the internal viewport never
// engaged. Now growth stops at MaxRows and the editor scrolls.
func TestRowBounds_FieldCapsAndScrollsInternally(t *testing.T) {
	e := NewEditorFromSource("e", longDoc(), MarkdownFlavor{})
	defer e.Close()

	natural := measureRowBounds(t, e)
	want := 12*e.rowHeight() + chromeH(e)
	if natural.H != want {
		t.Errorf("long-document Field natural height = %d, want %d (12-row cap + chrome)", natural.H, want)
	}

	// Laid out at the height it asked for, the overflow becomes scrollable
	// rather than lost: a thumb exists and the caret can be scrolled to.
	e.Layout(render.Rect{X: 0, Y: 0, W: rowBoundsWidth, H: natural.H})
	if e.contentHeight() <= e.viewportHeight() {
		t.Fatalf("content height %d should exceed viewport %d", e.contentHeight(), e.viewportHeight())
	}
	if e.maxScrollOffset() <= 0 {
		t.Errorf("maxScrollOffset = %d, want > 0 (internal scrolling engaged)", e.maxScrollOffset())
	}
}

// TestRowBounds_PageGrowsWithDocument proves the variant split: a Page is the
// document surface, so it keeps growing past the Field cap and leaves the
// scrolling to whatever hosts it.
func TestRowBounds_PageGrowsWithDocument(t *testing.T) {
	e := NewEditorFromSource("e", longDoc(), MarkdownFlavor{})
	defer e.Close()
	e.SetVariant(theme.EditorPage)

	got := measureRowBounds(t, e).H
	if cap := 12*e.rowHeight() + chromeH(e); got <= cap {
		t.Errorf("Page natural height = %d, want > the Field cap %d (unbounded growth)", got, cap)
	}
}

// TestRowBounds_ExplicitOverridesVariant proves a set MinRows/MaxRows wins
// over the variant default, in both directions.
func TestRowBounds_ExplicitOverridesVariant(t *testing.T) {
	capped := NewEditorFromSource("capped", longDoc(), MarkdownFlavor{})
	defer capped.Close()
	capped.MaxRows = 4
	if got, want := measureRowBounds(t, capped).H, 4*capped.rowHeight()+chromeH(capped); got != want {
		t.Errorf("MaxRows=4 height = %d, want %d", got, want)
	}

	floored := NewEditorFromSource("floored", "one short line", MarkdownFlavor{})
	defer floored.Close()
	floored.MinRows = 8
	if got, want := measureRowBounds(t, floored).H, 8*floored.rowHeight()+chromeH(floored); got != want {
		t.Errorf("MinRows=8 height = %d, want %d", got, want)
	}

	// A Page opts into a cap the same way, which is how a host embeds a
	// document surface in a fixed slot without pinning a pixel height. It has
	// to drop the variant's stretch weight too: stretch means "fill the
	// parent" and outranks a content cap.
	page := NewEditorFromSource("page", longDoc(), MarkdownFlavor{})
	defer page.Close()
	page.SetVariant(theme.EditorPage)
	page.SetStretch(1, 0)
	page.MaxRows = 6
	if got, want := measureRowBounds(t, page).H, 6*page.rowHeight()+chromeH(page); got != want {
		t.Errorf("Page MaxRows=6 height = %d, want %d", got, want)
	}
}

// TestRowBounds_MinIsIntrinsicHint proves the floor survives a parent that
// sizes the editor from its own arithmetic: layouts consult Hints, not
// Measure's return value, so the row floor has to land in Hints.Min.
func TestRowBounds_MinIsIntrinsicHint(t *testing.T) {
	e := NewEditorFromSource("e", "one short line", MarkdownFlavor{})
	defer e.Close()

	measureRowBounds(t, e)
	want := 3*e.rowHeight() + chromeH(e)
	if e.Hints.Min.H != want {
		t.Errorf("Hints.Min.H = %d, want %d (MinRows floor owned as the intrinsic min)", e.Hints.Min.H, want)
	}

	// A crushing constraint can't take it below that floor.
	if got := e.Measure(render.Constraints{MaxW: rowBoundsWidth, MaxH: 10}).H; got != want {
		t.Errorf("height under a 10px constraint = %d, want %d", got, want)
	}
}

// TestRowBounds_FixedHeightSkipsTheHint proves an editor pinned to an explicit
// height keeps it: the caller has already said what the height is, so Measure
// must not raise a minimum underneath them.
func TestRowBounds_FixedHeightSkipsTheHint(t *testing.T) {
	e := NewEditorFromSource("e", "one short line", MarkdownFlavor{})
	defer e.Close()
	e.SetFixedSize(0, 24)

	if got := measureRowBounds(t, e).H; got != 24 {
		t.Errorf("fixed-height editor measured %d, want 24", got)
	}
	if e.Hints.Min.H != 24 {
		t.Errorf("Hints.Min.H = %d, want 24 (untouched by the row floor)", e.Hints.Min.H)
	}
}

// TestRowBounds_InvertedBoundsClamp proves a MaxRows below MinRows can't
// invert the range — the cap is raised to the floor rather than producing a
// height below the widget's own minimum.
func TestRowBounds_InvertedBoundsClamp(t *testing.T) {
	e := NewEditorFromSource("e", longDoc(), MarkdownFlavor{})
	defer e.Close()
	e.MinRows = 6
	e.MaxRows = 2

	if got, want := measureRowBounds(t, e).H, 6*e.rowHeight()+chromeH(e); got != want {
		t.Errorf("inverted bounds height = %d, want %d (Max raised to Min)", got, want)
	}
}

// TestRowBounds_CeilingIsPublishedAsAHint proves the max is as real as the min:
// both ends of the row policy land in Hints, which is what the layout pass
// reads. A ceiling that lived only in Measure's return value bounded nothing.
func TestRowBounds_CeilingIsPublishedAsAHint(t *testing.T) {
	e := NewEditorFromSource("e", longDoc(), MarkdownFlavor{})
	defer e.Close()

	measureRowBounds(t, e)
	wantMin := 3*e.rowHeight() + chromeH(e)
	wantMax := 12*e.rowHeight() + chromeH(e)
	if e.Hints.Min.H != wantMin {
		t.Errorf("Hints.Min.H = %d, want %d", e.Hints.Min.H, wantMin)
	}
	if e.Hints.Max.H != wantMax {
		t.Errorf("Hints.Max.H = %d, want %d", e.Hints.Max.H, wantMax)
	}
}

// TestRowBounds_VariantStretchDefaults pins the split the row policy leans on:
// a Field sizes to its content (no vertical stretch, so its cap binds), a Page
// fills its pane. SetVariant switches both halves together.
func TestRowBounds_VariantStretchDefaults(t *testing.T) {
	e := NewEditorFromSource("e", "hello", MarkdownFlavor{})
	defer e.Close()

	if got := e.Hints.StretchV; got != 0 {
		t.Errorf("new Field StretchV = %d, want 0 (a form control must not eat the form's slack)", got)
	}
	if got := e.Hints.StretchH; got != 1 {
		t.Errorf("new Field StretchH = %d, want 1 (an editor wraps to the width it is given)", got)
	}

	e.SetVariant(theme.EditorPage)
	if got := e.Hints.StretchV; got != 1 {
		t.Errorf("Page StretchV = %d, want 1 (the page fills its pane)", got)
	}

	e.SetVariant(theme.EditorField)
	if got := e.Hints.StretchV; got != 0 {
		t.Errorf("StretchV = %d after switching back to Field, want 0", got)
	}
}

// TestRowBounds_PinnedHeightStopsPublishing proves the two units never both
// write: once a caller pins pixels, repeated Measure passes leave the hints
// exactly where the caller put them.
func TestRowBounds_PinnedHeightStopsPublishing(t *testing.T) {
	e := NewEditorFromSource("e", longDoc(), MarkdownFlavor{})
	defer e.Close()
	e.MaxRows = 20
	e.SetFixedSize(0, 900)

	for i := 0; i < 3; i++ {
		measureRowBounds(t, e)
	}
	if e.Hints.Min.H != 900 || e.Hints.Max.H != 900 {
		t.Errorf("pinned hints drifted to min %d / max %d, want 900/900", e.Hints.Min.H, e.Hints.Max.H)
	}

	// Clearing the pin hands the height back to the rows.
	e.SetMinSize(0, 0)
	e.SetMaxSize(0, 0)
	measureRowBounds(t, e)
	if want := 20*e.rowHeight() + chromeH(e); e.Hints.Max.H != want {
		t.Errorf("Hints.Max.H = %d after clearing the pin, want the row cap %d", e.Hints.Max.H, want)
	}
}
