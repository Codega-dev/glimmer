package mermaid

import (
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// The chart kinds (pie, xychart, sankey) share their corpus checks, edit
// runner and mutation runner here; each kind's own tests are in its file.

var chartCorpusDirs = []string{"mermaid-12.4.1/pie", "mermaid-12.4.1/xychart", "mermaid-12.4.1/sankey"}

// Every chart corpus file reads into a document whose source map has no gap,
// whose Write is its text, and which validates, in its own form and with every
// line ending turned to CRLF, to a lone CR, with the final newline cut and
// with a blank line in front.
func TestChartCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range chartCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			for name, text := range map[string]string{
				"as is":         src,
				"CRLF":          strings.ReplaceAll(src, "\n", "\r\n"),
				"no final EOL":  strings.TrimRight(src, "\r\n"),
				"lone CR":       strings.ReplaceAll(src, "\n", "\r"),
				"leading blank": "\n  \n" + src,
			} {
				d := Parse(text)
				if err := d.Source.Check(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if got := (codec{}).Write(d); got != text {
					t.Errorf("%s (%s): Write differs from the input", f, name)
				}
				if err := d.Validate(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if name == "CRLF" {
					// Same reading as the LF text, line ending aside.
					lf := Parse(src)
					if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind {
						t.Errorf("%s: CRLF reads differently: raw %d vs %d, kind %s vs %s", f, len(d.Raw), len(lf.Raw), d.Kind, lf.Kind)
					}
				}
			}
			n++
		}
	}
	if n != 99 {
		t.Errorf("%d chart corpus files, want 99", n)
	}
}

// A chart document with a hole punched anywhere still reads: the reader never
// panics and its source map never loses a byte, whatever the damage.
func TestChartParse_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range chartCorpusDirs {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(1))
	const alphabet = "[]{}()|\"'-=>.%;:,#& \t`xo<\n\r0123456789"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 16; k++ {
			s := []byte(base)
			for m := 0; m < 1+r.Intn(3) && len(s) > 0; m++ {
				i := r.Intn(len(s))
				switch r.Intn(4) {
				case 0:
					s = append(s[:i], s[min(len(s), i+1+r.Intn(8)):]...)
				case 1:
					j := min(len(s), i+r.Intn(20))
					s = append(append(append([]byte{}, s[:j]...), s[i:j]...), s[j:]...)
				case 2:
					s[i] = alphabet[r.Intn(len(alphabet))]
				default:
					s = s[:i]
				}
			}
			func() {
				defer func() {
					if e := recover(); e != nil {
						t.Fatalf("%s: panic %v on %q", f, e, s)
					}
				}()
				mustParse(t, string(s))
			}()
		}
	}
}

// runEditCases applies each case to its input under testdata/edits/<kind> and
// compares the result with the golden file and the changed lines with the
// lines the case may touch.
func runEditCases(t *testing.T, kind string, cases []editCase) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", kind)
			src := readFile(t, filepath.Join(dir, c.input+".mmd"))
			d := Parse(src)
			c.edit(d)
			out := writeAndCheck(t, d)
			golden := filepath.Join(dir, c.name+".edited.mmd")
			if *update {
				if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if want := readFile(t, golden); out != want {
				t.Errorf("output differs from %s:\n--- got\n%s\n--- want\n%s", golden, out, want)
			}
			removed, added := lineDiff(src, out)
			if !equalLines(removed, sorted(c.removed)) || !equalLines(added, sorted(c.added)) {
				t.Errorf("changed lines:\n removed %q\n   want %q\n  added %q\n   want %q", removed, sorted(c.removed), added, sorted(c.added))
			}
		})
	}
}

// runEditStable checks that an edited document written again is unchanged, and
// that the same edit on a CRLF copy gives the LF output with CRLF breaks.
func runEditStable(t *testing.T, kind string, cases []editCase) {
	for _, c := range cases {
		dir := filepath.Join("testdata", "edits", kind)
		lf := readFile(t, filepath.Join(dir, c.input+".mmd"))
		d := Parse(lf)
		c.edit(d)
		out, _ := write(d)
		if again, _ := write(Parse(out)); again != out {
			t.Errorf("%s: writing the output again changes it:\n%s\n--- then\n%s", c.name, out, again)
		}
		crlf := Parse(strings.ReplaceAll(lf, "\n", "\r\n"))
		c.edit(crlf)
		got := writeAndCheck(t, crlf)
		if bare := strings.Count(got, "\n") - strings.Count(got, "\r\n"); bare != 0 {
			t.Errorf("%s: %d line breaks are not CRLF", c.name, bare)
		}
		if strings.ReplaceAll(got, "\r\n", "\n") != out {
			t.Errorf("%s: CRLF output differs from the LF one", c.name)
		}
	}
}

// runMutation applies random model edits to every document of a kind in the
// corpus that reads with no raw statement. Whatever the edits, the text has a
// gap-free source map and reads back as the edited model, by splicing or, as a
// last resort, canonically; the share of last resorts is held to a tenth.
func runMutation(t *testing.T, dir string, kind diagram.Kind, mutate func(*rand.Rand, *diagram.Doc, *int) string) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, f := range corpusFiles(t, dir) {
		src := readFile(t, f)
		base := Parse(src)
		if base.Kind != kind || len(base.Raw) > 0 {
			continue
		}
		files++
		for seed := 0; seed < seeds; seed++ {
			r := rand.New(rand.NewSource(int64(seed*7919 + files)))
			text := []string{src, strings.ReplaceAll(src, "\n", "\r\n"), strings.TrimRight(src, "\r\n")}[seed%3]
			d := Parse(text)
			next := 0
			var log []string
			for i := 1 + r.Intn(6); i > 0; i-- {
				log = append(log, mutate(r, d, &next))
			}
			if err := d.Validate(); err != nil {
				t.Fatalf("%s seed %d %v: the mutation made an invalid model: %v", f, seed, log, err)
			}
			out, fb := write(d)
			total++
			if fb {
				fell++
				if os.Getenv("MUT_DEBUG") != "" {
					t.Logf("FALLBACK %s seed %d %v\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
				}
			}
			re := Parse(out)
			if err := re.Source.Check(); err != nil {
				t.Fatalf("%s seed %d %v: source map: %v\n%s", f, seed, log, err, out)
			}
			if err := re.Validate(); err != nil {
				t.Fatalf("%s seed %d %v: Validate: %v\n%s", f, seed, log, err, out)
			}
			if !sameModel(kindWriters[d.Kind], d, out) {
				t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s\n%s", f, seed, log, text, out, sigDiff(kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(re)))
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*10 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// --- settings ------------------------------------------------------------------

func TestChartSettings_Sources(t *testing.T) {
	// Front matter, an init directive, both (the directive wins), and the
	// directive's `config` key, which Mermaid moves to the diagram's own.
	pie := func(src string) diagram.PieSettings { return Parse(src).Pie.Settings }
	if s := pie("---\nconfig:\n  pie:\n    textPosition: 0.5\n    legendPosition: bottom\n    highlightSlice: 'a b'\n---\npie\n\"a\":1\n"); s.TextPosition == nil || *s.TextPosition != 0.5 || s.LegendPosition != "bottom" || s.HighlightSlice != "a b" {
		t.Errorf("front matter: %+v", s)
	}
	if s := pie("%%{init: {'pie': {'textPosition': 0.25, 'donutHole': 0.4}}}%%\npie\n\"a\":1\n"); s.TextPosition == nil || *s.TextPosition != 0.25 || s.DonutHole == nil || *s.DonutHole != 0.4 {
		t.Errorf("directive: %+v", s)
	}
	if s := pie("---\nconfig:\n  pie:\n    textPosition: 0.5\n    donutHole: 0.1\n---\n%%{init: {\"pie\": {\"textPosition\": 0.25}}}%%\npie\n\"a\":1\n"); *s.TextPosition != 0.25 || *s.DonutHole != 0.1 {
		t.Errorf("directive over front matter: %+v", s)
	}
	if s := pie("%%{init: {\"config\": {\"textPosition\": 0.3}}}%%\npie\n\"a\":1\n"); s.TextPosition == nil || *s.TextPosition != 0.3 {
		t.Errorf("config key moved to pie: %+v", s)
	}
	if s := pie("%%{init: {\"theme\": \"dark\"}}%%\npie\n\"a\":1\n"); s != (diagram.PieSettings{}) {
		t.Errorf("an unrelated directive: %+v", s)
	}
	if s := pie("%%{init: not json}%%\npie\n\"a\":1\n"); s != (diagram.PieSettings{}) {
		t.Errorf("a directive that is not JSON: %+v", s)
	}
	// The xychart's section is `xyChart`; a directive's `config` key goes to
	// `xychart`, which Mermaid never reads.
	xy := func(src string) diagram.XYSettings { return Parse(src).XY.Settings }
	if s := xy("---\nconfig:\n  xyChart:\n    showDataLabel: true\n    chartOrientation: horizontal\n    showLegend: false\n---\nxychart\nbar [1]\n"); s.ShowDataLabel == nil || !*s.ShowDataLabel || s.Orientation != diagram.XYOrientationHorizontal || s.ShowLegend == nil || *s.ShowLegend {
		t.Errorf("xychart front matter: %+v", s)
	}
	if s := xy("%%{init: {\"config\": {\"showDataLabel\": true}}}%%\nxychart\nbar [1]\n"); s.ShowDataLabel != nil {
		t.Errorf("xychart `config` key must not reach xyChart: %+v", s)
	}
	if s := xy("%%{init: {'xyChart': {'chartOrientation': 'sideways'}}}%%\nxychart\nbar [1]\n"); s.Orientation != diagram.XYOrientationUnset {
		t.Errorf("an orientation that is neither: %+v", s)
	}
	sk := func(src string) diagram.SankeySettings { return Parse(src).Sankey.Settings }
	if s := sk("---\nconfig:\n  sankey:\n    showValues: false\n    linkColor: '#aabbcc'\n    nodeAlignment: left\n    prefix: $\n    suffix: ' kg'\n    labelStyle: outlined\n    nodeColors: {A: red, B: '#00f'}\n---\nsankey\nA,B,1\n"); s.ShowValues == nil || *s.ShowValues || s.LinkColor != "#aabbcc" || s.NodeAlignment != "left" || s.Prefix != "$" || s.Suffix != " kg" || s.LabelStyle != "outlined" || s.NodeColors["A"] != "red" || s.NodeColors["B"] != "#00f" {
		t.Errorf("sankey front matter: %+v", s)
	}
	if s := sk("sankey\nA,B,1\n"); s.ShowValues != nil || s.NodeColors != nil {
		t.Errorf("sankey with no options: %+v", s)
	}
}

// What the settings read never changes what is written: an edited document
// keeps its front matter and its directive as they were.
func TestChartSettings_WriterLeavesThemAlone(t *testing.T) {
	src := "---\ntitle: T\nconfig:\n  pie:\n    textPosition: 0.5\n---\n%%{init: {\"pie\": {\"donutHole\": 0.2}}}%%\npie showData\n    \"a\" : 1\n    \"b\" : 2\n"
	d := Parse(src)
	d.Pie.Slices[0].Value = 5
	d.Pie.Settings.TextPosition = nil // changing a setting in the model writes nothing
	out := writeAndCheck(t, d)
	if want := strings.Replace(src, `"a" : 1`, `"a" : 5`, 1); out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}
