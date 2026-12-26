package render

import (
	"slices"
	"testing"
)

// TestWrapTextWidthsDropsTheSpaceAfterAWordThatJustFits — **invariant:** a word
// that fits stays on its line, and no wrapped line starts with the space it
// was wrapped at.
func TestWrapTextWidthsDropsTheSpaceAfterAWordThatJustFits(t *testing.T) {
	for _, tc := range []struct {
		text string
		maxW int
		want []string
	}{
		{"north quay", 50, []string{"north", "quay"}},
		{"to the north quay", 60, []string{"to the", "north", "quay"}},
		{"north quay", 55, []string{"north", "quay"}},
		{"northquay", 50, []string{"north", "quay"}},
		{"north ", 50, []string{"north "}},
		{"north\t", 50, []string{"north\t"}},
	} {
		runes := []rune(tc.text)
		var got []string
		for _, l := range WrapTextWidths(runes, slices.Repeat([]int{10}, len(runes)), tc.maxW) {
			got = append(got, string(runes[l.RuneStart:l.RuneEnd]))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%q in %d wraps as %q, want %q", tc.text, tc.maxW, got, tc.want)
		}
	}
}
