package mermaid

import (
	"fmt"
	"math"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Mermaid 12.4.1 itself rejects these inputs of its parser spec (the spec lists
// them as errors). The reader makes the part of the text the grammar stops at
// raw and reads what comes before it.
var xyRejects = map[string]string{
	"009.mmd": "`xychart-1`: the keyword with a number after it",
	"015.mmd": "`xychart abc`: a word that is not an orientation",
	"021.mmd": "a range whose first end is not a number",
	"026.mmd": "an opening bracket inside the categories",
	"027.mmd": "a closing bracket too many",
	"038.mmd": "a y range whose second end is not a number",
	"039.mmd": "categories on the y axis",
	"044.mmd": "an opening bracket inside the values (line)",
	"045.mmd": "a closing bracket too many (line)",
	"046.mmd": "a line with no values",
	"047.mmd": "a line with empty brackets",
	"048.mmd": "an empty value (line)",
	"049.mmd": "a value that is not a number (line)",
	"053.mmd": "an opening bracket inside the values (bar)",
	"054.mmd": "a closing bracket too many (bar)",
	"055.mmd": "a bar with no values",
	"056.mmd": "a bar with empty brackets",
	"057.mmd": "an empty value (bar)",
	"058.mmd": "a value that is not a number (bar)",
}

func TestXYChartCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/xychart")
	if len(files) != 70 {
		t.Errorf("%d xychart corpus files, want 70", len(files))
	}
	rejected := 0
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindXYChart {
			t.Errorf("%s: kind %s", f, d.Kind)
		}
		base := filepath.Base(f)
		if _, bad := xyRejects[base]; bad {
			rejected++
			if len(d.Raw) != 1 {
				t.Errorf("%s: raw %q, want exactly the statement Mermaid rejects", base, rawTexts(d))
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
	if rejected != len(xyRejects) {
		t.Errorf("rejected %d of %d listed", rejected, len(xyRejects))
	}
}

func resolved(d *diagram.Doc) diagram.XYResolved { return d.XY.Resolve() }

func xyAxisStr(a diagram.XYAxisResolved) string {
	if a.Band {
		return fmt.Sprintf("%q band%v", a.Title, a.Categories)
	}
	return fmt.Sprintf("%q %v..%v derived=%v", a.Title, a.Min, a.Max, a.Derived)
}

func xySeriesStr(d *diagram.Doc) string {
	var out []string
	for _, s := range d.XY.Series {
		var pts []string
		for _, p := range s.Points {
			l := ""
			if p.HasLabel {
				l = fmt.Sprintf("(%s)", p.Label)
			}
			pts = append(pts, p.Text+l)
		}
		kind := "bar"
		if s.Kind == diagram.XYLine {
			kind = "line"
		}
		out = append(out, fmt.Sprintf("%s %q [%s]", kind, s.Name.Raw, strings.Join(pts, " ")))
	}
	return strings.Join(out, "; ")
}

func TestXYChartRead_Header(t *testing.T) {
	for _, c := range []struct {
		src, orient string
		horizontal  bool
	}{
		{"xychart\nbar [1]\n", "", false},
		{"xychart-beta\nbar [1]\n", "", false},
		{"xychart horizontal\nbar [1]\n", "horizontal", true},
		{"xychart-beta vertical\nbar [1]\n", "vertical", false},
		// The database compares the word exactly: any other case is vertical.
		{"xychart HORIZONTAL\nbar [1]\n", "vertical", false},
		{"xychart        horizontal        \nbar [1]\n", "horizontal", true},
		{"%%{init: {\"xyChart\": {\"chartOrientation\": \"horizontal\"}}}%%\nxychart\nbar [1]\n", "", true},
		{"%%{init: {\"xyChart\": {\"chartOrientation\": \"horizontal\"}}}%%\nxychart vertical\nbar [1]\n", "vertical", false},
	} {
		d := mustParse(t, c.src)
		if len(d.Raw) != 0 || string(d.XY.Orientation) != c.orient || d.XY.Horizontal() != c.horizontal {
			t.Errorf("%q: raw %q orientation %q horizontal %v", c.src, rawTexts(d), d.XY.Orientation, d.XY.Horizontal())
		}
	}
	if kw, _ := Parse("xychart-beta\nbar [1]\n").Extras.Get("mermaid", "keyword"); kw != "xychart-beta" {
		t.Errorf("keyword %q", kw)
	}
	// No keyword, no reading.
	for _, src := range []string{"xycharts\nbar [1]\n", "xychart-betax\nbar [1]\n"} {
		if d := mustParse(t, src); len(d.Raw) == 0 {
			t.Errorf("%q: nothing raw", src)
		}
	}
}

func TestXYChartRead_Text(t *testing.T) {
	for _, c := range []struct{ src, title, x, name string }{
		{"xychart\ntitle \"A title\"\nx-axis \"X axis\" [a]\nbar \"Sales\" [1]\n", "A title", "X axis", "Sales"},
		// Bare words run together: only a quoted string keeps its spaces.
		{"xychart\ntitle Sales Revenue\nx-axis Year of sale [a]\nbar Net sales [1]\n", "SalesRevenue", "Yearofsale", "Netsales"},
		{"xychart\ntitle a-b_c.d&e+f=g*h#i\nbar [1]\n", "a-b_c.d&e+f=g*h#i", "", ""},
		{"xychart\ntitle \"  padded  \"\nbar [1]\n", "padded", "", ""},
		{"xychart\ntitle 2020\nbar [1]\n", "2020", "", ""},
		// A markdown string is dead syntax in 12.4.1's lexer: its backticks stay.
		{"xychart\ntitle \"`md **x**`\"\nbar [1]\n", "`md **x**`", "", ""},
		// An empty string has no token, so `bar \"\" [..]` has no name.
		{"xychart\nbar \"\" [1]\n", "", "", ""},
		{"xychart\nx-axis \"\" [a]\nbar [1]\n", "", "", ""},
		{"xychart\ntitle a\"\"b\nbar [1]\n", "ab", "", ""},
	} {
		d := mustParse(t, c.src)
		if len(d.Raw) != 0 || d.Title != c.title || d.XY.XAxis.Title.Raw != c.x || d.XY.Series[0].Name.Raw != c.name {
			t.Errorf("%q: raw %q title %q x %q name %q", c.src, rawTexts(d), d.Title, d.XY.XAxis.Title.Raw, d.XY.Series[0].Name.Raw)
		}
	}
	// A keyword is not text.
	for _, src := range []string{"xychart\ntitle bar\nbar [1]\n", "xychart\nbar line [1]\n", "xychart\ntitle \"\"\nbar [1]\n"} {
		if d := mustParse(t, src); len(d.Raw) == 0 {
			t.Errorf("%q: nothing raw", src)
		}
	}
	if d := mustParse(t, "xychart\ntitle lines\nbar [1]\n"); len(d.Raw) != 0 || d.Title != "lines" {
		t.Errorf("a word that starts with a keyword is a word: raw %q title %q", rawTexts(d), d.Title)
	}
}

func TestXYChartRead_AxesAndSeries(t *testing.T) {
	d := mustParse(t, "xychart\nx-axis \"Months\" [jan, \"feb x\", 3, -4, 5.5]\ny-axis \"Rev\" 4000 --> 11000.5\nbar \"B\" [1, +2, -3, .5, 2.50]\nline [1 \"low\", 2, 3 \"hi\", 4, 5]\n")
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	x := d.XY.XAxis
	if x.Kind != diagram.XYAxisBand || len(x.Categories) != 5 || x.Categories[1].Raw != "feb x" || x.Categories[3].Raw != "-4" || x.Categories[4].Raw != "5.5" {
		t.Errorf("x axis %+v", x)
	}
	y := d.XY.YAxis
	if y.Kind != diagram.XYAxisRange || y.Min != 4000 || y.Max != 11000.5 || y.MinText != "4000" || y.MaxText != "11000.5" || y.Title.Raw != "Rev" {
		t.Errorf("y axis %+v", y)
	}
	if got, want := xySeriesStr(d), `bar "B" [1 +2 -3 .5 2.50]; line "" [1(low) 2 3(hi) 4 5]`; got != want {
		t.Errorf("series\n got %s\nwant %s", got, want)
	}
	// A label on a bar is kept; an empty label is none.
	d = mustParse(t, "xychart\nbar [1 \"a\", 2 \"\"]\n")
	if got, want := xySeriesStr(d), `bar "" [1(a) 2]`; got != want {
		t.Errorf("labels: got %s want %s", got, want)
	}
	// Statements can share a line, with or without `;`.
	d = mustParse(t, "xychart title \"T\" bar [1]; line [2]; ;\nbar [3] line [4]\n")
	if len(d.Raw) != 0 || len(d.XY.Series) == 0 || d.Title != "T" || len(d.XY.Series) != 4 {
		t.Errorf("shared lines: raw %q title %q series %s", rawTexts(d), d.Title, xySeriesStr(d))
	}
}

// Repeated statements: the last wins, an axis' title and its data separately.
func TestXYChartRead_Repeated(t *testing.T) {
	d := mustParse(t, readFile(t, filepath.Join("testdata", "edits", "xychart", "repeated.mmd")))
	if d.Title != "Late" {
		t.Errorf("title %q", d.Title)
	}
	x, y := d.XY.XAxis, d.XY.YAxis
	if x.Title.Raw != "Second" || x.Kind != diagram.XYAxisBand || len(x.Categories) != 2 || len(x.Earlier) != 0 {
		t.Errorf("x axis %+v", x)
	}
	if y.Title.Raw != "" || y.Kind != diagram.XYAxisRange || y.Max != 10 || len(y.Earlier) != 1 || y.Earlier[0].Max != 5 {
		t.Errorf("y axis %+v", y)
	}
	owners := map[string]string{}
	for _, st := range d.Source.Stmts {
		for _, r := range st.Refs {
			if r.Elem == "axis:x" || r.Elem == "axis:y" || r.Part == "title" {
				owners[r.Elem+"/"+r.Part] = strings.TrimSpace(d.Source.Text[st.Start:st.End])
			}
		}
	}
	want := map[string]string{
		"axis:x/title": `x-axis "Second"`, "axis:x/data": `x-axis "First" [a, b]`,
		"axis:y/title": "y-axis 0 --> 10", "axis:y/data": "y-axis 0 --> 10", "doc/title": `title "Late"`,
	}
	if fmt.Sprint(owners) != fmt.Sprint(want) {
		t.Errorf("owners\n got %v\nwant %v", owners, want)
	}
}

func TestXYChartRead_DocLines(t *testing.T) {
	d := mustParse(t, "xychart\naccTitle:  Short  title \naccDescr: One line\nbar [1]\n")
	if d.AccTitle != "Short  title" || d.AccDescr != "One line" {
		t.Errorf("accTitle %q accDescr %q", d.AccTitle, d.AccDescr)
	}
	d = mustParse(t, "xychart\naccDescr {\n   first line\n     second   line\n}\nbar [1]\n")
	if d.AccDescr != "first line\nsecond   line" {
		t.Errorf("block description %q", d.AccDescr)
	}
	// An empty block is accepted and does nothing: raw.
	d = mustParse(t, "xychart\naccDescr {\n}\nbar [1]\n")
	if len(d.Raw) != 1 || d.AccDescr != "" {
		t.Errorf("empty block: raw %q descr %q", rawTexts(d), d.AccDescr)
	}
	// The value of a one-line description may start on the next line.
	d = mustParse(t, "xychart\naccTitle:\nbar [1]\n")
	if d.AccTitle != "bar [1]" || len(d.XY.Series) != 0 {
		t.Errorf("accTitle that swallows the next line: %q series %d", d.AccTitle, len(d.XY.Series))
	}
}

func TestXYChartRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "xychart-beta horizontal\n  title T\n  x-axis [a]; y-axis 1 --> 2\n%% c\nbar [1,2] %% n\n\n;\nline [3]")
	got := stmtTexts(d)
	want := []string{"header:xychart-beta horizontal\n", "title:  title T\n", "xaxis:  x-axis [a];", "yaxis: y-axis 1 --> 2\n", "comment:%% c\n", "series:bar [1,2] %% n\n", "blank:\n", "comment:;\n", "series:line [3]"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("statements\n got %q\nwant %q", got, want)
	}
	if r := fmt.Sprint(d.Source.Stmts[0].Refs); r != "[{doc orientation}]" {
		t.Errorf("header refs %s", r)
	}
	if r := fmt.Sprint(d.Source.Stmts[5].Refs); r != "[{series:s0 kind} {series:s0 name} {series:s0 points}]" {
		t.Errorf("series refs %s", r)
	}
}

func TestXYChartRead_RawStatements(t *testing.T) {
	for _, c := range []struct {
		name, src string
		raw       []string
		series    string
	}{
		{"no values", "xychart\nline\nbar [1]\n", []string{"line\n"}, `bar "" [1]`},
		{"empty brackets", "xychart\nline [ ]\nbar [1]\n", []string{"line [ ]\n"}, `bar "" [1]`},
		{"unclosed", "xychart\nline [1\nbar [2]\n", []string{"line [1\n"}, `bar "" [2]`},
		{"two commas", "xychart\nline [1,,2]\nbar [3]\n", []string{"line [1,,2]\n"}, `bar "" [3]`},
		{"no number", "xychart\nline [a]\nbar [3]\n", []string{"line [a]\n"}, `bar "" [3]`},
		{"exponent", "xychart\nline [1e3]\nbar [3]\n", []string{"line [1e3]\n"}, `bar "" [3]`},
		{"trailing point", "xychart\nline [7.]\nbar [3]\n", []string{"line [7.]\n"}, `bar "" [3]`},
		{"stray word", "xychart\nhello\nbar [3]\n", []string{"hello\n"}, `bar "" [3]`},
		{"x-axis with nothing", "xychart\nx-axis\nbar [3]\n", []string{"x-axis\n"}, `bar "" [3]`},
		{"y-axis with categories", "xychart\ny-axis [1, 2]\nbar [3]\n", []string{"y-axis [1, 2]\n"}, `bar "" [3]`},
		{"range with an arrow missing", "xychart\nx-axis 1 2\nbar [3]\n", []string{"x-axis 1 2\n"}, `bar "" [3]`},
		{"digits in a title after an axis keyword", "xychart\nx-axis Year2020 [a]\nbar [3]\n", []string{"x-axis Year2020 [a]\n"}, `bar "" [3]`},
		{"unclosed string", "xychart\ntitle \"open\nbar [3]\n", []string{"title \"open\nbar [3]\n"}, ``},
	} {
		d := mustParse(t, c.src)
		if got := rawTexts(d); fmt.Sprint(got) != fmt.Sprint(c.raw) {
			t.Errorf("%s: raw %q, want %q", c.name, got, c.raw)
		}
		if got := xySeriesStr(d); got != c.series {
			t.Errorf("%s: series %q, want %q", c.name, got, c.series)
		}
	}
}

// Resolve derives what the database derives, in the database's order.
func TestXYChart_Resolve(t *testing.T) {
	for _, c := range []struct{ name, src, x, y, plots string }{
		{"nothing written", "xychart\nbar [3, 1, 2]\n",
			`"" 1..3 derived=true`, `"" 1..3 derived=true`, "bar [1=3 2=1 3=2]"},
		{"y range grows with every series", "xychart\nbar [3, 1]\nline [-2, 9, 7]\n",
			`"" 1..2 derived=true`, `"" -2..9 derived=true`, "bar [1=3 2=1]; line [1=-2 1.5=9 2=7]"},
		{"band keeps its categories and cuts the data", "xychart\nx-axis [a, b]\nbar [1, 2, 3]\n",
			`"" band[a b]`, `"" 1..2 derived=true`, "bar [a=1 b=2]"},
		{"band longer than the data", "xychart\nx-axis [a, b, c]\nbar [1, 2]\n",
			`"" band[a b c]`, `"" 1..2 derived=true`, "bar [a=1 b=2 c=null]"},
		{"x range", "xychart\nx-axis \"T\" 10 --> 20\nbar [1, 2, 3]\n",
			`"T" 10..20 derived=false`, `"" 1..3 derived=true`, "bar [10=1 15=2 20=3]"},
		{"x range, one value", "xychart\nx-axis 10 --> 20\nbar [1]\n",
			`"" 10..20 derived=false`, `"" 1..1 derived=true`, "bar [10=1]"},
		{"y range written", "xychart\ny-axis \"Y\" 0 --> 100\nbar [1, 2]\n",
			`"" 1..2 derived=true`, `"Y" 0..100 derived=false`, "bar [1=1 2=2]"},
		{"y title only", "xychart\ny-axis \"Y\"\nbar [1, 5]\n",
			`"" 1..2 derived=true`, `"Y" 1..5 derived=true`, "bar [1=1 2=5]"},
		{"axis after a series does not change it", "xychart\nbar [1, 2, 3]\nx-axis 0 --> 1\n",
			`"" 0..1 derived=false`, `"" 1..3 derived=true`, "bar [1=1 2=2 3=3]"},
		{"series before and after a range", "xychart\nbar [1, 2]\nx-axis 0 --> 1\nline [5, 6]\n",
			`"" 0..1 derived=false`, `"" 1..6 derived=true`, "bar [1=1 2=2]; line [0=5 1=6]"},
		{"an earlier axis still applies to the series that saw it", "xychart\nx-axis 10 --> 20\nbar [1, 2]\nx-axis a_b 0 --> 5\n",
			`"a_b" 0..5 derived=false`, `"" 1..2 derived=true`, "bar [10=1 20=2]"},
		{"fractions as JavaScript prints them", "xychart\nx-axis 0 --> 1\nbar [1, 2, 3, 4]\n",
			`"" 0..1 derived=false`, `"" 1..4 derived=true`, "bar [0=1 0.3333333333333333=2 0.6666666666666666=3 1=4]"},
	} {
		d := mustParse(t, c.src)
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw %q", c.name, rawTexts(d))
		}
		r := resolved(d)
		var plots []string
		for _, p := range r.Plots {
			var pts []string
			for _, q := range p.Data {
				v := "null"
				if q.Has {
					v = fmt.Sprint(q.Value)
				}
				pts = append(pts, q.X+"="+v)
			}
			kind := "bar"
			if p.Kind == diagram.XYLine {
				kind = "line"
			}
			plots = append(plots, kind+" ["+strings.Join(pts, " ")+"]")
		}
		if got := xyAxisStr(r.X); got != c.x {
			t.Errorf("%s: x axis %s, want %s", c.name, got, c.x)
		}
		if got := xyAxisStr(r.Y); got != c.y {
			t.Errorf("%s: y axis %s, want %s", c.name, got, c.y)
		}
		if got := strings.Join(plots, "; "); got != c.plots {
			t.Errorf("%s: plots %s, want %s", c.name, got, c.plots)
		}
	}
	// An empty chart has infinite y bounds (no data) and no plots.
	r := (&diagram.XYChart{}).Resolve()
	if !math.IsInf(r.Y.Min, 1) || !math.IsInf(r.Y.Max, -1) || len(r.Plots) != 0 {
		t.Errorf("empty chart: %+v", r)
	}
}

func TestXYChart_ValidateAndClone(t *testing.T) {
	d := Parse("---\nconfig:\n  xyChart:\n    showDataLabel: true\n---\nxychart\nx-axis 0 --> 1\nbar [1,2]\nx-axis [a, b]\n")
	c := d.Clone()
	c.XY.Series[0].Points[0].Value = 99
	c.XY.XAxis.Categories[0].Raw = "changed"
	c.XY.XAxis.Earlier[0].Max = 99
	*c.XY.Settings.ShowDataLabel = false
	if d.XY.Series[0].Points[0].Value != 1 || d.XY.XAxis.Categories[0].Raw != "a" || d.XY.XAxis.Earlier[0].Max != 1 || !*d.XY.Settings.ShowDataLabel {
		t.Errorf("a clone shares memory with the original")
	}
	for name, mod := range map[string]func(*diagram.Doc){
		"repeated key":      func(d *diagram.Doc) { d.XY.Series = append(d.XY.Series, &diagram.XYSeries{Key: "s0"}) },
		"axis after series": func(d *diagram.Doc) { d.XY.XAxis.After = 5 },
		"infinite range":    func(d *diagram.Doc) { d.XY.XAxis.Earlier[0].Max = math.Inf(1) },
		"nan value":         func(d *diagram.Doc) { d.XY.Series[0].Points[0].Value = math.NaN() },
		"categories on y":   func(d *diagram.Doc) { d.XY.YAxis.Kind = diagram.XYAxisBand },
	} {
		x := d.Clone()
		mod(x)
		if x.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}

// --- edits --------------------------------------------------------------------

func xySeries(d *diagram.Doc, n int) *diagram.XYSeries { return d.XY.Series[n] }

var xyEditCases = []editCase{
	{"orientation-removed", "basic", func(d *diagram.Doc) { d.XY.Orientation = diagram.XYOrientationUnset },
		[]string{"xychart-beta horizontal"}, []string{"xychart-beta"}},
	{"orientation-changed", "basic", func(d *diagram.Doc) { d.XY.Orientation = diagram.XYOrientationVertical },
		[]string{"xychart-beta horizontal"}, []string{"xychart-beta vertical"}},
	{"orientation-added", "bare", func(d *diagram.Doc) { d.XY.Orientation = diagram.XYOrientationHorizontal },
		[]string{"xychart"}, []string{"xychart horizontal"}},
	{"title-changed", "basic", func(d *diagram.Doc) { d.Title = "Net revenue" },
		[]string{`title "Sales Revenue"`}, []string{`title "Net revenue"`}},
	{"title-single-word", "basic", func(d *diagram.Doc) { d.Title = "Revenue" },
		[]string{`title "Sales Revenue"`}, []string{`title Revenue`}},
	{"title-removed", "basic", func(d *diagram.Doc) { d.Title = "" },
		[]string{`title "Sales Revenue"`}, nil},
	{"title-added", "bare", func(d *diagram.Doc) { d.Title = "Counts" },
		nil, []string{`title Counts`}},
	{"accTitle-changed", "basic", func(d *diagram.Doc) { d.AccTitle = "Money" },
		[]string{"accTitle: Revenue"}, []string{"accTitle: Money"}},
	{"accDescr-added", "basic", func(d *diagram.Doc) { d.AccDescr = "Revenue by month" },
		nil, []string{"accDescr: Revenue by month"}},
	{"x-category-changed", "basic", func(d *diagram.Doc) { d.XY.XAxis.Categories[1].Raw = "feb or so" },
		[]string{"x-axis [jan, feb, mar]"}, []string{`x-axis [jan, "feb or so", mar]`}},
	{"x-category-added", "basic", func(d *diagram.Doc) {
		d.XY.XAxis.Categories = append(d.XY.XAxis.Categories, diagram.Text{Raw: "apr"})
	}, []string{"x-axis [jan, feb, mar]"}, []string{"x-axis [jan, feb, mar, apr]"}},
	{"x-axis-titled", "basic", func(d *diagram.Doc) { d.XY.XAxis.Title = diagram.Text{Raw: "Month"} },
		[]string{"x-axis [jan, feb, mar]"}, []string{"x-axis Month [jan, feb, mar]"}},
	{"x-axis-to-range", "basic", func(d *diagram.Doc) {
		d.XY.XAxis.XYAxisData = diagram.XYAxisData{Kind: diagram.XYAxisRange, Min: 1, Max: 3}
	}, []string{"x-axis [jan, feb, mar]"}, []string{"x-axis 1 --> 3"}},
	{"x-axis-data-removed", "basic", func(d *diagram.Doc) { d.XY.XAxis.XYAxisData = diagram.XYAxisData{} },
		[]string{"x-axis [jan, feb, mar]"}, nil},
	{"x-range-changed", "bare", func(d *diagram.Doc) { d.XY.XAxis.Max = 9 },
		[]string{"x-axis 1 --> 3"}, []string{"x-axis 1 --> 9"}},
	{"y-range-changed", "basic", func(d *diagram.Doc) { d.XY.YAxis.Min = 0 },
		[]string{`y-axis "Revenue (in $)" 4000 --> 11000`}, []string{`y-axis "Revenue (in $)" 0 --> 11000`}},
	{"y-title-changed", "basic", func(d *diagram.Doc) { d.XY.YAxis.Title = diagram.Text{Raw: "Euros"} },
		[]string{`y-axis "Revenue (in $)" 4000 --> 11000`}, []string{`y-axis Euros 4000 --> 11000`}},
	{"y-title-removed", "basic", func(d *diagram.Doc) { d.XY.YAxis.Title = diagram.Text{} },
		[]string{`y-axis "Revenue (in $)" 4000 --> 11000`}, []string{`y-axis 4000 --> 11000`}},
	{"y-axis-added", "bare", func(d *diagram.Doc) {
		d.XY.YAxis.XYAxisData = diagram.XYAxisData{Kind: diagram.XYAxisRange, Min: 0, Max: 5}
	}, nil, []string{"y-axis 0 --> 5"}},
	{"one-value-changed", "basic", func(d *diagram.Doc) { xySeries(d, 0).Points[1].Value = 6500 },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, []string{`bar "Sales" [5000, 6500, 7500]`}},
	{"value-changed-keeps-label", "basic", func(d *diagram.Doc) { xySeries(d, 1).Points[2].Value = 8000 },
		[]string{`line [5000, 6000.50, 7500 "peak"]`}, []string{`line [5000, 6000.50, 8000 "peak"]`}},
	{"value-same-number", "basic", func(d *diagram.Doc) { xySeries(d, 1).Points[1].Value = 6000.5 }, nil, nil},
	{"label-changed", "basic", func(d *diagram.Doc) { xySeries(d, 1).Points[2].Label = "top" },
		[]string{`line [5000, 6000.50, 7500 "peak"]`}, []string{`line [5000, 6000.50, 7500 "top"]`}},
	{"point-added", "basic", func(d *diagram.Doc) {
		s := xySeries(d, 0)
		s.Points = append(s.Points, diagram.XYPoint{Value: 8000})
	}, []string{`bar "Sales" [5000, 6000, 7500]`}, []string{`bar "Sales" [5000, 6000, 7500, 8000]`}},
	{"point-removed", "basic", func(d *diagram.Doc) { xySeries(d, 0).Points = xySeries(d, 0).Points[:2] },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, []string{`bar "Sales" [5000, 6000]`}},
	{"series-renamed", "basic", func(d *diagram.Doc) { xySeries(d, 0).Name.Raw = "Net sales" },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, []string{`bar "Net sales" [5000, 6000, 7500]`}},
	{"series-named", "basic", func(d *diagram.Doc) { xySeries(d, 1).Name.Raw = "Trend" },
		[]string{`line [5000, 6000.50, 7500 "peak"]`}, []string{`line Trend [5000, 6000.50, 7500 "peak"]`}},
	{"series-unnamed", "basic", func(d *diagram.Doc) { xySeries(d, 0).Name = diagram.Text{} },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, []string{`bar [5000, 6000, 7500]`}},
	{"series-kind", "basic", func(d *diagram.Doc) { xySeries(d, 0).Kind = diagram.XYLine },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, []string{`line "Sales" [5000, 6000, 7500]`}},
	{"series-added", "basic", func(d *diagram.Doc) {
		d.XY.Series = append(d.XY.Series, &diagram.XYSeries{Kind: diagram.XYBar, Name: diagram.Text{Raw: "Costs"}, Points: []diagram.XYPoint{{Value: 1}, {Value: 2.5}}})
	}, nil, []string{`bar Costs [1, 2.5]`}},
	{"series-removed", "basic", func(d *diagram.Doc) { d.XY.Series = d.XY.Series[1:] },
		[]string{`bar "Sales" [5000, 6000, 7500]`}, nil},
	{"series-removed-last-has-semicolon", "bare", func(d *diagram.Doc) { d.XY.Series = d.XY.Series[1:] },
		[]string{`bar [1, 2, 3];`}, nil},
	{"repeated-axis-data-only", "repeated", func(d *diagram.Doc) { d.XY.XAxis.Categories[0].Raw = "z" },
		[]string{`x-axis "First" [a, b]`}, []string{`x-axis "First" [z, b]`}},
	{"repeated-axis-title-only", "repeated", func(d *diagram.Doc) { d.XY.XAxis.Title.Raw = "Renamed" },
		[]string{`x-axis "Second"`}, []string{`x-axis Renamed`}},
	{"repeated-title", "repeated", func(d *diagram.Doc) { d.Title = "Final" },
		[]string{`title "Late"`}, []string{`title Final`}},
}

func TestEdit_XYChart(t *testing.T)              { runEditCases(t, "xychart", xyEditCases) }
func TestEdit_XYChartStableAndCRLF(t *testing.T) { runEditStable(t, "xychart", xyEditCases) }

func TestEdit_XYChartNoFinalNewline(t *testing.T) {
	src := "xychart\n    bar [1, 2]\n    line [3, 4]"
	for name, edit := range map[string]func(d *diagram.Doc){
		"value of the last series": func(d *diagram.Doc) { xySeries(d, 1).Points[0].Value = 9 },
		"new series": func(d *diagram.Doc) {
			d.XY.Series = append(d.XY.Series, &diagram.XYSeries{Kind: diagram.XYLine, Points: []diagram.XYPoint{{Value: 5}}})
		},
		"new title": func(d *diagram.Doc) { d.Title = "T" },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.Contains(out, "bar [1, 2]\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

func TestEdit_XYChartRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "xychart", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 2 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	xySeries(d, 0).Points[0].Value = 7
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	d = Parse(src)
	d.XY.Series = append(d.XY.Series, &diagram.XYSeries{Kind: diagram.XYLine, Points: []diagram.XYPoint{{Value: 1}}})
	d.XY.Series[0], d.XY.Series[1] = d.XY.Series[1], d.XY.Series[0]
	out, fell = write(d)
	if !fell {
		t.Errorf("a reordering was spliced:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
	if !sameModel(kindWriters[diagram.KindXYChart], d, out) {
		t.Errorf("the canonical text does not read back as the model:\n%s", out)
	}
}

func TestWrite_XYChartCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindXYChart, Title: "Sales", AccTitle: "Acc", AccDescr: "one\ntwo", XY: &diagram.XYChart{
		Orientation: diagram.XYOrientationHorizontal,
		XAxis:       diagram.XYAxis{Title: diagram.Text{Raw: "Months of the year"}, XYAxisData: diagram.XYAxisData{Kind: diagram.XYAxisBand, Categories: []diagram.Text{{Raw: "jan"}, {Raw: "feb or so"}, {Raw: "3"}, {Raw: "bar"}}}},
		YAxis:       diagram.XYAxis{Title: diagram.Text{Raw: "Y"}, XYAxisData: diagram.XYAxisData{Kind: diagram.XYAxisRange, Min: -5, Max: 1e7}},
		Series: []*diagram.XYSeries{
			{Kind: diagram.XYBar, Name: diagram.Text{Raw: "Sales"}, Points: []diagram.XYPoint{{Value: 1}, {Value: -2.5}, {Value: 0.0001}, {Value: 3}}},
			{Kind: diagram.XYLine, Points: []diagram.XYPoint{{Value: 1, Label: "low", HasLabel: true}, {Value: 2}, {Value: 3}, {Value: 4}}},
		},
	}}
	out := (codec{}).Write(d)
	re := mustParse(t, out)
	if len(re.Raw) != 0 {
		t.Fatalf("raw %q in\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[diagram.KindXYChart], d, out) {
		t.Errorf("does not read back:\n%s\n%s", out, sigDiff(xySignature(d), xySignature(re)))
	}
	if re.Title != "Sales" || !re.XY.Horizontal() || re.AccDescr != "one\ntwo" || len(re.XY.Series) != 2 {
		t.Errorf("read back %+v from\n%s", re.XY, out)
	}
	if got := (codec{}).Write(&diagram.Doc{Kind: diagram.KindXYChart, XY: &diagram.XYChart{}}); got != "xychart\n" {
		t.Errorf("an empty chart is %q", got)
	}
}

// --- mutations ----------------------------------------------------------------

var xyMutTexts = []string{"Plain", "Two words", "x1", "100", "a-b", "bar", "line", "title", "Euro (€)", "a,b", "Quote's"}

func xyMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	xy := d.XY
	text := func() diagram.Text { return diagram.Text{Raw: xyMutTexts[r.Intn(len(xyMutTexts))]} }
	pickSeries := func() *diagram.XYSeries {
		if len(xy.Series) == 0 {
			return nil
		}
		return xy.Series[r.Intn(len(xy.Series))]
	}
	num := func() float64 { return float64(r.Intn(20000)-5000) / float64(1+r.Intn(4)) }
	points := func() []diagram.XYPoint {
		pts := make([]diagram.XYPoint, 1+r.Intn(5))
		for i := range pts {
			pts[i].Value = num()
			if r.Intn(5) == 0 {
				pts[i].Label, pts[i].HasLabel = "lab", true
			}
		}
		return pts
	}
	axis := func() *diagram.XYAxis {
		if r.Intn(2) == 0 {
			return &xy.XAxis
		}
		return &xy.YAxis
	}
	switch k := r.Intn(14); k {
	case 0, 1:
		if s := pickSeries(); s != nil && len(s.Points) > 0 {
			s.Points[r.Intn(len(s.Points))].Value = num()
			return "one value"
		}
	case 2:
		if s := pickSeries(); s != nil {
			s.Points = points()
			return "points"
		}
	case 3:
		if s := pickSeries(); s != nil {
			s.Name = diagram.Text{}
			if r.Intn(3) > 0 {
				s.Name = text()
			}
			return "name"
		}
	case 4:
		if s := pickSeries(); s != nil {
			s.Kind = diagram.XYSeriesKind(r.Intn(2))
			return "kind"
		}
	case 5, 6:
		xy.Series = append(xy.Series, &diagram.XYSeries{Kind: diagram.XYSeriesKind(r.Intn(2)), Name: diagram.Text{Raw: ""}, Points: points()})
		return "add series"
	case 7:
		if len(xy.Series) > 0 {
			i := r.Intn(len(xy.Series))
			xy.Series = append(xy.Series[:i], xy.Series[i+1:]...)
			return "remove series"
		}
	case 8:
		d.Title = []string{"", "Title", "A longer title", "Colon: here"}[r.Intn(4)]
		return "title"
	case 9:
		a := axis()
		a.Title = diagram.Text{}
		if r.Intn(3) > 0 {
			a.Title = text()
		}
		return "axis title"
	case 10:
		xy.Orientation = []diagram.XYOrientation{"", "vertical", "horizontal"}[r.Intn(3)]
		return "orientation"
	case 11:
		a := &xy.YAxis
		switch r.Intn(3) {
		case 0:
			a.XYAxisData = diagram.XYAxisData{After: a.After}
		default:
			a.XYAxisData = diagram.XYAxisData{Kind: diagram.XYAxisRange, Min: num(), Max: num(), After: a.After}
		}
		return "y data"
	case 12:
		a := &xy.XAxis
		switch r.Intn(3) {
		case 0:
			a.XYAxisData = diagram.XYAxisData{After: a.After}
		case 1:
			a.XYAxisData = diagram.XYAxisData{Kind: diagram.XYAxisRange, Min: num(), Max: num(), After: a.After}
		default:
			cats := make([]diagram.Text, 1+r.Intn(4))
			for i := range cats {
				cats[i] = text()
			}
			a.XYAxisData = diagram.XYAxisData{Kind: diagram.XYAxisBand, Categories: cats, After: a.After}
		}
		return "x data"
	default:
		d.AccTitle = []string{"", "Acc", "Acc two"}[r.Intn(3)]
		d.AccDescr = []string{"", "Descr", "Line one\nLine two"}[r.Intn(3)]
		return "acc"
	}
	return "nothing"
}

func TestMutation_XYChartNeverBreaksSource(t *testing.T) {
	runMutation(t, "mermaid-12.4.1/xychart", diagram.KindXYChart, xyMutate)
}

// FuzzXYChart: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzXYChart(f *testing.F) {
	addFuzzCorpus(f, "mermaid-12.4.1/xychart")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindXYChart, src)
	})
}
