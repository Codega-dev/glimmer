package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/theme"
)

// collectionSeam is the read half of the collection-widget rule
// (docs/kb/glimmer-files-and-catalog.md, "Data-driven containers"): the
// binding reads back through Source(), Update drains it, and the variant is
// reached through the SetVariant / Variant pair. SetSource is asserted
// separately below because Container's binds a row template alongside the
// source.
type collectionSeam[Src, V any] interface {
	Source() Src
	Update()
	SetVariant(V)
	Variant() V
}

// Compile-time proof every collection widget carries the four verbs.
var (
	_ collectionSeam[DataSource, TreeVariant]                            = (*Tree)(nil)
	_ collectionSeam[ChatSource, ChatVariant]                            = (*Chat)(nil)
	_ collectionSeam[TimelineSource, TimelineVariant]                    = (*Timeline)(nil)
	_ collectionSeam[KanbanSource, KanbanVariant]                        = (*Kanban)(nil)
	_ collectionSeam[StepSource, StepperVariant]                         = (*Stepper)(nil)
	_ collectionSeam[TabSource, TabVariant]                              = (*TabView)(nil)
	_ collectionSeam[data.PagedSource[string], SelectableIndicator]      = (*SelectableList)(nil)
	_ collectionSeam[DataSource, NotificationListVariant]                = (*NotificationList)(nil)
	_ collectionSeam[data.PagedSource[string], theme.TextInputVariant]   = (*ComboBox)(nil)
	_ collectionSeam[data.PagedSource[data.Row], theme.ContainerVariant] = (*Container)(nil)

	_ func(*Tree, DataSource)                                    = (*Tree).SetSource
	_ func(*Chat, ChatSource)                                    = (*Chat).SetSource
	_ func(*Timeline, TimelineSource)                            = (*Timeline).SetSource
	_ func(*Kanban, KanbanSource)                                = (*Kanban).SetSource
	_ func(*Stepper, StepSource)                                 = (*Stepper).SetSource
	_ func(*TabView, TabSource)                                  = (*TabView).SetSource
	_ func(*SelectableList, data.PagedSource[string])            = (*SelectableList).SetSource
	_ func(*NotificationList, DataSource)                        = (*NotificationList).SetSource
	_ func(*ComboBox, data.PagedSource[string])                  = (*ComboBox).SetSource
	_ func(*Container, data.PagedSource[data.Row], ItemTemplate) = (*Container).SetSource
)

// A bound source reads back through Source() and detaches with nil — the
// runtime half of the seam, on the widget whose source used to be a field.
func TestCollectionWidgetsShareTheSeam(t *testing.T) {
	tt := NewTree("seam")
	if tt.Source() != nil {
		t.Fatal("a fresh Tree should report no source")
	}
	src := &SliceSource[Row]{
		Items: []Row{{Key: "a", Label: "A"}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	}
	tt.SetSource(src)
	if tt.Source() != DataSource(src) {
		t.Fatal("Source() should return the bound source")
	}
	tt.SetSource(nil)
	if tt.Source() != nil {
		t.Fatal("SetSource(nil) should detach")
	}

	c := NewChat("seam-chat")
	c.SetVariant(ChatFlat)
	if c.Variant() != ChatFlat {
		t.Fatal("Chat.SetVariant should read back through Variant()")
	}
	if got, want := c.effFillIncoming(), theme.ColorValueForColor(theme.Active().Tokens.Surface); got != want {
		t.Fatalf("a Flat chat's incoming bubble should derive Surface, got %+v", got)
	}
}
