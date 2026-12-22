package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

// TestMetaPanelFormSurvivesRebuild verifies rebuildRows detaches the form host
// instead of removing it terminally: the same host stays mounted across row
// rebuilds, its OnUnmount never runs, and its theme bindings remain live.
func TestMetaPanelFormSurvivesRebuild(t *testing.T) {
	p, ed := newForm(t, "---\ntitle: One\n---\nBody")
	if p.formHost == nil {
		t.Fatal("form host was not built by the initial layout")
	}
	host := p.formHost
	t.Cleanup(func() {
		core.FireUnmount(host)
		theme.SetTheme(theme.Active())
	})
	unmounted := 0
	host.OnUnmount = func() { unmounted++ }
	host.BindColor(func(color.RGBA) {}, theme.EncodeColorRef(theme.ThemePaletteName, "Primary"))
	before := theme.LiveThemeChangeHooks()

	m := MetaOf(ed.Doc)
	p.rebuildRows(m, true, false)
	p.rebuildRows(m, true, false)

	if unmounted != 0 {
		t.Fatalf("form host unmounted %d times across rebuildRows, want 0", unmounted)
	}
	if p.formHost != host {
		t.Fatalf("form host replaced by rebuildRows: %v, want %v", p.formHost, host)
	}
	if host.Base().Parent() == nil {
		t.Fatal("form host left unparented after rebuildRows")
	}
	if got := theme.LiveThemeChangeHooks(); got != before {
		t.Fatalf("theme hooks %d after rebuildRows, want still %d (binding cancelled)", got, before)
	}
}
