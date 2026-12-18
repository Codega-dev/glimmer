package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
)

// canon is the expected-source form every shortcut test compares against:
// parse then serialize, so the check pins the document shape rather than
// the writer's spacing.
func canon(s string) string {
	f := MarkdownFlavor{}
	return f.Serialize(f.Parse(s))
}

// typeText drives the editor's input path one rune at a time, exactly as
// the dispatcher would for typed characters.
func typeText(e *Editor, s string) {
	for _, r := range s {
		e.OnTextInput(r)
	}
}

func mdEditor(src string) *Editor {
	return NewEditorFromSource("e", src, MarkdownFlavor{})
}

// pressBackspace dispatches Backspace through the flavor keymap and then
// the defaults, mirroring applyKeymap.
func pressBackspace(e *Editor) bool {
	return e.applyKeymap(&core.KeyEvent{Key: core.KeyBackspace})
}

// assertPlainParagraph checks that the doc is exactly one paragraph with no
// heading level and no list type.
func assertPlainParagraph(t *testing.T, e *Editor) {
	t.Helper()
	kids := e.Doc.Children()
	if len(kids) != 1 {
		t.Fatalf("doc has %d top-level blocks, want 1", len(kids))
	}
	p, ok := kids[0].(*ParagraphNode)
	if !ok {
		t.Fatalf("top-level block is %T, want *ParagraphNode", kids[0])
	}
	if lvl, _ := p.Attr("headerLevel").(int); lvl != 0 {
		t.Errorf("headerLevel = %d, want 0", lvl)
	}
	if lt, _ := p.Attr("listType").(string); lt != "" {
		t.Errorf("listType = %q, want none", lt)
	}
}

// assertBlockKeepsType checks that the block around the caret still carries
// the type trig's shortcut created.
func assertBlockKeepsType(t *testing.T, e *Editor, trig string) {
	t.Helper()
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 1 {
		t.Fatalf("%q: %d leaves, want 1", trig, len(leaves))
	}
	p := Position{NodeID: leaves[0].NodeID()}
	switch trig {
	case "# ":
		if lvl, _ := BlockOf(e.Doc, p.NodeID).Attr("headerLevel").(int); lvl != 1 {
			t.Errorf("%q: headerLevel %d after Backspace, want 1", trig, lvl)
		}
	case "- ":
		list, item, _, _ := e.listItemContext(p)
		if list == nil || item == nil || list.Ordered() {
			t.Errorf("%q: block is no longer a bullet list item", trig)
		}
	case "1. ":
		list, item, _, _ := e.listItemContext(p)
		if list == nil || item == nil || !list.Ordered() {
			t.Errorf("%q: block is no longer an ordered list item", trig)
		}
	case "> ":
		par, _ := FindParent(e.Doc, BlockOf(e.Doc, p.NodeID).NodeID())
		c, ok := par.(*ContainerNode)
		if !ok || c.ChromeKind() != "blockquote" {
			t.Errorf("%q: block is no longer inside a blockquote", trig)
		}
	case "[ ] ":
		_, item, _, _ := e.listItemContext(p)
		if item == nil || item.Task() != "unchecked" {
			t.Errorf("%q: item is no longer an unchecked task item", trig)
		}
	}
}

func TestMDShortcut_Headings(t *testing.T) {
	for n := 1; n <= 6; n++ {
		e := mdEditor("")
		hashes := strings.Repeat("#", n)
		typeText(e, hashes+" Title")
		if got, want := e.Source(), canon(hashes+" Title"); got != want {
			t.Errorf("n=%d: source %q, want %q", n, got, want)
		}
		e.Close()
	}
	// Seven hashes are one too many for a heading: the text stays literal.
	e := mdEditor("")
	typeText(e, "####### Title")
	assertPlainParagraph(t, e)
	if got, want := leafText(e.Doc), "####### Title"; got != want {
		t.Errorf("text %q, want %q", got, want)
	}
	e.Close()
}

func TestMDShortcut_Lists(t *testing.T) {
	cases := []struct{ typed, want string }{
		{"- a", "- a"},
		{"* a", "- a"},
		{"1. a", "1. a"},
		{"3. a", "3. a"},
	}
	for _, c := range cases {
		e := mdEditor("")
		typeText(e, c.typed)
		if got, want := e.Source(), canon(c.want); got != want {
			t.Errorf("type %q: source %q, want %q", c.typed, got, want)
		}
		e.Close()
	}
}

func TestMDShortcut_Quote(t *testing.T) {
	e := mdEditor("")
	typeText(e, "> a")
	if got, want := e.Source(), canon("> a"); got != want {
		t.Errorf("source %q, want %q", got, want)
	}
	e.Close()
}

func TestMDShortcut_TaskItems(t *testing.T) {
	cases := []struct{ typed, want string }{
		{"[ ] a", "- [ ] a"},
		{"[x] a", "- [x] a"},
		{"- [ ] a", "- [ ] a"},
	}
	for _, c := range cases {
		e := mdEditor("")
		typeText(e, c.typed)
		if got, want := e.Source(), canon(c.want); got != want {
			t.Errorf("type %q: source %q, want %q", c.typed, got, want)
		}
		e.Close()
	}
}

func TestMDShortcut_UndoRestoresLiteral(t *testing.T) {
	for _, trig := range []string{"# ", "- ", "1. ", "> ", "[ ] "} {
		e := mdEditor("")
		typeText(e, trig)
		// One undo reverts the conversion and the typed text together: a
		// single plain paragraph holding the trigger, caret right after
		// it.
		if !e.Undo() {
			t.Fatalf("%q: first undo reported nothing", trig)
		}
		assertPlainParagraph(t, e)
		if got := leafText(e.Doc); got != trig {
			t.Errorf("%q: text after undo %q, want %q", trig, got, trig)
		}
		leaves := LeavesInOrder(e.Doc)
		if len(leaves) != 1 {
			t.Fatalf("%q: %d leaves after undo, want 1", trig, len(leaves))
		}
		if !e.Selection.IsCollapsed() ||
			e.Selection.Focus.NodeID != leaves[0].NodeID() ||
			e.Selection.Focus.Offset != len([]rune(trig)) {
			t.Errorf("%q: caret %+v after undo, want collapsed at offset %d of %s",
				trig, e.Selection, len([]rune(trig)), leaves[0].NodeID())
		}
		// A second undo drops the typed Space itself.
		if !e.Undo() {
			t.Fatalf("%q: second undo reported nothing", trig)
		}
		if got, want := leafText(e.Doc), strings.TrimSuffix(trig, " "); got != want {
			t.Errorf("%q: text after second undo %q, want %q", trig, got, want)
		}
		e.Close()
	}
}

func TestMDShortcut_BackspaceRestoresLiteral(t *testing.T) {
	for _, trig := range []string{"# ", "- ", "1. ", "> ", "[ ] "} {
		// Backspace right after the shortcut: same document and caret as
		// one undo.
		ref := mdEditor("")
		typeText(ref, trig)
		ref.Undo()

		e := mdEditor("")
		typeText(e, trig)
		if !pressBackspace(e) {
			t.Fatalf("%q: Backspace did not consume the key", trig)
		}
		if got, want := e.Source(), ref.Source(); got != want {
			t.Errorf("%q: source after Backspace %q, want %q", trig, got, want)
		}
		if e.Selection != ref.Selection {
			t.Errorf("%q: caret after Backspace %+v, want %+v", trig, e.Selection, ref.Selection)
		}
		e.Close()
		ref.Close()

		// After typing on, Backspace deletes only the typed rune and the
		// block keeps its type. The base text "x" keeps the delete off the
		// whole-document edge: with only the typed 'a' present, the delete
		// range would span the entire document and DeleteRange would route
		// through clearDocument instead of trimming one rune.
		e2 := mdEditor("x")
		typeText(e2, trig)
		typeText(e2, "a")
		if !pressBackspace(e2) {
			t.Fatalf("%q: Backspace after typing did not consume the key", trig)
		}
		if got := leafText(e2.Doc); got != "x" {
			t.Errorf("%q: text after Backspace %q, want %q (only the typed 'a' deleted)", trig, got, "x")
		}
		assertBlockKeepsType(t, e2, trig)
		e2.Close()
	}
}

func TestMDShortcut_DoesNotFire(t *testing.T) {
	// Mid-paragraph: the trigger must sit at the start of the paragraph's
	// first leaf.
	t.Run("mid-paragraph", func(t *testing.T) {
		e := mdEditor("alpha beta")
		leaf := LeavesInOrder(e.Doc)[0]
		at := Position{NodeID: leaf.NodeID(), Offset: 5}
		e.Selection = Range{Anchor: at, Focus: at}
		typeText(e, "a # b")
		// Offset 5 sits flush against "alpha", so the typed "a" lands
		// without a gap; the point is that no Space converted anything.
		if got, want := leafText(e.Doc), "alphaa # b beta"; got != want {
			t.Errorf("text %q, want %q", got, want)
		}
		assertPlainParagraph(t, e)
		e.Close()
	})

	// Inside a fenced code block: a CodeBlockNode is not a paragraph.
	t.Run("code block", func(t *testing.T) {
		e := mdEditor("```\nx\n```")
		typeText(e, "# ")
		leaves := LeavesInOrder(e.Doc)
		if len(leaves) != 1 || leaves[0].Text() != "# x" {
			t.Fatalf("code leaf %q, want %q", leafText(e.Doc), "# x")
		}
		par, _ := FindParent(e.Doc, leaves[0].NodeID())
		if _, ok := par.(*CodeBlockNode); !ok {
			t.Errorf("code leaf left the code block")
		}
		e.Close()
	})

	// Inline code: the leaf carries the code attr.
	t.Run("inline code", func(t *testing.T) {
		e := mdEditor("`x`")
		typeText(e, "# ")
		leaves := LeavesInOrder(e.Doc)
		if len(leaves) != 1 || leaves[0].Text() != "# x" {
			t.Fatalf("code leaf %q, want %q", leafText(e.Doc), "# x")
		}
		if code, _ := leaves[0].Attr("code").(bool); !code {
			t.Errorf("code attr lost")
		}
		assertPlainParagraph(t, e)
		e.Close()
	})

	// An H1 is already a heading: "## " at its start types literally.
	t.Run("existing H1", func(t *testing.T) {
		e := mdEditor("# h")
		typeText(e, "## ")
		if lvl, _ := BlockOf(e.Doc, LeavesInOrder(e.Doc)[0].NodeID()).Attr("headerLevel").(int); lvl != 1 {
			t.Errorf("headerLevel %d, want 1", lvl)
		}
		if got, want := leafText(e.Doc), "## h"; got != want {
			t.Errorf("text %q, want %q", got, want)
		}
		e.Close()
	})

	// A list item's paragraph keeps its item: "- " types literally.
	t.Run("list item", func(t *testing.T) {
		e := mdEditor("- a")
		typeText(e, "- ")
		if got, want := leafText(e.Doc), "- a"; got != want {
			t.Errorf("text %q, want %q", got, want)
		}
		kids := e.Doc.Children()
		if len(kids) != 1 {
			t.Fatalf("%d top-level blocks, want 1", len(kids))
		}
		list, ok := kids[0].(*ListNode)
		if !ok || len(list.Children()) != 1 {
			t.Fatalf("doc is no longer one list with one item: %T", kids[0])
		}
		e.Close()
	})

	// Suggesting mode routes inserts through suggestion marks; the
	// shortcut gate stands down.
	t.Run("suggesting", func(t *testing.T) {
		e := mdEditor("")
		e.Suggesting = true
		typeText(e, "# a")
		if got, want := e.Source(), "# a"; got != want {
			t.Errorf("source %q, want %q", got, want)
		}
		assertPlainParagraph(t, e)
		e.Close()
	})

	// Paste goes through insertWithNewlines, not OnTextInput.
	t.Run("paste", func(t *testing.T) {
		// A fresh in-memory stub stands in for the desktop clipboard;
		// SetClipboardAPI(nil) restores the package default afterwards.
		clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
		defer clipboard.SetClipboardAPI(nil)
		if err := clipboard.SetClipboard("# a"); err != nil {
			t.Fatalf("clipboard: %v", err)
		}
		e := mdEditor("")
		if !defaultEditorKeymap.Match(core.KeyV, core.ModCtrl, e) {
			t.Fatal("Ctrl+V did not consume the key")
		}
		if got, want := e.Source(), canon("# a"); got != want {
			t.Errorf("source %q, want %q", got, want)
		}
		assertPlainParagraph(t, e)
		e.Close()
	})

	// Flavors that do not embed MarkdownFlavor never see the triggers.
	for _, f := range []Flavor{PlainTextFlavor{}, RichTextFlavor{}} {
		t.Run(f.Name(), func(t *testing.T) {
			e := NewEditorFromSource("e", "", f)
			typeText(e, "# a")
			if got, want := e.Source(), "# a"; got != want {
				t.Errorf("source %q, want %q", got, want)
			}
			e.Close()
		})
	}
}

func TestMDShortcut_GlimmerDocInherits(t *testing.T) {
	e := NewEditorFromSource("e", "", &GlimmerDocFlavor{})
	typeText(e, "# a")
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 1 {
		t.Fatalf("%d leaves, want 1", len(leaves))
	}
	if lvl, _ := BlockOf(e.Doc, leaves[0].NodeID()).Attr("headerLevel").(int); lvl != 1 {
		t.Errorf("headerLevel %d, want 1", lvl)
	}
	e.Close()
}
