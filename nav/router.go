package nav

import (
	"errors"
	"net/url"
	"strings"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
)

// PageHost is what a router navigates between: a shell holding an ordered
// set of pages with one active. A host AppShell satisfies it with no
// adapter.
//
// **invariant:** PageAt(i) is non-nil for 0 <= i < PageCount; Select moves
// Active to i and publishes through SubscribePageChanged exactly when the
// active page actually changes.
type PageHost interface {
	PageCount() int
	PageAt(i int) core.Widget
	Active() int
	Select(i int)
	SubscribePageChanged(fn func(int)) func()
}

// historyOp selects how a navigation mirrors into browser history.
type historyOp int

const (
	histNone historyOp = iota
	histPush
	histReplace
)

// Router navigates a PageHost between app URLs, remembering where it has
// been for Back/Forward and mirroring into browser history when one is
// installed. Build one per shell with New; the app-wide instance lives
// behind SetDefault/Default.
//
// **invariant:** current is always a normalized URL — a Format output, or
// a route URL in routeURL's form — ("" before the first navigation); back
// and forward hold normalized URLs only.
// **invariant:** a URL whose first segment names a registered route is
// resolved by that route's handler and never by the page grammar.
// **invariant:** Changed publishes once per navigation, never on a no-op —
// an unknown page or widget, or a URL equal to Current, publishes nothing
// and changes nothing.
type Router struct {
	host      PageHost
	current   string
	back      []string
	forward   []string
	changed   core.Publisher[string]
	inGo      bool
	routes    map[string]*route
	hostUnsub func()
	histUnsub func()
}

// New builds a Router over host. It subscribes to the host's page changes
// (so person-driven shell clicks update Current and history) and to
// browser history arrivals (Back/Forward, typed hashes).
func New(host PageHost) *Router {
	r := &Router{host: host}
	r.hostUnsub = host.SubscribePageChanged(r.onHostPageChanged)
	r.histUnsub = browser.SubscribeHistoryChanged(r.onBrowserChanged)
	return r
}

// pageIndex returns the host index of the page with the given id, or -1.
func (r *Router) pageIndex(pageID string) int {
	for i := 0; i < r.host.PageCount(); i++ {
		if p := r.host.PageAt(i); p != nil && p.ID() == pageID {
			return i
		}
	}
	return -1
}

// pageOf returns the host page containing w (or w itself when w is a
// page), or nil when w sits under no host page.
func (r *Router) pageOf(w core.Widget) core.Widget {
	for i := 0; i < r.host.PageCount(); i++ {
		page := r.host.PageAt(i)
		if page == nil {
			continue
		}
		for cur := w; cur != nil; cur = cur.Parent() {
			if cur == page {
				return page
			}
		}
	}
	return nil
}

// TargetOf resolves w to its page-and-widget Target. It reports false for
// a widget under no host page — a widget without a page has no URL, never
// a made-up one.
func (r *Router) TargetOf(w core.Widget) (Target, bool) {
	if w == nil {
		return Target{}, false
	}
	page := r.pageOf(w)
	if page == nil {
		return Target{}, false
	}
	if w == page {
		return Target{Page: page.ID()}, true
	}
	return Target{Page: page.ID(), Widget: w.ID()}, true
}

// URLOf returns the app URL of w, or false when w sits under no page.
func (r *Router) URLOf(w core.Widget) (string, bool) {
	t, ok := r.TargetOf(w)
	if !ok {
		return "", false
	}
	return Format(t), true
}

// TargetOf resolves w against the default router's host. It reports false
// with no router or when w sits under no page.
func TargetOf(w core.Widget) (Target, bool) {
	if r := Default(); r != nil {
		return r.TargetOf(w)
	}
	return Target{}, false
}

// URLOf returns the app URL of w via the default router, or false with no
// router or when w sits under no page.
func URLOf(w core.Widget) (string, bool) {
	if r := Default(); r != nil {
		return r.URLOf(w)
	}
	return "", false
}

// Reveal walks core.Path(w) from the outermost ancestor down; for each
// ancestor implementing core.Revealer it calls RevealChild with the next
// widget on the path, so every container between the page and w shows its
// part (tab selected, section expanded, drawer opened, scrolled into
// view).
func Reveal(w core.Widget) {
	path := core.Path(w)
	for i := 0; i+1 < len(path); i++ {
		if rv, ok := path[i].(core.Revealer); ok {
			rv.RevealChild(path[i+1])
		}
	}
}

// route is one registered HandleRoute handler. The pointer identifies the
// registration, so the remover of a replaced handler leaves its successor.
type route struct {
	fn func(rest []string) error
}

// HandleRoute registers fn as the resolver for URLs whose first segment is
// name: `#/<name>/<rest…>`. Go, Back, Forward, history arrivals and Restore
// call fn with the remaining segments, percent-decoded, empty segments
// dropped, instead of looking for a page. When fn returns an error the
// navigation returns it and records nothing; when it returns nil the router
// records the normalized URL as Current, pushes history and publishes
// Changed, the same as a page navigation.
//
// A route wins over a page with the same id: registering a name that equals
// a page id hides that page from URLs (shell clicks still select it).
// Registering a name that is already registered replaces the earlier
// handler. The returned function removes this registration; it does nothing
// once a later HandleRoute has replaced it.
func (r *Router) HandleRoute(name string, fn func(rest []string) error) func() {
	if r.routes == nil {
		r.routes = map[string]*route{}
	}
	rt := &route{fn: fn}
	r.routes[name] = rt
	return func() {
		if r.routes[name] == rt {
			delete(r.routes, name)
		}
	}
}

// splitURL returns the percent-decoded, non-empty path segments of an app
// URL (leading "#" optional, then "/"), or ok=false when url is not one or a
// segment does not decode.
func splitURL(raw string) (segs []string, ok bool) {
	t := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if !strings.HasPrefix(t, "/") {
		return nil, false
	}
	for _, seg := range strings.Split(t, "/") {
		if seg == "" {
			continue
		}
		d, err := url.PathUnescape(seg)
		if err != nil {
			return nil, false
		}
		if d != "" {
			segs = append(segs, d)
		}
	}
	return segs, true
}

// routeURL is the normalized form of a route URL: a leading "#/", each
// segment escaped with url.PathEscape, joined by "/".
func routeURL(segs []string) string {
	esc := make([]string, len(segs))
	for i, s := range segs {
		esc[i] = url.PathEscape(s)
	}
	return "#/" + strings.Join(esc, "/")
}

// matchRoute returns the route the first segment of raw names, with the
// decoded segments, or nil when raw names no registered route.
func (r *Router) matchRoute(raw string) (*route, []string) {
	segs, ok := splitURL(raw)
	if !ok || len(segs) == 0 {
		return nil, nil
	}
	rt := r.routes[segs[0]]
	if rt == nil {
		return nil, nil
	}
	return rt, segs
}

// normalize returns the URL raw records as Current: the route form when a
// route claims it, the page grammar's Format otherwise, "" when it is no
// app URL.
func (r *Router) normalize(raw string) string {
	if _, segs := r.matchRoute(raw); segs != nil {
		return routeURL(segs)
	}
	t, err := Parse(raw)
	if err != nil {
		return ""
	}
	return Format(t)
}

// resolve navigates to raw: a registered route first, then the page and
// widget grammar. Either way an error changes nothing.
func (r *Router) resolve(raw string, pushStack bool, op historyOp) error {
	if rt, segs := r.matchRoute(raw); rt != nil {
		if err := rt.fn(segs[1:]); err != nil {
			return err
		}
		r.setCurrent(routeURL(segs), pushStack, op)
		return nil
	}
	t, err := Parse(raw)
	if err != nil {
		return err
	}
	return r.navigate(t, pushStack, op)
}

// navigate validates t fully before mutating anything — an unknown page or
// widget returns an error and changes nothing, never a "closest" page —
// then selects the page, reveals and focuses the widget, and records the
// navigation.
func (r *Router) navigate(t Target, pushStack bool, op historyOp) error {
	idx := r.pageIndex(t.Page)
	if idx < 0 {
		return errors.New("nav: unknown page " + t.Page)
	}
	var w core.Widget
	if t.Widget != "" {
		w = core.FindByID(r.host.PageAt(idx), t.Widget)
		if w == nil {
			return errors.New("nav: unknown widget " + t.Widget + " on page " + t.Page)
		}
	}
	// The host subscription is suppressed while selecting: Go records one
	// navigation at the end instead of one per intermediate page change.
	r.inGo = true
	r.host.Select(idx)
	r.inGo = false
	if w != nil {
		Reveal(w)
		if w.Base().Focusable {
			dispatch.SetFocus(w)
		}
	}
	r.setCurrent(Format(t), pushStack, op)
	return nil
}

// setCurrent records url as the current navigation, pushing the previous
// one for Back/Forward, mirroring into browser history, and publishing.
// A url equal to Current is a no-op: no push, no history write, no event.
func (r *Router) setCurrent(url string, pushStack bool, op historyOp) {
	if url == "" || url == r.current {
		return
	}
	if pushStack {
		if r.current != "" {
			r.back = append(r.back, r.current)
		}
		r.forward = nil
	}
	r.current = url
	switch op {
	case histPush:
		browser.PushHistory(url)
	case histReplace:
		browser.ReplaceHistory(url)
	}
	r.changed.Publish(url)
}

// Go navigates to url: it selects the page, finds the widget within it
// (inactive tabs are searched), reveals it through its ancestors, focuses
// it when it accepts focus, and pushes history. With only a page it
// selects the page. An unknown page or widget returns an error and changes
// nothing. A URL whose first segment names a route registered with
// HandleRoute goes to that route's handler instead of the page grammar.
func (r *Router) Go(url string) error {
	return r.resolve(url, true, histPush)
}

// Current returns the URL of the active page (or of the last revealed
// widget on it, or the normalized URL of the last route reached), or ""
// before the first navigation.
func (r *Router) Current() string { return r.current }

// Back steps to the previous navigation from the router's own stack —
// also what the browser's Back lands on via OnChange — and reports whether
// it moved. It mirrors with a Replace so Back does not loop.
func (r *Router) Back() bool {
	if len(r.back) == 0 {
		return false
	}
	url := r.back[len(r.back)-1]
	r.back = r.back[:len(r.back)-1]
	r.forward = append(r.forward, r.current)
	_ = r.resolve(url, false, histReplace)
	return true
}

// Forward steps forward again after Back, mirroring with a Replace like Back.
func (r *Router) Forward() bool {
	if len(r.forward) == 0 {
		return false
	}
	url := r.forward[len(r.forward)-1]
	r.forward = r.forward[:len(r.forward)-1]
	// Travelling forward is a fresh leg from the stack's view: the page we
	// leave becomes reachable via Back again.
	if r.current != "" {
		r.back = append(r.back, r.current)
	}
	_ = r.resolve(url, false, histReplace)
	return true
}

// SubscribeChanged registers fn for navigations; it fires once per
// navigation with the new URL. It returns an unsubscribe handle.
func (r *Router) SubscribeChanged(fn func(url string)) func() {
	return r.changed.Subscribe(fn)
}

// Restore reads browser history once at startup and goes there, using a
// Replace so Back does not loop back to the empty start. With no route
// (or no history) it does nothing.
func (r *Router) Restore() {
	cur := browser.Current()
	if cur == "" || cur == r.current {
		return
	}
	_ = r.resolve(cur, false, histReplace)
}

// onHostPageChanged folds person-driven page changes (shell clicks) into
// Current and history, so a bookmark of a page needs no widget. Suppressed
// while Go holds inGo — Go records its own single navigation.
func (r *Router) onHostPageChanged(i int) {
	if r.inGo {
		return
	}
	page := r.host.PageAt(i)
	if page == nil {
		return
	}
	r.setCurrent(Format(Target{Page: page.ID()}), true, histPush)
}

// onBrowserChanged folds Back/Forward and typed-hash arrivals into the
// router without pushing: the browser already travelled, so pushing would
// fork its chain. Non-route fragments (the sign-in token) are ignored.
func (r *Router) onBrowserChanged(url string) {
	norm := r.normalize(url)
	if norm == "" || norm == r.current {
		return
	}
	_ = r.resolve(url, false, histReplace)
}

var defaultRouter *Router

// ErrNoRouter is returned by package-level Go when no router is installed.
var ErrNoRouter = errors.New("nav: no router installed (call nav.SetDefault)")

// SetDefault installs the app's router; nil until a host installs one.
func SetDefault(r *Router) { defaultRouter = r }

// Default returns the app's router, or nil when none is installed.
func Default() *Router { return defaultRouter }

// Go navigates the default router — what a widget calls. An app with no
// router returns ErrNoRouter.
func Go(url string) error {
	if r := Default(); r != nil {
		return r.Go(url)
	}
	return ErrNoRouter
}

// Open routes url: an app URL (leading "#/" or "/") goes to Go; anything
// else opens in the browser via browser.OpenURL.
func Open(url string) error {
	if strings.HasPrefix(url, "#/") || strings.HasPrefix(url, "/") {
		return Go(url)
	}
	return browser.OpenURL(url)
}
