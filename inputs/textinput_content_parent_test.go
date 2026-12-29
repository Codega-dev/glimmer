package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

// TestTextInputSetContentParentsContent: the frame is the parent of the
// content it hosts, and stops being it when the content is replaced or
// removed. Everything that walks the parent chain depends on the link: the
// dispatcher drops focus from a widget whose chain does not reach the root,
// which made every ChipInput lose its caret one frame after a click.
func TestTextInputSetContentParentsContent(t *testing.T) {
	applyDefaultTheme(t)
	frame := NewTextInput("frame")
	a := NewContainer("a")
	b := NewContainer("b")
	frame.SetContent(a)
	if a.Parent() != core.Widget(frame) {
		t.Fatalf("content parent = %v, want the frame", a.Parent())
	}
	frame.SetContent(b)
	if a.Parent() != nil {
		t.Errorf("replaced content still has parent %v, want nil", a.Parent())
	}
	if b.Parent() != core.Widget(frame) {
		t.Errorf("new content parent = %v, want the frame", b.Parent())
	}
	frame.SetContent(nil)
	if b.Parent() != nil {
		t.Errorf("removed content still has parent %v, want nil", b.Parent())
	}
}

// TestChipInputEntryReachesTheChipInput: the entry's parent chain runs
// through the row and the frame to the ChipInput itself.
func TestChipInputEntryReachesTheChipInput(t *testing.T) {
	applyDefaultTheme(t)
	c := NewChipInput("ci")
	for w := core.Widget(c.entry); ; w = w.Parent() {
		if w == nil {
			t.Fatal("the entry's parent chain does not reach the ChipInput")
		}
		if w.Base() == c.Base() {
			return
		}
	}
}
