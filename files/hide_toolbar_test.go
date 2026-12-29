package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// HideToolbar gives the strip's height to the rows, and a host's own button asks for
// the new entry just as the strip's would.
func TestHideToolbar(t *testing.T) {
	const name = "test: no strip"
	catalog.RegisterVariant(catalog.Variant{
		Base: "FileExplorer", Name: name,
		FieldOverrides: []catalog.FieldOverride{{Field: "HideToolbar", Value: true}},
	})
	t.Cleanup(func() { catalog.UnregisterVariant("FileExplorer", name) })
	fe := NewFileExplorer("fe")
	t.Cleanup(fe.Close)
	fe.SetFS(NewMemFS())
	fe.SetRoot("/")
	var askedIn string
	fe.OnNewFile = func(string, string) error { return nil }
	fe.OnNewFolder = fe.OnNewFile
	fe.OnNewFileRequested = func(dir string) bool { askedIn = dir; return true }
	b := render.Rect{W: 200, H: 200}
	fe.Layout(b)
	if fe.RowOffset == 0 || fe.addFileBtn.Bounds().IsEmpty() {
		t.Fatal("the strip is missing with HideToolbar off")
	}
	if err := catalog.ApplyVariant(fe, "FileExplorer", name); err != nil {
		t.Fatal(err)
	}
	fe.Layout(b)
	if fe.RowOffset != 0 {
		t.Errorf("the rows start at %d", fe.RowOffset)
	}
	if !fe.addFileBtn.Bounds().IsEmpty() || !fe.addFolderBtn.Bounds().IsEmpty() {
		t.Error("a hidden button can be hit")
	}
	if fe.PromptNewFile(); askedIn != "/" {
		t.Errorf("the host was asked for a new file in %q, want /", askedIn)
	}
	if fe.PromptNewFolder(); !fe.newItemIsDir || fe.newItemParentDir != "/" {
		t.Errorf("the dialog asks for a folder: %v, in %q", fe.newItemIsDir, fe.newItemParentDir)
	}
}

// The strip and its buttons grow with the UI scale, as the rows do.
func TestToolbarFollowsTheUIScale(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	size := func() (int, int) {
		fe := NewFileExplorer("fe")
		t.Cleanup(fe.Close)
		fe.OnNewFile = func(string, string) error { return nil }
		fe.Layout(render.Rect{W: 200, H: 200})
		return fe.RowOffset, fe.addFileBtn.Bounds().W
	}
	strip, button := size()
	twice := *prev
	twice.Tokens.SpacingBase = 2 * max(prev.Tokens.SpacingBase, 4)
	theme.SetTheme(&twice)
	if s, b := size(); s != 2*strip || b != 2*button {
		t.Errorf("at twice the spacing the strip is %d high and its button %d wide, want %d and %d", s, b, 2*strip, 2*button)
	}
}
