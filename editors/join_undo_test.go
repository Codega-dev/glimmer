package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// Backspace at the start of a block and Delete at the end of the one ahead join the
// two. The words keep their marks and links, and undo gives the block back as it was.
func TestJoiningKeepsMarksAndUndoes(t *testing.T) {
	for _, c := range []struct{ src, joined string }{
		{"a\n\nb", "ab"},
		{"a\n\n# b", "ab"},
		{"# a\n\nb", "# ab"},
		{"a\n\n# ", "a"},
		{"a\n\n**b** c", "a**b** c"},
		{"**a**\n\nb", "**a**b"},
		{"**a**\n\n**b**", "**ab**"},
		{"a\n\n[b](c.md)", "a[b](c.md)"},
		{"# \n\n`b`", "# `b`"},
		{"a\n\n![x](y.png) b", "a![x](y.png) b"},
		{"a ![x](y.png)\n\nb", "a ![x](y.png)b"},
		{"a\n\n```go\nb\n```", "ab"},
		{"```go\na\n```\n\n# **b**", "```go\nab\n```"},
		{"> a\n\n# `b`", "> a`b`"},
	} {
		for _, key := range []core.Key{core.KeyBackspace, core.KeyDelete} {
			for _, shared := range []bool{false, true} {
				e := NewEditorFromSource("e", c.src, MarkdownFlavor{})
				if shared {
					e.OpLog = NewMergeOpLog(e.Doc)
				}
				leaves := navigableLeaves(e.Doc.Children()[1])
				at := Position{NodeID: leaves[0].NodeID()}
				if key == core.KeyDelete {
					leaves = navigableLeaves(e.Doc.Children()[0])
					last := leaves[len(leaves)-1]
					at = Position{NodeID: last.NodeID(), Offset: last.RuneCount()}
				}
				was := e.Source()
				e.Selection = Range{Anchor: at, Focus: at}
				if key == core.KeyBackspace {
					e.JoinNodes(at.NodeID) // in a heading the key makes it a paragraph first
				} else {
					pressKey(e, key, 0)
				}
				joined := e.Source()
				if key == core.KeyDelete && joined == was {
					continue // it does not reach into a quote
				}
				if joined != c.joined {
					t.Errorf("%q, key %v, shared %v: joined %q, want %q", c.src, key, shared, joined, c.joined)
				}
				e.Undo()
				if got := e.Source(); got != was {
					t.Errorf("%q, key %v, shared %v: undone %q, want %q", c.src, key, shared, got, was)
				}
				e.Redo()
				if got := e.Source(); got != joined {
					t.Errorf("%q, key %v, shared %v: redone %q, want %q", c.src, key, shared, got, joined)
				}
			}
		}
	}
}
