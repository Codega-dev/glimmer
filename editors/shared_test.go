package editors

import (
	"testing"
)

// makeShared builds a primary + secondary editor sharing the same Doc,
// LocalOpLog, and SharedAwarenessLog registry. Returns (primary, secondary,
// closer).
func makeShared(t *testing.T, src string, flavor Flavor) (*Editor, *Editor, func()) {
	t.Helper()
	doc := flavor.Parse(src)
	opLog := NewLocalOpLog(doc)
	reg := NewSharedAwarenessRegistry()
	a := NewSharedEditor("a", flavor, doc, opLog, NewSharedAwarenessLog(reg, "userA"), "userA")
	b := NewSharedEditor("b", flavor, doc, opLog, NewSharedAwarenessLog(reg, "userB"), "userB")
	a.Username = "Alice"
	b.Username = "Bob"
	closer := func() {
		a.Close()
		b.Close()
	}
	return a, b, closer
}

func TestSharedOpLog_BothEditorsSeeMutation(t *testing.T) {
	a, b, closer := makeShared(t, "hello", PlainTextFlavor{})
	defer closer()
	leaf := LeavesInOrder(a.Doc)[0]
	a.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 5},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	}
	a.InsertText(a.Selection.Focus, " world")
	if a.Source() != "hello world" || b.Source() != "hello world" {
		t.Fatalf("after a's edit: a=%q b=%q", a.Source(), b.Source())
	}
}

func TestSharedAwareness_PeerSeesRemote(t *testing.T) {
	a, b, closer := makeShared(t, "hello", PlainTextFlavor{})
	defer closer()
	leaf := LeavesInOrder(a.Doc)[0]
	// Move A's selection.
	a.moveAndCollapse(Position{NodeID: leaf.NodeID(), Offset: 3})
	// B should see A's awareness as a remote entry.
	remote := b.Awareness.Remote()
	if len(remote) != 1 {
		t.Fatalf("expected 1 remote awareness on B, got %d", len(remote))
	}
	if remote[0].UserID != "userA" {
		t.Errorf("remote userID: %q", remote[0].UserID)
	}
	if remote[0].Selection.Focus.Offset != 3 {
		t.Errorf("remote focus offset: %d", remote[0].Selection.Focus.Offset)
	}
	if remote[0].Username != "Alice" {
		t.Errorf("remote username: %q", remote[0].Username)
	}
}

func TestSharedAwareness_LocalIsNotInRemote(t *testing.T) {
	a, _, closer := makeShared(t, "hello", PlainTextFlavor{})
	defer closer()
	leaf := LeavesInOrder(a.Doc)[0]
	a.moveAndCollapse(Position{NodeID: leaf.NodeID(), Offset: 1})
	for _, r := range a.Awareness.Remote() {
		if r.UserID == "userA" {
			t.Fatalf("local userA appeared in own Remote() list")
		}
	}
}

func TestSharedOpLog_PerAuthorUndoIsScopedToLocal(t *testing.T) {
	a, b, closer := makeShared(t, "abc", PlainTextFlavor{})
	defer closer()
	leaf := LeavesInOrder(a.Doc)[0]
	a.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 3},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 3},
	}
	a.InsertText(a.Selection.Focus, "A")
	// B inserts at end.
	bLeaf := LeavesInOrder(b.Doc)[0]
	b.Selection = Range{
		Anchor: Position{NodeID: bLeaf.NodeID(), Offset: 4},
		Focus:  Position{NodeID: bLeaf.NodeID(), Offset: 4},
	}
	b.InsertText(b.Selection.Focus, "B")
	if a.Source() != "abcAB" {
		t.Fatalf("expected abcAB, got %q", a.Source())
	}
	// A's undo should remove "A" but keep "B".
	a.Undo()
	if a.Source() != "abcB" {
		t.Fatalf("after a.Undo: %q want abcB", a.Source())
	}
	if !b.History.CanUndo("userB") {
		t.Errorf("B's history should still have an undo entry")
	}
}

func TestEditor_Awareness_Defaults(t *testing.T) {
	e := NewEditor("e", PlainTextFlavor{})
	defer e.Close()
	if e.Awareness == nil {
		t.Fatalf("default editor should have non-nil Awareness")
	}
	if _, ok := e.Awareness.(*LocalAwarenessLog); !ok {
		t.Errorf("default Awareness should be LocalAwarenessLog, got %T", e.Awareness)
	}
}
