package inputs

import (
	"image/color"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

var choiceStatusEntries = []ValueIcon{
	{Value: "open", Icon: "radio_button_unchecked", Label: "Open", Tone: ToneNeutral},
	{Value: "in_review", Icon: "visibility", Label: "In review", Tone: ToneInfo},
	{Value: "blocked", Icon: "block", Label: "Blocked", Tone: ToneError},
	{Value: "done", Icon: "check_circle", Label: "Done", Tone: ToneSuccess},
}

var choiceStatusValues = []string{"open", "in_review", "blocked", "done", "escalated", ""}

func choiceTree(t *testing.T, th *theme.Theme, mut func(col *TreeColumn)) (*Tree, *recordingMutator) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })
	col := TreeColumn{Title: "Status", Sizing: ColumnFixed, Width: 180,
		ValueStyle: ValueStyleChip, ValueIcons: choiceStatusEntries,
		Editor: CellEditor{Kind: EditChoice, Options: []string{"open", "in_review", "blocked", "done", "escalated"}}}
	if mut != nil {
		mut(&col)
	}
	tt := NewTree("choice-chips")
	rec := &recordingMutator{}
	tt.Mutator = rec
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]TreeColumn{{Title: "Title", Sizing: ColumnFixed, Width: 160}, col})
	root := &TreeNode{Label: "root", Expanded: true}
	for i, v := range choiceStatusValues {
		root.Children = append(root.Children, &TreeNode{
			Label: "Task " + string(rune('A'+i)), Texts: []string{"", v},
		})
	}
	tt.SetRoot(root)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	return tt, rec
}

// listChips returns the dropdown list's chip cells in row order.
func listChips(cb *ComboBox) []*Chip {
	var out []*Chip
	l := cb.content.list
	for _, n := range l.VisibleNodes() {
		i, ok := keyOptionIndex(l.RowKeyOf(n))
		if !ok {
			continue
		}
		cell := l.cellFor(n, 0)
		if cell == nil {
			continue
		}
		wantID := cb.ID() + "_optchip" + strconv.Itoa(i)
		if chip, ok := core.FindByID(cell, wantID).(*Chip); ok {
			out = append(out, chip)
		}
	}
	return out
}

func choiceNear(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) int {
		v := int(x) - int(y)
		if v < 0 {
			v = -v
		}
		return v
	}
	return d(a.R, b.R) <= tol && d(a.G, b.G) <= tol && d(a.B, b.B) <= tol
}

func choiceCombo(t *testing.T, tt *Tree, row int) *ComboBox {
	t.Helper()
	cb, ok := tt.cellFor(tt.visible[row], 1).(*ComboBox)
	if !ok {
		t.Fatalf("row %d Status cell = %T, want *ComboBox", row, tt.cellFor(tt.visible[row], 1))
	}
	return cb
}

func TestEditChoiceDropdownDrawsChips(t *testing.T) {
	tt, rec := choiceTree(t, theme.Active(), nil)
	cb := choiceCombo(t, tt, 0)
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	defer cb.pop.Dismiss()
	chips := listChips(cb)
	want := []string{"Open", "In review", "Blocked", "Done", "escalated"}
	if len(chips) != len(want) {
		t.Fatalf("%d chip rows, want %d", len(chips), len(want))
	}
	for i, w := range want {
		if chips[i].Text != w {
			t.Errorf("row %d chip = %q, want %q", i, chips[i].Text, w)
		}
	}
	if chips[4].Color != WidgetColorDefault {
		t.Errorf("escalated chip colour = %v, want neutral", chips[4].Color)
	}
	s := canvas.NewCPUSurface(1200, 900)
	cb.pop.Draw(s)
	img := s.Image()
	b := chips[2].Bounds()
	_, _, soft, _ := statusTones(theme.Active().Tokens, WidgetColorError)
	got := img.RGBAAt(b.X+3, b.Y+b.H/2)
	bg := img.RGBAAt(b.Right()+4, b.Y+b.H/2)
	if want := blendOverRGBA(soft, bg); !choiceNear(got, want, 3) {
		t.Errorf("Blocked chip body = %v, want soft Error fill %v", got, want)
	}
	clickComboRow(cb, 2)
	if len(rec.updates) != 1 || rec.updates[0].text != "blocked" {
		t.Fatalf("commits = %+v, want one commit of blocked", rec.updates)
	}
}

func blendOverRGBA(src, dst color.RGBA) color.RGBA {
	a := int(src.A)
	f := func(s, d uint8) uint8 { return uint8((int(s)*a + int(d)*(255-a)) / 255) }
	return color.RGBA{f(src.R, dst.R), f(src.G, dst.G), f(src.B, dst.B), 255}
}

func TestChoiceTriggerMatchesDisplayChip(t *testing.T) {
	tt, _ := choiceTree(t, theme.Active(), nil)
	for row, wantText := range map[int]string{1: "In review", 4: "escalated"} {
		cb := choiceCombo(t, tt, row)
		cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
		cb.Layout(cb.Bounds())
		cb.syncAdornments()
		if len(cb.chipAdorn.chips) == 0 {
			cb.chipAdorn.syncChips()
		}
		if len(cb.chipAdorn.chips) != 1 {
			t.Fatalf("row %d trigger has %d chips, want 1", row, len(cb.chipAdorn.chips))
		}
		c := cb.chipAdorn.chips[0]
		if c.Text != wantText {
			t.Errorf("row %d chip = %q, want %q", row, c.Text, wantText)
		}
		if row == 1 && (c.Icon != "visibility" || c.Color != WidgetColorInfo) {
			t.Errorf("row 1 chip icon %q colour %v, want visibility / info", c.Icon, c.Color)
		}
		if row == 4 && (c.Icon != "" || c.Color != WidgetColorDefault) {
			t.Errorf("off-list chip icon %q colour %v, want neutral", c.Icon, c.Color)
		}
		if cb.input.text != "" {
			t.Errorf("row %d trigger also shows text %q", row, cb.input.text)
		}
	}
}

func TestComboOptionChipRowsOnlyForChipOptions(t *testing.T) {
	cb := NewComboBox("cb", nil)
	cb.SetOptionPairs([]ComboOption{
		{Value: "a", Label: "Alpha", Chip: true, Tone: ToneSuccess, Icon: "check_circle"},
		{Value: "b", Label: "Beta"},
	})
	cb.GroupBy = func(i int, _ string) string { return "G" }
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	chips := listChips(cb)
	if len(chips) != 1 || chips[0].Text != "Alpha" {
		t.Fatalf("chip rows = %d, want exactly Alpha", len(chips))
	}
	l := cb.content.list
	for _, n := range l.VisibleNodes() {
		w := l.cellFor(n, 0)
		hasChip := false
		if w != nil {
			if i, ok := keyOptionIndex(l.RowKeyOf(n)); ok {
				wantID := cb.ID() + "_optchip" + strconv.Itoa(i)
				if _, ok := core.FindByID(w, wantID).(*Chip); ok {
					hasChip = true
				}
			}
		}
		switch {
		case n.IsSubheader && w != nil:
			t.Errorf("group header drew a custom cell %T", w)
		case !n.IsSubheader && n.Label == "Beta" && hasChip:
			t.Error("plain option drew a chip")
		}
	}
	cb.pop.Dismiss()
	cb.collapse()

	cb.GroupBy = nil
	cb.RenderRow = func(dst canvas.Surface, r render.Rect, idx int, label string) {}
	cb.Open()
	defer cb.pop.Dismiss()
	if got := listChips(cb); len(got) != 0 {
		t.Errorf("RenderRow set: %d chip rows, want 0 (RenderRow wins)", len(got))
	}
}

func TestMultiPickedChipsTakeTone(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(theme.Active())
	t.Cleanup(func() { theme.SetTheme(prev) })
	cb := NewComboBox("cb", nil)
	cb.SetOptionPairs([]ComboOption{
		{Value: "blocked", Label: "Blocked", Chip: true, Tone: ToneError, Icon: "block"},
		{Value: "done", Label: "Done", Chip: true, Tone: ToneSuccess, Icon: "check_circle"},
	})
	cb.Multiple = true
	cb.ChipDisplay = true
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 300, H: 40})
	cb.selectedVals = []string{"blocked", "done"}
	cb.Layout(cb.Bounds())
	cb.syncAdornments()
	cb.chipAdorn.syncChips()
	chips := cb.chipAdorn.chips
	if len(chips) != 2 {
		t.Fatalf("%d picked chips, want 2", len(chips))
	}
	if chips[0].Color != WidgetColorError || chips[0].Icon != "block" ||
		chips[1].Color != WidgetColorSuccess || chips[1].Icon != "check_circle" {
		t.Errorf("chips = %v/%q, %v/%q", chips[0].Color, chips[0].Icon, chips[1].Color, chips[1].Icon)
	}
	cb.chipAdorn.setHot(0, false)
	if !chips[0].Deletable || !cb.chipAdorn.removable() {
		t.Error("picked chip is not deletable on hover")
	}
	cb.deselectValue("blocked")
	if v := cb.Values(); len(v) != 1 || v[0] != "done" {
		t.Errorf("after delete values = %v", v)
	}
}

func TestFilterOptionsDecorated(t *testing.T) {
	tt, _ := choiceTree(t, theme.Active(), func(c *TreeColumn) { c.Editor = CellEditor{} })
	tt.Designer.ColumnFilterOptionsFor = func(col int) []ComboOption {
		return []ComboOption{{Value: "done", Label: "done"}, {Value: "escalated", Label: "escalated"},
			{Value: "open", Label: "open"}, {Value: "blocked", Label: "Real label"}, {Value: "in_review", Label: "in_review"}}
	}
	got := tt.ColumnFilterOptions(1)
	want := []ComboOption{
		{Value: "open", Label: "Open", Icon: "radio_button_unchecked", Chip: true},
		{Value: "in_review", Label: "In review", Icon: "visibility", Tone: ToneInfo, Chip: true},
		{Value: "blocked", Label: "Real label", Icon: "block", Tone: ToneError, Chip: true},
		{Value: "done", Label: "Done", Icon: "check_circle", Tone: ToneSuccess, Chip: true},
		{Value: "escalated", Label: "escalated", Chip: true},
	}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("option %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	// Title column: no ValueIcons, no Editor: the host's list exactly.
	plain := tt.ColumnFilterOptions(0)
	host := tt.Designer.ColumnFilterOptionsFor(0)
	if len(plain) != len(host) {
		t.Fatalf("plain len %d, want %d", len(plain), len(host))
	}
	for i := range host {
		if plain[i] != host[i] {
			t.Errorf("plain option %d = %+v, want %+v", i, plain[i], host[i])
		}
	}
}

func TestFilterOptionsFromEditor(t *testing.T) {
	tt, _ := choiceTree(t, theme.Active(), func(c *TreeColumn) {
		c.ValueIcons, c.ValueStyle = nil, ValueStyleIcon
		c.Editor = CellEditor{Kind: EditChoice, Options: []string{"zeta", "open"}}
	})
	got := tt.ColumnFilterOptions(1)
	var vals []string
	for _, o := range got {
		vals = append(vals, o.Value)
	}
	want := []string{"zeta", "open", "blocked", "done", "escalated", "in_review"}
	if len(vals) != len(want) {
		t.Fatalf("values = %v, want %v", vals, want)
	}
	for i := range want {
		if vals[i] != want[i] {
			t.Fatalf("values = %v, want %v", vals, want)
		}
	}
}

func TestFilterSetListDrawsChips(t *testing.T) {
	tt, _ := choiceTree(t, theme.Active(), nil)
	e := NewFilterEditor("fe", []FilterOp{FilterIsOneOf}, tt.ColumnFilterOptions(1), ColumnFilter{Op: FilterIsOneOf})
	e.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})
	if e.valSet == nil {
		t.Fatal("no set box")
	}
	e.valSet.SetBounds(render.Rect{X: 0, Y: 0, W: 260, H: 30})
	e.valSet.browsing = true
	e.valSet.refilter()
	e.valSet.Open()
	defer e.valSet.pop.Dismiss()
	chips := listChips(e.valSet)
	if len(chips) != 5 || chips[0].Text != "Open" || chips[1].Text != "In review" {
		t.Fatalf("set list chips = %d", len(chips))
	}
	clickComboRow(e.valSet, 1)
	if v := e.valSet.Values(); len(v) != 1 || v[0] != "in_review" {
		t.Fatalf("checked values = %v, want [in_review]", v)
	}
	tt.SetColumnFilter(1, ColumnFilter{Op: FilterIsOneOf, Values: []string{"in_review"}})
	if n := len(tt.VisibleNodes()); n != 1 {
		t.Errorf("filtered rows = %d, want 1", n)
	}
}

func TestRuleEditorChoiceChips(t *testing.T) {
	tt, _ := choiceTree(t, theme.Active(), nil)
	f := tt.columnFilterField(1)
	var blocked *predicate.Option
	for i := range f.Options {
		if f.Options[i].Value == "blocked" {
			blocked = &f.Options[i]
		}
	}
	if blocked == nil || blocked.Icon != "block" || blocked.Tone != "error" || !blocked.Chip {
		t.Fatalf("blocked option = %+v", blocked)
	}
	pairs := optionPairs(f)
	for _, p := range pairs {
		if p.Value == "blocked" && (p.Tone != ToneError || !p.Chip || p.Icon != "block") {
			t.Errorf("optionPairs lost the style: %+v", p)
		}
	}
	cb := NewComboBox("v", nil)
	cb.SetOptionPairs(pairs)
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	defer cb.pop.Dismiss()
	if n := len(listChips(cb)); n != 5 {
		t.Errorf("rule value list drew %d chips, want 5", n)
	}
}

func TestComboChipRowComposedGeometry(t *testing.T) {
	cb := NewComboBox("cb-geo", nil)
	cb.SetOptionPairs([]ComboOption{
		{Value: "a", Label: "Alpha", Chip: true, Tone: ToneSuccess, Icon: "check_circle"},
		{Value: "b", Label: "Beta", Chip: true, Tone: ToneInfo, Icon: "visibility"},
	})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	defer cb.pop.Dismiss()
	l := cb.content.list
	rowH := l.RowHeightPx()
	var row *Container
	var chip *Chip
	for _, n := range l.VisibleNodes() {
		i, ok := keyOptionIndex(l.RowKeyOf(n))
		if !ok || i != 0 {
			continue
		}
		cell := l.cellFor(n, 0)
		var ok2 bool
		row, ok2 = cell.(*Container)
		if !ok2 {
			t.Fatalf("chip cell = %T, want *Container", cell)
		}
		if row.ID() != cb.ID()+"_optrow0" {
			t.Fatalf("row id = %q, want %q", row.ID(), cb.ID()+"_optrow0")
		}
		if row.Variant() != theme.ContainerPlain {
			t.Errorf("row variant = %v, want ContainerPlain (no padding)", row.Variant())
		}
		if got := row.EffectivePadding(); got != (render.Box{}) {
			t.Errorf("row padding = %+v, want zero", got)
		}
		if got := row.Base().Hints.Min.H; got != rowH {
			t.Errorf("row min height = %d, want list row %d", got, rowH)
		}
		if len(row.Children()) != 1 {
			t.Fatalf("row has %d children, want 1 (the chip)", len(row.Children()))
		}
		var ok3 bool
		chip, ok3 = row.Children()[0].(*Chip)
		if !ok3 {
			t.Fatalf("row child = %T, want *Chip", row.Children()[0])
		}
		if chip.ID() != cb.ID()+"_optchip0" {
			t.Fatalf("chip id = %q, want %q", chip.ID(), cb.ID()+"_optchip0")
		}
	}
	if row == nil || chip == nil {
		t.Fatal("no chip row found for option 0")
	}
	chipH := chip.Measure(render.Constraints{MaxW: 4096}).H
	if chipH >= rowH {
		t.Fatalf("test needs the chip shorter than the row: chip %d row %d", chipH, rowH)
	}
	if got := row.Bounds().H; got != rowH {
		t.Errorf("short row height = %d, want list row %d", got, rowH)
	}
	if got := chip.Bounds().H; got != chipH {
		t.Errorf("short chip height = %d, want natural %d", got, chipH)
	}
	if chip.Bounds().X != row.Bounds().X {
		t.Errorf("chip X = %d, want row X %d (left-aligned)", chip.Bounds().X, row.Bounds().X)
	}
	if wantY := row.Bounds().Y + (row.Bounds().H-chip.Bounds().H)/2; chip.Bounds().Y != wantY {
		t.Errorf("chip Y = %d, want centred %d", chip.Bounds().Y, wantY)
	}

	tall := NewStatusChip("tall", "Tall", "", ToneInfo)
	tall.HeightUnits = 20
	tallH := tall.Measure(render.Constraints{MaxW: 4096}).H
	if tallH <= rowH {
		t.Fatalf("test needs the chip taller than the row: chip %d row %d", tallH, rowH)
	}
	tallRow := NewContainer("tallrow")
	tallRow.SetVariant(theme.ContainerPlain)
	tallRow.SetLayout(layout.NewHorizontalLayout(0))
	tallRow.SetLayoutCrossAlign(core.AlignCenter)
	tallRow.AddChild(tall)
	tallRow.SetMinSize(0, rowH)
	ms := tallRow.Measure(render.Constraints{MaxW: 200})
	if ms.H != tallH {
		t.Errorf("tall row measured H = %d, want chip H %d", ms.H, tallH)
	}
	tallRow.Layout(render.Rect{X: 10, Y: 20, W: 200, H: ms.H})
	if got := tallRow.Bounds().H; got != tallH {
		t.Errorf("tall row height = %d, want chip H %d", got, tallH)
	}
	if got := tall.Bounds().H; got != tallH {
		t.Errorf("tall chip height = %d, want natural %d", got, tallH)
	}
	if tall.Bounds().X != tallRow.Bounds().X {
		t.Errorf("tall chip X = %d, want row X %d (left-aligned)", tall.Bounds().X, tallRow.Bounds().X)
	}
	if tall.Bounds().Y != tallRow.Bounds().Y {
		t.Errorf("tall chip Y = %d, want row Y %d (fills the row)", tall.Bounds().Y, tallRow.Bounds().Y)
	}
}

func TestComboChipClickOnChipPicksOption(t *testing.T) {
	cb := NewComboBox("cb-click", nil)
	cb.SetOptionPairs([]ComboOption{
		{Value: "a", Label: "Alpha", Chip: true, Tone: ToneSuccess, Icon: "check_circle"},
		{Value: "b", Label: "Beta", Chip: true, Tone: ToneInfo, Icon: "visibility"},
	})
	cb.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 30})
	cb.Open()
	defer cb.pop.Dismiss()
	chips := listChips(cb)
	if len(chips) != 2 {
		t.Fatalf("%d chip rows, want 2", len(chips))
	}
	chip := chips[1]
	pt := render.Point{X: chip.Bounds().X + chip.Bounds().W/2, Y: chip.Bounds().Y + chip.Bounds().H/2}
	cb.content.list.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pt})
	if cb.Selected != 1 {
		t.Fatalf("click on the chip selected = %d, want 1 (Beta)", cb.Selected)
	}
}
