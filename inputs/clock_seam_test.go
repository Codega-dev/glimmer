package inputs

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/timefmt"
)

// TestTreeAdaptiveTimeReadsTheClock: a Tree cell holding a moment earlier
// today renders the time-only Auto form, resolved against the pinned
// clock (the today form the now-pinned tree_time_format tests expect).
func TestTreeAdaptiveTimeReadsTheClock(t *testing.T) {
	pinned := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.Set(clock.Fixed(pinned)))

	prev := timefmt.ActiveLocale()
	loc := prev
	loc.Clock24 = false
	timefmt.SetActiveLocale(loc)
	t.Cleanup(func() { timefmt.SetActiveLocale(prev) })

	tt := NewTree("clockseam")
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name"}, {Title: "createdAt"}})
	tt.SetRoot(&TreeNode{Label: "root", Expanded: true, Children: []*TreeNode{
		{Label: "a", Texts: []string{"", "2026-05-28T09:00:00Z"}},
	}})
	tt.Refresh()

	rows := tt.VisibleNodes()
	if len(rows) != 1 {
		t.Fatalf("visible rows = %d, want 1", len(rows))
	}
	if got, want := timeCellText(t, tt, rows[0], 1), "9:00 AM"; got != want {
		t.Errorf("today cell = %q, want %q", got, want)
	}
}

// TestRecordButtonHoldReadsTheClock: setting the clock t0+3s after the
// press makes the hold label the 3-second text on the next Update.
func TestRecordButtonHoldReadsTheClock(t *testing.T) {
	t0 := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.Set(clock.Fixed(t0)))
	rb := NewRecordButton("rec")
	rb.Layout(render.Rect{X: 0, Y: 0, W: 40, H: 40})

	pressRecord(rb, render.Point{X: 5, Y: 5})
	if !rb.Recording() {
		t.Fatal("Recording() = false after press, want true")
	}
	clock.Set(clock.Fixed(t0.Add(3 * time.Second)))
	rb.Update()
	if got, want := rb.Label.Text, "00:03"; got != want {
		t.Errorf("hold label after 3s = %q, want %q", got, want)
	}
}
