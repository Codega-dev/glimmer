package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

func TestToolbarBlockCommands_Present(t *testing.T) {
	cmds := (MarkdownFlavor{}).Commands()
	// Find indices.
	idx := map[string]int{}
	for i, c := range cmds {
		idx[c.Label] = i
	}
	if _, ok := idx["Checkbox"]; !ok {
		t.Fatal("missing Checkbox")
	}
	if idx["Quote"] != idx["Checkbox"]+1 {
		t.Fatalf("Quote index %d, want %d (directly after Checkbox)", idx["Quote"], idx["Checkbox"]+1)
	}
	if idx["Code block"] != idx["Checkbox"]+2 {
		t.Fatalf("Code block index %d, want %d", idx["Code block"], idx["Checkbox"]+2)
	}
	imgIdx, ok := idx["Image"]
	if !ok {
		t.Fatal("missing Image")
	}
	if idx["Horizontal rule"] != imgIdx-1 {
		t.Fatalf("Horizontal rule index %d, want %d (directly before Image)", idx["Horizontal rule"], imgIdx-1)
	}

	// icon + IsActive checks
	for _, label := range []string{"Quote", "Code block", "Horizontal rule"} {
		c := cmds[idx[label]]
		if c.Icon == "" {
			t.Errorf("%s has empty icon", label)
		}
		if c.IsActive == nil {
			t.Errorf("%s has nil IsActive", label)
		}
	}
	if got := cmds[idx["Quote"]].Icon; got != theme.IconFormatQuote {
		t.Errorf("Quote icon = %q, want %q", got, theme.IconFormatQuote)
	}
	if got := cmds[idx["Code block"]].Icon; got != theme.IconDataObject {
		t.Errorf("Code block icon = %q, want %q", got, theme.IconDataObject)
	}
	if got := cmds[idx["Horizontal rule"]].Icon; got != theme.IconHorizontalRule {
		t.Errorf("Horizontal rule icon = %q, want %q", got, theme.IconHorizontalRule)
	}
}

func TestToolbarBlockCommands_ToggleTwice(t *testing.T) {
	labels := []string{"Quote", "Code block", "Horizontal rule"}
	for _, label := range labels {
		t.Run(label, func(t *testing.T) {
			e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
			defer e.Close()
			// caret in a
			leaves := LeavesInOrder(e.Doc)
			// first leaf containing "a"
			var aLeaf Node
			for _, l := range leaves {
				if l.Text() == "a" {
					aLeaf = l
					break
				}
			}
			if aLeaf == nil {
				t.Fatal("no leaf 'a'")
			}
			p := Position{NodeID: aLeaf.NodeID(), Offset: 0}
			e.Selection = Range{Anchor: p, Focus: p}

			before := e.Source()

			// find command
			var cmd *Command
			for i := range (MarkdownFlavor{}).Commands() {
				c := (MarkdownFlavor{}).Commands()[i]
				if c.Label == label {
					cc := c
					cmd = &cc
					break
				}
			}
			if cmd == nil {
				t.Fatalf("command %q not found", label)
			}

			cmd.Apply(e)
			if !cmd.IsActive(e) {
				t.Errorf("after first apply, IsActive should be true")
			}
			cmd.Apply(e)
			if got := e.Source(); got != before {
				t.Errorf("after two applies: got %q, want %q", got, before)
			}
		})
	}
}

func TestToolbarBlockCommands_InheritedByGlimmerDoc(t *testing.T) {
	cmds := (GlimmerDocFlavor{}).Commands()
	have := map[string]bool{}
	for _, c := range cmds {
		have[c.Label] = true
	}
	for _, label := range []string{"Quote", "Code block", "Horizontal rule"} {
		if !have[label] {
			t.Errorf("GlimmerDocFlavor missing %s", label)
		}
	}
}
