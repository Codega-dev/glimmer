package browser

import (
	"errors"
	"testing"
)

func TestOpener(t *testing.T) {
	t.Cleanup(func() { SetOpener(nil) })

	// No opener installed → error, and HasOpener false.
	SetOpener(nil)
	if HasOpener() {
		t.Error("HasOpener true with no opener installed")
	}
	if err := OpenURL("https://example.com"); err == nil {
		t.Error("OpenURL with no opener should error")
	}

	// Installed opener receives the URL.
	var got string
	SetOpener(func(url string) error { got = url; return nil })
	if !HasOpener() {
		t.Error("HasOpener false after SetOpener")
	}
	if err := OpenURL("https://example.com/x"); err != nil {
		t.Errorf("OpenURL returned %v, want nil", err)
	}
	if got != "https://example.com/x" {
		t.Errorf("opener got %q, want the passed URL", got)
	}

	// Opener errors propagate.
	SetOpener(func(string) error { return errors.New("boom") })
	if err := OpenURL("x"); err == nil {
		t.Error("OpenURL should propagate the opener's error")
	}
}
