package golang

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
)

// newGoEditorAtStart builds a Go editor over src with the caret at the start
// of the first leaf, where line-scoped commands act.
func newGoEditorAtStart(t *testing.T, src string) *editors.Editor {
	t.Helper()
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	t.Cleanup(e.Close)
	leaf := editors.LeavesInOrder(e.Doc)[0]
	e.Selection = editors.Range{
		Anchor: editors.Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  editors.Position{NodeID: leaf.NodeID(), Offset: 0},
	}
	return e
}

func TestGoKeymap_PrimarySlashComments(t *testing.T) {
	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))

	mac := newGoEditorAtStart(t, "x := 1")
	if !(GoFlavor{}).Keymap().Match(core.KeySlash, core.ModMeta, mac) {
		t.Fatal("Cmd+/ on macOS should be handled")
	}
	const commented = "// x := 1"
	if got := mac.Source(); got != commented {
		t.Fatalf("source after Cmd+/ on macOS = %q, want %q", got, commented)
	}
	if !(GoFlavor{}).Keymap().Match(core.KeySlash, core.ModMeta, mac) {
		t.Fatal("second Cmd+/ on macOS should be handled")
	}
	if got := mac.Source(); got != "x := 1" {
		t.Fatalf("source after second Cmd+/ on macOS = %q, want %q", got, "x := 1")
	}

	restore := core.SetPlatformForTest(core.PlatformOther)
	defer restore()
	other := newGoEditorAtStart(t, "x := 1")
	if !(GoFlavor{}).Keymap().Match(core.KeySlash, core.ModCtrl, other) {
		t.Fatal("Ctrl+/ off macOS should be handled")
	}
	if got := other.Source(); got != commented {
		t.Fatalf("source after Ctrl+/ off macOS = %q, want %q", got, commented)
	}
}

func TestGoKeymap_PrimaryShiftFFormats(t *testing.T) {
	const src = "package main\nfunc main(){println(\"hi\")}"

	t.Cleanup(core.SetPlatformForTest(core.PlatformMac))
	mac := newGoEditorAtStart(t, src)
	if !(GoFlavor{}).Keymap().Match(core.KeyF, core.ModMeta|core.ModShift, mac) {
		t.Fatal("Cmd+Shift+F on macOS should be handled")
	}
	gotMac := mac.Source()

	restore := core.SetPlatformForTest(core.PlatformOther)
	defer restore()
	other := newGoEditorAtStart(t, src)
	if !(GoFlavor{}).Keymap().Match(core.KeyF, core.ModCtrl|core.ModShift, other) {
		t.Fatal("Ctrl+Shift+F off macOS should be handled")
	}
	gotOther := other.Source()

	if gotMac == src {
		t.Fatalf("Cmd+Shift+F on macOS should format unformatted source, got unchanged %q", gotMac)
	}
	if gotMac != gotOther {
		t.Fatalf("Cmd+Shift+F on macOS produced %q, Ctrl+Shift+F elsewhere produced %q", gotMac, gotOther)
	}
}
