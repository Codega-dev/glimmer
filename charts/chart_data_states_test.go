package charts

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
)

// retryFlakyFrames fails its first query, then serves frames.
type retryFlakyFrames struct {
	frames  []data.Frame
	fails   int
	changes core.Publisher[data.Change[data.Frame]]
}

func (s *retryFlakyFrames) Changes() *core.Publisher[data.Change[data.Frame]] { return &s.changes }
func (s *retryFlakyFrames) QueryFrames(_ data.SeriesQuery, done func([]data.Frame, error)) {
	if s.fails > 0 {
		s.fails--
		done(nil, errors.New("boom"))
		return
	}
	done(s.frames, nil)
}

func TestChartRetryAsksSourceAgain(t *testing.T) {
	src := &retryFlakyFrames{frames: []data.Frame{data.NewFrame("",
		data.NumberField("value", []float64{1, 2, 3}))}, fails: 1}
	c := NewChart("retry-chart")
	c.Layers = []Layer{{Mark: MarkLine, Y: "value"}}
	c.SetSource(src)
	if st, _ := c.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	if len(c.Frames()) != 0 {
		t.Fatalf("frames while failed = %d, want 0", len(c.Frames()))
	}
	de := c.dataErrorFor()
	if de.RetryButton() == nil {
		t.Fatal("no retry button on failed chart")
	}
	de.RetryButton().TriggerClick()
	if st, _ := c.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(c.Frames()) != 1 {
		t.Fatalf("frames after retry = %d, want 1", len(c.Frames()))
	}
}

func TestScatter3DRetryAsksSourceAgain(t *testing.T) {
	src := &retryFlakyFrames{frames: []data.Frame{data.NewFrame("",
		data.NumberField("x", []float64{1, 2}),
		data.NumberField("y", []float64{2, 3}),
		data.NumberField("z", []float64{1, 2}))}, fails: 1}
	s := NewScatter3D("retry-scatter")
	s.SetSource(src)
	if st, _ := s.DataState(); st != data.StateFailed {
		t.Fatalf("state = %v, want failed", st)
	}
	de := s.dataErrorFor()
	if de.RetryButton() == nil {
		t.Fatal("no retry button on failed scatter")
	}
	de.RetryButton().TriggerClick()
	if st, _ := s.DataState(); st != data.StateReady {
		t.Fatalf("state after retry = %v, want ready", st)
	}
	if len(s.frames) != 1 {
		t.Fatalf("frames after retry = %d, want 1", len(s.frames))
	}
}
