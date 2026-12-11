package editors

import (
	"context"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// stubCompletionFlavor is the popup-test completer: a fixed word list
// filtered by the identifier prefix before the caret. It stands in for
// the Go offline completer (now in the golang leaf) so these popup
// mechanics tests exercise the same prefix/accept/navigate/dismiss paths
// without importing x/tools.
type stubCompletionFlavor struct{ PlainTextFlavor }

func (stubCompletionFlavor) Complete(_ context.Context, root Node, pos Position) []CompletionItem {
	prefix := ""
	if leaf := FindNode(root, pos.NodeID); leaf != nil {
		runes := []rune(leaf.Text())
		off := pos.Offset
		if off > len(runes) {
			off = len(runes)
		}
		start := off
		for start > 0 && isIdentRune(runes[start-1]) {
			start--
		}
		prefix = string(runes[start:off])
	}
	var out []CompletionItem
	for _, w := range []string{"int", "int8", "int16", "int32", "interface", "index"} {
		if strings.HasPrefix(w, prefix) {
			out = append(out, CompletionItem{Label: w, Kind: CompletionKeyword})
		}
	}
	return out
}

func completionTestEditor(id string) *Editor {
	return NewEditor(id, stubCompletionFlavor{})
}

func TestCompletion_RefreshHidesBelowMinPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "i") // 1-char prefix
	e.refreshCompletion(false)
	if e.hasCompletion() {
		t.Fatalf("popup should not show for 1-char prefix")
	}
}

func TestCompletion_RefreshShowsAtMinPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "in") // 2 chars
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatalf("popup should appear at 2-char identifier prefix")
	}
}

func TestCompletion_CtrlSpaceForceShowsWithEmptyPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	if e.hasCompletion() {
		t.Fatal("popup should start hidden")
	}
	ev := &core.KeyEvent{Key: core.KeySpace, Modifiers: core.ModCtrl}
	if !e.handleCompletionKey(ev) {
		t.Fatal("Ctrl+Space should be consumed by completion")
	}
	if !e.hasCompletion() {
		t.Fatal("Ctrl+Space should force-show popup with empty prefix")
	}
}

func TestCompletion_AcceptInsertsItemReplacingPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "in")
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("setup: popup should be open")
	}
	// Force selection onto `int` (it's listed alphabetically, but be
	// explicit so the test doesn't depend on ordering).
	for i, item := range e.completion.Items {
		if item.Label == "int" {
			e.completion.Selected = i
			break
		}
	}
	e.completionAccept()
	if got := e.Source(); got != "int" {
		t.Fatalf("after accept got %q want %q", got, "int")
	}
	if e.hasCompletion() {
		t.Fatal("popup should hide after accept")
	}
}

func TestCompletion_NavigateUpAndDownWraps(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "in")
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("setup: popup should be open")
	}
	e.completion.Selected = 0
	e.completionMove(-1)
	last := len(e.completion.Items) - 1
	if e.completion.Selected != last {
		t.Fatalf("Up at top should wrap to %d, got %d", last, e.completion.Selected)
	}
	e.completionMove(+1)
	if e.completion.Selected != 0 {
		t.Fatalf("Down at end should wrap to 0, got %d", e.completion.Selected)
	}
}

func TestCompletion_EscDismisses(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "in")
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("setup: popup should be open")
	}
	ev := &core.KeyEvent{Key: core.KeyEscape}
	if !e.handleCompletionKey(ev) {
		t.Fatal("Esc should be consumed by popup")
	}
	if e.hasCompletion() {
		t.Fatal("Esc should hide popup")
	}
}

func TestCompletion_BackspaceUpdatesPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "int")
	e.refreshCompletion(false)
	narrow := len(e.completion.Items)
	if narrow == 0 {
		t.Fatal("setup: prefix `int` should match builtins")
	}
	// Simulate Backspace: delete one rune, then refresh.
	caret := e.Selection.Focus
	e.DeleteRange(Range{
		Anchor: Position{NodeID: caret.NodeID, Offset: caret.Offset - 1},
		Focus:  caret,
	})
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatalf("popup should still show after Backspace (prefix `in`)")
	}
	// Prefix `in` matches at least everything `int` did (int, int8, …)
	// plus may pick up packages or other identifiers. The key invariant
	// is the popup remains live and the count doesn't shrink.
	if len(e.completion.Items) < narrow {
		t.Fatalf("after Backspace prefix `in`, count shrank: %d < %d", len(e.completion.Items), narrow)
	}
}

func TestCompletion_ArrowKeysHideWhenCaretMovesOffPrefix(t *testing.T) {
	e := completionTestEditor("e")
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "in something")
	// Caret currently at end. Move to offset 0 (start) — far from prefix.
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	// Force show popup at end of "in"
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 2},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 2},
	}
	e.refreshCompletion(false)
	if !e.hasCompletion() {
		t.Fatal("setup: popup should be open")
	}
	// Move caret to a non-identifier-prefix position (after the space).
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 3},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	e.refreshCompletion(false)
	if e.hasCompletion() {
		t.Fatal("popup should hide once caret is no longer at an identifier prefix")
	}
}

func TestCompletion_PlainTextFlavorHasNoCompleter(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	e.refreshCompletion(true)
	if e.hasCompletion() {
		t.Fatal("PlainTextFlavor doesn't implement Completer; popup should never show")
	}
}
