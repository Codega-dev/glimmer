package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// TestEveryListFieldSpecRefusesScalarDecode ranges the whole catalog: every
// FieldString spec (Fields, Features, Style) whose Default is not a string
// must refuse a scalar decode, so a Tree cell template mapping a row value
// onto it is skipped instead of panicking in spec.Set.
func TestEveryListFieldSpecRefusesScalarDecode(t *testing.T) {
	for _, w := range catalog.All() {
		for _, fs := range w.AllFields() {
			if fs.Type != catalog.FieldString {
				continue
			}
			switch fs.Default.(type) {
			case nil, string:
				continue
			}
			if _, err := catalog.DecodeFieldValue(fs, "x"); err == nil {
				t.Errorf("%s.%s: DecodeFieldValue(\"x\") = nil error, want the takes-a-list error (Default %T)", w.Name, fs.Name, fs.Default)
			}
		}
	}
}

// TestCellTemplate_ListPropFromRowValueDoesNotPanic maps a row value onto
// ComboBox.Options (a list-backed FieldString): the mapping is skipped, the
// cell stays a *ComboBox, and the template error is published exactly once
// across two rows.
func TestCellTemplate_ListPropFromRowValueDoesNotPanic(t *testing.T) {
	cellTemplateTheme(t)
	var msgs []string
	observe := func(tt *Tree) {
		tt.SubscribeTemplateError(func(msg string) { msgs = append(msgs, msg) })
	}
	tt := templateTreeObserved(t, observe, &CellTemplate{Widget: "ComboBox", Props: map[string]string{"Options": "pct"}},
		map[string]any{"name": "alpha", "pct": "a"},
		map[string]any{"name": "beta", "pct": "b"},
	)
	rows := tt.VisibleNodes()
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	for i, n := range rows {
		cell := tt.cellFor(n, 1)
		if _, ok := cell.(*ComboBox); !ok {
			t.Fatalf("row %d cell = %T, want *ComboBox", i, cell)
		}
	}
	n := 0
	for _, m := range msgs {
		if strings.Contains(m, "cannot take row value") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("template error published %d times across 2 rows, want exactly once; log: %q", n, msgs)
	}
}
