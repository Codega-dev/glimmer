package inputs_test

import (
	"fmt"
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

var revealRenderRect = render.Rect{X: 0, Y: 0, W: 640, H: 260}

// revealRenderTree is the shot Table in miniature: Issue / Owner / Status /
// Updated over five one-line rows, then `actions` icon-button action columns
// (edit, archive, delete), titles hidden, under mode. Laid out at
// revealRenderRect with the row at hot (-1 for none) hot.
func revealRenderTree(mode inputs.ActionsRevealMode, actions, hot int) *inputs.Tree {
	icons := []string{theme.IconEdit, "archive", theme.IconDelete}
	tt := inputs.NewTree(fmt.Sprintf("reveal-%d-%d", mode, actions))
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.CellTruncate = inputs.TruncateEllipsis
	tt.ActionsReveal = mode
	cols := []inputs.TreeColumn{
		{Title: "Issue", Field: "issue"},
		{Title: "Owner", Field: "owner", Sizing: inputs.ColumnContent},
		{Title: "Status", Field: "status", Sizing: inputs.ColumnContent},
		{Title: "Updated", Field: "updated", Sizing: inputs.ColumnContent},
	}
	for i := 0; i < actions; i++ {
		cols = append(cols, inputs.TreeColumn{Title: fmt.Sprintf("A%d", i), HideTitle: true, CellType: "action", Sizing: inputs.ColumnContent})
	}
	tt.SetColumns(cols)
	tt.Designer.CellFromType = func(n *inputs.TreeNode, col int, typeName string) core.Widget {
		if col < 4 {
			return nil
		}
		b := inputs.NewButton(fmt.Sprintf("%s-%s-%d", tt.ID(), tt.RowKeyOf(n), col), "")
		b.SetVariant(theme.ButtonIcon)
		b.SetStartIcon(icons[col-4])
		b.SubscribeClicked(func() { tt.FireRowAction(col, n) })
		return b
	}
	items := make([]inputs.Row, 5)
	for i := range items {
		rec := map[string]any{
			"issue":   fmt.Sprintf("Issue %d: a long title that runs well past the column edge", i),
			"owner":   fmt.Sprintf("Owner %d", i),
			"status":  "Open",
			"updated": fmt.Sprintf("Nov %d", 20+i),
		}
		items[i] = inputs.Row{Key: inputs.RowKey(fmt.Sprintf("r%d", i)), Label: rec["issue"].(string), Record: rec,
			Texts: []string{rec["issue"].(string), rec["owner"].(string), rec["status"].(string), rec["updated"].(string)}}
	}
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: items,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Refresh()
	if hot >= 0 {
		tt.SetHot(tt.VisibleNodes()[hot])
	}
	tt.Layout(revealRenderRect)
	return tt
}

func renderReveal(tt *inputs.Tree) *image.RGBA {
	s := canvas.NewCPUSurface(revealRenderRect.Right()+8, revealRenderRect.Bottom()+8)
	tt.Draw(s)
	return s.Image()
}

// revealChanDiff is the largest per-channel difference between a and b.
func revealChanDiff(a, b color.RGBA) int {
	d := 0
	for _, p := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		v := int(p[0]) - int(p[1])
		if v < 0 {
			v = -v
		}
		if v > d {
			d = v
		}
	}
	return d
}

// TestActionsRevealRender checks the On hover overlay on the CPU canvas in
// both themes: an idle row shows its own content where the Always-mode action
// columns would sit; the hot row's scrim is the row's resolved wash (and the
// row's own uncovered fill is the same colour), the icons stand out from it,
// and the fade starts from the uncovered row.
func TestActionsRevealRender(t *testing.T) {
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{{"light", themes.Light()}, {"dark", themes.Dark()}} {
		t.Run(tc.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(tc.th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			th := theme.Active()
			tok := th.Tokens

			always := revealRenderTree(inputs.ActionsRevealAlways, 3, -1)
			hover := revealRenderTree(inputs.ActionsRevealOnHover, 3, 1)
			bare := revealRenderTree(inputs.ActionsRevealOnHover, 0, 1) // the hot row, uncovered
			hw, bw := hover.ColumnWidths(), bare.ColumnWidths()
			for c := 0; c < 4; c++ {
				if hw[c] != bw[c] {
					t.Fatalf("data column %d: %d with floating actions, %d without; the twin must lay out alike", c, hw[c], bw[c])
				}
			}
			img, plain := renderReveal(hover), renderReveal(bare)

			// Idle row 0: where the Always-mode action columns sit, the On hover
			// row shows its own content (the Updated date).
			aw := always.ColumnWidths()
			x0 := always.Bounds().X
			for _, w := range aw[:4] {
				x0 += w
			}
			x1 := x0
			for _, w := range aw[4:] {
				x1 += w
			}
			cy0, _ := hover.RowCenterY(0)
			bg := img.RGBAAt(hover.Bounds().X+3, cy0)
			ink := false
			for y := cy0 - 6; y <= cy0+6 && !ink; y++ {
				for x := x0; x < x1; x++ {
					if revealChanDiff(img.RGBAAt(x, y), bg) > 32 {
						ink = true
						break
					}
				}
			}
			if !ink {
				t.Errorf("idle row 0 shows nothing in [%d,%d), where the Always-mode actions would be", x0, x1)
			}

			// The hot row's group: the action buttons among the children.
			var group render.Rect
			var btns []render.Rect
			for _, ch := range hover.Children() {
				if b, ok := ch.(*inputs.Button); ok {
					btns = append(btns, b.Bounds())
					if group.IsEmpty() {
						group = b.Bounds()
					} else {
						group = group.Union(b.Bounds())
					}
				}
			}
			if len(btns) != 3 {
				t.Fatalf("%d action buttons among the hot Tree's children, want 3", len(btns))
			}
			inset, fadeW := tok.Space(2), tok.Space(8)
			wash := render.Opaque(render.ApplyStateLayer(tok.Surface, th.PrimaryStates.Hover,
				render.StateHoverOpacity*float64(th.PrimaryStates.Hover.A)/0xff))

			// The hot row's own uncovered fill (left pad, no text) is the wash:
			// the scrim below can show no seam against it.
			cy1, _ := hover.RowCenterY(1)
			if got := img.RGBAAt(hover.Bounds().X+3, cy1); got != wash {
				t.Errorf("hot row fill %v, want the wash %v", got, wash)
			}

			// Under the scrim (right of the fade, through the group), every pixel
			// outside the icon buttons is the wash. The scrim's trailing inset is
			// left out: there it follows the row wash's rounded corners.
			scrimX := group.X - inset
			right := group.Right()
			inButton := func(x, y int) bool {
				for _, b := range btns {
					if b.ContainsPoint(render.Point{X: x, Y: y}) {
						return true
					}
				}
				return false
			}
			bad := 0
			for y := group.Y; y < group.Bottom(); y++ {
				for x := scrimX; x < right; x++ {
					if inButton(x, y) {
						continue
					}
					if got := img.RGBAAt(x, y); got != wash {
						if bad < 3 {
							t.Errorf("scrim pixel (%d,%d) = %v, want the wash %v", x, y, got, wash)
						}
						bad++
					}
				}
			}

			// Each icon stands out from the scrim by the icon contrast: its
			// strongest pixel is at least 60% of the way from the wash to the
			// icon tone.
			contrast := min(revealChanDiff(tok.OnSurfaceVariant, wash), revealChanDiff(tok.OnSurface, wash)) * 6 / 10
			for i, b := range btns {
				best := 0
				for y := b.Y; y < b.Bottom(); y++ {
					for x := b.X; x < b.Right(); x++ {
						best = max(best, revealChanDiff(img.RGBAAt(x, y), wash))
					}
				}
				if best < contrast {
					t.Errorf("icon %d differs from the scrim by %d, want at least %d", i, best, contrast)
				}
			}

			// The fade starts where the row is uncovered: its leftmost column
			// matches the bare twin within 2/255; its rightmost reaches the wash.
			fx := scrimX - fadeW
			for y := group.Y; y < group.Bottom(); y++ {
				if d := revealChanDiff(img.RGBAAt(fx, y), plain.RGBAAt(fx, y)); d > 2 {
					t.Errorf("fade's leftmost column at (%d,%d) = %v, uncovered row %v (diff %d > 2)", fx, y, img.RGBAAt(fx, y), plain.RGBAAt(fx, y), d)
					break
				}
				if d := revealChanDiff(img.RGBAAt(scrimX-1, y), wash); d > 2 {
					t.Errorf("fade's rightmost column at (%d,%d) = %v, want the wash %v", scrimX-1, y, img.RGBAAt(scrimX-1, y), wash)
					break
				}
			}
		})
	}
}
