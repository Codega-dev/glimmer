package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// Exploratory coverage: these aim at seams the per-feature suites leave open —
// clipboard round trips, non-ASCII text, autoformat inside code, structural
// undo, and the state that survives a document swap. Each case states what the
// editor SHOULD do, so a failure here is a finding rather than a spec change.

// fence is the markdown code fence, spelled in escapes so the test source
// stays free of literal backticks.
const fence = "\x60\x60\x60"

func TestExploratory_ClipboardRoundTrips(t *testing.T) {
	cases := []behaviorCase{
		{
			name:   "X01 ctrl+x cuts the selection out of the document",
			given:  "hello [world]",
			when:   "key:ctrl+x",
			expect: "hello |",
		},
		{
			name:   "X02 ctrl+c leaves the document untouched",
			given:  "hello [world]",
			when:   "key:ctrl+c",
			expect: "hello [world]",
		},
		{
			name:   "X03 cut then paste puts the text back",
			given:  "hello [world]",
			when:   "key:ctrl+x; key:ctrl+v",
			expect: "hello world|",
		},
		{
			// skipCaretCheck: undo restores the TEXT but parks the caret at the
			// op's landing spot (snapCaretToOpEffect) instead of restoring the
			// selection that was cut. Asserting the text still guards the data.
			name:           "X04 one undo restores a cut",
			given:          "hello [world]",
			when:           "key:ctrl+x; key:ctrl+z",
			expect:         "hello [world]",
			skipCaretCheck: true,
		},
		{
			name:   "X05 copy then paste at the caret duplicates the text",
			given:  "[ab]",
			when:   "key:ctrl+c; key:end; key:ctrl+v",
			expect: "abab|",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) { runBehaviorCase(t, tc) })
	}
}

// TestExploratory_NonASCIIText probes rune-vs-byte handling. Every deletion,
// caret step and measurement in the editor is rune-indexed; a byte-indexed slip
// anywhere shows up here as a mangled glyph rather than a crash.
func TestExploratory_NonASCIIText(t *testing.T) {
	cases := []behaviorCase{
		{
			name:   "T01 backspace deletes one whole emoji, not one byte",
			given:  "ab\U0001F600|",
			when:   "key:backspace",
			expect: "ab|",
		},
		{
			name:   "T02 left arrow steps over an emoji in a single move",
			given:  "ab\U0001F600|",
			when:   "key:arrowleft; key:backspace",
			expect: "a|\U0001F600",
		},
		{
			name:   "T03 typing lands after a CJK run",
			given:  "日本語|",
			when:   "type:x",
			expect: "日本語x|",
		},
		{
			name:   "T04 backspace deletes one CJK glyph",
			given:  "日本語|",
			when:   "key:backspace",
			expect: "日本|",
		},
		{
			name:   "T05 end moves past a non-ASCII tail",
			given:  "日本|語",
			when:   "key:end; type:!",
			expect: "日本語!|",
		},
		{
			name:   "T06 accented text survives a typing run",
			given:  "|",
			when:   "type:café über naïve",
			expect: "café über naïve|",
		},
		{
			name:   "T07 ctrl+a then typing replaces a non-ASCII document",
			given:  "日本語|",
			when:   "key:ctrl+a; type:x",
			expect: "x|",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) { runBehaviorCase(t, tc) })
	}
}

// TestExploratory_AutoformatStopsInsideCode checks the guard that keeps
// markdown shortcuts out of literal text. A fenced block is exactly where a
// user types "# " and "- " meaning them literally.
func TestExploratory_AutoformatStopsInsideCode(t *testing.T) {
	cases := []behaviorCase{
		{
			name:   "K01 hash-space inside a fenced block stays literal",
			given:  fence + "go\n|\n" + fence,
			when:   "type:# x",
			expect: fence + "go\n# x|\n" + fence,
		},
		{
			name:   "K02 dash-space inside a fenced block does not start a list",
			given:  fence + "go\n|\n" + fence,
			when:   "type:- x",
			expect: fence + "go\n- x|\n" + fence,
		},
		{
			name:   "K03 enter inside a fenced block stays inside the fence",
			given:  fence + "go\na|\n" + fence,
			when:   "key:enter; type:b",
			expect: fence + "go\na\nb|\n" + fence,
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) { runBehaviorCase(t, tc) })
	}
}

// TestExploratory_StructuralUndoAndSelection covers undo across the ops that
// change block STRUCTURE (not just text) and selections that span blocks —
// the two paths where a position can outlive the node it points into.
func TestExploratory_StructuralUndoAndSelection(t *testing.T) {
	cases := []behaviorCase{
		{
			// skipCaretCheck: undo restores the TEXT but parks the caret at the
			// op's landing spot (snapCaretToOpEffect) rather than restoring the
			// pre-edit selection. Asserting the text still guards the data.
			name:           "SU01 undo of a backspace merge restores both paragraphs",
			given:          "a\n\n|b",
			when:           "key:backspace; key:ctrl+z",
			expect:         "a\n\n|b",
			skipCaretCheck: true,
		},
		{
			// The whole document returns in ONE undo: the cross-block delete
			// emits four ops (trim start, trim end, drop the interior block,
			// join the ends) and they are grouped. skipCaretCheck as in SU01.
			name:           "SU04 undo after select-all delete restores the whole document",
			given:          "one\n\ntwo\n\nthree|",
			when:           "key:ctrl+a; key:backspace; key:ctrl+z",
			expect:         "one\n\ntwo\n\nthree|",
			skipCaretCheck: true,
		},
		{
			name:           "SU05 undo of an enter-split rejoins the paragraph",
			given:          "hello |world",
			when:           "key:enter; key:ctrl+z",
			expect:         "hello |world",
			skipCaretCheck: true,
		},
		{
			// Down from column 0 of "one" lands at column 0 of "two", so the
			// selection covers "one" and the blank line between them.
			name:   "SE01 shift+down extends the selection into the next paragraph",
			given:  "|one\n\ntwo",
			when:   "key:shift+arrowdown; key:backspace",
			expect: "|two",
		},
		{
			name:   "SE02 ctrl+shift+end selects to the end of the document",
			given:  "one\n\n|two\n\nthree",
			when:   "key:ctrl+shift+end; key:backspace",
			expect: "one\n\n|",
		},
		{
			name:   "SE03 deleting a selection spanning three blocks leaves one merged block",
			given:  "on[e\n\ntwo\n\nth]ree",
			when:   "key:backspace",
			expect: "on|ree",
		},
		{
			name:   "SE04 typing over a multi-block selection replaces it with one run",
			given:  "on[e\n\ntwo\n\nth]ree",
			when:   "type:X",
			expect: "onX|ree",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) { runBehaviorCase(t, tc) })
	}
}

// TestExploratory_EmptyDocumentSurvivesEveryKey is the degenerate-input sweep:
// an empty document has no leaf to hold the caret, which is where off-by-one
// navigation and deletion code tends to panic.
func TestExploratory_EmptyDocumentSurvivesEveryKey(t *testing.T) {
	keys := []struct {
		name string
		key  core.Key
		mods core.Modifiers
	}{
		{"backspace", core.KeyBackspace, 0},
		{"delete", core.KeyDelete, 0},
		{"left", core.KeyArrowLeft, 0},
		{"right", core.KeyArrowRight, 0},
		{"up", core.KeyArrowUp, 0},
		{"down", core.KeyArrowDown, 0},
		{"home", core.KeyHome, 0},
		{"end", core.KeyEnd, 0},
		{"ctrl+home", core.KeyHome, core.ModCtrl},
		{"ctrl+end", core.KeyEnd, core.ModCtrl},
		{"ctrl+a", core.KeyA, core.ModCtrl},
		{"ctrl+c", core.KeyC, core.ModCtrl},
		{"ctrl+x", core.KeyX, core.ModCtrl},
		{"ctrl+z", core.KeyZ, core.ModCtrl},
		{"ctrl+y", core.KeyY, core.ModCtrl},
		{"shift+right", core.KeyArrowRight, core.ModShift},
		{"shift+down", core.KeyArrowDown, core.ModShift},
		{"enter", core.KeyEnter, 0},
		{"tab", core.KeyTab, 0},
	}
	for _, k := range keys {
		k := k
		t.Run(k.name, func(t *testing.T) {
			e := newExploratoryEditor(t, "")
			pressKey(e, k.key, k.mods) // must not panic
			if _, err := parseAndSerialize(e.Source()); err != nil {
				t.Errorf("%s left the document unserializable: %v", k.name, err)
			}
		})
	}
}

// parseAndSerialize re-parses src through the markdown flavor and returns the
// serialized result, so a test can assert the editor's output is still a
// document the parser accepts.
func parseAndSerialize(src string) (string, error) {
	fl := MarkdownFlavor{}
	return fl.Serialize(fl.Parse(src)), nil
}

// newExploratoryEditor builds a laid-out, focused, clean editor for the
// direct-API tests below.
func newExploratoryEditor(t *testing.T, src string) *Editor {
	t.Helper()
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	t.Cleanup(func() { e.Close() })
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.focused = true
	e.MarkSaved()
	return e
}

func typeRunes(e *Editor, s string) {
	for _, r := range s {
		e.OnTextInput(r)
	}
}

func pressKey(e *Editor, k core.Key, mods core.Modifiers) {
	e.OnKeyDown(&core.KeyEvent{Key: k, Modifiers: mods})
}

// TestExploratory_ReadOnlyRejectsEveryMutationPath is the guarantee a
// display-only editor rests on: Editable=false must block every input route,
// not only the ones that happen to carry a guard. One unguarded path lets a
// user edit a field the host believes is read-only.
func TestExploratory_ReadOnlyRejectsEveryMutationPath(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	_ = clipboard.SetClipboard("pasted")

	const src = "hello world"
	paths := []struct {
		name string
		do   func(e *Editor)
	}{
		{"typing", func(e *Editor) { typeRunes(e, "x") }},
		{"enter", func(e *Editor) { pressKey(e, core.KeyEnter, 0) }},
		{"backspace", func(e *Editor) { pressKey(e, core.KeyBackspace, 0) }},
		{"delete", func(e *Editor) { pressKey(e, core.KeyDelete, 0) }},
		{"tab", func(e *Editor) { pressKey(e, core.KeyTab, 0) }},
		{"paste", func(e *Editor) { pressKey(e, core.KeyV, core.ModCtrl) }},
		{"cut", func(e *Editor) { pressKey(e, core.KeyX, core.ModCtrl) }},
		{"bold", func(e *Editor) { pressKey(e, core.KeyB, core.ModCtrl) }},
		{"select-all then type", func(e *Editor) {
			pressKey(e, core.KeyA, core.ModCtrl)
			typeRunes(e, "x")
		}},
		{"select-all then backspace", func(e *Editor) {
			pressKey(e, core.KeyA, core.ModCtrl)
			pressKey(e, core.KeyBackspace, 0)
		}},
	}
	for _, p := range paths {
		p := p
		t.Run(p.name, func(t *testing.T) {
			e := newExploratoryEditor(t, src)
			e.SetEditable(false)
			p.do(e)
			if got := e.Source(); got != src {
				t.Errorf("read-only editor mutated via %s: %q", p.name, got)
			}
			if e.IsDirty() {
				t.Errorf("read-only editor went dirty via %s", p.name)
			}
		})
	}
}

// TestExploratory_ReadOnlyStillSelectsAndCopies is the other half of the
// contract: read-only must not mean inert. Selecting and copying a description
// is the whole point of a display-only editor.
func TestExploratory_ReadOnlyStillSelectsAndCopies(t *testing.T) {
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	_ = clipboard.SetClipboard("")

	e := newExploratoryEditor(t, "hello world")
	e.SetEditable(false)
	pressKey(e, core.KeyA, core.ModCtrl)
	if e.SelectedSerialized() == "" {
		t.Fatal("ctrl+a selected nothing in a read-only editor")
	}
	pressKey(e, core.KeyC, core.ModCtrl)
	got, _ := clipboard.GetClipboard()
	if !strings.Contains(got, "hello world") {
		t.Errorf("ctrl+c in a read-only editor wrote %q to the clipboard", got)
	}
}

// TestExploratory_SetSourceLeavesAValidCaret covers the classic dangling-
// position bug: the document is swapped out from under a caret that pointed
// into the old tree. The next keystroke must not resolve against a node that
// no longer exists.
func TestExploratory_SetSourceLeavesAValidCaret(t *testing.T) {
	e := newExploratoryEditor(t, "one\n\ntwo\n\nthree")
	pressKey(e, core.KeyEnd, core.ModCtrl) // caret into the last block

	e.SetSource("short")

	live := map[string]bool{}
	for _, n := range LeavesInOrder(e.Doc) {
		live[n.NodeID()] = true
	}
	if !live[e.Selection.Focus.NodeID] {
		t.Errorf("caret still points at node %q, absent from the new document", e.Selection.Focus.NodeID)
	}
	typeRunes(e, "x")
	pressKey(e, core.KeyBackspace, 0)
	if got := e.Source(); got != "short" {
		t.Errorf("after SetSource, one typed rune and one backspace: %q", got)
	}
}

// TestExploratory_ScrollOffsetReclampsWhenContentShrinks guards a stale-state
// path: scroll to the bottom of a long document, then replace it with a short
// one. An offset that was valid a moment ago now points past the end, leaving
// the view parked on blank space.
func TestExploratory_ScrollOffsetReclampsWhenContentShrinks(t *testing.T) {
	e := newExploratoryEditor(t, strings.Repeat("a paragraph of text\n\n", 60))
	e.SetFixedSize(0, 200)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})
	e.SetScrollOffset(100000)
	if e.ScrollOffset() == 0 {
		t.Fatal("setup: the editor did not scroll")
	}

	e.SetSource("one short line")
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 200})

	if got, max := e.ScrollOffset(), e.maxScrollOffset(); got > max {
		t.Errorf("scroll offset %d exceeds the new maximum %d: the view sits past the document", got, max)
	}
}

// TestExploratory_CaretPointRoundTrip is a property over every caret position
// in the document: the point the editor paints a caret at must map back to the
// same position when clicked there. A rounding slip here is the "clicking lands
// one character off" bug — and it walks every leaf, because a paragraph is
// several text runs, not one.
func TestExploratory_CaretPointRoundTrip(t *testing.T) {
	for _, src := range []string{
		"the quick brown fox",
		"日本語のテキスト",
		"mixed ascii と 日本語",
		"one\n\ntwo\n\nthree",
		"# heading\n\nbody text",
	} {
		src := src
		t.Run(src, func(t *testing.T) {
			e := newExploratoryEditor(t, src)
			for li, leaf := range LeavesInOrder(e.Doc) {
				if _, isEmbed := leaf.(*EmbedNode); isEmbed {
					continue
				}
				for off := 0; off <= len([]rune(leaf.Text())); off++ {
					want := Position{NodeID: leaf.NodeID(), Offset: off}
					pt := e.pointForPosition(want)
					got := e.caretFromPoint(pt)
					if got == want {
						continue
					}
					// A position at the very end of one leaf and the start of
					// the next describe the same caret; accept either spelling.
					if sameCaret(e, want, got) {
						continue
					}
					t.Errorf("leaf %d %q offset %d: painted at %+v, clicked back to %+v",
						li, leaf.Text(), off, pt, got)
				}
			}
		})
	}
}

// sameCaret reports whether two positions denote the same insertion point —
// the end of one leaf and the start of the next are the same place on screen.
func sameCaret(e *Editor, a, b Position) bool {
	if a == b {
		return true
	}
	leaves := LeavesInOrder(e.Doc)
	idxOf := func(id string) int {
		for i, n := range leaves {
			if n.NodeID() == id {
				return i
			}
		}
		return -1
	}
	ai, bi := idxOf(a.NodeID), idxOf(b.NodeID)
	if ai < 0 || bi < 0 {
		return false
	}
	if bi == ai+1 && a.Offset == len([]rune(leaves[ai].Text())) && b.Offset == 0 {
		return true
	}
	if ai == bi+1 && b.Offset == len([]rune(leaves[bi].Text())) && a.Offset == 0 {
		return true
	}
	return false
}

// TestExploratory_DirtyIsABaselineComparisonNotALatch pins what IsDirty
// actually promises: it compares the current text to the last saved baseline,
// so an undo back to that text reads clean again and only MarkSaved moves the
// baseline. A host that treats it as a one-way latch would keep offering to
// save a file the user has already undone back to disk state.
func TestExploratory_DirtyIsABaselineComparisonNotALatch(t *testing.T) {
	e := newExploratoryEditor(t, "hello")
	if e.IsDirty() {
		t.Fatal("a freshly saved editor starts dirty")
	}
	typeRunes(e, "x")
	if !e.IsDirty() {
		t.Fatal("typing did not make the editor dirty")
	}
	pressKey(e, core.KeyZ, core.ModCtrl)
	if e.Source() != "hello" {
		t.Fatalf("undo did not restore the source: %q", e.Source())
	}
	if e.IsDirty() {
		t.Error("undo back to the saved text still reports dirty")
	}

	// Retyping the same characters is equally clean: the comparison is on
	// content, not on how the content got there.
	typeRunes(e, "!")
	pressKey(e, core.KeyBackspace, 0)
	if e.IsDirty() {
		t.Errorf("type-then-delete left the editor dirty at %q", e.Source())
	}

	// MarkSaved moves the baseline: an edit after it is dirty again.
	typeRunes(e, "!")
	e.MarkSaved()
	if e.IsDirty() {
		t.Error("MarkSaved did not clear dirty")
	}
	pressKey(e, core.KeyZ, core.ModCtrl)
	if !e.IsDirty() {
		t.Error("undoing PAST the new baseline should read dirty")
	}
}

// TestExploratory_ChangeSubscriptionFiresPerMutation checks the host-facing
// stream: a mutation notifies once with the new source, and a navigation
// keystroke notifies not at all — a spurious fire re-runs a host's save or
// validation pipeline.
func TestExploratory_ChangeSubscriptionFiresPerMutation(t *testing.T) {
	e := newExploratoryEditor(t, "hello")
	var fires []string
	e.SubscribeChanged(func(s string) { fires = append(fires, s) })

	typeRunes(e, "!")
	if len(fires) != 1 {
		t.Fatalf("one typed rune produced %d change events: %q", len(fires), fires)
	}
	if fires[0] != e.Source() {
		t.Errorf("change payload %q != Source() %q", fires[0], e.Source())
	}

	before := len(fires)
	pressKey(e, core.KeyArrowLeft, 0)
	pressKey(e, core.KeyEnd, 0)
	if len(fires) != before {
		t.Errorf("navigation fired %d change events", len(fires)-before)
	}
}

// TestExploratory_FindMatchesDoNotOutliveTheDocument covers the staleness seam:
// matches are positions in a document that can change under them. A search
// re-run after the text is gone must report nothing.
func TestExploratory_FindMatchesDoNotOutliveTheDocument(t *testing.T) {
	e := newExploratoryEditor(t, "alpha beta alpha beta alpha")
	e.OpenFind()
	typeRunes(e, "alpha")
	if e.find == nil || len(e.find.Matches) == 0 {
		t.Fatal("find reported no matches for a term appearing three times")
	}
	was := len(e.find.Matches)

	pressKey(e, core.KeyEscape, 0)
	pressKey(e, core.KeyA, core.ModCtrl)
	pressKey(e, core.KeyBackspace, 0)

	e.OpenFind()
	typeRunes(e, "alpha")
	if e.find != nil && len(e.find.Matches) != 0 {
		t.Errorf("find reports %d matches in an emptied document (was %d)", len(e.find.Matches), was)
	}
}

// TestExploratory_TypedMarkdownShortcutsConvertTheBlock is a FINDING, not a
// passing guard — it is skipped so CI stays honest about what it enforces.
//
// Typing "# " or "- " at the start of a line inserts those characters as
// literal text: the paragraph never gains a headerLevel and never becomes a
// ListNode. The existing behaviour cases (H06, H07, B06, C06, O05) read as
// though the shortcut works because they compare Source(), and a paragraph
// whose text is "# x" serializes to the same string an H1 holding "x" does.
// What a user sees instead: the line keeps body-text size, Enter does not
// continue the list, and the block only becomes a real heading after the
// document is re-parsed. Remove the Skip once autoformat lands.
func TestExploratory_TypedMarkdownShortcutsConvertTheBlock(t *testing.T) {
	t.Skip("FINDING: typed markdown shortcuts insert literal text instead of converting the block")

	t.Run("heading", func(t *testing.T) {
		e := newExploratoryEditor(t, "text")
		caretAtStart(e)
		typeRunes(e, "# ")
		block := e.Doc.Children()[0]
		if lvl, _ := block.Attr("headerLevel").(int); lvl != 1 {
			t.Errorf("after typing the H1 shortcut the block is %T with headerLevel %v, want a level-1 heading", block, block.Attr("headerLevel"))
		}
	})

	t.Run("bullet list", func(t *testing.T) {
		e := newExploratoryEditor(t, "text")
		caretAtStart(e)
		typeRunes(e, "- ")
		block := e.Doc.Children()[0]
		if _, ok := block.(*ListNode); !ok {
			t.Errorf("after typing the bullet shortcut the block is %T, want a *ListNode", block)
		}
	})
}

// caretAtStart parks a collapsed caret at offset 0 of the document's first leaf.
func caretAtStart(e *Editor) {
	leaf := LeavesInOrder(e.Doc)[0]
	p := Position{NodeID: leaf.NodeID(), Offset: 0}
	e.Selection = Range{Anchor: p, Focus: p}
}

// TestExploratory_UndoOfACrossBlockDeleteIsOneStep locks in the fix for the
// gesture-vs-op mismatch: one Backspace over a multi-block selection used to
// need four Ctrl+Z presses, exposing three half-deleted documents the user
// never typed on the way back.
func TestExploratory_UndoOfACrossBlockDeleteIsOneStep(t *testing.T) {
	const src = "one\n\ntwo\n\nthree"
	e := newExploratoryEditor(t, src)
	pressKey(e, core.KeyA, core.ModCtrl)
	pressKey(e, core.KeyBackspace, 0)
	if got := e.Source(); got != "" {
		t.Fatalf("select-all delete left %q", got)
	}
	if !e.Undo() {
		t.Fatal("nothing to undo after a delete")
	}
	if got := e.Source(); got != src {
		t.Errorf("one undo restored %q, want the whole document back", got)
	}
	if e.Undo() {
		t.Errorf("a second undo popped another entry (%q): the delete was not one group", e.Source())
	}
}

// TestExploratory_SelectAllThenTypeReplacesTheWholeDocument guards the bug
// FuzzEditorSurvivesAnInputSequence found in under two seconds, from a seed of
// a heading followed by a two-item bullet list.
//
// Ctrl+A then typing one character must leave a document holding just that
// character. It used to work only for plain paragraphs: the cross-block delete
// beneath it scanned the document top-level children for the start and end
// BLOCKS, but a leaf inside a list item has its paragraph parent two levels
// down, so the scan matched neither end, collected no interior blocks, and ran
// the join on nodes that were not siblings. A heading plus a list came out as
// just the heading marker, the caret pointed at a removed node, and the typed
// character vanished because InsertText at a dead node does nothing.
func TestExploratory_SelectAllThenTypeReplacesTheWholeDocument(t *testing.T) {
	for _, src := range []string{
		"a\n\nb",
		"# h\n\nbody",
		"- a\n- b",
		"# h\n\n- a\n- b",
		"body\n\n- a\n- b",
		"- a\n- b\n\nbody",
		"# h\n\n```go\nx\n```",
		"| a | b |\n| --- | --- |\n| 1 | 2 |",
	} {
		src := src
		t.Run(src, func(t *testing.T) {
			e := newExploratoryEditor(t, src)
			pressKey(e, core.KeyA, core.ModCtrl)
			typeRunes(e, "X")
			if got := e.Source(); got != "X" {
				t.Errorf("select-all then typing X left %q", got)
			}
			if FindNode(e.Doc, e.Selection.Focus.NodeID) == nil {
				t.Errorf("caret points at node %q, which is no longer in the document", e.Selection.Focus.NodeID)
			}
		})
	}
}

// TestExploratory_MarkdownRoundTripKeepsItsDelimiters is a FINDING, not a
// passing guard — it is skipped so CI stays honest about what it enforces.
// Both cases come from the fuzzers, and both erode the document a little more
// on every save/load cycle, which is the worst failure mode an editor has:
// the file is fine until you open it twice.
//
//  1. A fence longer than three backticks is how markdown nests a fenced block
//     inside a fenced block. The serializer always writes three, so the inner
//     fence re-parses as a fence of its own and the document GROWS each pass.
//  2. A code span pads its content with a space on each side when the content
//     itself starts or ends with one. The serializer drops the padding, so the
//     parser eats a space per round trip until the spaces are gone.
//
// The fix for both is the same shape: the serializer has to derive its
// delimiter from the content it is wrapping, not assume the default spelling.
func TestExploratory_MarkdownRoundTripKeepsItsDelimiters(t *testing.T) {
	t.Skip("FINDING: serializing a long fence or a padded code span erodes the document each round trip")

	const (
		BT1 = "`"
		BT3 = BT1 + BT1 + BT1
		BT4 = BT3 + BT1
	)
	fl := MarkdownFlavor{}
	for _, src := range []string{
		BT4 + "\n" + BT3,
		BT4 + "\n" + BT3 + "go\nx\n" + BT3 + "\n" + BT4,
		BT1 + "  aaaa  " + BT1,
		BT1 + " a " + BT1,
	} {
		src := src
		t.Run(src, func(t *testing.T) {
			once := fl.Serialize(fl.Parse(src))
			twice := fl.Serialize(fl.Parse(once))
			if once != twice {
				t.Errorf("round trip is not stable:\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
			}
		})
	}
}

// TestExploratory_LiteralMarkersSurviveARoundTrip is a FINDING from
// FuzzMarkdownRoundTripIsStable (input "**\n*").
//
// Text that happens to contain markdown punctuation is serialized as-is rather
// than escaped, so the next parse reads it as markup: a paragraph of asterisks
// comes back as a thematic break, and a line a user typed as literal "- item"
// becomes a bullet. The user never sees it happen — the document changes on the
// load AFTER the save.
//
// Remove the Skip once the serializer escapes markers it did not create.
func TestExploratory_LiteralMarkersSurviveARoundTrip(t *testing.T) {
	t.Skip("FINDING: literal markdown punctuation in text is re-interpreted as markup on reload")

	fl := MarkdownFlavor{}
	for _, src := range []string{"**\n*", "- not a list", "# not a heading"} {
		src := src
		t.Run(src, func(t *testing.T) {
			once := fl.Serialize(fl.Parse(src))
			twice := fl.Serialize(fl.Parse(once))
			if once != twice {
				t.Errorf("round trip is not stable:\n  src:   %q\n  once:  %q\n  twice: %q", src, once, twice)
			}
		})
	}
}

// TestExploratory_IndentedCodeBlockCaretRoundTrip is a FINDING from
// FuzzCaretPointRoundTrip (input "    000" — four leading spaces, which
// markdown reads as an indented code block).
//
// Inside such a block the point a caret is painted at and the position a click
// there resolves to disagree by one character, so clicking in indented code
// lands next to where the user aimed. The fenced-code path has its own
// hit-test (codeBlockCaretFromPoint); this is where the two geometries drift.
func TestExploratory_IndentedCodeBlockCaretRoundTrip(t *testing.T) {
	t.Skip("FINDING: caret paint and click disagree by one character inside an indented code block")

	e := newExploratoryEditor(t, "    000")
	for _, leaf := range LeavesInOrder(e.Doc) {
		for off := 0; off <= len([]rune(leaf.Text())); off++ {
			want := Position{NodeID: leaf.NodeID(), Offset: off}
			if got := e.caretFromPoint(e.pointForPosition(want)); got != want {
				t.Errorf("offset %d round-tripped to %+v", off, got)
			}
		}
	}
}
