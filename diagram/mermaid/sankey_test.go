package mermaid

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func TestSankeyCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/sankey")
	if len(files) != 14 {
		t.Errorf("%d sankey corpus files, want 14", len(files))
	}
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindSankey {
			t.Errorf("%s: kind %s", f, d.Kind)
		}
		// Mermaid 12.4.1 accepts every one of them, and none has a row the
		// reader cannot draw.
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", filepath.Base(f), rawTexts(d))
		}
	}
}

func skLinks(d *diagram.Doc) string {
	var out []string
	for _, l := range d.Sankey.Links {
		out = append(out, fmt.Sprintf("%s>%s=%v(%s)", l.Source, l.Target, l.Value, l.ValueText))
	}
	return strings.Join(out, " ")
}

func TestSankeyRead_Rows(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"basic", "sankey\nA,B,1\nB,C,2.5\n", "A>B=1(1) B>C=2.5(2.5)"},
		{"beta header", "sankey-beta\nA,B,1\n", "A>B=1(1)"},
		{"blank lines and leading space on the first row", "sankey\n\n  A,B,1\n\n\n  B,C,2\n", "A>B=1(1) B>C=2(2)"},
		{"spaces round fields", "sankey\nA , B , 3 \n", "A>B=3(3)"},
		{"quoted with a comma", "sankey\n\"A, x\",B,1\n", "A, x>B=1(1)"},
		{"quoted with doubled quotes", "sankey\n\"A \"\"x\"\"\",B,1\n", "A \"x\">B=1(1)"},
		{"quoted with a line break", "sankey\n\"A\nx\",B,1\n", "A\nx>B=1(1)"},
		{"quoted number", "sankey\nA,B,\"2\"\n", "A>B=2(2)"},
		{"repeated rows", "sankey\nA,B,1\nA,B,1\nB,A,2\n", "A>B=1(1) A>B=1(1) B>A=2(2)"},
		{"to itself", "sankey\nA,A,1\n", "A>A=1(1)"},
		{"parseFloat reads a prefix", "sankey\nA,B,12abc\nA,C,1e3\nA,D,.5\nA,E,-5\nA,F,0x10\n", "A>B=12(12abc) A>C=1000(1e3) A>D=0.5(.5) A>E=-5(-5) A>F=0(0x10)"},
		{"a comment after the number belongs to the value", "sankey\nA,B,1 %% why\n", "A>B=1(1 %% why)"},
		{"no final newline", "sankey\nA,B,1", "A>B=1(1)"},
		{"CRLF", "sankey\r\nA,B,1\r\nB,C,2\r\n", "A>B=1(1) B>C=2(2)"},
		{"a name of spaces is the empty name", "sankey\nA,B,1\n  ,C,2\n", "A>B=1(1) >C=2(2)"},
	} {
		d := mustParse(t, c.src)
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw %q", c.name, rawTexts(d))
		}
		if got := skLinks(d); got != c.want {
			t.Errorf("%s: links\n got %q\nwant %q", c.name, got, c.want)
		}
	}
}

func TestSankeyRead_NodeOrder(t *testing.T) {
	d := mustParse(t, "sankey\nC,A,1\nB,C,1\nA,D,1\nD,D,1\n")
	if got := fmt.Sprint(d.Sankey.Nodes()); got != "[C A B D]" {
		t.Errorf("nodes %s", got)
	}
}

// A row the grammar rejects, or one nothing can draw, is a raw statement; the
// rest of the diagram reads.
func TestSankeyRead_RawStatements(t *testing.T) {
	for _, c := range []struct {
		name, src string
		raw       []string
		links     string
	}{
		{"two fields", "sankey\nA,B\nB,C,2\n", []string{"A,B\n"}, "B>C=2(2)"},
		{"four fields", "sankey\nA,B,1,2\nB,C,2\n", []string{"A,B,1,2\n"}, "B>C=2(2)"},
		{"empty field", "sankey\nA,,1\nB,C,2\n", []string{"A,,1\n"}, "B>C=2(2)"},
		{"empty value", "sankey\nA,B,\nB,C,2\n", []string{"A,B,\n"}, "B>C=2(2)"},
		{"empty quoted field", "sankey\n\"\",B,1\nB,C,2\n", []string{"\"\",B,1\n"}, "B>C=2(2)"},
		{"no number", "sankey\nA,B,x\nB,C,2\n", []string{"A,B,x\n"}, "B>C=2(2)"},
		{"infinity", "sankey\nA,B,Infinity\nB,C,2\n", []string{"A,B,Infinity\n"}, "B>C=2(2)"},
		{"entity code (Mermaid turns it into non-ASCII text)", "sankey\nA #quot;x,B,1\nB,C,2\n", []string{"A #quot;x,B,1\n"}, "B>C=2(2)"},
		{"non-ASCII", "sankey\nÉ,B,1\nB,C,2\n", []string{"É,B,1\n"}, "B>C=2(2)"},
		{"non-ASCII in quotes too", "sankey\n\"É\",B,1\nB,C,2\n", []string{"\"É\",B,1\n"}, "B>C=2(2)"},
		{"tab", "sankey\nA\tx,B,1\nB,C,2\n", []string{"A\tx,B,1\n"}, "B>C=2(2)"},
		{"text after a quote", "sankey\n\"A\"x,B,1\nB,C,2\n", []string{"\"A\"x,B,1\n"}, "B>C=2(2)"},
		{"space after a quote", "sankey\n\"A\" ,B,1\nB,C,2\n", []string{"\"A\" ,B,1\n"}, "B>C=2(2)"},
		{"unclosed quote takes its line only", "sankey\n\"A,B,1\nB,C,2\n", []string{"\"A,B,1\n"}, "B>C=2(2)"},
		{"a line of spaces", "sankey\nA,B,1\n   \nB,C,2\n", []string{"   \n"}, "A>B=1(1) B>C=2(2)"},
		{"a quoted row that spans lines and fails", "sankey\n\"A\nx\",B\nB,C,2\n", []string{"\"A\nx\",B\n"}, "B>C=2(2)"},
		{"title is not a statement", "sankey\ntitle X\nB,C,2\n", []string{"title X\n"}, "B>C=2(2)"},
	} {
		d := mustParse(t, c.src)
		if got := rawTexts(d); fmt.Sprint(got) != fmt.Sprint(c.raw) {
			t.Errorf("%s: raw %q, want %q", c.name, got, c.raw)
		}
		if got := skLinks(d); got != c.links {
			t.Errorf("%s: links %q, want %q", c.name, got, c.links)
		}
	}
	// Anything but the keyword and a line break on the header's line is outside
	// the grammar; the keyword alone is the header.
	d := mustParse(t, "sankey a,b,1\nB,C,2\n")
	if got := rawTexts(d); fmt.Sprint(got) != "[ a,b,1\n]" || skLinks(d) != "B>C=2(2)" {
		t.Errorf("junk after the keyword: raw %q links %q", got, skLinks(d))
	}
	d = mustParse(t, "sankey \nB,C,2\n")
	if len(d.Raw) != 1 {
		t.Errorf("a space after the keyword: raw %q", rawTexts(d))
	}
	// A header with a word run into it has no reading at all.
	for _, src := range []string{"sankeyx\nA,B,1\n", "sankey-betax\nA,B,1\n"} {
		if d := mustParse(t, src); len(d.Raw) == 0 {
			t.Errorf("%q: nothing raw", src)
		}
	}
}

func TestSankeyRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "sankey-beta\n\n%% c\n  A,B,1\n\nB,C,2 \n")
	got := stmtTexts(d)
	want := []string{"header:sankey-beta\n", "blank:\n", "comment:%% c\n", "link:  A,B,1\n", "blank:\n", "link:B,C,2 \n"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("statements\n got %q\nwant %q", got, want)
	}
	if r := fmt.Sprint(d.Source.Stmts[3].Refs); r != "[{link:l0 source} {link:l0 target} {link:l0 value}]" {
		t.Errorf("refs %s", r)
	}
}

func TestSankey_ValidateAndClone(t *testing.T) {
	d := Parse("---\nconfig:\n  sankey:\n    showValues: false\n    nodeColors:\n      A: red\n---\nsankey\nA,B,1\nB,C,2\n")
	c := d.Clone()
	c.Sankey.Links[0].Source = "changed"
	*c.Sankey.Settings.ShowValues = true
	c.Sankey.Settings.NodeColors["A"] = "blue"
	if d.Sankey.Links[0].Source != "A" || *d.Sankey.Settings.ShowValues || d.Sankey.Settings.NodeColors["A"] != "red" {
		t.Errorf("a clone shares memory with the original")
	}
	for name, mod := range map[string]func(*diagram.Doc){
		"repeated key": func(d *diagram.Doc) { d.Sankey.Links[1].Key = d.Sankey.Links[0].Key },
	} {
		x := d.Clone()
		mod(x)
		if x.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}

// --- edits --------------------------------------------------------------------

func skLink(d *diagram.Doc, n int) *diagram.SankeyLink { return d.Sankey.Links[n] }

var sankeyEditCases = []editCase{
	{"value-changed", "basic", func(d *diagram.Doc) { skLink(d, 1).Value = 1.25 },
		[]string{"Bio-conversion,Liquid,0.597"}, []string{"Bio-conversion,Liquid,1.25"}},
	{"value-with-spaces", "basic", func(d *diagram.Doc) { skLink(d, 2).Value = 11 },
		[]string{`"Heating, homes",Industry, 10`}, []string{`"Heating, homes",Industry, 11`}},
	{"value-keeps-comment-text", "basic", func(d *diagram.Doc) { skLink(d, 3).Value = 281 },
		[]string{"Bio-conversion,Solid,280.322 %% kept as it is"}, []string{"Bio-conversion,Solid,281 %% kept as it is"}},
	{"value-same-number", "basic", func(d *diagram.Doc) { skLink(d, 0).Value = 124.729 }, nil, nil},
	{"source-renamed", "basic", func(d *diagram.Doc) { skLink(d, 1).Source = "Bio conversion" },
		[]string{"Bio-conversion,Liquid,0.597"}, []string{"Bio conversion,Liquid,0.597"}},
	{"source-needs-quotes", "basic", func(d *diagram.Doc) { skLink(d, 1).Source = "Bio, conversion" },
		[]string{"Bio-conversion,Liquid,0.597"}, []string{`"Bio, conversion",Liquid,0.597`}},
	{"target-with-quote", "basic", func(d *diagram.Doc) { skLink(d, 1).Target = `The "liquid"` },
		[]string{"Bio-conversion,Liquid,0.597"}, []string{`Bio-conversion,"The ""liquid""",0.597`}},
	{"quoted-field-made-plain", "basic", func(d *diagram.Doc) { skLink(d, 2).Source = "Heating" },
		[]string{`"Heating, homes",Industry, 10`}, []string{`Heating,Industry, 10`}},
	{"one-of-two-equal-rows", "basic", func(d *diagram.Doc) { skLink(d, 4).Value = 3 },
		[]string{"Bio-conversion,Liquid,2"}, []string{"Bio-conversion,Liquid,3"}},
	{"link-added", "basic", func(d *diagram.Doc) {
		d.Sankey.Links = append(d.Sankey.Links, &diagram.SankeyLink{Source: "Liquid", Target: "Industry", Value: 5.5})
	}, nil, []string{"Liquid,Industry,5.5"}},
	{"link-added-no-final-newline", "bare", func(d *diagram.Doc) {
		d.Sankey.Links = append(d.Sankey.Links, &diagram.SankeyLink{Source: "C", Target: "D", Value: 1})
	}, nil, []string{"C,D,1"}},
	{"link-removed", "basic", func(d *diagram.Doc) {
		d.Sankey.Links = append(d.Sankey.Links[:1], d.Sankey.Links[2:]...)
	}, []string{"Bio-conversion,Liquid,0.597"}, nil},
	{"link-removed-among-raw", "raw", func(d *diagram.Doc) { d.Sankey.Links = d.Sankey.Links[1:] },
		[]string{"A,B,5"}, nil},
}

func TestEdit_Sankey(t *testing.T)              { runEditCases(t, "sankey", sankeyEditCases) }
func TestEdit_SankeyStableAndCRLF(t *testing.T) { runEditStable(t, "sankey", sankeyEditCases) }

func TestEdit_SankeyNoFinalNewline(t *testing.T) {
	src := "sankey\nA,B,1\nB,C,2"
	for name, edit := range map[string]func(d *diagram.Doc){
		"value of the last row": func(d *diagram.Doc) { skLink(d, 1).Value = 9 },
		"new row": func(d *diagram.Doc) {
			d.Sankey.Links = append(d.Sankey.Links, &diagram.SankeyLink{Source: "C", Target: "D", Value: 3})
		},
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "sankey\nA,B,1\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

func TestEdit_SankeyRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "sankey", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 2 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	skLink(d, 1).Value = 7
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	// Reordering has no splice: written canonically, raw lines kept.
	d = Parse(src)
	d.Sankey.Links[0], d.Sankey.Links[1] = d.Sankey.Links[1], d.Sankey.Links[0]
	out, fell = write(d)
	if !fell {
		t.Errorf("a reordering was spliced:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
	if !sameModel(kindWriters[diagram.KindSankey], d, out) {
		t.Errorf("the canonical text does not read back as the model:\n%s", out)
	}
}

func TestWrite_SankeyCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindSankey, Sankey: &diagram.Sankey{Links: []*diagram.SankeyLink{
		{Source: "A", Target: "B", Value: 1.5},
		{Source: "A, with comma", Target: `say "hi"`, Value: 0},
		{Source: "A", Target: "A", Value: 1e21},
		{Source: "padded", Target: "", Value: -2},
	}}}
	out := (codec{}).Write(d)
	re := mustParse(t, out)
	if len(re.Raw) != 0 {
		t.Fatalf("raw %q in\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[diagram.KindSankey], d, out) {
		t.Errorf("does not read back:\n%s\n%s", out, sigDiff(sankeySignature(d), sankeySignature(re)))
	}
	if !strings.HasPrefix(out, "sankey\n") {
		t.Errorf("text %q", out)
	}
	if got := (codec{}).Write(&diagram.Doc{Kind: diagram.KindSankey, Sankey: &diagram.Sankey{}}); got != "sankey\n" {
		t.Errorf("an empty sankey is %q", got)
	}
}

// --- mutations ----------------------------------------------------------------

var skMutNames = []string{"Plain", "Two  words", "with, comma", `a "quote"`, "x", "1", "semi;colon", "a-b", "100%", "with\nbreak"}

func sankeyMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	s := d.Sankey
	pick := func() *diagram.SankeyLink {
		if len(s.Links) == 0 {
			return nil
		}
		return s.Links[r.Intn(len(s.Links))]
	}
	name := func() string {
		if r.Intn(3) == 0 && len(s.Links) > 0 {
			return pick().Source
		}
		return skMutNames[r.Intn(len(skMutNames))]
	}
	switch k := r.Intn(7); k {
	case 0, 1:
		if l := pick(); l != nil {
			l.Value = float64(r.Intn(10000)) / float64(1+r.Intn(10))
			return "value"
		}
	case 2:
		if l := pick(); l != nil {
			l.Source = name()
			return "source"
		}
	case 3:
		if l := pick(); l != nil {
			l.Target = name()
			return "target"
		}
	case 4, 5:
		s.Links = append(s.Links, &diagram.SankeyLink{Source: name(), Target: name(), Value: float64(r.Intn(100))})
		return "add link"
	case 6:
		if len(s.Links) > 0 {
			i := r.Intn(len(s.Links))
			s.Links = append(s.Links[:i], s.Links[i+1:]...)
			return "remove link"
		}
	}
	return "nothing"
}

func TestMutation_SankeyNeverBreaksSource(t *testing.T) {
	runMutation(t, "mermaid-12.4.1/sankey", diagram.KindSankey, sankeyMutate)
}

// FuzzSankey: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzSankey(f *testing.F) {
	addFuzzCorpus(f, "mermaid-12.4.1/sankey")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindSankey, src)
	})
}
