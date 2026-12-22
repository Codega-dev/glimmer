package action

import (
	"context"
	"fmt"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

// FallbackFunc answers action ids that have no bound handler at its scope,
// declared or not. It reports handled=false to decline so resolution keeps
// walking up the parent chain. This is how a host forwards unknown ids.
type FallbackFunc func(ctx context.Context, id string, args Args) (Result, bool, error)

// Failure reports one action the registry ran itself from a key chord whose
// handler (or fallback) returned an error. ID is the action id and Err is the
// error the run returned.
//
// **invariant:** published exactly once per failed key-run action, on the UI
// goroutine, through SubscribeFailed.
type Failure struct {
	ID  string
	Err error
}

// Registry maps action ids to scoped handlers. An application owns one via
// New; there is no package-level registry.
//
// Handlers bind at a widget scope (Handle with a non-nil scope) or
// application-wide (nil scope). Resolve walks from a widget up its parents
// and finally tries application-wide handlers, so the nearest enabled
// handler wins without registration ordering.
//
// **invariant:** declaration order never changes behaviour; resolution
// follows the widget parent chain from the start widget to the root, then
// application-wide handlers.
// **invariant:** the registry is used on the UI goroutine only.
type Registry struct {
	actions    []Action
	byID       map[string]int
	handlers   map[core.Widget]map[string]Handler
	fallbacks  map[core.Widget][]*fallbackEntry
	appHandler map[string]Handler
	appFall    []*fallbackEntry
	sealed     map[core.Widget]bool
	chordToID  map[Chord]string
	idToChord  map[string]Chord
	changed    core.Publisher[struct{}]
	failed     core.Publisher[Failure]
}

type fallbackEntry struct {
	fn FallbackFunc
}

// New returns an empty Registry.
func New() *Registry {
	return &Registry{
		byID:       map[string]int{},
		handlers:   map[core.Widget]map[string]Handler{},
		fallbacks:  map[core.Widget][]*fallbackEntry{},
		appHandler: map[string]Handler{},
		sealed:     map[core.Widget]bool{},
		chordToID:  map[Chord]string{},
		idToChord:  map[string]Chord{},
	}
}

// Declare records Action a. An id is declared once; a second declaration of
// the same id is an error. Only FieldString, FieldBool, FieldInt, FieldFloat
// and FieldEnum parameter types are accepted; any other type is an error.
func (r *Registry) Declare(a Action) error {
	if a.ID == "" {
		return fmt.Errorf("action: empty id")
	}
	if _, dup := r.byID[a.ID]; dup {
		return fmt.Errorf("action: duplicate declaration %q", a.ID)
	}
	seen := map[string]bool{}
	for _, p := range a.Params {
		if p.Name == "" {
			return fmt.Errorf("action: %q has a parameter with an empty name", a.ID)
		}
		if seen[p.Name] {
			return fmt.Errorf("action: param %q: duplicate name", p.Name)
		}
		seen[p.Name] = true
		switch p.Type {
		case catalog.FieldString, catalog.FieldBool, catalog.FieldInt, catalog.FieldFloat, catalog.FieldEnum:
		default:
			return fmt.Errorf("action: param %q: unsupported type", p.Name)
		}
	}
	cp := a
	cp.Params = append([]Param(nil), a.Params...)
	r.byID[a.ID] = len(r.actions)
	r.actions = append(r.actions, cp)
	r.notify()
	return nil
}

// lookup returns the declared action for id.
func (r *Registry) lookup(id string) (Action, bool) {
	i, ok := r.byID[id]
	if !ok {
		return Action{}, false
	}
	return r.actions[i], true
}

// Handle binds handler h for id at scope. A nil scope binds
// application-wide. Binding an undeclared id is an error; the returned
// remove func is nil then. On success it returns a remove func that unbinds
// the handler. Adding and removing both fire SubscribeChanged.
func (r *Registry) Handle(scope core.Widget, id string, h Handler) (func(), error) {
	if _, ok := r.lookup(id); !ok {
		return nil, UnresolvedError{ID: id}
	}
	if h.Run == nil {
		return nil, fmt.Errorf("action: %q handler has nil Run", id)
	}
	if scope == nil {
		r.appHandler[id] = h
	} else {
		m := r.handlers[scope]
		if m == nil {
			m = map[string]Handler{}
			r.handlers[scope] = m
		}
		m[id] = h
	}
	r.notify()
	if scope == nil {
		return func() {
			delete(r.appHandler, id)
			r.notify()
		}, nil
	}
	return func() {
		if m := r.handlers[scope]; m != nil {
			delete(m, id)
			if len(m) == 0 {
				delete(r.handlers, scope)
			}
		}
		r.notify()
	}, nil
}

// HandleFallback answers ids with no bound handler at scope, declared or
// not. A nil scope registers an application-wide fallback, tried after the
// root. Fallbacks at one scope run in registration order; a fallback that
// declines (handled=false) lets resolution continue up the chain. It
// returns a remove func that drops the fallback. Adding and removing both
// fire SubscribeChanged.
func (r *Registry) HandleFallback(scope core.Widget, fn FallbackFunc) func() {
	if fn == nil {
		return func() {}
	}
	e := &fallbackEntry{fn: fn}
	if scope == nil {
		r.appFall = append(r.appFall, e)
	} else {
		r.fallbacks[scope] = append(r.fallbacks[scope], e)
	}
	r.notify()
	if scope == nil {
		return func() {
			for i, cur := range r.appFall {
				if cur == e {
					r.appFall = append(r.appFall[:i], r.appFall[i+1:]...)
					break
				}
			}
			r.notify()
		}
	}
	return func() {
		cur := r.fallbacks[scope]
		for i, c := range cur {
			if c == e {
				r.fallbacks[scope] = append(cur[:i], cur[i+1:]...)
				if len(r.fallbacks[scope]) == 0 {
					delete(r.fallbacks, scope)
				}
				break
			}
		}
		r.notify()
	}
}

// Seal stops resolution at scope: resolution that starts at or below a
// sealed scope never continues above it and never reaches
// application-wide handlers. The sealed scope's own handler and fallback
// still resolve. It returns a remove func that lifts the seal. Sealing and
// unsealing both fire SubscribeChanged. A nil scope is a no-op.
func (r *Registry) Seal(scope core.Widget) func() {
	if scope == nil {
		return func() {}
	}
	r.sealed[scope] = true
	r.notify()
	return func() {
		delete(r.sealed, scope)
		r.notify()
	}
}

// enabled reports whether h currently applies. Nil Enabled means enabled.
func enabled(h Handler) bool {
	return h.Enabled == nil || h.Enabled()
}

// Resolve returns the handler for id from widget from. It walks from from
// up Parent: at each widget it tries the bound handler, then that scope's
// fallbacks; it stops at a sealed scope; after the root it tries
// application-wide handlers, then application-wide fallbacks. A handler
// whose Enabled returns false is skipped and the walk continues. When a
// fallback scope covers the id, Resolve returns a handler whose Run replays
// that walk (a fallback only decides at run time). The second result
// reports whether anything resolved.
func (r *Registry) Resolve(from core.Widget, id string) (Handler, bool) {
	for w := from; w != nil; w = w.Parent() {
		if m := r.handlers[w]; m != nil {
			if h, ok := m[id]; ok && enabled(h) {
				return h, true
			}
		}
		if len(r.fallbacks[w]) > 0 {
			return r.fallbackHandler(from, id), true
		}
		if r.sealed[w] {
			return Handler{}, false
		}
	}
	if h, ok := r.appHandler[id]; ok && enabled(h) {
		return h, true
	}
	if len(r.appFall) > 0 {
		return r.fallbackHandler(from, id), true
	}
	return Handler{}, false
}

// fallbackHandler synthesizes the handler for a fallback-covered id: Run
// replays the scope walk from the original start widget.
func (r *Registry) fallbackHandler(from core.Widget, id string) Handler {
	return Handler{Run: func(ctx context.Context, args Args) (Result, error) {
		res, found, err := r.runWalk(ctx, from, id, args)
		if err != nil {
			return res, err
		}
		if !found {
			return Result{}, UnresolvedError{ID: id}
		}
		return res, nil
	}}
}

// Run resolves id from widget from and runs it. An unresolved id is an
// UnresolvedError. A bound handler's error, or a fallback's error, is
// returned as is. Run is called on the UI goroutine and must not block.
func (r *Registry) Run(ctx context.Context, from core.Widget, id string, args Args) (Result, error) {
	res, found, err := r.runWalk(ctx, from, id, args)
	if err != nil {
		return res, err
	}
	if !found {
		return Result{}, UnresolvedError{ID: id}
	}
	return res, nil
}

// runWalk implements the Resolve/Run scope walk, invoking fallbacks with
// ctx and args so a declining fallback (handled=false) continues upward.
func (r *Registry) runWalk(ctx context.Context, from core.Widget, id string, args Args) (Result, bool, error) {
	for w := from; w != nil; w = w.Parent() {
		if m := r.handlers[w]; m != nil {
			if h, ok := m[id]; ok && enabled(h) {
				if h.Run == nil {
					continue
				}
				res, err := h.Run(ctx, args)
				return res, true, err
			}
		}
		for _, e := range r.fallbacks[w] {
			res, ok, err := e.fn(ctx, id, args)
			if err != nil {
				return res, true, err
			}
			if ok {
				return res, true, nil
			}
		}
		if r.sealed[w] {
			return Result{}, false, nil
		}
	}
	if h, ok := r.appHandler[id]; ok && enabled(h) {
		if h.Run != nil {
			res, err := h.Run(ctx, args)
			return res, true, err
		}
		return Result{}, true, nil
	}
	for _, e := range r.appFall {
		res, ok, err := e.fn(ctx, id, args)
		if err != nil {
			return res, true, err
		}
		if ok {
			return res, true, nil
		}
	}
	return Result{}, false, nil
}

// Available returns the declared actions that resolve to an enabled bound
// handler from widget from, in declaration order. Fallbacks are not counted:
// a fallback answers ids that have no bound handler, so its presence does not
// make a declared action available. It returns copies: mutating the result
// never affects the registry.
func (r *Registry) Available(from core.Widget) []Action {
	var out []Action
	for _, a := range r.actions {
		if !r.boundAvailable(from, a.ID) {
			continue
		}
		cp := a
		cp.Params = append([]Param(nil), a.Params...)
		out = append(out, cp)
	}
	return out
}

// boundAvailable reports whether the scope walk from from reaches an enabled
// bound handler (r.handlers on the Parent() chain, or r.appHandler after the
// root) for id. Fallbacks never count. The walk stops at a sealed scope
// exactly as Resolve does and skips a handler whose Enabled returns false.
func (r *Registry) boundAvailable(from core.Widget, id string) bool {
	for w := from; w != nil; w = w.Parent() {
		if m := r.handlers[w]; m != nil {
			if h, ok := m[id]; ok && enabled(h) {
				return true
			}
		}
		if r.sealed[w] {
			return false
		}
	}
	if h, ok := r.appHandler[id]; ok && enabled(h) {
		return true
	}
	return false
}

// SubscribeChanged fires fn when a declaration, handler, fallback, seal or
// binding is added or removed. It returns a handle that unsubscribes.
func (r *Registry) SubscribeChanged(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	return r.changed.Subscribe(func(struct{}) { fn() })
}

// SubscribeFailed fires fn when an action the registry ran itself from a key
// chord (HandleKey) fails: the handler or fallback returned a non-nil error.
// It returns a handle that unsubscribes; a nil fn returns a no-op handle.
//
// **invariant:** fn fires exactly once per failed key-run action, on the UI
// goroutine.
func (r *Registry) SubscribeFailed(fn func(Failure)) func() {
	if fn == nil {
		return func() {}
	}
	return r.failed.Subscribe(fn)
}

// notify publishes one change event.
func (r *Registry) notify() {
	r.changed.Publish(struct{}{})
}
