package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestTextRunLineEllipsizesTheTrailingRun: with too little room the leading
// run keeps its natural width and the last run takes the remainder.
func TestTextRunLineEllipsizesTheTrailingRun(t *testing.T) {
	installTimelineTheme(t)
	line := newTextRunLine("runs")
	line.addRuns([]textRun{
		{Text: "Ada", Style: TextPartStrong},
		{Text: "an exceedingly long trailing run of words", Style: TextPartBody},
	})
	if len(line.Children()) != 2 {
		t.Fatalf("children = %d, want 2", len(line.Children()))
	}
	first, last := line.Children()[0].(*Label), line.Children()[1].(*Label)
	line.Layout(render.Rect{X: 0, Y: 0, W: 120, H: 16})
	if first.Bounds().W != first.Measure(render.Constraints{}).W {
		t.Errorf("first run is %d wide, want its natural width", first.Bounds().W)
	}
	if last.Bounds().W >= last.Measure(render.Constraints{}).W {
		t.Errorf("trailing run is %d wide, want narrower than natural", last.Bounds().W)
	}
	if end := last.Bounds().X + last.Bounds().W; end != 120 {
		t.Errorf("line ends at %d, want 120", end)
	}
}
