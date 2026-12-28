package inputs_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Both setters give a button with a text the same icon, in the size of a button's.
func TestSetIconNameOnALabelledButton(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	named, started := inputs.NewButton("named", "Edit"), inputs.NewButton("started", "Edit")
	named.SetIconName(theme.IconEdit)
	started.SetStartIcon(theme.IconEdit)
	c := render.Constraints{MaxW: 400, MaxH: 100}
	if n, s := named.Measure(c), started.Measure(c); n != s {
		t.Errorf("the button is %v, want %v", n, s)
	}
}
