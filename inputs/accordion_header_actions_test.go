package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// A fresh accordion carries no header slot, so existing accordions behave
// exactly as before until the first Add call.
func TestAccordion_HeaderActionsStartEmpty(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	if a.HeaderActions() != nil {
		t.Fatal("fresh accordion built a header slot it was never asked for")
	}
	for _, ch := range a.Children() {
		if _, ok := ch.(*ButtonGroup); ok {
			t.Fatal("fresh accordion exposes a header group in Children")
		}
	}
}

// AddHeaderAction builds one trailing button per caller action, visible and
// resolvable by ID — including while collapsed, so hot-reload and command
// targeting keep working.
func TestAccordion_AddHeaderActionsBuildGroup(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	a.SetExpanded(false)
	a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill"})
	a.AddHeaderAction(HeaderAction{ID: "a-refresh", Label: "Refresh"})
	g := a.HeaderActions()
	if g == nil || !g.Base().IsVisible() {
		t.Fatal("header slot missing or hidden after AddHeaderAction")
	}
	if g.Len() != 2 || g.Button(0).Text != "Kill" || g.Button(1).Text != "Refresh" {
		t.Fatal("header slot does not hold Kill + Refresh")
	}
	if _, ok := core.FindByID(a, "a-kill").(*Button); !ok {
		t.Fatal("header action not resolvable by ID while collapsed")
	}
}

// Pressing a header action runs its handler and never toggles the section —
// the button consumes the press, the header label never sees it.
func TestAccordion_HeaderActionPressDoesNotToggle(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	presses := 0
	btn := a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill"})
	btn.SubscribeClicked(func() { presses++ })
	expanded := a.Expanded
	btn.TriggerClick()
	if presses != 1 {
		t.Errorf("kill handler ran %d times, want 1", presses)
	}
	if a.Expanded != expanded {
		t.Error("header action press toggled the section")
	}
}

// An action's Icon lands on the button's start icon and survives the group's
// connected-style rebuild, which restyles corners and borders only.
func TestAccordion_HeaderActionIconSurvivesRestyle(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill", Icon: "delete"})
	btn, ok := core.FindByID(a, "a-kill").(*Button)
	if !ok {
		t.Fatal("no kill button in the header slot")
	}
	if btn.Label.IconName != "delete" {
		t.Errorf("button icon = %q, want delete", btn.Label.IconName)
	}
}

// Re-adding an existing ID returns the button as-is instead of stacking a
// second subscription.
func TestAccordion_HeaderActionAddDedups(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	presses := 0
	first := a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill"})
	first.SubscribeClicked(func() { presses++ })
	second := a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill"})
	if first != second {
		t.Fatal("re-adding an action ID built a second button")
	}
	second.TriggerClick()
	if presses != 1 {
		t.Errorf("presses = %d, want exactly the first handler once", presses)
	}
}

// The slot lives inside the header band, trailing the title and leading the
// chevron zone, with bounds disjoint from the header label — so action
// clicks hit buttons and the title truncates instead of overlapping.
func TestAccordion_HeaderActionsLayoutBesideTitle(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Title")
	a.AddHeaderAction(HeaderAction{ID: "a-kill", Label: "Kill"})
	a.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})
	g := a.HeaderActions()
	gb := g.Bounds()
	if gb.H <= 0 || gb.Y < 0 || gb.Y+gb.H > accordionHeaderHeight() {
		t.Errorf("slot bounds %v escape the %dpx header band", gb, accordionHeaderHeight())
	}
	chevronZone := 400 - accordionHPad() - accordionChevronW()
	if gb.X+gb.W > chevronZone {
		t.Errorf("slot %v overlaps the chevron zone starting at x=%d", gb, chevronZone)
	}
	hb := a.Header().Bounds()
	// The label's bounds include its right padding (which reserves the
	// chevron); its text ends where that padding begins. The slot may
	// cover the padding zone — hit-test walks later siblings first, so
	// the buttons still win clicks there — but never the text.
	textEnd := hb.X + hb.W - accordionHPad() - accordionChevronW()
	if textEnd > gb.X {
		t.Errorf("header text ends at x=%d, overlapping the slot %v", textEnd, gb)
	}
}
