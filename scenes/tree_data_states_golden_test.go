package scenes_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestTreeDataStateScenesGolden pins the waiting and failed Tree scenes.
func TestTreeDataStateScenesGolden(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	for _, name := range []string{"tree-waiting", "tree-failed"} {
		s, ok := scenes.Lookup(name)
		if !ok {
			t.Fatalf("scene %q not registered", name)
		}
		testutil.AssertGoldenPNG(t, scenes.Render(s), "testdata/"+name+".png")
	}
}
