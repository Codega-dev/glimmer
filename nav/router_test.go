package nav_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/nav"
)

// fakeLeaf is a minimal widget with a stable parent link.
type fakeLeaf struct {
	*core.BaseWidget
}

func newFakeLeaf(id string) *fakeLeaf {
	l := &fakeLeaf{BaseWidget: core.NewBaseWidget(id)}
	l.SetSelf(l)
	return l
}

// fakeHost is a PageHost double: pages with one active, publishing on change.
type fakeHost struct {
	pages  []core.Widget
	active int
	change core.Publisher[int]
}

func newFakeHost(pages ...core.Widget) *fakeHost {
	return &fakeHost{pages: pages}
}

func (h *fakeHost) PageCount() int { return len(h.pages) }

func (h *fakeHost) PageAt(i int) core.Widget {
	if i < 0 || i >= len(h.pages) {
		return nil
	}
	return h.pages[i]
}

func (h *fakeHost) Active() int { return h.active }

func (h *fakeHost) Select(i int) {
	if i < 0 || i >= len(h.pages) || i == h.active {
		return
	}
	h.active = i
	h.change.Publish(i)
}

func (h *fakeHost) SubscribePageChanged(fn func(int)) func() {
	return h.change.Subscribe(fn)
}

// fakeHistory records pushes/replaces and fires arrivals on demand.
type fakeHistory struct {
	current  string
	pushed   []string
	replaced []string
	subs     []func(string)
}

func (f *fakeHistory) Current() string { return f.current }

func (f *fakeHistory) Push(url string) {
	f.pushed = append(f.pushed, url)
	f.current = url
}

func (f *fakeHistory) Replace(url string) {
	f.replaced = append(f.replaced, url)
	f.current = url
}

func (f *fakeHistory) OnChange(fn func(string)) func() {
	idx := len(f.subs)
	f.subs = append(f.subs, fn)
	return func() { f.subs[idx] = nil }
}

func (f *fakeHistory) arrive(url string) {
	f.current = url
	for _, fn := range f.subs {
		if fn != nil {
			fn(url)
		}
	}
}

// setup installs a fake history and a live dispatcher, restoring globals.
func setup(t *testing.T) *fakeHistory {
	t.Helper()
	f := &fakeHistory{}
	browser.SetHistory(f)
	prevD := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	nav.SetDefault(nil)
	t.Cleanup(func() {
		browser.SetHistory(nil)
		dispatch.SetActiveDispatcher(prevD)
		nav.SetDefault(nil)
	})
	return f
}

func TestParse(t *testing.T) {
	cases := []struct {
		in     string
		page   string
		widget string
		ok     bool
	}{
		{"#/tickets", "tickets", "", true},
		{"#/tickets/t-1", "tickets", "t-1", true},
		{"/tickets", "tickets", "", true},
		{"tickets", "", "", false},
		{"", "", "", false},
		{"#/", "", "", false},
		{"#", "", "", false},
		{"#/a/b/c", "a", "c", true}, // middle ancestry ignored
		{"#/my%20page/w%201", "my page", "w 1", true},
		{"#/a/%zz", "", "", false},
	}
	for _, c := range cases {
		got, err := nav.Parse(c.in)
		if !c.ok {
			if err == nil {
				t.Errorf("Parse(%q) succeeded, want an error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("Parse(%q) failed: %v", c.in, err)
			continue
		}
		if got.Page != c.page || got.Widget != c.widget {
			t.Errorf("Parse(%q) = %+v, want {%q %q}", c.in, got, c.page, c.widget)
		}
	}
	// Format always carries the leading # and round-trips Parse.
	if got := nav.Format(nav.Target{Page: "a", Widget: "b"}); got != "#/a/b" {
		t.Errorf("Format = %q, want #/a/b", got)
	}
	if got := nav.Format(nav.Target{Page: "a"}); got != "#/a" {
		t.Errorf("Format page-only = %q, want #/a", got)
	}
	if got := nav.Format(nav.Target{}); got != "" {
		t.Errorf("Format empty = %q, want \"\"", got)
	}
	tg, err := nav.Parse(nav.Format(nav.Target{Page: "my page", Widget: "w 1"}))
	if err != nil || tg.Page != "my page" || tg.Widget != "w 1" {
		t.Errorf("round-trip = %+v, %v; want the escaped original", tg, err)
	}
}

func twoPageHost() (*fakeHost, *fakeLeaf, *fakeLeaf) {
	a := newFakeLeaf("alpha")
	b := newFakeLeaf("beta")
	return newFakeHost(a, b), a, b
}

func TestRouter_PageOnly(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	nav.SetDefault(r)

	var changed []string
	r.SubscribeChanged(func(url string) { changed = append(changed, url) })

	if err := r.Go("#/beta"); err != nil {
		t.Fatalf("Go failed: %v", err)
	}
	if h.Active() != 1 {
		t.Errorf("Active = %d, want 1", h.Active())
	}
	if got := r.Current(); got != "#/beta" {
		t.Errorf("Current = %q, want #/beta", got)
	}
	if len(f.pushed) != 1 || f.pushed[0] != "#/beta" {
		t.Errorf("pushed = %v, want [#/beta]", f.pushed)
	}
	if len(changed) != 1 || changed[0] != "#/beta" {
		t.Errorf("changed = %v, want one publish of #/beta", changed)
	}
	// Repeating the same URL is a no-op: nothing pushed, nothing published.
	if err := r.Go("#/beta"); err != nil {
		t.Fatalf("second Go failed: %v", err)
	}
	if len(f.pushed) != 1 || len(changed) != 1 {
		t.Errorf("repeat Go pushed=%v changed=%v, want no further push or publish", f.pushed, changed)
	}
}

func TestRouter_PageWidgetRevealAndFocus(t *testing.T) {
	f := setup(t)
	page := newFakeLeaf("page")
	box := newFakeLeaf("box")
	target := newFakeLeaf("target")
	target.Focusable = true
	page.AddChild(box)
	box.AddChild(target)
	h := newFakeHost(page, newFakeLeaf("other"))
	r := nav.New(h)
	nav.SetDefault(r)

	if err := r.Go("#/page/target"); err != nil {
		t.Fatalf("Go failed: %v", err)
	}
	if got := r.Current(); got != "#/page/target" {
		t.Errorf("Current = %q, want #/page/target", got)
	}
	if len(f.pushed) != 1 || f.pushed[0] != "#/page/target" {
		t.Errorf("pushed = %v, want [#/page/target]", f.pushed)
	}
	if got := dispatch.Focused(); got != core.Widget(target) {
		t.Errorf("focused widget = %v, want the target", got)
	}
	// URLOf derives the same URL from the live tree.
	if got, ok := nav.URLOf(core.Widget(target)); !ok || got != "#/page/target" {
		t.Errorf("URLOf(target) = %q, %v; want #/page/target, true", got, ok)
	}
	if got, ok := nav.URLOf(core.Widget(page)); !ok || got != "#/page" {
		t.Errorf("URLOf(page) = %q, %v; want #/page, true", got, ok)
	}
	// A widget under no page has no URL, never a made-up one.
	orphan := newFakeLeaf("orphan")
	if got, ok := nav.URLOf(core.Widget(orphan)); ok || got != "" {
		t.Errorf("URLOf(orphan) = %q, %v; want \"\", false", got, ok)
	}
	if _, ok := r.TargetOf(core.Widget(orphan)); ok {
		t.Error("TargetOf(orphan) ok, want false")
	}
}

func TestRouter_WidgetOnInactiveTab(t *testing.T) {
	setup(t)
	plainPage := newFakeLeaf("plain")

	tvPage := newFakeLeaf("tabs")
	tv := inputs.NewTabView("tv")
	first := newFakeLeaf("first-body")
	second := newFakeLeaf("second-body")
	target := newFakeLeaf("deep-target")
	second.AddChild(target)
	tv.AddTab("First", first)
	tv.AddTab("Second", second)
	tvPage.AddChild(tv)

	h := newFakeHost(plainPage, tvPage)
	r := nav.New(h)
	nav.SetDefault(r)

	var tabChanged []int
	tv.SubscribeTabChanged(func(i int) { tabChanged = append(tabChanged, i) })

	if err := r.Go("#/tabs/deep-target"); err != nil {
		t.Fatalf("Go failed: %v", err)
	}
	if h.Active() != 1 {
		t.Errorf("Active = %d, want the tabs page", h.Active())
	}
	if got := tv.Active(); got != 1 {
		t.Errorf("TabView active = %d, want the second tab", got)
	}
	if got := r.Current(); got != "#/tabs/deep-target" {
		t.Errorf("Current = %q, want #/tabs/deep-target", got)
	}
	if len(tabChanged) == 0 || tabChanged[len(tabChanged)-1] != 1 {
		t.Errorf("tabChanged = %v, want the reveal to fire the tab signal", tabChanged)
	}
	// URLOf names page + id, not the ancestry through the tab.
	if got, ok := r.URLOf(core.Widget(target)); !ok || got != "#/tabs/deep-target" {
		t.Errorf("URLOf = %q, %v; want #/tabs/deep-target, true", got, ok)
	}
	// A hand-written ancestry URL resolves too: first segment is the page,
	// last is the widget.
	if err := r.Go("#/tabs/ignored-middle/deep-target"); err != nil {
		t.Errorf("ancestry URL failed: %v", err)
	}
}

func TestRouter_UnknownTargetsChangeNothing(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	nav.SetDefault(r)
	if err := r.Go("#/alpha"); err != nil {
		t.Fatalf("setup Go failed: %v", err)
	}
	pushed, current := len(f.pushed), r.Current()
	var changed int
	r.SubscribeChanged(func(string) { changed++ })

	if err := r.Go("#/nope"); err == nil {
		t.Error("Go(unknown page) succeeded, want an error")
	}
	if err := r.Go("#/alpha/nope-widget"); err == nil {
		t.Error("Go(unknown widget) succeeded, want an error")
	}
	if err := r.Go("bogus"); err == nil {
		t.Error("Go(unparseable) succeeded, want an error")
	}
	if h.Active() != 0 {
		t.Errorf("Active = %d, want 0 (unchanged)", h.Active())
	}
	if r.Current() != current {
		t.Errorf("Current = %q, want %q (unchanged)", r.Current(), current)
	}
	if len(f.pushed) != pushed || changed != 0 {
		t.Errorf("refused navigation pushed or published (pushed=%v changed=%d)", f.pushed, changed)
	}
}

func TestRouter_BackForward(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	extra := newFakeLeaf("gamma")
	h.pages = append(h.pages, extra)
	r := nav.New(h)

	if r.Back() {
		t.Error("Back with no history succeeded, want false")
	}
	if r.Forward() {
		t.Error("Forward with no history succeeded, want false")
	}
	for _, url := range []string{"#/alpha", "#/beta", "#/gamma"} {
		if err := r.Go(url); err != nil {
			t.Fatalf("Go(%s) failed: %v", url, err)
		}
	}
	if len(f.pushed) != 3 {
		t.Fatalf("pushed = %v, want one Push per Go", f.pushed)
	}
	if !r.Back() || r.Current() != "#/beta" {
		t.Errorf("Back landed on %q, want #/beta", r.Current())
	}
	if h.Active() != 1 {
		t.Errorf("Active after Back = %d, want 1", h.Active())
	}
	if !r.Back() || r.Current() != "#/alpha" {
		t.Errorf("second Back landed on %q, want #/alpha", r.Current())
	}
	if !r.Forward() || r.Current() != "#/beta" {
		t.Errorf("Forward landed on %q, want #/beta", r.Current())
	}
	// Travelling uses Replace, never Push.
	if len(f.pushed) != 3 {
		t.Errorf("travelling pushed: %v, want no new Push entries", f.pushed)
	}
	if len(f.replaced) != 3 {
		t.Errorf("replaced = %v, want one Replace per Back/Forward", f.replaced)
	}
	// A fresh Go clears the forward chain.
	if err := r.Go("#/gamma"); err != nil {
		t.Fatalf("Go failed: %v", err)
	}
	if r.Forward() {
		t.Error("Forward after a fresh Go succeeded, want false")
	}
}

func TestRouter_HistoryArrivalAndRestore(t *testing.T) {
	f := setup(t)
	page := newFakeLeaf("page")
	leaf := newFakeLeaf("leaf")
	page.AddChild(leaf)
	h := newFakeHost(page)
	r := nav.New(h)

	var changed []string
	r.SubscribeChanged(func(url string) { changed = append(changed, url) })

	// A browser arrival navigates without pushing.
	f.arrive("#/page/leaf")
	if h.Active() != 0 || r.Current() != "#/page/leaf" {
		t.Errorf("arrival left Active=%d Current=%q, want 0 and #/page/leaf", h.Active(), r.Current())
	}
	if len(f.pushed) != 0 {
		t.Errorf("arrival pushed %v, want no Push", f.pushed)
	}
	if len(f.replaced) != 1 || f.replaced[0] != "#/page/leaf" {
		t.Errorf("replaced = %v, want one Replace of the arrival", f.replaced)
	}
	if len(changed) != 1 {
		t.Errorf("changed = %v, want one publish for the arrival", changed)
	}
	// A non-route fragment (the sign-in token shape) is ignored.
	f.arrive("#token=abc")
	if r.Current() != "#/page/leaf" || len(changed) != 1 {
		t.Errorf("token arrival moved the router (Current=%q changed=%v)", r.Current(), changed)
	}
	// An arrival for an unknown page changes nothing.
	f.arrive("#/nope")
	if r.Current() != "#/page/leaf" || len(changed) != 1 {
		t.Errorf("unknown arrival moved the router (Current=%q changed=%v)", r.Current(), changed)
	}

	// Restore reads the history once at startup and Replaces.
	f2 := &fakeHistory{current: "#/page"}
	browser.SetHistory(f2)
	r2 := nav.New(h)
	var restored []string
	r2.SubscribeChanged(func(url string) { restored = append(restored, url) })
	r2.Restore()
	if r2.Current() != "#/page" {
		t.Errorf("Restore Current = %q, want #/page", r2.Current())
	}
	if len(f2.pushed) != 0 || len(f2.replaced) != 1 {
		t.Errorf("Restore pushed=%v replaced=%v, want no Push and one Replace", f2.pushed, f2.replaced)
	}
	if len(restored) != 1 {
		t.Errorf("Restore published %v, want one publish", restored)
	}
	// Restore with no route does nothing.
	f3 := &fakeHistory{}
	browser.SetHistory(f3)
	r3 := nav.New(h)
	r3.Restore()
	if r3.Current() != "" {
		t.Errorf("empty Restore Current = %q, want \"\"", r3.Current())
	}
}

func TestRouter_ShellClicksPublish(t *testing.T) {
	f := setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)

	var changed []string
	r.SubscribeChanged(func(url string) { changed = append(changed, url) })

	// A person-driven page change updates Current and pushes history.
	h.Select(1)
	if r.Current() != "#/beta" {
		t.Errorf("Current = %q, want #/beta", r.Current())
	}
	if len(f.pushed) != 1 || f.pushed[0] != "#/beta" {
		t.Errorf("pushed = %v, want [#/beta]", f.pushed)
	}
	if len(changed) != 1 {
		t.Errorf("changed = %v, want one publish for the shell click", changed)
	}
	// Back then returns to the router's earlier leg.
	if err := r.Go("#/alpha"); err != nil {
		t.Fatalf("Go failed: %v", err)
	}
	if !r.Back() || r.Current() != "#/beta" {
		t.Errorf("Back landed on %q, want #/beta", r.Current())
	}
}

func TestRouter_DesktopWithoutHistory(t *testing.T) {
	setup(t)
	browser.SetHistory(nil) // desktop: no History installed
	h, _, _ := twoPageHost()
	extra := newFakeLeaf("gamma")
	h.pages = append(h.pages, extra)
	r := nav.New(h)

	for _, url := range []string{"#/alpha", "#/beta"} {
		if err := r.Go(url); err != nil {
			t.Fatalf("Go(%s) failed without history: %v", url, err)
		}
	}
	if r.Current() != "#/beta" {
		t.Errorf("Current = %q, want #/beta", r.Current())
	}
	if !r.Back() || r.Current() != "#/alpha" {
		t.Errorf("Back without history landed on %q, want #/alpha", r.Current())
	}
	if !r.Forward() || r.Current() != "#/beta" {
		t.Errorf("Forward without history landed on %q, want #/beta", r.Current())
	}
	r.Restore() // no history: must not panic or move
	if r.Current() != "#/beta" {
		t.Errorf("Restore without history moved to %q", r.Current())
	}
}

func TestOpen_Routing(t *testing.T) {
	setup(t)
	h, _, _ := twoPageHost()
	r := nav.New(h)
	nav.SetDefault(r)

	// App URLs go to the router.
	if err := nav.Open("#/beta"); err != nil {
		t.Fatalf("Open app URL failed: %v", err)
	}
	if h.Active() != 1 || r.Current() != "#/beta" {
		t.Errorf("Open left Active=%d Current=%q, want 1 and #/beta", h.Active(), r.Current())
	}
	// Anything else opens in the browser.
	var got string
	browser.SetOpener(func(url string) error { got = url; return nil })
	t.Cleanup(func() { browser.SetOpener(nil) })
	if err := nav.Open("https://example.com/x"); err != nil {
		t.Fatalf("Open external failed: %v", err)
	}
	if got != "https://example.com/x" {
		t.Errorf("opener got %q, want the external URL", got)
	}
	// An app URL with no router reports ErrNoRouter.
	nav.SetDefault(nil)
	if err := nav.Open("#/alpha"); err != nav.ErrNoRouter {
		t.Errorf("Open without router = %v, want ErrNoRouter", err)
	}
	if err := nav.Go("#/alpha"); err != nav.ErrNoRouter {
		t.Errorf("Go without router = %v, want ErrNoRouter", err)
	}
}
