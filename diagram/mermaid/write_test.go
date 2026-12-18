package mermaid

import (
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

var update = flag.Bool("update", false, "rewrite the golden *.edited.mmd files")

func node(d *diagram.Doc, id string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			return n
		}
	}
	panic("no node " + id)
}

func edgeBetween(d *diagram.Doc, from, to string) *diagram.Edge {
	for _, e := range d.Graph.Edges {
		if e.From == from && e.To == to {
			return e
		}
	}
	panic("no edge " + from + ">" + to)
}

func group(d *diagram.Doc, id string) *diagram.Group {
	for _, g := range d.Graph.Groups {
		if g.ID == id {
			return g
		}
	}
	panic("no group " + id)
}

func removeNode(d *diagram.Doc, id string) {
	g := d.Graph
	for i, n := range g.Nodes {
		if n.ID == id {
			g.Nodes = append(g.Nodes[:i], g.Nodes[i+1:]...)
			break
		}
	}
	keep := g.Edges[:0]
	for _, e := range g.Edges {
		if e.From != id && e.To != id {
			keep = append(keep, e)
		}
	}
	g.Edges = keep
}

func removeEdge(d *diagram.Doc, from, to string) {
	g := d.Graph
	for i, e := range g.Edges {
		if e.From == from && e.To == to {
			g.Edges = append(g.Edges[:i], g.Edges[i+1:]...)
			return
		}
	}
	panic("no edge")
}

func addNode(d *diagram.Doc, id, label, grp string) *diagram.Node {
	n := &diagram.Node{ID: id, Label: diagram.Text{Raw: label}, Group: grp}
	d.Graph.Nodes = append(d.Graph.Nodes, n)
	return n
}

func addEdge(d *diagram.Doc, from, to string) *diagram.Edge {
	e := &diagram.Edge{From: from, To: to, MinLen: 1, ToMarker: diagram.MarkerArrow}
	d.Graph.Edges = append(d.Graph.Edges, e)
	return e
}

func setStyle(s string) diagram.Style { return diagram.ParseStyle(s) }

// editCase is one edit of one corpus file, its golden result, and the lines
// the edit is allowed to touch (trimmed): everything else must come back
// untouched.
type editCase struct {
	name, input string
	edit        func(d *diagram.Doc)
	removed     []string
	added       []string
}

var editCases = []editCase{
	{"label", "label", func(d *diagram.Doc) { node(d, "A").Label.Raw = "Begin" },
		[]string{"A[Start here] --> B[Middle]"}, []string{"A[Begin] --> B[Middle]"}},
	{"shape", "label", func(d *diagram.Doc) { node(d, "C").Shape = diagram.ShapeHexagon },
		[]string{"B --> C{Choice}"}, []string{"B --> C{{Choice}}"}},
	{"label-needs-quotes", "label", func(d *diagram.Doc) { node(d, "D").Label.Raw = "Done (really)" },
		[]string{"C -->|yes| D[Done]"}, []string{`C -->|yes| D["Done (really)"]`}},
	{"edge-label-added", "label", func(d *diagram.Doc) { edgeBetween(d, "A", "B").Label.Raw = "go" },
		[]string{"A[Start here] --> B[Middle]"}, []string{"A[Start here] -->|go| B[Middle]"}},
	{"edge-label-removed", "label", func(d *diagram.Doc) { edgeBetween(d, "C", "D").Label.Raw = "" },
		[]string{"C -->|yes| D[Done]"}, []string{"C --> D[Done]"}},
	{"edge-line", "label", func(d *diagram.Doc) { edgeBetween(d, "C", "A").Line = diagram.LineDotted },
		[]string{"C -->|no| A"}, []string{"C -.->|no| A"}},
	{"edge-added", "label", func(d *diagram.Doc) { addEdge(d, "A", "D") },
		nil, []string{"A --> D"}},
	{"edge-removed", "label", func(d *diagram.Doc) { removeEdge(d, "C", "A") },
		[]string{"C -->|no| A"}, nil},
	{"node-added", "label", func(d *diagram.Doc) { addNode(d, "E", "Extra", "") },
		nil, []string{"E[Extra]"}},
	{"node-added-bare", "label", func(d *diagram.Doc) { addNode(d, "E", "E", "") },
		nil, []string{"E"}},
	{"node-removed", "label", func(d *diagram.Doc) { removeNode(d, "D") },
		[]string{"C -->|yes| D[Done]"}, nil},
	{"header-direction", "label", func(d *diagram.Doc) { d.Direction = diagram.DirLR },
		[]string{"flowchart TD"}, []string{"flowchart LR"}},
	{"nested-node-added", "nested", func(d *diagram.Doc) { addNode(d, "E", "Five", "inner") },
		nil, []string{"E[Five]"}},
	{"nested-node-added-outer", "nested", func(d *diagram.Doc) { addNode(d, "E", "Five", "outer") },
		nil, []string{"E[Five]"}},
	{"nested-node-added-top", "nested", func(d *diagram.Doc) { addNode(d, "E", "Five", "") },
		nil, []string{"E[Five]"}},
	{"group-label", "nested", func(d *diagram.Doc) { group(d, "outer").Label.Raw = "Renamed" },
		[]string{"subgraph outer [Outer group]"}, []string{"subgraph outer[Renamed]"}},
	{"group-direction", "nested", func(d *diagram.Doc) { group(d, "outer").Direction = diagram.DirRL },
		[]string{"direction TB"}, []string{"direction RL"}},
	{"group-direction-cleared", "nested", func(d *diagram.Doc) { group(d, "outer").Direction = diagram.DirUnset },
		[]string{"direction TB"}, nil},
	{"group-direction-added", "nested", func(d *diagram.Doc) { group(d, "inner").Direction = diagram.DirLR },
		nil, []string{"direction LR"}},
	{"group-added", "nested", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "extra", Parent: "outer", Label: diagram.Text{Raw: "Extra stuff"}})
		addNode(d, "X", "Ex", "extra")
	}, nil, []string{"subgraph extra[Extra stuff]", "X[Ex]", "end"}},
	{"group-removed", "nested", func(d *diagram.Doc) {
		g := d.Graph
		for i, x := range g.Groups {
			if x.ID == "inner" {
				g.Groups = append(g.Groups[:i], g.Groups[i+1:]...)
				break
			}
		}
		node(d, "C").Group = "outer"
	}, []string{"subgraph inner [Inner group]", "end"}, nil},
	{"node-moved-in", "nested", func(d *diagram.Doc) { node(d, "D").Group = "inner" },
		nil, []string{"D[Four]"}},
	{"node-moved-out", "nested", func(d *diagram.Doc) { node(d, "C").Group = "" },
		[]string{"C[Three]"}, []string{"C[Three]"}},
	{"node-moved-sibling", "nested", func(d *diagram.Doc) { node(d, "B").Group = "inner" },
		[]string{"A[One] --> B[Two]"}, []string{"A[One]", "B[Two]", "A --> B"}},
	{"chain-edge-removed", "chain", func(d *diagram.Doc) { removeEdge(d, "B", "C") },
		[]string{"A[One] --> B[Two] --> C[Three]"}, []string{"A[One] --> B[Two]", "C[Three]"}},
	{"chain-label-changed", "chain", func(d *diagram.Doc) { node(d, "B").Label.Raw = "Mid" },
		[]string{"A[One] --> B[Two] --> C[Three]"}, []string{"A[One] --> B[Mid] --> C[Three]"}},
	{"chain-edge-styled-alone", "chain", func(d *diagram.Doc) { edgeBetween(d, "B", "C").Line = diagram.LineThick },
		[]string{"A[One] --> B[Two] --> C[Three]"}, []string{"A[One] --> B[Two] ==> C[Three]"}},
	{"chain-product-one-edge-removed", "chain", func(d *diagram.Doc) { removeEdge(d, "E", "G") },
		[]string{"E & F --> G"}, []string{"F --> G", "E"}},
	{"chain-product-node-removed", "chain", func(d *diagram.Doc) { removeNode(d, "F") },
		[]string{"E & F --> G"}, []string{"E --> G"}},
	{"class-added", "styles", func(d *diagram.Doc) { n := node(d, "B"); n.Classes = append(n.Classes, "hot") },
		nil, []string{"class B hot"}},
	{"class-removed-inline", "styles", func(d *diagram.Doc) { node(d, "A").Classes = nil },
		[]string{"A[One]:::hot --> B[Two]"}, []string{"A[One] --> B[Two]"}},
	{"class-removed-statement", "styles", func(d *diagram.Doc) { node(d, "B").Classes = nil },
		[]string{"class B cold"}, nil},
	{"class-replaced", "styles", func(d *diagram.Doc) { node(d, "B").Classes = []string{"hot"} },
		[]string{"class B cold"}, []string{"class B hot"}},
	{"classdef-changed", "styles", func(d *diagram.Doc) { d.Classes["hot"].Style = setStyle("fill:#f00,stroke:#333") },
		[]string{"classDef hot fill:#f96,stroke:#333"}, []string{"classDef hot fill:#f00,stroke:#333"}},
	{"classdef-added", "styles", func(d *diagram.Doc) {
		d.Classes["warn"] = &diagram.ClassDef{Name: "warn", Style: setStyle("fill:#ff0")}
		d.ClassOrder = append(d.ClassOrder, "warn")
	}, nil, []string{"classDef warn fill:#ff0"}},
	{"classdef-removed", "styles", func(d *diagram.Doc) {
		delete(d.Classes, "cold")
		d.ClassOrder = []string{"hot"}
		node(d, "B").Classes = nil
	}, []string{"classDef cold fill:#9cf", "class B cold"}, nil},
	{"style-changed", "styles", func(d *diagram.Doc) { node(d, "A").Style = setStyle("stroke-width:6px") },
		[]string{"style A stroke-width:4px"}, []string{"style A stroke-width:6px"}},
	{"style-added", "styles", func(d *diagram.Doc) { node(d, "B").Style = setStyle("fill:#fff,stroke:#000") },
		nil, []string{"style B fill:#fff,stroke:#000"}},
	{"style-appended", "styles", func(d *diagram.Doc) { node(d, "A").Style = setStyle("stroke-width:4px,fill:#eee") },
		nil, []string{"style A fill:#eee"}},
	{"style-removed", "styles", func(d *diagram.Doc) { node(d, "A").Style = diagram.Style{} },
		[]string{"style A stroke-width:4px"}, nil},
	{"link-changed", "styles", func(d *diagram.Doc) { node(d, "B").Link.Href = "https://example.com/other" },
		[]string{`click B href "https://example.com/b" "Open B" _blank`}, []string{`click B href "https://example.com/other" "Open B" _blank`}},
	{"link-removed", "styles", func(d *diagram.Doc) { node(d, "B").Link = nil; node(d, "B").Tooltip = "" },
		[]string{`click B href "https://example.com/b" "Open B" _blank`}, nil},
	{"link-added", "styles", func(d *diagram.Doc) { node(d, "A").Link = &diagram.NodeLink{Href: "https://example.com/a"} },
		nil, []string{`click A href "https://example.com/a"`}},
	{"linkstyle-edge-removed", "linkstyle", func(d *diagram.Doc) { removeEdge(d, "B", "C") },
		[]string{"B --> C", "linkStyle 1,3 stroke:blue,stroke-width:2px"}, []string{"linkStyle 2 stroke:blue,stroke-width:2px"}},
	{"linkstyle-first-edge-removed", "linkstyle", func(d *diagram.Doc) { removeEdge(d, "A", "B") },
		[]string{"A --> B", "linkStyle 0 stroke:red", "linkStyle 1,3 stroke:blue,stroke-width:2px"}, []string{"A", "linkStyle 0,2 stroke:blue,stroke-width:2px"}},
	{"linkstyle-style-changed", "linkstyle", func(d *diagram.Doc) { edgeBetween(d, "A", "B").Style = setStyle("stroke:green") },
		[]string{"linkStyle 0 stroke:red"}, []string{"linkStyle 0 stroke:green"}},
	{"linkstyle-style-added", "linkstyle", func(d *diagram.Doc) { edgeBetween(d, "C", "D").Style = setStyle("stroke:green") },
		nil, []string{"linkStyle 2 stroke:green"}},
	{"linkstyle-style-cleared", "linkstyle", func(d *diagram.Doc) { edgeBetween(d, "B", "C").Style = diagram.Style{} },
		[]string{"linkStyle 1,3 stroke:blue,stroke-width:2px"}, []string{"linkStyle 3 stroke:blue,stroke-width:2px"}},
	{"linkstyle-edge-added-styled", "linkstyle", func(d *diagram.Doc) {
		e := addEdge(d, "A", "E")
		e.Style = setStyle("stroke:purple")
	}, nil, []string{"A --> E", "linkStyle 4 stroke:purple"}},
	{"positions-changed", "positions", func(d *diagram.Doc) {
		node(d, "A").Pos = &diagram.Point{X: 11, Y: 21}
		node(d, "C").Pos = &diagram.Point{X: 5, Y: 6}
		node(d, "B").Pos = nil
	}, []string{"%% glimmer: pos A 10,20", "%% glimmer: pos B 30,40", "%% glimmer: pos GONE 1,1"},
		[]string{"%% glimmer: pos A 11,21", "%% glimmer: pos C 5,6"}},
	{"positions-cleared", "positions", func(d *diagram.Doc) {
		for _, n := range d.Graph.Nodes {
			n.Pos = nil
		}
	}, []string{"%% glimmer: pos A 10,20", "%% glimmer: pos B 30,40", "%% glimmer: pos GONE 1,1"}, nil},
	{"positions-unrelated-edit-keeps-stale", "positions", func(d *diagram.Doc) { node(d, "A").Label.Raw = "First" },
		[]string{"A --> B"}, []string{"A[First] --> B"}},
	{"positions-node-removed", "positions", func(d *diagram.Doc) { removeNode(d, "B") },
		[]string{"A --> B", "B --> C", "%% glimmer: pos B 30,40", "%% glimmer: pos GONE 1,1"},
		[]string{"A", "C"}},
	{"positions-new-block", "nopositions", func(d *diagram.Doc) {
		node(d, "A").Pos = &diagram.Point{X: 1, Y: 2}
		node(d, "C").Pos = &diagram.Point{X: -3, Y: 4}
	}, nil, []string{"%% glimmer: pos A 1,2", "%% glimmer: pos C -3,4"}},
	{"positions-new-node-before-block", "positions", func(d *diagram.Doc) {
		n := addNode(d, "D", "D", "")
		n.Pos = &diagram.Point{X: 7, Y: 8}
	}, []string{"%% glimmer: pos GONE 1,1"}, []string{"D", "%% glimmer: pos D 7,8"}},
	{"semis-label", "semis", func(d *diagram.Doc) { node(d, "C").Label.Raw = "cc" },
		[]string{"A[a] --> B[b]; B --> C[c];"}, []string{"A[a] --> B[b]; B --> C[cc];"}},
	{"semis-direction", "semis", func(d *diagram.Doc) { d.Direction = diagram.DirTB },
		[]string{"graph LR;"}, []string{"graph TD;"}},
	{"semis-edge-removed", "semis", func(d *diagram.Doc) { removeEdge(d, "B", "C") },
		[]string{"A[a] --> B[b]; B --> C[c];"}, []string{"A[a] --> B[b]; C[c];"}},
	{"acc-title", "shapedata", func(d *diagram.Doc) { d.AccTitle = "Pipeline" },
		[]string{"accTitle: Pipeline overview"}, []string{"accTitle: Pipeline"}},
	{"data-label", "shapedata", func(d *diagram.Doc) { node(d, "A").Label.Raw = "Check that" },
		[]string{`A@{ shape: diamond, label: "Check it" }`}, []string{`A@{ shape: diamond, label: "Check that" }`}},
	{"data-shape", "shapedata", func(d *diagram.Doc) { node(d, "A").Shape = diagram.ShapeHexagon },
		[]string{`A@{ shape: diamond, label: "Check it" }`}, []string{`A@{ shape: hex, label: "Check it" }`}},
	{"data-quoted-label", "shapedata", func(d *diagram.Doc) { node(d, "B").Label.Raw = "Other (label)" },
		[]string{`B["Quoted label"] --> A`}, []string{`B["Other (label)"] --> A`}},
	{"edge-id-edge-retargeted", "shapedata", func(d *diagram.Doc) { edgeBetween(d, "A", "C").MinLen = 2 },
		[]string{"A e1@--> C"}, []string{"A e1@---> C"}},
}

func lineMultiset(s string) map[string]int {
	m := map[string]int{}
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		m[l]++
	}
	return m
}

// lineDiff returns the lines of a not in b and of b not in a, trimmed and sorted.
func lineDiff(a, b string) (removed, added []string) {
	ma, mb := lineMultiset(a), lineMultiset(b)
	for l, n := range ma {
		for i := 0; i < n-mb[l]; i++ {
			removed = append(removed, strings.TrimSpace(l))
		}
	}
	for l, n := range mb {
		for i := 0; i < n-ma[l]; i++ {
			added = append(added, strings.TrimSpace(l))
		}
	}
	sort.Strings(removed)
	sort.Strings(added)
	return
}

func sorted(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// writeAndCheck writes the edited document and holds the result to the
// contract: no fall-back to canonical text, and a parse of it reads back as
// the edited model.
func writeAndCheck(t *testing.T, d *diagram.Doc) string {
	t.Helper()
	out, fell := write(d)
	if fell {
		t.Errorf("write fell back to canonical text; output:\n%s", out)
	}
	re := Parse(out)
	if err := re.Source.Check(); err != nil {
		t.Errorf("source map of the output: %v", err)
	}
	if err := re.Validate(); err != nil {
		t.Errorf("Validate of the output: %v", err)
	}
	if !sameModel(kindWriters[d.Kind], d, out) {
		t.Errorf("output does not read back as the edited model:\n%s", out)
	}
	return out
}

func TestEdit_Flowchart(t *testing.T) {
	for _, c := range editCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "flowchart")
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

// Every corpus file written untouched is the text it came from, in its own
// form, with CRLF line ends, and without the final line break, through the
// registered codec.
func TestRoundTrip_Corpus(t *testing.T) {
	c, ok := diagram.Lookup("mermaid")
	if !ok {
		t.Fatal("mermaid codec is not registered")
	}
	n := 0
	for _, dir := range []string{"wiki", "mermaid-12.4.1/flowchart", "mermaid-12.4.1/state", "mermaid-12.4.1/sequence"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			for name, text := range map[string]string{
				"as is":         src,
				"CRLF":          strings.ReplaceAll(src, "\n", "\r\n"),
				"no final EOL":  strings.TrimRight(src, "\r\n"),
				"lone CR":       strings.ReplaceAll(src, "\n", "\r"),
				"leading blank": "\n  \n" + src,
			} {
				if got := c.Write(c.Parse(text)); got != text {
					t.Errorf("%s (%s): Write(Parse(s)) differs from s", f, name)
				}
			}
			n++
		}
	}
	if n < 500 {
		t.Errorf("only %d corpus files", n)
	}
}

// A document written from code, with no source, writes canonical text that
// reads back as the same model.
func TestWrite_CanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{
		Kind: diagram.KindFlowchart, Direction: diagram.DirLR, Title: "Demo: one",
		AccTitle: "Accessible", Graph: &diagram.GraphData{},
	}
	d.Graph.Groups = []*diagram.Group{
		{ID: "g1", Label: diagram.Text{Raw: "First group"}, Direction: diagram.DirTB},
		{ID: "g2", Parent: "g1", Label: diagram.Text{Raw: "g2"}},
	}
	for _, n := range []*diagram.Node{
		{ID: "A", Label: diagram.Text{Raw: "Start"}, Shape: diagram.ShapeStadium, Group: "g1", Classes: []string{"hot"}, Pos: &diagram.Point{X: 5, Y: 6}},
		{ID: "B", Label: diagram.Text{Raw: "Check (it)"}, Shape: diagram.ShapeDiamond, Group: "g2", Style: setStyle("fill:#fff,stroke:#000"),
			Link: &diagram.NodeLink{Href: "https://example.com", Target: "_blank"}, Tooltip: "tip"},
		{ID: "C", Label: diagram.Text{Raw: "C"}},
		{ID: "D", Label: diagram.Text{Raw: "Bold", Markdown: true}, Shape: diagram.ShapeNote},
	} {
		d.Graph.Nodes = append(d.Graph.Nodes, n)
	}
	d.Graph.Edges = []*diagram.Edge{
		{From: "A", To: "B", MinLen: 1, ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: "yes"}, Style: setStyle("stroke:red")},
		{From: "B", To: "C", MinLen: 2, Line: diagram.LineDotted, ToMarker: diagram.MarkerArrow, FromMarker: diagram.MarkerArrow},
		{From: "C", To: "D", MinLen: 1, Line: diagram.LineThick, ToMarker: diagram.MarkerCross, ID: "e9", Classes: []string{"hot"}},
		{From: "D", To: "A", MinLen: 1},
	}
	d.Classes = map[string]*diagram.ClassDef{"hot": {Name: "hot", Style: setStyle("fill:#f96")}}
	d.ClassOrder = []string{"hot"}
	d.Extras = d.Extras.Set("mermaid", "linkstyle-default", "stroke:#999")

	out, fell := write(d)
	if fell {
		t.Fatal("canonical writing reports a fall-back")
	}
	re := Parse(out)
	if err := re.Validate(); err != nil {
		t.Fatalf("Validate: %v\n%s", err, out)
	}
	if len(re.Raw) != 0 {
		t.Errorf("canonical text has raw statements %q:\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[d.Kind], d, out) {
		t.Errorf("canonical text does not read back as the model:\n%s\n%v\n%v", out, kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(re))
	}
	if re.Title != "Demo: one" {
		t.Errorf("title %q", re.Title)
	}
	if again, _ := write(re); again != out {
		t.Errorf("writing the reparsed text again changes it:\n%s\n--- then\n%s", out, again)
	}
}

// Writing again the text a write produced changes nothing: the output is a
// fixed point, so an editor that saves twice does not drift.
func TestEdit_OutputIsStable(t *testing.T) {
	for _, c := range editCases {
		dir := filepath.Join("testdata", "edits", "flowchart")
		d := Parse(readFile(t, filepath.Join(dir, c.input+".mmd")))
		c.edit(d)
		out, _ := write(d)
		if again, _ := write(Parse(out)); again != out {
			t.Errorf("%s: writing the output again changes it:\n%s\n--- then\n%s", c.name, out, again)
		}
	}
}

// A document with CRLF line ends stays so: every line break the writer adds
// is a CRLF, and the edit changes the same lines as it does in an LF document.
func TestEdit_CRLF(t *testing.T) {
	for _, c := range editCases {
		dir := filepath.Join("testdata", "edits", "flowchart")
		lf := readFile(t, filepath.Join(dir, c.input+".mmd"))
		crlf := strings.ReplaceAll(lf, "\n", "\r\n")
		d := Parse(crlf)
		c.edit(d)
		out := writeAndCheck(t, d)
		if bare := strings.Count(out, "\n") - strings.Count(out, "\r\n"); bare != 0 {
			t.Errorf("%s: %d line breaks are not CRLF:\n%q", c.name, bare, out)
		}
		d = Parse(lf)
		c.edit(d)
		want, _ := write(d)
		if got := strings.ReplaceAll(out, "\r\n", "\n"); got != want {
			t.Errorf("%s: CRLF output differs from the LF one:\n%s\n--- LF\n%s", c.name, got, want)
		}
	}
}

// Without a final line break the document stays without one, whether the edit
// changes the last line, adds after it, or adds positions.
func TestEdit_NoFinalNewline(t *testing.T) {
	src := "flowchart TD\n    A --> B\n    B --> C"
	for name, edit := range map[string]func(d *diagram.Doc){
		"label of the last line": func(d *diagram.Doc) { node(d, "C").Label.Raw = "See" },
		"new node":               func(d *diagram.Doc) { addNode(d, "E", "Extra", "") },
		"new edge":               func(d *diagram.Doc) { addEdge(d, "A", "C") },
		"last edge removed":      func(d *diagram.Doc) { removeEdge(d, "B", "C") },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "flowchart TD\n    A --> B\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
	d := Parse(src)
	node(d, "A").Pos = &diagram.Point{X: 1, Y: 2}
	if out := writeAndCheck(t, d); !strings.HasSuffix(out, "%% glimmer: pos A 1,2\n") || !strings.HasPrefix(out, src+"\n") {
		t.Errorf("positions block: %q", out)
	}
}

// A statement the reader could not read is never dropped: not by an edit
// that splices around it, and not by the canonical fall-back.
func TestEdit_RawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "flowchart", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 2 {
		t.Fatalf("raw statements %q", raws)
	}
	check := func(name string, d *diagram.Doc, wantFell bool) {
		t.Helper()
		out, fell := write(d)
		if fell != wantFell {
			t.Errorf("%s: fell back = %v, want %v\n%s", name, fell, wantFell, out)
		}
		for _, r := range raws {
			if !strings.Contains(out, strings.TrimSpace(r)) {
				t.Errorf("%s: raw statement %q is gone:\n%s", name, r, out)
			}
		}
		if got := rawTexts(Parse(out)); len(got) != len(raws) {
			t.Errorf("%s: raw statements %q, want %q", name, got, raws)
		}
	}
	d := Parse(src)
	removeNode(d, "A")
	node(d, "C").Label.Raw = "See"
	addNode(d, "F", "Fresh", "g1")
	check("splice", d, false)

	d = Parse(src)
	group(d, "g2").Parent = ""
	check("fall-back", d, true)
}

// The writer does what the canonical form says for an element it has to write
// itself: quoting, shapes, arrows and ids.
func TestEmit_Canonical(t *testing.T) {
	for _, c := range []struct {
		e    diagram.Edge
		want string
	}{
		{diagram.Edge{MinLen: 1, ToMarker: diagram.MarkerArrow}, "-->"},
		{diagram.Edge{MinLen: 2, ToMarker: diagram.MarkerArrow}, "--->"},
		{diagram.Edge{MinLen: 1}, "---"},
		{diagram.Edge{MinLen: 1, Line: diagram.LineThick, ToMarker: diagram.MarkerArrow}, "==>"},
		{diagram.Edge{MinLen: 1, Line: diagram.LineThick}, "==="},
		{diagram.Edge{MinLen: 2, Line: diagram.LineDotted, ToMarker: diagram.MarkerArrow}, "-..->"},
		{diagram.Edge{MinLen: 1, Line: diagram.LineDotted}, "-.-"},
		{diagram.Edge{MinLen: 1, Line: diagram.LineInvisible}, "~~~"},
		{diagram.Edge{MinLen: 1, ToMarker: diagram.MarkerCross}, "--x"},
		{diagram.Edge{MinLen: 1, ToMarker: diagram.MarkerCircle, FromMarker: diagram.MarkerCircle}, "o--o"},
		{diagram.Edge{MinLen: 1, ToMarker: diagram.MarkerArrow, FromMarker: diagram.MarkerArrow}, "<-->"},
		{diagram.Edge{MinLen: 0, ToMarker: diagram.MarkerArrow}, "-->"},
	} {
		got := linkToken(&c.e)
		if got != c.want {
			t.Errorf("linkToken(%+v) = %q, want %q", c.e, got, c.want)
		}
		// The arrow reads back as the edge that made it.
		re := Parse("flowchart TD\nA " + got + " B\n")
		if len(re.Graph.Edges) != 1 {
			t.Errorf("%q does not read as one edge", got)
			continue
		}
		e := re.Graph.Edges[0]
		if linkToken(e) != got {
			t.Errorf("%q reads back as %q", got, linkToken(e))
		}
	}
	for label, want := range map[string]string{
		"Plain words": "Plain words", "a <br> b": `"a <br> b"`, `say "hi"`: `"say #quot;hi#quot;"`,
		"end": `"end"`, "(x)": `"(x)"`, "": `""`, " lead": `" lead"`, "a--b": `"a--b"`, "café": "café",
	} {
		if got := labelSrc(diagram.Text{Raw: label}); got != want {
			t.Errorf("labelSrc(%q) = %q, want %q", label, got, want)
		}
	}
	if got := labelSrc(diagram.Text{Raw: "**b**", Markdown: true}); got != "\"`**b**`\"" {
		t.Errorf("markdown label %q", got)
	}
	for _, c := range []struct{ in, indent, body, term string }{
		{"  A --> B\n", "  ", "A --> B", "\n"},
		{"\tA --> B ;", "\t", "A --> B", " ;"},
		{"A\r\n", "", "A", "\r\n"},
		{"A   \n", "", "A", "   \n"},
		{"A", "", "A", ""},
		{"A;", "", "A", ";"},
	} {
		i, b, tm := splitStmt(c.in)
		if i != c.indent || b != c.body || tm != c.term {
			t.Errorf("splitStmt(%q) = %q %q %q", c.in, i, b, tm)
		}
	}
}
