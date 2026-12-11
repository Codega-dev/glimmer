package inputs_test

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// topBandRuleSubject builds a filterable three-row table. The filter bar
// alone puts a band above the header.
func topBandRuleSubject(id string) *inputs.Tree {
	tt := inputs.NewTree(id)
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.ShowFilter = true
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: []inputs.Row{
			{Key: "Apple", Label: "Apple", Texts: []string{"", "Paid"}},
			{Key: "Banana", Label: "Banana", Texts: []string{"", "Pending"}},
			{Key: "Cherry", Label: "Cherry", Texts: []string{"", "Paid"}},
		},
		Key: func(r inputs.Row) inputs.RowKey { return r.Key },
		Row: func(r inputs.Row) inputs.Row { return r },
	})
	return tt
}

// ruledPixels reports how many pixels of row y, across the frame's interior,
// carry the band rule's tone: Outline, the frame's own boundary tone.
func ruledPixels(img *image.RGBA, b render.Rect, y int) (ruled, span int) {
	rule := theme.Active().Tokens.Outline
	// Stay clear of the frame stroke and its rounded corners.
	for x := b.X + 4; x < b.Right()-4; x++ {
		span++
		if img.RGBAAt(x, y) == rule {
			ruled++
		}
	}
	return ruled, span
}

// A table with no header strip put its filter bar straight on top of its
// first row: on the Plugins roster the chips and "Add filter" read as part of
// the list, with nothing saying where the controls end and the data starts.
// The top band is ruled off wherever a filled header band is not already
// doing that job — and only there, so a table with a header gains no second
// line above it.
//
// The rule is drawn in Outline, a step stronger than the OutlineVariant of
// the row dividers: in the dividers' own tone it read as one more row line,
// and the break between controls and data is the more pronounced one.
func TestTree_TopBandRule(t *testing.T) {
	lightTheme(t)
	b := render.Rect{X: 8, Y: 8, W: 360, H: 240}
	if tok := theme.Active().Tokens; tok.Outline == tok.OutlineVariant {
		t.Fatal("the light theme's Outline equals OutlineVariant: the band rule could not be told from a row divider")
	}

	for _, tc := range []struct {
		name     string
		setup    func(tt *inputs.Tree)
		wantRule bool
	}{
		{"suppressed header", func(tt *inputs.Tree) { tt.SuppressHeader = true }, true},
		{"flat header", func(tt *inputs.Tree) { tt.FlatHeader = true }, true},
		{"filled header band", func(tt *inputs.Tree) {}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := topBandRuleSubject("t")
			tc.setup(tt)
			img := drawTree(tt, b)

			// The rule is the band's last row: the header (or first row)
			// starts on the very next pixel.
			y := tt.HeaderTop() - 1
			if y <= b.Y {
				t.Fatalf("HeaderTop = %d: the subject has no top band to rule off", tt.HeaderTop())
			}
			ruled, span := ruledPixels(img, b, y)
			if tc.wantRule && ruled != span {
				t.Errorf("rule row y=%d carries the Outline tone on %d of %d pixels, want the full width", y, ruled, span)
			}
			if !tc.wantRule && ruled != 0 {
				t.Errorf("rule row y=%d carries the Outline tone on %d pixels, want none above a filled header band", y, ruled)
			}
			// One pixel, not a thicker band: the row above stays clear.
			if above, _ := ruledPixels(img, b, y-1); above != 0 {
				t.Errorf("row y=%d above the rule carries the Outline tone on %d pixels, want a 1px rule", y-1, above)
			}
		})
	}
}

// With neither a filter bar nor a trailing action there is no band, and so
// nothing to rule off: a plain headerless list must not grow a line across
// its top.
func TestTree_TopBandRule_AbsentWithoutBand(t *testing.T) {
	lightTheme(t)
	b := render.Rect{X: 8, Y: 8, W: 360, H: 240}
	tt := topBandRuleSubject("t")
	tt.ShowFilter = false
	tt.SuppressHeader = true
	img := drawTree(tt, b)

	if got := tt.HeaderTop(); got != b.Y {
		t.Fatalf("HeaderTop = %d, want %d (no band)", got, b.Y)
	}
	// The first rows of the widget hold the first data row (the frame's own
	// stroke, in the same tone, is the row at b.Y); none of them is a
	// full-width rule.
	for y := b.Y + 2; y < b.Y+12; y++ {
		if ruled, span := ruledPixels(img, b, y); ruled == span {
			t.Errorf("row y=%d is a full-width rule on a Tree with no top band", y)
		}
	}
}
