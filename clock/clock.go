package clock

import (
	"sync/atomic"
	"time"
)

// active holds the current clock function, or nil for the wall clock.
var active atomic.Pointer[func() time.Time]

// Now returns the current time from the active clock: time.Now unless Set has replaced it.
func Now() time.Time {
	if p := active.Load(); p != nil {
		return (*p)()
	}
	return time.Now()
}

// Set makes fn the active clock until the returned restore is called; restore puts back the clock that was
// active when Set was called. A nil fn means time.Now. Calls nest: restore in reverse order.
func Set(fn func() time.Time) (restore func()) {
	prev := active.Load()
	if fn == nil {
		active.Store(nil)
	} else {
		active.Store(&fn)
	}
	return func() {
		active.Store(prev)
	}
}

// Fixed returns a clock that always reads t (tests and shot scenes pin with Set(Fixed(t))).
func Fixed(t time.Time) func() time.Time {
	return func() time.Time { return t }
}
