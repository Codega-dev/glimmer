package charts

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
)

func TestTimeSpanRangeEndsAtTheClock(t *testing.T) {
	pinned := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t.Cleanup(clock.Set(clock.Fixed(pinned)))

	p := NewTimeSpanPicker("span")
	if got := p.Span(); got != time.Hour {
		t.Fatalf("Span() = %v, want 1h", got)
	}
	r := p.Range()
	wantStart := time.Date(2026, time.May, 28, 11, 0, 0, 0, time.UTC)
	if !r.Start.Equal(wantStart) {
		t.Errorf("Range().Start = %v, want %v", r.Start, wantStart)
	}
	if !r.End.Equal(pinned) {
		t.Errorf("Range().End = %v, want %v", r.End, pinned)
	}
}
