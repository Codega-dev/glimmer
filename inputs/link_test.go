package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
)

// TestLink_ActivatedCarriesClassifiedHref verifies a click publishes both the
// bare Clicked signal and an Activated payload classified from the Href.
func TestLink_ActivatedCarriesClassifiedHref(t *testing.T) {
	l := NewLink("l", "Docs")
	l.SetHref("https://example.com")
	if l.Href() != "https://example.com" {
		t.Fatalf("Href() = %q, want the set value", l.Href())
	}

	var got core.LinkTarget
	clicks := 0
	l.SubscribeActivated(func(tg core.LinkTarget) { got = tg })
	l.SubscribeClicked(func() { clicks++ })

	l.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft})

	if clicks != 1 {
		t.Errorf("Clicked fired %d times, want 1", clicks)
	}
	if got.Href != "https://example.com" || got.Kind != core.LinkExternal {
		t.Errorf("Activated = %+v, want external https href", got)
	}
}

// TestLink_ActivatedInternalHref confirms a relative/custom-scheme href is
// classified Internal so the consumer resolves it.
func TestLink_ActivatedInternalHref(t *testing.T) {
	l := NewLink("l", "Page")
	l.SetHref("other-page")

	var got core.LinkTarget
	l.SubscribeActivated(func(tg core.LinkTarget) { got = tg })
	l.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft})

	if got.Kind != core.LinkInternal || got.Href != "other-page" {
		t.Errorf("Activated = %+v, want internal 'other-page'", got)
	}
}

// linkRouteHost is a minimal nav.PageHost over two label pages.
type linkRouteHost struct {
	pages  []core.Widget
	active int
	change core.Publisher[int]
}

func (h *linkRouteHost) PageCount() int { return len(h.pages) }

func (h *linkRouteHost) PageAt(i int) core.Widget {
	if i < 0 || i >= len(h.pages) {
		return nil
	}
	return h.pages[i]
}

func (h *linkRouteHost) Active() int { return h.active }

func (h *linkRouteHost) Select(i int) {
	if i < 0 || i >= len(h.pages) || i == h.active {
		return
	}
	h.active = i
	h.change.Publish(i)
}

func (h *linkRouteHost) SubscribePageChanged(fn func(int)) func() {
	return h.change.Subscribe(fn)
}

// TestLink_AppURLNavigatesInApp verifies a Link whose href is an app URL
// navigates through the default router on click.
func TestLink_AppURLNavigatesInApp(t *testing.T) {
	t.Cleanup(func() { nav.SetDefault(nil) })
	h := &linkRouteHost{pages: []core.Widget{NewLabel("pg-a", "A"), NewLabel("pg-b", "B")}}
	r := nav.New(h)
	nav.SetDefault(r)

	l := NewLink("l", "Tickets")
	l.SetHref("#/pg-b")
	clicks := 0
	l.SubscribeClicked(func() { clicks++ })
	l.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft})

	if clicks != 1 {
		t.Errorf("Clicked fired %d times, want 1", clicks)
	}
	if h.active != 1 {
		t.Errorf("host active = %d, want 1 after the app-URL click", h.active)
	}
	if got := r.Current(); got != "#/pg-b" {
		t.Errorf("router Current = %q, want #/pg-b", got)
	}
}

// TestLink_ExternalOpensBrowser verifies a web-scheme href still reaches
// the browser opener on click.
func TestLink_ExternalOpensBrowser(t *testing.T) {
	t.Cleanup(func() { browser.SetOpener(nil) })
	var got string
	browser.SetOpener(func(url string) error { got = url; return nil })

	l := NewLink("l", "Site")
	l.SetHref("https://example.com/x")
	l.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft})

	if got != "https://example.com/x" {
		t.Errorf("opener got %q, want the external href", got)
	}
}

// TestLink_AnchorAndSlugStayInApp verifies anchors and internal slugs are
// left to Activated subscribers — they never reach the browser opener.
func TestLink_AnchorAndSlugStayInApp(t *testing.T) {
	t.Cleanup(func() { browser.SetOpener(nil) })
	calls := 0
	browser.SetOpener(func(string) error { calls++; return nil })

	for _, href := range []string{"#section", "other-page", ""} {
		l := NewLink("l", "T")
		l.SetHref(href)
		var activated core.LinkTarget
		l.SubscribeActivated(func(tg core.LinkTarget) { activated = tg })
		l.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft})
		if activated.Href != href {
			t.Errorf("href %q: Activated = %+v, want the raw href", href, activated)
		}
	}
	if calls != 0 {
		t.Errorf("opener called %d times for anchor/slug/empty hrefs, want 0", calls)
	}
}
