package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// textPartsInboxRecs are the inbox table's rows; the second snippet is too
// long for the Message column and ellipsizes.
var textPartsInboxRecs = []map[string]any{
	{"from": "Dana Whitfield", "subject": "Quarterly report", "snippet": "Hi team, attached is the Q3 summary."},
	{"from": "Sam Ortiz", "subject": "Design review moved", "snippet": "We are shifting Thursday's review to Friday at 10 so the platform team can join; the agenda and the updated deck are linked below."},
	{"from": "Priya Natarajan", "subject": "Lunch?", "snippet": "Trying the new place on 5th."},
}

// textPartsInboxTree is the inbox table: a fixed From column and a Message
// column showing a Strong subject then a Muted snippet.
func textPartsInboxTree() *inputs.Tree {
	tt := inputs.NewTree("tp-inbox")
	tt.SetColumns([]inputs.TreeColumn{
		{Title: "From", Field: "from", Sizing: inputs.ColumnFixed, Width: 150},
		{Title: "Message", Field: "subject", TextParts: []inputs.TextPart{
			{Field: "subject", Style: inputs.TextPartStrong},
			{Field: "snippet", Style: inputs.TextPartMuted},
		}},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	rows := make([]inputs.Row, len(textPartsInboxRecs))
	for i, rec := range textPartsInboxRecs {
		from, _ := rec["from"].(string)
		rows[i] = inputs.Row{Key: inputs.RowKey(from), Label: from, Record: rec}
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: rows,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	return tt
}

// textPartsCells returns, per inbox row in order, the Message cell and its
// two run Labels, found among the Tree's cell widgets by their texts.
func textPartsCells(t *testing.T, tt *inputs.Tree) (cells []core.Widget, runs [][2]*inputs.Label) {
	t.Helper()
	for _, rec := range textPartsInboxRecs {
		var found bool
		for _, w := range tt.Children() {
			kids := w.Children()
			if len(kids) != 2 {
				continue
			}
			a, okA := kids[0].(*inputs.Label)
			b, okB := kids[1].(*inputs.Label)
			if okA && okB && a.Text == rec["subject"] && b.Text == rec["snippet"] {
				cells = append(cells, w)
				runs = append(runs, [2]*inputs.Label{a, b})
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("no text-parts cell for %q", rec["subject"])
		}
	}
	return cells, runs
}

// textPartsLuma is a pixel's perceived lightness (Rec. 601 weights, 0–255).
func textPartsLuma(c color.RGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}

// textPartsInk is the most text-like lightness inside r: the darkest pixel
// on a light theme, the lightest on a dark one.
func textPartsInk(img *image.RGBA, r render.Rect, dark bool) float64 {
	best := -1.0
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			l := textPartsLuma(img.RGBAAt(x, y))
			if best < 0 || (dark && l > best) || (!dark && l < best) {
				best = l
			}
		}
	}
	return best
}

// TestTextPartsRendersInBothThemes renders the inbox table on the CPU in the
// real light and dark themes: the bold subject reads at the Tree's text tone
// and the muted snippet at OnSurfaceVariant — the subject's ink sits at least
// the OnSurface / OnSurfaceVariant lightness gap further from the row than
// the snippet's — and the ellipsized snippet paints nothing past the cell.
func TestTextPartsRendersInBothThemes(t *testing.T) {
	for _, c := range []struct {
		name string
		th   *theme.Theme
		dark bool
	}{
		{"light", themes.Light(), false},
		{"dark", themes.Dark(), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(c.th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			tok := theme.Active().Tokens

			tt := textPartsInboxTree()
			b := render.Rect{X: 8, Y: 8, W: 560, H: 200}
			s := canvas.NewCPUSurface(b.X+b.W+8, b.Y+b.H+8)
			tt.Layout(b)
			tt.Draw(s)
			img := s.Image()
			cells, runs := textPartsCells(t, tt)

			gap := textPartsLuma(tok.OnSurfaceVariant) - textPartsLuma(tok.OnSurface)
			if c.dark {
				gap = -gap
			}
			if gap <= 0 {
				t.Fatalf("fixture: OnSurface and OnSurfaceVariant lightness gap %v, want the muted tone nearer the surface", gap)
			}
			for i, cell := range cells {
				strong, muted := runs[i][0], runs[i][1]
				si := textPartsInk(img, strong.Bounds(), c.dark)
				mi := textPartsInk(img, muted.Bounds(), c.dark)
				diff := mi - si
				if c.dark {
					diff = si - mi
				}
				// One lightness step of slack for the rounding in blending.
				if diff < gap-1 {
					t.Errorf("row %d: subject ink %.1f vs snippet ink %.1f differ by %.1f, want at least the OnSurface/OnSurfaceVariant gap %.1f", i, si, mi, diff, gap)
				}

				cb := cell.Bounds()
				if cb.X+cb.W > b.X+b.W {
					t.Errorf("row %d: cell ends at %d, past the table's right edge %d", i, cb.X+cb.W, b.X+b.W)
				}
				// The strip just right of the cell is the row's own
				// background: no glyph ink runs past the cell's edge.
				ref := img.RGBAAt(cb.X+cb.W, cb.Y)
				for y := cb.Y; y < cb.Y+cb.H; y++ {
					for x := cb.X + cb.W; x < cb.X+cb.W+4; x++ {
						if got := img.RGBAAt(x, y); got != ref {
							t.Fatalf("row %d: pixel (%d,%d) = %v right of the cell edge %d, want the row background %v", i, x, y, got, cb.X+cb.W, ref)
						}
					}
				}
			}
			// The long snippet is the one that runs out of room.
			if long := runs[1][1]; long.Bounds().W >= long.Measure(render.Constraints{}).W {
				t.Errorf("long snippet laid out %d wide, want narrower than its natural %d (ellipsized)", long.Bounds().W, long.Measure(render.Constraints{}).W)
			}
			if cb := cells[1].Bounds(); runs[1][1].Bounds().X+runs[1][1].Bounds().W != cb.X+cb.W {
				t.Errorf("long snippet ends at %d, want the cell's right edge %d", runs[1][1].Bounds().X+runs[1][1].Bounds().W, cb.X+cb.W)
			}
		})
	}
}
