package inputs

import (
	"github.com/ricochet2200/glimmer/data"
)

// StepSource feeds step membership to a Stepper. It is a
// data.PagedSource[data.Row] so a rail can observe a shared record —
// workflow states from a server subscription, or an in-memory slice —
// instead of owning its own copy. One row per step: label from row.Label,
// key from row.Key. Step content pages stay manually composed (AddStep's
// content arg); the source owns membership, labels, and keys only, so
// each page keeps binding its own record independently (the two-level
// binding rule: the source decides how many steps, each step decides
// what it shows).
//
// Page is asynchronous: it returns immediately and invokes done later,
// possibly from another goroutine. A source that delivers from background
// goroutines implements data.Poller so Stepper.Update can drain its queue
// on the UI goroutine.
//
// **invariant:** for a given step the source returns the same Key on
// every Page call. Rows with an empty Key are skipped (keys are identity;
// IndexOfStepKey never matches "").
type StepSource interface {
	data.PagedSource[data.Row]
}

// SetSource binds step membership to src: one step per row, keyed by
// row.Key and labelled by row.Label. Pages load once on bind; Changes()
// deltas (insert / update / remove / reload) re-sync after that. Sync is
// key-stable: content pages travel with their key (matched, never
// rebuilt), labels update in place, order converges to source order, and
// the active step is preserved by key (clamped when its key is gone).
//
// While bound, manual AddStep/InsertStep/RemoveStep still work but a
// source that echoes them back will double-add — pick one writer per
// rail. Binding drops pre-existing unkeyed steps (in source mode the
// binding owns membership, mirroring Container.SetSource).
//
// Pass nil to detach: the subscription is dropped and the rail is left
// at its current steps. Sources that deliver from background goroutines
// must implement data.Poller; Stepper.Update drains it each frame.
func (s *Stepper) SetSource(src StepSource) {
	if s.stepUnsub != nil {
		s.stepUnsub()
		s.stepUnsub = nil
	}
	s.stepSource = src
	if src == nil {
		s.stepRows = nil
		return
	}
	s.stepUnsub = src.Changes().Subscribe(s.onStepSourceChange)
	s.fetchSteps(src)
}

// fetchSteps reads the source's complete step set (data.FetchAll) and
// syncs the rail to it. A single Page with limit 0 is not "everything" for
// every source — a server source substitutes its own page size — so the
// rail always walks to exhaustion.
func (s *Stepper) fetchSteps(src StepSource) {
	s.fetch.Begin()
	data.FetchAll[data.Row](src, "", func(items []data.Row, err error) {
		if err != nil {
			s.fetch.Fail(err)
			return
		}
		if s.stepSource != src {
			return
		}
		s.fetch.Succeed()
		s.stepRows = append([]data.Row(nil), items...)
		s.syncSteps(s.stepRows)
	})
}

// Source returns the bound StepSource, or nil when unbound.
func (s *Stepper) Source() StepSource { return s.stepSource }

// DataState reports the bound source's load state.
func (s *Stepper) DataState() (data.State, error) { return s.fetch.Get() }

// Update pumps a bound source's Poller so async fetches and queued change
// broadcasts drain on the UI goroutine, then runs the base update. A
// server-backed rail needs this: without a per-frame pump the SetSource
// callbacks never land and the rail stays empty. Mirrors Chat.Update.
func (s *Stepper) Update() {
	data.PollIfPoller(s.stepSource)
	if s.waitingData() {
		s.dataTick++
	}
	s.BaseWidget.Update()
}

// syncSteps converges membership on rows: drops keyed steps whose key is
// gone (and unkeyed manual steps — binding owns membership), adds missing
// keys with nil content pages, updates labels in place, moves steps to
// source order carrying their content pages, and restores the active step
// by key. Rails are small, so every change re-syncs wholesale instead of
// windowing.
func (s *Stepper) syncSteps(rows []data.Row) {
	activeKey := s.ActiveKey()
	desired := make([]data.Row, 0, len(rows))
	seen := map[data.Key]bool{}
	for _, r := range rows {
		if r.Key == "" || seen[r.Key] {
			continue
		}
		seen[r.Key] = true
		desired = append(desired, r)
	}
	want := map[data.Key]bool{}
	for _, r := range desired {
		want[r.Key] = true
	}
	for i := len(s.nodes) - 1; i >= 0; i-- {
		k := data.Key(s.StepKey(i))
		if k == "" || !want[k] {
			s.RemoveStep(i)
		}
	}
	for pos, r := range desired {
		idx := s.IndexOfStepKey(string(r.Key))
		if idx < 0 {
			s.AddStep(r.Label, nil)
			idx = len(s.nodes) - 1
			s.SetStepKey(idx, string(r.Key))
		}
		if idx != pos {
			s.moveStep(idx, pos)
		}
		s.SetStepLabel(pos, r.Label)
		s.SetStepKey(pos, string(r.Key))
	}
	if activeKey != "" {
		s.SetActiveKey(activeKey)
	}
	s.stepRows = append([]data.Row(nil), rows...)
	s.Repaint()
}

// onStepSourceChange routes source deltas through the last-fetched row
// order, then re-syncs. Insert/Update carry their Item; Remove drops the
// key; Reload re-pages from scratch. A nil-Item update only repaints.
func (s *Stepper) onStepSourceChange(ch data.Change[data.Row]) {
	if s.stepSource == nil {
		return
	}
	switch ch.Kind {
	case data.ChangeInsert:
		if ch.Item == nil {
			return
		}
		idx := ch.Index
		if idx < 0 || idx > len(s.stepRows) {
			idx = len(s.stepRows)
		}
		s.stepRows = append(s.stepRows, data.Row{})
		copy(s.stepRows[idx+1:], s.stepRows[idx:])
		s.stepRows[idx] = *ch.Item
		s.syncSteps(s.stepRows)
	case data.ChangeUpdate:
		if ch.Item == nil {
			s.Repaint()
			return
		}
		for i, r := range s.stepRows {
			if r.Key == ch.Key {
				s.stepRows[i] = *ch.Item
				break
			}
		}
		s.syncSteps(s.stepRows)
	case data.ChangeRemove:
		for i, r := range s.stepRows {
			if r.Key == ch.Key {
				s.stepRows = append(s.stepRows[:i], s.stepRows[i+1:]...)
				break
			}
		}
		s.syncSteps(s.stepRows)
	case data.ChangeReload:
		s.fetchSteps(s.stepSource)
	}
}
