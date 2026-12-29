package editors

import (
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// fewerCommands is the markdown flavor of a host that leaves a button out.
type fewerCommands struct{ MarkdownFlavor }

func (f fewerCommands) Commands() []Command {
	return slices.DeleteFunc(f.MarkdownFlavor.Commands(), func(c Command) bool { return c.Label == "Emoji and icons" })
}

// A host chooses the toolbar's buttons by a flavor of its own around the one it uses,
// which stays the same markdown in all else.
func TestToolbar_AHostLeavesAButtonOut(t *testing.T) {
	labels := func(fl Flavor) (out []string) {
		e := NewEditor("e", fl)
		for i, c := range NewEditorToolbar(e).cmds {
			if c.Separator && i > 0 {
				out = append(out, "|")
				continue
			}
			out = append(out, c.Label)
		}
		return out
	}
	all, fewer := labels(MarkdownFlavor{}), labels(fewerCommands{})
	want := slices.DeleteFunc(slices.Clone(all), func(l string) bool { return l == "Emoji and icons" })
	if len(want) != len(all)-1 || !slices.Equal(fewer, want) {
		t.Errorf("the toolbar has %q, want %q", fewer, want)
	}

	e := NewEditor("e", fewerCommands{})
	e.SetSource("one two")
	caretAfter(t, e, "one")
	putHTML(t, "plain", "<b>bold</b>")
	pressKey(e, core.KeyV, core.ModCtrl)
	if got := e.Source(); got != "one**bold** two" {
		t.Errorf("pasting HTML gives %q", got)
	}
}
