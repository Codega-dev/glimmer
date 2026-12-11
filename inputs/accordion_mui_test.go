package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// installShortMotionTheme stages a theme with a known MotionDurationShort
// so the Update math is deterministic.
func installShortMotionTheme(t *testing.T, frames int) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{MotionDurationShort: frames},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

func TestAccordion_StartsExpandedAndFullyRevealed(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Section")
	if !a.Expanded {
		t.Errorf("new accordion should start expanded")
	}
	if a.revealed != 1 {
		t.Errorf("revealed should start at 1.0, got %v", a.revealed)
	}
}

func TestAccordion_CollapseAnimatesRevealedToZero(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Section")
	a.SetExpanded(false)
	for i := 0; i < 6; i++ {
		a.Update()
	}
	if a.revealed != 0 {
		t.Errorf("after enough Update ticks, revealed should reach 0, got %v", a.revealed)
	}
}

func TestAccordion_ExpandAnimatesRevealedToOne(t *testing.T) {
	installShortMotionTheme(t, 4)
	a := NewAccordion("a", "Section")
	a.SetExpanded(false)
	for i := 0; i < 6; i++ {
		a.Update()
	}
	a.SetExpanded(true)
	for i := 0; i < 6; i++ {
		a.Update()
	}
	if a.revealed != 1 {
		t.Errorf("after enough ticks, expand should reach 1, got %v", a.revealed)
	}
}

func TestAccordion_RevealedAdvancesOnePerFrame(t *testing.T) {
	installShortMotionTheme(t, 10)
	a := NewAccordion("a", "Section")
	a.SetExpanded(false)
	prev := a.revealed
	a.Update()
	if a.revealed >= prev {
		t.Errorf("first collapse tick should reduce revealed, got %v -> %v", prev, a.revealed)
	}
	expected := 1.0 - 1.0/10
	if d := a.revealed - expected; d > 1e-9 || d < -1e-9 {
		t.Errorf("collapse tick step should be 1/dur, got revealed=%v want %v", a.revealed, expected)
	}
}

func TestAccordion_BodyChildIncludedDuringCollapseAnimation(t *testing.T) {
	installShortMotionTheme(t, 10)
	a := NewAccordion("a", "Section")
	body := NewContainer("body")
	a.SetBody(body)
	a.SetExpanded(false)
	a.Update() // revealed now ~0.9, > 0
	found := false
	for _, ch := range a.Children() {
		if ch == body {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("body should remain in Children during collapse animation; got %v", a.Children())
	}
	for i := 0; i < 12; i++ {
		a.Update()
	}
	for _, ch := range a.Children() {
		if ch == body {
			t.Errorf("body should be excluded from Children once collapse finishes")
		}
	}
}

func TestAccordion_LayoutPositionsBodyEvenWhileCollapsing(t *testing.T) {
	installShortMotionTheme(t, 10)
	a := NewAccordion("a", "Section")
	body := NewContainer("body")
	a.SetBody(body)
	a.SetExpanded(false)
	a.Update()
	a.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	if body.Bounds().H == 0 {
		t.Errorf("body should be laid out with non-zero height during collapse animation")
	}
}
