package browser

import (
	"errors"
	"strings"
	"testing"
)

func TestOpenURLAllowsOnlyWebAndMail(t *testing.T) {
	t.Cleanup(func() { SetOpener(nil) })

	tests := []struct {
		name string
		url  string
		ok   bool // reaches the opener
	}{
		// Allowed: web links and mail, case-insensitive schemes.
		{"http with path", "http://example.com/x", true},
		{"https bare", "https://example.com", true},
		{"upper-case scheme", "HTTPS://example.com", true},
		{"mixed-case scheme", "HtTpS://example.com/a?b=c#d", true},
		{"https with port and token", "https://example.com:8443/a?token=secret", true},
		{"mailto", "mailto:a@example.com", true},
		{"mailto upper-case", "MAILTO:a@example.com", true},
		{"http with host", "http://example.com", true},

		// Refused: empty and malformed strings.
		{"empty", "", false},
		{"leading space", " https://example.com", false},
		{"trailing space", "https://example.com ", false},
		{"tab inside", "https://exa\tmple.com", false},
		{"newline inside", "https://example.com\n", false},
		{"control character", "https://example.com/a\x00b", false},

		// Refused: no scheme at all.
		{"relative path", "/some/page", false},
		{"hash app URL", "#/page", false},
		{"bare host name", "example.com/x", false},
		{"drive path", "C:\\x", false},
		{"drive path forward slashes", "C:/x", false},
		{"UNC path", "\\\\server\\share\\file.exe", false},
		{"single letter scheme", "a:foo", false},

		// Refused: other schemes the OS handler would happily run.
		{"file URL", "file:///etc/passwd", false},
		{"file URL with host", "file://host/share/x", false},
		{"data URL", "data:text/html;base64,PHNjcmlwdD4=", false},
		{"javascript URL", "javascript:alert(1)", false},
		{"chrome URL", "chrome://settings", false},
		{"smb URL", "smb://server/share", false},
		{"ftp URL", "ftp://example.com/x", false},

		// Refused: web schemes with no host.
		{"http no host", "http://", false},
		{"https no host", "https://", false},
		{"http scheme only", "http:", false},
		{"https no host path", "https:///x", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got string
			var called bool
			SetOpener(func(url string) error { got, called = url, true; return nil })

			err := OpenURL(tt.url)
			if tt.ok {
				if err != nil {
					t.Fatalf("OpenURL(%q) = %v, want nil", tt.url, err)
				}
				if !called {
					t.Fatalf("OpenURL(%q) did not call the opener", tt.url)
				}
				if got != tt.url {
					t.Errorf("opener got %q, want the URL unchanged", got)
				}
				return
			}

			if called {
				t.Fatalf("OpenURL(%q) called the opener with %q, want it refused", tt.url, got)
			}
			if !errors.Is(err, ErrSchemeNotAllowed) {
				t.Fatalf("OpenURL(%q) = %v, want ErrSchemeNotAllowed", tt.url, err)
			}
			// The error names the scheme, never the URL (which may carry a token).
			if strings.Contains(err.Error(), tt.url) && tt.url != "" {
				t.Errorf("error %q leaks the URL", err)
			}
		})
	}

	// A refused URL is refused even with no opener installed: the scheme check
	// comes first.
	SetOpener(nil)
	if err := OpenURL("file:///x"); !errors.Is(err, ErrSchemeNotAllowed) {
		t.Errorf("OpenURL(file) with no opener = %v, want ErrSchemeNotAllowed", err)
	}
	// An allowed URL with no opener still reports "not wired".
	if err := OpenURL("https://example.com"); err == nil || errors.Is(err, ErrSchemeNotAllowed) {
		t.Errorf("OpenURL(https) with no opener = %v, want the not-installed error", err)
	}
}
