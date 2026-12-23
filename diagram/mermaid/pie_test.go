package mermaid

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Mermaid 12.4.1 itself rejects these inputs of its parser spec: a negative
// slice value is an error in its database. The reader makes the slice raw and
// reads the rest.
var pieRejects = map[string]string{
	"012.mmd": "a negative value in the spec's own text",
	"014.mmd": "a negative value among slices",
}

func TestPieCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/pie")
	if len(files) != 15 {
		t.Errorf("%d pie corpus files, want 15", len(files))
	}
	rejected := 0
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindPie {
			t.Errorf("%s: kind %s", f, d.Kind)
		}
		base := filepath.Base(f)
		if _, bad := pieRejects[base]; bad {
			rejected++
			if len(d.Raw) != 1 {
				t.Errorf("%s: raw %q, want exactly the slice Mermaid rejects", base, rawTexts(d))
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
	if rejected != len(pieRejects) {
		t.Errorf("rejected %d of %d listed", rejected, len(pieRejects))
	}
}

func pieSlices(d *diagram.Doc) string {
	var out []string
	for _, s := range d.Pie.Slices {
		out = append(out, fmt.Sprintf("%s=%v(%s)", s.Label, s.Value, s.Text))
	}
	return strings.Join(out, " ")
}

func TestPieRead_Slices(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"basic", "pie\n\"a\" : 60\n\"b\":40.5\n", "a=60(60) b=40.5(40.5)"},
		{"number text kept", "pie\n\"a\" : 1.50\n\"b\" : 00.5\n\"c\" : -0\n", "a=1.5(1.50) b=0.5(00.5) c=0(-0)"},
		{"zero", "pie\n\"a\" : 0\n\"b\" : 1\n", "a=0(0) b=1(1)"},
		{"single quotes", "pie\n'a b' : 3\n", "a b=3(3)"},
		{"escapes", "pie\n\"a\\\"b\\nc\\\\\" : 3\n", "a\"b\nc\\=3(3)"},
		{"entity kept as written", "pie\n\"a#quot;b\" : 3\n", "a#quot;b=3(3)"},
		{"empty label", "pie\n\"\" : 3\n", "=3(3)"},
		{"spaces kept in a label", "pie\n\" x \" : 3\n", " x =3(3)"},
		{"same label, different case", "pie\n\"a\" : 1\n\"A\" : 2\n", "a=1(1) A=2(2)"},
		{"comment after", "pie\n\"a\" : 1 %% why\n\"b\" : 2\n", "a=1(1) b=2(2)"},
		{"no final newline", "pie\n\"a\" : 1", "a=1(1)"},
		{"on the header line", "pie \"a\" : 1\n\"b\" : 2\n", "a=1(1) b=2(2)"},
		{"after showData", "pie showData \"a\" : 1\n", "a=1(1)"},
		{"huge", "pie\n\"a\" : 100000000000000000000\n", "a=1e+20(100000000000000000000)"},
	} {
		d := mustParse(t, c.src)
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw %q", c.name, rawTexts(d))
		}
		if got := pieSlices(d); got != c.want {
			t.Errorf("%s: slices %q, want %q", c.name, got, c.want)
		}
	}
}

// What Mermaid accepts and ignores, or rejects, stays raw; the rest reads.
func TestPieRead_RawStatements(t *testing.T) {
	for _, c := range []struct {
		name, src string
		raw       []string
		slices    string
	}{
		{"duplicate label", "pie\n\"a\" : 1\n\"a\" : 2\n\"b\" : 3\n", []string{"\"a\" : 2\n"}, "a=1(1) b=3(3)"},
		{"negative", "pie\n\"a\" : -1\n\"b\" : 3\n", []string{"\"a\" : -1\n"}, "b=3(3)"},
		{"two on a line", "pie\n\"a\" : 1 \"b\" : 2\n\"c\" : 3\n", []string{"\"a\" : 1 \"b\" : 2\n"}, "c=3(3)"},
		{"no colon", "pie\n\"a\" 1\n\"b\" : 3\n", []string{"\"a\" 1\n"}, "b=3(3)"},
		{"leading zero", "pie\n\"a\" : 007\n\"b\" : 3\n", []string{"\"a\" : 007\n"}, "b=3(3)"},
		{"fraction with no digits", "pie\n\"a\" : 1.\n\"b\" : 3\n", []string{"\"a\" : 1.\n"}, "b=3(3)"},
		{"exponent", "pie\n\"a\" : 1e3\n\"b\" : 3\n", []string{"\"a\" : 1e3\n"}, "b=3(3)"},
		{"stray word", "pie\nhello\n\"b\" : 3\n", []string{"hello\n"}, "b=3(3)"},
		{"unterminated string", "pie\n\"a : 1\n\"b\" : 3\n", []string{"\"a : 1\n"}, "b=3(3)"},
		{"title run into a word", "pie\ntitleX\n\"b\" : 3\n", []string{"titleX\n"}, "b=3(3)"},
		{"semicolon", "pie\n\"a\" : 1;\n\"b\" : 3\n", []string{"\"a\" : 1;\n"}, "b=3(3)"},
		{"a second --- block is hidden, not raw", "pie\n\"a\" : 1\n---\nwhatever\n---\n\"b\" : 3\n", nil, "a=1(1) b=3(3)"},
	} {
		d := mustParse(t, c.src)
		if got := rawTexts(d); fmt.Sprint(got) != fmt.Sprint(c.raw) {
			t.Errorf("%s: raw %q, want %q", c.name, got, c.raw)
		}
		if got := pieSlices(d); got != c.slices {
			t.Errorf("%s: slices %q, want %q", c.name, got, c.slices)
		}
	}
	// A header with a word run into it has no reading at all.
	for _, src := range []string{"piex\n\"a\" : 1\n", "pie showdata\n\"a\" : 1\n"} {
		d := mustParse(t, src)
		if len(d.Raw) == 0 {
			t.Errorf("%q: nothing raw", src)
		}
	}
}

func TestPieRead_DocLines(t *testing.T) {
	d := mustParse(t, "pie showData title   Pets   adopted  %% why\n  accTitle:  Short  title \n  accDescr: One line\n\"a\" : 1\n")
	if !d.Pie.ShowData || d.Title != "Pets adopted" || d.AccTitle != "Short title" || d.AccDescr != "One line" {
		t.Errorf("showData %v title %q accTitle %q accDescr %q", d.Pie.ShowData, d.Title, d.AccTitle, d.AccDescr)
	}
	d = mustParse(t, "pie\naccDescr {\n   first line\n\n     second   line\n}\n\"a\" : 1\n")
	if d.AccDescr != "first line\nsecond line" {
		t.Errorf("block description %q", d.AccDescr)
	}
	// An empty block, an empty description and an empty title are fine.
	d = mustParse(t, "pie\naccDescr {\n}\naccDescr:\ntitle\n\"a\" : 1\n")
	if len(d.Raw) != 0 || d.AccDescr != "" || d.Title != "" {
		t.Errorf("empty forms: raw %q title %q descr %q", rawTexts(d), d.Title, d.AccDescr)
	}
	// The last of a repeated title wins, in the statement and in its facet.
	d = mustParse(t, "pie\ntitle One\ntitle Two\n\"a\" : 1\n")
	if d.Title != "Two" {
		t.Errorf("title %q", d.Title)
	}
	var owners []string
	for _, st := range d.Source.Stmts {
		for _, r := range st.Refs {
			if r.Elem == "doc" && r.Part == "title" {
				owners = append(owners, strings.TrimSpace(d.Source.Text[st.Start:st.End]))
			}
		}
	}
	if fmt.Sprint(owners) != "[title Two]" {
		t.Errorf("owners of the title: %q", owners)
	}
	// A title in the body wins over the front matter's; without one the front
	// matter's is the document's.
	if d := mustParse(t, "---\ntitle: Front\n---\npie\n\"a\" : 1\n"); d.Title != "Front" {
		t.Errorf("front matter title %q", d.Title)
	}
	if d := mustParse(t, "---\ntitle: Front\n---\npie title Body\n\"a\" : 1\n"); d.Title != "Body" {
		t.Errorf("body title %q", d.Title)
	}
}

func TestPieRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "pie showData title T\n  accTitle: A\n  \"a\" : 1\n%% c\n\n\"b\" : 2\n")
	got := stmtTexts(d)
	want := []string{"header:pie showData", "title: title T\n", "accTitle:  accTitle: A\n", "slice:  \"a\" : 1\n", "comment:%% c\n", "blank:\n", "slice:\"b\" : 2\n"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("statements\n got %q\nwant %q", got, want)
	}
	refs := func(i int) string { return fmt.Sprint(d.Source.Stmts[i].Refs) }
	if refs(0) != "[{doc showData}]" || refs(1) != "[{doc title}]" || refs(3) != "[{slice:p0 label} {slice:p0 value}]" {
		t.Errorf("refs %s %s %s", refs(0), refs(1), refs(3))
	}
}

func TestPieRead_Settings(t *testing.T) {
	d := mustParse(t, "---\nconfig:\n  pie:\n    textPosition: 0.5\n---\npie\n\"a\" : 1\n")
	if s := d.Pie.Settings; s.TextPosition == nil || *s.TextPosition != 0.5 {
		t.Errorf("settings %+v", s)
	}
}

func TestPie_ValidateAndClone(t *testing.T) {
	d := Parse("%%{init: {\"pie\": {\"textPosition\": 0.2}}}%%\npie\n\"a\" : 1\n\"b\" : 2\n")
	c := d.Clone()
	c.Pie.Slices[0].Label = "changed"
	*c.Pie.Settings.TextPosition = 0.9
	if d.Pie.Slices[0].Label != "a" || *d.Pie.Settings.TextPosition != 0.2 {
		t.Errorf("a clone shares memory with the original")
	}
	for name, mod := range map[string]func(*diagram.Doc){
		"repeated label": func(d *diagram.Doc) { d.Pie.Slices[1].Label = "a" },
		"negative":       func(d *diagram.Doc) { d.Pie.Slices[1].Value = -1 },
		"repeated key":   func(d *diagram.Doc) { d.Pie.Slices[1].Key = d.Pie.Slices[0].Key },
	} {
		x := d.Clone()
		mod(x)
		if x.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}

// --- edits --------------------------------------------------------------------

func slice(d *diagram.Doc, label string) *diagram.PieSlice {
	for _, s := range d.Pie.Slices {
		if s.Label == label {
			return s
		}
	}
	panic("no slice " + label)
}

var pieEditCases = []editCase{
	{"value-changed", "basic", func(d *diagram.Doc) { slice(d, "Cats").Value = 90.25 },
		[]string{`"Cats" : 85`}, []string{`"Cats" : 90.25`}},
	{"value-same-number", "quoted", func(d *diagram.Doc) { slice(d, "a\"b").Value = 1.5 }, nil, nil},
	{"value-changed-keeps-label-quotes", "quoted", func(d *diagram.Doc) { slice(d, "c").Value = 8 },
		[]string{`'c' : 7`}, []string{`'c' : 8`}},
	{"label-changed", "basic", func(d *diagram.Doc) { slice(d, "Rats").Label = "Mice" },
		[]string{`"Rats" : 15`}, []string{`"Mice" : 15`}},
	{"label-with-quote", "basic", func(d *diagram.Doc) { slice(d, "Rats").Label = "Pet \"rats\"" },
		[]string{`"Rats" : 15`}, []string{`"Pet \"rats\"" : 15`}},
	{"slice-added", "basic", func(d *diagram.Doc) {
		d.Pie.Slices = append(d.Pie.Slices, &diagram.PieSlice{Label: "Fish", Value: 7})
	}, nil, []string{`"Fish" : 7`}},
	{"slice-added-no-final-newline", "bare", func(d *diagram.Doc) {
		d.Pie.Slices = append(d.Pie.Slices, &diagram.PieSlice{Label: "Fish", Value: 7})
	}, nil, []string{`"Fish" : 7`}},
	{"slice-removed", "basic", func(d *diagram.Doc) {
		d.Pie.Slices = append(d.Pie.Slices[:1], d.Pie.Slices[2:]...)
	}, []string{`"Cats" : 85`}, nil},
	{"slice-removed-with-raw-around", "raw", func(d *diagram.Doc) {
		d.Pie.Slices = d.Pie.Slices[:1]
	}, []string{`"Rats" : 15`}, nil},
	{"showData-on", "basic", func(d *diagram.Doc) { d.Pie.ShowData = true },
		[]string{"pie title Pets adopted"}, []string{"pie showData title Pets adopted"}},
	{"showData-off", "header", func(d *diagram.Doc) { d.Pie.ShowData = false },
		[]string{"pie showData title Pets adopted"}, []string{"pie title Pets adopted"}},
	{"showData-on-bare", "bare", func(d *diagram.Doc) { d.Pie.ShowData = true },
		[]string{"pie"}, []string{"pie showData"}},
	{"title-changed-on-header-line", "basic", func(d *diagram.Doc) { d.Title = "Pets taken in" },
		[]string{"pie title Pets adopted"}, []string{"pie title Pets taken in"}},
	{"title-removed-on-header-line", "basic", func(d *diagram.Doc) { d.Title = "" },
		[]string{"pie title Pets adopted"}, []string{"pie"}},
	{"title-added", "bare", func(d *diagram.Doc) { d.Title = "Pets" },
		nil, []string{"title Pets"}},
	{"accTitle-changed", "basic", func(d *diagram.Doc) { d.AccTitle = "Adopted pets" },
		[]string{"accTitle: Pets"}, []string{"accTitle: Adopted pets"}},
	{"accDescr-added", "basic", func(d *diagram.Doc) { d.AccDescr = "Dogs lead" },
		nil, []string{"accDescr: Dogs lead"}},
	{"accDescr-added-in-blocks", "basic", func(d *diagram.Doc) { d.AccDescr = "Dogs lead\nCats follow" },
		nil, []string{"accDescr {", "Dogs lead", "Cats follow", "}"}},
}

func TestEdit_Pie(t *testing.T)              { runEditCases(t, "pie", pieEditCases) }
func TestEdit_PieStableAndCRLF(t *testing.T) { runEditStable(t, "pie", pieEditCases) }

func TestEdit_PieNoFinalNewline(t *testing.T) {
	src := "pie\n    \"a\" : 1\n    \"b\" : 2"
	for name, edit := range map[string]func(d *diagram.Doc){
		"value of the last slice": func(d *diagram.Doc) { slice(d, "b").Value = 9 },
		"new slice":               func(d *diagram.Doc) { d.Pie.Slices = append(d.Pie.Slices, &diagram.PieSlice{Label: "c", Value: 3}) },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "pie\n    \"a\" : 1") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_PieRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "pie", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 3 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	slice(d, "Rats").Value = 16
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	// Reordering has no splice: the document is written canonically, raw lines kept.
	src = "pie title Pets\n    \"Dogs\" : 386\n    \"Cats\" : -3\n    stray words\n    \"Rats\" : 15\n"
	raws = rawTexts(Parse(src))
	d = Parse(src)
	d.Pie.Slices[0], d.Pie.Slices[1] = d.Pie.Slices[1], d.Pie.Slices[0]
	out, fell = write(d)
	if !fell {
		t.Errorf("a reordering was spliced:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
	if !sameModel(kindWriters[diagram.KindPie], d, out) {
		t.Errorf("the canonical text does not read back as the model:\n%s", out)
	}
}

// A document written from code reads back as the same model.
func TestWrite_PieCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindPie, Title: "Pets", AccTitle: "Acc", AccDescr: "one\ntwo", Pie: &diagram.Pie{ShowData: true, Slices: []*diagram.PieSlice{
		{Label: "Dogs", Value: 386}, {Label: "Cats \"and\" more", Value: 85.5}, {Label: "multi\nline", Value: 0}, {Label: "back\\slash", Value: 1e-7},
	}}}
	out := (codec{}).Write(d)
	re := mustParse(t, out)
	if len(re.Raw) != 0 {
		t.Fatalf("raw %q in\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[diagram.KindPie], d, out) {
		t.Errorf("does not read back:\n%s\n%s", out, sigDiff(pieSignature(d), pieSignature(re)))
	}
	if re.Title != "Pets" || !re.Pie.ShowData || re.AccDescr != "one\ntwo" || len(re.Pie.Slices) != 4 {
		t.Errorf("read back %+v from\n%s", re, out)
	}
	if got := (codec{}).Write(&diagram.Doc{Kind: diagram.KindPie, Pie: &diagram.Pie{}}); got != "pie\n" {
		t.Errorf("an empty pie is %q", got)
	}
}

// --- mutations ----------------------------------------------------------------

var pieMutLabels = []string{"Plain", "Two  spaces", "café", "x", "1", "a:b", "quote \" here", "back\\slash", "100%", "a # b", "end"}

func pieMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	p := d.Pie
	pick := func() *diagram.PieSlice {
		if len(p.Slices) == 0 {
			return nil
		}
		return p.Slices[r.Intn(len(p.Slices))]
	}
	unique := func(base string) string {
		for {
			*next++
			l := fmt.Sprintf("%s %d", base, *next)
			dup := false
			for _, s := range p.Slices {
				dup = dup || s.Label == l
			}
			if !dup {
				return l
			}
		}
	}
	switch k := r.Intn(9); k {
	case 0, 1:
		if s := pick(); s != nil {
			s.Value = float64(r.Intn(1000)) / float64(1+r.Intn(8))
			return "value " + s.Label
		}
	case 2:
		if s := pick(); s != nil {
			s.Label = unique(pieMutLabels[r.Intn(len(pieMutLabels))])
			return "label"
		}
	case 3, 4:
		p.Slices = append(p.Slices, &diagram.PieSlice{Label: unique(pieMutLabels[r.Intn(len(pieMutLabels))]), Value: float64(r.Intn(100))})
		return "add slice"
	case 5:
		if len(p.Slices) > 0 {
			i := r.Intn(len(p.Slices))
			p.Slices = append(p.Slices[:i], p.Slices[i+1:]...)
			return "remove slice"
		}
	case 6:
		p.ShowData = !p.ShowData
		return "showData"
	case 7:
		d.Title = []string{"", "Title", "A longer title", "Colon: here"}[r.Intn(4)]
		return "title"
	default:
		d.AccTitle = []string{"", "Acc", "Acc two"}[r.Intn(3)]
		if r.Intn(2) == 0 {
			d.AccDescr = []string{"", "Descr", "Line one\nLine two"}[r.Intn(3)]
		}
		return "acc"
	}
	return "nothing"
}

func TestMutation_PieNeverBreaksSource(t *testing.T) {
	runMutation(t, "mermaid-12.4.1/pie", diagram.KindPie, pieMutate)
}

// FuzzPie: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzPie(f *testing.F) {
	addFuzzCorpus(f, "mermaid-12.4.1/pie")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindPie, src)
	})
}
