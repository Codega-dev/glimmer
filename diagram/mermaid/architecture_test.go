package mermaid

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// archCorpusDirs (in architecture_conformance_test.go) are the corpus folders.

// Every architecture corpus file reads into a document whose source map has no
// gap, whose Write is its text, and which validates, in its own form and with
// every line ending turned to CRLF, to a lone CR, with the final newline cut and
// with a blank line in front.
func TestArchCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range archCorpusDirs {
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
	if n != 89+229 {
		t.Errorf("%d architecture corpus files, want 318", n)
	}
}

// The corpus in numbers: Mermaid rejects 110 of the inputs, two of them because
// it detects no architecture diagram in the text; the reader makes a statement of
// each of the other 108 raw, and reads every other file with none.
func TestArchCorpus_Raw(t *testing.T) {
	var files, rejected, withRaw, notDetected int
	for _, dir := range archCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			var fx archFixture
			b, err := os.ReadFile(filepath.Join("testdata", "conformance", "architecture", dir, strings.TrimSuffix(filepath.Base(f), ".mmd")+".json"))
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatal(err)
			}
			d := mustParse(t, readFile(t, f))
			files++
			if !fx.OK {
				rejected++
			}
			if strings.HasPrefix(fx.Error, "No diagram type detected") {
				notDetected++
			}
			if len(d.Raw) > 0 && d.Kind == diagram.KindArchitecture {
				withRaw++
			}
		}
	}
	if files != 318 || rejected != 110 || notDetected != 2 || withRaw != 108 {
		t.Errorf("%d files, %d rejected, %d not detected, %d with raw statements; want 318, 110, 2, 108", files, rejected, notDetected, withRaw)
	}
}

// A document with a hole punched anywhere still reads: the reader never panics
// and its source map never loses a byte, whatever the damage.
func TestArch_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range archCorpusDirs {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(1))
	const alphabet = "[]{}()\"'-<>:%\\ \t\nLRTBabc01_#;&"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 12; k++ {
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

// --- reading ----------------------------------------------------------------------

func archDoc(t *testing.T, src string) *diagram.Doc {
	t.Helper()
	d := mustParse(t, src)
	if d.Kind != diagram.KindArchitecture {
		t.Fatalf("kind %s", d.Kind)
	}
	return d
}

func TestArchRead_Model(t *testing.T) {
	d := archDoc(t, readFile(t, "testdata/edits/architecture/basic.mmd"))
	g := d.Graph
	if d.Title != "Platform" || d.AccTitle != "Platform diagram" || d.AccDescr != "Where the services sit" || len(d.Raw) != 0 {
		t.Errorf("document: %q %q %q raw %v", d.Title, d.AccTitle, d.AccDescr, d.Raw)
	}
	if len(g.Groups) != 2 || len(g.Nodes) != 7 || len(g.Edges) != 6 || len(g.Aligns) != 2 {
		t.Fatalf("%d groups, %d nodes, %d edges, %d aligns", len(g.Groups), len(g.Nodes), len(g.Edges), len(g.Aligns))
	}
	if gr := g.Groups[0]; gr.ID != "api" || gr.Label.Raw != "API" || gr.Arch.Icon != "cloud" || gr.Role != diagram.GroupArchGroup || gr.Parent != "" {
		t.Errorf("group: %+v %+v", gr, gr.Arch)
	}
	db := g.Nodes[0]
	if db.ID != "db" || db.Group != "api" || db.Label.Raw != "Database" || db.Arch.Icon != "database" || db.Arch.Junction {
		t.Errorf("service: %+v %+v", db, db.Arch)
	}
	if c := g.Nodes[4]; c.ID != "cache" || c.Arch.IconText != "RAM" || c.Arch.Icon != "" || c.Label.Raw != "Cache" {
		t.Errorf("icon text: %+v", c.Arch)
	}
	if n := g.Nodes[len(g.Nodes)-1]; n.ID != "fan" || !n.Arch.Junction || n.Group != "api" {
		t.Errorf("junction: %+v", n)
	}
	if p := g.Nodes[5]; p.ID != "plain" || p.Pos == nil || p.Pos.X != 10 {
		t.Errorf("a position: %+v", p.Pos)
	}
	e := g.Edges[3]
	if e.From != "gateway" || e.To != "db" || !e.FromGroup || !e.ToGroup || e.FromSide != diagram.SideTop || e.ToSide != diagram.SideBottom ||
		e.FromMarker != diagram.MarkerArrow || e.ToMarker != diagram.MarkerArrow || e.Label.Raw != "sync" || e.Key != "e3" {
		t.Errorf("edge: %+v", e)
	}
	if e := g.Edges[2]; e.FromMarker != diagram.MarkerNone || e.ToMarker != diagram.MarkerArrow || e.FromSide != diagram.SideRight || e.ToSide != diagram.SideLeft {
		t.Errorf("arrow: %+v", e)
	}
	if a := g.Aligns[0]; a.Dir != diagram.ArchRow || strings.Join(a.Members, " ") != "db server" || a.Key != "a0" {
		t.Errorf("align: %+v", a)
	}
}

// The database reads the groups before the services, and the services before
// the edges: a service may name a group that comes later, an edge may join nodes
// declared after it, but a group's parent must come first.
func TestArchRead_DatabaseOrder(t *testing.T) {
	d := archDoc(t, "architecture-beta\n    service a in g\n    a:R -- L:b\n    group g\n    service b\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 2 || len(d.Graph.Edges) != 1 {
		t.Errorf("forward references: raw %q", rawTexts(d))
	}
	d = archDoc(t, "architecture-beta\n    group h in g\n    group g\n")
	if len(d.Raw) != 1 || !strings.Contains(d.Raw[0].Text, "group h in g") || len(d.Graph.Groups) != 1 {
		t.Errorf("a group before its parent: raw %q", rawTexts(d))
	}
	// A rejected statement registers nothing: what names it is rejected too.
	d = archDoc(t, "architecture-beta\n    service a in nope\n    service b\n    a:R -- L:b\n    align row a b\n")
	if len(d.Raw) != 3 || len(d.Graph.Nodes) != 1 || len(d.Graph.Edges) != 0 || len(d.Graph.Aligns) != 0 {
		t.Errorf("a service in no group: raw %q", rawTexts(d))
	}
	// An id is one namespace: services, junctions and groups share it, and the
	// groups are registered first, so the service is the one that fails.
	d = archDoc(t, "architecture-beta\n    service a\n    group a\n")
	if len(d.Raw) != 1 || !strings.Contains(d.Raw[0].Text, "service a") || len(d.Graph.Groups) != 1 {
		t.Errorf("a service and a group: raw %q", rawTexts(d))
	}
	// An edge to a group is as good as one to nothing: the database fails on it.
	d = archDoc(t, "architecture-beta\n    group g\n    service a in g\n    a:R -- L:g\n")
	if len(d.Raw) != 1 || len(d.Graph.Edges) != 0 {
		t.Errorf("an edge to a group: raw %q", rawTexts(d))
	}
}

func TestArchRead_BoundaryEnds(t *testing.T) {
	d := archDoc(t, "architecture-beta\n    group g\n    group h\n    service a in g\n    service b in g\n    service c in h\n    service d\n"+
		"    a{group}:R -- L:b\n    a:R -- L:b{group}\n    a{group}:R -- L:c\n    d{group}:R -- L:c{group}\n")
	if len(d.Raw) != 2 || len(d.Graph.Edges) != 2 {
		t.Errorf("{group} inside one group is rejected, anywhere else not: raw %q", rawTexts(d))
	}
}

func TestArchRead_Lexing(t *testing.T) {
	for _, c := range []struct {
		src  string
		ok   bool
		note string
	}{
		{"service Lambda", false, "an id that starts with a side letter splits there"},
		{"service lambda", true, ""},
		{"service titlex", false, "title and a stray x"},
		{"service accTitle", true, "accTitle needs its colon"},
		{"service in", false, "a keyword is no id"},
		{"service inx", true, "a keyword with more id after it is an id"},
		{"service a-b", true, ""},
		{"service a-", false, "an id does not end in a dash"},
		{"service a(x)[T] in g", false, "the parent is not there"},
		{"service a(x:y-z_1)", true, ""},
		{"service a()", false, "an empty icon"},
		{"service a(x y)", false, "a space in an icon"},
		{"service a [T]", true, ""},
		{"service a[T](x)", false, "the icon comes first"},
		{"service a \"t\" [T]", true, ""},
		{"service a \"t\"(x)", false, "icon text and icon"},
		{"service a;", false, "a semicolon"},
		{"service a service b", false, "two statements on a line"},
		{"service a %% c", true, "a comment"},
		{"service a[t %% c]", true, "a comment mark inside brackets is text"},
		{"junction j(x)", false, "a junction has no icon"},
		{"junction j[T]", false, "a junction has no title"},
		{"group g \"t\"", false, "a group has no icon text"},
		{"align row a b", false, "a and b are not there"},
	} {
		d := archDoc(t, "architecture-beta\n    "+c.src+"\n")
		raw := len(d.Raw) > 0
		if c.ok && raw && !strings.Contains(c.src, " in g") && !strings.HasPrefix(c.src, "align") {
			t.Errorf("%q: raw %q, want it read", c.src, rawTexts(d))
		}
		if !c.ok && !raw && len(d.Graph.Nodes)+len(d.Graph.Groups) > 0 && !strings.Contains(c.note, "") {
			t.Errorf("%q: read, want raw (%s)", c.src, c.note)
		}
		if !c.ok && !raw {
			t.Errorf("%q: read, want raw (%s)", c.src, c.note)
		}
	}
}

func TestArchRead_Titles(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"[Plain]", "Plain"},
		{"[  padded  ]", "padded"},
		{"[two  spaces]", "two  spaces"},
		{`["quoted"]`, "quoted"},
		{`['quoted']`, "quoted"},
		{`["say \"hi\""]`, `say "hi"`},
		{`['it\'s']`, "it's"},
		{`["has ] inside"]`, "has ] inside"},
		{`[a "b" c]`, `a "b" c`},
		{`["x"y"]`, `x"y`},
		{`[" x "]`, "x"},
		{`["a\\b"]`, `a\\b`},
		{"[a %% b]", "a %% b"},
		{`["x]`, `"x`},
		{"[#35;]", "#35;"},
	} {
		src := "architecture-beta\n    service a" + c.src + "\n"
		d := archDoc(t, src)
		if len(d.Raw) != 0 || len(d.Graph.Nodes) != 1 || d.Graph.Nodes[0].Label.Raw != c.want {
			t.Errorf("%q: nodes %d raw %q, want the title %q", c.src, len(d.Graph.Nodes), rawTexts(d), c.want)
		}
	}
	for _, src := range []string{"[]", "[]x]", "[a[b]"} {
		d := archDoc(t, "architecture-beta\n    service a"+src+"\n")
		if len(d.Raw) != 1 {
			t.Errorf("%q: raw %q, want one", src, rawTexts(d))
		}
	}
}

func TestArchRead_TitleStatements(t *testing.T) {
	d := archDoc(t, "architecture-beta title On the header line\n    accTitle:   Access   title \n    accDescr {\n        First\n\n        Second   line\n    }\n    title Second title %% not this\n")
	if d.Title != "Second title" || d.AccTitle != "Access title" || d.AccDescr != "First\nSecond line" || len(d.Raw) != 0 {
		t.Errorf("%q %q %q raw %q", d.Title, d.AccTitle, d.AccDescr, rawTexts(d))
	}
	var withRefs, without int
	for _, st := range d.Source.Stmts {
		if st.Kind == "title" {
			if len(st.Refs) > 0 {
				withRefs++
			} else {
				without++
			}
		}
	}
	if withRefs != 1 || without != 1 {
		t.Errorf("only the last title is the document's: %d with a facet, %d without", withRefs, without)
	}
	d = archDoc(t, "---\ntitle: In front matter\n---\narchitecture-beta\n    service a\n")
	if d.Title != "In front matter" {
		t.Errorf("front matter title %q", d.Title)
	}
}

func TestArchRead_Settings(t *testing.T) {
	d := archDoc(t, "---\nconfig:\n  architecture:\n    iconSize: 60\n    padding: 30\n    fontSize: 12\n    randomize: true\n    nodeSeparation: 100\n    idealEdgeLengthMultiplier: 2\n    edgeElasticity: 0.6\n    numIter: 5000\n    seed: 7\n---\n%%{init: {\"architecture\": {\"iconSize\": 100}}}%%\narchitecture-beta\n    service a\n")
	s := d.Graph.Arch
	if s == nil || *s.IconSize != 100 || *s.Padding != 30 || *s.FontSize != 12 || !*s.Randomize || *s.NodeSeparation != 100 ||
		*s.IdealEdgeLengthMultiplier != 2 || *s.EdgeElasticity != 0.6 || *s.NumIter != 5000 || *s.Seed != 7 {
		t.Errorf("settings %+v", s)
	}
	if s.EffIconSize() != 100 || (*diagram.ArchSettings)(nil).EffPadding() != diagram.ArchDefaultPadding {
		t.Error("effective values")
	}
	if d := archDoc(t, "architecture-beta\n    service a\n"); d.Graph.Arch != nil {
		t.Errorf("no options: %+v", d.Graph.Arch)
	}
}

func TestArchRead_Header(t *testing.T) {
	// `architecture` is detected and then rejected: the whole body is raw.
	d := archDoc(t, "architecture\n    service a\n")
	if len(d.Raw) != 1 || len(d.Graph.Nodes) != 0 {
		t.Errorf("raw %q", rawTexts(d))
	}
	d = archDoc(t, "architecture-beta service a\n    service b\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 2 {
		t.Errorf("a statement on the header line: raw %q", rawTexts(d))
	}
	for _, st := range d.Source.Stmts {
		if st.Kind == "header" && d.Source.Text[st.Start:st.End] != "architecture-beta" {
			t.Errorf("header spans %q", d.Source.Text[st.Start:st.End])
		}
	}
	d = archDoc(t, "architecture-beta\n")
	if d.Graph == nil || len(d.Graph.Nodes) != 0 {
		t.Error("an empty diagram")
	}
}

func TestArchRead_BlockFollowsHeader(t *testing.T) {
	// A block between dashes is hidden wherever it starts a line, between
	// statements too; the source map keeps it as a comment.
	d := archDoc(t, "architecture-beta\n    service a\n---\nignored: x\n---\n    service b\n")
	if len(d.Raw) != 0 || len(d.Graph.Nodes) != 2 {
		t.Errorf("raw %q", rawTexts(d))
	}
	found := false
	for _, st := range d.Source.Stmts {
		found = found || (st.Kind == kindComment && strings.HasPrefix(d.Source.Text[st.Start:st.End], "---"))
	}
	if !found {
		t.Error("the block is not a comment of the source map")
	}
}

func TestArchRead_StatementKinds(t *testing.T) {
	src := readFile(t, "testdata/edits/architecture/basic.mmd")
	d := archDoc(t, src)
	got := map[string]int{}
	for _, st := range d.Source.Stmts {
		got[st.Kind]++
	}
	want := map[string]int{"header": 1, "title": 1, "accTitle": 1, "accDescr": 1, "blank": 2, "group": 2, "service": 6, "junction": 1, "edge": 6, "align": 2, "glimmer": 1}
	for k, n := range want {
		if got[k] != n {
			t.Errorf("%d %q statements, want %d (%v)", got[k], k, n, got)
		}
	}
}

// --- edits ------------------------------------------------------------------------

func aNode(d *diagram.Doc, id string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			return n
		}
	}
	panic("no node " + id)
}

func aGroup(d *diagram.Doc, id string) *diagram.Group {
	for _, g := range d.Graph.Groups {
		if g.ID == id {
			return g
		}
	}
	panic("no group " + id)
}

func aEdge(d *diagram.Doc, from, to string) *diagram.Edge {
	for _, e := range d.Graph.Edges {
		if e.From == from && e.To == to {
			return e
		}
	}
	panic("no edge " + from + " " + to)
}

func aRemoveEdge(d *diagram.Doc, from, to string) {
	e := aEdge(d, from, to)
	out := d.Graph.Edges[:0]
	for _, x := range d.Graph.Edges {
		if x != e {
			out = append(out, x)
		}
	}
	d.Graph.Edges = out
}

// aRemoveNode removes a node, the edges to it and its place in an alignment (an
// alignment left with one member goes).
func aRemoveNode(d *diagram.Doc, id string) {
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
	var aligns []diagram.ArchAlign
	for _, a := range g.Aligns {
		var m []string
		for _, x := range a.Members {
			if x != id {
				m = append(m, x)
			}
		}
		if len(m) >= 2 {
			a.Members = m
			aligns = append(aligns, a)
		}
	}
	g.Aligns = aligns
}

func aAddService(d *diagram.Doc, id, title, icon, group string) *diagram.Node {
	n := &diagram.Node{ID: id, Label: diagram.Text{Raw: title}, Group: group, Arch: &diagram.ArchData{Icon: icon}}
	d.Graph.Nodes = append(d.Graph.Nodes, n)
	return n
}

var archEditCases = []editCase{
	{"service-title-changed", "basic", func(d *diagram.Doc) { aNode(d, "db").Label.Raw = "Data store" },
		[]string{"service db(database)[Database] in api"}, []string{"service db(database)[Data store] in api"}},
	{"service-title-needs-quotes", "basic", func(d *diagram.Doc) { aNode(d, "db").Label.Raw = "Has ] a bracket" },
		[]string{"service db(database)[Database] in api"}, []string{`service db(database)["Has ] a bracket"] in api`}},
	{"service-title-added", "basic", func(d *diagram.Doc) { aNode(d, "plain").Label.Raw = "Plain one" },
		[]string{"service plain"}, []string{"service plain[Plain one]"}},
	{"service-title-removed", "basic", func(d *diagram.Doc) { aNode(d, "db").Label.Raw = "" },
		[]string{"service db(database)[Database] in api"}, []string{"service db(database) in api"}},
	{"service-title-after-icon-text", "basic", func(d *diagram.Doc) { aNode(d, "cache").Label.Raw = "Fast" },
		[]string{`service cache "RAM" [Cache]`}, []string{`service cache "RAM" [Fast]`}},
	{"icon-changed", "basic", func(d *diagram.Doc) { aNode(d, "db").Arch.Icon = "logos:aws-s3" },
		[]string{"service db(database)[Database] in api"}, []string{"service db(logos:aws-s3)[Database] in api"}},
	{"icon-added", "basic", func(d *diagram.Doc) { aNode(d, "plain").Arch.Icon = "server" },
		[]string{"service plain"}, []string{"service plain(server)"}},
	{"icon-removed", "basic", func(d *diagram.Doc) { aNode(d, "server").Arch.Icon = "" },
		[]string{"service server(server)[Server] in api"}, []string{"service server[Server] in api"}},
	{"icon-and-title-added", "basic", func(d *diagram.Doc) { n := aNode(d, "plain"); n.Arch.Icon = "cloud"; n.Label.Raw = "Both" },
		[]string{"service plain"}, []string{"service plain(cloud)[Both]"}},
	{"icon-to-icon-text", "basic", func(d *diagram.Doc) { n := aNode(d, "db"); n.Arch.Icon, n.Arch.IconText = "", "SQL" },
		[]string{"service db(database)[Database] in api"}, []string{`service db "SQL"[Database] in api`}},
	{"icon-text-to-icon", "basic", func(d *diagram.Doc) { n := aNode(d, "cache"); n.Arch.Icon, n.Arch.IconText = "disk", "" },
		[]string{`service cache "RAM" [Cache]`}, []string{"service cache (disk) [Cache]"}},
	{"icon-text-changed", "basic", func(d *diagram.Doc) { aNode(d, "cache").Arch.IconText = "R\"M" },
		[]string{`service cache "RAM" [Cache]`}, []string{`service cache "R\"M" [Cache]`}},
	{"icon-text-added", "basic", func(d *diagram.Doc) { aNode(d, "plain").Arch.IconText = "PL" },
		[]string{"service plain"}, []string{`service plain "PL"`}},
	{"group-title-changed", "basic", func(d *diagram.Doc) { aGroup(d, "api").Label.Raw = "Interfaces" },
		[]string{"group api(cloud)[API]"}, []string{"group api(cloud)[Interfaces]"}},
	{"group-icon-changed", "basic", func(d *diagram.Doc) { aGroup(d, "edge").Arch.Icon = "cloud" },
		[]string{"group edge(internet)[Edge]"}, []string{"group edge(cloud)[Edge]"}},
	{"group-icon-removed", "basic", func(d *diagram.Doc) { aGroup(d, "edge").Arch.Icon = "" },
		[]string{"group edge(internet)[Edge]"}, []string{"group edge[Edge]"}},
	{"service-moved-to-group", "basic", func(d *diagram.Doc) { aNode(d, "plain").Group = "api" },
		[]string{"service plain"}, []string{"service plain in api"}},
	{"service-moved-to-group-with-title", "basic", func(d *diagram.Doc) { n := aNode(d, "plain"); n.Group = "edge"; n.Label.Raw = "P" },
		[]string{"service plain"}, []string{"service plain[P] in edge"}},
	{"service-moved-between-groups", "basic", func(d *diagram.Doc) { aNode(d, "disk").Group = "edge" },
		[]string{"service disk(disk)[Storage] in api"}, []string{"service disk(disk)[Storage] in edge"}},
	{"service-moved-out-of-group", "basic", func(d *diagram.Doc) {
		aNode(d, "disk").Group = ""
		for _, e := range d.Graph.Edges {
			e.FromGroup, e.ToGroup = e.FromGroup && e.From != "disk", e.ToGroup && e.To != "disk"
		}
	}, []string{"service disk(disk)[Storage] in api"}, []string{"service disk(disk)[Storage]"}},
	{"junction-moved-out-of-group", "basic", func(d *diagram.Doc) { aNode(d, "fan").Group = "" },
		[]string{"junction fan in api"}, []string{"junction fan"}},
	{"service-added", "basic", func(d *diagram.Doc) { aAddService(d, "queue", "Queue", "server", "") },
		nil, []string{"service queue(server)[Queue]"}},
	{"service-added-in-group", "basic", func(d *diagram.Doc) { aAddService(d, "queue", "Queue", "server", "api") },
		nil, []string{"service queue(server)[Queue] in api"}},
	{"service-added-with-icon-text", "basic", func(d *diagram.Doc) {
		n := aAddService(d, "queue", "", "", "")
		n.Arch.IconText = "Q"
	}, nil, []string{`service queue "Q"`}},
	{"junction-added", "basic", func(d *diagram.Doc) {
		d.Graph.Nodes = append(d.Graph.Nodes, &diagram.Node{ID: "hub", Group: "edge", Arch: &diagram.ArchData{Junction: true}})
	}, nil, []string{"junction hub in edge"}},
	{"group-added", "basic", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "inner", Parent: "api", Role: diagram.GroupArchGroup, Label: diagram.Text{Raw: "Inner"}, Arch: &diagram.ArchData{Icon: "cloud"}})
		aAddService(d, "queue", "Queue", "server", "inner")
	}, nil, []string{"group inner(cloud)[Inner] in api", "service queue(server)[Queue] in inner"}},
	{"groups-added-child-first", "basic", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups,
			&diagram.Group{ID: "kid", Parent: "mid", Role: diagram.GroupArchGroup},
			&diagram.Group{ID: "mid", Parent: "api", Role: diagram.GroupArchGroup})
	}, nil, []string{"group mid in api", "group kid in mid"}},
	{"service-removed", "basic", func(d *diagram.Doc) { aRemoveNode(d, "server") },
		[]string{"service server(server)[Server] in api", "db:L -- R:server", "disk:T -- B:server %% the files", "server:R --> L:gateway", "server:B -- T:fan", "align row db server"}, nil},
	{"service-removed-alone", "basic", func(d *diagram.Doc) { aRemoveNode(d, "plain") },
		[]string{"service plain", "plain:R -- L:cache", "align column plain cache", "%% glimmer: pos plain 10,20"}, nil},
	{"junction-removed", "basic", func(d *diagram.Doc) { aRemoveNode(d, "fan") },
		[]string{"junction fan in api", "server:B -- T:fan"}, nil},
	{"edge-side-changed", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").FromSide = diagram.SideTop },
		[]string{"db:L -- R:server"}, []string{"db:T -- R:server"}},
	{"edge-to-side-changed", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").ToSide = diagram.SideBottom },
		[]string{"db:L -- R:server"}, []string{"db:L -- B:server"}},
	{"edge-arrow-added", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").ToMarker = diagram.MarkerArrow },
		[]string{"db:L -- R:server"}, []string{"db:L --> R:server"}},
	{"edge-arrow-added-at-start", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").FromMarker = diagram.MarkerArrow },
		[]string{"db:L -- R:server"}, []string{"db:L <-- R:server"}},
	{"edge-arrow-removed", "basic", func(d *diagram.Doc) { aEdge(d, "server", "gateway").ToMarker = diagram.MarkerNone },
		[]string{"server:R --> L:gateway"}, []string{"server:R -- L:gateway"}},
	{"edge-arrows-removed-with-title", "basic", func(d *diagram.Doc) {
		e := aEdge(d, "gateway", "db")
		e.FromMarker, e.ToMarker = diagram.MarkerNone, diagram.MarkerNone
	}, []string{"gateway{group}:T <-[sync]-> B:db{group}"}, []string{"gateway{group}:T -[sync]- B:db{group}"}},
	{"edge-title-added", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").Label.Raw = "reads" },
		[]string{"db:L -- R:server"}, []string{"db:L -[reads]- R:server"}},
	{"edge-title-added-with-arrow", "basic", func(d *diagram.Doc) { aEdge(d, "server", "gateway").Label.Raw = "sends" },
		[]string{"server:R --> L:gateway"}, []string{"server:R -[sends]-> L:gateway"}},
	{"edge-title-changed", "basic", func(d *diagram.Doc) { aEdge(d, "gateway", "db").Label.Raw = "two way" },
		[]string{"gateway{group}:T <-[sync]-> B:db{group}"}, []string{"gateway{group}:T <-[two way]-> B:db{group}"}},
	{"edge-title-removed", "basic", func(d *diagram.Doc) { aEdge(d, "gateway", "db").Label.Raw = "" },
		[]string{"gateway{group}:T <-[sync]-> B:db{group}"}, []string{"gateway{group}:T <--> B:db{group}"}},
	{"edge-title-needs-quotes", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").Label.Raw = `"x"` },
		[]string{"db:L -- R:server"}, []string{`db:L -["\"x\""]- R:server`}},
	{"edge-boundary-added", "basic", func(d *diagram.Doc) { aEdge(d, "server", "gateway").FromGroup = true },
		[]string{"server:R --> L:gateway"}, []string{"server{group}:R --> L:gateway"}},
	{"edge-boundary-removed", "basic", func(d *diagram.Doc) { aEdge(d, "gateway", "db").ToGroup = false },
		[]string{"gateway{group}:T <-[sync]-> B:db{group}"}, []string{"gateway{group}:T <-[sync]-> B:db"}},
	{"edge-boundary-added-at-end", "basic", func(d *diagram.Doc) { aEdge(d, "server", "gateway").ToGroup = true },
		[]string{"server:R --> L:gateway"}, []string{"server:R --> L:gateway{group}"}},
	{"edge-retargeted", "basic", func(d *diagram.Doc) { aEdge(d, "db", "server").To = "disk" },
		[]string{"db:L -- R:server"}, []string{"db:L -- R:disk"}},
	{"edge-keeps-its-comment", "basic", func(d *diagram.Doc) { aEdge(d, "disk", "server").Label.Raw = "files" },
		[]string{"disk:T -- B:server %% the files"}, []string{"disk:T -[files]- B:server %% the files"}},
	{"edge-added", "basic", func(d *diagram.Doc) {
		d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: "disk", To: "plain", FromSide: diagram.SideBottom, ToSide: diagram.SideTop, ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: "spill"}})
	}, nil, []string{"disk:B -[spill]-> T:plain"}},
	{"edge-added-with-boundaries", "basic", func(d *diagram.Doc) {
		d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: "plain", To: "gateway", FromSide: diagram.SideBottom, ToSide: diagram.SideTop, ToGroup: true, FromMarker: diagram.MarkerArrow})
	}, nil, []string{"plain:B <-- T:gateway{group}"}},
	{"edge-removed", "basic", func(d *diagram.Doc) { aRemoveEdge(d, "db", "server") },
		[]string{"db:L -- R:server"}, nil},
	{"edge-removed-with-comment", "basic", func(d *diagram.Doc) { aRemoveEdge(d, "disk", "server") },
		[]string{"disk:T -- B:server %% the files"}, nil},
	{"align-member-added", "basic", func(d *diagram.Doc) { d.Graph.Aligns[0].Members = append(d.Graph.Aligns[0].Members, "disk") },
		[]string{"align row db server"}, []string{"align row db server disk"}},
	{"align-member-removed", "basic", func(d *diagram.Doc) {
		d.Graph.Aligns[0].Members = append(d.Graph.Aligns[0].Members, "disk")
		d.Graph.Aligns[0].Members = d.Graph.Aligns[0].Members[1:]
	}, []string{"align row db server"}, []string{"align row server disk"}},
	{"align-direction-changed", "basic", func(d *diagram.Doc) { d.Graph.Aligns[1].Dir = diagram.ArchRow },
		[]string{"align column plain cache"}, []string{"align row plain cache"}},
	{"align-removed", "basic", func(d *diagram.Doc) { d.Graph.Aligns = d.Graph.Aligns[:1] },
		[]string{"align column plain cache"}, nil},
	{"align-added", "basic", func(d *diagram.Doc) {
		d.Graph.Aligns = append(d.Graph.Aligns, diagram.ArchAlign{Dir: diagram.ArchColumn, Members: []string{"disk", "gateway", "fan"}})
	}, nil, []string{"align column disk gateway fan"}},
	{"title-changed", "basic", func(d *diagram.Doc) { d.Title = "Platform overview" },
		[]string{"title Platform"}, []string{"title Platform overview"}},
	{"title-removed", "basic", func(d *diagram.Doc) { d.Title = "" },
		[]string{"title Platform"}, nil},
	{"acc-title-changed", "basic", func(d *diagram.Doc) { d.AccTitle = "Another" },
		[]string{"accTitle: Platform diagram"}, []string{"accTitle: Another"}},
	{"acc-descr-changed", "basic", func(d *diagram.Doc) { d.AccDescr = "One\nTwo" },
		[]string{"accDescr: Where the services sit"}, []string{"accDescr {", "One", "Two", "}"}},
	{"title-added", "bare", func(d *diagram.Doc) { d.Title = "Added" }, nil, []string{"title Added"}},
	{"service-added-to-bare", "bare", func(d *diagram.Doc) {
		d.Graph.Nodes = append(d.Graph.Nodes, &diagram.Node{ID: "a", Label: diagram.Text{Raw: "A"}, Arch: &diagram.ArchData{Icon: "cloud"}})
	}, nil, []string{"service a(cloud)[A]"}},
	{"statement-on-the-header-line-removed", "oneline", func(d *diagram.Doc) { aRemoveNode(d, "a") },
		[]string{"architecture-beta service a", "a:R -- L:b"}, []string{"architecture-beta"}},
	{"statement-on-the-header-line-edited", "oneline", func(d *diagram.Doc) { aNode(d, "a").Label.Raw = "Alpha" },
		[]string{"architecture-beta service a"}, []string{"architecture-beta service a[Alpha]"}},
	{"added-to-the-header-line-diagram", "oneline", func(d *diagram.Doc) { aAddService(d, "c", "", "", "") },
		nil, []string{"service c"}},
	{"spacing-is-kept", "spaced", func(d *diagram.Doc) { aEdge(d, "a", "b").Label.Raw = "t" },
		[]string{"a : R -- L : b"}, []string{"a : R -[t]- L : b"}},
	{"spaced-title-is-patched", "spaced", func(d *diagram.Doc) { aNode(d, "a").Label.Raw = "Alpha" },
		[]string{"service a [A]"}, []string{"service a [Alpha]"}},
	{"spaced-side-is-patched", "spaced", func(d *diagram.Doc) { aEdge(d, "a", "b").ToSide = diagram.SideTop },
		[]string{"a : R -- L : b"}, []string{"a : R -- T : b"}},
	{"tabs-and-comments", "tabs", func(d *diagram.Doc) { aNode(d, "a").Label.Raw = "Beta" },
		[]string{"service a[Alpha]   %% note"}, []string{"service a[Beta]   %% note"}},
	{"tabs-added-service-follows-the-indent", "tabs", func(d *diagram.Doc) { aAddService(d, "c", "", "", "") },
		nil, []string{"service c"}},
	{"no-final-newline", "nofinal", func(d *diagram.Doc) { aAddService(d, "c", "", "", "") },
		nil, []string{"service c"}},
	{"no-final-newline-edge-edited", "nofinal", func(d *diagram.Doc) { aEdge(d, "a", "b").ToMarker = diagram.MarkerArrow },
		[]string{"a:R -- L:b"}, []string{"a:R --> L:b"}},
	{"position-set", "basic", func(d *diagram.Doc) { aNode(d, "db").Pos = &diagram.Point{X: 5, Y: 6} },
		nil, []string{"%% glimmer: pos db 5,6"}},
	{"position-moved", "basic", func(d *diagram.Doc) { aNode(d, "plain").Pos = &diagram.Point{X: 30, Y: 40} },
		[]string{"%% glimmer: pos plain 10,20"}, []string{"%% glimmer: pos plain 30,40"}},
}

func TestEdit_Architecture(t *testing.T) { runEditCases(t, "architecture", archEditCases) }
func TestEdit_ArchitectureStableAndCRLF(t *testing.T) {
	runEditStable(t, "architecture", archEditCases)
}

// An edit that changes nothing writes the text again, whatever the document.
func TestEdit_ArchitectureNothingChangesNothing(t *testing.T) {
	for _, dir := range archCorpusDirs {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			d := Parse(src)
			if d.Kind != diagram.KindArchitecture {
				continue
			}
			for _, n := range d.Graph.Nodes {
				n.Label.Raw += ""
			}
			if got, fell := write(d); got != src || fell {
				t.Errorf("%s: an edit that changes nothing writes %q (fell back %v)", f, got, fell)
			}
		}
	}
}

// What the format cannot say is written as the nearest thing, by the whole
// document written anew (the fall-back write reports), and never panics.
func TestEdit_ArchitectureCannotSay(t *testing.T) {
	src := readFile(t, "testdata/edits/architecture/basic.mmd")
	for name, edit := range map[string]func(*diagram.Doc){
		"a title with a space at its end":      func(d *diagram.Doc) { aNode(d, "db").Label.Raw = "Ends in a space " },
		"a title with a space at its start":    func(d *diagram.Doc) { aNode(d, "db").Label.Raw = " starts with a space" },
		"a quoted title with a space at end":   func(d *diagram.Doc) { aEdge(d, "db", "server").Label.Raw = `"x" ` },
		"a document title with two spaces":     func(d *diagram.Doc) { d.Title = "two  spaces" },
		"a document title with a comment mark": func(d *diagram.Doc) { d.Title = "a %% b" },
		"an id that is not an id":              func(d *diagram.Doc) { aAddService(d, "Bad id", "", "", "") },
		"an id that starts with a side":        func(d *diagram.Doc) { aAddService(d, "Router", "", "", "") },
		"an icon that is not a name":           func(d *diagram.Doc) { aNode(d, "db").Arch.Icon = "two words" },
		"an edge with no side":                 func(d *diagram.Doc) { aEdge(d, "db", "server").FromSide = diagram.SideNone },
	} {
		d := Parse(src)
		edit(d)
		out, fell := write(d)
		if !fell {
			t.Errorf("%s: written by splicing, but the text does not read back as the model:\n%s", name, out)
		}
		re := Parse(out)
		if err := re.Source.Check(); err != nil {
			t.Errorf("%s: source map: %v", name, err)
		}
	}
}

// A group moved under one that comes later in the text cannot keep its place: the
// database reads parents first. The whole document is written with the groups in
// order, and reads back as the model.
func TestEdit_ArchitectureGroupMovedUnderALaterGroup(t *testing.T) {
	d := archDoc(t, "architecture-beta\n    group a\n    group b\n    service s in a\n")
	aGroup(d, "a").Parent = "b"
	out, fell := write(d)
	if !fell {
		t.Errorf("not written anew:\n%s", out)
	}
	re := Parse(out)
	if len(re.Raw) != 0 || aGroup(re, "a").Parent != "b" {
		t.Errorf("reads back as %+v raw %q:\n%s", re.Graph.Groups, rawTexts(re), out)
	}
}

// A document written from nothing (no source) is canonical text that reads back.
func TestWrite_ArchitectureFromScratch(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindArchitecture, Title: "Fresh", AccTitle: "Acc", AccDescr: "Describes",
		Graph: &diagram.GraphData{
			Groups: []*diagram.Group{{ID: "g", Role: diagram.GroupArchGroup, Label: diagram.Text{Raw: "G"}, Arch: &diagram.ArchData{Icon: "cloud"}}},
			Nodes: []*diagram.Node{
				{ID: "a", Group: "g", Label: diagram.Text{Raw: "A"}, Arch: &diagram.ArchData{Icon: "database"}},
				{ID: "b", Label: diagram.Text{Raw: "B"}, Arch: &diagram.ArchData{IconText: "BB"}},
				{ID: "j", Arch: &diagram.ArchData{Junction: true}},
			},
			Edges:  []*diagram.Edge{{From: "a", To: "j", FromSide: diagram.SideRight, ToSide: diagram.SideLeft, ToMarker: diagram.MarkerArrow, Label: diagram.Text{Raw: "to"}}, {From: "j", To: "b", FromSide: diagram.SideBottom, ToSide: diagram.SideTop, FromGroup: true}},
			Aligns: []diagram.ArchAlign{{Dir: diagram.ArchRow, Members: []string{"a", "b"}}},
		}}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	out := (codec{}).Write(d)
	want := "architecture-beta\n    title Fresh\n    accTitle: Acc\n    accDescr: Describes\n    group g(cloud)[G]\n    service a(database)[A] in g\n    service b \"BB\" [B]\n    junction j\n" +
		"    a:R -[to]-> L:j\n    j{group}:B -- T:b\n    align row a b\n"
	if out != want {
		t.Errorf("got\n%s\nwant\n%s", out, want)
	}
	re := mustParse(t, out)
	if len(re.Raw) != 0 || !sameModel(kindWriters[diagram.KindArchitecture], d, out) {
		t.Errorf("does not read back: raw %q", rawTexts(re))
	}
}

// --- mutations --------------------------------------------------------------------

var archMutLabels = []string{"Plain words", "Check (it) now", "has ] bracket", "has [ bracket", `say "hi" now`, "it's", `both ' and "`, "unicode café", "x", "1", "colon: here", "a-b", "--", "100%", "50%% done", "<b>bold</b>", "two  spaces", "#35; entity"}
var archMutIcons = []string{"cloud", "database", "server", "disk", "internet", "logos:aws-s3", "x_y-z", "fa:image", "a"}
var archMutTexts = []string{"RAM", `say "hi"`, `a\b`, "it's", "two\nlines", "x", "100%"}
var archMutTitles = []string{"Platform", "A title", `with 'quotes' and "x"`, "Colon: ok", "x", "unicode café"}

// archFix keeps the model one the database accepts: a `{group}` end on a node
// whose group is the other end's group is rejected, so it goes.
func archFix(d *diagram.Doc) {
	grp := map[string]string{}
	for _, n := range d.Graph.Nodes {
		grp[n.ID] = n.Group
	}
	for _, e := range d.Graph.Edges {
		if (e.FromGroup || e.ToGroup) && grp[e.From] != "" && grp[e.From] == grp[e.To] {
			e.FromGroup, e.ToGroup = false, false
		}
	}
}

// archMutate applies one random model edit that the format can say.
func archMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	defer archFix(d)
	g := d.Graph
	pickNode := func() *diagram.Node {
		if len(g.Nodes) == 0 {
			return nil
		}
		return g.Nodes[r.Intn(len(g.Nodes))]
	}
	pickGroup := func() string {
		if len(g.Groups) == 0 || r.Intn(3) == 0 {
			return ""
		}
		return g.Groups[r.Intn(len(g.Groups))].ID
	}
	sides := []diagram.Side{diagram.SideLeft, diagram.SideRight, diagram.SideTop, diagram.SideBottom}
	switch k := r.Intn(20); k {
	case 0:
		if n := pickNode(); n != nil && !n.Arch.Junction {
			n.Label.Raw = archMutLabels[r.Intn(len(archMutLabels))]
			return "label " + n.ID
		}
	case 1:
		if n := pickNode(); n != nil && !n.Arch.Junction {
			switch r.Intn(3) {
			case 0:
				n.Arch.Icon, n.Arch.IconText = archMutIcons[r.Intn(len(archMutIcons))], ""
			case 1:
				n.Arch.Icon, n.Arch.IconText = "", archMutTexts[r.Intn(len(archMutTexts))]
			default:
				n.Arch.Icon, n.Arch.IconText = "", ""
			}
			return "icon " + n.ID
		}
	case 2, 3:
		*next++
		id := fmt.Sprintf("mx%d", *next)
		n := aAddService(d, id, "", "", pickGroup())
		if r.Intn(2) == 0 {
			n.Label.Raw = archMutLabels[r.Intn(len(archMutLabels))]
		}
		if r.Intn(2) == 0 {
			n.Arch.Icon = archMutIcons[r.Intn(len(archMutIcons))]
		} else if r.Intn(3) == 0 {
			n.Arch.IconText = archMutTexts[r.Intn(len(archMutTexts))]
		}
		return "add service " + id
	case 4:
		*next++
		id := fmt.Sprintf("mj%d", *next)
		g.Nodes = append(g.Nodes, &diagram.Node{ID: id, Group: pickGroup(), Arch: &diagram.ArchData{Junction: true}})
		return "add junction " + id
	case 5:
		if n := pickNode(); n != nil {
			aRemoveNode(d, n.ID)
			return "remove node " + n.ID
		}
	case 6, 7:
		if len(g.Nodes) > 0 {
			e := &diagram.Edge{From: pickNode().ID, To: pickNode().ID, FromSide: sides[r.Intn(4)], ToSide: sides[r.Intn(4)]}
			if r.Intn(2) == 0 {
				e.FromMarker = diagram.MarkerArrow
			}
			if r.Intn(2) == 0 {
				e.ToMarker = diagram.MarkerArrow
			}
			if r.Intn(2) == 0 {
				e.Label.Raw = archMutLabels[r.Intn(len(archMutLabels))]
			}
			e.FromGroup, e.ToGroup = r.Intn(4) == 0, r.Intn(4) == 0
			g.Edges = append(g.Edges, e)
			return "add edge"
		}
	case 8:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			aRemoveEdge(d, e.From, e.To)
			return "remove edge"
		}
	case 9, 10:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			e.FromSide, e.ToSide = sides[r.Intn(4)], sides[r.Intn(4)]
			return "edge sides"
		}
	case 11:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			e.FromMarker, e.ToMarker = diagram.MarkerNone, diagram.MarkerNone
			if r.Intn(2) == 0 {
				e.FromMarker = diagram.MarkerArrow
			}
			if r.Intn(2) == 0 {
				e.ToMarker = diagram.MarkerArrow
			}
			return "edge heads"
		}
	case 12:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			if r.Intn(3) == 0 {
				e.Label.Raw = ""
			} else {
				e.Label.Raw = archMutLabels[r.Intn(len(archMutLabels))]
			}
			return "edge label"
		}
	case 13:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			e.FromGroup, e.ToGroup = r.Intn(2) == 0, r.Intn(2) == 0
			return "edge boundary"
		}
	case 14:
		if n := pickNode(); n != nil {
			n.Group = pickGroup()
			return "move " + n.ID
		}
	case 15:
		if len(g.Groups) > 0 {
			gr := g.Groups[r.Intn(len(g.Groups))]
			if r.Intn(2) == 0 {
				gr.Label.Raw = archMutLabels[r.Intn(len(archMutLabels))]
			} else {
				gr.Arch.Icon = archMutIcons[r.Intn(len(archMutIcons))]
				if r.Intn(3) == 0 {
					gr.Arch.Icon = ""
				}
			}
			return "group " + gr.ID
		}
	case 16:
		*next++
		id := fmt.Sprintf("mg%d", *next)
		parent := pickGroup()
		g.Groups = append(g.Groups, &diagram.Group{ID: id, Parent: parent, Role: diagram.GroupArchGroup, Label: diagram.Text{Raw: archMutLabels[r.Intn(len(archMutLabels))]}, Arch: &diagram.ArchData{Icon: archMutIcons[r.Intn(len(archMutIcons))]}})
		for i := r.Intn(3); i > 0; i-- {
			*next++
			aAddService(d, fmt.Sprintf("mx%d", *next), "m", "cloud", id)
		}
		return "add group " + id
	case 17:
		switch r.Intn(3) {
		case 0:
			d.Title = archMutTitles[r.Intn(len(archMutTitles))]
		case 1:
			d.AccTitle = archMutTitles[r.Intn(len(archMutTitles))]
		default:
			d.AccDescr = archMutTitles[r.Intn(len(archMutTitles))]
			if r.Intn(2) == 0 {
				d.AccDescr += "\nsecond line"
			}
		}
		return "titles"
	case 18:
		if len(g.Nodes) >= 2 {
			a, b := pickNode(), pickNode()
			if a.ID != b.ID {
				g.Aligns = append(g.Aligns, diagram.ArchAlign{Dir: []string{diagram.ArchRow, diagram.ArchColumn}[r.Intn(2)], Members: []string{a.ID, b.ID}})
				return "add align"
			}
		}
	case 19:
		if len(g.Aligns) > 0 {
			i := r.Intn(len(g.Aligns))
			if r.Intn(2) == 0 {
				g.Aligns = append(g.Aligns[:i], g.Aligns[i+1:]...)
			} else {
				g.Aligns[i].Dir = []string{diagram.ArchRow, diagram.ArchColumn}[r.Intn(2)]
			}
			return "align"
		}
	}
	return "nothing"
}

func TestMutation_ArchitectureNeverBreaksSource(t *testing.T) {
	for _, dir := range archCorpusDirs {
		runMutation(t, dir, diagram.KindArchitecture, archMutate)
	}
}

// --- fuzzing ----------------------------------------------------------------------

// FuzzArchParse: whatever the text, Parse returns a document whose source map has
// no gap, whose Write is the text and which validates; and an edit that changes
// nothing writes the text again.
func FuzzArchParse(f *testing.F) {
	for _, dir := range archCorpusDirs {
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
		if d.Kind != diagram.KindArchitecture {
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

var archWordID = regexp.MustCompile(`^[a-km-qs-z_0-9][\w-]*$`)

// FuzzArchEdit: random model edits to whatever architecture diagram the fuzzer
// finds, when it reads with no raw statement and has plain ids, always give a text
// whose source map has no gap, that validates, and that reads back as the edited
// model.
func FuzzArchEdit(f *testing.F) {
	for _, dir := range archCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
		for i, name := range files {
			if b, err := os.ReadFile(name); err == nil {
				f.Add(string(b), int64(i))
			}
		}
	}
	f.Fuzz(func(t *testing.T, src string, seed int64) {
		d := Parse(src)
		if d.Kind != diagram.KindArchitecture || len(d.Raw) > 0 {
			return
		}
		for _, n := range d.Graph.Nodes {
			if !archWordID.MatchString(n.ID) || strings.HasSuffix(n.ID, "-") {
				return
			}
		}
		for _, gr := range d.Graph.Groups {
			if !archWordID.MatchString(gr.ID) {
				return
			}
		}
		r := rand.New(rand.NewSource(seed))
		next := 0
		for i := 1 + r.Intn(4); i > 0; i-- {
			archMutate(r, d, &next)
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
