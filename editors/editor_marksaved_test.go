package editors

import "testing"

// typeAtEnd types s after the last character of the first leaf.
func typeAtEnd(e *Editor, s string) {
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}, s)
}

func TestMarkSavedAs_TypingDuringASaveStaysDirty(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	var events []bool
	e.SubscribeDirtyChanged(func(d bool) { events = append(events, d) })

	typeAtEnd(e, " one")
	sent := e.Source()   // the host sends this
	typeAtEnd(e, " two") // typed while the request is in flight
	e.MarkSavedAs(sent)  // the reply arrives

	if !e.IsDirty() {
		t.Fatal("text typed after the send must stay dirty")
	}
	if len(events) != 1 || !events[0] {
		t.Fatalf("dirty events %v, want one true (no clean flash on the reply)", events)
	}
	// The next save sends the current text and settles it.
	e.MarkSavedAs(e.Source())
	if e.IsDirty() {
		t.Fatal("MarkSavedAs of the current text must be clean")
	}
	if len(events) != 2 || events[1] {
		t.Fatalf("dirty events %v, want true then false", events)
	}
}

func TestMarkSavedAs_UndoToTheSentTextIsClean(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	typeAtEnd(e, " one")
	sent := e.Source()
	typeAtEnd(e, " two")
	e.MarkSavedAs(sent)
	var events []bool
	e.SubscribeDirtyChanged(func(d bool) { events = append(events, d) })
	for e.IsDirty() && e.Undo() {
	}
	if e.IsDirty() || e.Source() != sent {
		t.Fatalf("undoing the in-flight typing must read clean; source %q", e.Source())
	}
	if len(events) != 1 || events[0] {
		t.Fatalf("events %v, want one false", events)
	}
}

func TestMarkSavedAs_BaselineAwayFromTheTextIsDirty(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	var events []bool
	e.SubscribeDirtyChanged(func(d bool) { events = append(events, d) })
	e.MarkSavedAs("something else")
	if !e.IsDirty() || len(events) != 1 || !events[0] {
		t.Fatalf("dirty %v events %v, want dirty with one true", e.IsDirty(), events)
	}
}

func TestMarkSaved_StillClearsDirty(t *testing.T) {
	e := NewEditorFromSource("e", "hello", PlainTextFlavor{})
	defer e.Close()
	var events []bool
	e.SubscribeDirtyChanged(func(d bool) { events = append(events, d) })
	typeAtEnd(e, "!")
	e.MarkSaved()
	if e.IsDirty() {
		t.Fatal("MarkSaved must clear dirty")
	}
	e.MarkSaved() // no change, no event
	if len(events) != 2 || !events[0] || events[1] {
		t.Fatalf("events %v, want true then false", events)
	}
}
