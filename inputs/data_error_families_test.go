package inputs

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// flakyChat fails its first Page, then serves messages.
type flakyChat struct {
	items   []ChatMessage
	fails   int
	changes core.Publisher[data.Change[ChatMessage]]
}

func (s *flakyChat) Changes() *core.Publisher[data.Change[ChatMessage]] { return &s.changes }
func (s *flakyChat) Page(_ data.Key, offset, limit int, done func(data.Page[ChatMessage], error)) {
	if s.fails > 0 {
		s.fails--
		done(data.Page[ChatMessage]{}, errors.New("boom"))
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[ChatMessage]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

// flakyTimeline fails its first Page, then serves events.
type flakyTimeline struct {
	items   []TimelineEvent
	fails   int
	changes core.Publisher[data.Change[TimelineEvent]]
}

func (s *flakyTimeline) Changes() *core.Publisher[data.Change[TimelineEvent]] { return &s.changes }
func (s *flakyTimeline) Page(_ data.Key, offset, limit int, done func(data.Page[TimelineEvent], error)) {
	if s.fails > 0 {
		s.fails--
		done(data.Page[TimelineEvent]{}, errors.New("boom"))
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[TimelineEvent]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

// flakyKanban fails its first Page, then serves cards.
type flakyKanban struct {
	items   []KanbanCard
	fails   int
	changes core.Publisher[data.Change[KanbanCard]]
}

func (s *flakyKanban) Changes() *core.Publisher[data.Change[KanbanCard]] { return &s.changes }
func (s *flakyKanban) Page(_ data.Key, offset, limit int, done func(data.Page[KanbanCard], error)) {
	if s.fails > 0 {
		s.fails--
		done(data.Page[KanbanCard]{}, errors.New("boom"))
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[KanbanCard]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

// flakyRows fails its first Page, then serves rows.
type flakyRows struct {
	items   []data.Row
	fails   int
	changes core.Publisher[data.Change[data.Row]]
}

func (s *flakyRows) Changes() *core.Publisher[data.Change[data.Row]] { return &s.changes }
func (s *flakyRows) Page(_ data.Key, offset, limit int, done func(data.Page[data.Row], error)) {
	if s.fails > 0 {
		s.fails--
		done(data.Page[data.Row]{}, errors.New("boom"))
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[data.Row]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

func TestChatRetryAsksSourceAgain(t *testing.T) {
	installChatTheme(t)
	src := &flakyChat{items: []ChatMessage{{ID: "u1", Role: ChatRoleUser, Text: "hi"}}, fails: 1}
	c := NewChat("retry-chat")
	c.SetSource(src)
	if st, _ := c.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	if len(c.Messages()) != 0 {
		t.Fatalf("messages while failed = %d, want 0", len(c.Messages()))
	}
	c.dataErrorFor().retry.TriggerClick()
	if st, _ := c.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(c.Messages()) != 1 {
		t.Fatalf("messages after retry = %d, want 1", len(c.Messages()))
	}
}

func TestTimelineRetryAsksSourceAgain(t *testing.T) {
	src := &flakyTimeline{items: []TimelineEvent{{ID: "a", Actor: "Ada", Title: "Opened"}}, fails: 1}
	tl := NewTimeline("retry-timeline")
	tl.SetSource(src)
	if st, _ := tl.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	tl.dataErrorFor().retry.TriggerClick()
	if st, _ := tl.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if tl.Count() != 1 {
		t.Fatalf("events after retry = %d, want 1", tl.Count())
	}
}

func TestKanbanRetryAsksSourceAgain(t *testing.T) {
	src := &flakyKanban{items: []KanbanCard{{Key: "a", Column: "todo", Title: "Fix"}}, fails: 1}
	kb := NewKanban("retry-kanban")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetSource(src)
	if st, _ := kb.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	kb.dataErrorFor().retry.TriggerClick()
	if st, _ := kb.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(kb.Cards()) != 1 {
		t.Fatalf("cards after retry = %d, want 1", len(kb.Cards()))
	}
}

func TestContainerRetryAsksSourceAgain(t *testing.T) {
	src := &flakyRows{items: []data.Row{{Key: "1", Label: "One"}}, fails: 1}
	c := NewContainer("retry-container")
	c.SetSource(src, func() (core.Widget, func(data.Row)) {
		l := NewLabel("retry-row", "")
		return l, func(r data.Row) { l.SetText(r.Label) }
	})
	if st, _ := c.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	c.dataErrorFor().retry.TriggerClick()
	if st, _ := c.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(c.rows.order) != 1 {
		t.Fatalf("rows after retry = %d, want 1", len(c.rows.order))
	}
}

func TestComboBoxRetryAsksSourceAgain(t *testing.T) {
	src := &flakyStrings{items: []string{"Alpha", "Beta"}, fails: 1}
	c := NewComboBox("retry-combo", nil)
	c.SetSource(src)
	if st, _ := c.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	c.dataErrorFor().icon.TriggerClick()
	if st, _ := c.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(c.Options()) != 2 {
		t.Fatalf("options after retry = %d, want 2", len(c.Options()))
	}
}
