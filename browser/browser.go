package browser

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// allowedSchemes are the only schemes OpenURL hands to an opener.
var allowedSchemes = map[string]bool{"http": true, "https": true, "mailto": true}

// ErrSchemeNotAllowed is returned by OpenURL for a URL it refuses to hand to
// the opener: anything whose scheme is not http, https or mailto. The error
// names the offending scheme and never the URL, which may carry a token.
var ErrSchemeNotAllowed = errors.New("glimmer: URL scheme not allowed (http, https, mailto only)")

// Opener opens a URL outside the glimmer surface — a system browser on
// desktop, window.open on wasm. glimmer ships no default adapter (which would
// drag in os/exec or syscall/js); applications register one at startup with
// SetOpener, exactly as they wire a clipboard adapter.
//
//	browser.SetOpener(func(url string) error { return exec.Command("xdg-open", url).Start() })
//
// **invariant:** OpenURL returns a non-nil error whenever no opener is
// installed — callers can tell "not wired" from "opened".
// **invariant:** the opener is only ever called with an http, https or mailto
// URL — OpenURL refuses everything else before it gets here.
type Opener func(url string) error

var opener Opener

// SetOpener installs the URL opener. Pass nil to remove it (OpenURL then
// reports that none is installed).
//
// The opener is only ever called with an http, https or mailto URL: OpenURL
// refuses every other scheme (file:, data:, chrome:, a bare path, a UNC path,
// a drive path) with [ErrSchemeNotAllowed] before it reaches the opener, so a
// hostile link coming from a server record, a document or a chat message can
// never be handed to the operating system's handler.
func SetOpener(o Opener) { opener = o }

// OpenURL opens url via the installed opener, or returns an error when none is
// installed. The editor and inputs.Link route external links here.
//
// OpenURL is the one gate for external navigation, so every caller is covered
// by its rule: the URL must parse and its scheme must be http, https or
// mailto (compared case-insensitively), an http/https URL must have a host,
// and the string must carry no leading or trailing whitespace and no control
// character anywhere. Anything else — an empty string, a relative path, a
// bare host name, a Windows drive path such as `C:\x`, a UNC path, `file:`,
// `data:`, any registered application protocol — returns [ErrSchemeNotAllowed]
// without calling the opener, because the OS handlers behind an opener accept
// far more than web links. The list is not configurable.
//
// **invariant:** the opener is only ever called with an http, https or mailto
// URL; a refused URL returns [ErrSchemeNotAllowed] wrapped with the offending
// scheme (never the full URL, which may carry a token).
func OpenURL(raw string) error {
	reason, ok := checkURL(raw)
	if !ok {
		return fmt.Errorf("%w: %s", ErrSchemeNotAllowed, reason)
	}
	if opener == nil {
		return errors.New("glimmer: no URL opener installed (call browser.SetOpener)")
	}
	return opener(raw)
}

// checkURL reports whether raw is allowed by OpenURL. The second result is
// false when it is refused; the string names the offending scheme (lower
// case) for the error message, or is empty when there is no usable scheme at
// all.
func checkURL(raw string) (string, bool) {
	if raw == "" {
		return "", false
	}
	if strings.TrimRight(raw, " \t\r\n\v\f") != raw || strings.TrimLeft(raw, " \t\r\n\v\f") != raw {
		return "", false
	}
	for _, r := range raw {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
	}
	// url.Parse does not reject a Windows drive path or a UNC path; the
	// single-letter "scheme" of C:\x and the empty host of \\server\share are
	// refused by the checks below.
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return "", false
	}
	scheme := strings.ToLower(u.Scheme)
	if !allowedSchemes[scheme] {
		return scheme, false
	}
	if (scheme == "http" || scheme == "https") && u.Host == "" {
		return scheme, false
	}
	return "", true
}

// HasOpener reports whether an opener is installed — lets a widget hide a
// "open in browser" affordance when external navigation can't work (the
// no-dead-controls rule).
func HasOpener() bool { return opener != nil }
