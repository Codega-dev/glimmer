package catalogscan_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog/catalogscan"
)

// loadFixture loads testdata/forms and indexes its fields by
// "<Widget>.<List>.<Name>".
func loadFixture(t *testing.T) ([]catalogscan.Widget, map[string]catalogscan.Field) {
	t.Helper()
	ws, err := catalogscan.Load(".", "./testdata/forms")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	byKey := map[string]catalogscan.Field{}
	for _, w := range ws {
		for _, f := range w.Fields {
			byKey[w.Name+"."+f.List+"."+f.Name] = f
		}
	}
	return ws, byKey
}

func TestLoadFixtureWidgets(t *testing.T) {
	ws, _ := loadFixture(t)
	if len(ws) != 2 {
		t.Fatalf("got %d widgets, want 2", len(ws))
	}
	want := []struct{ name, ctor string }{{"Box", "NewBox"}, {"Gizmo", "NewGizmo"}}
	for i, w := range want {
		if ws[i].Name != w.name || ws[i].Constructor != w.ctor {
			t.Errorf("widget %d: got %s/%s, want %s/%s", i, ws[i].Name, ws[i].Constructor, w.name, w.ctor)
		}
		if ws[i].Package != "github.com/ricochet2200/glimmer/catalog/catalogscan/testdata/forms" {
			t.Errorf("widget %s: Package %q", ws[i].Name, ws[i].Package)
		}
	}
}

func TestLoadFixtureRecognizedForms(t *testing.T) {
	_, byKey := loadFixture(t)
	cases := []struct {
		key           string
		kind          catalogscan.SetKind
		target, value string
	}{
		{"Box.Fields.Label", catalogscan.SetMethod, "SetLabel", "string"},     // method call
		{"Box.Fields.Title", catalogscan.SetField, "Title", "string"},         // field assignment
		{"Box.Fields.Size", catalogscan.SetMethod, "SetSize", "int"},          // guarded call
		{"Box.Fields.Width", catalogscan.SetField, "Width", "float64"},        // guarded assignment
		{"Box.Fields.WidthRefresh", catalogscan.SetField, "Width", "float64"}, // bound widget, then bookkeeping
		{"Box.Child:Cell.Fill", catalogscan.SetMethod, "SetFill", "string"},   // a child kind's Specs
		{"Gizmo.Style.Tone", catalogscan.SetMethod, "SetTone", "string"},      // list from a helper
	}
	for _, c := range cases {
		f, ok := byKey[c.key]
		if !ok {
			t.Errorf("%s: not reported", c.key)
			continue
		}
		if f.Set != c.kind || f.Target != c.target || f.Value != c.value || f.Reason != "" {
			t.Errorf("%s: got Set=%v Target=%q Value=%q Reason=%q, want Set=%v Target=%q Value=%q",
				c.key, f.Set, f.Target, f.Value, f.Reason, c.kind, c.target, c.value)
		}
		wantRecv := "*forms.Box"
		if strings.HasPrefix(c.key, "Gizmo.") {
			wantRecv = "*forms.Gizmo"
		}
		if f.Receiver != wantRecv {
			t.Errorf("%s: Receiver %q, want %q", c.key, f.Receiver, wantRecv)
		}
	}

	label := byKey["Box.Fields.Label"]
	if label.Label != "Caption" || label.Type != "FieldString" || label.Widget != "Box" || label.List != "Fields" {
		t.Errorf("Box.Fields.Label metadata: %+v", label)
	}
	if filepath.Base(label.Pos.Filename) != "box.go" || label.Pos.Line == 0 {
		t.Errorf("Box.Fields.Label Pos: %v", label.Pos)
	}
	if got := byKey["Box.Fields.Width"].Type; got != "FieldFloat" {
		t.Errorf("Box.Fields.Width Type %q, want FieldFloat", got)
	}
	if got := byKey["Box.Fields.Title"].Label; got != "" {
		t.Errorf("Box.Fields.Title Label %q, want empty", got)
	}
}

func TestLoadFixtureUnrecognizedReasons(t *testing.T) {
	_, byKey := loadFixture(t)
	cases := []struct{ key, reason string }{
		{"Box.Features.Secret", "unexported target setSecret"},
		{"Box.Features.Converted", "conversion or computation on v"},
		{"Box.Features.Twice", "several statements"},
		{"Box.Features.Built", "closure built by a helper function setter"},
		{"Box.Features.Pair", "unrecognized statement shape: method call does not take one argument"},
		{"Box.Style.Flag", "non-literal FieldSpec: built by helper boolSpec"},
	}
	for _, c := range cases {
		f, ok := byKey[c.key]
		if !ok {
			t.Errorf("%s: not reported", c.key)
			continue
		}
		if f.Set != catalogscan.SetUnrecognized || f.Reason != c.reason || f.Target != "" {
			t.Errorf("%s: got Set=%v Target=%q Reason=%q, want SetUnrecognized, %q", c.key, f.Set, f.Target, f.Reason, c.reason)
		}
	}

	// A helper-built FieldSpec with no literal string argument is named
	// after its position, and reported once.
	var byPos []catalogscan.Field
	for key, f := range byKey {
		if strings.HasPrefix(key, "Box.Style.box.go:") {
			byPos = append(byPos, f)
		}
	}
	if len(byPos) != 1 || byPos[0].Reason != "non-literal FieldSpec: built by helper boolSpec" {
		t.Errorf("position-named helper spec: got %+v", byPos)
	}
	styles := 0
	for key := range byKey {
		if strings.HasPrefix(key, "Box.Style.") {
			styles++
		}
	}
	if styles != 2 {
		t.Errorf("Box.Style: got %d fields, want 2", styles)
	}
}

func TestLoadRuleEditor(t *testing.T) {
	ws, err := catalogscan.Load("../..", "./inputs")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var re *catalogscan.Widget
	for i := range ws {
		if ws[i].Name == "RuleEditor" {
			re = &ws[i]
		}
	}
	if re == nil {
		t.Fatal("RuleEditor not found")
	}
	if re.Constructor != "NewRuleEditor" || re.Package != "github.com/ricochet2200/glimmer/inputs" {
		t.Errorf("RuleEditor: Constructor %q Package %q", re.Constructor, re.Package)
	}
	got := map[string]catalogscan.Field{}
	for _, f := range re.Fields {
		got[f.Name] = f
	}
	im := got["IndentMult"]
	if im.Set != catalogscan.SetField || im.Target != "IndentMult" || im.Value != "float64" ||
		im.Receiver != "*inputs.RuleEditor" || im.List != "Style" {
		t.Errorf("IndentMult: %+v", im)
	}
	d := got["Density"]
	if d.Set != catalogscan.SetUnrecognized || !strings.HasPrefix(d.Reason, "unexported target") {
		t.Errorf("Density: %+v", d)
	}
	p := got["PredicateText"]
	if p.Set != catalogscan.SetMethod || p.Target != "SetPredicateText" || p.Value != "string" {
		t.Errorf("PredicateText: %+v", p)
	}
}
