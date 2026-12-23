package golang

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/render"
)

// The visible-character fixtures: a family emoji (a ZWJ sequence, 7 code
// points), a flag (2 code points) and a combining accent (2 code points).
const (
	goFamilyEmoji = "👨\u200d👩\u200d👧\u200d👦"
	goFlagEmoji   = "🇺🇸"
	goAccentEmoji = "e\u0301"

	// goGraphemeLine holds all three between plain markers: a F b G c A d.
	goGraphemeLine = "a" + goFamilyEmoji + "b" + goFlagEmoji + "c" + goAccentEmoji + "d"
)

func newGoGraphemeEditor(t *testing.T, src string) *editors.Editor {
	t.Helper()
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	return e
}

func goGraphemePress(e *editors.Editor, key core.Key, mods core.Modifiers) {
	e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
}

func goGraphemeSetCaret(e *editors.Editor, p editors.Position) {
	e.Selection = editors.Range{Anchor: p, Focus: p}
}

// TestGoFlavor_ArrowsStepOverClusters: Left/Right and their Shift forms move by
// whole visible characters in the Go flavor too.
func TestGoFlavor_ArrowsStepOverClusters(t *testing.T) {
	e := newGoGraphemeEditor(t, goGraphemeLine)
	leaf := editors.LeavesInOrder(e.Doc)[0]
	runes := []rune(leaf.Text())
	for i, r := range runes {
		if r != 'a' && r != 'b' && r != 'c' {
			continue
		}
		goGraphemeSetCaret(e, editors.Position{NodeID: leaf.NodeID(), Offset: i + 1})
		goGraphemePress(e, core.KeyArrowRight, 0)
		if got, want := e.Selection.Focus.Offset, render.NextGrapheme(runes, i+1); got != want {
			t.Errorf("Right from %d: offset %d, want %d", i+1, got, want)
		}
		goGraphemePress(e, core.KeyArrowLeft, 0)
		if got := e.Selection.Focus.Offset; got != i+1 {
			t.Errorf("Left back: offset %d, want %d", got, i+1)
		}

		start := editors.Position{NodeID: leaf.NodeID(), Offset: i + 1}
		goGraphemeSetCaret(e, start)
		goGraphemePress(e, core.KeyArrowRight, core.ModShift)
		if got, want := e.Selection.Focus.Offset, render.NextGrapheme(runes, i+1); got != want {
			t.Errorf("Shift+Right from %d: offset %d, want %d", i+1, got, want)
		}
		if e.Selection.Anchor != start {
			t.Errorf("Shift+Right moved the anchor to %+v", e.Selection.Anchor)
		}
	}
}

// TestGoFlavor_AltLJStepOverClusters: the Go flavor's Alt+L / Alt+J homerow
// arrows are the same caret steps.
func TestGoFlavor_AltLJStepOverClusters(t *testing.T) {
	e := newGoGraphemeEditor(t, goGraphemeLine)
	leaf := editors.LeavesInOrder(e.Doc)[0]
	runes := []rune(leaf.Text())
	goGraphemeSetCaret(e, editors.Position{NodeID: leaf.NodeID(), Offset: 1})
	goGraphemePress(e, core.KeyL, core.ModAlt)
	if got, want := e.Selection.Focus.Offset, render.NextGrapheme(runes, 1); got != want {
		t.Errorf("Alt+L: offset %d, want %d", got, want)
	}
	goGraphemePress(e, core.KeyJ, core.ModAlt)
	if got := e.Selection.Focus.Offset; got != 1 {
		t.Errorf("Alt+J back: offset %d, want 1", got)
	}
}

// TestGoFlavor_BackspaceDeleteRemoveWholeClusters: Backspace after a cluster
// and Delete before it remove all of it, and undo restores it.
func TestGoFlavor_BackspaceDeleteRemoveWholeClusters(t *testing.T) {
	familyEnd := 1 + len([]rune(goFamilyEmoji))
	flagStart := familyEnd + 1
	flagEnd := flagStart + len([]rune(goFlagEmoji))
	accentStart := flagEnd + 1
	accentEnd := accentStart + len([]rune(goAccentEmoji))

	cases := []struct {
		name string
		at   int
		key  core.Key
	}{
		{"Backspace family", familyEnd, core.KeyBackspace},
		{"Backspace flag", flagEnd, core.KeyBackspace},
		{"Backspace accent", accentEnd, core.KeyBackspace},
		{"Delete family", 1, core.KeyDelete},
		{"Delete flag", flagStart, core.KeyDelete},
		{"Delete accent", accentStart, core.KeyDelete},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newGoGraphemeEditor(t, goGraphemeLine)
			before := e.Source()
			leaf := editors.LeavesInOrder(e.Doc)[0]
			goGraphemeSetCaret(e, editors.Position{NodeID: leaf.NodeID(), Offset: tc.at})
			goGraphemePress(e, tc.key, 0)
			runes := []rune(before)
			from, to := tc.at, tc.at
			if tc.key == core.KeyBackspace {
				from = render.PrevGrapheme(runes, tc.at)
			} else {
				to = render.NextGrapheme(runes, tc.at)
			}
			want := string(runes[:from]) + string(runes[to:])
			if got := e.Source(); got != want {
				t.Errorf("%v: source %q, want %q", tc.key, got, want)
			}
			e.Undo()
			if got := e.Source(); got != before {
				t.Errorf("%v then undo: %q, want %q", tc.key, got, before)
			}
		})
	}
}

// TestGoFlavor_ClickLandsOnClusterBoundary: a click across a Go line never
// parks the caret inside a visible character. PointForPosition and CaretAtPoint
// are the painted-caret round trip a click goes through.
func TestGoFlavor_ClickLandsOnClusterBoundary(t *testing.T) {
	e := newGoGraphemeEditor(t, goGraphemeLine)
	leaf := editors.LeavesInOrder(e.Doc)[0]
	runes := []rune(leaf.Text())
	for off := 0; off <= len(runes); off++ {
		pt := e.PointForPosition(editors.Position{NodeID: leaf.NodeID(), Offset: off})
		if !e.CaretAtPoint(pt) {
			t.Fatalf("click at the caret painted for offset %d resolved nothing", off)
		}
		got := e.Selection.Focus
		if got.NodeID != leaf.NodeID() {
			t.Fatalf("click at offset %d hit %s, want %s", off, got.NodeID, leaf.NodeID())
		}
		if snap := render.SnapGrapheme(runes, got.Offset); snap != got.Offset {
			t.Errorf("click at offset %d left the caret inside a cluster: offset %d (%q), boundary %d",
				off, got.Offset, leaf.Text(), snap)
		}
	}
}
