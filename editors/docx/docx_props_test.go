package docx

import (
	"archive/zip"
	"bytes"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/editors"
)

// propsDoc parses src (front matter on) and returns the flavor and tree.
func propsDoc(t *testing.T, schema *editors.MetaSchema, src string) (*DocxFlavor, editors.Node) {
	t.Helper()
	fl := &DocxFlavor{MetaSchema: schema}
	fl.FrontMatter = true
	return fl, fl.Parse(src)
}

// propsRoundTrip saves src as docx and reads the result back.
func propsRoundTrip(t *testing.T, schema *editors.MetaSchema, src string) (map[string]string, *editors.Meta) {
	t.Helper()
	fl, doc := propsDoc(t, schema, src)
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatalf("SaveDocx: %v", err)
	}
	parts := docxParts(t, data)
	for name, p := range parts {
		if strings.HasSuffix(name, ".xml") || strings.HasSuffix(name, ".rels") {
			assertWellFormedXML(t, name, p)
		}
	}
	back := &DocxFlavor{MetaSchema: schema}
	_, doc2, err := openWith(back, data)
	if err != nil {
		t.Fatalf("OpenDocx: %v", err)
	}
	return parts, editors.MetaOf(doc2)
}

func openWith(f *DocxFlavor, data []byte) (*DocxFlavor, editors.Node, error) {
	doc, err := f.parseDocx(data)
	return f, doc, err
}

func mustGet(t *testing.T, m *editors.Meta, key string) editors.MetaValue {
	t.Helper()
	v, ok := m.Get(key)
	if !ok {
		t.Fatalf("key %q missing; have %v", key, m.Keys())
	}
	return v
}

func TestDocxProps_CoreAndCustomXML(t *testing.T) {
	src := "---\ntitle: Pump manual\ndescription: How to run the pump\nauthors: [Ada Lovelace, Grace Hopper]\n" +
		"tags: [pumps, safety]\nversion: 1.10\nlanguage: en-US\ncreated: 2026-03-01\nmodified: 2026-03-02T10:30:00Z\n" +
		"site: Plant 4\ncount: 7\nratio: 0.25\nreviewed: true\nnext: 2026-06-30\n---\n\nBody text.\n"
	parts, _ := propsRoundTrip(t, nil, src)
	core := parts["docProps/core.xml"]
	for _, want := range []string{
		"<dc:title>Pump manual</dc:title>",
		"<dc:subject>How to run the pump</dc:subject>",
		"<dc:description>How to run the pump</dc:description>",
		"<dc:creator>Ada Lovelace; Grace Hopper</dc:creator>",
		"<cp:keywords>pumps, safety</cp:keywords>",
		"<cp:version>1.10</cp:version>",
		"<dc:language>en-US</dc:language>",
		`<dcterms:created xsi:type="dcterms:W3CDTF">2026-03-01T00:00:00Z</dcterms:created>`,
		`<dcterms:modified xsi:type="dcterms:W3CDTF">2026-03-02T10:30:00Z</dcterms:modified>`,
	} {
		if !strings.Contains(core, want) {
			t.Errorf("core.xml lacks %s\n%s", want, core)
		}
	}
	custom := parts["docProps/custom.xml"]
	for _, want := range []string{
		`name="site"><vt:lpwstr>Plant 4</vt:lpwstr>`,
		`name="count"><vt:i4>7</vt:i4>`,
		`name="ratio"><vt:r8>0.25</vt:r8>`,
		`name="reviewed"><vt:bool>true</vt:bool>`,
		`name="next"><vt:filetime>2026-06-30T00:00:00Z</vt:filetime>`,
		`fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2"`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom.xml lacks %s\n%s", want, custom)
		}
	}
	if strings.Contains(custom, docxJSONKey) {
		t.Errorf("no JSON keys, yet %s is written", docxJSONKey)
	}
	if strings.Contains(custom, "title") {
		t.Errorf("a standard key leaked into custom.xml: %s", custom)
	}
}

func TestDocxProps_RelsAndContentTypes(t *testing.T) {
	parts, _ := propsRoundTrip(t, nil, "---\ntitle: T\nsite: X\n---\n\nBody.\n")
	rels := parts["_rels/.rels"]
	for _, want := range []string{
		`Type="` + docxRelCore + `" Target="docProps/core.xml"`,
		`Type="` + docxRelCustom + `" Target="docProps/custom.xml"`,
	} {
		if !strings.Contains(rels, want) {
			t.Errorf(".rels lacks %s\n%s", want, rels)
		}
	}
	ct := parts["[Content_Types].xml"]
	for _, want := range []string{
		`PartName="/docProps/core.xml" ContentType="` + docxTypeCore + `"`,
		`PartName="/docProps/custom.xml" ContentType="` + docxTypeCustom + `"`,
	} {
		if !strings.Contains(ct, want) {
			t.Errorf("[Content_Types].xml lacks %s\n%s", want, ct)
		}
	}
	// Only title: no custom part, no custom relationship.
	parts, _ = propsRoundTrip(t, nil, "---\ntitle: T\n---\n\nBody.\n")
	if _, ok := parts["docProps/custom.xml"]; ok {
		t.Error("custom.xml written with no custom property")
	}
	if strings.Contains(parts["_rels/.rels"], "custom-properties") || strings.Contains(parts["[Content_Types].xml"], "custom") {
		t.Error("custom part registered without being written")
	}
}

func TestDocxProps_RoundTripTypes(t *testing.T) {
	src := "---\ntitle: Pump manual\nversion: 1.10\nsite: Plant 4\ncount: 7\nbig: 5000000000\nratio: 0.25\n" +
		"reviewed: true\nnext: 2026-06-30\nlooks_json: \"[1, 2]\"\nnotes:\n  - first\n  - second: 2\n  - 3\n" +
		"limits:\n  low: 1\n  tags: [a, b]\n  on: false\nempty:\ntext: \"a & b <c> \\\"q\\\" \\u00e9 \\u65e5\"\n---\n\nBody.\n"
	parts, m := propsRoundTrip(t, nil, src)
	if !strings.Contains(parts["docProps/custom.xml"], docxJSONKey) {
		t.Error("lists and maps need the JSON marker")
	}
	if m == nil {
		t.Fatal("no Meta read back")
	}
	checkStr := func(key, want string) {
		t.Helper()
		if v := mustGet(t, m, key); v.Kind != editors.MetaString || v.Str != want {
			t.Errorf("%s = %+v, want string %q", key, v, want)
		}
	}
	checkStr("title", "Pump manual")
	checkStr("version", "1.10")
	checkStr("site", "Plant 4")
	checkStr("looks_json", "[1, 2]")
	checkStr("text", "a & b <c> \"q\" \u00e9 \u65e5")
	if v := mustGet(t, m, "count"); v.Kind != editors.MetaNumber || v.Num != 7 {
		t.Errorf("count = %+v", v)
	}
	if v := mustGet(t, m, "big"); v.Kind != editors.MetaNumber || v.Num != 5e9 {
		t.Errorf("big = %+v", v)
	}
	if v := mustGet(t, m, "ratio"); v.Kind != editors.MetaNumber || v.Num != 0.25 {
		t.Errorf("ratio = %+v", v)
	}
	if v := mustGet(t, m, "reviewed"); v.Kind != editors.MetaBool || !v.Bool {
		t.Errorf("reviewed = %+v", v)
	}
	if v := mustGet(t, m, "next"); v.Kind != editors.MetaDate || v.Str != "2026-06-30" {
		t.Errorf("next = %+v", v)
	}
	if v := mustGet(t, m, "empty"); v.Kind != editors.MetaNull {
		t.Errorf("empty = %+v", v)
	}
	notes := mustGet(t, m, "notes")
	if notes.Kind != editors.MetaList || len(notes.Items) != 3 || notes.Items[0].Str != "first" ||
		notes.Items[1].Kind != editors.MetaMap || notes.Items[1].Pairs[0].Key != "second" || notes.Items[2].Num != 3 {
		t.Errorf("notes = %+v", notes)
	}
	limits := mustGet(t, m, "limits")
	if limits.Kind != editors.MetaMap || len(limits.Pairs) != 3 || limits.Pairs[0].Key != "low" ||
		limits.Pairs[1].Value.Kind != editors.MetaList || limits.Pairs[2].Value.Kind != editors.MetaBool {
		t.Errorf("limits = %+v", limits)
	}
}

// TestDocxProps_MarkdownRoundTrip goes markdown to docx to markdown and
// compares the metadata value by value.
func TestDocxProps_MarkdownRoundTrip(t *testing.T) {
	src := "---\ntitle: Pump manual\ndescription: Run it\nauthors: [Ada, Grace]\ntags: [a, b]\nversion: \"1.10\"\n" +
		"created: 2026-03-01\nsite: Plant 4\ncount: 7\nflags: [x, y]\nlimits:\n  low: 1\n---\n\nBody text.\n"
	fl, doc := propsDoc(t, nil, src)
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatal(err)
	}
	fl2 := &DocxFlavor{}
	fl2.FrontMatter = true
	_, doc2, err := openWith(fl2, data)
	if err != nil {
		t.Fatal(err)
	}
	out := fl2.Serialize(doc2)
	again := fl2.MarkdownFlavor.Parse(out)
	m1, m2 := editors.MetaOf(doc), editors.MetaOf(again)
	if m2 == nil {
		t.Fatalf("no front matter in %q", out)
	}
	for _, k := range m1.Keys() {
		v1, _ := m1.Get(k)
		v2, ok := m2.Get(k)
		if !ok {
			t.Errorf("key %q lost in %q", k, out)
			continue
		}
		if !sameMeta(v1, v2) {
			t.Errorf("key %q: %+v became %+v", k, v1, v2)
		}
	}
	if len(m2.Keys()) != len(m1.Keys()) {
		t.Errorf("keys %v became %v", m1.Keys(), m2.Keys())
	}
	if !strings.Contains(out, "Body text.") {
		t.Errorf("body lost: %q", out)
	}
}

func sameMeta(a, b editors.MetaValue) bool {
	if a.Kind != b.Kind || a.Str != b.Str || a.Num != b.Num || a.Bool != b.Bool ||
		len(a.Items) != len(b.Items) || len(a.Pairs) != len(b.Pairs) {
		return false
	}
	for i := range a.Items {
		if !sameMeta(a.Items[i], b.Items[i]) {
			return false
		}
	}
	for i := range a.Pairs {
		if a.Pairs[i].Key != b.Pairs[i].Key || !sameMeta(a.Pairs[i].Value, b.Pairs[i].Value) {
			return false
		}
	}
	return true
}

func TestDocxProps_SchemaOwnerAndInternal(t *testing.T) {
	schema, err := editors.ParseMetaSchema([]byte(`{"fields":[
		{"key":"owner","label":"Owner","type":"person","standard":"authors"},
		{"key":"jira_notes","label":"Notes","type":"text","export":"internal"},
		{"key":"signed","label":"Signed","type":"record","export":"internal"},
		{"key":"revision","label":"Revision","type":"text"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	src := "---\ntitle: T\nowner: Ada Lovelace\njira_notes: secret ticket\nsigned:\n  - who: Ada\nrevision: 2.10\nextra: kept\n---\n\nBody.\n"
	parts, m := propsRoundTrip(t, &schema, src)
	if !strings.Contains(parts["docProps/core.xml"], "<dc:creator>Ada Lovelace</dc:creator>") {
		t.Errorf("owner not in creator: %s", parts["docProps/core.xml"])
	}
	all := parts["docProps/core.xml"] + parts["docProps/custom.xml"]
	for _, bad := range []string{"jira_notes", "secret ticket", "signed", "who"} {
		if strings.Contains(all, bad) {
			t.Errorf("internal field leaked (%q): %s", bad, all)
		}
	}
	if strings.Contains(parts["docProps/custom.xml"], `name="owner"`) {
		t.Error("owner exported twice")
	}
	if v := mustGet(t, m, "owner"); v.Kind != editors.MetaString || v.Str != "Ada Lovelace" {
		t.Errorf("owner read back as %+v", v)
	}
	if v := mustGet(t, m, "revision"); v.Kind != editors.MetaString || v.Str != "2.10" {
		t.Errorf("text-typed revision = %+v, want the lexeme 2.10", v)
	}
	if _, ok := m.Get("jira_notes"); ok {
		t.Error("internal key came back")
	}
}

func TestDocxProps_CaseCollisionKeepsFirst(t *testing.T) {
	parts, _ := propsRoundTrip(t, nil, "---\ntitle: T\nSite: first\nsite: second\n---\n\nBody.\n")
	custom := parts["docProps/custom.xml"]
	if !strings.Contains(custom, "first") || strings.Contains(custom, "second") {
		t.Errorf("want only the first of two case-variant keys: %s", custom)
	}
}

func TestDocxProps_NoMetaIsUnchanged(t *testing.T) {
	fl := &DocxFlavor{}
	doc := fl.Parse("Plain body.\n")
	data, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatal(err)
	}
	parts := docxParts(t, data)
	for name := range parts {
		if strings.HasPrefix(name, "docProps/") {
			t.Errorf("unexpected part %s", name)
		}
	}
	if strings.Contains(parts["_rels/.rels"], "Id=\"rId2\"") || strings.Contains(parts["[Content_Types].xml"], "docProps") {
		t.Error("package parts mention docProps with no Meta")
	}
	// The same document with front matter switched on but absent is identical.
	fm := &DocxFlavor{}
	fm.FrontMatter = true
	data2, err := fm.SaveDocx(fm.Parse("Plain body.\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, data2) {
		t.Error("an empty-Meta save differs from a plain save")
	}
	// An empty and a fully internal Meta write nothing either.
	schema := editors.MetaSchema{Fields: []editors.MetaField{{Key: "secret", Type: editors.MetaFieldText, Export: editors.MetaExportInternal}}}
	doc3 := fm.Parse("Plain body.\n")
	m := editors.NewMeta()
	m.Set("secret", editors.MetaValue{Kind: editors.MetaString, Str: "x"})
	doc3.(*editors.DocNode).SetMeta(m)
	fm.MetaSchema = &schema
	data3, err := fm.SaveDocx(doc3)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, data3) {
		t.Error("an all-internal Meta changed the archive")
	}
}

// wordShapedDocx builds a docx the way Word lays out its properties: a
// core.xml with fields glimmer does not model, a custom.xml with Word's own
// types, and an app.xml.
func wordShapedDocx(t *testing.T) []byte {
	t.Helper()
	files := [][2]string{
		{"[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/><Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/><Override PartName="/docProps/app.xml" ContentType="application/vnd.openxmlformats-officedocument.extended-properties+xml"/><Override PartName="/docProps/custom.xml" ContentType="application/vnd.openxmlformats-officedocument.custom-properties+xml"/></Types>`},
		{"_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/><Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/><Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="docProps/app.xml"/><Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/custom-properties" Target="docProps/custom.xml"/></Relationships>`},
		{"word/document.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>Hello</w:t></w:r></w:p></w:body></w:document>`},
		{"docProps/core.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:dcterms="http://purl.org/dc/terms/" xmlns:dcmitype="http://purl.org/dc/dcmitype/" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"><dc:title>Quarterly summary</dc:title><dc:subject>Subject line</dc:subject><dc:creator>Sam Example; Pat Sample</dc:creator><cp:keywords>alpha, beta; gamma</cp:keywords><dc:description>The comments text</dc:description><cp:lastModifiedBy>Pat Sample</cp:lastModifiedBy><cp:revision>4</cp:revision><dcterms:created xsi:type="dcterms:W3CDTF">2026-01-15T09:30:00Z</dcterms:created><dcterms:modified xsi:type="dcterms:W3CDTF">2026-02-01T00:00:00Z</dcterms:modified></cp:coreProperties>`},
		{"docProps/app.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>Example Word</Application></Properties>`},
		{"docProps/custom.xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/custom-properties" xmlns:vt="http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes"><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2" name="Department"><vt:lpwstr>Facilities</vt:lpwstr></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="3" name="Pages"><vt:i4>12</vt:i4></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="4" name="Approved"><vt:bool>false</vt:bool></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="5" name="Due"><vt:filetime>2026-05-01T00:00:00Z</vt:filetime></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="6" name="Score"><vt:r8>2.5</vt:r8></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="7" name="Multi"><vt:vector size="1" baseType="variant"><vt:variant><vt:lpwstr>skipped</vt:lpwstr></vt:variant></vt:vector></property><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="8" name="Plain"><vt:lpwstr>[not, json]</vt:lpwstr></property></Properties>`},
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := zw.Create(f[0])
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(f[1]))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestDocxProps_ReadsWordShapedFile(t *testing.T) {
	data := wordShapedDocx(t)
	fl, doc, err := OpenDocx(data)
	if err != nil {
		t.Fatal(err)
	}
	m := editors.MetaOf(doc)
	if m == nil {
		t.Fatal("no Meta read from docProps")
	}
	if v := mustGet(t, m, "title"); v.Str != "Quarterly summary" {
		t.Errorf("title = %+v", v)
	}
	if v := mustGet(t, m, "description"); v.Str != "The comments text" {
		t.Errorf("description = %+v, want dc:description over dc:subject", v)
	}
	if v := mustGet(t, m, "authors"); v.Kind != editors.MetaList || len(v.Items) != 2 || v.Items[1].Str != "Pat Sample" {
		t.Errorf("authors = %+v", v)
	}
	if v := mustGet(t, m, "tags"); v.Kind != editors.MetaList || len(v.Items) != 3 || v.Items[2].Str != "gamma" {
		t.Errorf("tags = %+v", v)
	}
	if v := mustGet(t, m, "created"); v.Kind != editors.MetaDate || v.Str != "2026-01-15T09:30:00Z" {
		t.Errorf("created = %+v", v)
	}
	if v := mustGet(t, m, "modified"); v.Kind != editors.MetaDate || v.Str != "2026-02-01" {
		t.Errorf("modified = %+v", v)
	}
	if v := mustGet(t, m, "Department"); v.Str != "Facilities" {
		t.Errorf("Department = %+v", v)
	}
	if v := mustGet(t, m, "Pages"); v.Kind != editors.MetaNumber || v.Num != 12 {
		t.Errorf("Pages = %+v", v)
	}
	if v := mustGet(t, m, "Approved"); v.Kind != editors.MetaBool || v.Bool {
		t.Errorf("Approved = %+v", v)
	}
	if v := mustGet(t, m, "Due"); v.Kind != editors.MetaDate || v.Str != "2026-05-01" {
		t.Errorf("Due = %+v", v)
	}
	if v := mustGet(t, m, "Score"); v.Num != 2.5 {
		t.Errorf("Score = %+v", v)
	}
	if v := mustGet(t, m, "Plain"); v.Kind != editors.MetaString || v.Str != "[not, json]" {
		t.Errorf("Plain = %+v", v)
	}
	if _, ok := m.Get("Multi"); ok {
		t.Error("an unsupported vector type should be skipped")
	}

	// app.xml is carried and now referenced.
	out, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatal(err)
	}
	parts := docxParts(t, out)
	if !strings.Contains(parts["docProps/app.xml"], "Example Word") {
		t.Error("app.xml not carried")
	}
	if !strings.Contains(parts["_rels/.rels"], docxRelApp) || !strings.Contains(parts["[Content_Types].xml"], docxTypeApp) {
		t.Error("carried app.xml not referenced")
	}
	if !strings.Contains(parts["docProps/core.xml"], "<dc:title>Quarterly summary</dc:title>") {
		t.Errorf("core.xml not rewritten: %s", parts["docProps/core.xml"])
	}
	if !strings.Contains(parts["docProps/custom.xml"], `name="Department"`) {
		t.Errorf("custom.xml not rewritten: %s", parts["docProps/custom.xml"])
	}
	if !strings.Contains(parts["docProps/custom.xml"], "skipped") {
		t.Error("the vector property was dropped")
	}
	// A second read of our own output agrees with the first.
	_, doc2, err := OpenDocx(out)
	if err != nil {
		t.Fatal(err)
	}
	m2 := editors.MetaOf(doc2)
	for _, k := range m.Keys() {
		v1, _ := m.Get(k)
		v2, ok := m2.Get(k)
		if !ok || !sameMeta(v1, v2) {
			t.Errorf("key %q changed on a second pass: %+v vs %+v", k, v1, v2)
		}
	}
}

func TestDocxProps_ReadEmptyAndMalformed(t *testing.T) {
	if m := readDocxProps(nil, nil, editors.MetaSchema{}); m != nil {
		t.Error("no parts should read as no Meta")
	}
	m := readDocxProps([]byte(`<cp:coreProperties xmlns:cp="x" xmlns:dc="y"><dc:title>  </dc:title>`), []byte(`<Properties><property name="a"><vt:i4>zz`), editors.MetaSchema{})
	if m != nil {
		t.Errorf("blank or unparsable properties should read as no Meta, got %q", m.Text())
	}
}

func TestDocxProps_JSONKeyEscaping(t *testing.T) {
	m := editors.NewMeta()
	m.Set("a,b%", editors.MetaValue{Kind: editors.MetaList, Items: []editors.MetaValue{{Kind: editors.MetaString, Str: "x"}}})
	m.Set("title", editors.MetaValue{Kind: editors.MetaString, Str: "T"})
	p := docxPropsFor(m, editors.MetaSchema{}, nil, nil)
	got := readDocxProps([]byte(p.core), []byte(p.custom), editors.MetaSchema{})
	if v := mustGet(t, got, "a,b%"); v.Kind != editors.MetaList || v.Items[0].Str != "x" {
		t.Errorf("a,b%% = %+v", v)
	}
}

// TestDocxProps_UnmodeledPropertiesSurviveByteForByte opens a Word-shaped file
// with core and custom properties glimmer does not model, edits the title, and
// checks the extras come through unchanged.
func TestDocxProps_UnmodeledPropertiesSurviveByteForByte(t *testing.T) {
	fl, doc, err := OpenDocx(wordShapedDocx(t))
	if err != nil {
		t.Fatal(err)
	}
	m := editors.MetaOf(doc)
	m.Set("title", editors.MetaValue{Kind: editors.MetaString, Str: "Renamed & <new>"})
	m.Set("Department", editors.MetaValue{Kind: editors.MetaString, Str: "Safety"})
	m.Remove("Pages")
	out, err := fl.SaveDocx(doc)
	if err != nil {
		t.Fatal(err)
	}
	parts := docxParts(t, out)
	core, custom := parts["docProps/core.xml"], parts["docProps/custom.xml"]
	assertWellFormedXML(t, "core", core)
	assertWellFormedXML(t, "custom", custom)
	for _, keep := range []string{
		"<cp:lastModifiedBy>Pat Sample</cp:lastModifiedBy>",
		"<cp:revision>4</cp:revision>",
	} {
		if !strings.Contains(core, keep) {
			t.Errorf("core.xml lost %s\n%s", keep, core)
		}
	}
	if !strings.Contains(core, "<dc:title>Renamed &amp; &lt;new&gt;</dc:title>") || strings.Contains(core, "Quarterly summary") {
		t.Errorf("title not replaced in place of the old one:\n%s", core)
	}
	vector := `<property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="7" name="Multi"><vt:vector size="1" baseType="variant"><vt:variant><vt:lpwstr>skipped</vt:lpwstr></vt:variant></vt:vector></property>`
	if !strings.Contains(custom, vector) {
		t.Errorf("vector property not kept byte for byte:\n%s", custom)
	}
	if !strings.Contains(custom, `name="Department"><vt:lpwstr>Safety</vt:lpwstr>`) || strings.Contains(custom, "Facilities") {
		t.Errorf("edited property wrong:\n%s", custom)
	}
	if strings.Contains(custom, `name="Pages"`) {
		t.Error("a property removed from Meta is still written")
	}
	// New pids stay clear of the kept one (pid 7).
	if strings.Count(custom, `pid="7"`) != 1 {
		t.Errorf("pid collision:\n%s", custom)
	}
	// Reading the result gives the edit plus the unchanged rest.
	_, doc2, err := OpenDocx(out)
	if err != nil {
		t.Fatal(err)
	}
	m2 := editors.MetaOf(doc2)
	if v := mustGet(t, m2, "title"); v.Str != "Renamed & <new>" {
		t.Errorf("title = %+v", v)
	}
	if v := mustGet(t, m2, "Score"); v.Num != 2.5 {
		t.Errorf("Score = %+v", v)
	}
}

// TestDocxProps_UnchangedPropertiesAreIdentical: opening and saving without an
// edit leaves a part with nothing modeled changed byte for byte except the
// modeled elements' order, so an untouched extras-only file is identical.
func TestDocxProps_ExtrasOnlyPartsAreIdentical(t *testing.T) {
	const extrasCore = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties"><cp:category>Reports</cp:category><cp:contentStatus>Draft</cp:contentStatus></cp:coreProperties>`
	const extrasCustom = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/custom-properties" xmlns:vt="http://schemas.openxmlformats.org/officeDocument/2006/docPropsVTypes"><property fmtid="{D5CDD505-2E9C-101B-9397-08002B2CF9AE}" pid="2" name="V"><vt:vector size="0" baseType="variant"></vt:vector></property></Properties>`
	if got, ok := patchCore([]byte(extrasCore), ""); !ok || got != extrasCore {
		t.Errorf("core changed: %q", got)
	}
	if got, ok := patchCustom([]byte(extrasCustom), nil); !ok || got != extrasCustom {
		t.Errorf("custom changed: %q", got)
	}
	// Adding a title declares the namespaces the original root lacks.
	got, ok := patchCore([]byte(extrasCore), "<dc:title>T</dc:title>")
	if !ok || !strings.Contains(got, `xmlns:dc="http://purl.org/dc/elements/1.1/"`) || !strings.Contains(got, "<cp:category>Reports</cp:category>") {
		t.Errorf("patched core: %q", got)
	}
	assertWellFormedXML(t, "core", got)
}
