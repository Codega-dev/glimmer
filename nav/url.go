package nav

import (
	"fmt"
	"net/url"
	"strings"
)

// Target is a parsed app URL: the page id and, when present, the widget id
// on that page. It never carries an ancestry — ancestry is resolved live
// at navigation time, because an ancestry baked into a bookmark breaks the
// moment a host wraps the widget in a Card or moves it into a tab.
type Target struct {
	Page   string
	Widget string
}

// Parse parses s as `#/<page-id>` or `#/<page-id>/<widget-id>`. The leading
// `#` is optional on input. Segments are percent-decoded; extra middle
// segments are ignored (the first names the page, the last the widget), so
// a hand-written ancestry URL still resolves.
//
// **invariant:** Parse never returns a Target with an empty Page alongside
// a nil error.
func Parse(s string) (Target, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return Target{}, fmt.Errorf("nav: empty URL")
	}
	t = strings.TrimPrefix(t, "#")
	if !strings.HasPrefix(t, "/") {
		return Target{}, fmt.Errorf("nav: URL %q must start with \"#/\"", s)
	}
	var segs []string
	for _, seg := range strings.Split(t, "/") {
		if seg != "" {
			segs = append(segs, seg)
		}
	}
	if len(segs) == 0 {
		return Target{}, fmt.Errorf("nav: URL %q names no page", s)
	}
	page, err := url.PathUnescape(segs[0])
	if err != nil || page == "" {
		return Target{}, fmt.Errorf("nav: URL %q has a bad page segment", s)
	}
	out := Target{Page: page}
	if len(segs) >= 2 {
		widget, err := url.PathUnescape(segs[len(segs)-1])
		if err != nil || widget == "" {
			return Target{}, fmt.Errorf("nav: URL %q has a bad widget segment", s)
		}
		out.Widget = widget
	}
	return out, nil
}

// Format renders t as `#/<page-id>` (or `#/<page-id>/<widget-id>` when a
// widget is set), percent-encoding each segment. The leading `#` is always
// present on output — routes travel in the fragment. It returns "" when t
// names no page.
func Format(t Target) string {
	if t.Page == "" {
		return ""
	}
	out := "#/" + url.PathEscape(t.Page)
	if t.Widget != "" {
		out += "/" + url.PathEscape(t.Widget)
	}
	return out
}
