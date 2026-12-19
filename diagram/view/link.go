package view

import (
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// Host is what a diagram asks of whatever shows it.
//
// **invariant:** the view calls FollowLink only from a user's click on a node
// that carries a link, never while building, measuring or drawing.
type Host interface {
	// FollowLink asks the host to follow href: an in-page anchor ("#frag"),
	// or any other target as written. The view never works out a heading id
	// itself; the host owns what an anchor means.
	FollowLink(href string)
}

// normaliseHref turns a diagram link into what a host follows. Mermaid's
// `click A ".#key"` and `"#key"` both mean the same-page anchor "#key"; every
// other href is passed through untouched, only trimmed.
func normaliseHref(href string) string {
	h := strings.TrimSpace(href)
	if strings.HasPrefix(h, ".#") {
		return h[1:]
	}
	return h
}

// linkHref is the href a click on the node follows, and whether it follows
// anything. A link with only a callback is kept for writing back and does
// nothing here: the view never runs a callback.
func linkHref(l *diagram.NodeLink) (string, bool) {
	if l == nil {
		return "", false
	}
	h := normaliseHref(l.Href)
	return h, h != ""
}
