package editors

import (
	"context"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// testMetaSchema is an invented schema covering every field type.
func testMetaSchema() MetaSchema {
	return MetaSchema{Fields: []MetaField{
		{Key: "title", Label: "Title", Type: MetaFieldText, Required: true, Wide: true, Summary: true, Standard: MetaTitle},
		{Key: "summary", Label: "Summary", Type: MetaFieldText, Standard: MetaDescription},
		{Key: "owner", Label: "Owner", Type: MetaFieldPerson, Standard: MetaAuthors},
		{Key: "weight", Aliases: []string{"order"}, Label: "Position", Type: MetaFieldNumber},
		{Key: "hidden", Label: "Hidden", Type: MetaFieldSwitch},
		{Key: "reviewed", Label: "Reviewed", Type: MetaFieldDate},
		{Key: "labels", Label: "Labels", Type: MetaFieldTags, Standard: MetaTags},
		{Key: "status", Label: "Status", Type: MetaFieldChoice,
			Choices: []MetaChoice{{Value: "draft", Label: "Draft"}, {Value: "final", Label: "Final"}}},
		{Key: "collapsed", Label: "Collapsed", Type: MetaFieldSwitch, DefaultOn: true, AppliesTo: []string{"folder"}, Group: "tree"},
		{Key: "scratch", Label: "Scratch", Type: MetaFieldLongText, YAMLOnly: true, Export: MetaExportInternal},
		{Key: "audit", Label: "Audit log", Type: MetaFieldRecord, ReadOnly: true, Export: MetaExportInternal},
	}}
}

func validate(t *testing.T, src string, contexts ...string) ([]Diagnostic, *Editor) {
	t.Helper()
	e := metaEditor(src)
	t.Cleanup(e.Close)
	diags := MetaValidator(testMetaSchema(), contexts...)(context.Background(), e.Doc)
	return diags, e
}

func wantOne(t *testing.T, diags []Diagnostic, key string, sev Severity, contains string) Diagnostic {
	t.Helper()
	if len(diags) != 1 {
		t.Fatalf("want 1 diagnostic, got %d: %+v", len(diags), diags)
	}
	d := diags[0]
	if d.MetaKey != key || d.Severity != sev || !strings.Contains(d.Message, contains) {
		t.Fatalf("got %+v, want key %q severity %d containing %q", d, key, sev, contains)
	}
	return d
}

func TestMetaSchema_JSONRoundTrip(t *testing.T) {
	s := testMetaSchema()
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	back, err := ParseMetaSchema(data)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, back) {
		t.Fatalf("round trip changed the schema:\n%+v\n%+v", s, back)
	}
	again, _ := json.Marshal(back)
	if string(again) != string(data) {
		t.Fatal("encoding is not stable")
	}
	for _, want := range []string{`"key":"weight"`, `"aliases":["order"]`, `"type":"choice"`,
		`"applies_to":["folder"]`, `"group":"tree"`, `"export":"internal"`, `"standard":"title"`} {
		if !strings.Contains(string(data), want) {
			t.Errorf("JSON lacks %s", want)
		}
	}
}

func TestMetaSchema_CheckCatchesMistakes(t *testing.T) {
	bad := map[string]string{
		"unknown type": `{"fields":[{"key":"a","label":"A","type":"blob"}]}`,
		"no key":       `{"fields":[{"label":"A","type":"text"}]}`,
		"no choices":   `{"fields":[{"key":"a","type":"choice"}]}`,
		"alias clash":  `{"fields":[{"key":"a","type":"text"},{"key":"b","aliases":["a"],"type":"text"}]}`,
		"bad slot":     `{"fields":[{"key":"a","type":"text","standard":"mood"}]}`,
	}
	for name, js := range bad {
		if _, err := ParseMetaSchema([]byte(js)); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestMetaValidator_RequiredMissing(t *testing.T) {
	d, _ := validate(t, "---\nweight: 2\n---\n\nBody.")
	wantOne(t, d, "title", SeverityError, "Title is required")
	d, _ = validate(t, "No front matter at all.")
	wantOne(t, d, "title", SeverityError, "required")
	d, _ = validate(t, "---\ntitle:\n---\n")
	wantOne(t, d, "title", SeverityError, "required")
	d, _ = validate(t, "---\ntitle: Fine\n---\n")
	if len(d) != 0 {
		t.Fatalf("valid page flagged: %+v", d)
	}
}

func TestMetaValidator_InvalidYAMLIsOneWholeFileError(t *testing.T) {
	d, e := validate(t, "---\ntitle: [unclosed\n---\n\nBody.")
	if len(d) != 1 || !d[0].WholeFile || d[0].Severity != SeverityError || d[0].MetaKey != "" {
		t.Fatalf("got %+v", d)
	}
	if !strings.Contains(d[0].Message, MetaOf(e.Doc).Err()) || strings.Contains(strings.ToLower(d[0].Message), "required") {
		t.Fatalf("message %q should carry the parser message and no 'required'", d[0].Message)
	}
}

func TestMetaValidator_WrongTypes(t *testing.T) {
	cases := []struct{ src, key, contains string }{
		{"---\ntitle: T\nweight: heavy\n---\n", "weight", "number"},
		{"---\ntitle: T\nhidden: maybe\n---\n", "hidden", "true or false"},
		{"---\ntitle: T\nreviewed: yesterday\n---\n", "reviewed", "date"},
		{"---\ntitle: T\nlabels:\n  a: b\n---\n", "labels", "list"},
		{"---\ntitle: T\nowner: [a, b]\n---\n", "owner", "text"},
	}
	for _, c := range cases {
		d, _ := validate(t, c.src)
		wantOne(t, d, c.key, SeverityError, c.contains)
	}
	d, _ := validate(t, "---\ntitle: T\nweight: 3\nhidden: true\nreviewed: 2026-03-01\nlabels: a, b\nowner: Sam\n---\n")
	if len(d) != 0 {
		t.Fatalf("good types flagged: %+v", d)
	}
}

func TestMetaValidator_ChoiceOutsideOptions(t *testing.T) {
	d, _ := validate(t, "---\ntitle: T\nstatus: archived\n---\n")
	wantOne(t, d, "status", SeverityError, `"archived" isn't one of the choices (draft, final)`)
	d, _ = validate(t, "---\ntitle: T\nstatus: final\n---\n")
	if len(d) != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestMetaValidator_AliasesResolve(t *testing.T) {
	d, _ := validate(t, "---\ntitle: T\norder: 4\n---\n")
	if len(d) != 0 {
		t.Fatalf("alias flagged: %+v", d)
	}
	d, _ = validate(t, "---\ntitle: T\norder: soon\n---\n")
	wantOne(t, d, "weight", SeverityError, "number")
}

func TestMetaValidator_UnknownKeysNeverFlagged(t *testing.T) {
	src := "---\ntitle: T\nmystery: [1, 2]\nanything_goes:\n  deep: true\nfoo_bar: 3\n---\n"
	d, _ := validate(t, src)
	if len(d) != 0 {
		t.Fatalf("unknown keys flagged: %+v", d)
	}
	// An unknown key that differs from nothing by case is also fine.
	d, _ = validate(t, "---\ntitle: T\nStatusReport: x\n---\n")
	if len(d) != 0 {
		t.Fatalf("%+v", d)
	}
}

func TestMetaValidator_FolderOnlyField(t *testing.T) {
	src := "---\ntitle: T\ncollapsed: nope\n---\n"
	d, _ := validate(t, src)
	if len(d) != 0 {
		t.Fatalf("folder-only field checked on an ordinary page: %+v", d)
	}
	d, _ = validate(t, src, "folder")
	wantOne(t, d, "collapsed", SeverityError, "true or false")
	// A required folder-only field is not required elsewhere.
	s := testMetaSchema()
	s.Fields = append(s.Fields, MetaField{Key: "section", Label: "Section", Type: MetaFieldText, Required: true, AppliesTo: []string{"folder"}})
	e := metaEditor("---\ntitle: T\n---\n")
	defer e.Close()
	if d := MetaValidator(s)(context.Background(), e.Doc); len(d) != 0 {
		t.Fatalf("%+v", d)
	}
	if d := MetaValidator(s, "folder")(context.Background(), e.Doc); len(d) != 1 || d[0].MetaKey != "section" {
		t.Fatalf("%+v", d)
	}
}

func TestMetaValidator_CaseTypoQuickFixThroughOpLog(t *testing.T) {
	src := "---\ntitle: T\n# keep me\nOrder: 3\nstatus: draft\n---\n\nBody."
	d, e := validate(t, src)
	dd := wantOne(t, d, "weight", SeverityWarning, `"Order" should be written "order"`)
	if len(dd.Fixes) != 1 {
		t.Fatalf("want one fix, got %d", len(dd.Fixes))
	}
	dd.Fixes[0].Apply(e)
	want := strings.Replace(src, "Order: 3", "order: 3", 1)
	wantSource(t, e, want)
	if !e.Undo() {
		t.Fatal("fix did not land in the OpLog")
	}
	wantSource(t, e, src)
	if !e.Redo() {
		t.Fatal("redo")
	}
	wantSource(t, e, want)
	if d := MetaValidator(testMetaSchema())(context.Background(), e.Doc); len(d) != 0 {
		t.Fatalf("still flagged after the fix: %+v", d)
	}
}

func TestMetaValidator_CaseTypoOfKeyAndNoFixOnClash(t *testing.T) {
	d, e := validate(t, "---\nTitle: T\n---\n")
	// The typo still counts as the title, so "required" does not pile on.
	wantOne(t, d, "title", SeverityWarning, `"Title" should be written "title"`)
	d[0].Fixes[0].Apply(e)
	wantSource(t, e, "---\ntitle: T\n---\n")

	d, _ = validate(t, "---\ntitle: T\nOrder: 3\norder: 4\n---\n")
	if len(d) != 1 || len(d[0].Fixes) != 0 {
		t.Fatalf("clashing rename should warn without a fix: %+v", d)
	}
}

func TestMetaValidator_DiagnosticsNeverPaintedOrJumped(t *testing.T) {
	marker := setWarningMarker(t)
	src := "---\ntitle: T\nOrder: 3\n---\n\nplain body text"
	e := metaEditor(src)
	defer e.Close()
	e.AddValidator(MetaValidator(testMetaSchema()))
	e.ValidateNow()
	if len(e.Diagnostics) != 1 || e.Diagnostics[0].InBody() {
		t.Fatalf("want one meta diagnostic, got %+v", e.Diagnostics)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 120})
	e.Repaint()
	surf := canvas.NewCPUSurface(400, 120)
	e.Draw(surf)
	if n, _, _, _ := countMarkerPixels(surf.Image(), 400, 120, marker); n != 0 {
		t.Fatalf("a metadata diagnostic painted %d pixels in the body", n)
	}
	if got := e.diagnosticSeverityByLine(); len(got) != 0 {
		t.Fatalf("gutter marks: %v", got)
	}
	before := e.Selection
	e.JumpToDiagnostic(1)
	e.JumpToDiagnostic(-1)
	if e.Selection != before {
		t.Fatal("JumpToDiagnostic moved to a metadata diagnostic")
	}
	if got := e.DiagnosticsAt(e.Selection.Focus); len(got) != 0 {
		t.Fatalf("caret lookup found %+v", got)
	}
	// A whole-file diagnostic is held but equally silent.
	e.Diagnostics = []Diagnostic{{Severity: SeverityWarning, WholeFile: true, Message: "x"}}
	e.Repaint()
	surf = canvas.NewCPUSurface(400, 120)
	e.Draw(surf)
	if n, _, _, _ := countMarkerPixels(surf.Image(), 400, 120, marker); n != 0 {
		t.Fatal("whole-file diagnostic painted")
	}
	// Control: a body diagnostic of the same severity does paint.
	leaf := LeavesInOrder(e.Doc)[0]
	e.Diagnostics = []Diagnostic{{Severity: SeverityWarning, Range: Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf.NodeID(), Offset: 5}}}}
	e.Repaint()
	surf = canvas.NewCPUSurface(400, 120)
	e.Draw(surf)
	if n, _, _, _ := countMarkerPixels(surf.Image(), 400, 120, marker); n == 0 {
		t.Fatal("control body diagnostic did not paint; the test proves nothing")
	}
}

func TestStandardValue(t *testing.T) {
	s := testMetaSchema()
	m, _ := ParseFrontMatter("---\nowner: \"Ana; Bo\"\nlabels: x, y\ntitle: T\nauthors: Ignored\n---\n")
	v, ok := StandardValue(m, s, MetaAuthors)
	if !ok || v.Kind != MetaList || len(v.Items) != 2 || v.Items[0].Str != "Ana" || v.Items[1].Str != "Bo" {
		t.Fatalf("owner should win and split: %+v", v)
	}
	v, ok = StandardValue(m, s, MetaTags)
	if !ok || len(v.Items) != 2 {
		t.Fatalf("%+v", v)
	}
	// Without a claimant the slot's own key is read.
	m2, _ := ParseFrontMatter("---\nauthors: [Cy]\nversion: \"1.10\"\n---\n")
	if v, ok := StandardValue(m2, s, MetaAuthors); !ok || v.Items[0].Str != "Cy" {
		t.Fatalf("%+v", v)
	}
	if v, ok := StandardValue(m2, s, MetaVersion); !ok || v.Str != "1.10" {
		t.Fatalf("%+v", v)
	}
	if _, ok := StandardValue(m2, s, MetaLanguage); ok {
		t.Fatal("absent slot reported")
	}
	if _, ok := StandardValue(nil, s, MetaTitle); ok {
		t.Fatal("nil meta")
	}
}

func TestMetaExport_Matrix(t *testing.T) {
	s := testMetaSchema()
	m, _ := ParseFrontMatter("---\ntitle: T\nsummary: S\nowner: Ana\nlabels: [a]\nversion: \"2\"\nweight: 3\nscratch: x\naudit:\n  a: 1\nunknown_key: u\nauthors: Dup\n---\n")
	docx := MetaExport(m, s, MetaExportDocx)
	for _, slot := range []MetaStandard{MetaTitle, MetaDescription, MetaAuthors, MetaTags, MetaVersion} {
		if _, ok := docx.Standard[slot]; !ok {
			t.Errorf("docx lacks %s", slot)
		}
	}
	if docx.Standard[MetaAuthors].Items[0].Str != "Ana" {
		t.Errorf("owner should supply authors: %+v", docx.Standard[MetaAuthors])
	}
	var custom []string
	for _, p := range docx.Custom {
		custom = append(custom, p.Key)
	}
	if want := []string{"weight", "unknown_key", "authors"}; !reflect.DeepEqual(custom, want) {
		t.Errorf("docx custom = %v, want %v (internal keys out, unknown keys in)", custom, want)
	}
	pdf := MetaExport(m, s, MetaExportPDF)
	if len(pdf.Custom) != 0 {
		t.Errorf("pdf custom: %+v", pdf.Custom)
	}
	var slots []string
	for k := range pdf.Standard {
		slots = append(slots, string(k))
	}
	if len(slots) != 4 {
		t.Errorf("pdf standard = %v, want title authors description tags", slots)
	}
	if _, ok := pdf.Standard[MetaVersion]; ok {
		t.Error("pdf carries version")
	}
	if e := MetaExport(nil, s, MetaExportDocx); len(e.Standard) != 0 || len(e.Custom) != 0 {
		t.Error("nil meta exports")
	}
	bad, _ := ParseFrontMatter("---\ntitle: [x\n---\n")
	if e := MetaExport(bad, s, MetaExportDocx); len(e.Standard) != 0 || len(e.Custom) != 0 {
		t.Error("invalid meta exports")
	}
}

func TestMetaExport_InternalSlotClaimantNeverLeaves(t *testing.T) {
	s := MetaSchema{Fields: []MetaField{{Key: "who", Type: MetaFieldPerson, Standard: MetaAuthors, Export: MetaExportInternal}}}
	m, _ := ParseFrontMatter("---\nwho: Ana\n---\n")
	for _, tg := range []MetaExportTarget{MetaExportDocx, MetaExportPDF} {
		if e := MetaExport(m, s, tg); len(e.Standard) != 0 || len(e.Custom) != 0 {
			t.Errorf("target %d leaked an internal key: %+v", tg, e)
		}
	}
}

func TestMetaValidator_BareScalarInTextFieldWarnsAndQuotesVerbatim(t *testing.T) {
	for _, lex := range []string{"1.10", "1.2", "true", "2026-01-02"} {
		src := "---\ntitle: T\nsummary: " + lex + " # note\n---\n\nBody."
		d, e := validate(t, src)
		dd := wantOne(t, d, "summary", SeverityWarning, lex)
		if len(dd.Fixes) != 1 {
			t.Fatalf("%s: want a fix", lex)
		}
		dd.Fixes[0].Apply(e)
		wantSource(t, e, strings.Replace(src, "summary: "+lex, `summary: "`+lex+`"`, 1))
		if d := MetaValidator(testMetaSchema())(context.Background(), e.Doc); len(d) != 0 {
			t.Fatalf("%s: still flagged: %+v", lex, d)
		}
	}
	d, _ := validate(t, "---\ntitle: T\nsummary: 1.10\n---\n")
	if !strings.Contains(d[0].Message, "reads as 1.1") {
		t.Fatalf("message should say why: %q", d[0].Message)
	}
}

func TestMetaLexemeReachesStandardValueAndExport(t *testing.T) {
	s := MetaSchema{Fields: []MetaField{
		{Key: "ver", Type: MetaFieldText, Standard: MetaVersion},
		{Key: "build", Type: MetaFieldText},
		{Key: "count", Type: MetaFieldNumber},
	}}
	m, _ := ParseFrontMatter("---\nver: 1.10\nbuild: 2.50\ncount: 2.50\n---\n")
	if v, ok := StandardValue(m, s, MetaVersion); !ok || v.Kind != MetaString || v.Str != "1.10" {
		t.Fatalf("StandardValue = %+v", v)
	}
	x := MetaExport(m, s, MetaExportDocx)
	if x.Standard[MetaVersion].Str != "1.10" {
		t.Fatalf("standard %+v", x.Standard[MetaVersion])
	}
	for _, p := range x.Custom {
		switch p.Key {
		case "build":
			if p.Value.Kind != MetaString || p.Value.Str != "2.50" {
				t.Fatalf("build %+v", p.Value)
			}
		case "count":
			if p.Value.Kind != MetaNumber {
				t.Fatalf("number field must stay a number: %+v", p.Value)
			}
		}
	}
}
