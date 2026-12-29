package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// The small signs of a widget are as large beside its text at every UI scale: the
// caret of a tree, the cross of a tab, the arrow of a combo box, the icon of a label.
func TestSmallIconsFollowTheUIScale(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { render.SetUIScale(1); theme.SetTheme(prev) })
	sizes := func() map[string]int {
		tabs := NewTabView("tabs")
		tabs.Closable = true
		tabs.AddTab("One", NewLabel("one", "One"))
		tabs.Layout(render.Rect{W: 800, H: 400})
		label := NewLabel("label", "")
		label.IconName = theme.IconSearch
		icon, _ := label.resolveLeadingIconSize()
		return map[string]int{
			"caret":    chevronIconSize(),
			"tab bar":  tabIndicatorSize(),
			"cross":    tabs.closeButtons[0].Bounds().W,
			"arrow":    NewComboBox("combo", nil).trailingAdorn.Measure(render.Constraints{}).W,
			"of label": icon,
		}
	}
	one := sizes()
	render.SetUIScale(2)
	twice := *prev
	twice.Tokens.SpacingBase = 2 * max(prev.Tokens.SpacingBase, 4)
	theme.SetTheme(&twice)
	for name, got := range sizes() {
		if want := 2 * one[name]; got < want-1 || got > want+1 {
			t.Errorf("%s: %d at scale 2, want %d", name, got, want)
		}
	}
}
