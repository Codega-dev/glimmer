package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func TestMenuBarReportsTitles(t *testing.T) {
	installLookTheme(t, false)
	mb := NewMenuBar("mb")
	mb.Add("File", NewMenu("f", nil))
	mb.Add("Edit", NewMenu("e", nil))
	mb.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 28})
	runs := mb.PaintedText()
	if got := runTexts(runs); len(got) != 2 || got[0] != "File" || got[1] != "Edit" {
		t.Fatalf("runs = %q, want [File Edit]", got)
	}
	checkRunsInside(t, mb, runs)
	testutil.AssertRunsInked(t, mb)
}
