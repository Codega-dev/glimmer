package inputs

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// flakyStrings fails its first fetch, then serves items.
type flakyStrings struct {
	items   []string
	fails   int
	calls   int
	changes core.Publisher[data.Change[string]]
}

func (s *flakyStrings) Changes() *core.Publisher[data.Change[string]] { return &s.changes }
func (s *flakyStrings) Page(_ data.Key, offset, limit int, done func(data.Page[string], error)) {
	s.calls++
	if s.fails > 0 {
		s.fails--
		done(data.Page[string]{}, errors.New("boom"))
		return
	}
	end := len(s.items)
	if offset > end {
		offset = end
	}
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}
	done(data.Page[string]{Items: s.items[offset:end], Total: len(s.items)}, nil)
}

func TestDataErrorRetryAsksSourceAgain(t *testing.T) {
	src := &flakyStrings{items: []string{"One", "Two"}, fails: 1}
	s := NewSelectableList("retry-list", nil)
	s.SetSource(src)
	if st, _ := s.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	if len(s.Options) != 0 {
		t.Fatalf("options = %v, want none while failed", s.Options)
	}
	d := s.dataErrorFor()
	if d.label.Text != DataErrorText {
		t.Errorf("label = %q, want %q", d.label.Text, DataErrorText)
	}
	if d.retry.Label.Text != DataRetryLabel {
		t.Errorf("retry label = %q, want %q", d.retry.Label.Text, DataRetryLabel)
	}
	d.retry.TriggerClick()
	if st, _ := s.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(s.Options) != 2 {
		t.Fatalf("options after retry = %v, want 2", s.Options)
	}
}

func TestDataErrorBuildLiteralsMatchConstants(t *testing.T) {
	d := NewDataError("lit-check")
	if d.label.Text != DataErrorText {
		t.Errorf("Build label = %q, want DataErrorText %q", d.label.Text, DataErrorText)
	}
	if d.retry.Label.Text != DataRetryLabel {
		t.Errorf("Build retry = %q, want DataRetryLabel %q", d.retry.Label.Text, DataRetryLabel)
	}
}

func TestButtonGroupRetryAsksSourceAgain(t *testing.T) {
	src := &flakyStrings{items: []string{"Home", "Away"}, fails: 1}
	bg := NewButtonGroup("retry-group", 0)
	bg.SetSource(src)
	if st, _ := bg.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	bg.dataErrorFor().icon.TriggerClick()
	if st, _ := bg.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if bg.Len() != 2 {
		t.Fatalf("buttons after retry = %d, want 2", bg.Len())
	}
}
