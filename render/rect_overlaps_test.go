package render

import "testing"

func TestRectOverlaps(t *testing.T) {
	base := Rect{X: 10, Y: 10, W: 20, H: 20} // covers [10,30)×[10,30)
	cases := []struct {
		name  string
		other Rect
		want  bool
	}{
		{"identical", base, true},
		{"contained", Rect{X: 12, Y: 12, W: 4, H: 4}, true},
		{"contains", Rect{X: 0, Y: 0, W: 100, H: 100}, true},
		{"partial-overlap", Rect{X: 25, Y: 25, W: 20, H: 20}, true},
		{"disjoint-right", Rect{X: 30, Y: 10, W: 5, H: 20}, false}, // touches right edge only
		{"disjoint-below", Rect{X: 10, Y: 30, W: 20, H: 5}, false}, // touches bottom edge only
		{"far-away", Rect{X: 100, Y: 100, W: 5, H: 5}, false},
		{"empty-other", Rect{X: 12, Y: 12, W: 0, H: 4}, false},
		{"empty-self-vs-any", Rect{X: 12, Y: 12, W: 4, H: 4}, true}, // sanity: other non-empty
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := base.Overlaps(c.other); got != c.want {
				t.Errorf("%v.Overlaps(%v) = %v, want %v", base, c.other, got, c.want)
			}
			// Overlaps is symmetric.
			if got := c.other.Overlaps(base); got != c.want {
				t.Errorf("symmetry: %v.Overlaps(%v) = %v, want %v", c.other, base, got, c.want)
			}
		})
	}

	// An empty receiver never overlaps anything, even a rect that would
	// contain its origin.
	empty := Rect{X: 10, Y: 10, W: 0, H: 0}
	if empty.Overlaps(Rect{X: 0, Y: 0, W: 100, H: 100}) {
		t.Error("empty rect should not overlap")
	}
}
