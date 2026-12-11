package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

func TestTimelineIconMarker(t *testing.T) {
	installTimelineTheme(t)
	tl := NewTimeline("tl")
	tl.SetEvents([]TimelineEvent{
		{ID: "e1", Actor: "Ana", Action: "approved", Target: "PO-118", Icon: "check_circle", Tone: ToneSuccess},
	})
	if tl.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", tl.Count())
	}
	row := tl.Children()[0].(*Container)
	dot := row.Children()[0].(*Avatar)
	if dot.Icon != "check_circle" {
		t.Fatalf("dot.Icon = %q, want check_circle", dot.Icon)
	}
	if dot.Size != tl.effDotSize() {
		t.Fatalf("dot.Size = %d, want %d", dot.Size, tl.effDotSize())
	}
}

func TestTimelineNoIconKeepsMarker(t *testing.T) {
	installTimelineTheme(t)
	tl := NewTimeline("tl")
	tl.SetEvents([]TimelineEvent{
		{ID: "e1", Actor: "Ana", Action: "approved", Target: "PO-118"},
	})
	row := tl.Children()[0].(*Container)
	dot := row.Children()[0].(*Avatar)
	if dot.Icon != "" {
		t.Fatalf("dot.Icon = %q, want empty (initials Avatar)", dot.Icon)
	}
	if dot.Label != "A" {
		t.Fatalf("dot.Label = %q, want A (initials of Ana)", dot.Label)
	}
}

func TestTimelineFeedIconMarker(t *testing.T) {
	installTimelineTheme(t)
	tl := NewTimeline("tl")
	tl.SetVariant(TimelineFeed)
	tl.SetEvents([]TimelineEvent{
		{ID: "e1", Actor: "Ana", Icon: "error", Tone: ToneError},
	})
	if tl.Count() != 1 {
		t.Fatalf("Count() = %d, want 1", tl.Count())
	}
	tl.Measure(render.Constraints{MaxW: 300, MaxH: 1000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 1000})
}
