package inputs

import (
	"bytes"
	"image/color"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// cellTemplateTheme is a minimal themed environment with a distinctive Primary,
// so a test can count the pixels a ProgressBar's fill laid down.
func cellTemplateTheme(t *testing.T) color.RGBA {
	t.Helper()
	primary := color.RGBA{R: 0x10, G: 0xa0, B: 0x30, A: 0xff}
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:        primary,
			OnPrimary:      color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			Surface:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			SurfaceHighest: color.RGBA{R: 0xdd, G: 0xdd, B: 0xdd, A: 0xff},
			OnSurface:      color.RGBA{A: 0xff},
			SpacingBase:    4,

			OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		},
		Icons: material.Set,
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return primary
}

// templateTree builds a source-mode Tree whose second column carries tmpl.
// Every row ships a pre-populated text Label in Cells (what a data source
// leaves behind), so a passing test also proves the template outranks it.
func templateTree(t *testing.T, tmpl *CellTemplate, rows ...map[string]any) *Tree {
	t.Helper()
	return templateTreeObserved(t, nil, tmpl, rows...)
}

// templateTreeObserved is templateTree with observe called on the fresh Tree
// before any cell is built, so a test can subscribe to template errors.
func templateTreeObserved(t *testing.T, observe func(*Tree), tmpl *CellTemplate, rows ...map[string]any) *Tree {
	t.Helper()
	tt := NewTree("tt")
	if observe != nil {
		observe(tt)
	}
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name", Sizing: ColumnFixed, Width: 100},
		{Title: "Progress", Field: "pct", Sizing: ColumnFixed, Width: 120, CellTemplate: tmpl},
	})
	items := make([]Row, 0, len(rows))
	for i, rec := range rows {
		name, _ := rec["name"].(string)
		items = append(items, Row{
			Key:    RowKey(name + strconv.Itoa(i)),
			Label:  name,
			Texts:  []string{name, cellValueString(rec["pct"])},
			Record: rec,
			Cells:  []core.Widget{NewLabel("n"+strconv.Itoa(i), name), NewLabel("p"+strconv.Itoa(i), cellValueString(rec["pct"]))},
		})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	tt.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 200})
	tt.Layout(tt.Bounds())
	return tt
}

func countColor(s *canvas.CPUSurface, r render.Rect, c color.RGBA) int {
	img := s.Image()
	n := 0
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			if img.RGBAAt(x, y) == c {
				n++
			}
		}
	}
	return n
}

// A ProgressBar template builds the widget through the catalog, applies the
// mapped row value to it, and paints it: the 75% row lays down visibly more
// fill than the 25% row, and the template outranks the source's text Label.
func TestCellTemplate_ProgressBarRendersMappedValue(t *testing.T) {
	primary := cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "ProgressBar", Props: map[string]string{"Value": "pct"}},
		map[string]any{"name": "alpha", "pct": 0.75},
		map[string]any{"name": "beta", "pct": 0.25},
	)

	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	bars := make([]*ProgressBar, 2)
	for i, n := range rows {
		pb, ok := tt.cellFor(n, 1).(*ProgressBar)
		if !ok {
			t.Fatalf("row %d cell = %T, want *ProgressBar (the template must outrank the source's Label)", i, tt.cellFor(n, 1))
		}
		bars[i] = pb
	}
	if bars[0].Value != 0.75 || bars[1].Value != 0.25 {
		t.Fatalf("mapped values = %v, %v; want 0.75, 0.25", bars[0].Value, bars[1].Value)
	}

	surf := canvas.NewCPUSurface(260, 200)
	tt.Draw(surf)
	hi := countColor(surf, bars[0].Bounds(), primary)
	lo := countColor(surf, bars[1].Bounds(), primary)
	if hi == 0 || lo == 0 {
		t.Fatalf("a ProgressBar cell painted no fill (75%%: %d px, 25%%: %d px)", hi, lo)
	}
	if hi <= 2*lo {
		t.Errorf("75%% fill (%d px) should be about 3x the 25%% fill (%d px)", hi, lo)
	}
}

// A Button template surfaces its own Clicked as RowAction with the column
// index, and — being a Button — owns the click, so the row is not selected.
func TestCellTemplate_ButtonFiresRowAction(t *testing.T) {
	cellTemplateTheme(t)
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	tt := templateTree(t, &CellTemplate{Widget: "Button", Props: map[string]string{"Text": "verb"}},
		map[string]any{"name": "alpha", "verb": "Approve"},
	)
	var got *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; got = &e })

	live := tt.VisibleNodes()[0]
	btn, ok := tt.cellFor(live, 1).(*Button)
	if !ok {
		t.Fatalf("cell = %T, want *Button", tt.cellFor(live, 1))
	}
	if btn.Text != "Approve" {
		t.Errorf("button text = %q, want the mapped row value %q", btn.Text, "Approve")
	}
	bb := btn.Bounds()
	if bb.W <= 0 || bb.H <= 0 {
		t.Fatalf("button cell has empty bounds %+v after layout", bb)
	}
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}, core.Modifiers(0), time.Now())

	if got == nil {
		t.Fatal("clicking the templated Button did not publish RowAction")
	}
	if got.Col != 1 || got.Row.Node != live {
		t.Errorf("RowAction = {col:%d node:%v}, want {col:1 node:%v}", got.Col, got.Row.Node, live)
	}
	if tt.SelectionCount() != 0 {
		t.Errorf("the button click selected %d rows, want 0", tt.SelectionCount())
	}
}

// The RowAction a templated widget fires carries the widget itself as Cell,
// so a host has the clicked cell to anchor a popover to.
func TestCellTemplate_RowActionCarriesTheCell(t *testing.T) {
	cellTemplateTheme(t)
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	tt := templateTree(t, &CellTemplate{Widget: "Button", Props: map[string]string{"Text": "verb"}},
		map[string]any{"name": "alpha", "verb": "Approve"},
	)
	var got *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; got = &e })

	live := tt.VisibleNodes()[0]
	btn, ok := tt.cellFor(live, 1).(*Button)
	if !ok {
		t.Fatalf("cell = %T, want *Button", tt.cellFor(live, 1))
	}
	bb := btn.Bounds()
	if bb.W <= 0 || bb.H <= 0 {
		t.Fatalf("button cell has empty bounds %+v after layout", bb)
	}
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}, core.Modifiers(0), time.Now())

	if got == nil {
		t.Fatal("clicking the templated Button did not publish RowAction")
	}
	if got.Cell != btn {
		t.Errorf("RowAction.Cell = %v, want the clicked button %v", got.Cell, btn)
	}
}

// FireRowAction called from Go publishes the event with Cell nil: the widget
// anchor belongs to the templated-cell path.
func TestFireRowAction_FromGoHasNoCell(t *testing.T) {
	cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "Button", Props: map[string]string{"Text": "verb"}},
		map[string]any{"name": "alpha", "verb": "Approve"},
	)
	var got *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; got = &e })

	tt.FireRowAction(1, tt.VisibleNodes()[0])

	if got == nil {
		t.Fatal("FireRowAction did not publish RowAction")
	}
	if got.Cell != nil {
		t.Errorf("RowAction.Cell = %v, want nil for a fire from Go", got.Cell)
	}
}

// A Link template takes its words from the mapped row field: the cell is a
// *Link carrying the record's text, no mapping is skipped, and the link's own
// Clicked surfaces as RowAction for the column.
func TestCellTemplate_LinkTextFromRow(t *testing.T) {
	cellTemplateTheme(t)
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	var errs strings.Builder
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { errs.WriteString(msg + "\n") })
	}
	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "Link", Props: map[string]string{"Text": "title"}},
		map[string]any{"name": "alpha", "title": "board-tabs"},
	)
	var got *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; got = &e })

	live := tt.VisibleNodes()[0]
	link, ok := tt.cellFor(live, 1).(*Link)
	if !ok {
		t.Fatalf("cell = %T, want *Link", tt.cellFor(live, 1))
	}
	if link.Text != "board-tabs" {
		t.Errorf("link text = %q, want the mapped row value %q", link.Text, "board-tabs")
	}
	if errs.Len() != 0 {
		t.Errorf("template error published, want none:\n%s", errs.String())
	}
	lb := link.Bounds()
	if lb.W <= 0 || lb.H <= 0 {
		t.Fatalf("link cell has empty bounds %+v after layout", lb)
	}
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint{X: lb.X + lb.W/2, Y: lb.Y + lb.H/2}, core.Modifiers(0), time.Now())

	if got == nil {
		t.Fatal("clicking the templated Link did not publish RowAction")
	}
	if got.Col != 1 || got.Row.Node != live {
		t.Errorf("RowAction = {col:%d node:%v}, want {col:1 node:%v}", got.Col, got.Row.Node, live)
	}
}

// A widget the catalog does not know falls back to the plain text cell and
// publishes the problem once, not once per row.
func TestCellTemplate_UnknownWidgetRendersTextAndLogsOnce(t *testing.T) {
	cellTemplateTheme(t)
	var buf bytes.Buffer
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { buf.WriteString(msg + "\n") })
	}

	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "NoSuchWidget", Props: map[string]string{"Value": "pct"}},
		map[string]any{"name": "a", "pct": 1},
		map[string]any{"name": "b", "pct": 2},
		map[string]any{"name": "c", "pct": 3},
	)
	surf := canvas.NewCPUSurface(260, 200)
	tt.Draw(surf)
	tt.Layout(tt.Bounds())

	for i, n := range tt.VisibleNodes() {
		lbl, ok := tt.cellFor(n, 1).(*Label)
		if !ok {
			t.Fatalf("row %d cell = %T, want the plain *Label fallback", i, tt.cellFor(n, 1))
		}
		if want := cellValueString(i + 1); lbl.Text != want {
			t.Errorf("row %d fallback text = %q, want %q", i, lbl.Text, want)
		}
	}
	if n := strings.Count(buf.String(), "NoSuchWidget"); n != 1 {
		t.Errorf("unknown widget logged %d times, want exactly once; log:\n%s", n, buf.String())
	}
}

// An authored CellFor is the stronger declaration: the template only fills the
// column when nothing else does.
func TestCellTemplate_CellForOverridesTemplate(t *testing.T) {
	cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "ProgressBar", Props: map[string]string{"Value": "pct"}},
		map[string]any{"name": "alpha", "pct": 0.5},
	)
	tt.CellFor = func(n *TreeNode, col int) core.Widget { return NewLabel("custom", "authored") }
	tt.invalidateCellCache()
	tt.Refresh()

	if _, isBar := tt.cellFor(tt.VisibleNodes()[0], 1).(*ProgressBar); isBar {
		t.Error("CellFor is set, yet the column still built its template widget")
	}
}

// A mapping the widget cannot take is skipped, not fatal: the widget keeps its
// default, the rest of the mapping applies, and the problem logs once.
func TestCellTemplate_BadMappingsAreSkipped(t *testing.T) {
	cellTemplateTheme(t)
	var buf bytes.Buffer
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { buf.WriteString(msg + "\n") })
	}

	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "ProgressBar", Props: map[string]string{
		"Value":    "pct",
		"NoSuch":   "pct",
		"Rounded":  "pct", // 0.75 is not a bool
		"Shape":    "missing",
		"TrackBad": "pct",
	}},
		map[string]any{"name": "alpha", "pct": 0.75},
		map[string]any{"name": "beta", "pct": 0.75},
	)
	for _, n := range tt.VisibleNodes() {
		pb, ok := tt.cellFor(n, 1).(*ProgressBar)
		if !ok {
			t.Fatalf("cell = %T, want *ProgressBar", tt.cellFor(n, 1))
		}
		if pb.Value != 0.75 {
			t.Errorf("Value = %v; one bad mapping must not stop the good ones", pb.Value)
		}
		if pb.Rounded {
			t.Error("Rounded was set from a non-bool row value")
		}
	}
	if n := strings.Count(buf.String(), `field "NoSuch"`); n != 1 {
		t.Errorf("unknown prop logged %d times across 2 rows, want once; log:\n%s", n, buf.String())
	}
}

// The insert draft keeps its editor cells: a templated column must not turn the
// "+ new row" TextInputs into widgets with no row to read from.
func TestCellTemplate_DraftRowKeepsItsEditors(t *testing.T) {
	cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "ProgressBar", Props: map[string]string{"Value": "pct"}},
		map[string]any{"name": "alpha", "pct": 0.5},
	)
	draft := &TreeNode{Label: "draft"}
	tt.draftNode = draft
	if tt.templateOwnsCell(draft, 1) {
		t.Error("the insert draft must not render from the column template")
	}
}

// A template can pin a look via Variant and fixed data via Set, and the cell
// still surfaces RowAction on click.
func TestCellTemplate_VariantAndFixedValues(t *testing.T) {
	cellTemplateTheme(t)
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
	d := dispatch.ActiveDispatcher()

	tt := templateTree(t, &CellTemplate{Widget: "Button", Variant: "Icon", Set: map[string]string{"IconName": "close", "Tooltip": "Remove"}},
		map[string]any{"name": "alpha"},
		map[string]any{"name": "beta"},
	)
	fresh := NewButton("x", "")
	if err := catalog.ApplyVariant(fresh, "Button", "Icon"); err != nil {
		t.Fatal(err)
	}

	for i, n := range tt.VisibleNodes() {
		btn, ok := tt.cellFor(n, 1).(*Button)
		if !ok {
			t.Fatalf("row %d cell = %T, want *Button", i, tt.cellFor(n, 1))
		}
		if btn.Label.IconName != "close" {
			t.Errorf("row %d IconName = %q, want close", i, btn.Label.IconName)
		}
		if btn.Tooltip != "Remove" {
			t.Errorf("row %d Tooltip = %q, want Remove", i, btn.Tooltip)
		}
		if btn.Variant != fresh.Variant {
			t.Errorf("row %d Variant = %v, want %v", i, btn.Variant, fresh.Variant)
		}
	}

	var got *RowActionEvent
	tt.SubscribeRowAction(func(ev RowActionEvent) { e := ev; got = &e })

	live := tt.VisibleNodes()[0]
	btn, ok := tt.cellFor(live, 1).(*Button)
	if !ok {
		t.Fatalf("cell = %T, want *Button", tt.cellFor(live, 1))
	}
	bb := btn.Bounds()
	if bb.W <= 0 || bb.H <= 0 {
		t.Fatalf("button cell has empty bounds %+v after layout", bb)
	}
	d.SimulateClick(tt, core.MouseButtonLeft, render.ScreenPoint{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}, core.Modifiers(0), time.Now())

	if got == nil {
		t.Fatal("clicking the templated Button did not publish RowAction")
	}
	if got.Col != 1 {
		t.Errorf("RowAction.Col = %d, want 1", got.Col)
	}
}

// A feature name in Set is refused: it is not a data field.
func TestCellTemplate_FixedValuesRefuseFeatures(t *testing.T) {
	cellTemplateTheme(t)
	var buf bytes.Buffer
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { buf.WriteString(msg + "\n") })
	}

	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "Button", Set: map[string]string{"Size": "Small"}},
		map[string]any{"name": "alpha"},
		map[string]any{"name": "beta"},
	)
	for _, n := range tt.VisibleNodes() {
		btn, ok := tt.cellFor(n, 1).(*Button)
		if !ok {
			t.Fatalf("cell = %T, want *Button", tt.cellFor(n, 1))
		}
		_ = btn
	}
	if n := strings.Count(buf.String(), `no data field "Size"`); n != 1 {
		t.Errorf("refused feature logged %d times, want once; log:\n%s", n, buf.String())
	}
}

// An unknown Variant is skipped and logged once; the cell still renders.
func TestCellTemplate_UnknownVariantSkipped(t *testing.T) {
	cellTemplateTheme(t)
	var buf bytes.Buffer
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { buf.WriteString(msg + "\n") })
	}

	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "Button", Variant: "NoSuchVariant"},
		map[string]any{"name": "alpha"},
		map[string]any{"name": "beta"},
	)
	for i, n := range tt.VisibleNodes() {
		btn, ok := tt.cellFor(n, 1).(*Button)
		if !ok {
			t.Fatalf("row %d cell = %T, want *Button", i, tt.cellFor(n, 1))
		}
		_ = btn
	}
	if n := strings.Count(buf.String(), "variant skipped"); n != 1 {
		t.Errorf("unknown variant logged %d times, want once; log:\n%s", n, buf.String())
	}
}

// A row value overrides a fixed value when both name the same field.
func TestCellTemplate_RowValueBeatsFixedValue(t *testing.T) {
	cellTemplateTheme(t)
	tt := templateTree(t, &CellTemplate{Widget: "Button", Set: map[string]string{"Text": "fixed"}, Props: map[string]string{"Text": "name"}},
		map[string]any{"name": "Ada"},
	)
	for _, n := range tt.VisibleNodes() {
		btn, ok := tt.cellFor(n, 1).(*Button)
		if !ok {
			t.Fatalf("cell = %T, want *Button", tt.cellFor(n, 1))
		}
		if btn.Text != "Ada" {
			t.Errorf("Text = %q, want Ada", btn.Text)
		}
	}
}
