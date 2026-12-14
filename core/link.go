package core

import "strings"

// LinkKind is glimmer's syntactic classification of a link href. It is
// deliberately generic: glimmer routes the few well-known web schemes to a
// browser and hands everything else to the consumer, so the framework never
// needs to know about application-specific schemes (a wiki slug, a git path,
// an "app://" resource). The consumer's resolver dispatches on the raw Href.
type LinkKind int

const (
	// LinkInternal is the default: relative paths, bare slugs, and any custom
	// scheme (e.g. "app://", "git://", "wiki://"). glimmer cannot resolve
	// these — it emits the target and the consumer decides what to load.
	LinkInternal LinkKind = iota
	// LinkExternal is a well-known web scheme (http, https, mailto, tel) that
	// opens out-of-app via the browser opener seam.
	LinkExternal
	// LinkAnchor is an in-document fragment ("#section"). The editor resolves
	// it itself (scroll to the heading) rather than emitting a navigation.
	LinkAnchor
	// LinkApp is an app URL ("#/<page>", "#/<route>/<rest…>"): a place in the
	// app, opened through nav.Open. A fragment starting with "/" is never a
	// heading anchor. Declared last so the earlier kinds keep their values.
	LinkApp
)

// LinkTarget is the payload a link activation carries: the raw href exactly as
// authored, plus its syntactic Kind. Both inputs.Link and the editor's inline
// links produce one, so a consumer wires a single resolver.
//
// **invariant:** Href is the raw, untrimmed-of-meaning authored string; Kind
// is derived from it by ClassifyLink and never contradicts it.
type LinkTarget struct {
	Href string
	Kind LinkKind
}

// webSchemes are the schemes glimmer treats as browser-external. Everything
// else with (or without) a scheme is LinkInternal — the consumer's problem.
var webSchemes = map[string]bool{
	"http":   true,
	"https":  true,
	"mailto": true,
	"tel":    true,
}

// ClassifyLink derives a LinkTarget from a raw href. A leading "#/" (after
// trimming surrounding space) is an App URL; any other leading "#" is an
// Anchor; a well-known web scheme is External; everything else — relative
// paths, slugs, and custom schemes alike — is Internal.
func ClassifyLink(href string) LinkTarget {
	t := LinkTarget{Href: href}
	s := strings.TrimSpace(href)
	switch {
	case strings.HasPrefix(s, "#/"):
		t.Kind = LinkApp
	case strings.HasPrefix(s, "#"):
		t.Kind = LinkAnchor
	case webSchemes[schemeOf(s)]:
		t.Kind = LinkExternal
	default:
		t.Kind = LinkInternal
	}
	return t
}

// schemeOf returns the lowercased URI scheme of s (the part before the first
// ':'), or "" when s has no RFC-3986 scheme. A scheme is ALPHA followed by
// ALPHA / DIGIT / "+" / "-" / ".". "page-name" and "../a.md" have none;
// "app://x" yields "omni"; "mailto:a@b" yields "mailto".
func schemeOf(s string) string {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ':':
			if i == 0 {
				return ""
			}
			return strings.ToLower(s[:i])
		case isAlpha(c):
			// always allowed
		case i > 0 && (isDigit(c) || c == '+' || c == '-' || c == '.'):
			// allowed after the first character
		default:
			return "" // not a scheme character → no scheme
		}
	}
	return ""
}

func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }
