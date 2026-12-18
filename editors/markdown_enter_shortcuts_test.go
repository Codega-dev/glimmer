package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// pressEnter dispatches Enter through the flavor keymap and then the
// defaults, mirroring applyKeymap.
func pressEnter(e *Editor) bool {
	return e.applyKeymap(&core.KeyEvent{Key: core.KeyEnter})
}

// hasBlockOfKind reports whether any node in the subtree satisfies want.
func hasBlockOfKind(n Node, want func(Node) bool) bool {
	if want(n) {
		return true
	}
	for _, ch := range n.Children() {
		if hasBlockOfKind(ch, want) {
			return true
		}
	}
	return false
}

// hasCodeOrRule reports whether the document holds a code block or a
// thematic break anywhere in its tree.
func hasCodeOrRule(n Node) bool {
	return hasBlockOfKind(n, func(x Node) bool {
		switch x.(type) {
		case *CodeBlockNode, *ThematicBreakNode:
			return true
		}
		return false
	})
}

// assertLiteralRestored checks that a shortcut conversion was undone: one
// paragraph holding the literal with the caret at its end.
func assertLiteralRestored(t *testing.T, e *Editor, literal string) {
	t.Helper()
	kids := e.Doc.Children()
	if len(kids) != 1 {
		t.Fatalf("doc has %d top-level blocks, want 1", len(kids))
	}
	if _, ok := kids[0].(*ParagraphNode); !ok {
		t.Fatalf("top-level block is %T, want *ParagraphNode", kids[0])
	}
	leaves := LeavesInOrder(e.Doc)
	if len(leaves) != 1 {
		t.Fatalf("%d leaves, want 1", len(leaves))
	}
	if got := leaves[0].Text(); got != literal {
		t.Errorf("text after restore %q, want %q", got, literal)
	}
	end := len([]rune(literal))
	if !e.Selection.IsCollapsed() ||
		e.Selection.Focus.NodeID != leaves[0].NodeID() ||
		e.Selection.Focus.Offset != end {
		t.Errorf("caret %+v after restore, want collapsed at offset %d of %s",
			e.Selection, end, leaves[0].NodeID())
	}
}

func TestMDEnterShortcut_CodeFence(t *testing.T) {
	e := mdEditor("")
	defer e.Close()
	typeText(e, "```go")
	if !pressEnter(e) {
		t.Fatal("Enter did not consume the key")
	}
	kids := e.Doc.Children()
	if len(kids) != 1 {
		t.Fatalf("doc has %d top-level blocks, want 1", len(kids))
	}
	cb, ok := kids[0].(*CodeBlockNode)
	if !ok {
		t.Fatalf("top-level block is %T, want *CodeBlockNode", kids[0])
	}
	if cb.Info() != "go" {
		t.Errorf("Info() = %q, want %q", cb.Info(), "go")
	}
	leaves := LeavesInOrder(cb)
	if len(leaves) != 1 {
		t.Fatalf("code block has %d leaves, want 1", len(leaves))
	}
	if e.Selection.Focus.NodeID != leaves[0].NodeID() || e.Selection.Focus.Offset != 0 {
		t.Errorf("caret %+v, want offset 0 of code block leaf %s", e.Selection.Focus, leaves[0].NodeID())
	}
	typeText(e, "x")
	if got, want := e.Source(), canon("```go\nx\n```"); got != want {
		t.Errorf("source %q, want %q", got, want)
	}
}

func TestMDEnterShortcut_BareFence(t *testing.T) {
	e := mdEditor("")
	defer e.Close()
	typeText(e, "```")
	if !pressEnter(e) {
		t.Fatal("Enter did not consume the key")
	}
	kids := e.Doc.Children()
	if len(kids) != 1 {
		t.Fatalf("doc has %d top-level blocks, want 1", len(kids))
	}
	cb, ok := kids[0].(*CodeBlockNode)
	if !ok {
		t.Fatalf("top-level block is %T, want *CodeBlockNode", kids[0])
	}
	if cb.Info() != "" {
		t.Errorf("Info() = %q, want empty", cb.Info())
	}
}

func TestMDEnterShortcut_Rule(t *testing.T) {
	e := mdEditor("")
	defer e.Close()
	typeText(e, "---")
	if !pressEnter(e) {
		t.Fatal("Enter did not consume the key")
	}
	kids := e.Doc.Children()
	if len(kids) != 2 {
		t.Fatalf("doc has %d top-level blocks, want 2", len(kids))
	}
	if _, ok := kids[0].(*ThematicBreakNode); !ok {
		t.Fatalf("first block is %T, want *ThematicBreakNode", kids[0])
	}
	p, ok := kids[1].(*ParagraphNode)
	if !ok {
		t.Fatalf("second block is %T, want *ParagraphNode", kids[1])
	}
	leaves := LeavesInOrder(p)
	if len(leaves) != 1 || leaves[0].Text() != "" {
		t.Fatalf("paragraph leaves %d (first %q), want one empty run", len(leaves), leafText(p))
	}
	if e.Selection.Focus.NodeID != leaves[0].NodeID() || e.Selection.Focus.Offset != 0 {
		t.Errorf("caret %+v, want offset 0 of new paragraph leaf %s", e.Selection.Focus, leaves[0].NodeID())
	}
	typeText(e, "a")
	if got, want := e.Source(), canon("---\n\na"); got != want {
		t.Errorf("source %q, want %q", got, want)
	}
}

func TestMDEnterShortcut_UndoAndBackspace(t *testing.T) {
	for _, trig := range []string{"```go", "---"} {
		t.Run(trig, func(t *testing.T) {
			e := mdEditor("")
			typeText(e, trig)
			if !pressEnter(e) {
				t.Fatal("Enter did not consume the key")
			}
			if !e.Undo() {
				t.Fatal("undo reported nothing")
			}
			assertLiteralRestored(t, e, trig)
			e.Close()

			e2 := mdEditor("")
			typeText(e2, trig)
			if !pressEnter(e2) {
				t.Fatal("Enter did not consume the key")
			}
			if !pressBackspace(e2) {
				t.Fatal("Backspace did not consume the key")
			}
			assertLiteralRestored(t, e2, trig)
			e2.Close()
		})
	}
}

func TestMDEnterShortcut_DoesNotFire(t *testing.T) {
	cases := []struct {
		name string
		typ  string
	}{
		{"prefixed fence", "x```"},
		{"four hyphens", "----"},
		{"hyphen trailing space", "--- "},
		{"fence info with backtick", "```a`b"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := mdEditor("")
			defer e.Close()
			typeText(e, c.typ)
			if !pressEnter(e) {
				t.Fatal("Enter did not consume the key")
			}
			if hasCodeOrRule(e.Doc) {
				t.Errorf("%q converted to a code block or rule", c.typ)
			}
		})
	}

	t.Run("rule in list item", func(t *testing.T) {
		e := mdEditor("")
		defer e.Close()
		typeText(e, "- ")
		if _, ok := e.Doc.Children()[0].(*ListNode); !ok {
			t.Fatalf("setup did not make a list: %T", e.Doc.Children()[0])
		}
		typeText(e, "---")
		if !pressEnter(e) {
			t.Fatal("Enter did not consume the key")
		}
		if hasCodeOrRule(e.Doc) {
			t.Error("rule converted inside a list item")
		}
	})

	t.Run("suggesting", func(t *testing.T) {
		e := mdEditor("")
		defer e.Close()
		e.Suggesting = true
		typeText(e, "---")
		if !pressEnter(e) {
			t.Fatal("Enter did not consume the key")
		}
		if hasCodeOrRule(e.Doc) {
			t.Error("rule converted while suggesting")
		}
	})

	t.Run("plain text flavor", func(t *testing.T) {
		e := NewEditorFromSource("e", "", PlainTextFlavor{})
		defer e.Close()
		typeText(e, "```")
		if !pressEnter(e) {
			t.Fatal("Enter did not consume the key")
		}
		if hasCodeOrRule(e.Doc) {
			t.Error("fence converted in a PlainTextFlavor editor")
		}
	})
}
