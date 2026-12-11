package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/predicate"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ticketTree is a field-keyed table: one row per ticket with a status.
func ticketTree(t *testing.T) *Tree {
	t.Helper()
	installCardTheme(t)
	tt := NewTable("tickets")
	tt.SetColumns([]TreeColumn{{Title: "Ticket", Field: "ticket"}, {Title: "Status", Field: "status"}})
	rows := []Row{
		{Key: "a", Label: "AUTH-14", Record: map[string]any{"ticket": "AUTH-14", "status": "overdue"}},
		{Key: "b", Label: "PAY-07", Record: map[string]any{"ticket": "PAY-07", "status": "open"}},
		{Key: "c", Label: "DOC-03", Record: map[string]any{"ticket": "DOC-03", "status": "closed"}},
	}
	tt.SetSource(&SliceSource[Row]{Items: rows, Key: func(r Row) RowKey { return r.Key }, Row: func(r Row) Row { return r }})
	tt.Layout(render.Rect{W: 400, H: 300})
	return tt
}

func statusIs(v string) string {
	return predicate.Node{Op: predicate.OpEq, Ref: "status", Val: v}.Canonical()
}

func visibleTickets(tt *Tree) []string {
	var out []string
	for _, n := range tt.VisibleNodes() {
		if n != nil && !tt.isSourceSentinel(n) {
			out = append(out, n.Label)
		}
	}
	return out
}

func TestRowFillConditionsFirstMatchWins(t *testing.T) {
	tt := ticketTree(t)
	errFill := theme.TokenColor(theme.ColorErrorContainer)
	warnFill := theme.TokenColor(theme.ColorWarningContainer)
	tt.RowFill = theme.TokenColor(theme.ColorSurfaceHigh) // otherwise
	tt.SetRowConditionals("RowFill", []catalog.Conditional{
		{When: statusIs("overdue"), Value: errFill.String()},
		{When: statusIs("overdue"), Value: warnFill.String()}, // shadowed: first match wins
		{When: statusIs("open"), Value: warnFill.String()},
	})
	tok := theme.Active().Tokens
	byLabel := map[string]*TreeNode{}
	for _, n := range tt.VisibleNodes() {
		byLabel[n.Label] = n
	}
	if got := tt.rowFillFor(byLabel["AUTH-14"]); got != errFill.Resolve(tok) {
		t.Errorf("overdue row fill = %v, want ErrorContainer", got)
	}
	if got := tt.rowFillFor(byLabel["PAY-07"]); got != warnFill.Resolve(tok) {
		t.Errorf("open row fill = %v, want WarningContainer", got)
	}
	if got := tt.rowFillFor(byLabel["DOC-03"]); got != tok.SurfaceHigh {
		t.Errorf("unmatched row must fall through to otherwise (SurfaceHigh), got %v", got)
	}
}

func TestRowVisibleConditionsHideRows(t *testing.T) {
	tt := ticketTree(t)
	tt.SetRowConditionals("RowVisible", []catalog.Conditional{{When: statusIs("closed"), Value: "false"}})
	got := visibleTickets(tt)
	if len(got) != 2 || got[0] != "AUTH-14" || got[1] != "PAY-07" {
		t.Fatalf("visible rows = %v, want the closed ticket hidden", got)
	}
	tt.SetRowConditionals("RowVisible", nil)
	if got := visibleTickets(tt); len(got) != 3 {
		t.Errorf("clearing the conditions must show every row again, got %v", got)
	}
}

// TestRowTextColorFollowsLiveState: a state.* condition is re-evaluated at
// paint, so hovering a row recolours its default cells — and only those.
func TestRowTextColorFollowsLiveState(t *testing.T) {
	tt := ticketTree(t)
	hot := theme.TokenColor(theme.ColorPrimary)
	tt.SetRowConditionals("RowTextColor", []catalog.Conditional{
		{When: predicate.Node{Op: predicate.OpEq, Ref: "state.hovered", Val: "true"}.Canonical(), Value: hot.String()},
	})
	row := tt.VisibleNodes()[0]
	if got := tt.rowTextColorFor(row); !got.IsZero() {
		t.Fatalf("an unhovered row keeps the default text, got %v", got)
	}
	tt.hot = row
	if got := tt.rowTextColorFor(row); got != hot {
		t.Fatalf("the hovered row's text = %v, want Primary", got)
	}
	cell := tt.cellFor(row, 0)
	tt.tintDefaultCell(cell, row, 0, tt.rowTextColorFor(row))
	if lbl, ok := cell.(*Label); !ok || lbl.TextColor != hot {
		t.Errorf("the default cell must wear the row colour, got %#v", cell)
	}
	authored := NewLabel("authored", "x")
	tt.tintDefaultCell(authored, row, 0, hot)
	if !authored.TextColor.IsZero() {
		t.Error("an authored cell keeps its own colour")
	}
}

// TestVariantDeliversRowConditionals: a variant's per-row conditions reach the
// Tree through ApplyVariant, and a variant without them clears them.
func TestVariantDeliversRowConditionals(t *testing.T) {
	tt := ticketTree(t)
	with := catalog.Variant{Base: "Tree", Name: "TestOverdueRows", FieldConditionals: map[string][]catalog.Conditional{
		"RowFill": {{When: statusIs("overdue"), Value: theme.TokenColor(theme.ColorErrorContainer).String()}},
	}}
	catalog.RegisterVariant(with)
	catalog.RegisterVariant(catalog.Variant{Base: "Tree", Name: "TestPlainRows"})
	t.Cleanup(func() {
		catalog.UnregisterVariant("Tree", "TestOverdueRows")
		catalog.UnregisterVariant("Tree", "TestPlainRows")
	})
	if err := catalog.ApplyVariant(tt, "Tree", "TestOverdueRows"); err != nil {
		t.Fatal(err)
	}
	if n := len(tt.RowConditionals("RowFill")); n != 1 {
		t.Fatalf("variant row conditions = %d, want 1", n)
	}
	if err := catalog.ApplyVariant(tt, "Tree", "TestPlainRows"); err != nil {
		t.Fatal(err)
	}
	if n := len(tt.RowConditionals("RowFill")); n != 0 {
		t.Errorf("a variant without row conditions must clear them, still %d", n)
	}
}

func TestRowSchemaListsColumnsThenState(t *testing.T) {
	tt := ticketTree(t)
	fs := tt.RowSchema().Fields()
	var refs []string
	for _, f := range fs {
		refs = append(refs, f.Ref)
	}
	want := []string{"ticket", "status", "state.selected", "state.hovered", "state.disabled"}
	if len(refs) != len(want) {
		t.Fatalf("RowSchema refs = %v, want %v", refs, want)
	}
	for i := range want {
		if refs[i] != want[i] {
			t.Fatalf("RowSchema refs = %v, want %v", refs, want)
		}
	}
	// A non-per-row field is refused.
	tt.SetRowConditionals("ShowFilter", []catalog.Conditional{{When: statusIs("x"), Value: "true"}})
	if len(tt.RowConditionals("ShowFilter")) != 0 {
		t.Error("only PerRow fields take row conditions")
	}
}
