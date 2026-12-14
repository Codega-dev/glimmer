package core

import "testing"

func TestClassifyLink(t *testing.T) {
	cases := []struct {
		href string
		want LinkKind
	}{
		// Web schemes → External.
		{"http://example.com", LinkExternal},
		{"https://example.com/path?q=1", LinkExternal},
		{"HTTPS://EXAMPLE.COM", LinkExternal}, // scheme is case-insensitive
		{"mailto:a@b.com", LinkExternal},
		{"tel:+15551234", LinkExternal},
		// App URLs → LinkApp.
		{"#/tickets", LinkApp},
		{"#/tickets/3f2a9c1e-5b7d-4e8a-9c0f-1a2b3c4d5e6f", LinkApp},
		{" #/a ", LinkApp},
		// Fragments → Anchor.
		{"#section", LinkAnchor},
		{"#", LinkAnchor},
		// Relative paths / slugs → Internal.
		{"/a/b.md", LinkInternal},
		// Custom schemes stay Internal — glimmer must not treat them as web.
		{"omni://dataset/rows", LinkInternal},
		{"git://repo/path", LinkInternal},
		{"wiki://some-slug", LinkInternal},
		// Relative paths / slugs → Internal.
		{"other-page", LinkInternal},
		{"../notes/file.md", LinkInternal},
		{"./a/b.md", LinkInternal},
		{"folder/page", LinkInternal},
		// Edge cases.
		{"", LinkInternal},
		{"   ", LinkInternal},
		{":nope", LinkInternal},        // colon at position 0 → no scheme
		{"123://x", LinkInternal},      // scheme can't start with a digit
		{"ftp://server", LinkInternal}, // not in the web allowlist
		// Active schemes must never reach the browser opener.
		{"javascript:alert(1)", LinkInternal},
		{"JaVaScRiPt:alert(1)", LinkInternal},
		{"data:text/html,<h1>x</h1>", LinkInternal},
		{"vbscript:msgbox(1)", LinkInternal},
		{"file:///etc/passwd", LinkInternal},
	}
	for _, c := range cases {
		got := ClassifyLink(c.href)
		if got.Kind != c.want {
			t.Errorf("ClassifyLink(%q).Kind = %v, want %v", c.href, got.Kind, c.want)
		}
		if got.Href != c.href {
			t.Errorf("ClassifyLink(%q).Href = %q, want the raw href unchanged", c.href, got.Href)
		}
	}
}
