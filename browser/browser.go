package browser

import "errors"

// Opener opens a URL outside the glimmer surface — a system browser on
// desktop, window.open on wasm. glimmer ships no default adapter (which would
// drag in os/exec or syscall/js); applications register one at startup with
// SetOpener, exactly as they wire a clipboard adapter.
//
//	browser.SetOpener(func(url string) error { return exec.Command("xdg-open", url).Start() })
//
// **invariant:** OpenURL returns a non-nil error whenever no opener is
// installed — callers can tell "not wired" from "opened".
type Opener func(url string) error

var opener Opener

// SetOpener installs the URL opener. Pass nil to remove it (OpenURL then
// reports that none is installed).
func SetOpener(o Opener) { opener = o }

// OpenURL opens url via the installed opener, or returns an error when none is
// installed. The editor and inputs.Link route external links here.
func OpenURL(url string) error {
	if opener == nil {
		return errors.New("glimmer: no URL opener installed (call browser.SetOpener)")
	}
	return opener(url)
}

// HasOpener reports whether an opener is installed — lets a widget hide a
// "open in browser" affordance when external navigation can't work (the
// no-dead-controls rule).
func HasOpener() bool { return opener != nil }
