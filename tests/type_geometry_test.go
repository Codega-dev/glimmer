package tests

import (
	"testing"

	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// Geometry that derives from text must measure from the role that text paints
// in, so it grows when the text grows (owner decision 3, 2026-11-25). These
// tests pin that across widgets: at the default BaseFontSize 18 every height
// is what it was before the text-role program, and at BaseFontSize 22 each
// grows with its role — Body for rows and fields, Title for a Tree's header
// and section headings.

// typeGeomTheme installs the light theme at base (0 keeps the default 18)
// and restores the previous theme after the test.
func typeGeomTheme(t *testing.T, base int) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	setTypeGeomBase(base)
}

// setTypeGeomBase switches the active theme to the light theme at base
// (0 keeps the default 18) without registering a restore.
func setTypeGeomBase(base int) {
	tk := themes.LightTokens()
	if base > 0 {
		tk.BaseFontSize = base
	}
	theme.SetTheme(themes.Build(tk))
}

// typeGeomPopupLayer installs a dispatcher with a popup layer so a Menu can
// open headless, and restores the previous dispatcher after the test.
func typeGeomPopupLayer(t *testing.T) {
	t.Helper()
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
}

func typeGeomTree() *inputs.Tree {
	tt := inputs.NewTree("type-geom-tree")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetColumns([]inputs.TreeColumn{{Title: "Name"}, {Title: "Status"}})
	tt.SetSource(&inputs.SliceSource[inputs.Row]{
		Items: []inputs.Row{{Key: "a", Label: "alpha"}, {Key: "b", Label: "bravo"}},
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	})
	tt.Layout(render.Rect{W: 400, H: 300})
	return tt
}

func typeGeomField(v theme.TextInputVariant, label, helper string) int {
	ti := inputs.NewTextInput("type-geom-field")
	ti.SetVariant(v)
	if label != "" {
		ti.SetLabel(label)
	}
	if helper != "" {
		ti.SetHelperText(helper)
	}
	return ti.Measure(render.Constraints{}).H
}

// typeGeomCardRow is the height of one SelectableList Card-indicator option:
// content padding on both sides plus one Body title line.
func typeGeomCardRow() int {
	s := inputs.NewSelectableList("type-geom-list", []string{"Option"})
	s.Indicator = inputs.SelectableIndicatorCard
	return s.Measure(render.Constraints{}).H
}

// typeGeomMenu opens a Menu headless; the caller hides it.
func typeGeomMenu() *inputs.Menu {
	m := inputs.NewMenu("type-geom-menu", []menus.MenuItem{{Label: "Open"}, {Label: "Save"}})
	m.Show(render.Point{X: 50, Y: 50})
	return m
}

func typeGeomLine(v theme.UITextStyleVariant) int {
	h, _ := theme.UITextMetrics(v)
	return h
}

// The heights before the text-role program, at the default theme: a
// SelectableList Card option is Space(3)×2 + the 16px reference line = 40,
// and a Menu item is the 16px line + 2×Space(2) = 32 (the dense row target
// Space(RowUnitDense) = 28 snapped to the nearest padding multiple).
const (
	preProgramCardRowH  = 40
	preProgramMenuItemH = 32
)

func TestTextGeometryAtDefaultBase(t *testing.T) {
	typeGeomTheme(t, 0)
	typeGeomPopupLayer(t)

	tt := typeGeomTree()
	if got := tt.RowHeightPx(); got != 40 {
		t.Errorf("Tree row = %d, want 40", got)
	}
	if got := tt.HeaderHeightPx(); got != 44 {
		t.Errorf("Tree header = %d, want 44 (one Title line 20 + 2×Space(RowPadV) 24)", got)
	}

	// TextInput heights as type-fields reported them.
	fields := []struct {
		name          string
		v             theme.TextInputVariant
		label, helper string
		want          int
	}{
		{"Outlined unlabelled", theme.TextInputOutlined, "", "", 40},
		{"Outlined with label and helper", theme.TextInputOutlined, "Project name", "Lowercase", 63},
		// Plan 690: one height per size, so a Medium Filled field is the
		// Medium button's 40 with or without a label (type-fields gave 46).
		{"Filled", theme.TextInputFilled, "", "", 40},
		{"Filled with helper", theme.TextInputFilled, "Project name", "Lowercase", 56},
		{"Bare", theme.TextInputBare, "", "", 20},
	}
	for _, f := range fields {
		if got := typeGeomField(f.v, f.label, f.helper); got != f.want {
			t.Errorf("TextInput %s = %d, want %d", f.name, got, f.want)
		}
	}

	b := inputs.NewButton("type-geom-button", "Save")
	b.SetSize(theme.ButtonSizeMedium)
	if got := b.Measure(render.Constraints{}).H; got != 40 {
		t.Errorf("Medium Button = %d, want 40", got)
	}

	if got := typeGeomCardRow(); got != preProgramCardRowH {
		t.Errorf("SelectableList Card option = %d, want its pre-program %d", got, preProgramCardRowH)
	}
	m := typeGeomMenu()
	defer m.Hide()
	if got := m.RowBounds(0).H; got != preProgramMenuItemH {
		t.Errorf("Menu item = %d, want its pre-program %d", got, preProgramMenuItemH)
	}
}

func TestTextGeometryFollowsBaseFontSize(t *testing.T) {
	typeGeomTheme(t, 0)
	typeGeomPopupLayer(t)

	// The open menu is built at the default theme, then re-measured live after
	// the base changes: its padding multiple stays, so only its text line moves.
	m := typeGeomMenu()
	defer m.Hide()
	defMenu := m.RowBounds(0).H
	defCard := typeGeomCardRow()
	defBody := typeGeomLine(theme.UITextStyleBody)

	setTypeGeomBase(22)
	body := typeGeomLine(theme.UITextStyleBody)
	title := typeGeomLine(theme.UITextStyleTitle)
	if body != 19 || title != 25 {
		t.Fatalf("base 22: Body line %d, Title line %d, want 19 and 25", body, title)
	}
	pad := 2 * theme.Active().Tokens.Space(float64(theme.InsetUnitMd))

	tt := typeGeomTree()
	if got, want := tt.RowHeightPx(), body+pad; got != want {
		t.Errorf("Tree row at base 22 = %d, want Body line %d + %d = %d", got, body, pad, want)
	}
	if got, want := tt.HeaderHeightPx(), title+pad; got != want {
		t.Errorf("Tree header at base 22 = %d, want Title line %d + %d = %d", got, title, pad, want)
	}

	// Outlined: the Medium floor (the Medium button's 40) while one Body
	// line plus Space(1) above and below fits it (Plan 690: one height per
	// size); only a Body line too tall for the floor grows the box.
	fieldWant := 40
	if grown := body + 2*theme.Active().Tokens.Space(1); grown > fieldWant {
		fieldWant = grown
	}
	if got := typeGeomField(theme.TextInputOutlined, "", ""); got != fieldWant {
		t.Errorf("TextInput Outlined at base 22 = %d, want max(Medium floor 40, Body line %d + 2 × Space(1)) = %d", got, body, fieldWant)
	}

	delta := body - defBody
	if delta != 3 {
		t.Fatalf("Body line delta = %d, want 19 − 16 = 3", delta)
	}
	if got, want := typeGeomCardRow(), defCard+delta; got != want {
		t.Errorf("SelectableList Card option at base 22 = %d, want %d + %d = %d", got, defCard, delta, want)
	}
	if got, want := m.RowBounds(0).H, defMenu+delta; got != want {
		t.Errorf("Menu item at base 22 = %d, want %d + %d = %d", got, defMenu, delta, want)
	}

	lbl := inputs.NewLabel("type-geom-label", "Body text")
	lbl.Typography = theme.UITextStyleBody
	if got := lbl.Measure(render.Constraints{}).H; got != 19 {
		t.Errorf("Body Label at base 22 = %d, want 19", got)
	}
}

func TestTreeRemeasuresOnThemeChange(t *testing.T) {
	typeGeomTheme(t, 0)
	tt := typeGeomTree()

	steps := []struct {
		base        int
		row, header int
	}{
		{0, 40, 44},
		{22, 43, 49},
		{0, 40, 44},
	}
	for _, s := range steps {
		setTypeGeomBase(s.base)
		if got := tt.RowHeightPx(); got != s.row {
			t.Errorf("base %d: RowHeightPx = %d, want %d", s.base, got, s.row)
		}
		if got := tt.HeaderHeightPx(); got != s.header {
			t.Errorf("base %d: HeaderHeightPx = %d, want %d", s.base, got, s.header)
		}
	}
}
