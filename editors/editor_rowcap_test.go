package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func longEditor(id string) *Editor {
	body := strings.Repeat("a line of prose in the description field\n", 200)
	return NewEditorFromSource(id, body, PlainTextFlavor{})
}

// inTallColumn lays ed out inside a vertical column with far more height than
// the editor asks for — the shape a details form takes when a sibling (a
// content-sized Tree) has already stretched the page.
func inTallColumn(ed *Editor, h int) {
	host := inputs.NewContainer("host")
	host.SetLayout(layout.NewVerticalLayout(0))
	host.AddChild(ed)
	host.Layout(render.Rect{X: 0, Y: 0, W: 700, H: h})
}

// An author-set MaxRows must survive layout, not just Measure. NewEditor gives
// every editor StretchV=1, so a cap that bound the natural height alone was
// silently swallowed the moment the editor sat in a column with room to spare —
// a "max 20 rows" description field rendered ten times that tall.
func TestEditor_ExplicitMaxRowsCapsLaidOutHeight(t *testing.T) {
	ed := longEditor("description")
	ed.MinRows = 4
	ed.MaxRows = 20

	natural := ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	inTallColumn(ed, 3000)

	if got := ed.Bounds().H; got > natural.H {
		t.Errorf("laid-out height %d exceeds the MaxRows cap %d — the editor's own StretchV swallowed the cap", got, natural.H)
	}
}

// A full-pane editor is a Page, and a Page fills its pane: it carries the
// variant's StretchV=1, which suppresses the row cap (it has none anyway), so
// opening a file never leaves a short box in a tall empty tab.
func TestEditor_PageFillsItsPane(t *testing.T) {
	ed := longEditor("file-tab")
	ed.SetVariant(theme.EditorPage)
	ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	inTallColumn(ed, 3000)

	if got := ed.Bounds().H; got < 2000 {
		t.Errorf("a Page editor should fill its pane, got H = %d", got)
	}
}

// The Field variant is the other half of that split: it is a form control, so
// it stops at its row cap instead of eating the column's slack. This is what
// the variant's StretchV=0 buys — with the old blanket StretchV=1 the cap was
// decorative, and a description field grew to whatever height the form had.
func TestEditor_FieldStopsAtItsCapInATallColumn(t *testing.T) {
	ed := longEditor("description")
	natural := ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	inTallColumn(ed, 3000)

	if got := ed.Bounds().H; got != natural.H {
		t.Errorf("Field laid out at %d, want its capped natural height %d", got, natural.H)
	}
	if cap := 12*ed.rowHeight() + chromeH(ed); natural.H != cap {
		t.Errorf("Field natural height %d, want the 12-row default cap %d", natural.H, cap)
	}
}

// An author who wants a Field to fill says so with a stretch weight, and that
// wins over the cap: stretch is the "fill the parent" instruction, the row
// bounds only govern growth from CONTENT.
func TestEditor_AuthorStretchOverridesTheCap(t *testing.T) {
	ed := longEditor("stretchy")
	ed.SetStretch(1, 1)
	ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	if ed.Hints.Max.H != 0 {
		t.Errorf("Hints.Max.H = %d, want 0 (a stretching editor publishes no ceiling)", ed.Hints.Max.H)
	}
	inTallColumn(ed, 3000)
	if got := ed.Bounds().H; got < 2000 {
		t.Errorf("stretching Field should fill its column, got H = %d", got)
	}
}

// A caller that pins the height outright still wins over the row policy, and
// the editor must not mistake its OWN published cap for a caller's pin (which
// would freeze Hints.Min.H at whatever the first Measure produced).
func TestEditor_CallerPinnedHeightWins(t *testing.T) {
	ed := longEditor("pinned")
	ed.MaxRows = 20
	ed.SetFixedSize(0, 900)

	ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	if ed.Hints.Max.H != 900 {
		t.Errorf("SetFixedSize should win over the row cap, Hints.Max.H = %d", ed.Hints.Max.H)
	}
	inTallColumn(ed, 3000)
	if got := ed.Bounds().H; got != 900 {
		t.Errorf("pinned editor laid out at %d, want 900", got)
	}
}

// Measure runs on every layout pass; publishing the cap must be idempotent and
// must not ratchet the min hint upward across passes.
func TestEditor_RepeatedMeasureIsStable(t *testing.T) {
	ed := longEditor("stable")
	ed.MinRows = 4
	ed.MaxRows = 20

	ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	minH, maxH := ed.Hints.Min.H, ed.Hints.Max.H
	for i := 0; i < 5; i++ {
		ed.Measure(render.Constraints{MaxW: 700, MaxH: 4000})
	}
	if ed.Hints.Min.H != minH || ed.Hints.Max.H != maxH {
		t.Errorf("hints drifted across Measure passes: min %d→%d, max %d→%d",
			minH, ed.Hints.Min.H, maxH, ed.Hints.Max.H)
	}
}
