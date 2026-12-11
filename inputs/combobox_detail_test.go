package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func detailCombo() *ComboBox {
	c := NewComboBox("c", []string{"Build", "bindData", "exportCSV"})
	c.SetComboVariant(ComboAutocomplete)
	c.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 36})
	c.GroupBy = func(idx int, _ string) string {
		if idx < 2 {
			return "This page"
		}
		return "Functions — util.go"
	}
	c.OptionDetail = func(_ int, v string) string {
		switch v {
		case "Build":
			return "Build lays out this widget's initial child tree."
		case "bindData":
			return "bindData wires this page's datasets to their widgets and installs the mutators."
		}
		return "Writes the current rows to a CSV file."
	}
	return c
}

func TestComboBox_OptionDetailReachesTheRow(t *testing.T) {
	c := detailCombo()
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !c.Expanded() {
		t.Fatal("click should open the dropdown")
	}

	got := map[string]string{}
	for _, n := range c.content.list.VisibleNodes() {
		if n.IsSubheader {
			continue
		}
		got[n.Label] = n.Detail
	}
	if len(got) != 3 {
		t.Fatalf("built %d option rows, want 3: %v", len(got), got)
	}
	if !strings.HasPrefix(got["Build"], "Build lays out") {
		t.Errorf("Build detail = %q, want its doc sentence", got["Build"])
	}
	if got["exportCSV"] == "" {
		t.Error("exportCSV row carries no supporting text")
	}
}

func TestComboBox_NoDetailLeavesRowsSingleLine(t *testing.T) {
	c := NewComboBox("c", []string{"a", "b"})
	c.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 36})
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !c.Expanded() {
		t.Fatal("click should open the dropdown")
	}
	for _, n := range c.content.list.VisibleNodes() {
		if n.Detail != "" {
			t.Errorf("row %q gained supporting text without OptionDetail: %q", n.Label, n.Detail)
		}
	}
}

func TestComboBox_FilterMatchesSupportingText(t *testing.T) {
	c := detailCombo()
	c.input.SetText("datasets")
	c.refilter()

	if len(c.filtered) != 1 || c.options[c.filtered[0]] != "bindData" {
		var names []string
		for _, i := range c.filtered {
			names = append(names, c.options[i])
		}
		t.Errorf("filtered = %v, want just bindData (matched on its detail)", names)
	}

	c.input.SetText("export")
	c.refilter()
	if len(c.filtered) != 1 || c.options[c.filtered[0]] != "exportCSV" {
		t.Errorf("label match broken: filtered = %v", c.filtered)
	}
}

func TestTree_DetailRowWrapsInsteadOfTruncating(t *testing.T) {
	tt := NewList("l")
	ttSrc := &SliceSource[Row]{Items: []Row{Row{Key: "onAdd", Detail: "Adds a row.", Label: "onAdd"}, Row{Key: "refresh", Detail: "Re-runs the active query against the configured server, reconciles the result with any unsaved local edits, and repaints the table without disturbing the scroll position.", Label: "refresh"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	tt.SetSource(ttSrc)

	tt.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})

	plain := NewList("p")
	plainSrc := &SliceSource[Row]{Items: []Row{Row{Key: "onAdd", Label: "onAdd"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	plain.SetSource(plainSrc)
	plain.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 400})

	shortH, longH := tt.rowHOf(0), tt.rowHOf(1)
	plainH := plain.rowHOf(0)
	if shortH <= plainH {
		t.Errorf("a detail row (%d) should be taller than a bare row (%d) — the second line", shortH, plainH)
	}
	if longH <= shortH {
		t.Errorf("long detail row (%d) should exceed the short one (%d) — it must wrap, not ellipsize", longH, shortH)
	}
}

func TestComboBox_PairDetailReachesTheRow(t *testing.T) {
	c := NewComboBox("c", nil)
	c.SetOptionPairs([]ComboOption{
		{Value: "s1", Label: "Confirmed", Detail: "A human accepted it as a real bug"},
		{Value: "s2", Label: "Dismissed", Detail: "A human closed it — not a bug, or won't fix"},
	})
	c.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 36})
	c.SetExpanded(true)

	got := map[string]string{}
	for _, n := range c.content.list.VisibleNodes() {
		got[n.Label] = n.Detail
	}
	if got["Confirmed"] != "A human accepted it as a real bug" {
		t.Errorf("Confirmed detail = %q", got["Confirmed"])
	}
	if got["Dismissed"] == "" {
		t.Error("Dismissed row carries no supporting text")
	}
}

func TestComboBox_PairDetailIsFilteredAndOverridable(t *testing.T) {
	c := NewComboBox("c", nil)
	c.SetComboVariant(ComboAutocomplete)
	c.SetOptionPairs([]ComboOption{
		{Value: "s1", Label: "Confirmed", Detail: "queued for the AI to draft a fix"},
		{Value: "s2", Label: "Dismissed", Detail: "not a bug, or won't fix"},
	})
	c.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 36})

	c.input.SetText("queued")
	c.refilter()
	if len(c.filtered) != 1 || c.filtered[0] != 0 {
		t.Errorf("filtering on detail text matched %v, want just option 0", c.filtered)
	}

	c.OptionDetail = func(idx int, _ string) string { return "computed " + c.Options()[idx] }
	if got := c.optionDetailAt(0); got != "computed Confirmed" {
		t.Errorf("callback should override the pair detail, got %q", got)
	}
}
