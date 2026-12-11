package inputs

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestLabel_IndicatorPillRect_StackedIcon checks the M3 active-indicator pill
// geometry: for a 24dp icon it is icon + SpacingLg either side (56dp wide) and
// icon + SpacingXS top/bottom (32dp tall), centred horizontally in the bounds.
// This is the pill a Checkable icon-above Button paints behind its icon when
// checked — the nav-destination "selected" affordance.
func TestLabel_IndicatorPillRect_StackedIcon(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	l := NewLabel("l", "Home")
	l.Icon = ebiten.NewImageFromImage(image.NewRGBA(image.Rect(0, 0, 24, 24)))
	l.IconAbove = true
	l.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 56})

	pill := l.indicatorPillRect(l.themedStyle())
	if pill.IsEmpty() {
		t.Fatalf("expected a non-empty indicator pill for a stacked icon")
	}
	if pill.W != 56 {
		t.Errorf("pill W=%d, want 56 (icon 24 + 2*SpacingLg 16)", pill.W)
	}
	if pill.H != 32 {
		t.Errorf("pill H=%d, want 32 (icon 24 + 2*SpacingXS 4)", pill.H)
	}
	if pill.X != 12 {
		t.Errorf("pill X=%d, want 12 (centred 56dp pill in 80dp bounds)", pill.X)
	}
}

// TestLabel_IndicatorPillRect_NoIcon makes sure the pill is empty without a
// leading icon, so the background-draw branch in Draw paints nothing rather
// than a stray pill.
func TestLabel_IndicatorPillRect_NoIcon(t *testing.T) {
	l := NewLabel("l", "Home")
	l.IconAbove = true
	l.Layout(render.Rect{X: 0, Y: 0, W: 80, H: 56})
	if got := l.indicatorPillRect(l.themedStyle()); !got.IsEmpty() {
		t.Errorf("indicatorPillRect=%+v with no icon, want empty", got)
	}
}
