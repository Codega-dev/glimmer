package discussionshots

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestStatesShotsFitTheirCanvas requires the empty, loading and error state
// shots to hold their subject: nothing may touch the canvas edge.
func TestStatesShotsFitTheirCanvas(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())
	bg := theme.Active().Tokens.SurfaceDim

	for _, s := range All() {
		if !strings.HasPrefix(s.Name, "discussion-states-empty-") &&
			!strings.HasPrefix(s.Name, "discussion-states-loading-") &&
			!strings.HasPrefix(s.Name, "discussion-states-error-") {
			continue
		}
		img := scenes.Render(scenes.Scene{Name: s.Name, W: s.W, H: s.H, Make: s.Make})
		if got := scenes.TouchedEdges(img, bg); got != "" {
			t.Errorf("%s (%dx%d): touches canvas edge(s) %q, want the subject fully inside", s.Name, s.W, s.H, got)
		}
	}
}

// TestFilteredShotSelectsNotesOnTheWidget requires the filtered shot to show
// the state a user reaches: the thread-filter toggle itself on Notes (not
// only the source filtered) and only note rows visible.
func TestFilteredShotSelectsNotesOnTheWidget(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)
	theme.SetTheme(themes.Light())

	for _, s := range All() {
		if !strings.HasPrefix(s.Name, "discussion-states-filtered-") {
			continue
		}
		w := s.Make()
		d, ok := w.(*inputs.Discussion)
		if !ok {
			t.Fatalf("%s: factory returned %T, want *inputs.Discussion", s.Name, w)
		}
		wgt := core.FindByID(d, "discussion.thread-filter")
		g, ok := wgt.(*inputs.ButtonGroup)
		if !ok || g == nil {
			t.Fatalf("%s: thread-filter toggle not found", s.Name)
		}
		if got := g.Active(); got != 1 {
			t.Errorf("%s: thread-filter selection = %d, want 1 (Notes)", s.Name, got)
		}
		count := core.FindByID(d, "discussion.thread-count")
		lbl, ok := count.(*inputs.Label)
		if !ok || lbl == nil {
			t.Fatalf("%s: thread-count label not found", s.Name)
		}
		if lbl.Text != "3 comments" {
			t.Errorf("%s: thread-count = %q, want %q (only note rows visible)", s.Name, lbl.Text, "3 comments")
		}
	}
}
