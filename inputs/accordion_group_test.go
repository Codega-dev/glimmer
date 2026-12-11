package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestAccordionGroup_ExclusiveCollapsesOthers(t *testing.T) {
	installShortMotionTheme(t, 4)
	g := NewAccordionGroup("g")
	a1 := NewAccordion("a1", "1")
	a2 := NewAccordion("a2", "2")
	a3 := NewAccordion("a3", "3")
	g.AddSection(a1)
	g.AddSection(a2)
	g.AddSection(a3)
	// Default: all expanded (Accordion starts expanded). Make sure expanding
	// a2 doesn't auto-collapse — single-open enforcement only kicks in on
	// new transitions, not pre-existing state.
	a1.SetExpanded(false)
	a2.SetExpanded(false)
	// Now opening a2 should collapse a1 and a3 (both might be expanded).
	a3.SetExpanded(true) // simulate prior state — collapses a1 if expanded
	a2.SetExpanded(true)
	if a1.Expanded {
		t.Errorf("a1 should be collapsed after a2 opens in exclusive group")
	}
	if a3.Expanded {
		t.Errorf("a3 should be collapsed after a2 opens in exclusive group")
	}
	if !a2.Expanded {
		t.Errorf("a2 should be the open section")
	}
}

func TestAccordionGroup_NonExclusiveLeavesOthersAlone(t *testing.T) {
	installShortMotionTheme(t, 4)
	g := NewAccordionGroup("g")
	g.Exclusive = false
	a1 := NewAccordion("a1", "1")
	a2 := NewAccordion("a2", "2")
	g.AddSection(a1)
	g.AddSection(a2)
	a1.SetExpanded(false)
	a2.SetExpanded(false)
	a1.SetExpanded(true)
	a2.SetExpanded(true)
	if !a1.Expanded || !a2.Expanded {
		t.Errorf("non-exclusive group should allow multiple sections open")
	}
}

func TestAccordionGroup_LayoutStacksSectionsVertically(t *testing.T) {
	installShortMotionTheme(t, 4)
	g := NewAccordionGroup("g")
	a1 := NewAccordion("a1", "1")
	a2 := NewAccordion("a2", "2")
	g.AddSection(a1)
	g.AddSection(a2)
	g.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	if a1.Bounds().Y != 0 {
		t.Errorf("first section should start at group top, got Y=%d", a1.Bounds().Y)
	}
	if a2.Bounds().Y < a1.Bounds().Y+a1.Bounds().H {
		t.Errorf("second section should follow the first, a1=%v a2=%v", a1.Bounds(), a2.Bounds())
	}
}

func TestAccordionGroup_SetExclusiveCollapsesExtras(t *testing.T) {
	installShortMotionTheme(t, 4)
	g := NewAccordionGroup("g")
	g.Exclusive = false
	a1 := NewAccordion("a1", "1")
	a2 := NewAccordion("a2", "2")
	g.AddSection(a1)
	g.AddSection(a2)
	a1.SetExpanded(true)
	a2.SetExpanded(true)
	g.SetExclusive(true)
	open := 0
	for _, s := range g.Sections {
		if s.Expanded {
			open++
		}
	}
	if open != 1 {
		t.Errorf("turning Exclusive on should leave at most one section open, got %d", open)
	}
}
