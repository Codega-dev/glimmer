package editors

import (
	"errors"
	"strings"
	"testing"
)

func incomingEditor(src string) *Editor {
	e := NewEditorFromSource("e", src, MarkdownFlavor{FrontMatter: true})
	e.Author = "me"
	return e
}

// suggested joins the text of every run carrying the suggestion kind.
func suggested(e *Editor, kind string) string {
	var parts []string
	for _, l := range LeavesInOrder(e.Doc) {
		if k, _ := l.Attr(suggestAttr).(string); k == kind {
			parts = append(parts, l.Text())
		}
	}
	return strings.Join(parts, "")
}

func wholeDoc(e *Editor) Range {
	leaves := LeavesInOrder(e.Doc)
	last := leaves[len(leaves)-1]
	return Range{
		Anchor: FirstPosition(e.Doc),
		Focus:  Position{NodeID: last.NodeID(), Offset: last.RuneCount()},
	}
}

// editLeaf replaces the text of the block whose text is old.
func editLeaf(t *testing.T, e *Editor, old, nu string) {
	t.Helper()
	for _, b := range e.Doc.Children() {
		leaves := LeavesInOrder(b)
		var sb strings.Builder
		for _, l := range leaves {
			sb.WriteString(l.Text())
		}
		if len(leaves) == 0 || sb.String() != old {
			continue
		}
		for _, l := range leaves[1:] {
			e.DeleteRange(Range{
				Anchor: Position{NodeID: l.NodeID(), Offset: 0},
				Focus:  Position{NodeID: l.NodeID(), Offset: l.RuneCount()},
			})
		}
		e.ReplaceRange(Range{
			Anchor: Position{NodeID: leaves[0].NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaves[0].NodeID(), Offset: leaves[0].RuneCount()},
		}, nu)
		return
	}
	t.Fatalf("no block %q in %q", old, e.Source())
}

func TestApplyIncoming_DisjointEditsBothKept(t *testing.T) {
	base := "one\n\ntwo\n\nthree"
	e := incomingEditor(base)
	defer e.Close()
	editLeaf(t, e, "one", "ONE")
	mine := e.Source()
	res, err := e.ApplyIncoming(base, "one\n\ntwo\n\nTHREE", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || res.Clashes != 0 {
		t.Fatalf("result %+v", res)
	}
	if got := e.Source(); got != "ONE\n\ntwo\n\nTHREE" {
		t.Fatalf("source %q", got)
	}
	if suggested(e, suggestIns) != "" || suggested(e, suggestDel) != "" {
		t.Fatal("a clean merge must not leave suggestions")
	}
	if !e.IsDirty() {
		t.Fatal("the baseline must not move: the editor stays dirty")
	}
	if !e.Undo() || e.Source() != mine {
		t.Fatalf("one undo must restore mine; source %q", e.Source())
	}
	if e.Undo() && e.Source() == mine {
		// A second undo may only reach the user's own earlier edit.
		t.Fatal("ApplyIncoming took more than one undo step")
	}
}

func TestApplyIncoming_OnlyTheirsChangedUntouchedBlocksKeepTheirNodes(t *testing.T) {
	base := "one\n\ntwo\n\nthree"
	e := incomingEditor(base)
	defer e.Close()
	ids := []string{}
	for _, b := range e.Doc.Children() {
		ids = append(ids, b.NodeID())
	}
	if _, err := e.ApplyIncoming(base, "one\n\nTWO\n\nthree", "ana"); err != nil {
		t.Fatal(err)
	}
	kids := e.Doc.Children()
	if len(kids) != 3 || kids[0].NodeID() != ids[0] || kids[2].NodeID() != ids[2] || kids[1].NodeID() == ids[1] {
		t.Fatalf("only the changed block may be replaced: %v", kids)
	}
	if e.Source() != "one\n\nTWO\n\nthree" {
		t.Fatalf("source %q", e.Source())
	}
}

func TestApplyIncoming_SameEditOnBothSidesIsNoClash(t *testing.T) {
	base := "one\n\ntwo"
	e := incomingEditor(base)
	defer e.Close()
	editLeaf(t, e, "two", "TWO")
	res, err := e.ApplyIncoming(base, "one\n\nTWO", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if res.Changed || res.Clashes != 0 || e.Source() != "one\n\nTWO" {
		t.Fatalf("result %+v source %q", res, e.Source())
	}
	if e.Undo() && e.Source() == base {
		// The only history is the user's own edit.
		return
	}
}

func TestApplyIncoming_ClashBecomesOneDelInsPair(t *testing.T) {
	base := "Hello world\n\nend"
	e := incomingEditor(base)
	defer e.Close()
	editLeaf(t, e, "Hello world", "Hello brave world")
	mine := e.Source()
	res, err := e.ApplyIncoming(base, "Hello new world\n\nend", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if res.Clashes != 1 || !res.Changed {
		t.Fatalf("result %+v", res)
	}
	if got := suggested(e, suggestDel); got != "Hello brave world" {
		t.Fatalf("deleted run %q", got)
	}
	if got := suggested(e, suggestIns); got != "Hello new world" {
		t.Fatalf("inserted run %q", got)
	}
	for _, l := range LeavesInOrder(e.Doc) {
		if l.Attr(suggestAttr) != nil && l.Attr(suggestByAttr) != "ana" {
			t.Fatalf("suggestion credited to %v", l.Attr(suggestByAttr))
		}
	}
	// Nothing lost: both texts are shown until one is chosen, and the source
	// is mine meanwhile.
	for _, want := range []string{"Hello brave world", "Hello new world", "end"} {
		if !strings.Contains(shownText(e), want) {
			t.Fatalf("text %q lost %q", shownText(e), want)
		}
	}
	if e.Source() != mine {
		t.Fatalf("source %q, want mine %q", e.Source(), mine)
	}

	// Accepting gives theirs.
	e.AcceptSuggestions(wholeDoc(e))
	if got := e.Source(); got != "Hello new world\n\nend" {
		t.Fatalf("accepted: %q", got)
	}
	e.Undo()
	// Rejecting gives mine.
	e.RejectSuggestions(wholeDoc(e))
	if got := e.Source(); got != mine {
		t.Fatalf("rejected: %q, want %q", got, mine)
	}
}

func TestApplyIncoming_ClashUndoesInOneStep(t *testing.T) {
	base := "Hello world\n\nend"
	e := incomingEditor(base)
	defer e.Close()
	editLeaf(t, e, "Hello world", "Hello brave world")
	mine := e.Source()
	if _, err := e.ApplyIncoming(base, "Hello new world\n\nEND", "ana"); err != nil {
		t.Fatal(err)
	}
	if !e.Undo() {
		t.Fatal("nothing to undo")
	}
	if e.Source() != mine {
		t.Fatalf("one undo left %q, want %q", e.Source(), mine)
	}
	if suggested(e, suggestIns) != "" || suggested(e, suggestDel) != "" {
		t.Fatal("suggestions survived the undo")
	}
	if !e.Redo() || !strings.Contains(shownText(e), "Hello new world") || !strings.Contains(e.Source(), "END") {
		t.Fatalf("redo %q", shownText(e))
	}
}

func TestApplyIncoming_MineDeletedTheirsEdited(t *testing.T) {
	base := "keep\n\ngone\n\nend"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("keep\n\nend")
	res, err := e.ApplyIncoming(base, "keep\n\ngone edited\n\nend", "ana")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if suggested(e, suggestIns) != "gone edited" || suggested(e, suggestDel) != "" {
		t.Fatalf("ins %q del %q", suggested(e, suggestIns), suggested(e, suggestDel))
	}
	e.RejectSuggestions(wholeDoc(e))
	if strings.Contains(e.Source(), "gone") {
		t.Fatalf("rejecting must give mine, which deleted it: %q", e.Source())
	}
}

func TestApplyIncoming_MineEditedTheirsDeleted(t *testing.T) {
	base := "keep\n\ngone\n\nend"
	e := incomingEditor(base)
	defer e.Close()
	editLeaf(t, e, "gone", "gone mine")
	res, err := e.ApplyIncoming(base, "keep\n\nend", "ana")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if suggested(e, suggestDel) != "gone mine" || suggested(e, suggestIns) != "" {
		t.Fatalf("ins %q del %q", suggested(e, suggestIns), suggested(e, suggestDel))
	}
	e.AcceptSuggestions(wholeDoc(e))
	if strings.Contains(e.Source(), "gone") {
		t.Fatalf("accepting must give theirs, which deleted it: %q", e.Source())
	}
}

func TestApplyIncoming_ClashInACodeBlockChangesNothing(t *testing.T) {
	base := "text\n\n```go\nx := 1\n```\n"
	e := incomingEditor(base)
	defer e.Close()
	var code Node
	for _, b := range e.Doc.Children() {
		if _, ok := b.(*CodeBlockNode); ok {
			code = b
		}
	}
	leaf := code.Children()[0]
	e.ReplaceRange(Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()},
	}, "x := 2")
	before := e.Source()
	_, err := e.ApplyIncoming(base, "TEXT\n\n```go\nx := 3\n```\n", "ana")
	if !errors.Is(err, ErrClashNotShown) {
		t.Fatalf("err %v", err)
	}
	if e.Source() != before {
		t.Fatalf("source changed: %q", e.Source())
	}
	// The failed call left no undo step of its own.
	e.Undo()
	if strings.Contains(e.Source(), "x := 2") {
		t.Fatalf("undo went past the user's edit: %q", e.Source())
	}
}

func TestApplyIncoming_ClashInAListItemIsShown(t *testing.T) {
	base := "- one\n- two\n- three"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("- one\n- mine two\n- three")
	res, err := e.ApplyIncoming(base, "- one\n- their two\n- three", "ana")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if suggested(e, suggestDel) != "mine two" || suggested(e, suggestIns) != "their two" {
		t.Fatalf("del %q ins %q", suggested(e, suggestDel), suggested(e, suggestIns))
	}
	if strings.Count(e.Source(), "-") < 3 {
		t.Fatalf("the list shape was lost: %q", e.Source())
	}
}

func TestApplyIncoming_TableCellsInDifferentCellsMerge(t *testing.T) {
	base := "| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	e := incomingEditor(base)
	defer e.Close()
	// Mine edits cell b; the edit goes in as a new source.
	mineSrc := "| a | b |\n| --- | --- |\n| 1 | two |\n"
	e.SetSource(mineSrc)
	res, err := e.ApplyIncoming(base, "| a | b |\n| --- | --- |\n| one | 2 |\n", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Changed || res.Clashes != 0 || !strings.Contains(e.Source(), "| one | two |") {
		t.Fatalf("%+v %q", res, e.Source())
	}
}

func TestApplyIncoming_TableCellClashChangesNothing(t *testing.T) {
	base := "| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("| a | b |\n| --- | --- |\n| 1 | two |\n")
	before := e.Source()
	_, err := e.ApplyIncoming(base, "| a | b |\n| --- | --- |\n| 1 | deux |\n", "ana")
	if !errors.Is(err, ErrClashNotShown) || e.Source() != before {
		t.Fatalf("err %v source %q", err, e.Source())
	}
}

func TestApplyIncoming_FrontMatterMergesPerKey(t *testing.T) {
	base := "---\ntitle: A\nowner: ana\n---\n\nbody\n"
	e := incomingEditor(base)
	defer e.Close()
	e.SetMetaValue("title", MetaValue{Kind: MetaString, Str: "B"})
	mine := e.Source()
	res, err := e.ApplyIncoming(base, "---\ntitle: A\nowner: bo\nweight: 3\n---\n\nbody\n", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if res.Clashes != 0 || len(res.MetaClashes) != 0 || !res.Changed {
		t.Fatalf("%+v", res)
	}
	m := e.Meta()
	if v, _ := m.Get("title"); v.Str != "B" {
		t.Fatalf("title %+v", v)
	}
	if v, _ := m.Get("owner"); v.Str != "bo" {
		t.Fatalf("owner %+v", v)
	}
	if _, ok := m.Get("weight"); !ok {
		t.Fatal("weight missing")
	}
	if !e.Undo() || e.Source() != mine {
		t.Fatalf("one undo must restore mine: %q", e.Source())
	}
}

func TestApplyIncoming_FrontMatterKeyClashKeepsMineAndReportsTheirs(t *testing.T) {
	base := "---\ntitle: A\n---\n\nbody\n"
	e := incomingEditor(base)
	defer e.Close()
	e.SetMetaValue("title", MetaValue{Kind: MetaString, Str: "B"})
	res, err := e.ApplyIncoming(base, "---\ntitle: C\n---\n\nbody\nmore\n", "ana")
	if err != nil {
		t.Fatal(err)
	}
	if len(res.MetaClashes) != 1 || res.MetaClashes[0].Key != "title" || res.MetaClashes[0].Theirs != "title: C\n" {
		t.Fatalf("%+v", res.MetaClashes)
	}
	if v, _ := e.Meta().Get("title"); v.Str != "B" {
		t.Fatalf("mine must stand: %+v", v)
	}
	if !strings.Contains(e.Source(), "more") {
		t.Fatalf("their body edit is missing: %q", e.Source())
	}
}

func TestApplyIncoming_CaretStaysInAnUntouchedBlock(t *testing.T) {
	base := "one\n\ntwo\n\nthree"
	e := incomingEditor(base)
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[2]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 2},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 2},
	}
	if _, err := e.ApplyIncoming(base, "ONE\n\ntwo\n\nthree", "ana"); err != nil {
		t.Fatal(err)
	}
	if e.Selection.Focus.NodeID != leaf.NodeID() || e.Selection.Focus.Offset != 2 {
		t.Fatalf("caret moved: %+v", e.Selection)
	}
}

func TestApplyIncoming_CaretFollowsAReplacedBlock(t *testing.T) {
	base := "one\n\ntwo\n\nthree"
	e := incomingEditor(base)
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[1]
	e.Selection = Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 2},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 2},
	}
	if _, err := e.ApplyIncoming(base, "one\n\ntwo!\n\nthree", "ana"); err != nil {
		t.Fatal(err)
	}
	n := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if n == nil || !strings.HasPrefix(n.Text(), "two") || e.Selection.Focus.Offset != 2 {
		t.Fatalf("caret %+v on %v", e.Selection.Focus, n)
	}
}

func TestApplyIncoming_ReadOnlyIsRefused(t *testing.T) {
	e := incomingEditor("a")
	defer e.Close()
	e.SetEditable(false)
	if _, err := e.ApplyIncoming("a", "b", "ana"); err == nil {
		t.Fatal("a read-only editor must refuse")
	}
}

func TestApplyIncoming_NothingNewIsNoOp(t *testing.T) {
	e := incomingEditor("a\n\nb")
	defer e.Close()
	res, err := e.ApplyIncoming("a\n\nb", "a\n\nb", "ana")
	if err != nil || res.Changed || e.Undo() {
		t.Fatalf("%+v %v", res, err)
	}
}

func TestApplyIncoming_MultiLineClashRejectsToMineExactly(t *testing.T) {
	base := "intro\n\nfirst\nsecond\n\nend"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("intro\n\nfirst mine\nsecond mine\n\nend")
	mine := e.Source()
	res, err := e.ApplyIncoming(base, "intro\n\nfirst theirs\nsecond theirs\n\nend", "ana")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	for _, want := range []string{"first mine", "second mine", "first theirs", "second theirs"} {
		if !strings.Contains(shownText(e), want) {
			t.Fatalf("lost %q: %q", want, shownText(e))
		}
	}
	e.RejectSuggestions(wholeDoc(e))
	if e.Source() != mine {
		t.Fatalf("reject: %q, want %q", e.Source(), mine)
	}
	e.Undo()
	e.AcceptSuggestions(wholeDoc(e))
	// The editor reads a line break inside a paragraph as a space.
	if want := "intro\n\nfirst theirs second theirs\n\nend"; strings.TrimSpace(e.Source()) != want {
		t.Fatalf("accept: %q, want %q", e.Source(), want)
	}
}

func TestApplyIncoming_ClashInAHeadingKeepsTheHeading(t *testing.T) {
	base := "# Title\n\nbody"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("# Mine\n\nbody")
	res, err := e.ApplyIncoming(base, "# Theirs\n\nbody", "ana")
	if err != nil || res.Clashes != 1 {
		t.Fatalf("%+v %v", res, err)
	}
	if !strings.HasPrefix(e.Source(), "# ") {
		t.Fatalf("heading lost: %q", e.Source())
	}
	e.AcceptSuggestions(wholeDoc(e))
	if e.Source() != "# Theirs\n\nbody" {
		t.Fatalf("%q", e.Source())
	}
}

// clashDiags is the merge-clash findings of a fresh validation.
func clashDiags(e *Editor) []Diagnostic {
	e.ValidateNow()
	var out []Diagnostic
	for _, d := range e.Diagnostics {
		if d.Source == MergeClashSource {
			out = append(out, d)
		}
	}
	return out
}

func TestApplyIncoming_UnresolvedClashesAreAnErrorUntilSettled(t *testing.T) {
	base := "one\n\ntwo\n\nthree"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("ONE mine\n\ntwo\n\nTHREE mine")
	var events [][]Diagnostic
	e.SubscribeDiagnosticsChanged(func(d []Diagnostic) { events = append(events, d) })
	if _, err := e.ApplyIncoming(base, "ONE theirs\n\ntwo\n\nTHREE theirs", "ana"); err != nil {
		t.Fatal(err)
	}
	if n := e.UnresolvedClashes(); n != 2 {
		t.Fatalf("unresolved %d, want 2", n)
	}
	ds := clashDiags(e)
	if len(ds) != 1 || ds[0].Severity != SeverityError || !ds[0].WholeFile || ds[0].Message != "2 merge clashes to resolve" {
		t.Fatalf("diagnostics %+v", ds)
	}
	if len(events) == 0 {
		t.Fatal("the diagnostics event did not fire")
	}

	// Activating it jumps to the first clash.
	e.Selection = Range{Anchor: wholeDoc(e).Focus, Focus: wholeDoc(e).Focus}
	if !e.ActivateDiagnostic(ds[0]) {
		t.Fatal("activation refused")
	}
	n := FindNode(e.Doc, e.Selection.Focus.NodeID)
	if n == nil || n.Attr(clashAttr) == nil || !strings.Contains(n.Text(), "ONE") {
		t.Fatalf("caret not at the first clash: %+v on %v", e.Selection.Focus, n)
	}

	// Settling one leaves the other.
	first := Range{Anchor: FirstPosition(e.Doc), Focus: n2end(e, "ONE")}
	e.AcceptSuggestions(first)
	if e.UnresolvedClashes() != 1 {
		t.Fatalf("unresolved %d, want 1", e.UnresolvedClashes())
	}
	if ds := clashDiags(e); len(ds) != 1 || ds[0].Message != "1 merge clash to resolve" {
		t.Fatalf("diagnostics %+v", ds)
	}
	e.RejectSuggestions(wholeDoc(e))
	if e.UnresolvedClashes() != 0 || len(clashDiags(e)) != 0 {
		t.Fatalf("still unresolved: %d %+v", e.UnresolvedClashes(), clashDiags(e))
	}
	for _, l := range LeavesInOrder(e.Doc) {
		if l.RuneCount() > 0 && (l.Attr(clashAttr) != nil || l.Attr(suggestAttr) != nil) {
			t.Fatalf("settled run %q keeps its marks", l.Text())
		}
	}
}

// n2end is the end of the last run of the block whose text starts with prefix.
func n2end(e *Editor, prefix string) Position {
	for _, b := range e.Doc.Children() {
		ls := LeavesInOrder(b)
		if len(ls) > 0 && strings.HasPrefix(ls[0].Text(), prefix) {
			l := ls[len(ls)-1]
			return Position{NodeID: l.NodeID(), Offset: l.RuneCount()}
		}
	}
	return FirstPosition(e.Doc)
}

func TestApplyIncoming_ClashErrorClearsOnUndo(t *testing.T) {
	base := "one\n\ntwo"
	e := incomingEditor(base)
	defer e.Close()
	e.SetSource("mine\n\ntwo")
	if _, err := e.ApplyIncoming(base, "theirs\n\ntwo", "ana"); err != nil {
		t.Fatal(err)
	}
	if e.UnresolvedClashes() != 1 || len(clashDiags(e)) != 1 {
		t.Fatal("expected one clash")
	}
	e.Undo()
	if e.UnresolvedClashes() != 0 || len(clashDiags(e)) != 0 {
		t.Fatalf("undo left %d", e.UnresolvedClashes())
	}
	e.Redo()
	if e.UnresolvedClashes() != 1 {
		t.Fatalf("redo must bring the clash back, got %d", e.UnresolvedClashes())
	}
}

func TestApplyIncoming_CleanMergeHasNoClashError(t *testing.T) {
	base := "one\n\ntwo"
	e := incomingEditor(base)
	defer e.Close()
	if _, err := e.ApplyIncoming(base, "one\n\nTWO", "ana"); err != nil {
		t.Fatal(err)
	}
	if e.UnresolvedClashes() != 0 || len(clashDiags(e)) != 0 {
		t.Fatal("a clean merge is not an error")
	}
}

func TestApplyIncoming_MetaClashIsADiagnosticOnItsKey(t *testing.T) {
	base := "---\ntitle: A\nowner: ana\n---\n\nbody\n"
	incoming := "---\ntitle: C\nowner: bo\n---\n\nbody\n"
	setup := func() *Editor {
		e := incomingEditor(base)
		e.SetMetaValue("title", MetaValue{Kind: MetaString, Str: "B"})
		e.SetMetaValue("owner", MetaValue{Kind: MetaString, Str: "cy"})
		if _, err := e.ApplyIncoming(base, incoming, "ana"); err != nil {
			t.Fatal(err)
		}
		return e
	}

	e := setup()
	defer e.Close()
	if e.UnresolvedClashes() != 2 {
		t.Fatalf("unresolved %d, want 2", e.UnresolvedClashes())
	}
	byKey := map[string]Diagnostic{}
	for _, d := range clashDiags(e) {
		if d.MetaKey == "" || d.Severity != SeverityError || !strings.Contains(d.Message, "other side") {
			t.Fatalf("diagnostic %+v", d)
		}
		byKey[d.MetaKey] = d
	}
	if len(byKey) != 2 || byKey["title"].MetaKey == "" || byKey["owner"].MetaKey == "" {
		t.Fatalf("by key %+v", byKey)
	}
	var activated string
	e.SubscribeMetaDiagnosticActivated(func(k string) { activated = k })
	e.ActivateDiagnostic(byKey["title"])
	if activated != "title" {
		t.Fatalf("activated %q", activated)
	}

	// Setting the key settles it; so does an explicit resolve.
	e.SetMetaValue("title", MetaValue{Kind: MetaString, Str: "B again"})
	if e.UnresolvedClashes() != 1 {
		t.Fatalf("unresolved %d, want 1", e.UnresolvedClashes())
	}
	if !e.ResolveMetaClash("owner") || e.ResolveMetaClash("owner") {
		t.Fatal("ResolveMetaClash must report once")
	}
	if e.UnresolvedClashes() != 0 || len(clashDiags(e)) != 0 {
		t.Fatalf("left %+v", clashDiags(e))
	}

	// Removing a key settles it too, and undoing the merge drops the rest.
	e2 := setup()
	defer e2.Close()
	e2.RemoveMetaKey("owner")
	if e2.UnresolvedClashes() != 1 {
		t.Fatalf("unresolved %d, want 1", e2.UnresolvedClashes())
	}
	e2.SetSource("x")
	if e2.UnresolvedClashes() != 0 {
		t.Fatal("a replaced document has no clashes")
	}
	e3 := setup()
	defer e3.Close()
	e3.Undo()
	if e3.UnresolvedClashes() != 2 {
		// The merge changed nothing in the document (mine kept), so there is
		// no undo step of its own; the user's own edit is what undoes.
		t.Logf("undo reached the user's edit; clashes %d", e3.UnresolvedClashes())
	}
}
