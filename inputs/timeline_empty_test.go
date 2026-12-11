package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// timelineEmptyTheme installs SpacingBase 4 with material icons (the action
// button resolves theme.IconAdd) and restores the previous theme.
func timelineEmptyTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}, Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// timelineHeldSource holds its pages until released, so a Timeline can be
// held mid-load with loading true.
type timelineHeldSource struct {
	changes core.Publisher[data.Change[TimelineEvent]]
	pending []func(data.Page[TimelineEvent], error)
}

func (s *timelineHeldSource) Changes() *core.Publisher[data.Change[TimelineEvent]] {
	return &s.changes
}

func (s *timelineHeldSource) Page(_ data.Key, _, _ int, done func(data.Page[TimelineEvent], error)) {
	s.pending = append(s.pending, done)
}

func (s *timelineHeldSource) releaseEmpty() {
	held := s.pending
	s.pending = nil
	for _, done := range held {
		done(data.Page[TimelineEvent]{Total: 0}, nil)
	}
}

func timelineEmptyState(tl *Timeline) (*EmptyState, bool) {
	e, _ := core.FindByID(tl, tl.ID()+"-empty").(*EmptyState)
	if e == nil {
		// Not built yet: definitely not listed.
		return nil, false
	}
	for _, ch := range tl.Children() {
		if ch == core.Widget(e) {
			return e, true
		}
	}
	return e, false
}

func TestTimelineEmptyHiddenByDefault(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.SetEvents(nil)
	if _, listed := timelineEmptyState(tl); listed {
		t.Fatal("fresh Timeline lists an empty state with EmptyTitle empty")
	}
	if len(tl.Children()) != 0 {
		t.Fatalf("Children() = %d, want 0 (today's look is kept)", len(tl.Children()))
	}
	sz := tl.Measure(render.Constraints{MaxW: 300})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
	if len(tl.Children()) != 0 {
		t.Fatalf("after layout Children() = %d, want 0", len(tl.Children()))
	}
}

func TestTimelineEmptyShownWhenEmpty(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.EmptyTitle = "No events yet"
	tl.EmptyHint = "Events will show up here"
	tl.EmptyAction = "Create event"
	tl.SetEvents(nil)
	e, listed := timelineEmptyState(tl)
	if e == nil || !listed {
		t.Fatalf("empty Timeline with EmptyTitle: built %v listed %v, want both", e != nil, listed)
	}
	if len(tl.Children()) != 1 {
		t.Fatalf("Children() = %d, want 1 (the empty state)", len(tl.Children()))
	}
	if got := e.Title; got != "No events yet" {
		t.Errorf("empty Title = %q, want %q", got, "No events yet")
	}
	sz := tl.Measure(render.Constraints{MaxW: 300})
	tl.Layout(render.Rect{X: 0, Y: 0, W: 300, H: sz.H})
	eb := e.Bounds()
	tb := tl.Bounds()
	if !timelineRectInside(eb, tb) {
		t.Fatalf("empty bounds %+v not inside timeline %+v", eb, tb)
	}
	// Rebuild must not duplicate the empty state.
	tl.SetEvents(nil)
	if len(tl.Children()) != 1 {
		t.Fatalf("after re-set Children() = %d, want 1", len(tl.Children()))
	}
}

func timelineRectInside(inner, outer render.Rect) bool {
	return inner.X >= outer.X && inner.Y >= outer.Y &&
		inner.Right() <= outer.Right() && inner.Bottom() <= outer.Bottom()
}

func TestTimelineEmptyHiddenWithContent(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.EmptyTitle = "No events yet"
	tl.SetEvents([]TimelineEvent{{ID: "a", Actor: "Ada", Title: "Opened"}})
	if _, listed := timelineEmptyState(tl); listed {
		t.Fatal("Timeline with an event still lists its empty state")
	}
	if len(tl.Children()) != 1 {
		t.Fatalf("Children() = %d, want 1 row", len(tl.Children()))
	}
	if _, ok := tl.Children()[0].(*Container); !ok {
		t.Fatalf("Children()[0] = %T, want the event row Container", tl.Children()[0])
	}
}

func TestTimelineEmptyHiddenAgainWhenContentArrives(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.EmptyTitle = "No events yet"
	tl.SetEvents(nil)
	e, listed := timelineEmptyState(tl)
	if e == nil || !listed {
		t.Fatalf("empty Timeline: built %v listed %v, want both", e != nil, listed)
	}
	tl.SetEvents([]TimelineEvent{{ID: "a", Actor: "Ada"}})
	if _, listed := timelineEmptyState(tl); listed {
		t.Error("Timeline with content still lists its empty state in Children")
	}
	owned := false
	for _, w := range tl.AllChildren() {
		if w == core.Widget(e) {
			owned = true
		}
	}
	if !owned {
		t.Error("AllChildren no longer lists the owned empty state")
	}
}

func TestTimelineEmptyHiddenWhileLoading(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.EmptyTitle = "No events yet"
	src := &timelineHeldSource{}
	tl.SetSource(src)
	if len(src.pending) == 0 {
		t.Fatal("SetSource did not page the source")
	}
	if _, listed := timelineEmptyState(tl); listed {
		t.Fatal("Timeline lists its empty state while loading")
	}
	src.releaseEmpty()
	if _, listed := timelineEmptyState(tl); !listed {
		t.Fatal("Timeline does not list its empty state after an empty load")
	}
	// Content arriving from the source hides it again.
	src2 := NewTimelineSliceSource(TimelineEvent{ID: "a", Actor: "Ada"})
	tl.SetSource(src2)
	if _, listed := timelineEmptyState(tl); listed {
		t.Fatal("Timeline with a sourced event still lists its empty state")
	}
}

func TestTimelineEmptyActionPublishes(t *testing.T) {
	timelineEmptyTheme(t)
	tl := NewTimeline("tl")
	tl.EmptyTitle = "No events yet"
	tl.EmptyAction = "Create event"
	tl.SetEvents(nil)
	n := 0
	unsub := tl.SubscribeEmptyAction(func() { n++ })
	defer unsub()
	e, listed := timelineEmptyState(tl)
	if e == nil || !listed {
		t.Fatalf("empty Timeline: built %v listed %v, want both", e != nil, listed)
	}
	btn, ok := core.FindByID(e, "tl-empty-action").(*Button)
	if !ok {
		t.Fatal("no tl-empty-action button")
	}
	btn.TriggerClick()
	if n != 1 {
		t.Fatalf("EmptyAction published %d times after one click, want 1", n)
	}
}
