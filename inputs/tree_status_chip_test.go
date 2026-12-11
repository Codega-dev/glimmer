package inputs_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

var statusEntries = []inputs.ValueIcon{
	{Value: "open", Icon: "radio_button_unchecked", Label: "Open", Tone: inputs.ToneNeutral},
	{Value: "in_review", Icon: "visibility", Label: "In review", Tone: inputs.ToneInfo},
	{Value: "blocked", Icon: "block", Label: "Blocked", Tone: inputs.ToneError},
	{Value: "done", Icon: "check_circle", Label: "Done", Tone: inputs.ToneSuccess},
}

// Row order: 0 open, 1 in_review, 2 blocked, 3 done, 4 escalated, 5 empty.
var statusValues = []string{"open", "in_review", "blocked", "done", "escalated", ""}

func statusTree(t *testing.T, th *theme.Theme, mut func(col *inputs.TreeColumn)) *inputs.Tree {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	col := inputs.TreeColumn{Title: "Status", Sizing: inputs.ColumnFixed, Width: 160,
		ValueStyle: inputs.ValueStyleChip, ValueIcons: statusEntries}
	if mut != nil {
		mut(&col)
	}
	tt := inputs.NewTree("status-chip")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]inputs.TreeColumn{{Title: "Title", Sizing: inputs.ColumnFixed, Width: 160}, col})
	root := &inputs.TreeNode{Label: "root", Expanded: true}
	for i, v := range statusValues {
		root.Children = append(root.Children, &inputs.TreeNode{
			Label: "Task " + string(rune('A'+i)), Texts: []string{"", v},
		})
	}
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 360, H: 300})
	return tt
}

// chipInRow returns the chip whose bounds straddle row i's centre, or nil.
func chipInRow(tt *inputs.Tree, i int) *inputs.Chip {
	cy, _ := tt.RowCenterY(i)
	for _, w := range tt.Children() {
		if c, ok := w.(*inputs.Chip); ok {
			if b := c.Bounds(); b.Y <= cy && cy < b.Y+b.H {
				return c
			}
		}
	}
	return nil
}

func blendOver(src, dst color.RGBA) color.RGBA {
	a := int(src.A)
	f := func(s, d uint8) uint8 { return uint8((int(s)*a + int(d)*(255-a)) / 255) }
	return color.RGBA{f(src.R, dst.R), f(src.G, dst.G), f(src.B, dst.B), 255}
}

func chipNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		v := int(x) - int(y)
		if v < 0 {
			v = -v
		}
		return v
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func drawChipTree(tt *inputs.Tree) *image.RGBA {
	s := canvas.NewCPUSurface(380, 320)
	tt.Draw(s)
	return s.Image()
}

func bothThemes() []struct {
	name string
	th   *theme.Theme
} {
	return []struct {
		name string
		th   *theme.Theme
	}{{"light", themes.Light()}, {"dark", themes.Dark()}}
}

func TestStatusChipCellPaintsTone(t *testing.T) {
	for _, tc := range bothThemes() {
		t.Run(tc.name, func(t *testing.T) {
			tt := statusTree(t, tc.th, nil)
			c := chipInRow(tt, 1)
			if c == nil {
				t.Fatal("no chip in the in_review row")
			}
			if c.Text != "In review" || c.Icon != "visibility" || c.ChipVariant != inputs.ChipSoft ||
				c.ChipSize != inputs.ChipSizeSmall || c.Color != inputs.WidgetColorInfo {
				t.Errorf("chip = %q icon %q variant %v size %v colour %v", c.Text, c.Icon, c.ChipVariant, c.ChipSize, c.Color)
			}
			img := drawChipTree(tt)
			b := c.Bounds()
			cy, _ := tt.RowCenterY(1)
			bg := img.RGBAAt(b.Right()+6, cy)
			empty, _ := tt.RowCenterY(5)
			if want := img.RGBAAt(b.Right()+6, empty); !chipNear(bg, want, 3) {
				t.Errorf("cell outside the chip = %v, want the row background %v", bg, want)
			}
			_, _, soft, _ := inputs.StatusTones(theme.Active().Tokens, inputs.WidgetColorInfo)
			want := blendOver(soft, bg)
			if got := img.RGBAAt(b.X+3, cy); !chipNear(got, want, 3) {
				t.Errorf("chip body = %v, want soft Info fill %v", got, want)
			}
		})
	}
}

func TestUnmappedValueIsNeutralChip(t *testing.T) {
	tt := statusTree(t, themes.Light(), nil)
	c := chipInRow(tt, 4)
	if c == nil {
		t.Fatal("unmapped value drew no chip")
	}
	if c.Text != "escalated" || c.Icon != "" || c.Color != inputs.WidgetColorDefault {
		t.Errorf("chip = %q icon %q colour %v, want neutral escalated with no icon", c.Text, c.Icon, c.Color)
	}
	img := drawChipTree(tt)
	b := c.Bounds()
	cy, _ := tt.RowCenterY(4)
	bg := img.RGBAAt(b.Right()+6, cy)
	_, _, soft, _ := inputs.StatusTones(theme.Active().Tokens, inputs.WidgetColorDefault)
	if got, want := img.RGBAAt(b.X+3, cy), blendOver(soft, bg); !chipNear(got, want, 3) {
		t.Errorf("neutral body = %v, want %v", got, want)
	}
}

func TestEmptyValueDrawsNoChip(t *testing.T) {
	tt := statusTree(t, themes.Light(), nil)
	if c := chipInRow(tt, 5); c != nil {
		t.Errorf("empty value drew a chip %q", c.Text)
	}
}

func TestChipCellKeepsRawValue(t *testing.T) {
	tt := statusTree(t, themes.Light(), nil)
	if err := tt.SetQuery(inputs.TreeQuery{Sort: inputs.QuerySort{Field: "Status", Dir: inputs.SortAsc}}); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, n := range tt.VisibleNodes() {
		got = append(got, n.Texts[1])
	}
	if want := "|blocked|done|escalated|in_review|open"; strings.Join(got, "|") != want {
		t.Errorf("sorted by raw values = %v", got)
	}
	_ = tt.SetQuery(inputs.TreeQuery{})

	tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "In review"})
	if n := len(tt.VisibleNodes()); n != 0 {
		t.Errorf("filter on the label kept %d rows, want 0", n)
	}
	tt.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterEquals, Value: "in_review"})
	if vn := tt.VisibleNodes(); len(vn) != 1 || vn[0].Texts[1] != "in_review" {
		t.Errorf("filter on the raw value kept %d rows", len(vn))
	}
	tt.ClearColumnFilter(1)

	opts := tt.ColumnFilterOptions(1)
	var vals []string
	for _, o := range opts {
		vals = append(vals, o.Value)
	}
	if s := strings.Join(vals, ","); !strings.Contains(s, "in_review") || strings.Contains(s, "In review") {
		t.Errorf("distinct filter values = %v, want raw values", vals)
	}

	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	defer clipboard.SetClipboardAPI(nil)
	for _, n := range tt.VisibleNodes() {
		if n.Texts[1] == "in_review" {
			tt.Select(n)
		}
	}
	ev := &core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl}
	tt.OnKeyDown(ev)
	if s, _ := stub.Get(); !strings.Contains(s, "in_review") || strings.Contains(s, "In review") {
		t.Errorf("copied %q, want the raw value in_review", s)
	}
}

func chipTip(c *inputs.Chip) *inputs.ToolTip {
	for _, ch := range c.Children() {
		if tip, ok := ch.(*inputs.ToolTip); ok {
			return tip
		}
	}
	return nil
}

func TestChipTooltipShowsRawValue(t *testing.T) {
	tt := statusTree(t, themes.Light(), nil)
	if tip := chipTip(chipInRow(tt, 1)); tip == nil || tip.Text != "in_review" {
		t.Errorf("In review chip tooltip = %v, want in_review", tip)
	}
	if tip := chipTip(chipInRow(tt, 4)); tip != nil {
		t.Errorf("unmapped chip has tooltip %q, want none", tip.Text)
	}
}

func TestChipColumnRowHeight(t *testing.T) {
	tt := statusTree(t, themes.Light(), nil)
	plain := statusTree(t, themes.Light(), func(c *inputs.TreeColumn) {
		c.ValueStyle, c.ValueIcons = inputs.ValueStyleIcon, nil
	})
	for i := range statusValues {
		cy, _ := tt.RowCenterY(i)
		_ = cy
		if c := chipInRow(tt, i); c != nil {
			if h := tt.RowHeightPx(); h < c.Bounds().H {
				t.Errorf("row %d height %d < chip height %d", i, h, c.Bounds().H)
			}
		}
	}
	t.Logf("chip column row height = %d, text column row height = %d", tt.RowHeightPx(), plain.RowHeightPx())
	if c := chipInRow(tt, 1); c != nil && c.Bounds().H <= plain.RowHeightPx() && tt.RowHeightPx() != plain.RowHeightPx() {
		t.Errorf("Small chip fits the text row (%d <= %d) but chip row = %d, text row = %d",
			c.Bounds().H, plain.RowHeightPx(), tt.RowHeightPx(), plain.RowHeightPx())
	}
}

func TestChipColumnNarrow(t *testing.T) {
	tt := statusTree(t, themes.Light(), func(c *inputs.TreeColumn) { c.Width = 56 })
	cw := tt.ColumnWidths()
	x0 := tt.Bounds().X + cw[0]
	x1 := x0 + cw[1]
	for i := range statusValues[:5] {
		c := chipInRow(tt, i)
		if c == nil {
			t.Fatalf("row %d: no chip", i)
		}
		b := c.Bounds()
		if b.X < x0 || b.Right() > x1 {
			t.Errorf("row %d chip [%d,%d) outside cell [%d,%d)", i, b.X, b.Right(), x0, x1)
		}
		if b.W < 12 {
			t.Errorf("row %d chip width %d below its minimum", i, b.W)
		}
	}
	img := drawChipTree(tt)
	cy, _ := tt.RowCenterY(1)
	ref := img.RGBAAt(x1+20, cy)
	_ = ref
	t.Logf("narrow column %d wide: chip row 1 = %+v", cw[1], chipInRow(tt, 1).Bounds())
}

func TestIconStyleUnchanged(t *testing.T) {
	tt := statusTree(t, themes.Light(), func(c *inputs.TreeColumn) { c.ValueStyle = inputs.ValueStyleIcon })
	for i := range statusValues {
		if c := chipInRow(tt, i); c != nil {
			t.Errorf("icon style drew a chip in row %d", i)
		}
	}
	var lbls []*inputs.Label
	cy, _ := tt.RowCenterY(1)
	for _, w := range tt.Children() {
		if l, ok := w.(*inputs.Label); ok && l.IconName != "" {
			lbls = append(lbls, l)
		}
	}
	if len(lbls) != 4 {
		t.Fatalf("icon labels = %d, want 4 mapped values", len(lbls))
	}
	for _, l := range lbls {
		if l.Text != "" {
			t.Errorf("icon cell text = %q, want icon only", l.Text)
		}
	}
	_ = cy
	found := false
	for _, w := range tt.Children() {
		if l, ok := w.(*inputs.Label); ok && l.Text == "escalated" {
			found = true
		}
	}
	if !found {
		t.Error("unmapped value did not fall back to a text label")
	}
}

func TestEditableChipColumnKeepsEditor(t *testing.T) {
	tt := statusTree(t, themes.Light(), func(c *inputs.TreeColumn) { c.Editor = inputs.CellEditor{Kind: inputs.EditText} })
	if c := chipInRow(tt, 1); c != nil {
		t.Error("an editable chip column drew a chip, want the editor's cell")
	}
	found := false
	for _, w := range tt.Children() {
		if l, ok := w.(*inputs.Label); ok && l.Editable && l.Text == "in_review" {
			found = true
		}
	}
	if !found {
		t.Error("no editable Label for the in_review cell")
	}
}
