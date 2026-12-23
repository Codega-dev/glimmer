package render

import (
	"strings"
	"testing"
)

func graphemeForward(t *testing.T, runes []rune) []int {
	t.Helper()
	bounds := []int{0}
	for i := 0; i < len(runes); {
		next := NextGrapheme(runes, i)
		if next <= i || next > len(runes) {
			t.Fatalf("NextGrapheme(%q, %d) = %d, not strictly increasing", string(runes), i, next)
		}
		bounds = append(bounds, next)
		i = next
	}
	return bounds
}

func graphemeBackward(t *testing.T, runes []rune) []int {
	t.Helper()
	bounds := []int{len(runes)}
	for i := len(runes); i > 0; {
		prev := PrevGrapheme(runes, i)
		if prev >= i || prev < 0 {
			t.Fatalf("PrevGrapheme(%q, %d) = %d, not strictly decreasing", string(runes), i, prev)
		}
		bounds = append(bounds, prev)
		i = prev
	}
	for l, r := 0, len(bounds)-1; l < r; l, r = l+1, r-1 {
		bounds[l], bounds[r] = bounds[r], bounds[l]
	}
	return bounds
}

func equalInts(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsInt(xs []int, want int) bool {
	for _, x := range xs {
		if x == want {
			return true
		}
	}
	return false
}

func TestGraphemeBoundaries(t *testing.T) {
	cases := []struct {
		name string
		text string
		want []int
	}{
		{"ascii", "abc", []int{0, 1, 2, 3}},
		{"empty", "", []int{0}},
		{"combining accent", "e\u0301", []int{0, 2}},
		{"family zwj", "\U0001F468\u200D\U0001F469\u200D\U0001F467\u200D\U0001F466", []int{0, 7}},
		{"skin tone", "\U0001F44D\U0001F3FD", []int{0, 2}},
		{"flag", "\U0001F1FA\U0001F1F8", []int{0, 2}},
		{"three flags", "\U0001F1FA\U0001F1F8\U0001F1EB\U0001F1F7\U0001F1E9\U0001F1EA", []int{0, 2, 4, 6}},
		{"hangul jamo", "\u1100\u1161\u11A8", []int{0, 3}},
		{"crlf", "a\r\nb", []int{0, 1, 3, 4}},
		{"crlf alone", "\r\n", []int{0, 2}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runes := []rune(tc.text)
			if got := graphemeForward(t, runes); !equalInts(got, tc.want) {
				t.Fatalf("forward boundaries = %v, want %v", got, tc.want)
			}
			if got := graphemeBackward(t, runes); !equalInts(got, tc.want) {
				t.Fatalf("backward boundaries = %v, want %v", got, tc.want)
			}
			for k, b := range tc.want {
				if k+1 < len(tc.want) {
					if got := NextGrapheme(runes, b); got != tc.want[k+1] {
						t.Errorf("NextGrapheme(%d) = %d, want %d", b, got, tc.want[k+1])
					}
				}
				if k > 0 {
					if got := PrevGrapheme(runes, b); got != tc.want[k-1] {
						t.Errorf("PrevGrapheme(%d) = %d, want %d", b, got, tc.want[k-1])
					}
				}
				if got := SnapGrapheme(runes, b); got != b {
					t.Errorf("SnapGrapheme(%d) = %d, want %d", b, got, b)
				}
			}
			for j := 0; j <= len(runes); j++ {
				wantSnap := 0
				for _, b := range tc.want {
					if b <= j {
						wantSnap = b
					}
				}
				got := SnapGrapheme(runes, j)
				if got != wantSnap {
					t.Errorf("SnapGrapheme(%d) = %d, want %d", j, got, wantSnap)
				}
				if !containsInt(tc.want, got) {
					t.Errorf("SnapGrapheme(%d) = %d is not a boundary", j, got)
				}
			}
		})
	}
}

func TestGraphemeOutOfRangeClamps(t *testing.T) {
	runes := []rune("abc")
	if got := NextGrapheme(runes, -5); got != 1 {
		t.Errorf("NextGrapheme(-5) = %d, want 1", got)
	}
	if got := NextGrapheme(runes, 99); got != 3 {
		t.Errorf("NextGrapheme(99) = %d, want 3", got)
	}
	if got := PrevGrapheme(runes, -5); got != 0 {
		t.Errorf("PrevGrapheme(-5) = %d, want 0", got)
	}
	if got := PrevGrapheme(runes, 99); got != 2 {
		t.Errorf("PrevGrapheme(99) = %d, want 2", got)
	}
	if got := SnapGrapheme(runes, -5); got != 0 {
		t.Errorf("SnapGrapheme(-5) = %d, want 0", got)
	}
	if got := SnapGrapheme(runes, 99); got != 3 {
		t.Errorf("SnapGrapheme(99) = %d, want 3", got)
	}
	empty := []rune{}
	for _, i := range []int{-1, 0, 1} {
		if got := NextGrapheme(empty, i); got != 0 {
			t.Errorf("NextGrapheme(empty, %d) = %d, want 0", i, got)
		}
		if got := PrevGrapheme(empty, i); got != 0 {
			t.Errorf("PrevGrapheme(empty, %d) = %d, want 0", i, got)
		}
		if got := SnapGrapheme(empty, i); got != 0 {
			t.Errorf("SnapGrapheme(empty, %d) = %d, want 0", i, got)
		}
	}
}

func TestGraphemeLongFlagRun(t *testing.T) {
	const flags = 500
	runes := []rune("prefix\n" + strings.Repeat("\U0001F1FA\U0001F1F8", flags))

	// The prefix "prefix\n" has boundaries 0..7, then each flag is two
	// runes, and the flags begin at rune 7.
	want := make([]int, 0, 8+flags)
	for i := 0; i <= 7; i++ {
		want = append(want, i)
	}
	for k := 1; k <= flags; k++ {
		want = append(want, 7+2*k)
	}
	if got := graphemeForward(t, runes); !equalInts(got, want) {
		t.Fatalf("forward boundaries in long flag run = %v, want %v", got, want)
	}
	if got := graphemeBackward(t, runes); !equalInts(got, want) {
		t.Fatalf("backward boundaries in long flag run = %v, want %v", got, want)
	}
	// A caret step near the end still sees the right flag pairing.
	end := len(runes)
	if got := PrevGrapheme(runes, end); got != end-2 {
		t.Errorf("PrevGrapheme(end) = %d, want %d", got, end-2)
	}
	if got := SnapGrapheme(runes, end-1); got != end-2 {
		t.Errorf("SnapGrapheme(end-1) = %d, want %d", got, end-2)
	}
}

func TestGraphemeASCIIAllocations(t *testing.T) {
	runes := []rune("Hello, world!\r\nSecond line\twith 123 !@#")
	allocs := testing.AllocsPerRun(50, func() {
		for i := 0; i < len(runes); {
			i = NextGrapheme(runes, i)
		}
		for i := len(runes); i > 0; {
			i = PrevGrapheme(runes, i)
		}
		for i := 0; i <= len(runes); i++ {
			_ = SnapGrapheme(runes, i)
		}
	})
	if allocs != 0 {
		t.Fatalf("ASCII steps allocated %v times per run, want 0", allocs)
	}
}
