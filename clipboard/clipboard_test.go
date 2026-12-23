package clipboard_test

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
)

// adapter is a stand-in for a platform clipboard: it records what it was
// handed and hands the same text back, the way an OS or JS-bridge adapter
// does.
type adapter struct {
	text string
	sets int
}

func (a *adapter) Get() (string, error) { return a.text, nil }

func (a *adapter) Set(s string) error {
	a.text = s
	a.sets++
	return nil
}

// imageAdapter additionally implements clipboard.ImageReader.
type imageAdapter struct {
	adapter
	data []byte
	ext  string
}

func (i *imageAdapter) GetImage() ([]byte, string, bool) {
	if i.data == nil {
		return nil, "", false
	}
	return i.data, i.ext, true
}

// withAPI installs c for the duration of the test and resets the package
// seam afterwards, so one test's adapter cannot leak into the next.
func withAPI(t *testing.T, c clipboard.ClipboardAPI) {
	t.Helper()
	clipboard.SetClipboardAPI(c)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
}

func TestSetThenGet_RoundTripsThroughAnInstalledAdapter(t *testing.T) {
	a := &adapter{}
	withAPI(t, a)

	// **invariant:** a Set followed immediately by Get (with no intervening
	// Set) returns the same string and a nil error.
	const text = "glimmer clipboard round-trip"
	if err := clipboard.SetClipboard(text); err != nil {
		t.Fatalf("SetClipboard: %v", err)
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard: %v", err)
	}
	if got != text {
		t.Errorf("GetClipboard: got %q, want %q", got, text)
	}
	if a.sets != 1 {
		t.Errorf("the adapter's Set ran %d times, want 1", a.sets)
	}

	// The round-trip holds for the empty string and for text with newlines —
	// an editor copies whole selections, not just words.
	for _, s := range []string{"", "a\nb\tc", strings.Repeat("x", 4096)} {
		if err := clipboard.SetClipboard(s); err != nil {
			t.Fatalf("SetClipboard(%q): %v", s, err)
		}
		got, err := clipboard.GetClipboard()
		if err != nil {
			t.Fatalf("GetClipboard after SetClipboard(%q): %v", s, err)
		}
		if got != s {
			t.Errorf("round-trip: got %q, want %q", got, s)
		}
	}
}

func TestStub_RoundTripsOnceWritten(t *testing.T) {
	stub := clipboard.NewStubClipboard()
	withAPI(t, stub)

	// The stub is the documented zero-config adapter: it stores text in
	// process memory, and a Set makes it live.
	if err := clipboard.SetClipboard("stub text"); err != nil {
		t.Fatalf("SetClipboard on the stub: %v", err)
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard on the stub: %v", err)
	}
	if got != "stub text" {
		t.Errorf("GetClipboard on the stub: got %q, want %q", got, "stub text")
	}
}

func TestStubWithNoWriteReportsNoAdapter(t *testing.T) {
	// A stub nothing has written to is not a live clipboard: Get reports the
	// documented "no adapter installed" error rather than an empty success.
	fresh := clipboard.NewStubClipboard()
	if _, err := fresh.Get(); err == nil {
		t.Error("Get on a fresh stub: got no error, want the no-adapter-installed error")
	} else if !strings.Contains(err.Error(), "no clipboard adapter") {
		t.Errorf("Get on a fresh stub: got %v, want an error naming the missing adapter", err)
	}

	// With no adapter installed at all the package-level helpers report the
	// same: SetClipboard succeeds (the stub accepts the write) and Get then
	// reads it back, so the default stub is usable without a platform.
	clipboard.SetClipboardAPI(nil)
	if err := clipboard.SetClipboard("default stub"); err != nil {
		t.Fatalf("SetClipboard with no adapter installed: %v", err)
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard with no adapter installed: %v", err)
	}
	if got != "default stub" {
		t.Errorf("GetClipboard with no adapter installed: got %q, want %q", got, "default stub")
	}
}

func TestSetClipboardAPINilFallsBackToAFreshStub(t *testing.T) {
	withAPI(t, &adapter{text: "from an adapter"})

	// Passing nil resets to a fresh in-memory stub: the previous adapter's
	// text is gone, and the new stub is not live until something writes.
	clipboard.SetClipboardAPI(nil)
	if _, err := clipboard.GetClipboard(); err == nil {
		t.Errorf("GetClipboard after resetting to nil: got no error, want the no-adapter-installed error")
	}
	if err := clipboard.SetClipboard("fresh"); err != nil {
		t.Fatalf("SetClipboard after resetting to nil: %v", err)
	}
	got, err := clipboard.GetClipboard()
	if err != nil {
		t.Fatalf("GetClipboard after resetting to nil: %v", err)
	}
	if got != "fresh" {
		t.Errorf("GetClipboard after resetting to nil: got %q, want %q", got, "fresh")
	}
}

func TestGetClipboardImage_NoReader(t *testing.T) {
	// A text-only adapter omits ImageReader: the package reports "no image"
	// rather than failing, and the editor falls back to pasting text.
	withAPI(t, &adapter{})
	data, ext, ok := clipboard.GetClipboardImage()
	if ok || data != nil || ext != "" {
		t.Errorf("GetClipboardImage with a text-only adapter: got (%v, %q, %v), want (nil, \"\", false)", data, ext, ok)
	}
}

func TestGetClipboardImage_WithReader(t *testing.T) {
	// **invariant:** GetImage returns ok == false whenever data is nil.
	withAPI(t, &imageAdapter{data: []byte{0x89, 'P', 'N', 'G'}, ext: "png"})
	data, ext, ok := clipboard.GetClipboardImage()
	if !ok {
		t.Fatalf("GetClipboardImage with an image adapter: got ok=false, want true")
	}
	if string(data) != string([]byte{0x89, 'P', 'N', 'G'}) {
		t.Errorf("image bytes: got %v, want the adapter's bytes", data)
	}
	if ext != "png" {
		t.Errorf("extension: got %q, want %q", ext, "png")
	}

	// An adapter holding no image reports ok == false with nil data.
	withAPI(t, &imageAdapter{})
	data, ext, ok = clipboard.GetClipboardImage()
	if ok || data != nil || ext != "" {
		t.Errorf("GetClipboardImage with no image: got (%v, %q, %v), want (nil, \"\", false)", data, ext, ok)
	}
}
