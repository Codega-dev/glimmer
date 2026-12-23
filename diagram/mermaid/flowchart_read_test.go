package mermaid

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func TestFlowchartRead_Header(t *testing.T) {
	cases := []struct {
		src  string
		dir  diagram.Direction
		word string
	}{
		{"graph TD\nA", diagram.DirTB, "graph"},
		{"graph TB;A", diagram.DirTB, "graph"},
		{"flowchart LR\nA", diagram.DirLR, "flowchart"},
		{"flowchart RL\nA", diagram.DirRL, "flowchart"},
		{"flowchart BT\nA", diagram.DirBT, "flowchart"},
		{"graph\nA", diagram.DirTB, "graph"},
		{"graph >;A-->B;", diagram.DirLR, "graph"},
		{"graph <;A-->B;", diagram.DirRL, "graph"},
		{"graph ^;A-->B;", diagram.DirBT, "graph"},
		{"graph v;A-->B;", diagram.DirTB, "graph"},
		{"graph BR\nA", diagram.DirUnset, "graph"},
		{"flowchart-elk TD\nA", diagram.DirTB, "flowchart-elk"},
	}
	for _, c := range cases {
		d := mustParse(t, c.src)
		if d.Kind != diagram.KindFlowchart || d.Direction != c.dir {
			t.Errorf("%q: kind %s direction %v, want flowchart %v", c.src, d.Kind, d.Direction, c.dir)
		}
		if kw, _ := d.Extras.Get("mermaid", "keyword"); kw != c.word {
			t.Errorf("%q: keyword %q, want %q", c.src, kw, c.word)
		}
		if len(d.Raw) != 0 {
			t.Errorf("%q: raw %v", c.src, rawTexts(d))
		}
	}
	if d := mustParse(t, "graph BR\nA"); d.Extras["mermaid"]["direction"] != "BR" {
		t.Error("an unknown direction word is kept in Extras")
	}
}

func TestFlowchartRead_VertexShapes(t *testing.T) {
	cases := []struct {
		src   string
		shape diagram.Shape
		label string
	}{
		{"A", "", "A"},
		{"A[text]", diagram.ShapeRect, "text"},
		{"A(text)", diagram.ShapeRound, "text"},
		{"A([text])", diagram.ShapeStadium, "text"},
		{"A[[text]]", diagram.ShapeSubroutine, "text"},
		{"A[(text)]", diagram.ShapeCylinder, "text"},
		{"A((text))", diagram.ShapeCircle, "text"},
		{"A(((text)))", diagram.ShapeDoubleCircle, "text"},
		{"A{text}", diagram.ShapeDiamond, "text"},
		{"A{{text}}", diagram.ShapeHexagon, "text"},
		{"A>text]", diagram.ShapeAsymmetric, "text"},
		{`A[/text/]`, diagram.ShapeLeanRight, "text"},
		{`A[\text\]`, diagram.ShapeLeanLeft, "text"},
		{`A[/text\]`, diagram.ShapeTrapezoid, "text"},
		{`A[\text/]`, diagram.ShapeTrapezoidAlt, "text"},
		{"A(-text-)", diagram.ShapeEllipse, "text"},
		{"A[|borders:lt|text]", diagram.ShapeRect, "text"},
		{`A["quoted [text]"]`, diagram.ShapeRect, "quoted [text]"},
		{"A[two words here]", diagram.ShapeRect, "two words here"},
		{"A[  spaced  ]", diagram.ShapeRect, "spaced"},
		{"A[a > b < c]", diagram.ShapeRect, "a > b < c"},
	}
	for _, c := range cases {
		d := mustParse(t, "flowchart TD\n"+c.src+"\n")
		if len(d.Raw) != 0 || len(d.Graph.Nodes) != 1 {
			t.Errorf("%q: raw %v nodes %v", c.src, rawTexts(d), nodeIDs(d))
			continue
		}
		n := d.Graph.Nodes[0]
		if n.Shape != c.shape || n.Label.Raw != c.label {
			t.Errorf("%q: shape %q label %q, want %q %q", c.src, n.Shape, n.Label.Raw, c.shape, c.label)
		}
	}
	d := mustParse(t, "flowchart TD\nA[|borders:lt|x]\n")
	if d.Graph.Nodes[0].Extras["mermaid"]["prop.borders"] != "lt" {
		t.Error("the [|field:value| props are kept in Extras")
	}
}

func TestFlowchartRead_Labels(t *testing.T) {
	d := mustParse(t, "flowchart TD\n"+
		"A[\"`**bold** and *it*`\"]\n"+
		"B[Line one<br/>line two]\n"+
		"C[Use #quot;q#quot; and #9829;]\n"+
		"D[\"two\nlines\"]\n"+
		"E[multi\nline]\n"+
		"F[x]-->|a #35; b|G\n")
	if n := nodeOf(t, d, "A"); !n.Label.Markdown || n.Label.Raw != "**bold** and *it*" {
		t.Errorf("markdown label = %+v", n.Label)
	}
	if n := nodeOf(t, d, "B"); n.Label.Markdown || n.Label.Raw != "Line one<br/>line two" {
		t.Errorf("html label = %+v", n.Label)
	}
	if n := nodeOf(t, d, "C"); n.Label.Raw != "Use #quot;q#quot; and #9829;" {
		t.Errorf("entity codes must survive as written: %q", n.Label.Raw)
	}
	if n := nodeOf(t, d, "D"); n.Label.Raw != "two\nlines" {
		t.Errorf("quoted multi-line label = %q", n.Label.Raw)
	}
	if n := nodeOf(t, d, "E"); n.Label.Raw != "multi\nline" {
		t.Errorf("bracketed multi-line label = %q", n.Label.Raw)
	}
	if e := d.Graph.Edges[0]; e.Label.Raw != "a #35; b" {
		t.Errorf("edge label = %q", e.Label.Raw)
	}
	if len(d.Raw) != 0 {
		t.Errorf("raw %v", rawTexts(d))
	}
	// The statement `;` inside a bracketed label does not end the statement.
	d = mustParse(t, "flowchart TD\nA[a;b]-->B\n")
	if nodeOf(t, d, "A").Label.Raw != "a;b" || len(d.Raw) != 0 {
		t.Errorf("a ; in a label: %q", nodeOf(t, d, "A").Label.Raw)
	}
}

func TestFlowchartRead_ShapeData(t *testing.T) {
	d := mustParse(t, "flowchart TD\n"+
		"A@{ shape: cyl, label: \"Store\" }\n"+
		"B@{ shape: doc }\n"+
		"C@{ shape: rounded, icon: \"fa:user\", w: 40, h: 20 }\n"+
		"D@{\n  shape: diam\n  label: 'Pick'\n}\n"+
		"E@{ label: \"md `x`\" }\n"+
		"F --> G\n"+
		"F e1@--> H\n"+
		"e1@{ animate: true, curve: linear }\n")
	if n := nodeOf(t, d, "A"); n.Shape != diagram.ShapeCylinder || n.Label.Raw != "Store" || n.Label.Markdown != true {
		t.Errorf("A = %+v", n)
	}
	if n := nodeOf(t, d, "B"); n.Shape != diagram.ShapeRect || n.Extras["mermaid"]["shape"] != "doc" {
		t.Errorf("an unmapped shape draws as a rectangle and keeps its name: %+v %v", n.Shape, n.Extras)
	}
	if n := nodeOf(t, d, "C"); n.Shape != diagram.ShapeRound || n.Extras["mermaid"]["icon"] != "fa:user" || n.Extras["mermaid"]["w"] != "40" {
		t.Errorf("C = %v %v", n.Shape, n.Extras)
	}
	if n := nodeOf(t, d, "D"); n.Shape != diagram.ShapeDiamond || n.Label.Raw != "Pick" {
		t.Errorf("block-style data: %+v", n)
	}
	if e := d.Graph.Edges[1]; e.ID != "e1" || e.Extras["mermaid"]["animate"] != "true" || e.Extras["mermaid"]["curve"] != "linear" {
		t.Errorf("edge data: %+v %v", e.ID, e.Extras)
	}
	if len(d.Raw) != 0 {
		t.Errorf("raw %v", rawTexts(d))
	}
	// Mermaid throws for these, so the statement is raw and changes nothing.
	for _, bad := range []string{"A@{ shape: nope }", "A@{ shape: Rect }", "A@{ shape: lean_left }", "A@{ label }x"} {
		d := mustParse(t, "flowchart TD\n"+bad+"\nB\n")
		if len(d.Raw) != 1 || len(d.Graph.Nodes) != 1 || d.Graph.Nodes[0].ID != "B" {
			t.Errorf("%q: raw %v nodes %v", bad, rawTexts(d), nodeIDs(d))
		}
	}
	// `shape:circle` with no space is one plain scalar: a key with no value.
	if d := mustParse(t, "flowchart TD\nA@{shape:circle}\n"); len(d.Raw) != 0 || d.Graph.Nodes[0].Shape != "" {
		t.Errorf("shape:circle: raw %v shape %q", rawTexts(d), d.Graph.Nodes[0].Shape)
	}
}

func TestFlowchartRead_Links(t *testing.T) {
	type want struct {
		line       diagram.LineKind
		from, to   diagram.Marker
		minLen     int
		label      string
		from2, to2 string
	}
	a, none := diagram.MarkerArrow, diagram.MarkerNone
	cases := []struct {
		src string
		w   want
	}{
		{"A-->B", want{diagram.LineSolid, none, a, 1, "", "A", "B"}},
		{"A---B", want{diagram.LineSolid, none, none, 1, "", "A", "B"}},
		{"A--->B", want{diagram.LineSolid, none, a, 2, "", "A", "B"}},
		{"A ---- B", want{diagram.LineSolid, none, none, 2, "", "A", "B"}},
		{"A-.->B", want{diagram.LineDotted, none, a, 1, "", "A", "B"}},
		{"A-..->B", want{diagram.LineDotted, none, a, 2, "", "A", "B"}},
		{"A-.-B", want{diagram.LineDotted, none, none, 1, "", "A", "B"}},
		{"A==>B", want{diagram.LineThick, none, a, 1, "", "A", "B"}},
		{"A===>B", want{diagram.LineThick, none, a, 2, "", "A", "B"}},
		{"A===B", want{diagram.LineThick, none, none, 1, "", "A", "B"}},
		{"A====B", want{diagram.LineThick, none, none, 2, "", "A", "B"}},
		{"A~~~B", want{diagram.LineInvisible, none, none, 1, "", "A", "B"}},
		{"A --x B", want{diagram.LineSolid, none, diagram.MarkerCross, 1, "", "A", "B"}},
		{"A --o B", want{diagram.LineSolid, none, diagram.MarkerCircle, 1, "", "A", "B"}},
		{"A <--> B", want{diagram.LineSolid, a, a, 1, "", "A", "B"}},
		{"A x--x B", want{diagram.LineSolid, diagram.MarkerCross, diagram.MarkerCross, 1, "", "A", "B"}},
		{"A o--o B", want{diagram.LineSolid, diagram.MarkerCircle, diagram.MarkerCircle, 1, "", "A", "B"}},
		{"A <==> B", want{diagram.LineThick, a, a, 1, "", "A", "B"}},
		{"A <-.-> B", want{diagram.LineDotted, a, a, 1, "", "A", "B"}},
		{"A-- text -->B", want{diagram.LineSolid, none, a, 1, "text", "A", "B"}},
		{"A-- text ---B", want{diagram.LineSolid, none, none, 1, "text", "A", "B"}},
		{"A== text ==>B", want{diagram.LineThick, none, a, 1, "text", "A", "B"}},
		{"A-. text .->B", want{diagram.LineDotted, none, a, 1, "text", "A", "B"}},
		{"A-->|text|B", want{diagram.LineSolid, none, a, 1, "text", "A", "B"}},
		{"A -->|text| B", want{diagram.LineSolid, none, a, 1, "text", "A", "B"}},
		{"A---|text|B", want{diagram.LineSolid, none, none, 1, "text", "A", "B"}},
		{`A-- "quoted -- text" -->B`, want{diagram.LineSolid, none, a, 1, "quoted -- text", "A", "B"}},
		{"A-->|\"q\"|B", want{diagram.LineSolid, none, a, 1, "q", "A", "B"}},
		{"A -- t --> B -- u --> C", want{diagram.LineSolid, none, a, 1, "t", "A", "B"}},
		// Mermaid reads the "o" of "no" and of "x" as the start of the arrow
		// head, shortening the text and lengthening the link.
		{"A--no-->B", want{diagram.LineSolid, none, a, 2, "n", "A", "B"}},
	}
	for _, c := range cases {
		d := mustParse(t, "flowchart TD\n"+c.src+"\n")
		if len(d.Raw) != 0 || len(d.Graph.Edges) == 0 {
			t.Errorf("%q: raw %v edges %d", c.src, rawTexts(d), len(d.Graph.Edges))
			continue
		}
		e := d.Graph.Edges[0]
		got := want{e.Line, e.FromMarker, e.ToMarker, e.MinLen, e.Label.Raw, e.From, e.To}
		if got != c.w {
			t.Errorf("%q: %+v, want %+v", c.src, got, c.w)
		}
	}
}

func TestFlowchartRead_ChainsAndGroups(t *testing.T) {
	d := mustParse(t, "flowchart TD\nA --> B --> C\n")
	if edgePairs(d) != "A>B B>C" {
		t.Errorf("chain: %s", edgePairs(d))
	}
	d = mustParse(t, "flowchart TD\nA & B --> C & D\n")
	if edgePairs(d) != "A>C A>D B>C B>D" {
		t.Errorf("groups: %s", edgePairs(d))
	}
	d = mustParse(t, "flowchart TD\nA e1@--> B & C\nD e2@--> E\n")
	if d.Graph.Edges[0].ID != "e1" || d.Graph.Edges[1].ID != "" || d.Graph.Edges[2].ID != "e2" {
		t.Errorf("only the first edge of a group takes the id: %q %q %q", d.Graph.Edges[0].ID, d.Graph.Edges[1].ID, d.Graph.Edges[2].ID)
	}
	for i, e := range d.Graph.Edges {
		if want := "e" + string(rune('0'+i)); e.Key != want {
			t.Errorf("edge %d key %q, want %q", i, e.Key, want)
		}
	}
	d = mustParse(t, "flowchart TD\nA; B; C --> D ;E\n")
	if edgePairs(d) != "C>D" || !reflect.DeepEqual(nodeIDs(d), []string{"A", "B", "C", "D", "E"}) {
		t.Errorf("; separators: %s %v", edgePairs(d), nodeIDs(d))
	}
	// A link at the end of a line takes the next line's node: the link
	// token swallows the whitespace after it, newline included.
	d = mustParse(t, "flowchart TD\nA -->\n  B\n")
	if edgePairs(d) != "A>B" || len(d.Raw) != 0 {
		t.Errorf("link continued on the next line: %s raw %v", edgePairs(d), rawTexts(d))
	}
}

func TestFlowchartRead_Subgraphs(t *testing.T) {
	d := mustParse(t, "flowchart TD\n"+
		"A --> B\n"+
		"subgraph outer [Outer title]\n"+
		"  direction LR\n"+
		"  subgraph inner\n"+
		"    C --> D\n"+
		"  end\n"+
		"  E\n"+
		"end\n"+
		"subgraph \"Quoted title\"\n"+
		"  F\n"+
		"end\n"+
		"subgraph One Two\n"+
		"  G\n"+
		"end\n"+
		"A --> outer\n")
	if len(d.Raw) != 0 {
		t.Fatalf("raw %v", rawTexts(d))
	}
	var ids []string
	for _, g := range d.Graph.Groups {
		ids = append(ids, g.ID)
	}
	// Declaration order, outer before inner; anonymous ids are numbered in the
	// order the subgraphs close (inner first).
	if want := []string{"outer", "inner", "subGraph2", "subGraph3"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("groups %v, want %v", ids, want)
	}
	if g := groupOf(t, d, "outer"); g.Label.Raw != "Outer title" || g.Direction != diagram.DirLR || g.Parent != "" {
		t.Errorf("outer = %+v", g)
	}
	if g := groupOf(t, d, "inner"); g.Parent != "outer" || g.Label.Raw != "inner" {
		t.Errorf("inner = %+v", g)
	}
	if groupOf(t, d, "subGraph2").Label.Raw != "Quoted title" || groupOf(t, d, "subGraph3").Label.Raw != "One Two" {
		t.Error("titles of anonymous subgraphs")
	}
	for id, grp := range map[string]string{"A": "", "B": "", "C": "inner", "D": "inner", "E": "outer", "F": "subGraph2", "G": "subGraph3"} {
		if got := nodeOf(t, d, id).Group; got != grp {
			t.Errorf("node %s in %q, want %q", id, got, grp)
		}
	}
	// An edge to a subgraph's id is an edge to the group; no node of that id exists.
	if last := d.Graph.Edges[len(d.Graph.Edges)-1]; last.To != "outer" {
		t.Errorf("edge to group = %+v", last)
	}
	for _, n := range d.Graph.Nodes {
		if n.ID == "outer" {
			t.Error("a subgraph id must not also be a node")
		}
	}
	// Statement groups and the end line.
	var got []string
	for _, st := range d.Source.Stmts {
		if st.Group != "" {
			got = append(got, st.Group+":"+strings.TrimSpace(d.Source.Text[st.Start:st.End]))
		}
	}
	wantSome := []string{"outer:direction LR", "inner:C --> D", "inner:end", "outer:E", "outer:end"}
	for _, w := range wantSome {
		found := false
		for _, g := range got {
			found = found || g == w
		}
		if !found {
			t.Errorf("no statement %q in %v", w, got)
		}
	}
}

func TestFlowchartRead_SubgraphMembership(t *testing.T) {
	// A node belongs to the first subgraph to close that mentions it.
	d := mustParse(t, "flowchart TD\nsubgraph a\n  X\n  subgraph b\n    X\n    Y\n  end\nend\nsubgraph c\n  Y\n  Z\nend\n")
	for id, grp := range map[string]string{"X": "b", "Y": "b", "Z": "c"} {
		if got := nodeOf(t, d, id).Group; got != grp {
			t.Errorf("node %s in %q, want %q", id, got, grp)
		}
	}
	// A repeated subgraph id is one group.
	d = mustParse(t, "flowchart TD\nsubgraph s\nA\nend\nsubgraph s\nB\nend\n")
	if len(d.Graph.Groups) != 1 || nodeOf(t, d, "A").Group != "s" || nodeOf(t, d, "B").Group != "s" {
		t.Errorf("repeated subgraph: %d groups", len(d.Graph.Groups))
	}
	// A subgraph with no `end` is an error: its header is raw, its body stands.
	d = mustParse(t, "flowchart TD\nsubgraph s\nA --> B\n")
	if want := []string{"subgraph s\n"}; !reflect.DeepEqual(rawTexts(d), want) {
		t.Errorf("unterminated: raw %q", rawTexts(d))
	}
	if len(d.Graph.Groups) != 0 || edgePairs(d) != "A>B" {
		t.Errorf("unterminated: groups %d edges %s", len(d.Graph.Groups), edgePairs(d))
	}
	// `end` with no subgraph, and a subgraph with no name, are errors too.
	d = mustParse(t, "flowchart TD\nA\nend\nsubgraph\nB\nend\n")
	if len(d.Raw) < 2 {
		t.Errorf("stray end / anonymous subgraph: raw %q", rawTexts(d))
	}
	// A node is not "end" or "subgraph" just because it starts like one.
	d = mustParse(t, "flowchart TD\nendpoint --> subgraph1\nstyle1\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 3 {
		t.Errorf("keyword prefixes: raw %q nodes %v", rawTexts(d), nodeIDs(d))
	}
}

func TestFlowchartRead_Styles(t *testing.T) {
	d := mustParse(t, "flowchart TD\n"+
		"A:::hot --> B\n"+
		"C[x]:::hot,cold\n"+
		"classDef hot fill:#f96,stroke:#333,stroke-width:4px;\n"+
		"classDef cold,cool fill:#9cf\n"+
		"class A,B cool\n"+
		"style B fill:#fff,stroke-dasharray: 5 5\n"+
		"style B color:red\n"+
		"linkStyle 0 stroke:red,stroke-width:2px\n"+
		"linkStyle default stroke:#999\n"+
		"linkStyle 0 interpolate basis\n")
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	if got := nodeOf(t, d, "A").Classes; !reflect.DeepEqual(got, []string{"hot", "cool"}) {
		t.Errorf("A classes %v", got)
	}
	if got := nodeOf(t, d, "C").Classes; !reflect.DeepEqual(got, []string{"hot,cold"}) {
		t.Errorf("C classes %v: the grammar keeps `hot,cold` as one name", got)
	}
	if got := d.ClassOrder; !reflect.DeepEqual(got, []string{"hot", "cold", "cool"}) {
		t.Errorf("class order %v", got)
	}
	hot := d.Classes["hot"].Style
	if hot.Fill == nil || hot.Stroke == nil || hot.StrokeWidth == nil || *hot.StrokeWidth != 4 {
		t.Errorf("hot = %+v", hot)
	}
	b := nodeOf(t, d, "B").Style
	if b.Fill == nil || b.Color == nil || len(b.Decls) != 3 || len(b.Dash) != 2 {
		t.Errorf("style statements accumulate: %+v", b)
	}
	if e := d.Graph.Edges[0]; e.Style.Stroke == nil || e.Extras["mermaid"]["interpolate"] != "basis" {
		t.Errorf("edge 0 = %+v %v", e.Style, e.Extras)
	}
	if d.Extras["mermaid"]["linkstyle-default"] != "stroke:#999" {
		t.Errorf("default linkStyle: %v", d.Extras["mermaid"])
	}
	// `class` names only what exists at that point.
	d = mustParse(t, "flowchart TD\nclass A hot\nA\nclass A cool\n")
	if got := nodeOf(t, d, "A").Classes; !reflect.DeepEqual(got, []string{"cool"}) {
		t.Errorf("class before the node exists must do nothing: %v", got)
	}
	// linkStyle past the last edge, and a hex colour with a space before it
	// (Mermaid reads `#bbb;` as an entity), are errors.
	d = mustParse(t, "flowchart TD\nA-->B\nlinkStyle 1 stroke:red\nstyle A fill: #bbb;\n")
	if len(d.Raw) != 2 {
		t.Errorf("raw %q", rawTexts(d))
	}
}

func TestFlowchartRead_Click(t *testing.T) {
	d := mustParse(t, "flowchart TD\n"+
		"A\nB\nC\nD\nE\nF\n"+
		"click A href \".#key\" \"Go back\" _self\n"+
		"click B \"https://example.invalid/x\"\n"+
		"click C call doIt(1, \"two\") \"tip\"\n"+
		"click D callback \"tip d\"\n"+
		"click E href \"/e\" _blank\n"+
		"click F call noargs()\n"+
		"click Z href \"/nowhere\" \"tip z\"\n")
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	if n := nodeOf(t, d, "A"); n.Link == nil || n.Link.Href != ".#key" || n.Link.Target != "_self" || n.Tooltip != "Go back" {
		t.Errorf("A = %+v %q", n.Link, n.Tooltip)
	}
	if n := nodeOf(t, d, "B"); n.Link == nil || n.Link.Href != "https://example.invalid/x" {
		t.Errorf("B = %+v", n.Link)
	}
	if n := nodeOf(t, d, "C"); n.Link == nil || n.Link.Callback != "doIt" || n.Extras["mermaid"]["callback-args"] != `1, "two"` || n.Tooltip != "tip" {
		t.Errorf("C = %+v %v %q", n.Link, n.Extras, n.Tooltip)
	}
	if n := nodeOf(t, d, "D"); n.Link == nil || n.Link.Callback != "callback" || n.Tooltip != "tip d" {
		t.Errorf("D = %+v %q", n.Link, n.Tooltip)
	}
	if n := nodeOf(t, d, "E"); n.Link == nil || n.Link.Target != "_blank" {
		t.Errorf("E = %+v", n.Link)
	}
	if n := nodeOf(t, d, "F"); n.Link == nil || n.Link.Callback != "noargs" {
		t.Errorf("F = %+v", n.Link)
	}
	for _, n := range d.Graph.Nodes {
		if n.ID == "Z" {
			t.Error("click must not create a node")
		}
	}
}

func TestFlowchartRead_Accessibility(t *testing.T) {
	d := mustParse(t, "flowchart TD\naccTitle: The title\naccDescr: One line\nA\n")
	if d.AccTitle != "The title" || d.AccDescr != "One line" {
		t.Errorf("acc = %q %q", d.AccTitle, d.AccDescr)
	}
	d = mustParse(t, "flowchart TD\naccDescr {\n  Several\n  lines\n}\nA\n")
	if d.AccDescr != "Several\n  lines" || len(d.Raw) != 0 {
		t.Errorf("block description = %q raw %q", d.AccDescr, rawTexts(d))
	}
	texts := stmtTexts(d)
	if texts[1] != "accDescr:accDescr {\n  Several\n  lines\n}\n" {
		t.Errorf("the block is one statement: %q", texts)
	}
}

func TestFlowchartRead_RawAndRecovery(t *testing.T) {
	src := "flowchart TD\nA --> B\nA -->;\n)\nD --> E\nstyle\nF\n"
	d := mustParse(t, src)
	if len(d.Raw) == 0 {
		t.Fatal("expected raw statements")
	}
	// What follows an unreadable statement still reads.
	for _, id := range []string{"A", "B", "D", "E", "F"} {
		nodeOf(t, d, id)
	}
	// A failed statement changes nothing: no half-applied nodes.
	d = mustParse(t, "flowchart TD\nA --> B -->;\nC\n")
	if edgePairs(d) != "" || len(d.Raw) != 1 {
		t.Errorf("edges %s raw %q", edgePairs(d), rawTexts(d))
	}
	for _, n := range d.Graph.Nodes {
		if n.ID == "B" {
			t.Error("B was declared by a statement that failed")
		}
	}
	// An inline `%%` comment is not removed by Mermaid 12.4.1; the statement
	// is an error. A whole-line comment is not part of any statement.
	d = mustParse(t, "flowchart TD\nA-->B %% note\n%% whole line\nC\n")
	if got := rawTexts(d); len(got) != 1 || got[0] != "A-->B %% note\n" {
		t.Errorf("inline comment: raw %q", got)
	}
	if k := stmtTexts(d)[2]; k != "comment:%% whole line\n" {
		t.Errorf("comment line: %q", k)
	}
	// A bare `%%` line is not a comment to Mermaid; it is a node.
	d = mustParse(t, "flowchart TD\n%%\nA\n")
	if len(d.Raw) != 0 || nodeOf(t, d, "%%") == nil {
		t.Errorf("bare %%%% line: raw %q", rawTexts(d))
	}
}

func TestFlowchartRead_StatementsAndRefs(t *testing.T) {
	src := "---\ntitle: Hi\n---\n%%{init: {}}%%\n%% c\ngraph TD\n" +
		"  A[Start] -->|yes| B{Q?}\n" +
		"  subgraph s1 [Group]\n    direction LR\n    C\n  end\n" +
		"  style A fill:#f9f\n  click A \".#x\" \"tip\" _self\n"
	d := mustParse(t, src)
	if d.Title != "Hi" || d.Extras["mermaid"]["frontmatter"] != "title: Hi" || d.Extras["mermaid"]["init"] != "%%{init: {}}%%" {
		t.Errorf("front matter: %q %v", d.Title, d.Extras)
	}
	type row struct{ kind, group string }
	var got []row
	for _, st := range d.Source.Stmts {
		got = append(got, row{st.Kind, st.Group})
	}
	want := []row{{"frontmatter", ""}, {"directive", ""}, {"comment", ""}, {"header", ""}, {"edge-chain", ""},
		{"subgraph", ""}, {"direction", "s1"}, {"node", "s1"}, {"subgraph-end", "s1"}, {"style", ""}, {"click", ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("statements %v\nwant %v", got, want)
	}
	refs := func(i int) string {
		var s []string
		for _, r := range d.Source.Stmts[i].Refs {
			s = append(s, r.Elem+"/"+r.Part)
		}
		return strings.Join(s, " ")
	}
	for i, w := range map[int]string{
		3:  "doc/direction",
		4:  "node:A/decl node:A/label node:A/shape node:B/decl node:B/label node:B/shape edge:e0/decl edge:e0/label",
		5:  "group:s1/decl group:s1/label",
		6:  "group:s1/direction",
		8:  "group:s1/end",
		9:  "node:A/decl node:A/style",
		10: "node:A/link node:A/tooltip",
	} {
		if got := refs(i); got != w {
			t.Errorf("stmt %d refs %q, want %q", i, got, w)
		}
	}
	// The statement span is the line from its indentation through its newline.
	if got := d.Source.Text[d.Source.Stmts[4].Start:d.Source.Stmts[4].End]; got != "  A[Start] -->|yes| B{Q?}\n" {
		t.Errorf("span %q", got)
	}
}

func TestFlowchartRead_LineEndings(t *testing.T) {
	src := "flowchart TD\r\n  A[x] --> B\r\n\r\n  C\r\n"
	d := mustParse(t, src)
	if edgePairs(d) != "A>B" || len(d.Raw) != 0 {
		t.Fatalf("CRLF: %s raw %q", edgePairs(d), rawTexts(d))
	}
	if got := stmtTexts(d)[1]; got != "edge-chain:  A[x] --> B\r\n" {
		t.Errorf("statement keeps its CRLF: %q", got)
	}
	// No newline at the end, tabs, trailing blanks and a leading blank line.
	for _, src := range []string{"graph TD\nA-->B", "\tgraph TD\n\tA --> B\t\n", "\n\ngraph LR\n\nA --> B   \n\n\n", "graph TD;A-->B;"} {
		d := mustParse(t, src)
		if edgePairs(d) != "A>B" || len(d.Raw) != 0 {
			t.Errorf("%q: %s raw %q", src, edgePairs(d), rawTexts(d))
		}
	}
}

func TestFlowchartRead_LexerQuirks(t *testing.T) {
	// `=` is not an id character in 12.4.1 (the grammar's `=(?!=)` compiled
	// to a pattern that never matches), and `.` and `=` alone are not text in
	// a dotted or thick link.
	for _, src := range []string{"A=B", "A== a=b ==>B", "A-. a.b .->B"} {
		if d := mustParse(t, "flowchart TD\n"+src+"\n"); len(d.Raw) != 1 {
			t.Errorf("%q: raw %q, want it rejected", src, rawTexts(d))
		}
	}
	// A line that mentions `direction LR` anywhere is a direction statement.
	d := mustParse(t, "flowchart TD\nsubgraph s\nA[set direction LR here]\nend\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 0 || groupOf(t, d, "s").Direction != diagram.DirLR {
		t.Errorf("direction quirk: raw %q nodes %v", rawTexts(d), nodeIDs(d))
	}
}

// FuzzFlowchart: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzFlowchart(f *testing.F) {
	addFuzzCorpus(f, "wiki", "mermaid-12.4.1/flowchart")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindFlowchart, src)
	})
}
