package editors_test

// External test package: themes imports editors, so an internal test cannot
// import themes.

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	_ "github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

const longCommentBody = `Designed "Tree saved-filter picker: render the store error as a wrapped error line beneath the menu rows, not as a disabled row": 3 step(s) across glimmer.
Surface: glimmer: inputs/menu.go, inputs/menu_error_line.go, inputs/menu_error_test.go, inputs/saved_filter_picker.go, inputs/saved_filter_picker_test.go, cmd/widget-shots/treeshots/, docs/shots/tree-saved-menu-error, docs/kb/widgets/inputs/menu/, docs/kb/widgets/inputs/tree/ (not menus/, data/, inputs/tree_rowkinds.go, inputs/list.go)
The plan is now this ticket's description; the brief is kept in data.brief. Designed in /tmp/mci-worktree-3199893012/wt.`

// discussionStepShort is the -short width step for the discussion sweep
// below. It mirrors the same-named constant in short_sweeps_test.go, which
// TestEditorsShortSweepsRunASubset pins at 8; this package cannot see that
// internal constant.
const discussionStepShort = 8

// TestDiscussionCommentBodyNeverShorterThanItsText is the regression test for
// a comment that showed its own scrollbar: a tinted row's stripe made the
// row's HorizontalLayout shrink the content column below the width it was
// measured at, so the wrapped body needed one more line than the row had
// been sized for. At every width the body and the header are laid out at
// least as tall as they measure at the width they were given.
func TestDiscussionCommentBodyNeverShorterThanItsText(t *testing.T) {
	theme.SetTheme(themes.Light())
	for _, tinted := range []bool{true, false} {
		var c inputs.Comment
		c.ID = "c1"
		c.Author.Name = "Planner"
		c.Body = longCommentBody
		if tinted {
			c.Audience.Kind = inputs.AudienceGroup
		}
		d := inputs.NewDiscussion("disc")
		d.SetSource(&inputs.CommentSliceSource{Items: []inputs.Comment{c}})

		step := 1
		if testing.Short() {
			step = discussionStepShort
		}
		short := 0
		check := func(w int) {
			d.Layout(render.Rect{W: w, H: 4000})
			for _, part := range []string{"row-body", "row-header"} {
				id := "disc." + c.ID + "." + part
				wd := core.FindByID(d, id)
				if wd == nil {
					t.Fatalf("tinted=%v: %s not found", tinted, id)
				}
				b := wd.Bounds()
				need := wd.Measure(render.Constraints{MaxW: b.W}).H
				if b.H < need {
					short++
					t.Errorf("tinted=%v w=%d: %s laid out %dx%d, needs %d", tinted, w, part, b.W, b.H, need)
				}
			}
		}
		for w := 320; w < 900; w += step {
			check(w)
		}
		check(900)
		if short > 0 {
			t.Errorf("tinted=%v: %d short parts across widths 320..900", tinted, short)
		}
	}
}
