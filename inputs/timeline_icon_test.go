package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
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
	expectedID := tl.ID() + ".dot.0.e1"
	if dot.ID() != expectedID {
		t.Fatalf("dot.ID = %q, want %s", dot.ID(), expectedID)
	}
	fill, _, onSoft := toneColors(theme.Active().Tokens, ToneSuccess)
	expectedFill := theme.ColorValueForColor(fill)
	expectedOnSoft := theme.LiteralColor(onSoft)
	if dot.Fill != expectedFill {
		t.Fatalf("dot.Fill = %v, want %v (toneColors soft)", dot.Fill, expectedFill)
	}
	if dot.TextColor != expectedOnSoft {
		t.Fatalf("dot.TextColor = %v, want %v (toneColors on-soft)", dot.TextColor, expectedOnSoft)
	}
}

func TestTimelineNoIconKeepsMarker(t *testing.T) {
	installTimelineTheme(t)
	tl := NewTimeline("tl")
	tl.SetEvents([]TimelineEvent{
		{ID: "e1", Actor: "Ana", Action: "approved", Target: "PO-118", Tone: ToneSuccess},
	})
	row := tl.Children()[0].(*Container)
	dot := row.Children()[0].(*Avatar)
	if dot.Icon != "" {
		t.Fatalf("dot.Icon = %q, want empty (initials Avatar)", dot.Icon)
	}
	if dot.Label != "A" {
		t.Fatalf("dot.Label = %q, want A (initials of Ana)", dot.Label)
	}
	// Tone has no effect when Icon is empty: the marker should still show initials regardless of Tone.
	tl.SetEvents([]TimelineEvent{
		{ID: "e1", Actor: "Ana", Action: "approved", Target: "PO-118"},
	})
	row = tl.Children()[0].(*Container)
	dot = row.Children()[0].(*Avatar)
	if dot.Icon != "" {
		t.Fatalf("dot.Icon = %q, want empty (initials Avatar without Tone)", dot.Icon)
	}
	if dot.Label != "A" {
		t.Fatalf("dot.Label = %q, want A (initials of Ana without Tone)", dot.Label)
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
	row := tl.Children()[0].(*Container)
	dot := row.Children()[0].(*Avatar)
	if dot.Icon != "error" {
		t.Fatalf("dot.Icon = %q, want error", dot.Icon)
	}
	_, _, onSoft := toneColors(theme.Active().Tokens, ToneError)
	expectedOnSoft := theme.LiteralColor(onSoft)
	if dot.TextColor != expectedOnSoft {
		t.Fatalf("dot.TextColor = %v, want %v (toneColors on-soft for Feed)", dot.TextColor, expectedOnSoft)
	}
}
