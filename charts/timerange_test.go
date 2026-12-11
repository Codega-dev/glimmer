package charts

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestTimeSpanPickerOpensOnItsDefault(t *testing.T) {
	p := NewTimeSpanPicker("p")
	if got := p.Span(); got != time.Hour {
		t.Errorf("opening span = %v, want one hour", got)
	}
	if p.Active() < 0 {
		t.Error("no preset is selected; Range() would have no answer")
	}
}

// TestTimeSpanPickerIsSegmented pins the one-segmented-control contract: the
// picker is a Small Segmented ButtonGroup; re-clicking the selected preset
// keeps it selected and publishes no range; picking "24h" publishes one 24h
// range.
func TestTimeSpanPickerIsSegmented(t *testing.T) {
	p := NewTimeSpanPicker("p")
	if p.Look != inputs.ButtonGroupSegmented {
		t.Errorf("Look = %v, want Segmented", p.Look)
	}
	if p.Size() != theme.ButtonSizeSmall {
		t.Errorf("Size = %v, want Small", p.Size())
	}

	var got []data.Range
	unsub := p.SubscribeRange(func(r data.Range) { got = append(got, r) })
	defer unsub()

	p.Layout(render.Rect{W: 320, H: 40})
	b := p.Bounds()
	at := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	press := func() {
		p.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: at})
	}

	active, span := p.Active(), p.Span()
	press() // same segment, wherever the middle lands
	if p.Active() != active {
		t.Errorf("re-click moved Active() from %d to %d, want it kept", active, p.Active())
	}
	if p.Span() != span {
		t.Errorf("re-click moved span from %v to %v, want it kept", span, p.Span())
	}
	if len(got) != 0 {
		t.Errorf("re-click published %d ranges, want none", len(got))
	}

	p.SetSpan(24 * time.Hour)
	if p.Active() < 0 || p.presets[p.Active()].Span != 24*time.Hour {
		t.Errorf("SetSpan(24h) left Active() = %d, want the 24h preset", p.Active())
	}
	if len(got) != 1 {
		t.Fatalf("selecting 24h published %d ranges, want 1", len(got))
	}
	if d := got[0].End.Sub(got[0].Start); d != 24*time.Hour {
		t.Errorf("published range width = %v, want 24h", d)
	}
}

// The picker holds a relative span and resolves it on every read. A dashboard
// saved with "last 6 hours" has to still mean the last six hours tomorrow;
// freezing a pair of timestamps at configure time is what makes saved
// dashboards quietly stale.
func TestTimeSpanPickerResolvesAgainstTheClock(t *testing.T) {
	p := NewTimeSpanPickerWith("p", DefaultRangePresets(), 6*time.Hour)
	if got := p.Span(); got != 6*time.Hour {
		t.Fatalf("span = %v, want 6h", got)
	}
	first := p.Range()
	if d := first.End.Sub(first.Start); d != 6*time.Hour {
		t.Errorf("range width = %v, want 6h", d)
	}
	time.Sleep(2 * time.Millisecond)
	second := p.Range()
	if !second.End.After(first.End) {
		t.Error("the window did not move with the clock — it froze at the first read")
	}
}

// The window is not optional. A Segmented group never clears on re-click:
// pressing the already-selected segment again keeps it, rather than leaving
// a chart with no range to query.
func TestTimeSpanPickerNeverEndsUpWithNoWindow(t *testing.T) {
	p := NewTimeSpanPicker("p")
	p.Layout(render.Rect{W: 320, H: 40})
	b := p.Bounds()
	at := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	press := func() {
		p.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: at})
	}

	press()
	picked, span := p.Active(), p.Span()
	press() // the same segment, which is now the selected one

	if p.Active() < 0 {
		t.Fatal("re-clicking the selected window left the picker with none")
	}
	if p.Active() != picked || p.Span() != span {
		t.Errorf("window moved from %v to %v on a re-click", span, p.Span())
	}
}

func TestTimeSpanPickerDrivesAChart(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	p := NewTimeSpanPickerWith("p", DefaultRangePresets(), time.Hour)

	unsub := p.Drive(c)
	defer unsub()
	if d := c.Query.Range.End.Sub(c.Query.Range.Start); d != time.Hour {
		t.Fatalf("Drive did not apply the opening window: got %v", d)
	}

	p.SetSpan(24 * time.Hour)
	if d := c.Query.Range.End.Sub(c.Query.Range.Start); d != 24*time.Hour {
		t.Errorf("picking 24h left the chart querying %v", d)
	}
}

// Picking a window is the reader choosing a different view, so it supersedes a
// zoom they dragged earlier — otherwise the new window arrives invisible
// behind the old zoom.
func TestPickingAWindowClearsAZoom(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	p := NewTimeSpanPicker("p")
	unsub := p.Drive(c)
	defer unsub()

	c.setXDomain(1, 2)
	if !c.Zoomed() {
		t.Fatal("precondition: the chart should be zoomed")
	}
	p.SetSpan(6 * time.Hour)
	if c.Zoomed() {
		t.Error("picking a window left the old zoom in force")
	}
}

// Clicking a segment has to move the window the chart queries, not just the
// highlight. The two are separate pieces of state — the group owns the
// selection, the picker owns the span — and letting them drift produced a
// control that showed "24h" while the chart kept asking for the last hour.
func TestClickingASegmentMovesTheQueriedWindow(t *testing.T) {
	c := NewChart("c")
	c.SetFrames(PreviewFrames()...)
	p := NewTimeSpanPicker("p")
	unsub := p.Drive(c)
	defer unsub()

	p.Layout(render.Rect{W: 320, H: 40})
	b := p.Bounds()
	// Walk the strip pressing each x until the selection lands somewhere other
	// than where it started, so the test does not depend on segment widths.
	start := p.Active()
	for x := b.X; x < b.X+b.W; x += 4 {
		p.OnMouseDown(&core.MouseEvent{
			Button: core.MouseButtonLeft,
			Pos:    render.Point{X: x, Y: b.Y + b.H/2},
		})
		if p.Active() != start {
			break
		}
	}
	if p.Active() == start {
		t.Skip("no segment other than the default was reachable at this width")
	}

	wantSpan := p.presets[p.Active()].Span
	if got := p.Span(); got != wantSpan {
		t.Fatalf("selection shows %v but the picker reports %v", wantSpan, got)
	}
	if got := c.Query.Range.End.Sub(c.Query.Range.Start); got != wantSpan {
		t.Errorf("the chart is querying %v while the control shows %v", got, wantSpan)
	}
}
