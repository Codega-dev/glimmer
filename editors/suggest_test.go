package editors

import (
	"strings"
	"testing"
)

func suggestEditor() *Editor {
	e := NewEditorFromSource("e", "hello brave new world", MarkdownFlavor{})
	e.Suggesting = true
	return e
}

// shownText is the document's text as the editor shows it, pending insertions
// and deletions alike.
func shownText(e *Editor) string { return e.flattenedSource(e.Doc) }

func suggestAttrOf(e *Editor, text string) (string, bool) {
	for _, l := range LeavesInOrder(e.Doc) {
		if l.Text() == text {
			v, _ := l.Attr(suggestAttr).(string)
			return v, v != ""
		}
	}
	return "", false
}

func TestSuggest_TypingStampsIns(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 5}, "!")
	// The caret must keep working after the stamp split the leaf.
	e.InsertText(e.Selection.Focus, "?")
	if got := shownText(e); got != "hello!? brave new world" {
		t.Fatalf("text = %q", got)
	}
	if got := e.Source(); got != "hello brave new world" {
		t.Fatalf("source holds a pending insertion: %q", got)
	}
	if v, _ := suggestAttrOf(e, "!?"); v != suggestIns {
		t.Errorf("typed run suggest = %q, want ins", v)
	}
	if v, _ := suggestAttrOf(e, "hello"); v != "" {
		t.Errorf("untouched run suggest = %q, want none", v)
	}
	by := ""
	for _, l := range LeavesInOrder(e.Doc) {
		if l.Text() == "!?" {
			by, _ = l.Attr(suggestByAttr).(string)
		}
	}
	if by == "" {
		t.Error("suggest provenance missing author")
	}
}

func TestSuggest_DeleteStampsDel(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	})
	if got := e.Source(); got != "hello brave new world" {
		t.Fatalf("suggested delete removed text: %q", got)
	}
	if v, _ := suggestAttrOf(e, "brave"); v != suggestDel {
		t.Errorf("deleted run suggest = %q, want del", v)
	}
}

func leafWithText(e *Editor, text string) Node {
	for _, l := range LeavesInOrder(e.Doc) {
		if l.Text() == text {
			return l
		}
	}
	return nil
}

func TestSuggest_AcceptReject(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	})
	// Every mutation retires leaf IDs: re-resolve like any caller must.
	head := leafWithText(e, "hello ")
	if head == nil {
		t.Fatalf("setup: %q", e.Source())
	}
	e.InsertText(Position{NodeID: head.NodeID(), Offset: 0}, "say ")
	said := leafWithText(e, "say ")
	if said == nil {
		t.Fatalf("insert lost: %q", e.Source())
	}
	e.AcceptSuggestions(Range{
		Anchor: Position{NodeID: said.NodeID(), Offset: 0},
		Focus:  Position{NodeID: said.NodeID(), Offset: 4},
	})
	if v, _ := suggestAttrOf(e, "say "); v != "" {
		t.Errorf("accepted ins still marked: %q", v)
	}
	// Reject the deletion: text goes plain.
	brave := leafWithText(e, "brave")
	if brave == nil {
		t.Fatalf("brave lost: %q", e.Source())
	}
	e.RejectSuggestions(Range{
		Anchor: Position{NodeID: brave.NodeID(), Offset: 0},
		Focus:  Position{NodeID: brave.NodeID(), Offset: 5},
	})
	if v, _ := suggestAttrOf(e, "brave"); v != "" {
		t.Errorf("rejected del still marked: %q", v)
	}
	if got := e.Source(); got != "say hello brave new world" {
		t.Errorf("source = %q", got)
	}
}

func TestSuggest_AcceptDelDeletesRejectInsDeletes(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	})
	head := leafWithText(e, "hello ")
	e.InsertText(Position{NodeID: head.NodeID(), Offset: 0}, "say ")
	acceptAll := func(ed *Editor) {
		var ids []string
		for _, l := range LeavesInOrder(ed.Doc) {
			if _, ok := l.Attr(suggestAttr).(string); ok {
				ids = append(ids, l.NodeID())
			}
		}
		for _, id := range ids {
			l := FindNode(ed.Doc, id)
			if l == nil {
				continue
			}
			ed.AcceptSuggestions(Range{
				Anchor: Position{NodeID: id, Offset: 0},
				Focus:  Position{NodeID: id, Offset: l.RuneCount()},
			})
		}
	}
	rejectAll := func(ed *Editor) {
		var ids []string
		for _, l := range LeavesInOrder(ed.Doc) {
			if _, ok := l.Attr(suggestAttr).(string); ok {
				ids = append(ids, l.NodeID())
			}
		}
		for _, id := range ids {
			l := FindNode(ed.Doc, id)
			if l == nil {
				continue
			}
			ed.RejectSuggestions(Range{
				Anchor: Position{NodeID: id, Offset: 0},
				Focus:  Position{NodeID: id, Offset: l.RuneCount()},
			})
		}
	}
	acceptAll(e)
	if got := e.Source(); got != "say hello  new world" {
		t.Errorf("accept-all = %q", got)
	}

	e2 := suggestEditor()
	defer e2.Close()
	leaf2 := LeavesInOrder(e2.Doc)[0]
	e2.DeleteRange(Range{
		Anchor: Position{NodeID: leaf2.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf2.NodeID(), Offset: 11},
	})
	head2 := leafWithText(e2, "hello ")
	e2.InsertText(Position{NodeID: head2.NodeID(), Offset: 0}, "say ")
	rejectAll(e2)
	if got := e2.Source(); got != "hello brave new world" {
		t.Errorf("reject-all = %q", got)
	}
}

func TestSuggest_ReplaceRangeSuggestsBoth(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.ReplaceRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 11},
	}, "bold")
	if got := e.Source(); got != "hello brave new world" {
		t.Fatalf("source = %q", got)
	}
	if got := shownText(e); got != "hello boldbrave new world" {
		t.Fatalf("replace = %q", got)
	}
	if v, _ := suggestAttrOf(e, "bold"); v != suggestIns {
		t.Errorf("replacement suggest = %q, want ins", v)
	}
	if v, _ := suggestAttrOf(e, "brave"); v != suggestDel {
		t.Errorf("replaced suggest = %q, want del", v)
	}
	// Caret kept working: type after the replacement.
	e.InsertText(e.Selection.Focus, "+")
	if !strings.Contains(shownText(e), "bold+") {
		t.Errorf("caret stalled after replace: %q", e.Source())
	}
}

func TestSuggest_MarkToggleSuggests(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	}
	e.ToggleMark("bold")
	// Formatting replaces: declining it must give the plain word back.
	if got := e.Source(); got != "hello brave new world" {
		t.Fatalf("source = %q", got)
	}
	var del, ins Node
	for _, l := range LeavesInOrder(e.Doc) {
		switch suggestKind(l) {
		case suggestDel:
			del = l
		case suggestIns:
			ins = l
		}
	}
	if del == nil || del.Text() != "hello" || del.Attr("bold") != nil {
		t.Fatalf("no plain deletion of hello: %q", shownText(e))
	}
	if ins == nil || ins.Text() != "hello" || ins.Attr("bold") != true {
		t.Fatalf("no bold insertion of hello: %q", shownText(e))
	}
	// Toggling back works on the pending copy, not on another one.
	e.ToggleMark("bold")
	if n := len(ExtractReview(e.Doc, nil, Review{}).Suggestions); n != 2 {
		t.Fatalf("%d suggestions after toggling twice, want 2", n)
	}
	if ins := e.Selection.Anchor; FindNode(e.Doc, ins.NodeID).Attr("bold") == true {
		t.Fatal("second toggle left the copy bold")
	}
}

func TestSuggest_Highlights(t *testing.T) {
	e := suggestEditor()
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	})
	head := leafWithText(e, "hello")
	e.InsertText(Position{NodeID: head.NodeID(), Offset: 5}, "hi ")
	hs := e.SuggestionHighlights()
	if len(hs) != 2 {
		t.Fatalf("highlights: %d, want ins+del", len(hs))
	}
}

func TestSuggest_OffIsDirect(t *testing.T) {
	e := NewEditorFromSource("e", "hello world", MarkdownFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 5}, "!")
	e.DeleteRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	})
	if got := e.Source(); got != "! world" {
		t.Fatalf("non-suggesting edits changed behavior: %q", got)
	}
}
