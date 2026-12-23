package clipboard

import "errors"

// ClipboardAPI is the abstraction the Editor uses for copy / cut / paste.
// Glimmer doesn't ship a default desktop adapter on its own (which would
// drag in github.com/atotto/clipboard or platform-specific code), but
// applications wire one up with SetClipboardAPI at startup.
//
// A zero-config setup uses the stub returned by NewStubClipboard, which
// stores text in process memory only — fine for unit tests, useless for
// real apps. Recommended desktop adapter:
//
//	import gocb "github.com/atotto/clipboard"
//
//	type AtottoClipboard struct{}
//	func (AtottoClipboard) Get() (string, error) { return gocb.ReadAll() }
//	func (AtottoClipboard) Set(s string) error    { return gocb.WriteAll(s) }
//
//	clipboard.SetClipboardAPI(AtottoClipboard{})
//
// WASM apps register a JS-bridge adapter the same way.
//
// **invariant:** a Set followed immediately by Get (with no intervening
// Set call) returns the same string and a nil error.
type ClipboardAPI interface {
	Get() (string, error)
	Set(s string) error
}

var clipboardImpl ClipboardAPI = &stubClipboard{}

// ImageReader is an optional capability a ClipboardAPI adapter may
// implement to support pasting images. Desktop adapters back it with a
// platform clipboard library; the stub and text-only adapters omit it,
// in which case GetClipboardImage reports "no image" and the editor
// pastes text. Kept separate from ClipboardAPI so text-only adapters
// (and the wasm/stub paths) needn't implement it.
//
// **invariant:** GetImage returns ok == false whenever data is nil — an
// adapter never reports an image while handing back no bytes.
type ImageReader interface {
	// GetImage returns the encoded image bytes currently on the
	// clipboard plus its extension ("png", "jpg", …) and true, or
	// (nil, "", false) when the clipboard holds no image.
	GetImage() (data []byte, ext string, ok bool)
}

// GetClipboardImage returns the clipboard's current image when the
// installed adapter supports image reading, else (nil, "", false).
// Editors wire this into Editor.OnClipboardImage.
func GetClipboardImage() (data []byte, ext string, ok bool) {
	if r, isReader := clipboardImpl.(ImageReader); isReader {
		return r.GetImage()
	}
	return nil, "", false
}

// SetClipboardAPI installs a clipboard implementation. Pass nil to fall
// back to the in-memory stub.
func SetClipboardAPI(c ClipboardAPI) {
	if c == nil {
		clipboardImpl = &stubClipboard{}
		return
	}
	clipboardImpl = c
}

// GetClipboard reads the clipboard's current text. Returns an empty string
// and an error if no real clipboard adapter is installed.
func GetClipboard() (string, error) { return clipboardImpl.Get() }

// SetClipboard writes text to the clipboard through the installed adapter.
// With no adapter installed the package falls back to the in-memory stub,
// whose Set always returns nil (it only stores the text in process memory);
// the missing adapter surfaces on the next GetClipboard, which reports an
// error until something has been written.
func SetClipboard(s string) error { return clipboardImpl.Set(s) }

// stubClipboard satisfies ClipboardAPI in-process. Useful for tests and as
// a do-nothing default when no platform adapter is registered.
type stubClipboard struct {
	contents string
	live     bool
}

func (s *stubClipboard) Get() (string, error) {
	if !s.live {
		return "", errors.New("glimmer: no clipboard adapter installed (call SetClipboardAPI)")
	}
	return s.contents, nil
}

func (s *stubClipboard) Set(text string) error {
	s.contents = text
	s.live = true
	return nil
}

// NewStubClipboard returns a fresh in-memory clipboard. Tests use it to
// verify copy / paste paths without depending on the OS clipboard.
func NewStubClipboard() ClipboardAPI { return &stubClipboard{} }
