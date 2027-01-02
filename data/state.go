package data

import "sync"

// State is the load state of a source-bound widget's data.
//
// **invariant:** exactly one of Waiting, Ready or Failed holds at a time;
// Failed carries a non-nil error, and Ready means the last fetch answered
// successfully (an empty answer is Ready, not Failed).
type State int

const (
	// StateWaiting means a fetch is in flight and no answer has arrived yet.
	StateWaiting State = iota
	// StateReady means the last fetch answered successfully.
	StateReady
	// StateFailed means the last fetch answered with an error.
	StateFailed
)

// String returns "waiting", "ready" or "failed".
func (s State) String() string {
	switch s {
	case StateReady:
		return "ready"
	case StateFailed:
		return "failed"
	}
	return "waiting"
}

// StateReporter is implemented by a source-bound widget to report its data
// state: waiting, ready, or failed (with the error).
//
// **invariant:** while a fetch is in flight the widget reports StateWaiting
// (unless it already holds data from an earlier successful fetch, in which
// case it keeps reporting the state of that data); on an error answer it
// reports StateFailed with that error; on a successful answer it reports
// StateReady. A widget that holds rows from a previous successful fetch
// keeps painting them during a later fetch.
type StateReporter interface {
	// DataState returns the widget's current data state and, when the state
	// is StateFailed, the error the last fetch answered with.
	DataState() (State, error)
}

// FetchState is the shared holder for a widget's data state. Widgets that
// load through FetchAll keep one FetchState instead of their own flags, so
// waiting / ready / failed are recorded in one place.
//
// **invariant:** Begin marks waiting unless the holder already holds data
// from a successful fetch (HasData); Succeed marks ready and records data;
// Fail marks failed with the error and keeps any held data.
type FetchState struct {
	mu      sync.Mutex
	state   State
	err     error
	hasData bool
}

// NewFetchState returns a FetchState in the waiting state.
func NewFetchState() *FetchState { return &FetchState{state: StateWaiting} }

// Begin starts a fetch: the state becomes waiting unless data is already
// held from a successful fetch.
func (f *FetchState) Begin() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.hasData {
		f.state = StateWaiting
		f.err = nil
	}
}

// Succeed records a successful fetch (empty counts as success).
func (f *FetchState) Succeed() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = StateReady
	f.err = nil
	f.hasData = true
}

// Fail records a failed fetch, keeping any previously held data.
func (f *FetchState) Fail(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.state = StateFailed
	f.err = err
}

// Get reports the current state and error.
func (f *FetchState) Get() (State, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.state, f.err
}

// Waiting reports whether a fetch is in flight with no data held yet.
func (f *FetchState) Waiting() bool {
	s, _ := f.Get()
	return s == StateWaiting
}
