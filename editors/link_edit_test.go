package editors

import "testing"

func newLinkTestEditor(t *testing.T, src string) *Editor {
	t.Helper()
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(e.Close)
	e.SetEditable(true)
	return e
}

func linkLeafExact(t *testing.T, e *Editor, text string) Node {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if l.Text() == text {
			return l
		}
	}
	var have []string
	for _, l := range LeavesInOrder(e.Doc) {
		have = append(have, l.Text())
	}
	t.Fatalf("no leaf with text %q; have %q", text, have)
	return nil
}

func firstEmbedLeaf(t *testing.T, e *Editor) *EmbedNode {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if eb, ok := l.(*EmbedNode); ok {
			return eb
		}
	}
	t.Fatal("no embed leaf")
	return nil
}

func firstAndLastLeaf(t *testing.T, e *Editor) (Node, Node) {
	t.Helper()
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) == 0 {
		t.Fatal("no leaves")
	}
	return leaves[0], leaves[len(leaves)-1]
}

func collapseAt(n Node, off int) Range {
	p := Position{NodeID: n.NodeID(), Offset: off}
	return Range{Anchor: p, Focus: p}
}

func TestLinkSpanAtCoversWholeLink(t *testing.T) {
	e := newLinkTestEditor(t, `[a **b** c](u "t") d`)
	bLeaf := linkLeafExact(t, e, "b")
	sp, ok := e.LinkSpanAt(Position{NodeID: bLeaf.NodeID(), Offset: 0})
	if !ok {
		t.Fatal("LinkSpanAt returned false inside link")
	}
	if sp.Target != "u" || sp.Title != "t" || sp.Text != "a b c" {
		t.Errorf("span = %+v, want target u title t text %q", sp, "a b c")
	}
	leaves := LeavesInOrder(e.Doc)
	last := leaves[len(leaves)-1]
	if _, ok := e.LinkSpanAt(Position{NodeID: last.NodeID(), Offset: 0}); ok {
		t.Errorf("LinkSpanAt returned true for unlinked leaf %q", last.Text())
	}
}

func TestSetLinkAcrossMarksIsOneLink(t *testing.T) {
	e := newLinkTestEditor(t, "**a** b")
	aLeaf := linkLeafExact(t, e, "a")
	bLeaf := linkLeafExact(t, e, " b")
	r := Range{
		Anchor: Position{NodeID: aLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: bLeaf.NodeID(), Offset: bLeaf.RuneCount()},
	}
	if !e.SetLink(r, "a b", "/x/") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "[**a** b](/x/)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkSplitsRun(t *testing.T) {
	for _, tc := range []struct {
		name, text, want string
	}{
		{"same text", "world", "hello [world](/x/)"},
		{"new text", "there", "hello [there](/x/)"},
		{"empty text keeps old", "", "hello [world](/x/)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newLinkTestEditor(t, "hello world")
			leaf := linkLeafExact(t, e, " world")
			r := Range{
				Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
				Focus:  Position{NodeID: leaf.NodeID(), Offset: 6},
			}
			if !e.SetLink(r, tc.text, "/x/") {
				t.Fatal("SetLink returned false")
			}
			if got := e.Source(); got != tc.want {
				t.Errorf("Source = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSetLinkAtCaretInserts(t *testing.T) {
	e := newLinkTestEditor(t, "see")
	seed := linkLeafExact(t, e, "see")
	e.InsertText(Position{NodeID: seed.NodeID(), Offset: 3}, " ")
	leaf := linkLeafExact(t, e, "see ")
	if !e.SetLink(collapseAt(leaf, 4), "", "/a/") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "see [/a/](/a/)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}

	e2 := newLinkTestEditor(t, "see")
	seed2 := linkLeafExact(t, e2, "see")
	e2.InsertText(Position{NodeID: seed2.NodeID(), Offset: 3}, " ")
	leaf2 := linkLeafExact(t, e2, "see ")
	if !e2.SetLink(collapseAt(leaf2, 4), "A", "/a/") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e2.Source(), "see [A](/a/)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkEditKeepsTitle(t *testing.T) {
	e := newLinkTestEditor(t, `[a](u "t")`)
	leaf := linkLeafExact(t, e, "a")
	if !e.SetLink(collapseAt(leaf, 0), "a", "v") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), `[a](v "t")`; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkPartOfLinkSplitsIt(t *testing.T) {
	e := newLinkTestEditor(t, "[abc](u)")
	leaf := linkLeafExact(t, e, "abc")
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 1},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 2},
	}
	if !e.SetLink(r, "", "v") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "[a](u)[b](v)[c](u)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestAutolinkTextFollowsTarget(t *testing.T) {
	for _, tc := range []struct {
		name, src, leaf, target, want string
	}{
		{"url autolink", "<https://a.test>", "https://a.test", "https://b.test", "<https://b.test>"},
		{"email autolink", "<x@a.test>", "x@a.test", "mailto:y@b.test", "<y@b.test>"},
		{"bracketed link keeps text", "[www.x.test](http://www.x.test)", "www.x.test", "http://y.test", "[www.x.test](http://y.test)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newLinkTestEditor(t, tc.src)
			leaf := linkLeafExact(t, e, tc.leaf)
			if !e.SetLink(collapseAt(leaf, 0), "", tc.target) {
				t.Fatal("SetLink returned false")
			}
			if got := e.Source(); got != tc.want {
				t.Errorf("Source = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSetLinkEncodesTarget(t *testing.T) {
	e := newLinkTestEditor(t, "t")
	leaf := linkLeafExact(t, e, "t")
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 1},
	}
	if !e.SetLink(r, "t", " a b(c) ") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "[t](a%20b%28c%29)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkEmptyTargetUnlinks(t *testing.T) {
	e := newLinkTestEditor(t, "[a **b**](u)")
	leaf := linkLeafExact(t, e, "b")
	if !e.SetLink(collapseAt(leaf, 0), "", "") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "a **b**"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestUnlinkKeepsTextAndMarks(t *testing.T) {
	e := newLinkTestEditor(t, "[a **b**](u)")
	leaf := linkLeafExact(t, e, "b")
	if !e.Unlink(Position{NodeID: leaf.NodeID(), Offset: 0}) {
		t.Fatal("Unlink returned false")
	}
	if got, want := e.Source(), "a **b**"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkKeepsRawHTMLInside(t *testing.T) {
	e := newLinkTestEditor(t, "a <kbd>K</kbd> b")
	first, last := firstAndLastLeaf(t, e)
	r := Range{
		Anchor: Position{NodeID: first.NodeID(), Offset: 0},
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}
	if !e.SetLink(r, "", "u") {
		t.Fatal("SetLink returned false")
	}
	if got, want := e.Source(), "[a <kbd>K</kbd> b](u)"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestSetLinkUndoIsOneStep(t *testing.T) {
	e := newLinkTestEditor(t, "**a** b")
	aLeaf := linkLeafExact(t, e, "a")
	bLeaf := linkLeafExact(t, e, " b")
	r := Range{
		Anchor: Position{NodeID: aLeaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: bLeaf.NodeID(), Offset: bLeaf.RuneCount()},
	}
	if !e.SetLink(r, "a b", "/x/") {
		t.Fatal("SetLink returned false")
	}
	linked := "[**a** b](/x/)"
	if got := e.Source(); got != linked {
		t.Fatalf("after SetLink Source = %q, want %q", got, linked)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got, want := e.Source(), "**a** b"; got != want {
		t.Errorf("after Undo Source = %q, want %q", got, want)
	}
	if !e.Redo() {
		t.Fatal("Redo returned false")
	}
	if got := e.Source(); got != linked {
		t.Errorf("after Redo Source = %q, want %q", got, linked)
	}

	u := newLinkTestEditor(t, "[a **b**](u)")
	leaf := linkLeafExact(t, u, "b")
	if !u.Unlink(Position{NodeID: leaf.NodeID(), Offset: 0}) {
		t.Fatal("Unlink returned false")
	}
	if got, want := u.Source(), "a **b**"; got != want {
		t.Fatalf("after Unlink Source = %q, want %q", got, want)
	}
	if !u.Undo() {
		t.Fatal("Undo returned false")
	}
	if got, want := u.Source(), "[a **b**](u)"; got != want {
		t.Errorf("after Unlink Undo Source = %q, want %q", got, want)
	}
	if !u.Redo() {
		t.Fatal("Redo returned false")
	}
	if got, want := u.Source(), "a **b**"; got != want {
		t.Errorf("after Unlink Redo Source = %q, want %q", got, want)
	}
}

func TestCanLinkRefuses(t *testing.T) {
	t.Run("table embed", func(t *testing.T) {
		e := newLinkTestEditor(t, "| h |\n| --- |\n| c |")
		eb := firstEmbedLeaf(t, e)
		if e.CanLink(collapseAt(eb, 0)) {
			t.Error("CanLink accepted a table embed")
		}
	})
	t.Run("range holding image", func(t *testing.T) {
		e := newLinkTestEditor(t, "a ![i](x.png) b")
		first, last := firstAndLastLeaf(t, e)
		r := Range{
			Anchor: Position{NodeID: first.NodeID(), Offset: 0},
			Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
		}
		if e.CanLink(r) {
			t.Error("CanLink accepted a range holding an image")
		}
	})
	t.Run("across paragraphs", func(t *testing.T) {
		e := newLinkTestEditor(t, "a\n\nb")
		leaves := LeavesInOrder(e.Doc)
		if len(leaves) < 2 {
			t.Fatalf("expected two paragraph leaves, got %d", len(leaves))
		}
		r := Range{
			Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaves[len(leaves)-1].NodeID(), Offset: leaves[len(leaves)-1].RuneCount()},
		}
		if e.CanLink(r) {
			t.Error("CanLink accepted a range across two paragraphs")
		}
	})
	t.Run("caret in code", func(t *testing.T) {
		e := newLinkTestEditor(t, "`x`")
		leaf := linkLeafExact(t, e, "x")
		if e.CanLink(collapseAt(leaf, 0)) {
			t.Error("CanLink accepted a caret in inline code")
		}
	})
	t.Run("read-only editor", func(t *testing.T) {
		e := newLinkTestEditor(t, "x")
		e.SetEditable(false)
		leaf := linkLeafExact(t, e, "x")
		r := Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 1},
		}
		if e.CanLink(r) {
			t.Error("CanLink accepted a range in a read-only editor")
		}
	})
}
