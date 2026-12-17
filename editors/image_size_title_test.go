package editors

import "testing"

func TestParseImageSizeTitle(t *testing.T) {
	cases := []struct {
		title string
		w, h  int
		ok    bool
	}{
		{"width=300", 300, 0, true},
		{"height=80", 0, 80, true},
		{"width=640 height=830", 640, 830, true},
		{"width=10000", 10000, 0, true},
		{"width=0", 0, 0, false},
		{"width=10001", 0, 0, false},
		{"width=030", 0, 0, false},
		{"height=80 width=640", 0, 0, false},
		{"width=300  height=80", 0, 0, false},
		{"width=300 ", 0, 0, false},
		{"Width=300", 0, 0, false},
		{"caption", 0, 0, false},
	}
	for _, c := range cases {
		gotW, gotH, gotOk := parseImageSizeTitle(c.title)
		if gotW != c.w || gotH != c.h || gotOk != c.ok {
			t.Errorf("parseImageSizeTitle(%q) = (%d, %d, %v), want (%d, %d, %v)",
				c.title, gotW, gotH, gotOk, c.w, c.h, c.ok)
		}
	}
}

func TestFormatImageSizeTitleRoundTrips(t *testing.T) {
	cases := []struct {
		w, h int
	}{
		{300, 0},
		{0, 80},
		{640, 830},
	}
	for _, c := range cases {
		title := formatImageSizeTitle(c.w, c.h)
		gotW, gotH, ok := parseImageSizeTitle(title)
		if !ok || gotW != c.w || gotH != c.h {
			t.Errorf("round trip (%d, %d): formatted %q, parsed (%d, %d, %v)",
				c.w, c.h, title, gotW, gotH, ok)
		}
	}
	if got := formatImageSizeTitle(0, 0); got != "" {
		t.Errorf("formatImageSizeTitle(0, 0) = %q, want %q", got, "")
	}
	if got := formatImageSizeTitle(20000, 0); got != "" {
		t.Errorf("formatImageSizeTitle(20000, 0) = %q, want %q", got, "")
	}
}
