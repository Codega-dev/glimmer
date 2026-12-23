package mermaid

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// --- the corpus -------------------------------------------------------------------

// Every mindmap corpus file reads into a document whose source map has no gap,
// whose Write is its text, and which validates, in its own form and with every
// line ending turned to CRLF, to a lone CR, with the final newline cut and with a
// blank line in front.
func TestMindmapCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range mindCorpusDirs {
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
				// (A front matter that is not first in the text is not front matter.)
				if name == "CRLF" || name == "lone CR" || name == "leading blank" && !strings.HasPrefix(src, "---") {
					// The same reading as the LF text, line ending aside.
					lf := Parse(src)
					if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind || strings.Join(mindProject(d), "\n") != strings.Join(mindProject(lf), "\n") {
						t.Errorf("%s (%s): reads differently from the LF text: raw %d vs %d", f, name, len(d.Raw), len(lf.Raw))
					}
				}
			}
			n++
		}
	}
	if n != 89+63 {
		t.Errorf("%d mindmap corpus files, want 152", n)
	}
}

// mindRejects are the corpus inputs that Mermaid 12.4.1 itself rejects, each with
// the number of raw statements the reader makes of them and a reason: a line that
// has no parent is raw, and the lines of the second root's own branch with it.
var mindRejects = map[string]struct {
	raw    int
	reason string
}{
	"mermaid-12.4.1/mindmap/020.mmd": {1, "a second root (spec: there can be only one root)"},
	"mermaid-12.4.1/mindmap/021.mmd": {2, "a second root and a line before the root's column (spec: the root in the wrong place)"},
}

func TestMindmapCorpus_Raw(t *testing.T) {
	if n := len(corpusFiles(t, "mermaid-12.4.1/mindmap")); n != 89 {
		t.Errorf("%d Mermaid mindmap corpus files, want 89", n)
	}
	if n := len(corpusFiles(t, "mindmap-odd")); n != 63 {
		t.Errorf("%d odd-case corpus files, want 63", n)
	}
	rejected, withRaw := 0, 0
	for _, f := range corpusFiles(t, "mermaid-12.4.1/mindmap") {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindMindmap {
			t.Errorf("%s: kind %s", f, d.Kind)
		}
		key := "mermaid-12.4.1/mindmap/" + filepath.Base(f)
		if want, bad := mindRejects[key]; bad {
			rejected++
			if len(d.Raw) != want.raw {
				t.Errorf("%s: raw %q, want %d statements (%s)", f, rawTexts(d), want.raw, want.reason)
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", f, rawTexts(d))
		}
		if len(d.Raw) > 0 {
			withRaw++
		}
	}
	if rejected != len(mindRejects) {
		t.Errorf("rejected %d of %d listed", rejected, len(mindRejects))
	}
	t.Logf("%d Mermaid files, %d rejected by Mermaid, %d with raw statements", len(corpusFiles(t, "mermaid-12.4.1/mindmap")), rejected, withRaw)
}

// A document with a hole punched anywhere still reads: the reader never panics,
// its source map never loses a byte, and what it writes back is its input.
func TestMindmap_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range mindCorpusDirs {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(3))
	const alphabet = "[]{}()\"`-=>.%;:@\n\r#& \t<xo"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 25; k++ {
			s := []byte(base)
			for m := 0; m < 1+r.Intn(4) && len(s) > 0; m++ {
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
				d := Parse(string(s))
				if err := d.Source.Check(); err != nil {
					t.Fatalf("%s: %v on %q", f, err, s)
				}
				if (codec{}).Write(d) != string(s) {
					t.Fatalf("%s: Write differs on %q", f, s)
				}
				if err := d.Validate(); err != nil {
					t.Fatalf("%s: %v on %q", f, err, s)
				}
			}()
		}
	}
}

// --- reading ------------------------------------------------------------------------

// tree writes the mindmap of a document as mindProject does.
func tree(src string) string { return strings.Join(mindProject(Parse(src)), "\n") }

func TestMindmapRead_Model(t *testing.T) {
	d := mustParse(t, "mindmap\n  root((Root))\n    Alpha\n      a1[First]\n      ::icon(fa fa-book)\n      :::hot big\n    my id{{Two  words}}\n")
	g := d.Graph
	if d.Kind != diagram.KindMindmap || len(g.Nodes) != 4 || len(g.Edges) != 3 || len(d.Raw) != 0 {
		t.Fatalf("kind %s nodes %d edges %d raw %q", d.Kind, len(g.Nodes), len(g.Edges), rawTexts(d))
	}
	want := []struct {
		id, ident, label string
		shape            diagram.Shape
	}{
		{"m0", "root", "Root", diagram.ShapeCircle},
		{"m1", "Alpha", "Alpha", ""},
		{"m2", "a1", "First", diagram.ShapeRect},
		{"m3", "my id", "Two  words", diagram.ShapeHexagon},
	}
	for i, w := range want {
		n := g.Nodes[i]
		if n.ID != w.id || n.Mind == nil || n.Mind.Ident != w.ident || n.Label.Raw != w.label || n.Shape != w.shape {
			t.Errorf("node %d: %+v mind %+v", i, n, n.Mind)
		}
	}
	if n := g.Nodes[2]; n.Mind.Icon != "fa fa-book" || strings.Join(n.Classes, "|") != "hot|big" {
		t.Errorf("decorations: icon %q classes %q", n.Mind.Icon, n.Classes)
	}
	tr := diagram.MindTree(g)
	if tr.Root != "m0" || strings.Join(tr.Children["m0"], ",") != "m1,m3" || tr.Parent["m2"] != "m1" || tr.Depth["m2"] != 2 || strings.Join(tr.Order, ",") != "m0,m1,m2,m3" {
		t.Errorf("tree %+v", tr)
	}
	// A quoted label, and a markdown one.
	d = mustParse(t, "mindmap\n  r[\"a (b)\"]\n    m[\"`**x**\ny`\"]\n")
	if l := d.Graph.Nodes[0].Label; l.Raw != "a (b)" || l.Markdown {
		t.Errorf("quoted label %+v", l)
	}
	if l := d.Graph.Nodes[1].Label; l.Raw != "**x**\ny" || !l.Markdown {
		t.Errorf("markdown label %+v", l)
	}
}

func TestMindmapRead_Levels(t *testing.T) {
	// The parent is the last node before it that is indented less, whatever
	// the width of the step: C, at 6, goes under A at 4, as B's sibling.
	got := tree("mindmap\n    Root\n        A\n            B\n          C\n")
	for _, l := range strings.Split(got, "\n") {
		if strings.Contains(l, `"C"`) && !strings.HasPrefix(l, "    ") {
			t.Errorf("C is not at depth 2: %s", got)
		}
	}
	// A tab counts as one character, as a space does.
	if a, b := tree("mindmap\n\troot\n\t\tA\n"), tree("mindmap\n root\n  A\n"); a != b {
		t.Errorf("tabs and spaces differ:\n%s\n%s", a, b)
	}
	// The root's own indentation is the base.
	if a, b := tree("mindmap\n        root\n            a\n"), tree("mindmap\nroot\n a\n"); a != b {
		t.Errorf("base differs:\n%s\n%s", a, b)
	}
	// A second root, and a line shallower than the root, are raw and change nothing.
	for _, src := range []string{"mindmap\nroot\nother\n", "mindmap\n    root\n  other\n", "mindmap\n  root\n  a\n"} {
		d := Parse(src)
		if len(d.Raw) != 1 || len(d.Graph.Nodes) != 1 {
			t.Errorf("%q: raw %q, %d nodes", src, rawTexts(d), len(d.Graph.Nodes))
		}
	}
	// What follows a rejected root still reads.
	if d := Parse("mindmap\nroot\nother\n a\n b\n"); len(d.Raw) != 1 || len(d.Graph.Nodes) != 3 {
		t.Errorf("after a second root: raw %q, %d nodes", rawTexts(d), len(d.Graph.Nodes))
	}
}

func TestMindmapRead_RawStatements(t *testing.T) {
	for name, c := range map[string]struct {
		src   string
		raw   []string
		nodes int
	}{
		"unclosed shape":        {"mindmap\n  root\n    a[open\n    b\n", []string{"    a[open\n"}, 2},
		"two on a line":         {"mindmap\n  root\n    a[b] c[d]\n    e\n", []string{"    a[b] c[d]\n"}, 2},
		"icon before the root":  {"mindmap\n::icon(x)\n  root\n", []string{"::icon(x)\n"}, 1},
		"class after a raw":     {"mindmap\n  root\n    a[b]c\n    :::y\n    d\n", []string{"    a[b]c\n", "    :::y\n"}, 2},
		"empty class":           {"mindmap\n  root\n:::\n    a\n", []string{":::\n"}, 2},
		"empty indented class":  {"mindmap\n  root\n    :::\n    a\n", []string{"    :::\n"}, 2},
		"empty icon":            {"mindmap\n  root\n    ::icon()\n    a\n", []string{"    ::icon()\n"}, 2},
		"stray brace":           {"mindmap\n  root\n    a}\n    c\n", []string{"    a}\n"}, 2},
		"keyword in the text":   {"mindmap\n  root\n    mindmap tools\n    a\n", []string{"    mindmap tools\n"}, 2},
		"trailing space header": {"mindmap  \n  root\n    a\n", []string{"  \n"}, 2},
		"blank after comment":   {"mindmap\n  root\n    a(a) %% c\n\n    b\n", []string{"\n"}, 3},
		"empty brackets":        {"mindmap\n  root[]\n    a\n", []string{"  root[]\n"}, 1},
	} {
		d := mustParse(t, c.src)
		if got := rawTexts(d); strings.Join(got, "|") != strings.Join(c.raw, "|") || len(d.Graph.Nodes) != c.nodes {
			t.Errorf("%s: raw %q (want %q), %d nodes (want %d)", name, got, c.raw, len(d.Graph.Nodes), c.nodes)
		}
	}
	// An icon with no end at the end of the text is an error to Mermaid.
	if d := Parse("mindmap\n  root\n  ::icon(bomb\n"); len(d.Raw) != 1 || d.Graph.Nodes[0].Mind.Icon != "" {
		t.Errorf("unterminated icon: raw %q", rawTexts(d))
	}
	// The last of repeated decorations wins.
	d := Parse("mindmap\n  root\n  ::icon(a)\n  ::icon(b)\n  :::x\n  :::y z\n")
	if n := d.Graph.Nodes[0]; n.Mind.Icon != "b" || strings.Join(n.Classes, " ") != "y z" || len(d.Raw) != 0 {
		t.Errorf("repeated: %+v %+v raw %q", n, n.Mind, rawTexts(d))
	}
}

func TestMindmapRead_StatementKinds(t *testing.T) {
	d := Parse("mindmap\n  root\n    a\n    ::icon(x)\n    :::y\n    %% note\n\n    b\n")
	var kinds []string
	for _, st := range d.Source.Stmts {
		kinds = append(kinds, st.Kind)
	}
	if got, want := strings.Join(kinds, " "), "header node node icon class comment blank node"; got != want {
		t.Errorf("kinds %q, want %q", got, want)
	}
	// The icon and the class declare facets of the node before them.
	for _, st := range d.Source.Stmts {
		switch st.Kind {
		case "icon":
			if len(st.Refs) != 1 || st.Refs[0] != (diagram.Ref{Elem: "node:m1", Part: "icon"}) {
				t.Errorf("icon refs %+v", st.Refs)
			}
		case "class":
			if len(st.Refs) != 1 || st.Refs[0] != (diagram.Ref{Elem: "node:m1", Part: "classes"}) {
				t.Errorf("class refs %+v", st.Refs)
			}
		}
	}
	// `mindmap root`: the header and a node share a line.
	d = mustParse(t, "mindmap root\n  a\n")
	if len(d.Graph.Nodes) != 2 || d.Source.Stmts[0].Kind != "header" || d.Source.Stmts[1].Kind != "node" {
		t.Errorf("shared line: %+v", d.Source.Stmts)
	}
}

func TestMindmapRead_Settings(t *testing.T) {
	d := Parse("---\nconfig:\n  mindmap:\n    colorBy: depth\n    padding: 20\n    maxNodeWidth: 150\n---\n%%{init: {\"mindmap\": {\"maxNodeWidth\": 120}}}%%\nmindmap\n  root\n")
	s := d.Graph.Mind
	if s == nil || s.ColorBy != diagram.MindColorByDepth || s.Padding == nil || *s.Padding != 20 || s.MaxNodeWidth == nil || *s.MaxNodeWidth != 120 {
		t.Errorf("settings %+v", s)
	}
	if d := Parse("mindmap\n  root\n"); d.Graph.Mind != nil {
		t.Errorf("no settings: %+v", d.Graph.Mind)
	}
	if d := Parse("---\nconfig:\n  mindmap:\n    colorBy: rainbow\n---\nmindmap\n  root\n"); d.Graph.Mind != nil {
		t.Errorf("an unknown mode: %+v", d.Graph.Mind)
	}
	// The writer leaves them alone.
	src := "---\nconfig:\n  mindmap:\n    colorBy: depth\n---\nmindmap\n  root\n    a\n"
	d = Parse(src)
	d.Graph.Mind = nil
	mmAdd(d, mmFind(d, "root"), "b", "")
	if out := writeAndCheck(t, d); out != src+"    b\n" {
		t.Errorf("got %q", out)
	}
}

// --- model ------------------------------------------------------------------------

func TestMindmap_ValidateAndClone(t *testing.T) {
	d := Parse("mindmap\n  root\n    a\n      b\n    c\n")
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	c := d.Clone()
	c.Graph.Nodes[1].Mind.Icon = "x"
	c.Graph.Nodes[1].Classes = append(c.Graph.Nodes[1].Classes, "hot")
	c.Graph.Mind = &diagram.MindSettings{ColorBy: "depth"}
	if d.Graph.Nodes[1].Mind.Icon != "" || len(d.Graph.Nodes[1].Classes) != 0 || d.Graph.Mind != nil {
		t.Errorf("clone shares state with the original")
	}
	d2 := Parse("---\nconfig:\n  mindmap:\n    padding: 4\n---\nmindmap\n  root\n")
	c2 := d2.Clone()
	*c2.Graph.Mind.Padding = 99
	if *d2.Graph.Mind.Padding != 4 {
		t.Errorf("clone shares the settings' numbers")
	}
	for name, mut := range map[string]func(*diagram.Doc){
		"two roots":   func(d *diagram.Doc) { d.Graph.Edges = d.Graph.Edges[1:] },
		"two parents": func(d *diagram.Doc) { d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: "m2", To: "m3"}) },
		"a cycle": func(d *diagram.Doc) {
			d.Graph.Edges[0].From, d.Graph.Edges[0].To = "m1", "m0"
			d.Graph.Edges[1].From = "m2"
		},
		"a group":        func(d *diagram.Doc) { d.Graph.Groups = []*diagram.Group{{ID: "g"}} },
		"a self edge":    func(d *diagram.Doc) { d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: "m1", To: "m1"}) },
		"payload absent": func(d *diagram.Doc) { d.Graph = nil },
	} {
		bad := d.Clone()
		mut(bad)
		if bad.Validate() == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
	// An empty mindmap is fine.
	if err := Parse("mindmap\n").Validate(); err != nil {
		t.Errorf("empty: %v", err)
	}
}

// --- editing helpers --------------------------------------------------------------

func mmFind(d *diagram.Doc, label string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.Label.Raw == label {
			return n
		}
	}
	panic("no node " + label)
}

var mmNext int

// mmAdd adds a child to parent, last among its children; shape is "" for none.
func mmAdd(d *diagram.Doc, parent *diagram.Node, label string, shape diagram.Shape) *diagram.Node {
	mmNext++
	n := &diagram.Node{ID: fmt.Sprintf("x%d", mmNext), Label: diagram.Text{Raw: label}, Shape: shape, Mind: &diagram.MindData{Ident: label}}
	d.Graph.Nodes = append(d.Graph.Nodes, n)
	d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: parent.ID, To: n.ID})
	return n
}

// mmRemove removes a node, its edges and every node below it.
func mmRemove(d *diagram.Doc, n *diagram.Node) {
	gone := map[string]bool{n.ID: true}
	for _, id := range diagram.MindTree(d.Graph).Order {
		if p := diagram.MindTree(d.Graph).Parent[id]; gone[p] {
			gone[id] = true
		}
	}
	var nodes []*diagram.Node
	for _, m := range d.Graph.Nodes {
		if !gone[m.ID] {
			nodes = append(nodes, m)
		}
	}
	var edges []*diagram.Edge
	for _, e := range d.Graph.Edges {
		if !gone[e.From] && !gone[e.To] {
			edges = append(edges, e)
		}
	}
	d.Graph.Nodes, d.Graph.Edges = nodes, edges
}

// mmMove makes n the index-th child of parent (past the last when index is
// large).
func mmMove(d *diagram.Doc, n, parent *diagram.Node, index int) {
	var moved *diagram.Edge
	var rest []*diagram.Edge
	for _, e := range d.Graph.Edges {
		if e.To == n.ID {
			moved = e
		} else {
			rest = append(rest, e)
		}
	}
	moved.From = parent.ID
	at, seen := len(rest), 0
	for i, e := range rest {
		if e.From == parent.ID {
			if seen == index {
				at = i
				break
			}
			seen++
		}
	}
	d.Graph.Edges = append(rest[:at], append([]*diagram.Edge{moved}, rest[at:]...)...)
}

// --- edits ------------------------------------------------------------------------

var mindEditCases = []editCase{
	{"label-changed", "basic", func(d *diagram.Doc) { mmFind(d, "Beta").Label.Raw = "Delta"; mmFind(d, "Delta").Mind.Ident = "Delta" },
		[]string{"Beta"}, []string{"Delta"}},
	{"label-bracketed", "basic", func(d *diagram.Doc) { mmFind(d, "First").Label.Raw = "First one" },
		[]string{"a1[First]"}, []string{"a1[First one]"}},
	{"label-needs-quotes", "basic", func(d *diagram.Doc) { mmFind(d, "Second").Label.Raw = "Second (2)" },
		[]string{"a2(Second)"}, []string{`a2("Second (2)")`}},
	{"label-same", "basic", func(d *diagram.Doc) { mmFind(d, "First").Label.Raw = "First" }, nil, nil},
	{"shape-changed", "basic", func(d *diagram.Doc) { mmFind(d, "First").Shape = diagram.ShapeCircle },
		[]string{"a1[First]"}, []string{"a1((First))"}},
	{"shape-added", "basic", func(d *diagram.Doc) { mmFind(d, "Alpha").Shape = diagram.ShapeHexagon },
		[]string{"Alpha"}, []string{"{{Alpha}}"}},
	{"shape-removed", "basic", func(d *diagram.Doc) { mmFind(d, "Second").Shape = "" },
		[]string{"a2(Second)"}, []string{"Second"}},
	{"shape-cloud", "basic", func(d *diagram.Doc) { mmFind(d, "Second").Shape = diagram.ShapeMindCloud },
		[]string{"a2(Second)"}, []string{"a2)Second("}},
	{"id-changed", "basic", func(d *diagram.Doc) { mmFind(d, "First").Mind.Ident = "first" },
		[]string{"a1[First]"}, []string{"first[First]"}},
	{"id-removed", "basic", func(d *diagram.Doc) { mmFind(d, "First").Mind.Ident = "" },
		[]string{"a1[First]"}, []string{"[First]"}},
	{"icon-added", "basic", func(d *diagram.Doc) { mmFind(d, "Alpha").Mind.Icon = "fa fa-star" },
		nil, []string{"::icon(fa fa-star)"}},
	{"icon-changed", "basic", func(d *diagram.Doc) { mmFind(d, "b1").Mind.Icon = "fa fa-pen" },
		[]string{"::icon(fa fa-book)"}, []string{"::icon(fa fa-pen)"}},
	{"icon-removed", "basic", func(d *diagram.Doc) { mmFind(d, "b1").Mind.Icon = "" },
		[]string{"::icon(fa fa-book)"}, nil},
	{"class-added", "basic", func(d *diagram.Doc) { mmFind(d, "Alpha").Classes = []string{"hot", "big"} },
		nil, []string{":::hot big"}},
	{"class-changed", "basic", func(d *diagram.Doc) { mmFind(d, "Gamma").Classes = []string{"cold"} },
		[]string{":::hot"}, []string{":::cold"}},
	{"class-removed", "basic", func(d *diagram.Doc) { mmFind(d, "Gamma").Classes = nil },
		[]string{":::hot"}, nil},
	{"child-added", "basic", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "Alpha"), "a3", "") },
		nil, []string{"a3"}},
	{"child-added-shaped", "basic", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "Alpha"), "a3", diagram.ShapeRound) },
		nil, []string{"(a3)"}},
	{"first-child-added", "basic", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "Gamma"), "g1", "") },
		nil, []string{"g1"}},
	{"sibling-added", "basic", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "Root"), "Delta", "") },
		nil, []string{"Delta"}},
	{"node-added-with-decorations", "basic", func(d *diagram.Doc) {
		n := mmAdd(d, mmFind(d, "Beta"), "b2", diagram.ShapeRect)
		n.Mind.Icon, n.Classes = "fa fa-x", []string{"warm"}
	}, nil, []string{"[b2]", "::icon(fa fa-x)", ":::warm"}},
	{"branch-removed", "basic", func(d *diagram.Doc) { mmRemove(d, mmFind(d, "Beta")) },
		[]string{"Beta", "b1", "::icon(fa fa-book)"}, nil},
	{"leaf-removed", "basic", func(d *diagram.Doc) { mmRemove(d, mmFind(d, "Second")) },
		[]string{"a2(Second)"}, nil},
	{"branch-moved-under-another", "basic", func(d *diagram.Doc) { mmMove(d, mmFind(d, "Alpha"), mmFind(d, "Gamma"), 0) },
		[]string{"Alpha", "a1[First]", "a2(Second)"}, []string{"Alpha", "a1[First]", "a2(Second)"}},
	{"branch-moved-before-a-sibling", "basic", func(d *diagram.Doc) { mmMove(d, mmFind(d, "Beta"), mmFind(d, "Root"), 0) }, nil, nil},
	{"branch-moved-to-the-end", "basic", func(d *diagram.Doc) { mmMove(d, mmFind(d, "Alpha"), mmFind(d, "Root"), 99) }, nil, nil},
	{"leaf-moved-up", "basic", func(d *diagram.Doc) { mmMove(d, mmFind(d, "First"), mmFind(d, "Root"), 99) },
		[]string{"a1[First]"}, []string{"a1[First]"}},
	{"branch-moved-and-relabelled", "basic", func(d *diagram.Doc) {
		mmMove(d, mmFind(d, "Beta"), mmFind(d, "Alpha"), 0)
		mmFind(d, "b1").Label.Raw = "B-one"
		mmFind(d, "B-one").Mind.Ident = "B-one"
	}, []string{"Beta", "b1", "::icon(fa fa-book)"}, []string{"Beta", "B-one", "::icon(fa fa-book)"}},
	{"tabs-child-added", "tabs", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "A"), "B2", "") },
		nil, []string{"B2"}},
	{"tabs-first-child-added", "tabs", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "C"), "C1", "") },
		nil, []string{"C1"}},
	{"tabs-branch-moved", "tabs", func(d *diagram.Doc) { mmMove(d, mmFind(d, "B"), mmFind(d, "C"), 0) }, nil, nil},
	{"uneven-sibling-added", "uneven", func(d *diagram.Doc) { mmAdd(d, mmFind(d, "A"), "D", "") },
		nil, []string{"D"}},
	{"uneven-branch-moved", "uneven", func(d *diagram.Doc) { mmMove(d, mmFind(d, "B"), mmFind(d, "Root"), 99) },
		[]string{"B"}, []string{"B"}},
	{"comment-kept-when-label-changes", "mixed", func(d *diagram.Doc) { mmFind(d, "a").Label.Raw = "b" },
		[]string{"a(a) %% keep"}, []string{"a(b) %% keep"}},
	{"markdown-label-changed", "mixed", func(d *diagram.Doc) { mmFind(d, "**bold** text").Label.Raw = "*soft* text" },
		[]string{"b[\"`**bold** text`\"]"}, []string{"b[\"`*soft* text`\"]"}},
	{"markdown-made-plain", "mixed", func(d *diagram.Doc) { mmFind(d, "**bold** text").Label = diagram.Text{Raw: "plain"} },
		[]string{"b[\"`**bold** text`\"]"}, []string{"b[plain]"}},
	{"bang-relabelled", "mixed", func(d *diagram.Doc) { mmFind(d, "Bang").Label.Raw = "Boom" },
		[]string{"c))Bang(("}, []string{"c))Boom(("}},
}

func TestEdit_Mindmap(t *testing.T)              { runEditCases(t, "mindmap", mindEditCases) }
func TestEdit_MindmapStableAndCRLF(t *testing.T) { runEditStable(t, "mindmap", mindEditCases) }

// An edit that does not touch a line leaves it as it was, wherever the edit is
// in the text, with a line break missing at the end or the lines ending as the
// document's do.
func TestEdit_MindmapNoFinalNewline(t *testing.T) {
	src := "mindmap\n  root\n    a\n    b"
	for name, edit := range map[string]func(d *diagram.Doc){
		"the last label": func(d *diagram.Doc) { mmFind(d, "b").Label.Raw = "z" },
		"a new child":    func(d *diagram.Doc) { mmAdd(d, mmFind(d, "b"), "c", "") },
		"a new sibling":  func(d *diagram.Doc) { mmAdd(d, mmFind(d, "root"), "c", "") },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "mindmap\n  root\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_MindmapRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "mindmap", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 2 {
		t.Fatalf("raw statements %q", raws)
	}
	for name, edit := range map[string]func(d *diagram.Doc){
		"a label":    func(d *diagram.Doc) { mmFind(d, "b").Label.Raw = "bee" },
		"a child":    func(d *diagram.Doc) { mmAdd(d, mmFind(d, "a"), "z", "") },
		"a removal":  func(d *diagram.Doc) { mmRemove(d, mmFind(d, "a")) },
		"a movement": func(d *diagram.Doc) { mmMove(d, mmFind(d, "b"), mmFind(d, "a"), 0) },
	} {
		d := Parse(src)
		edit(d)
		out, fell := write(d)
		if fell {
			t.Errorf("%s: fell back:\n%s", name, out)
		}
		for _, r := range raws {
			if !strings.Contains(out, strings.TrimSpace(r)) {
				t.Errorf("%s: raw statement %q is gone:\n%s", name, r, out)
			}
		}
	}
	// A document written canonically keeps them too.
	d := Parse(src)
	mmMove(d, mmFind(d, "b"), mmFind(d, "a"), 0)
	out := canonical(d, kindWriters[diagram.KindMindmap])
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("canonical text lost raw statement %q:\n%s", r, out)
		}
	}
}

// Only lines move, and only their indentation changes: a moved branch is the same
// text, line for line.
func TestEdit_MindmapMoveKeepsLines(t *testing.T) {
	src := "mindmap\n  root\n    a(a) %% one\n      a1[x\n         y]\n      ::icon(i)\n    b\n    %% between\n    c\n      :::hot\n"
	d := Parse(src)
	mmMove(d, mmFind(d, "a"), mmFind(d, "c"), 0)
	out := writeAndCheck(t, d)
	want := "mindmap\n  root\n    b\n    %% between\n    c\n      :::hot\n      a(a) %% one\n        a1[x\n         y]\n        ::icon(i)\n"
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
}

// A document written from code reads back as the same model.
func TestWrite_MindmapCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindMindmap, Graph: &diagram.GraphData{}}
	add := func(id string, parent string, l diagram.Text, shape diagram.Shape, icon string, classes ...string) {
		d.Graph.Nodes = append(d.Graph.Nodes, &diagram.Node{ID: id, Label: l, Shape: shape, Classes: classes, Mind: &diagram.MindData{Ident: l.Raw, Icon: icon}})
		if parent != "" {
			d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: parent, To: id})
		}
	}
	add("r", "", diagram.Text{Raw: "Root"}, diagram.ShapeCircle, "")
	add("a", "r", diagram.Text{Raw: "Plain words"}, "", "fa fa-book", "hot")
	add("b", "r", diagram.Text{Raw: "With (brackets) in it"}, diagram.ShapeRound, "")
	add("c", "b", diagram.Text{Raw: "**bold**\nsecond line", Markdown: true}, diagram.ShapeRect, "")
	add("d", "b", diagram.Text{Raw: "Bang"}, diagram.ShapeMindBang, "")
	add("e", "d", diagram.Text{Raw: "Cloud"}, diagram.ShapeMindCloud, "")
	add("f", "r", diagram.Text{Raw: "Hex"}, diagram.ShapeHexagon, "", "x", "y")
	out := (codec{}).Write(d)
	re := mustParse(t, out)
	if len(re.Raw) != 0 {
		t.Fatalf("raw %q in\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[diagram.KindMindmap], d, out) {
		t.Errorf("does not read back:\n%s\n%s", out, sigDiff(mindSignature(d), mindSignature(re)))
	}
	if !strings.HasPrefix(out, "mindmap\n  ((Root))\n    Plain words\n    ::icon(fa fa-book)\n    :::hot\n") {
		t.Errorf("canonical text:\n%s", out)
	}
	if got := (codec{}).Write(&diagram.Doc{Kind: diagram.KindMindmap, Graph: &diagram.GraphData{}}); got != "mindmap\n" {
		t.Errorf("an empty mindmap is %q", got)
	}
}

// --- mutations --------------------------------------------------------------------

var mindMutLabels = []string{"Plain words", "Two  spaces", "Check (it) now", "a <br> b", "Quote # and ; semicolon", "unicode café", "x", "1", "end of line", "pipe | inside", "[brackets]", "{braces}", "colon: here", "a-b", "--", "100%"}

var mindMutShapes = []diagram.Shape{"", diagram.ShapeRect, diagram.ShapeRound, diagram.ShapeCircle, diagram.ShapeMindCloud, diagram.ShapeMindBang, diagram.ShapeHexagon}

// mindMutate applies one random model edit that the format can say: a node with
// no shape cannot hold a bracket in its text, so such a node is given a shape.
func mindMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
	tr := func() diagram.MindTreeView { return diagram.MindTree(g) }
	pick := func() *diagram.Node {
		if len(g.Nodes) == 0 {
			return nil
		}
		return g.Nodes[r.Intn(len(g.Nodes))]
	}
	safe := func() string { return mindMutLabels[r.Intn(len(mindMutLabels))] }
	defer func() {
		for _, n := range g.Nodes {
			if n.Shape == "" && !mindBareOK(n.Label) {
				n.Shape = diagram.ShapeRect
			}
		}
	}()
	switch r.Intn(11) {
	case 0, 1:
		if n := pick(); n != nil {
			n.Label = diagram.Text{Raw: safe()}
			n.Mind.Ident = n.Label.Raw
			return "label " + n.ID
		}
	case 2:
		if n := pick(); n != nil {
			n.Shape = mindMutShapes[r.Intn(len(mindMutShapes))]
			return "shape " + n.ID
		}
	case 3, 4:
		if n := pick(); n != nil {
			*next++
			label := fmt.Sprintf("%s %d", safe(), *next)
			c := mmAdd(d, n, label, mindMutShapes[r.Intn(len(mindMutShapes))])
			if r.Intn(3) == 0 {
				c.Mind.Icon = "fa fa-x"
			}
			if r.Intn(3) == 0 {
				c.Classes = []string{"mx"}
			}
			return "add under " + n.ID
		}
	case 5:
		if n := pick(); n != nil && n != g.Nodes[0] {
			mmRemove(d, n)
			return "remove " + n.ID
		}
	case 6, 7:
		// Move a branch under a node that is not inside it.
		if n, p := pick(), pick(); n != nil && n != g.Nodes[0] {
			for q := p.ID; q != ""; q = tr().Parent[q] {
				if q == n.ID {
					return "nothing"
				}
			}
			mmMove(d, n, p, r.Intn(4))
			return "move " + n.ID + " under " + p.ID
		}
	case 8:
		if n := pick(); n != nil {
			n.Mind.Icon = []string{"", "fa fa-book", "mdi:fire"}[r.Intn(3)]
			return "icon " + n.ID
		}
	case 9:
		if n := pick(); n != nil {
			n.Classes = [][]string{nil, {"hot"}, {"a", "b"}}[r.Intn(3)]
			return "classes " + n.ID
		}
	default:
		if n := pick(); n != nil && n.Label.Raw != "" {
			n.Label = diagram.Text{Raw: safe(), Markdown: r.Intn(4) == 0}
			n.Mind.Ident = n.Label.Raw
			if n.Shape == "" && n.Label.Markdown {
				n.Shape = diagram.ShapeRect
			}
			return "markdown " + n.ID
		}
	}
	return "nothing"
}

func TestMutation_MindmapNeverBreaksSource(t *testing.T) {
	for _, dir := range mindCorpusDirs {
		runMutation(t, dir, diagram.KindMindmap, mindMutate)
	}
}

// FuzzMindmap: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzMindmap(f *testing.F) {
	addFuzzCorpus(f, mindCorpusDirs...)
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindMindmap, src)
	})
}
