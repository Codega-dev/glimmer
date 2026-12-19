package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// --- the corpus -------------------------------------------------------------------

// Every block corpus file reads into a document whose source map has no gap,
// whose Write is its text, and which validates, in its own form and with every
// line ending turned to CRLF, to a lone CR, with the final newline cut and with a
// blank line in front.
func TestBlockCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range blockCorpusDirs {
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
					lf := Parse(src)
					if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind || strings.Join(blockProject(d), "\n") != strings.Join(blockProject(lf), "\n") {
						t.Errorf("%s (%s): reads differently from the LF text: raw %d vs %d", f, name, len(d.Raw), len(lf.Raw))
					}
				}
			}
			n++
		}
	}
	if n != 134+157 {
		t.Errorf("%d block corpus files, want 291", n)
	}
}

// blockRejects are the corpus inputs of the folders that Mermaid 12.4.1 itself
// rejects, counted by the fixtures: the reader makes at least one raw statement of
// each.
func TestBlockCorpus_Raw(t *testing.T) {
	if n := len(corpusFiles(t, "mermaid-12.4.1/block")); n != 134 {
		t.Errorf("%d Mermaid block corpus files, want 134", n)
	}
	if n := len(corpusFiles(t, "block-odd")); n != 157 {
		t.Errorf("%d odd-case corpus files, want 157", n)
	}
	withRaw := 0
	for _, dir := range blockCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			d := mustParse(t, readFile(t, f))
			if d.Kind != diagram.KindBlock {
				t.Errorf("%s: kind %s", f, d.Kind)
			}
			if len(d.Raw) > 0 {
				withRaw++
			}
			if strings.HasPrefix(dir, "mermaid") && len(d.Raw) != 0 {
				t.Errorf("%s: raw statements %q in an input Mermaid accepts", f, rawTexts(d))
			}
		}
	}
	t.Logf("%d files with raw statements", withRaw)
}

// A document with a hole punched anywhere still reads: the reader never panics,
// its source map never loses a byte, and what it writes back is its input.
func TestBlock_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range blockCorpusDirs {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(5))
	const alphabet = "[]{}()\"`-=>.%;:@\n\r#& \t<xo/\\"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 12; k++ {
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

// shown writes the blocks of a document as blockProject does, one per line.
func shown(src string) string { return strings.Join(blockProject(Parse(src)), "\n") }

func TestBlockRead_Model(t *testing.T) {
	d := mustParse(t, "block-beta\n  columns 3\n  A[\"a\"] B:2 space:2\n  block:g[\"T\"]:3\n    columns auto\n    C --> D\n  end\n  F<[\"x\"]>(up, left)\n  classDef k fill:#f00\n  class A k\n  style B fill:#0f0\n")
	g := d.Graph
	if d.Kind != diagram.KindBlock || len(d.Raw) != 0 {
		t.Fatalf("kind %s raw %q", d.Kind, rawTexts(d))
	}
	if g.Block == nil || g.Block.Columns != 3 {
		t.Errorf("top-level columns: %+v", g.Block)
	}
	a, b, sp := nodeOf(t, d, "A"), nodeOf(t, d, "B"), nodeOf(t, d, "space:0")
	if a.Label.Raw != "a" || a.Shape != diagram.ShapeRect || a.Block.Seq != 1 || len(a.Classes) != 1 || a.Classes[0] != "k" {
		t.Errorf("A: %+v %+v", a, a.Block)
	}
	if b.Label.Raw != "B" || b.Shape != "" || b.Block.Span != 2 || b.Style.Fill == nil {
		t.Errorf("B: %+v %+v", b, b.Block)
	}
	if !sp.Block.Space || sp.Block.Span != 2 || sp.Label.Raw != "" {
		t.Errorf("space: %+v", sp.Block)
	}
	gr := groupOf(t, d, "g")
	if gr.Role != diagram.GroupBlock || gr.Label.Raw != "T" || gr.Block.Span != 3 || gr.Block.Columns != diagram.BlockColumnsAuto {
		t.Errorf("g: %+v %+v", gr, gr.Block)
	}
	if c := nodeOf(t, d, "C"); c.Group != "g" {
		t.Errorf("C is in %q", c.Group)
	}
	if f := nodeOf(t, d, "F"); f.Shape != diagram.ShapeBlockArrow || strings.Join(f.Block.Dirs, ",") != "up,left" || f.Group != "" {
		t.Errorf("F: %+v %+v", f, f.Block)
	}
	if got := edgePairs(d); got != "C>D" {
		t.Errorf("edges %q", got)
	}
	if cd := d.Classes["k"]; cd == nil || cd.Style.Fill == nil {
		t.Errorf("classDef k: %+v", cd)
	}
	// The order of the blocks is the order of the text, a nested block before its own.
	var order []string
	for _, k := range diagram.BlockTree(g)[""] {
		order = append(order, k.ID())
	}
	if strings.Join(order, " ") != "A B space:0 g F" {
		t.Errorf("order %v", order)
	}
}

func TestBlockRead_Shapes(t *testing.T) {
	src := "block-beta\n"
	want := map[string]diagram.Shape{
		`A["x"]`: diagram.ShapeRect, `B("x")`: diagram.ShapeRound, `C(("x"))`: diagram.ShapeCircle, `D((("x")))`: diagram.ShapeDoubleCircle,
		`E>"x"]`: diagram.ShapeAsymmetric, `F{"x"}`: diagram.ShapeDiamond, `G{{"x"}}`: diagram.ShapeHexagon, `H(["x"])`: diagram.ShapeStadium,
		`I[["x"]]`: diagram.ShapeSubroutine, `J[("x")]`: diagram.ShapeCylinder, `K[/"x"/]`: diagram.ShapeLeanRight, `L[\"x"\]`: diagram.ShapeLeanLeft,
		`M[/"x"\]`: diagram.ShapeTrapezoid, `N[\"x"/]`: diagram.ShapeTrapezoidAlt, `O<["x"]>(right)`: diagram.ShapeBlockArrow,
		`P("x"]`: "", `Q(-"x"-)`: "", `R))"x"((`: "",
	}
	var ids []string
	for text := range want {
		src += "  " + text + "\n"
		ids = append(ids, text[:1])
	}
	d := mustParse(t, src)
	for text, shape := range want {
		if n := nodeOf(t, d, text[:1]); n.Shape != shape || n.Label.Raw != "x" {
			t.Errorf("%s: shape %q label %q, want %q", text, n.Shape, n.Label.Raw, shape)
		}
	}
	_ = ids
}

func TestBlockRead_Edges(t *testing.T) {
	d := mustParse(t, "block-beta\n  A --> B\n  A --- B\n  A --x B\n  A --o B\n  A <--> B\n  A ==> B\n  A === B\n  A -.-> B\n  A -.- B\n  A --> B\n  C -- \"lab\" --> D\n  C == \"t\" ==> D\n  C -. \"d\" .-> D\n  A ---> B\n  A -..-> B\n")
	type want struct {
		line     diagram.LineKind
		from, to diagram.Marker
		label    string
		minLen   int
	}
	cases := []want{
		{diagram.LineSolid, 0, diagram.MarkerArrow, "", 1}, {diagram.LineSolid, 0, 0, "", 1}, {diagram.LineSolid, 0, diagram.MarkerCross, "", 1},
		{diagram.LineSolid, 0, diagram.MarkerCircle, "", 1}, {diagram.LineSolid, diagram.MarkerArrow, diagram.MarkerArrow, "", 1},
		{diagram.LineThick, 0, diagram.MarkerArrow, "", 1}, {diagram.LineThick, 0, 0, "", 1},
		{diagram.LineDotted, 0, diagram.MarkerArrow, "", 1}, {diagram.LineDotted, 0, 0, "", 1}, {diagram.LineSolid, 0, diagram.MarkerArrow, "", 1},
		{diagram.LineSolid, 0, diagram.MarkerArrow, "lab", 1}, {diagram.LineThick, 0, diagram.MarkerArrow, "t", 1},
		{diagram.LineDotted, 0, diagram.MarkerArrow, "d", 1}, {diagram.LineSolid, 0, diagram.MarkerArrow, "", 2},
		{diagram.LineDotted, 0, diagram.MarkerArrow, "", 2},
	}
	if len(d.Graph.Edges) != len(cases) {
		t.Fatalf("%d edges, want %d", len(d.Graph.Edges), len(cases))
	}
	for i, c := range cases {
		e := d.Graph.Edges[i]
		if e.Line != c.line || e.FromMarker != c.from || e.ToMarker != c.to || e.Label.Raw != c.label || e.MinLen != c.minLen || e.Key != fmt.Sprintf("e%d", i) {
			t.Errorf("edge %d: %+v, want %+v", i, *e, c)
		}
	}
}

// A repeated id keeps the first block's place, span and arrow, and takes a later
// label and shape, as the database does.
func TestBlockRead_RepeatedIDs(t *testing.T) {
	d := mustParse(t, "block-beta\n  A:2 B\n  A[\"late\"]:3\n  B(\"x\")\n  A\n")
	a, b := nodeOf(t, d, "A"), nodeOf(t, d, "B")
	if a.Label.Raw != "late" || a.Shape != diagram.ShapeRect || a.Block.Span != 2 {
		t.Errorf("A: %+v %+v", a, a.Block)
	}
	if b.Shape != diagram.ShapeRound || b.Label.Raw != "x" {
		t.Errorf("B: %+v", b)
	}
	if len(d.Graph.Nodes) != 2 || len(d.Raw) != 0 {
		t.Errorf("%d nodes, raw %q", len(d.Graph.Nodes), rawTexts(d))
	}
	// A label that is the id does not undo one that is not.
	d = mustParse(t, "block-beta\n  A[\"x\"]\n  A[\"A\"]\n")
	if got := nodeOf(t, d, "A").Label.Raw; got != "x" {
		t.Errorf("label %q", got)
	}
}

func TestBlockRead_Columns(t *testing.T) {
	d := mustParse(t, "block-beta\n  columns 2\n  A B C\n  columns 4\n  block:g\n    columns auto\n    D\n  end\n  block\n    E\n  end\n")
	if d.Graph.Block.Columns != 4 {
		t.Errorf("last columns wins: %d", d.Graph.Block.Columns)
	}
	if g := groupOf(t, d, "g"); g.Block.Columns != diagram.BlockColumnsAuto {
		t.Errorf("g columns %d", g.Block.Columns)
	}
	if an := groupOf(t, d, "block:0"); !an.Block.Anon || an.Block.Columns != 0 {
		t.Errorf("anonymous block: %+v", an.Block)
	}
	// No statement and `columns auto` are not the same text, and the same drawing.
	d = mustParse(t, "block-beta\n  columns auto\n  A\n")
	if d.Graph.Block.Columns != diagram.BlockColumnsAuto {
		t.Errorf("auto: %+v", d.Graph.Block)
	}
	if d = mustParse(t, "block-beta\n  A\n"); d.Graph.Block != nil {
		t.Errorf("none: %+v", d.Graph.Block)
	}
}

// What the database garbles or ignores is raw, and the rest still reads.
func TestBlockRead_RawStatements(t *testing.T) {
	cases := []struct {
		name, src string
		raw       []string
		blocks    string
	}{
		{"chain", "block-beta\n  A\n  B --> C --> D\n  E\n", []string{"  B --> C --> D\n"}, "A, E"},
		{"accTitle", "block-beta\n  A\n  accTitle: x\n  B\n", []string{"  accTitle: x\n"}, "A, B"},
		{"direction word", "block-beta\n  direction LR\n", nil, "direction, LR"},
		{"unquoted label", "block-beta\n  A[x]\n  B\n", []string{"  A[x]\n"}, "B"},
		{"empty label", "block-beta\n  A[\"\"]\n  B\n", []string{"  A[\"\"]\n"}, "B"},
		{"markdown label", "block-beta\n  A[\"`x`\"]\n  B\n", []string{"  A[\"`x`\"]\n"}, "B"},
		{"span after an edge", "block-beta\n  A --> B:2\n  C\n", []string{":2\n"}, "A, B, C"},
		{"span zero", "block-beta\n  A:0 B\n", []string{"  A:0"}, "B"},
		{"span huge", "block-beta\n  A:1001\n  B\n", []string{"  A:1001\n"}, "B"},
		{"space zero", "block-beta\n  space:0 A\n", []string{"  space:0"}, "A"},
		{"columns zero", "block-beta\n  columns 0\n  A\n", []string{"  columns 0\n"}, "A"},
		{"stray end", "block-beta\n  A\n  end\n  B\n", []string{"  end\n"}, "A, B"},
		{"empty block", "block-beta\n  block:g\n  end\n  A\n", []string{"  block:g\n", "  end\n"}, "A"},
		{"unclosed block", "block-beta\n  A\n  block:g\n    B\n    C\n", []string{"  block:g\n"}, "A, B, C"},
		{"unclosed twice", "block-beta\n  block:g\n    block:h\n      B\n    C\n", []string{"  block:g\n", "    block:h\n"}, "B, C"},
		{"style of an unknown id", "block-beta\n  A\n  style Z fill:#f00\n", []string{"  style Z fill:#f00\n"}, "A"},
		{"style of two ids", "block-beta\n  A B\n  style A,B fill:#f00\n", []string{"  style A,B fill:#f00\n"}, "A, B"},
		{"style with nothing", "block-beta\n  A\n  style A\n", []string{"  style A\n"}, "A"},
		{"classDef DEFAULT", "block-beta\n  A\n  classDef DEFAULT fill:#f00\n", []string{"  classDef DEFAULT fill:#f00\n"}, "A"},
		{"class of an unknown id", "block-beta\n  A\n  class Z a\n  Z\n  B\n", []string{"  class Z a\n", "  Z\n"}, "A, B"},
		{"class of an id after a comma and a space", "block-beta\n  A B\n  class A, B a\n  B --> A\n", nil, "A, B"},
		{"class with no name", "block-beta\n  A\n  class A\n", []string{"  class A\n"}, "A"},
		{"empty nested block and a block on its line", "block-beta\n  block end!\n", []string{"  block", " end"}, "!"},
		{"repeated nested block", "block-beta\n  block:g\n    A\n  end\n  block:g\n    B\n  end\n", []string{"  block:g\n", "    B\n", "  end\n"}, "A"},
		{"edge in a header", "block-beta\n  block:A-->B\n    C\n  end\n", []string{"  block:A-->B\n", "  end\n"}, "C"},
		{"a nested block's id given a shape", "block-beta\n  block:g\n    A\n  end\n  g[\"x\"]\n", []string{"  g[\"x\"]\n"}, "A"},
	}
	for _, c := range cases {
		d := mustParse(t, c.src)
		if len(c.raw) > 0 && strings.Join(rawTexts(d), "") != strings.Join(c.raw, "") && !(c.name == "space zero" && len(d.Raw) == 1) {
			t.Errorf("%s: raw %q, want %q", c.name, rawTexts(d), c.raw)
		}
		if c.raw == nil && len(d.Raw) != 0 {
			t.Errorf("%s: raw %q", c.name, rawTexts(d))
		}
		var ids []string
		for _, n := range d.Graph.Nodes {
			if n.Block != nil && n.Block.Space {
				continue
			}
			ids = append(ids, n.ID)
		}
		if c.blocks != "" && strings.Join(ids, ", ") != c.blocks {
			t.Errorf("%s: blocks %v, want %s", c.name, ids, c.blocks)
		}
	}
}

// A nested block that reuses the id of a node makes a nested block of the node,
// where the node was and with no blocks in it.
func TestBlockRead_NodeBecomesBlock(t *testing.T) {
	d := mustParse(t, "block-beta\n  A\n  g --> A\n  B\n  block:g[\"T\"]\n    C\n  end\n")
	if len(d.Graph.Nodes) != 2 || d.Graph.Nodes[1].ID != "B" {
		t.Errorf("nodes %v", nodeIDs(d))
	}
	g := groupOf(t, d, "g")
	if g.Label.Raw != "T" || g.Block.Seq != 2 {
		t.Errorf("g: %+v %+v", g, g.Block)
	}
	var order []string
	for _, k := range diagram.BlockTree(d.Graph)[""] {
		order = append(order, k.ID())
	}
	if strings.Join(order, " ") != "A g B" {
		t.Errorf("order %v", order)
	}
	if got := edgePairs(d); got != "g>A" {
		t.Errorf("edges %q", got)
	}
}

func TestBlockRead_Settings(t *testing.T) {
	d := mustParse(t, "---\nconfig:\n  block:\n    padding: 12\n---\nblock-beta\n  A\n")
	if d.Graph.Block == nil || d.Graph.Block.Padding == nil || *d.Graph.Block.Padding != 12 {
		t.Errorf("padding: %+v", d.Graph.Block)
	}
	d = mustParse(t, "%%{init: {\"block\": {\"padding\": 3}}}%%\nblock-beta\n  A\n")
	if d.Graph.Block == nil || d.Graph.Block.Padding == nil || *d.Graph.Block.Padding != 3 {
		t.Errorf("init padding: %+v", d.Graph.Block)
	}
	d = mustParse(t, "---\ntitle: A diagram\n---\nblock-beta\n  A\n")
	if d.Title != "A diagram" {
		t.Errorf("title %q", d.Title)
	}
}

func TestBlockRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "block-beta\n  columns 2\n  A B --> C\n  space\n  block:g\n    D\n  end\n  classDef k fill:red\n  class A k\n  style B fill:red\n  accTitle: x\n")
	var kinds []string
	for _, st := range d.Source.Stmts {
		kinds = append(kinds, st.Kind)
	}
	want := "header columns node edge space subgraph node subgraph-end classDef class style raw"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("statement kinds %q, want %q", got, want)
	}
	// A statement in a nested block has the block for its group, and so does its `end`.
	for _, st := range d.Source.Stmts {
		if (st.Kind == "node" && strings.Contains(d.Source.Text[st.Start:st.End], "D") || st.Kind == "subgraph-end") && st.Group != "g" {
			t.Errorf("%s statement is in %q", st.Kind, st.Group)
		}
	}
}

// Statements share a line, and each has its own source span.
func TestBlockRead_OneLine(t *testing.T) {
	d := mustParse(t, "block-beta columns 2 A[\"x\"]:2 B --> C block:g D end E\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 5 || len(d.Source.Stmts) < 8 {
		t.Errorf("raw %q nodes %d stmts %d", rawTexts(d), len(d.Graph.Nodes), len(d.Source.Stmts))
	}
	if d.Graph.Block.Columns != 2 || nodeOf(t, d, "A").Block.Span != 2 || nodeOf(t, d, "D").Group != "g" || nodeOf(t, d, "E").Group != "" {
		t.Errorf("model %+v", d.Graph.Block)
	}
}

func TestBlock_ValidateAndClone(t *testing.T) {
	d := mustParse(t, "block-beta\n  columns 2\n  A<[\"x\"]>(up):2 space:2\n  block:g\n    B\n  end\n  A --> g\n")
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	c := d.Clone()
	c.Graph.Nodes[0].Block.Dirs[0] = "down"
	c.Graph.Groups[0].Block.Columns = 9
	c.Graph.Block.Columns = 7
	if d.Graph.Nodes[0].Block.Dirs[0] != "up" || d.Graph.Groups[0].Block.Columns != 0 || d.Graph.Block.Columns != 2 {
		t.Error("Clone shares block data with the original")
	}
	for name, mut := range map[string]func(*diagram.Doc){
		"a group that is not a block": func(d *diagram.Doc) { d.Graph.Groups[0].Role = diagram.GroupPlain },
		"a bad direction":             func(d *diagram.Doc) { d.Graph.Nodes[0].Block.Dirs = []string{"sideways"} },
		"a negative span":             func(d *diagram.Doc) { d.Graph.Nodes[0].Block.Span = -1 },
		"an edge to a space":          func(d *diagram.Doc) { d.Graph.Edges[0].To = "space:0" },
		"columns below auto":          func(d *diagram.Doc) { d.Graph.Groups[0].Block.Columns = -2 },
	} {
		c := d.Clone()
		mut(c)
		if err := c.Validate(); err == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}

// --- edits ------------------------------------------------------------------------

func bFind(d *diagram.Doc, id string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			return n
		}
	}
	panic("no node " + id)
}

func bGroup(d *diagram.Doc, id string) *diagram.Group {
	for _, g := range d.Graph.Groups {
		if g.ID == id {
			return g
		}
	}
	panic("no group " + id)
}

func bEdge(d *diagram.Doc, from, to string) *diagram.Edge {
	for _, e := range d.Graph.Edges {
		if e.From == from && e.To == to {
			return e
		}
	}
	panic("no edge")
}

func bRemoveEdge(d *diagram.Doc, from, to string) {
	e := bEdge(d, from, to)
	out := d.Graph.Edges[:0]
	for _, x := range d.Graph.Edges {
		if x != e {
			out = append(out, x)
		}
	}
	d.Graph.Edges = out
}

// bRemoveNode removes a node and the edges to it.
func bRemoveNode(d *diagram.Doc, id string) {
	g := d.Graph
	nodes := g.Nodes[:0]
	for _, n := range g.Nodes {
		if n.ID != id {
			nodes = append(nodes, n)
		}
	}
	g.Nodes = nodes
	edges := g.Edges[:0]
	for _, e := range g.Edges {
		if e.From != id && e.To != id {
			edges = append(edges, e)
		}
	}
	g.Edges = edges
}

// bAdd adds a node at the end of a block (or the top level).
func bAdd(d *diagram.Doc, id, label, group string) *diagram.Node {
	n := &diagram.Node{ID: id, Label: diagram.Text{Raw: label}, Group: group, Block: &diagram.BlockData{}}
	d.Graph.Nodes = append(d.Graph.Nodes, n)
	return n
}

// bRemoveGroup removes a block, with the blocks and edges inside it when all is set.
func bRemoveGroup(d *diagram.Doc, id string) {
	g := d.Graph
	var gone func(string)
	gone = func(id string) {
		for _, n := range append([]*diagram.Node(nil), g.Nodes...) {
			if n.Group == id {
				bRemoveNode(d, n.ID)
			}
		}
		for _, x := range append([]*diagram.Group(nil), g.Groups...) {
			if x.Parent == id {
				gone(x.ID)
			}
		}
		groups := g.Groups[:0]
		for _, x := range g.Groups {
			if x.ID != id {
				groups = append(groups, x)
			}
		}
		g.Groups = groups
	}
	gone(id)
}

var blockEditCases = []editCase{
	{"label-changed", "basic", func(d *diagram.Doc) { bFind(d, "A").Label.Raw = "Alpha one" },
		[]string{`A["Alpha"] B["Beta"]:2`}, []string{`A["Alpha one"] B["Beta"]:2`}},
	{"label-with-quote", "basic", func(d *diagram.Doc) { bFind(d, "A").Label.Raw = `Say #quot;hi#quot;` },
		[]string{`A["Alpha"] B["Beta"]:2`}, []string{`A["Say #quot;hi#quot;"] B["Beta"]:2`}},
	{"label-same", "basic", func(d *diagram.Doc) { bFind(d, "A").Label.Raw = "Alpha" }, nil, nil},
	{"label-on-a-bare-node", "basic", func(d *diagram.Doc) { bFind(d, "C").Label.Raw = "See" },
		[]string{`C D(("Dee")) E`}, []string{`C["See"] D(("Dee")) E`}},
	{"label-of-a-node-in-an-edge", "basic", func(d *diagram.Doc) { bFind(d, "D").Label.Raw = "Dee two" },
		[]string{`C D(("Dee")) E`}, []string{`C D(("Dee two")) E`}},
	{"shape-changed", "basic", func(d *diagram.Doc) { bFind(d, "D").Shape = diagram.ShapeHexagon },
		[]string{`C D(("Dee")) E`}, []string{`C D{{"Dee"}} E`}},
	{"shape-added", "basic", func(d *diagram.Doc) { bFind(d, "E").Shape = diagram.ShapeStadium; bFind(d, "E").Label.Raw = "End" },
		[]string{`C D(("Dee")) E`}, []string{`C D(("Dee")) E(["End"])`}},
	{"shape-removed", "basic", func(d *diagram.Doc) { bFind(d, "A").Shape = ""; bFind(d, "A").Label.Raw = "A" },
		[]string{`A["Alpha"] B["Beta"]:2`}, []string{`A B["Beta"]:2`}},
	{"shape-to-arrow", "basic", func(d *diagram.Doc) {
		n := bFind(d, "D")
		n.Shape = diagram.ShapeBlockArrow
		n.Block.Dirs = []string{"down", "x"}
	}, []string{`C D(("Dee")) E`}, []string{`C D<["Dee"]>(down, x) E`}},
	{"span-added", "basic", func(d *diagram.Doc) { bFind(d, "C").Block.Span = 2 },
		[]string{`C D(("Dee")) E`}, []string{`C:2 D(("Dee")) E`}},
	{"span-changed", "basic", func(d *diagram.Doc) { bFind(d, "B").Block.Span = 3 },
		[]string{`A["Alpha"] B["Beta"]:2`}, []string{`A["Alpha"] B["Beta"]:3`}},
	{"span-removed", "basic", func(d *diagram.Doc) { bFind(d, "B").Block.Span = 0 },
		[]string{`A["Alpha"] B["Beta"]:2`}, []string{`A["Alpha"] B["Beta"]`}},
	{"span-of-a-nested-block", "basic", func(d *diagram.Doc) { bGroup(d, "grp").Block.Span = 2 },
		[]string{`block:grp["Group"]:3`}, []string{`block:grp["Group"]:2`}},
	{"space-resized", "basic", func(d *diagram.Doc) { bFind(d, "space:0").Block.Span = 3 },
		[]string{`space:2 F`}, []string{`space:3 F`}},
	{"space-to-one", "basic", func(d *diagram.Doc) { bFind(d, "space:0").Block.Span = 1 },
		[]string{`space:2 F`}, []string{`space F`}},
	{"columns-changed", "basic", func(d *diagram.Doc) { d.Graph.Block.Columns = 4 },
		[]string{`columns 3`}, []string{`columns 4`}},
	{"columns-auto", "basic", func(d *diagram.Doc) { d.Graph.Block.Columns = diagram.BlockColumnsAuto },
		[]string{`columns 3`}, []string{`columns auto`}},
	{"columns-removed", "basic", func(d *diagram.Doc) { d.Graph.Block.Columns = 0 },
		[]string{`columns 3`}, nil},
	{"columns-of-a-nested-block", "basic", func(d *diagram.Doc) { bGroup(d, "grp").Block.Columns = 3 },
		[]string{`columns 2`}, []string{`columns 3`}},
	{"columns-added-to-a-nested-block", "basic", func(d *diagram.Doc) { bGroup(d, "block:0").Block.Columns = 2 },
		nil, []string{`columns 2`}},
	{"columns-added-at-the-top", "tabs", func(d *diagram.Doc) { d.Graph.Block.Columns = 0; d.Graph.Block.Columns = 5 },
		[]string{`columns 2`}, []string{`columns 5`}},
	{"nested-block-title", "basic", func(d *diagram.Doc) { bGroup(d, "grp").Label.Raw = "Team" },
		[]string{`block:grp["Group"]:3`}, []string{`block:grp["Team"]:3`}},
	{"nested-block-title-removed", "basic", func(d *diagram.Doc) { bGroup(d, "grp").Label.Raw = "" },
		[]string{`block:grp["Group"]:3`}, []string{`block:grp:3`}},
	{"edge-label-changed", "basic", func(d *diagram.Doc) { bEdge(d, "B", "C").Label.Raw = "other" },
		[]string{`B -- "text" --> C`}, []string{`B -- "other" --> C`}},
	{"edge-label-added", "basic", func(d *diagram.Doc) { bEdge(d, "A", "D").Label.Raw = "x" },
		[]string{`A --> D`}, []string{`A -- "x" --> D`}},
	{"edge-label-removed", "basic", func(d *diagram.Doc) { bEdge(d, "B", "C").Label.Raw = "" },
		[]string{`B -- "text" --> C`}, []string{`B --> C`}},
	{"edge-made-thick", "basic", func(d *diagram.Doc) { bEdge(d, "A", "D").Line = diagram.LineThick },
		[]string{`A --> D`}, []string{`A ==> D`}},
	{"edge-heads", "basic", func(d *diagram.Doc) {
		e := bEdge(d, "A", "D")
		e.ToMarker = diagram.MarkerCross
		e.FromMarker = diagram.MarkerArrow
	},
		[]string{`A --> D`}, []string{`A <--x D`}},
	{"labelled-edge-heads", "basic", func(d *diagram.Doc) {
		e := bEdge(d, "B", "C")
		e.FromMarker = diagram.MarkerArrow
		e.Line = diagram.LineDotted
	},
		[]string{`B -- "text" --> C`}, []string{`B -. "text" <.-> C`}},
	{"edge-removed", "basic", func(d *diagram.Doc) { bRemoveEdge(d, "A", "D") },
		[]string{`A --> D`}, []string{`A D`}},
	{"labelled-edge-removed", "basic", func(d *diagram.Doc) { bRemoveEdge(d, "B", "C") },
		[]string{`B -- "text" --> C`}, []string{`B C`}},
	{"node-removed", "basic", func(d *diagram.Doc) { bRemoveNode(d, "C") },
		[]string{`C D(("Dee")) E`, `B -- "text" --> C`, `class B,C hot`}, []string{`D(("Dee")) E`, `B`, `class B hot`}},
	{"node-removed-with-its-edge-and-line", "basic", func(d *diagram.Doc) { bRemoveNode(d, "F") },
		[]string{`space:2 F`}, []string{`space:2`}},
	{"space-removed", "basic", func(d *diagram.Doc) { bRemoveNode(d, "space:0"); bRemoveNode(d, "F") },
		[]string{`space:2 F`}, nil},
	{"node-added-in-a-nested-block", "basic", func(d *diagram.Doc) { bAdd(d, "K", "Kay", "grp") },
		nil, []string{`K["Kay"]`}},
	{"node-added-in-the-anonymous-block", "basic", func(d *diagram.Doc) { bAdd(d, "K", "K", "block:0") },
		nil, []string{`K`}},
	{"node-added-at-the-end", "basic", func(d *diagram.Doc) { bAdd(d, "Z", "Zed", "").Shape = diagram.ShapeRound },
		nil, []string{`Z("Zed")`}},
	{"node-added-in-its-place", "basic", func(d *diagram.Doc) {
		n := bAdd(d, "N", "N", "")
		n.Block.Seq = bFind(d, "F").Block.Seq
	}, nil, []string{`N`}},
	{"space-added", "basic", func(d *diagram.Doc) {
		n := bAdd(d, "space:9", "", "grp")
		n.Block = &diagram.BlockData{Space: true, Span: 2}
	}, nil, []string{`space:2`}},
	{"nested-block-added", "basic", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "extra", Parent: "grp", Role: diagram.GroupBlock, Label: diagram.Text{Raw: "Extra"}, Block: &diagram.BlockData{Columns: 2, Span: 2}})
		bAdd(d, "X", "X", "extra")
		bAdd(d, "Y", "Y", "extra")
	}, nil, []string{`block:extra["Extra"]:2`, `columns 2`, `X`, `Y`, `end`}},
	{"nested-block-removed-with-its-blocks", "basic", func(d *diagram.Doc) { bRemoveGroup(d, "grp") },
		[]string{`block:grp["Group"]:3`, `columns 2`, `G H:2`, `block`, `I J`, `end`, `end`}, nil},
	{"inner-block-removed-with-its-blocks", "basic", func(d *diagram.Doc) { bRemoveGroup(d, "block:0") },
		[]string{`block`, `I J`, `end`}, nil},
	{"edge-added", "basic", func(d *diagram.Doc) {
		d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: "E", To: "F", ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: "go"}})
	}, nil, []string{`E -- "go" --> F`}},
	{"class-added", "basic", func(d *diagram.Doc) { bFind(d, "E").Classes = []string{"hot"} },
		nil, []string{`class E hot`}},
	{"class-removed", "basic", func(d *diagram.Doc) { bFind(d, "A").Classes = nil },
		[]string{`class A hot`}, nil},
	{"class-removed-from-a-list", "basic", func(d *diagram.Doc) { bFind(d, "B").Classes = nil },
		[]string{`class B,C hot`}, []string{`class C hot`}},
	{"classdef-added", "basic", func(d *diagram.Doc) {
		d.Classes["cold"] = &diagram.ClassDef{Name: "cold", Style: diagram.ParseStyle("fill:#00f")}
		d.ClassOrder = append(d.ClassOrder, "cold")
		bFind(d, "E").Classes = []string{"cold"}
	}, nil, []string{`classDef cold fill:#00f`, `class E cold`}},
	{"classdef-changed", "basic", func(d *diagram.Doc) { d.Classes["hot"].Style = diagram.ParseStyle("fill:#000") },
		[]string{`classDef hot fill:#f96,stroke:#333`}, []string{`classDef hot fill:#000`}},
	{"style-changed", "basic", func(d *diagram.Doc) { bFind(d, "D").Style = diagram.ParseStyle("fill:#fff,stroke-width:3px") },
		[]string{`style D fill:#bbf,stroke:#f66`}, []string{`style D fill:#fff,stroke-width:3px`}},
	{"style-removed", "basic", func(d *diagram.Doc) { bFind(d, "D").Style = diagram.Style{} },
		[]string{`style D fill:#bbf,stroke:#f66`}, nil},
	{"style-added", "basic", func(d *diagram.Doc) { bFind(d, "E").Style = diagram.ParseStyle("fill:#eee") },
		nil, []string{`style E fill:#eee`}},
	{"style-of-a-nested-block-added", "basic", func(d *diagram.Doc) { bGroup(d, "grp").Style = diagram.ParseStyle("fill:#eef") },
		nil, []string{`style grp fill:#eef`}},
	{"arrow-direction-changed", "arrows", func(d *diagram.Doc) { bFind(d, "Left").Block.Dirs = []string{"up"} },
		[]string{`Left<["Go"]>(left) Mid<["Both"]>(x) Right<["Come"]>(right, down)`}, []string{`Left<["Go"]>(up) Mid<["Both"]>(x) Right<["Come"]>(right, down)`}},
	{"arrow-label-changed", "arrows", func(d *diagram.Doc) { bFind(d, "Mid").Label.Raw = "Two way" },
		[]string{`Left<["Go"]>(left) Mid<["Both"]>(x) Right<["Come"]>(right, down)`}, []string{`Left<["Go"]>(left) Mid<["Two way"]>(x) Right<["Come"]>(right, down)`}},
	{"arrow-to-box", "arrows", func(d *diagram.Doc) { bFind(d, "Right").Shape = diagram.ShapeRect },
		[]string{`Left<["Go"]>(left) Mid<["Both"]>(x) Right<["Come"]>(right, down)`}, []string{`Left<["Go"]>(left) Mid<["Both"]>(x) Right["Come"]`}},
	{"tabs-node-added", "tabs", func(d *diagram.Doc) { bAdd(d, "K", "K", "g") }, nil, []string{`K`}},
	{"tabs-label", "tabs", func(d *diagram.Doc) { bFind(d, "C").Label.Raw = "Cee" },
		[]string{`C D`}, []string{`C["Cee"] D`}},
	{"comment-kept", "mixed", func(d *diagram.Doc) { bFind(d, "A").Label.Raw = "b" },
		[]string{`A["a"] B   %% not a comment`}, []string{`A["b"] B   %% not a comment`}},
	{"mixed-edge-label", "mixed", func(d *diagram.Doc) { bEdge(d, "C", "D").Label.Raw = "y" },
		[]string{`C -- "x" --> D E`}, []string{`C -- "y" --> D E`}},
	{"mixed-block-title", "mixed", func(d *diagram.Doc) { bGroup(d, "g").Label.Raw = "U" },
		[]string{`block:g["T"]`}, []string{`block:g["U"]`}},
	{"mixed-node-after-end", "mixed", func(d *diagram.Doc) { bFind(d, "A2").Label.Raw = "A two" },
		[]string{`end A2`}, []string{`end A2["A two"]`}},
}

// A class with no style is written so that it does not take the next line for its style.
func TestWrite_BlockEmptyClassDef(t *testing.T) {
	d := Parse("block-beta\n  A\n")
	d.Classes = map[string]*diagram.ClassDef{"e": {Name: "e"}, "f": {Name: "f", Style: diagram.ParseStyle("fill:#f00")}}
	d.ClassOrder = []string{"e", "f"}
	d.Graph.Nodes[0].Classes = []string{"e"}
	out := writeAndCheck(t, d)
	if !strings.Contains(out, "classDef e ;\n") {
		t.Errorf("the empty class is %q", out)
	}
	if re := Parse(out); len(re.Classes) != 2 || re.Graph.Nodes[0].Classes[0] != "e" {
		t.Errorf("read back %v %v", re.Classes, re.Graph.Nodes[0].Classes)
	}
}

func TestEdit_Block(t *testing.T)              { runEditCases(t, "block", blockEditCases) }
func TestEdit_BlockStableAndCRLF(t *testing.T) { runEditStable(t, "block", blockEditCases) }

// --- mutations --------------------------------------------------------------------

var blockMutLabels = []string{"Plain words", "Two  spaces", "Check (it) now", "a <br> b", "Quote # and ; semicolon", "unicode café", "x", "1", "end of line", "pipe | inside", "[brackets]", "{braces}", "colon: here", "a-b", "--", "100%"}

var blockWordID = regexp.MustCompile(`^\w+$`)

var blockMutShapes = []diagram.Shape{"", diagram.ShapeRect, diagram.ShapeRound, diagram.ShapeCircle, diagram.ShapeStadium, diagram.ShapeHexagon, diagram.ShapeDiamond, diagram.ShapeCylinder, diagram.ShapeLeanLeft, diagram.ShapeTrapezoidAlt, diagram.ShapeBlockArrow, diagram.ShapeAsymmetric}

// blockMutate applies one random model edit that the format can say.
func blockMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
	named := func() []*diagram.Node {
		var out []*diagram.Node
		for _, n := range g.Nodes {
			if n.Block == nil || !n.Block.Space {
				out = append(out, n)
			}
		}
		return out
	}
	pick := func() *diagram.Node {
		if ns := named(); len(ns) > 0 {
			return ns[r.Intn(len(ns))]
		}
		return nil
	}
	safe := func() string { return blockMutLabels[r.Intn(len(blockMutLabels))] }
	groupID := func() string {
		if len(g.Groups) == 0 || r.Intn(3) == 0 {
			return ""
		}
		return g.Groups[r.Intn(len(g.Groups))].ID
	}
	// ends are the blocks an edge can name.
	ends := func() []string {
		var out []string
		for _, n := range named() {
			if !strings.HasPrefix(n.ID, "%%") { // (a line that starts with them is a comment)
				out = append(out, n.ID)
			}
		}
		for _, gr := range g.Groups {
			if gr.Block == nil || !gr.Block.Anon {
				out = append(out, gr.ID)
			}
		}
		return out
	}
	switch r.Intn(15) {
	case 0, 1:
		if n := pick(); n != nil && n.Shape != diagram.ShapeBlockArrow {
			n.Label = diagram.Text{Raw: safe()}
			return "label " + n.ID
		}
	case 2:
		if n := pick(); n != nil {
			n.Shape = blockMutShapes[r.Intn(len(blockMutShapes))]
			if n.Shape == diagram.ShapeBlockArrow {
				n.Block.Dirs = []string{[]string{"up", "down", "x", "left"}[r.Intn(4)]}
			}
			return "shape " + n.ID
		}
	case 3:
		if n := pick(); n != nil {
			n.Block.Span = r.Intn(4)
			return "span " + n.ID
		}
	case 4, 5:
		*next++
		id := fmt.Sprintf("Mx%d", *next)
		n := &diagram.Node{ID: id, Label: diagram.Text{Raw: fmt.Sprintf("%s %d", safe(), *next)}, Group: groupID(), Block: &diagram.BlockData{Span: r.Intn(3)}}
		n.Shape = blockMutShapes[r.Intn(len(blockMutShapes))]
		if n.Shape == diagram.ShapeBlockArrow {
			n.Block.Dirs = []string{"down"}
		}
		g.Nodes = append(g.Nodes, n)
		return "add " + id
	case 6:
		if n := pick(); n != nil {
			bRemoveNode(d, n.ID)
			return "remove " + n.ID
		}
	case 7:
		if e := ends(); len(e) >= 2 {
			a, b := e[r.Intn(len(e))], e[r.Intn(len(e))]
			g.Edges = append(g.Edges, &diagram.Edge{From: a, To: b, ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: []string{"", "go", "a b"}[r.Intn(3)]}, Line: diagram.LineKind(r.Intn(3))})
			return "edge " + a + " " + b
		}
	case 8:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			switch r.Intn(4) {
			case 0:
				e.Label = diagram.Text{Raw: []string{"", "one", "two words"}[r.Intn(3)]}
			case 1:
				e.Line = diagram.LineKind(r.Intn(3))
			case 2:
				e.ToMarker = []diagram.Marker{diagram.MarkerNone, diagram.MarkerArrow, diagram.MarkerCross, diagram.MarkerCircle}[r.Intn(4)]
			default:
				bRemoveEdge(d, e.From, e.To)
				// (the first edge between the two goes; any other stays)
			}
			return "edge change"
		}
	case 9:
		// (A `class` or `style` statement names an id of word characters only.)
		if n := pick(); n != nil && blockWordID.MatchString(n.ID) {
			n.Classes = [][]string{nil, {"hot"}, {"hot", "cold"}, {"cold"}}[r.Intn(4)]
			for _, c := range n.Classes {
				if d.Classes[c] == nil {
					if d.Classes == nil {
						d.Classes = map[string]*diagram.ClassDef{}
					}
					d.Classes[c] = &diagram.ClassDef{Name: c, Style: diagram.ParseStyle("fill:#eee")}
					d.ClassOrder = append(d.ClassOrder, c)
				}
			}
			return "classes " + n.ID
		}
	case 10:
		if n := pick(); n != nil && blockWordID.MatchString(n.ID) {
			n.Style = []diagram.Style{{}, diagram.ParseStyle("fill:#f96"), diagram.ParseStyle("fill:#f96,stroke:#333,stroke-width:2px")}[r.Intn(3)]
			return "style " + n.ID
		}
	case 11:
		cols := []int{0, 1, 2, 3, diagram.BlockColumnsAuto}[r.Intn(5)]
		if gid := groupID(); gid != "" {
			gr := bGroup(d, gid)
			if gr.Block == nil {
				gr.Block = &diagram.BlockData{}
			}
			gr.Block.Columns = cols
			return "columns " + gid
		}
		if g.Block == nil {
			g.Block = &diagram.BlockSettings{}
		}
		g.Block.Columns = cols
		return "columns root"
	case 12:
		*next++
		id := fmt.Sprintf("Mg%d", *next)
		parent := groupID()
		gr := &diagram.Group{ID: id, Parent: parent, Role: diagram.GroupBlock, Label: diagram.Text{Raw: []string{"", "Title"}[r.Intn(2)]}, Block: &diagram.BlockData{Span: r.Intn(3), Columns: r.Intn(3)}}
		g.Groups = append(g.Groups, gr)
		for i := 1 + r.Intn(3); i > 0; i-- {
			*next++
			g.Nodes = append(g.Nodes, &diagram.Node{ID: fmt.Sprintf("Mx%d", *next), Label: diagram.Text{Raw: "in"}, Group: id, Block: &diagram.BlockData{}})
		}
		return "add block " + id
	case 13:
		if len(g.Groups) > 0 {
			gr := g.Groups[r.Intn(len(g.Groups))]
			bRemoveGroupAndEdges(d, gr.ID)
			return "remove block " + gr.ID
		}
	default:
		if n := pick(); n != nil && n.Shape == diagram.ShapeBlockArrow {
			n.Block.Dirs = [][]string{{"up"}, {"left", "right"}, {"down", "x", "y"}}[r.Intn(3)]
			return "dirs " + n.ID
		}
		if gid := groupID(); gid != "" {
			gr := bGroup(d, gid)
			if gr.Block != nil && !gr.Block.Anon {
				gr.Label = diagram.Text{Raw: []string{"", "New title"}[r.Intn(2)]}
				gr.Block.Span = r.Intn(4)
				return "block title " + gid
			}
		}
	}
	return "nothing"
}

// bRemoveGroupAndEdges removes a block, everything in it, and the edges to any of it.
func bRemoveGroupAndEdges(d *diagram.Doc, id string) {
	g := d.Graph
	gone := map[string]bool{id: true}
	for changed := true; changed; {
		changed = false
		for _, x := range g.Groups {
			if gone[x.Parent] && !gone[x.ID] {
				gone[x.ID], changed = true, true
			}
		}
	}
	for _, n := range append([]*diagram.Node(nil), g.Nodes...) {
		if gone[n.Group] {
			gone[n.ID] = true
		}
	}
	nodes := g.Nodes[:0]
	for _, n := range g.Nodes {
		if !gone[n.ID] {
			nodes = append(nodes, n)
		}
	}
	g.Nodes = nodes
	groups := g.Groups[:0]
	for _, x := range g.Groups {
		if !gone[x.ID] {
			groups = append(groups, x)
		}
	}
	g.Groups = groups
	edges := g.Edges[:0]
	for _, e := range g.Edges {
		if !gone[e.From] && !gone[e.To] {
			edges = append(edges, e)
		}
	}
	g.Edges = edges
}

func TestMutation_BlockNeverBreaksSource(t *testing.T) {
	for _, dir := range blockCorpusDirs {
		runMutation(t, dir, diagram.KindBlock, blockMutate)
	}
}

// FuzzBlockParse: whatever the text, Parse returns a document whose source map has
// no gap, whose Write is the text and which validates; and an edit that changes
// nothing (every label set to itself) writes the text again.
func FuzzBlockParse(f *testing.F) {
	for _, dir := range blockCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
		for _, name := range files {
			if b, err := os.ReadFile(name); err == nil {
				f.Add(string(b))
			}
		}
	}
	f.Fuzz(func(t *testing.T, src string) {
		d := Parse(src)
		if err := d.Source.Check(); err != nil {
			t.Fatalf("%v on %q", err, src)
		}
		if got := (codec{}).Write(d); got != src {
			t.Fatalf("Write differs on %q: %q", src, got)
		}
		if d.Kind != diagram.KindBlock {
			return
		}
		if err := d.Validate(); err != nil {
			t.Fatalf("%v on %q", err, src)
		}
		for _, n := range d.Graph.Nodes {
			n.Label.Raw += ""
		}
		if got, _ := write(d); got != src {
			t.Fatalf("an edit that changes nothing rewrites %q as %q", src, got)
		}
	})
}

// FuzzBlockEdit: random model edits to whatever block diagram the fuzzer finds, when
// it reads with no raw statement and has plain ids, always give a text whose source map
// has no gap, that validates, and that reads back as the edited model.
func FuzzBlockEdit(f *testing.F) {
	for _, dir := range blockCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
		for i, name := range files {
			if b, err := os.ReadFile(name); err == nil {
				f.Add(string(b), int64(i))
			}
		}
	}
	f.Fuzz(func(t *testing.T, src string, seed int64) {
		d := Parse(src)
		if d.Kind != diagram.KindBlock || len(d.Raw) > 0 {
			return
		}
		for _, n := range d.Graph.Nodes {
			if !blockWordID.MatchString(strings.TrimPrefix(n.ID, "space:")) && !strings.HasPrefix(n.ID, "space:") {
				return
			}
		}
		r := rand.New(rand.NewSource(seed))
		next := 0
		for i := 1 + r.Intn(4); i > 0; i-- {
			blockMutate(r, d, &next)
		}
		if d.Validate() != nil {
			return
		}
		out, _ := write(d)
		re := Parse(out)
		if err := re.Source.Check(); err != nil {
			t.Fatalf("source map: %v\n--- from\n%s\n--- to\n%s", err, src, out)
		}
		if err := re.Validate(); err != nil {
			t.Fatalf("Validate: %v\n--- from\n%s\n--- to\n%s", err, src, out)
		}
		if !sameModel(kindWriters[d.Kind], d, out) {
			t.Fatalf("does not read back as the edited model\n--- from\n%s\n--- to\n%s", src, out)
		}
	})
}
