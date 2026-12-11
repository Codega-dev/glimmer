package dnd

import "testing"

// TestMimeMatch pins subset semantics: equal bases, and every pattern
// parameter present and equal in the concrete type. Paramless pairs
// behave exactly as the old equality check.
func TestMimeMatch(t *testing.T) {
	for _, tc := range []struct {
		pattern, concrete string
		want              bool
	}{
		{"a/b", "a/b", true},
		{"a/b", "a/c", false},
		{"a/b", "a/b;c=d", true},          // bare pattern: unconstrained params
		{"a/b;c=d", "a/b;c=d", true},      // exact parameterized
		{"a/b;c=d", "a/b;c=e", false},     // value differs
		{"a/b;c=d", "a/b", false},         // pattern constrained, concrete bare
		{"a/b;c=d", "a/b;c=d;e=f", true},  // extra concrete params ignored
		{"a/b;c=d;e=f", "a/b;c=d", false}, // missing constraint
		{"a/b;c=d", "a/c;c=d", false},     // base differs
		{"a/b; c = d ", "a/b;c=d", true},  // whitespace tolerated
		{"a/b;bogus", "a/b", true},        // malformed pattern segment constrains nothing
		{"", "", true},
		{"a/b", "", false},
	} {
		if got := mimeMatch(tc.pattern, tc.concrete); got != tc.want {
			t.Errorf("mimeMatch(%q, %q) = %v, want %v", tc.pattern, tc.concrete, got, tc.want)
		}
	}
}
