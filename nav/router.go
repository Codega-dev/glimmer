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

// routeRegistration holds a route handler and a unique id so an unregister
// handle only removes the registration it was created for.
type routeRegistration struct {
	fn func([]string) error
	id int
}

// Router navigates a PageHost between app URLs, remembering where it has
// been for Back/Forward and mirroring into browser history when one is
// installed. Build one per shell with New; the app-wide instance lives
// behind SetDefault/Default.
//
// **invariant:** current is always a normalized Format output ("" before
// the first navigation); back and forward hold normalized URLs only.
// **invariant:** Changed publishes once per navigation, never on a no-op —
// an unknown page or widget, or a URL equal to Current, publishes nothing
// and changes nothing.
type Router struct {
	host      PageHost
	current   string
	back      []string
	forward   []string
	changed   core.Publisher[string]
	inGo      bool // a navigation is running and records itself at the end
	hostUnsub func()
	histUnsub func()
	routes    map[string]routeRegistration
	routeSeq  int
	showing   map[string]string // page id -> the URL Showing named on it
}

// New builds a Router over host. It subscribes to the host's page changes
// (so person-driven shell clicks update Current and history) and to
// browser history arrivals (Back/Forward, typed hashes).
func New(host PageHost) *Router {
	r := &Router{host: host, routes: map[string]routeRegistration{}, showing: map[string]string{}}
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

// HandleRoute registers a route whose name is a first path segment, such as
// "tickets". fn receives the remaining segments, percent-decoded, with empty
// segments dropped. The returned function removes the route. Registering a
// name that is already registered replaces the earlier handler. A route name
// that equals a page id hides that page from URLs.
func (r *Router) HandleRoute(name string, fn func(rest []string) error) func() {
	if r.routes == nil {
		r.routes = map[string]routeRegistration{}
	}
	r.routeSeq++
	reg := routeRegistration{fn: fn, id: r.routeSeq}
	r.routes[name] = reg
	return func() {
		if cur, ok := r.routes[name]; ok && cur.id == reg.id {
			delete(r.routes, name)
		}
	}
}

// matchRoute reports whether url's first segment names a registered route.
// On a match it returns the route name, the decoded remaining segments, and
// the normalized URL form.
func (r *Router) matchRoute(raw string) (string, []string, string, bool) {
	t := strings.TrimSpace(raw)
	t = strings.TrimPrefix(t, "#")
	if !strings.HasPrefix(t, "/") {
		return "", nil, "", false
	}
	var segs []string
	for _, seg := range strings.Split(t, "/") {
		if seg != "" {
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return "", nil, "", false
	}
	name, err := url.PathUnescape(segs[0])
	if err != nil || name == "" {
		return "", nil, "", false
	}
	reg, ok := r.routes[name]
	if !ok || reg.fn == nil {
		return "", nil, "", false
	}
	rest := []string{}
	for _, seg := range segs[1:] {
		dec, err := url.PathUnescape(seg)
		if err != nil {
			return "", nil, "", false
		}
		rest = append(rest, dec)
	}
	norm := "#/" + url.PathEscape(name)
	for _, seg := range rest {
		norm += "/" + url.PathEscape(seg)
	}
	return name, rest, norm, true
}

// Go navigates to url: it selects the page, finds the widget within it
// (inactive tabs are searched), reveals it through its ancestors, focuses
// it when it accepts focus, and pushes history. With only a page it
// selects the page. An unknown page or widget returns an error and changes
// nothing.
func (r *Router) Go(url string) error {
	if name, rest, norm, ok := r.matchRoute(url); ok {
		if err := r.runRoute(name, rest); err != nil {
			return err
		}
		r.setCurrent(norm, true, histPush)
		return nil
	}
	t, err := Parse(url)
	if err != nil {
		return err
	}
	return r.navigate(t, true, histPush)
}

// runRoute calls the handler of the registered route name with rest. Page
// changes the handler makes are not recorded on their own: the caller records
// one navigation when it returns.
func (r *Router) runRoute(name string, rest []string) error {
	was := r.inGo
	r.inGo = true
	defer func() { r.inGo = was }()
	return r.routes[name].fn(rest)
}

// Showing says that w now shows what the app URL url names, such as a list
// page that opened one ticket, so a refresh, a bookmark and Back find it
// again. It never navigates: no page is selected and no route handler runs.
// While w's page is active a new url is pushed to history like Go; the router
// also remembers it, and raising that page later goes to url instead of the
// bare page. An empty url says w shows nothing in particular again. A call
// that repeats the last url, or a w outside the host's pages, does nothing.
func (r *Router) Showing(w core.Widget, url string) {
	page := r.pageOf(w)
	if page == nil || r.showing[page.ID()] == url {
		return
	}
	if url == "" {
		delete(r.showing, page.ID())
	} else {
		r.showing[page.ID()] = url
	}
	// A running navigation records itself at the end.
	if r.inGo || r.host.PageAt(r.host.Active()) != page {
		return
	}
	if url == "" {
		r.setCurrent(r.pageURL(page), false, histReplace)
		return
	}
	r.setCurrent(r.pageURL(page), true, histPush)
}

// pageURL is the URL that brings page back as it is: what Showing last named
// on it, else the bare page.
func (r *Router) pageURL(page core.Widget) string {
	shown := r.showing[page.ID()]
	if _, _, norm, ok := r.matchRoute(shown); ok {
		return norm
	}
	if t, err := Parse(shown); err == nil {
		return Format(t)
	}
	return Format(Target{Page: page.ID()})
}

// Current returns the URL of the active page (or of the last revealed
// widget on it), or "" before the first navigation.
func (r *Router) Current() string { return r.current }

// Back steps to the previous navigation from the router's own stack —
// also what the browser's Back lands on via OnChange — and reports whether
// it moved. It mirrors with a Replace so Back does not loop.
func (r *Router) Back() bool {
	if len(r.back) == 0 {
		return false
	}
	url := r.back[len(r.back)-1]
	if name, rest, norm, ok := r.matchRoute(url); ok {
		// A failing route handler records nothing — the stacks stay put, so
		// a later Back can retry the same entry once the handler succeeds.
		if err := r.runRoute(name, rest); err != nil {
			return false
		}
		r.back = r.back[:len(r.back)-1]
		r.forward = append(r.forward, r.current)
		r.setCurrent(norm, false, histReplace)
		return true
	}
	r.back = r.back[:len(r.back)-1]
	r.forward = append(r.forward, r.current)
	t, err := Parse(url)
	if err != nil {
		return true
	}
	_ = r.navigate(t, false, histReplace)
	return true
}

// Forward steps forward again after Back, mirroring with a Replace like Back.
func (r *Router) Forward() bool {
	if len(r.forward) == 0 {
		return false
	}
	url := r.forward[len(r.forward)-1]
	if name, rest, norm, ok := r.matchRoute(url); ok {
		if err := r.runRoute(name, rest); err != nil {
			return false
		}
		r.forward = r.forward[:len(r.forward)-1]
		// Travelling forward is a fresh leg from the stack's view: the page we
		// leave becomes reachable via Back again.
		if r.current != "" {
			r.back = append(r.back, r.current)
		}
		r.setCurrent(norm, false, histReplace)
		return true
	}
	r.forward = r.forward[:len(r.forward)-1]
	// Travelling forward is a fresh leg from the stack's view: the page we
	// leave becomes reachable via Back again.
	if r.current != "" {
		r.back = append(r.back, r.current)
	}
	t, err := Parse(url)
	if err != nil {
		return true
	}
	_ = r.navigate(t, false, histReplace)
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
	if name, rest, norm, ok := r.matchRoute(cur); ok {
		if err := r.runRoute(name, rest); err != nil {
			return
		}
		r.setCurrent(norm, false, histReplace)
		return
	}
	t, err := Parse(cur)
	if err != nil {
		return
	}
	_ = r.navigate(t, false, histReplace)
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
	r.setCurrent(r.pageURL(page), true, histPush)
}

// followBrowserTravel aligns the router's own stacks with an arrival the
// browser already made: an arrival on the top of back is a back step, one
// on the top of forward a forward step, and anything else (a typed hash, a
// bookmark, a jump of several entries) a fresh leg that clears forward.
// left is the URL being left (r.current before the arrival navigates) and
// goes onto the opposite stack. It never writes browser history.
func (r *Router) followBrowserTravel(url, left string) {
	back, forward := len(r.back), len(r.forward)
	switch {
	case back > 0 && r.back[back-1] == url:
		r.back = r.back[:back-1]
		if left != "" {
			r.forward = append(r.forward, left)
		}
	case forward > 0 && r.forward[forward-1] == url:
		r.forward = r.forward[:forward-1]
		if left != "" {
			r.back = append(r.back, left)
		}
	default:
		if left != "" {
			r.back = append(r.back, left)
		}
		r.forward = nil
	}
}

// onBrowserChanged folds Back/Forward and typed-hash arrivals into the
// router without pushing: the browser already travelled, so pushing would
// fork its chain. The router's own stacks follow the arrival, so a later
// Back/Forward starts from where the browser left off. Non-route fragments
// (the sign-in token) are ignored.
func (r *Router) onBrowserChanged(raw string) {
	if name, rest, norm, ok := r.matchRoute(raw); ok {
		// Like the page grammar below, an arrival on the URL already current
		// (our own Push echoes back as a hashchange) must not re-run the
		// handler.
		if norm == r.current {
			return
		}
		// A failing handler records nothing: the arrival never happened
		// from the router's point of view, so the stacks stay untouched.
		if err := r.runRoute(name, rest); err != nil {
			return
		}
		r.followBrowserTravel(norm, r.current)
		r.setCurrent(norm, false, histReplace)
		return
	}
	t, err := Parse(raw)
	if err != nil {
		return
	}
	if Format(t) == r.current {
		return
	}
	// navigate validates before it records: an unknown page or widget
	// returns an error and leaves the stacks untouched.
	left := r.current
	if err := r.navigate(t, false, histReplace); err != nil {
		return
	}
	r.followBrowserTravel(Format(t), left)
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

// Showing tells the default router what w now shows (see Router.Showing) —
// what a page calls. An app with no router ignores it.
func Showing(w core.Widget, url string) {
	if r := Default(); r != nil {
		r.Showing(w, url)
	}
}

// Open routes url: an app URL (leading "#/" or "/") goes to Go; anything
// else opens in the browser via browser.OpenURL.
func Open(url string) error {
	if strings.HasPrefix(url, "#/") || strings.HasPrefix(url, "/") {
		return Go(url)
	}
	return browser.OpenURL(url)
}
