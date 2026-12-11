package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// emptySlotTestTheme installs a minimal theme (SpacingBase 4, material icons)
// and restores the previous one, so Measure/Layout resolve Space without an
// import cycle on themes (which imports inputs).
func emptySlotTestTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestEmptySlotBuildsOnce(t *testing.T) {
	emptySlotTestTheme(t)
	owner := NewLabel("owner", "owner")
	var s emptySlot
	first := s.widget(owner, material.Inbox, "No issues yet", "Hint", "Create")
	if first == nil {
		t.Fatal("widget: want non-nil EmptyState")
	}
	if got := first.ID(); got != "owner-empty" {
		t.Errorf("id = %q, want %q", got, "owner-empty")
	}
	if first.Base().Parent() != core.Widget(owner) {
		t.Errorf("parent = %v, want the owner", first.Base().Parent())
	}
	second := s.widget(owner, material.Inbox, "No issues yet", "Hint", "Create")
	if second != first {
		t.Errorf("second widget = %p, want the same %p (built once)", second, first)
	}
	if got, ok := core.FindByID(first, "owner-empty").(*EmptyState); !ok || got != first {
		t.Errorf("FindByID(state, owner-empty) = %v, want the built state", got)
	}
}

func TestEmptySlotReconfiguresInPlace(t *testing.T) {
	emptySlotTestTheme(t)
	owner := NewLabel("owner", "owner")
	var s emptySlot
	first := s.widget(owner, material.Inbox, "Before", "Before hint", "Before action")
	second := s.widget(owner, "", "After", "", "")
	if second != first {
		t.Fatalf("reconfigure = %p, want the same widget %p", second, first)
	}
	if first.Icon != "" {
		t.Errorf("Icon = %q, want empty", first.Icon)
	}
	if first.Title != "After" {
		t.Errorf("Title = %q, want %q", first.Title, "After")
	}
	if first.Hint != "" {
		t.Errorf("Hint = %q, want empty", first.Hint)
	}
	if first.ActionText != "" {
		t.Errorf("ActionText = %q, want empty", first.ActionText)
	}
	if first.ActionIcon != theme.IconAdd {
		t.Errorf("ActionIcon = %q, want the add icon %q", first.ActionIcon, theme.IconAdd)
	}
}

func TestEmptySlotActionRepublished(t *testing.T) {
	emptySlotTestTheme(t)
	owner := NewLabel("owner", "owner")
	var s emptySlot
	s.widget(owner, material.Inbox, "No issues yet", "Hint", "Create")
	n := 0
	unsub := s.subscribe(func() { n++ })
	btn, ok := core.FindByID(s.state, "owner-empty-action").(*Button)
	if !ok {
		t.Fatal("no owner-empty-action button")
	}
	if !btn.IsVisible() {
		t.Fatal("action button hidden with ActionText set")
	}
	btn.TriggerClick()
	if n != 1 {
		t.Fatalf("action re-published %d times after one click, want 1", n)
	}
	unsub()
	btn.TriggerClick()
	if n != 1 {
		t.Errorf("action fired after unsubscribe: got %d, want 1", n)
	}
}

func TestEmptySlotCentredRect(t *testing.T) {
	emptySlotTestTheme(t)
	owner := NewLabel("owner", "owner")
	var s emptySlot
	e := s.widget(owner, material.Inbox, "No issues yet", "Hint", "Create")

	// A body wider and taller than the block: the block centres on both axes.
	body := render.Rect{X: 10, Y: 20, W: 560, H: 300}
	sz := e.Measure(render.Constraints{MaxW: body.W})
	got := s.rect(body)
	wantW := min(sz.W, body.W)
	want := render.Rect{
		X: body.X + (body.W-wantW)/2,
		Y: body.Y + max(0, body.H-sz.H)/2,
		W: wantW,
		H: sz.H,
	}
	if got != want {
		t.Errorf("rect(%+v) = %+v, want %+v (measure %+v)", body, got, want, sz)
	}

	// A body narrower than the block: the width caps to the body and the
	// height is the measure at the body width.
	narrow := render.Rect{X: 0, Y: 0, W: 80, H: 300}
	nsz := e.Measure(render.Constraints{MaxW: narrow.W})
	ngot := s.rect(narrow)
	nwant := render.Rect{
		X: narrow.X + (narrow.W-min(nsz.W, narrow.W))/2,
		Y: narrow.Y + max(0, narrow.H-nsz.H)/2,
		W: min(nsz.W, narrow.W),
		H: nsz.H,
	}
	if ngot != nwant {
		t.Errorf("rect(%+v) = %+v, want %+v (measure %+v)", narrow, ngot, nwant, nsz)
	}
	if ngot.W != narrow.W {
		t.Errorf("narrow rect width = %d, want capped to body %d", ngot.W, narrow.W)
	}
}

func TestEmptySlotCatalogMatchesTree(t *testing.T) {
	fields, sig := treeEmptyCatalog()
	if len(fields) != 4 {
		t.Fatalf("fields = %d specs, want 4", len(fields))
	}
	type want struct {
		name, label string
		def         any
	}
	wants := []want{
		{"EmptyIcon", "Empty icon", treeEmptyIconDefault},
		{"EmptyTitle", "Empty title", ""},
		{"EmptyHint", "Empty hint", ""},
		{"EmptyAction", "Empty action", ""},
	}
	for i, w := range wants {
		if fields[i].Name != w.name || fields[i].Label != w.label || fields[i].Default != w.def {
			t.Errorf("field %d = (%q, %q, %v), want (%q, %q, %v)", i, fields[i].Name, fields[i].Label, fields[i].Default, w.name, w.label, w.def)
		}
	}
	if sig.Name != "EmptyAction" {
		t.Errorf("signal = %q, want %q", sig.Name, "EmptyAction")
	}
	// The live Tree registration serves exactly these fields after its
	// TotalsLabel, and this signal.
	live := treeFields()
	if len(live) != 5 || live[0].Name != "TotalsLabel" {
		t.Fatalf("treeFields has %d specs, want 5 starting with TotalsLabel", len(live))
	}
	for i := range fields {
		if live[i+1].Name != fields[i].Name || live[i+1].Label != fields[i].Label || live[i+1].Default != fields[i].Default {
			t.Errorf("treeFields[%d] = (%q, %q, %v), want (%q, %q, %v)", i+1, live[i+1].Name, live[i+1].Label, live[i+1].Default, fields[i].Name, fields[i].Label, fields[i].Default)
		}
	}
}
