package editors

import (
	"github.com/ricochet2200/glimmer/clock"
	"image/color"
	"time"
)

// Awareness records a remote (or local) user's selection so the Editor can
// render their cursor and selection highlight. The struct carries the
// payload RenderCtx and future fields read.
type Awareness struct {
	UserID    string
	Username  string
	Color     color.RGBA
	Selection Range
	UpdatedAt time.Time
}

// AwarenessLog distributes Awareness updates between Editor instances. The
// LocalAwarenessLog tracks only the local user; a networked log
// adds peer broadcasting.
//
// **invariant:** Local() and Remote() return disjoint sets (no UserID
// appears in both); Close() must be called exactly once when the log is
// no longer needed.
type AwarenessLog interface {
	Local() Awareness
	SetLocal(Awareness)
	Remote() []Awareness
	OnRemoteUpdate(handler func([]Awareness))
	Close()
}

// LocalAwarenessLog stores the local user's Awareness; remote returns nil.
//
// **invariant:** local holds the most-recently written Awareness for the
// local user; Remote() always returns nil for this implementation.
type LocalAwarenessLog struct {
	local Awareness
}

func NewLocalAwarenessLog() *LocalAwarenessLog { return &LocalAwarenessLog{} }

func (l *LocalAwarenessLog) Local() Awareness                         { return l.local }
func (l *LocalAwarenessLog) SetLocal(a Awareness)                     { l.local = a }
func (l *LocalAwarenessLog) Remote() []Awareness                      { return nil }
func (l *LocalAwarenessLog) OnRemoteUpdate(handler func([]Awareness)) { /* no-op */ }
func (l *LocalAwarenessLog) Close()                                   {}

// SharedAwarenessLog backs a shared-OpLog demo: every Editor
// bound to it sees every other editor's selection. Each editor sees a
// .Local() of its own and .Remote() of all the others, identified by
// UserID. In-process only.
//
// **invariant:** userID is stable for the log's lifetime; registry is
// non-nil for any log produced by NewSharedAwarenessLog.
type SharedAwarenessLog struct {
	registry *AwarenessRegistry
	userID   string
}

// AwarenessRegistry holds the shared state across SharedAwarenessLog
// instances. Wrapped so each editor's view stays scoped to its UserID.
//
// **invariant:** entries is non-nil after construction; every entry's
// UserID key matches the UserID stored inside the Awareness value.
type AwarenessRegistry struct {
	entries  map[string]Awareness
	handlers []func([]Awareness)
}

// NewSharedAwarenessRegistry constructs a fresh registry. Pass to
// NewSharedAwarenessLog for each Editor that should share state.
func NewSharedAwarenessRegistry() *AwarenessRegistry {
	return &AwarenessRegistry{entries: map[string]Awareness{}}
}

// NewSharedAwarenessLog returns an AwarenessLog scoped to userID against
// the given registry. Multiple editors with distinct userIDs see each
// other in their .Remote() calls.
func NewSharedAwarenessLog(reg *AwarenessRegistry, userID string) *SharedAwarenessLog {
	return &SharedAwarenessLog{registry: reg, userID: userID}
}

func (l *SharedAwarenessLog) Local() Awareness {
	if l.registry == nil {
		return Awareness{}
	}
	return l.registry.entries[l.userID]
}

func (l *SharedAwarenessLog) SetLocal(a Awareness) {
	if l.registry == nil {
		return
	}
	a.UserID = l.userID
	a.UpdatedAt = clock.Now()
	l.registry.entries[l.userID] = a
	for _, h := range l.registry.handlers {
		if h != nil {
			h(l.everyone())
		}
	}
}

// Remote returns every entry in the registry except this editor's own.
func (l *SharedAwarenessLog) Remote() []Awareness {
	if l.registry == nil {
		return nil
	}
	out := make([]Awareness, 0, len(l.registry.entries))
	for id, a := range l.registry.entries {
		if id == l.userID {
			continue
		}
		out = append(out, a)
	}
	return out
}

func (l *SharedAwarenessLog) everyone() []Awareness {
	out := make([]Awareness, 0, len(l.registry.entries))
	for _, a := range l.registry.entries {
		out = append(out, a)
	}
	return out
}

func (l *SharedAwarenessLog) OnRemoteUpdate(handler func([]Awareness)) {
	if l.registry == nil || handler == nil {
		return
	}
	l.registry.handlers = append(l.registry.handlers, handler)
}

func (l *SharedAwarenessLog) Close() {}
