package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// Complete mode filters by substring, highlights the top match, steps with
// MoveHighlight, and commits with PickHighlighted.
func TestMenu_CompleteFiltersHighlightsPicks(t *testing.T) {
	installPopupLayer(t)
	m := NewMenu("m", []menus.MenuItem{
		{Label: "/help", OnClick: func() {}},
		{Label: "/search <query>", OnClick: func() {}},
		{Label: "/model [executor/model]", OnClick: func() {}},
	})
	m.SetComplete(true)
	anchor := core.NewBaseWidget("a")
	anchor.SetBounds(render.Rect{X: 0, Y: 0, W: 100, H: 30})
	m.ShowAnchored(anchor)

	m.SetFilter("")
	if n := m.MatchCount(); n != 3 {
		t.Fatalf("MatchCount = %d, want all 3 with empty filter", n)
	}
	m.SetFilter("se")
	if n := m.MatchCount(); n != 1 {
		t.Fatalf("MatchCount = %d, want 1 for %q", n, "se")
	}
	m.SetFilter("zzz")
	if n := m.MatchCount(); n != 0 {
		t.Fatalf("MatchCount = %d, want 0 for %q", n, "zzz")
	}
	m.SetFilter("e")
	if n := m.MatchCount(); n != 3 {
		t.Fatalf("MatchCount = %d, want 3 for %q", n, "e")
	}
	m.SetFilter("o")
	if n := m.MatchCount(); n != 1 {
		t.Fatalf("MatchCount = %d, want 1 for %q", n, "o")
	}

	// Highlight clamps to the matches.
	m.MoveHighlight(10)
	m.MoveHighlight(-10)

	// Pick runs the highlighted row's OnClick: rebuild with a spy.
	var picked []string
	m.SetItems([]menus.MenuItem{
		{Label: "/help", OnClick: func() { picked = append(picked, "help") }},
		{Label: "/search <query>", OnClick: func() { picked = append(picked, "search") }},
	})
	m.SetFilter("sea")
	m.PickHighlighted()
	if len(picked) != 1 || picked[0] != "search" {
		t.Fatalf("picked = %v, want [search]", picked)
	}

	// No match: nothing to move or pick.
	m.SetFilter("zzz")
	m.MoveHighlight(1)
	m.PickHighlighted()
	if len(picked) != 1 {
		t.Fatalf("picked = %v, want nothing new with no matches", picked)
	}
}

// Plain menus are unaffected: no filtering, no selection state.
func TestMenu_PlainIgnoresCompleteHelpers(t *testing.T) {
	m := NewMenu("m", []menus.MenuItem{{Label: "a"}, {Label: "b"}})
	m.SetFilter("zzz")
	if n := m.MatchCount(); n != 2 {
		t.Fatalf("plain MatchCount = %d, want all items (no filtering)", n)
	}
}
