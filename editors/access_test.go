package editors

import (
	"context"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// readParent returns a container at AccessRead holding w, so the
// widget's effective access is read through an ancestor.
func readParent(t *testing.T, w core.Widget) *inputs.Container {
	t.Helper()
	p := inputs.NewContainer("read-parent")
	p.AddChild(w)
	p.SetAccess(core.AccessRead)
	return p
}

func driveKey(e *Editor, key core.Key, mods core.Modifiers) {
	e.OnKeyDown(&core.KeyEvent{Key: key, Modifiers: mods})
}

func TestAccessRead_EditorAcceptsNoEdits(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	parent := readParent(t, e)
	_ = parent

	e.OnTextInput('X')
	if got := e.Source(); got != "hello" {
		t.Fatalf("typed text landed under AccessRead: %q", got)
	}
	driveKey(e, core.KeyEnter, 0)
	if got := e.Source(); got != "hello" {
		t.Fatalf("Enter edited under AccessRead: %q", got)
	}
	driveKey(e, core.KeyDelete, 0)
	if got := e.Source(); got != "hello" {
		t.Fatalf("Delete edited under AccessRead: %q", got)
	}
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	defer clipboard.SetClipboardAPI(nil)
	_ = clipboard.SetClipboard("pasted")
	driveKey(e, core.KeyV, core.ModPrimary)
	if got := e.Source(); got != "hello" {
		t.Fatalf("paste edited under AccessRead: %q", got)
	}

	parent.SetAccess(core.AccessWrite)
	e.Selection = Range{Anchor: LastPosition(e.Doc), Focus: LastPosition(e.Doc)}
	e.OnTextInput('!')
	if got := e.Source(); got != "hello!" {
		t.Fatalf("editor does not edit again after AccessWrite: %q", got)
	}
}

// caretPixels paints the focused editor and counts pixels of the caret
// colour in the 1px-wide column at the caret's position and height.
func caretPixels(t *testing.T, e *Editor) int {
	t.Helper()
	prev := theme.Active()
	th := *prev
	marker := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	// paintCaret paints in the style's text colour (OnSurface), not
	// Editor.Caret, so the marker goes there; the caret sits past
	// the last glyph, where no text pixel shares the column.
	th.Tokens.OnSurface = marker
	theme.SetTheme(&th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	e.focused = true
	e.caretVisible = true
	// Caret at the end of the text: the column there holds no glyph,
	// so marker pixels in it are the caret alone.
	last := LastPosition(e.Doc)
	e.Selection = Range{Anchor: last, Focus: last}
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 100})
	e.Repaint()
	surf := canvas.NewCPUSurface(300, 100)
	e.Draw(surf)
	pt := e.pointForPosition(e.Selection.Focus)
	img := surf.Image()
	// The caret is a 1px column at pt.X, spanning the glyph band;
	// count marker pixels in that column from pt.Y down to the
	// first non-marker row past the band.
	n := 0
	for y := pt.Y; y < 100 && y < pt.Y+40; y++ {
		if pt.X >= 0 && pt.X < 300 && img.RGBAAt(pt.X, y) == marker {
			n++
		}
	}
	return n
}

func TestAccessRead_PaintShowsNoCaret(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	parent := readParent(t, e)
	_ = parent

	if n := caretPixels(t, e); n != 0 {
		t.Fatalf("read editor painted %d caret pixels, want 0", n)
	}
	parent.SetAccess(core.AccessWrite)
	if n := caretPixels(t, e); n == 0 {
		t.Fatal("write editor painted no caret pixels; the probe is not measuring the caret")
	}
}

func TestAccessRead_MetaPanelLocksEveryField(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\nhidden: true\n---\nBody")
	parent := inputs.NewContainer("read-parent")
	parent.AddChild(p)
	parent.SetAccess(core.AccessRead)
	p.Update()

	if !textOf(t, p, "title").ReadOnly {
		t.Error("text field not locked under AccessRead")
	}
	if switchOf(t, p, "hidden").Enabled {
		t.Error("switch not disabled under AccessRead")
	}
	if !p.ReadOnly() {
		t.Error("panel should report read-only under AccessRead")
	}
	before := ed.Source()
	textOf(t, p, "title").SetText("Changed")
	if ed.Source() != before {
		t.Errorf("panel wrote under AccessRead: %q", ed.Source())
	}

	parent.SetAccess(core.AccessWrite)
	p.Update()
	if textOf(t, p, "title").ReadOnly {
		t.Error("text field still locked after AccessWrite")
	}
	if !switchOf(t, p, "hidden").Enabled {
		t.Error("switch still disabled after AccessWrite")
	}
	textOf(t, p, "title").SetText("Two")
	if ed.Source() == before {
		t.Error("panel does not write after AccessWrite")
	}
}

func TestAccessRead_MetaPanelDoesNotResyncEveryFrame(t *testing.T) {
	p, _ := newForm(t, "---\ntitle: One\n---\nBody")
	parent := inputs.NewContainer("read-parent")
	parent.AddChild(p)
	parent.SetAccess(core.AccessRead)
	p.Update()
	if !p.ReadOnly() {
		t.Fatal("panel should be locked under AccessRead")
	}
	// Repeated frames with no state change must not re-sync: the
	// control identity must stay the same and stay locked. A re-sync
	// would reload the field from the document and rebuild the form.
	ti := textOf(t, p, "title")
	for i := 0; i < 3; i++ {
		p.Update()
		if textOf(t, p, "title") != ti {
			t.Fatalf("frame %d rebuilt the control; a read panel re-syncs every frame", i)
		}
		if !ti.ReadOnly {
			t.Fatalf("frame %d unlocked the field", i)
		}
	}
}

func TestAccessRead_FindReplaceUsableAgainAfterWrite(t *testing.T) {
	e := NewEditorFromSource("e", "hello hello", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	e.OpenFind()
	rep := e.find.replaceInput
	rep.SetText("bye")
	if rep.ReadOnly {
		t.Fatal("replace input locked while writable")
	}
	parent := readParent(t, e)
	_ = parent
	e.Update()
	if !rep.ReadOnly {
		t.Fatal("replace input not locked under AccessRead")
	}
	if rep.Text() != "bye" {
		t.Fatalf("locking cleared the replace text: %q", rep.Text())
	}
	parent.SetAccess(core.AccessWrite)
	e.Update()
	if rep.ReadOnly {
		t.Fatal("replace input still locked after AccessWrite without reopening the find bar")
	}
	if rep.Text() != "bye" {
		t.Fatalf("replace text lost on return to write: %q", rep.Text())
	}
}

func TestAccessRead_UndoRedoAndQuickFixGated(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	last := LastPosition(e.Doc)
	e.Selection = Range{Anchor: last, Focus: last}
	e.OnTextInput('!')
	if e.Source() != "hello!" {
		t.Fatalf("setup edit did not land: %q", e.Source())
	}
	parent := readParent(t, e)
	_ = parent
	if e.Undo() {
		t.Fatal("Undo moved history under AccessRead")
	}
	if e.Source() != "hello!" {
		t.Fatalf("Undo changed the document under AccessRead: %q", e.Source())
	}
	if e.Redo() {
		t.Fatal("Redo moved history under AccessRead")
	}
	// A quick-fix menu must not open under AccessRead.
	leaf := LeavesInOrder(e.Doc)[0]
	e.Diagnostics = []Diagnostic{{
		Range:    Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf.NodeID(), Offset: 5}},
		Severity: SeverityError, Message: "bad",
		Fixes: []Fix{{Label: "Fix it", Apply: func(*Editor) {}}},
	}}
	e.ShowQuickFixMenu()
	if e.quickFixMenu != nil {
		t.Fatal("quick-fix menu opened under AccessRead")
	}
	parent.SetAccess(core.AccessWrite)
	if !e.Undo() || e.Source() != "hello" {
		t.Fatalf("Undo did not work after AccessWrite: %q", e.Source())
	}
	// Undo clears Diagnostics (refreshAfterMutation), so re-install
	// the diagnostic, then put the caret inside its range.
	e.Diagnostics = []Diagnostic{{
		Range:    Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf.NodeID(), Offset: 5}},
		Severity: SeverityError, Message: "bad",
		Fixes: []Fix{{Label: "Fix it", Apply: func(*Editor) {}}},
	}}
	e.Selection = Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 1}, Focus: Position{NodeID: leaf.NodeID(), Offset: 1}}
	if fixes := e.QuickFixesAt(e.Selection.Focus); len(fixes) != 1 {
		t.Fatalf("QuickFixesAt after AccessWrite = %d fixes, want 1", len(fixes))
	}
	e.ShowQuickFixMenu()
	if e.quickFixMenu == nil {
		t.Fatal("quick-fix menu did not open after AccessWrite")
	}
}

// hoverPopupFor parks the cursor and drives the real per-frame hover
// path past the idle threshold, then returns the popup's lines.
func hoverPopupFor(t *testing.T, e *Editor) []string {
	t.Helper()
	leaf := LeavesInOrder(e.Doc)[0]
	e.noteHoverCursor(e.pointForPosition(Position{NodeID: leaf.NodeID(), Offset: 1}))
	for i := 0; i < hoverIdleThreshold+1; i++ {
		e.maybeFireHover()
	}
	// The provider runs on a goroutine; wait for it to install.
	deadline := time.Now().Add(2 * time.Second)
	for e.hoverState == nil && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if e.hoverState == nil {
		t.Fatal("no hover popup appeared")
	}
	return e.hoverState.Lines
}

func TestAccessRead_EditorKeepsProviderHoverDocs(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 120})
	e.HoverProvider = func(ctx context.Context, root Node, pos Position) string {
		return "hello docs"
	}
	// Control: a SetEditable(false) editor shows provider docs.
	e.SetEditable(false)
	lines := hoverPopupFor(t, e)
	if !strings.Contains(strings.Join(lines, "\n"), "hello docs") {
		t.Fatalf("SetEditable(false) editor lost provider docs: %q", lines)
	}
	e.SetEditable(true)
	// Under AccessRead the same docs must show.
	parent := readParent(t, e)
	_ = parent
	e.dismissHover()
	lines = hoverPopupFor(t, e)
	if !strings.Contains(strings.Join(lines, "\n"), "hello docs") {
		t.Fatalf("AccessRead editor lost provider docs: %q", lines)
	}
}
