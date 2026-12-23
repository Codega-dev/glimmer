package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// One visible character each: a family emoji (a ZWJ sequence, 7 code points),
// a flag (two regional indicators, 2 code points) and a combining accent
// (base + U+0301, 2 code points).
const (
	familyEmoji = "👨\u200d👩\u200d👧\u200d👦"
	flagEmoji   = "🇺🇸"
	accentEmoji = "e\u0301"

	// graphemeLine holds all three between plain markers: a F b G c A d.
	graphemeLine = "a" + familyEmoji + "b" + flagEmoji + "c" + accentEmoji + "d"
)

// graphemeFlavors are the flavors the base package can build: markdown and
// plain text. The Go flavor lives in the golang leaf and is covered there.
func graphemeFlavors() []struct {
	name   string
	flavor Flavor
} {
	return []struct {
		name   string
		flavor Flavor
	}{
		{"markdown", MarkdownFlavor{}},
		{"plain", PlainTextFlavor{}},
	}
}

func newGraphemeEditor(t *testing.T, flavor Flavor, src string) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, flavor)
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	return e
}

func graphemePress(e *Editor, key core.Key, mods core.Modifiers) {
	e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
}

func graphemeSetCaret(e *Editor, p Position) {
	e.Selection = Range{Anchor: p, Focus: p}
}

// TestGraphemeArrowsStepOverClusters: Right/Left move the caret by whole
// visible characters, so from either side of a family emoji, a flag or a
// combining accent the caret never lands inside one.
func TestGraphemeArrowsStepOverClusters(t *testing.T) {
	for _, f := range graphemeFlavors() {
		t.Run(f.name, func(t *testing.T) {
			e := newGraphemeEditor(t, f.flavor, graphemeLine)
			leaf := LeavesInOrder(e.Doc)[0]
			runes := []rune(leaf.Text())
			for i, r := range runes {
				if r != 'a' && r != 'b' && r != 'c' {
					continue // the marker before each cluster
				}
				graphemeSetCaret(e, Position{NodeID: leaf.NodeID(), Offset: i + 1})
				graphemePress(e, core.KeyArrowRight, 0)
				if got, want := e.Selection.Focus.Offset, render.NextGrapheme(runes, i+1); got != want {
					t.Errorf("Right from %d: offset %d, want %d (one cluster)", i+1, got, want)
				}
				graphemePress(e, core.KeyArrowLeft, 0)
				if got := e.Selection.Focus.Offset; got != i+1 {
					t.Errorf("Left back: offset %d, want %d", got, i+1)
				}
			}
		})
	}
}

// TestGraphemeShiftArrowsExtendByCluster: the Shift forms step the Focus end by
// whole clusters and leave the Anchor where it was.
func TestGraphemeShiftArrowsExtendByCluster(t *testing.T) {
	for _, f := range graphemeFlavors() {
		t.Run(f.name, func(t *testing.T) {
			e := newGraphemeEditor(t, f.flavor, graphemeLine)
			leaf := LeavesInOrder(e.Doc)[0]
			runes := []rune(leaf.Text())
			start := Position{NodeID: leaf.NodeID(), Offset: 1}
			graphemeSetCaret(e, start)
			graphemePress(e, core.KeyArrowRight, core.ModShift)
			if got, want := e.Selection.Focus.Offset, render.NextGrapheme(runes, 1); got != want {
				t.Errorf("Shift+Right: focus offset %d, want %d", got, want)
			}
			if e.Selection.Anchor != start {
				t.Errorf("Shift+Right moved the anchor to %+v", e.Selection.Anchor)
			}
			graphemePress(e, core.KeyArrowLeft, core.ModShift)
			if e.Selection.Focus != start {
				t.Errorf("Shift+Left back: focus %+v, want %+v", e.Selection.Focus, start)
			}
			if e.Selection.Anchor != start {
				t.Errorf("Shift+Left moved the anchor to %+v", e.Selection.Anchor)
			}
		})
	}
}

// TestGraphemeBackspaceDeleteRemoveWholeClusters: Backspace after a cluster and
// Delete before it each remove all of it, and one undo puts it back.
func TestGraphemeBackspaceDeleteRemoveWholeClusters(t *testing.T) {
	familyEnd := 1 + len([]rune(familyEmoji))
	flagStart := familyEnd + 1
	flagEnd := flagStart + len([]rune(flagEmoji))
	accentStart := flagEnd + 1
	accentEnd := accentStart + len([]rune(accentEmoji))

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
	for _, f := range graphemeFlavors() {
		for _, tc := range cases {
			t.Run(f.name+"/"+tc.name, func(t *testing.T) {
				e := newGraphemeEditor(t, f.flavor, graphemeLine)
				before := e.Source()
				leaf := LeavesInOrder(e.Doc)[0]
				graphemeSetCaret(e, Position{NodeID: leaf.NodeID(), Offset: tc.at})
				graphemePress(e, tc.key, 0)
				want := cutCluster(before, tc.at, tc.key == core.KeyBackspace)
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
}

// cutCluster removes one visible character at rune offset at, backward
// (Backspace) or forward (Delete), with the same grapheme step the editor uses.
func cutCluster(src string, at int, backward bool) string {
	runes := []rune(src)
	from, to := at, at
	if backward {
		from = render.PrevGrapheme(runes, at)
	} else {
		to = render.NextGrapheme(runes, at)
	}
	return string(runes[:from]) + string(runes[to:])
}

// TestGraphemeBackspaceAtRunBoundary: the branch that deletes the last
// character of the neighbouring run removes that run's last visible character
// whole, not one code point of it. Two runs make the boundary: the text, then
// "y".
func TestGraphemeBackspaceAtRunBoundary(t *testing.T) {
	for _, cluster := range []struct{ name, text string }{
		{"family", familyEmoji},
		{"flag", flagEmoji},
		{"accent", accentEmoji},
	} {
		t.Run(cluster.name, func(t *testing.T) {
			e := NewEditor("e", PlainTextFlavor{})
			defer e.Close()
			doc := NewDocNode()
			para := NewParagraphNode()
			para.AppendChild(NewTextRunNode("x" + cluster.text))
			para.AppendChild(NewTextRunNode("y"))
			doc.AppendChild(para)
			e.Doc = doc
			if l, ok := e.OpLog.(*LocalOpLog); ok {
				l.SetDoc(doc)
			}
			before := e.Source()
			leaves := LeavesInOrder(e.Doc)
			if len(leaves) != 2 {
				t.Fatalf("setup: %d leaves, want 2 runs", len(leaves))
			}
			graphemeSetCaret(e, Position{NodeID: leaves[1].NodeID(), Offset: 0})
			graphemePress(e, core.KeyBackspace, 0)
			if got := e.Source(); got != "xy" {
				t.Errorf("Backspace at run boundary: source %q, want %q", got, "xy")
			}
			e.Undo()
			if got := e.Source(); got != before {
				t.Errorf("after undo: %q, want %q", got, before)
			}
		})
	}
}

// TestGraphemeDeleteAtRunBoundary is the forward twin: Delete at the end of a
// run removes the first visible character of the next run whole.
func TestGraphemeDeleteAtRunBoundary(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	doc := NewDocNode()
	para := NewParagraphNode()
	para.AppendChild(NewTextRunNode("x"))
	para.AppendChild(NewTextRunNode(familyEmoji + "y"))
	doc.AppendChild(para)
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	before := e.Source()
	leaves := LeavesInOrder(e.Doc)
	graphemeSetCaret(e, Position{NodeID: leaves[0].NodeID(), Offset: 1})
	graphemePress(e, core.KeyDelete, 0)
	if got := e.Source(); got != "xy" {
		t.Errorf("Delete at run boundary: source %q, want %q", got, "xy")
	}
	e.Undo()
	if got := e.Source(); got != before {
		t.Errorf("after undo: %q, want %q", got, before)
	}
}

// TestGraphemeClickLandsOnBoundary: a click anywhere across a cluster lands on
// one of its boundaries, never inside it.
func TestGraphemeClickLandsOnBoundary(t *testing.T) {
	for _, f := range graphemeFlavors() {
		t.Run(f.name, func(t *testing.T) {
			e := newGraphemeEditor(t, f.flavor, graphemeLine)
			leaf := LeavesInOrder(e.Doc)[0]
			lo := e.layoutCache[leaf.NodeID()]
			runes := []rune(leaf.Text())
			adv := render.MainGlyphAdvanceAtScale(e.blockRenderScale(BlockOf(e.Doc, leaf.NodeID())))
			if adv < 1 {
				adv = 1
			}
			checked := 0
			for px := 0; px <= (len(runes)+1)*adv; px++ {
				got := e.caretFromPoint(render.Point{X: lo.Origin.X + px, Y: lo.Origin.Y + 1})
				if got.NodeID != leaf.NodeID() {
					t.Fatalf("click at x+%d hit %s, want %s", px, got.NodeID, leaf.NodeID())
				}
				if snap := render.SnapGrapheme(runes, got.Offset); snap != got.Offset {
					t.Fatalf("click at x+%d left the caret inside a cluster: offset %d (%q), boundary %d",
						px, got.Offset, leaf.Text(), snap)
				}
				checked++
			}
			if checked == 0 {
				t.Fatal("no click positions checked")
			}
		})
	}
}

// TestGraphemeDragLandsOnBoundary: a drag's Focus is corrected like a click.
func TestGraphemeDragLandsOnBoundary(t *testing.T) {
	e := newGraphemeEditor(t, PlainTextFlavor{}, "a"+familyEmoji+"b")
	leaf := LeavesInOrder(e.Doc)[0]
	lo := e.layoutCache[leaf.NodeID()]
	y := e.Bounds().Y + lo.Origin.Y + render.BasicTextHeight/2
	e.OnMouseDown(&core.MouseEvent{
		Pos:    render.Point{X: e.Bounds().X + lo.Origin.X, Y: y},
		Button: core.MouseButtonLeft,
	})
	if !e.selectDragging {
		t.Fatal("setup: MouseDown should arm dragging")
	}
	mask := core.MouseButtonMask(0)
	mask |= 1 << core.MouseButtonLeft
	runes := []rune(leaf.Text())
	for cells := 1; cells <= len(runes); cells++ {
		e.OnMouseMove(&core.MouseMoveEvent{
			Pos:     render.Point{X: e.Bounds().X + lo.Origin.X + cells*render.BasicGlyphAdvance, Y: y},
			Buttons: mask,
		})
		got := e.Selection.Focus.Offset
		if snap := render.SnapGrapheme(runes, got); snap != got {
			t.Fatalf("drag %d cells: focus offset %d (%q) is inside a cluster, boundary %d",
				cells, got, leaf.Text(), snap)
		}
	}
}
