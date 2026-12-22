package nav_test

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/browser"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/nav"
)

// schemeHost is a minimal PageHost for the Open scheme tests.
type schemeHost struct {
	pages  []core.Widget
	active int
	change core.Publisher[int]
}

func (h *schemeHost) PageCount() int { return len(h.pages) }

func (h *schemeHost) PageAt(i int) core.Widget {
	if i < 0 || i >= len(h.pages) {
		return nil
	}
	return h.pages[i]
}

func (h *schemeHost) Active() int { return h.active }

func (h *schemeHost) Select(i int) {
	if i < 0 || i >= len(h.pages) || i == h.active {
		return
	}
	h.active = i
	h.change.Publish(i)
}

func (h *schemeHost) SubscribePageChanged(fn func(int)) func() {
	return h.change.Subscribe(fn)
}

func TestNavOpenRefusesOtherSchemes(t *testing.T) {
	t.Cleanup(func() { nav.SetDefault(nil); browser.SetOpener(nil) })

	h := &schemeHost{pages: []core.Widget{newFakeLeaf("alpha"), newFakeLeaf("beta")}}
	nav.SetDefault(nav.New(h))

	var got string
	var called bool
	browser.SetOpener(func(url string) error { got, called = url, true; return nil })

	// App URLs still route to the router, never to the opener.
	if err := nav.Open("#/beta"); err != nil {
		t.Fatalf("Open app URL failed: %v", err)
	}
	if h.Active() != 1 {
		t.Errorf("Open #/beta left Active=%d, want 1", h.Active())
	}
	if err := nav.Open("/beta"); err != nil {
		t.Fatalf("Open /beta failed: %v", err)
	}
	if h.Active() != 1 {
		t.Errorf("Open /beta left Active=%d, want 1", h.Active())
	}
	if called {
		t.Errorf("app URL reached the opener as %q", got)
	}

	// Web and mail URLs still reach the opener unchanged.
	for _, url := range []string{"http://example.com/x", "https://example.com", "HTTPS://example.com", "mailto:a@example.com"} {
		called, got = false, ""
		if err := nav.Open(url); err != nil {
			t.Errorf("nav.Open(%q) = %v, want nil", url, err)
		}
		if !called || got != url {
			t.Errorf("nav.Open(%q) reached the opener with %q (called=%v)", url, got, called)
		}
	}

	// Everything else is refused by browser.OpenURL and never opens.
	for _, url := range []string{
		"file:///etc/passwd",
		"file://server/share/x.exe",
		"smb://server/share",
		"C:\\x",
		"\\\\server\\share\\file.exe",
		"some/relative/path",
		"example.com/x",
		"",
	} {
		called, got = false, ""
		err := nav.Open(url)
		if !errors.Is(err, browser.ErrSchemeNotAllowed) {
			t.Errorf("nav.Open(%q) = %v, want ErrSchemeNotAllowed", url, err)
		}
		if called {
			t.Errorf("nav.Open(%q) reached the opener with %q", url, got)
		}
	}

	// A relative path with no scheme is refused, not routed: only "#/" and "/".
	// A leading "/..." is an app URL by nav's routing rule (the router reports
	// it as an unknown page when no page matches), so an app URL with no router
	// is ErrNoRouter.
	nav.SetDefault(nil)
	if err := nav.Open("/beta"); !errors.Is(err, nav.ErrNoRouter) {
		t.Errorf("Open /beta without a router = %v, want ErrNoRouter", err)
	}
	if err := nav.Open("file:///x"); !errors.Is(err, browser.ErrSchemeNotAllowed) {
		t.Errorf("Open file without a router = %v, want ErrSchemeNotAllowed", err)
	}
}
