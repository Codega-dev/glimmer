package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
)

func TestTimelineSetSourcePagesIn(t *testing.T) {
	tl := NewTimeline("tl")
	src := NewTimelineSliceSource(
		TimelineEvent{ID: "a", Actor: "Ada", Title: "Opened"},
		TimelineEvent{ID: "b", Actor: "Bob", Title: "Commented"},
	)
	tl.SetSource(src)
	if tl.Count() != 2 || len(tl.Children()) != 2 {
		t.Fatalf("after bind: count=%d children=%d, want 2/2", tl.Count(), len(tl.Children()))
	}
	if tl.Source() != src {
		t.Fatal("Source() did not return the bound source")
	}
}

func TestTimelineSourceInsertPropagates(t *testing.T) {
	tl := NewTimeline("tl")
	src := NewTimelineSliceSource(TimelineEvent{ID: "a", Actor: "Ada"})
	tl.SetSource(src)
	src.Append(TimelineEvent{ID: "b", Actor: "Bob", Body: "hi"})
	if tl.Count() != 2 {
		t.Fatalf("Count() = %d, want 2 after source append", tl.Count())
	}
	got := tl.Events()
	if got[1].ID != "b" || got[1].Body != "hi" {
		t.Fatalf("Events()[1] = %+v, want the appended event", got[1])
	}
}

func TestTimelineSourceReloadPropagates(t *testing.T) {
	tl := NewTimeline("tl")
	src := NewTimelineSliceSource(TimelineEvent{ID: "a", Actor: "Ada"})
	tl.SetSource(src)
	src.SetAll([]TimelineEvent{
		{ID: "x", Actor: "X", Title: "Fresh"},
	})
	if tl.Count() != 1 || tl.Events()[0].ID != "x" {
		t.Fatalf("after SetAll: %+v, want the fresh log", tl.Events())
	}
	src.Clear()
	if tl.Count() != 0 {
		t.Fatalf("Count() = %d, want 0 after source clear", tl.Count())
	}
}

func TestTimelineSetSourceNilDetaches(t *testing.T) {
	tl := NewTimeline("tl")
	src := NewTimelineSliceSource(TimelineEvent{ID: "a", Actor: "Ada"})
	tl.SetSource(src)
	tl.SetSource(nil)
	src.Append(TimelineEvent{ID: "b", Actor: "Bob"})
	if tl.Count() != 1 {
		t.Fatalf("Count() = %d, want 1 — detached feed must not follow", tl.Count())
	}
}

func TestTimelineSliceSourceMintsIDs(t *testing.T) {
	src := NewTimelineSliceSource(TimelineEvent{Actor: "NoID"})
	var got data.Page[TimelineEvent]
	src.Page("", 0, 0, func(p data.Page[TimelineEvent], err error) { got = p })
	if len(got.Items) != 1 || got.Items[0].ID == "" {
		t.Fatalf("Page() = %+v, want one event with a minted ID", got)
	}
}
