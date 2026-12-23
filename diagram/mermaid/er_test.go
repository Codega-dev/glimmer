package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// erRejects lists the corpus files Mermaid 12.4.1 itself rejects, and erRaw the
// statements the reader leaves raw in the files it accepts: valid to the
// grammar, and nothing to the database.
var erRejects = map[string]string{
	"027.mmd": "an entity name cannot be empty quotes",
	"028.mmd": "a quoted name cannot hold %",
	"029.mmd": "a quoted name cannot hold a backslash",
	"101.mmd": "`xxx` is not a cardinality, so `: has` stands alone",
}

func TestERCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/er")
	if len(files) != 162 {
		t.Errorf("%d ER corpus files, want 162", len(files))
	}
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		base := filepath.Base(f)
		if at, bad := deniedIn(readFile(t, f)); bad {
			t.Errorf("%s holds a denied name at byte %d", base, at)
		}
		if d.Kind != diagram.KindER {
			t.Errorf("%s: kind %s", base, d.Kind)
		}
		if _, bad := erRejects[base]; bad {
			if len(d.Raw) != 1 {
				t.Errorf("%s: raw %q, want exactly the statement Mermaid rejects", base, rawTexts(d))
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
}

func erEdges(d *diagram.Doc) string {
	var out []string
	for _, e := range d.Graph.Edges {
		out = append(out, fmt.Sprintf("%s>%s", e.From, e.To))
	}
	return strings.Join(out, " ")
}

func erAttrList(n *diagram.Node) string {
	var out []string
	for _, a := range erAttrs(n) {
		out = append(out, strings.Join([]string{a.Type, a.Name, strings.Join(a.Keys, "+"), a.Comment}, "/"))
	}
	return strings.Join(out, "|")
}

func TestERRead_Entities(t *testing.T) {
	d := mustParse(t, "erDiagram\n  A\n  \"two words\"\n  p[Person]\n  a[\"Customer Account\"]\n  p[Other]\n  \"end\"\n  DUCK-àáâ\n  12\n  u\n  2.5\n  _foo\n  \"This **is** _Markdown_\"\n  1\n")
	if got := strings.Join(nodeIDs(d), "|"); got != "A|two words|p|a|end|DUCK-àáâ|12|u|2.5|_foo|This **is** _Markdown_|1" || len(d.Raw) != 0 {
		t.Errorf("nodes %s", got)
	}
	// The first alias an entity gets is the one it keeps.
	if p := nodeOf(t, d, "p"); p.Label.Raw != "Person" {
		t.Errorf("p label %q", p.Label.Raw)
	}
	if a := nodeOf(t, d, "a"); a.Label.Raw != "Customer Account" {
		t.Errorf("a label %q", a.Label.Raw)
	}
	if nodeOf(t, d, "A").Label.Raw != "A" || nodeOf(t, d, "A").Entity == nil {
		t.Error("an entity without an alias is its name, with an empty payload")
	}
	// An alias on a later mention of an entity that had none.
	d = mustParse(t, "erDiagram\n  A ||--o{ B : has\n  B[Beta]\n")
	if nodeOf(t, d, "B").Label.Raw != "Beta" {
		t.Errorf("late alias %q", nodeOf(t, d, "B").Label.Raw)
	}
	// Words that are statements or cardinalities are names only in quotes, and a
	// name is case-sensitive though the keywords are not.
	d = mustParse(t, "erDiagram\n  ErDiagram\n  a\n  A\n")
	if len(d.Raw) == 0 && len(d.Graph.Nodes) != 3 {
		t.Errorf("nodes %v", nodeIDs(d))
	}
	d = mustParse(t, "ERDIAGRAM\n  A\n")
	if d.Kind != diagram.KindUnsupported {
		t.Errorf("a detector is case-sensitive: %s", d.Kind)
	}
}

func TestERRead_Attributes(t *testing.T) {
	d := mustParse(t, `erDiagram
  CUSTOMER {
    string name
    string? alias UK "optional display name"
    int customer_number PK, FK "comment1"
    datetime start PK,UK, FK
    datetime end PK , UK "comm"
    string[] readers FK
    character(10) isbn FK
    type~T~ type~option~T~ readable "comment"
    `+"`my.type`"+` address
    string `+"`geo.accuracy`"+` pk "the comment"
    public.geometry(point,4326) location
    id *the_Primary_Key
  }
  CUSTOMER {
    float price
  }
  EMPTY {}
  SAME { string x } SAME { string y }
`)
	want := "string/name//|string?/alias/UK/optional display name|int/customer_number/PK+FK/comment1|datetime/start/PK+UK+FK/|datetime/end/PK+UK/comm|string[]/readers/FK/|character(10)/isbn/FK/|type~T~ type~option~T~/readable//comment|my.type/address//|string/geo.accuracy/pk/the comment|public.geometry(point,4326)/location//|id/*the_Primary_Key//|float/price//"
	if got := erAttrList(nodeOf(t, d, "CUSTOMER")); got != want {
		t.Errorf("attributes\n got %s\nwant %s", got, want)
	}
	if got := erAttrList(nodeOf(t, d, "EMPTY")); got != "" {
		t.Errorf("empty block: %q", got)
	}
	if got := erAttrList(nodeOf(t, d, "SAME")); got != "string/x//|string/y//" {
		t.Errorf("blocks of one entity run on: %q", got)
	}
	// The statements: one for a header, one per attribute, one for the brace, so
	// an edit touches one line.
	var kinds []string
	for _, st := range Parse("erDiagram\nA {\n  int x\n  int y\n}\n").Source.Stmts {
		kinds = append(kinds, st.Kind)
	}
	if got := strings.Join(kinds, " "); got != "header entity attribute attribute subgraph-end" {
		t.Errorf("statement kinds %s", got)
	}
}

func TestERRead_Relationships(t *testing.T) {
	type m = diagram.Marker
	for _, c := range []struct {
		src      string
		from, to m
		solid    bool
	}{
		{"||--o{", diagram.MarkerOne, diagram.MarkerZeroOrMore, true},
		{"|o..o|", diagram.MarkerZeroOrOne, diagram.MarkerZeroOrOne, false},
		{"}|--|{", diagram.MarkerOneOrMore, diagram.MarkerOneOrMore, true},
		{"}o..||", diagram.MarkerZeroOrMore, diagram.MarkerOne, false},
		{"one or zero to many", diagram.MarkerZeroOrOne, diagram.MarkerZeroOrMore, true},
		{"one or many optionally to zero or one", diagram.MarkerOneOrMore, diagram.MarkerZeroOrOne, false},
		{"zero or more to zero or many", diagram.MarkerZeroOrMore, diagram.MarkerZeroOrMore, true},
		{"many(0) to many(1)", diagram.MarkerZeroOrMore, diagram.MarkerOneOrMore, true},
		{"many optionally to one", diagram.MarkerZeroOrMore, diagram.MarkerOne, false},
		{"only one optionally to 1+", diagram.MarkerOne, diagram.MarkerOneOrMore, false},
		{"0+ optionally to 1", diagram.MarkerZeroOrMore, diagram.MarkerOne, false},
		{"1 to one or more", diagram.MarkerOne, diagram.MarkerOneOrMore, true},
		{"u--o{", diagram.MarkerMDParent, diagram.MarkerZeroOrMore, true},
		{"1--one or more", diagram.MarkerOne, diagram.MarkerOneOrMore, true},
		{"1..one or more", diagram.MarkerOne, diagram.MarkerOneOrMore, false},
		{"1.-one or more", diagram.MarkerOne, diagram.MarkerOneOrMore, false},
		{"1-.one or more", diagram.MarkerOne, diagram.MarkerOneOrMore, false},
	} {
		d := mustParse(t, "erDiagram\nA "+c.src+" B : has\n")
		if len(d.Raw) != 0 || len(d.Graph.Edges) != 1 {
			t.Errorf("%q: raw %q edges %d", c.src, rawTexts(d), len(d.Graph.Edges))
			continue
		}
		e := d.Graph.Edges[0]
		line := diagram.LineDotted
		if c.solid {
			line = diagram.LineSolid
		}
		if e.FromMarker != c.from || e.ToMarker != c.to || e.Line != line || e.From != "A" || e.To != "B" || e.Label.Raw != "has" || e.MinLen != 1 || e.Key != "e0" {
			t.Errorf("%q: %+v", c.src, e)
		}
	}
	// Roles: bare, quoted, empty; and the ends can be the same entity.
	d := mustParse(t, "erDiagram\nA ||--|{ B : places\nA ||--|{ B : \"insured for\"\nB ||--|| B : \"\"\nA }o--o{ C : x1\n")
	var roles []string
	for _, e := range d.Graph.Edges {
		roles = append(roles, e.Label.Raw)
	}
	if got := strings.Join(roles, "|"); got != "places|insured for||x1" || erEdges(d) != "A>B A>B B>B A>C" {
		t.Errorf("roles %q edges %s", got, erEdges(d))
	}
	// A relationship names its entities, which then exist.
	if got := strings.Join(nodeIDs(d), " "); got != "A B C" {
		t.Errorf("nodes %s", got)
	}
	// A cardinality needs room: `|o` followed by a word is not one, and `1` in
	// a word is not a cardinality.
	d = mustParse(t, "erDiagram\n|oo ||--|| B : x\n")
	if len(d.Raw) == 0 {
		t.Error("`|oo` read as a name")
	}
	// Two relationships on one line; the grammar needs no separator.
	d = mustParse(t, "erDiagram\nA ||--|| B : x C ||--|| D : y\n")
	if erEdges(d) != "A>B C>D" {
		t.Errorf("one line, two relationships: %s", erEdges(d))
	}
}

func TestERRead_Styles(t *testing.T) {
	d := mustParse(t, "erDiagram\n  classDef hot fill:#f96,stroke: #333, color: pink\n  classDef a,b stroke-width:4px\n  classDef hot stroke-dasharray: 5 5\n  CUSTOMER:::hot\n  ORDER:::hot,a {\n    int id\n  }\n  X ||--|| Y:::b : l\n  class CUSTOMER cold, extra\n  style CUSTOMER fill:red\n  style CUSTOMER,ORDER stroke:blue\n")
	if got := strings.Join(d.ClassOrder, " "); got != "hot a b" {
		t.Errorf("class order %s", got)
	}
	if got := styleSrc(d.Classes["hot"].Style.Decls); got != "fill:#f96,stroke:#333,color:pink,stroke-dasharray:55" {
		t.Errorf("hot = %s (a space between style words is gone, as Mermaid has it)", got)
	}
	if c := nodeOf(t, d, "CUSTOMER"); strings.Join(c.Classes, ",") != "hot,cold,extra" || styleSrc(c.Style.Decls) != "fill:red,stroke:blue" {
		t.Errorf("CUSTOMER classes %v style %s", c.Classes, styleSrc(c.Style.Decls))
	}
	if o := nodeOf(t, d, "ORDER"); strings.Join(o.Classes, ",") != "hot,a" || styleSrc(o.Style.Decls) != "stroke:blue" {
		t.Errorf("ORDER classes %v style %s", o.Classes, styleSrc(o.Style.Decls))
	}
	if y := nodeOf(t, d, "Y"); strings.Join(y.Classes, ",") != "b" {
		t.Errorf("Y classes %v", y.Classes)
	}
	// A class named twice is named once.
	d = mustParse(t, "erDiagram\n  A:::x\n  class A x\n")
	if got := nodeOf(t, d, "A").Classes; len(got) != 1 {
		t.Errorf("classes %v", got)
	}
	// `class` takes one list of names: what follows is the next statement.
	d = mustParse(t, "erDiagram\n  A\n  class A a b\n")
	if strings.Join(nodeOf(t, d, "A").Classes, ",") != "a" || len(d.Graph.Nodes) != 2 {
		t.Errorf("class A a b: %v %v", nodeOf(t, d, "A").Classes, nodeIDs(d))
	}
	// A class or style of a name nothing declared yet does nothing, and says so
	// by being raw; once the entity is there it counts.
	d = mustParse(t, "erDiagram\n  class Ghost hot\n  style Ghost fill:red\n  Ghost\n  class Ghost cold\n")
	if len(d.Raw) != 2 || strings.Join(nodeOf(t, d, "Ghost").Classes, ",") != "cold" || len(nodeOf(t, d, "Ghost").Style.Decls) != 0 {
		t.Errorf("raw %q ghost %+v", rawTexts(d), nodeOf(t, d, "Ghost"))
	}
	// A style value the lexer cannot read is raw too.
	d = mustParse(t, "erDiagram\n  A\n  style A fill:rgb(1,2,3)\n")
	if len(d.Raw) != 1 || len(nodeOf(t, d, "A").Style.Decls) != 0 {
		t.Errorf("raw %q", rawTexts(d))
	}
}

func TestERRead_DocLines(t *testing.T) {
	d := mustParse(t, "---\ntitle: Order example\n---\nerDiagram\n  accTitle: The title\n  accDescr {\n     first\n     second\n  }\n  direction RL\n  A ||--o{ B : has\n  Direction lr\n  accTitle: Second\n")
	if d.Title != "Order example" || d.AccTitle != "Second" || d.AccDescr != "first\nsecond" || d.Direction != diagram.DirLR {
		t.Errorf("title %q acc %q %q dir %v", d.Title, d.AccTitle, d.AccDescr, d.Direction)
	}
	d = mustParse(t, "erDiagram\n  accDescr: one line\n  A\n")
	if d.AccDescr != "one line" || d.Direction != diagram.DirUnset {
		t.Errorf("acc %q dir %v", d.AccDescr, d.Direction)
	}
	// A line that holds `direction XX` anywhere is a direction statement, and one
	// on the header line is not a diagram.
	d = mustParse(t, "erDiagram direction LR\nA\n")
	if d.Kind != diagram.KindER || len(d.Raw) == 0 {
		t.Errorf("kind %s raw %q", d.Kind, rawTexts(d))
	}
	// An empty accDescr block makes no statement.
	d = mustParse(t, "erDiagram\n  accDescr {}\n  A\n")
	if len(d.Raw) != 1 || d.AccDescr != "" {
		t.Errorf("raw %q acc %q", rawTexts(d), d.AccDescr)
	}
	// A comment line is not a statement; one after a statement is its own.
	d = mustParse(t, "erDiagram\n  %% a comment\n  A ||--o{ B : has\n")
	if len(d.Raw) != 0 || len(d.Graph.Edges) != 1 {
		t.Errorf("raw %q", rawTexts(d))
	}
	d = mustParse(t, "erDiagram\n  A %% trailing\n")
	if len(d.Raw) == 0 {
		t.Error("a trailing comment is an error to the grammar")
	}
}

func TestERRead_Subgraphs(t *testing.T) {
	d := mustParse(t, "erDiagram\n  direction LR\n  subgraph outer [The outer]\n    direction TB\n    A\n    subgraph inner\n      B ||--o{ C : has\n    end\n  end\n  subgraph \"Some Title\"\n    D\n  end\n  outer ||--|| D : links\n")
	if got := strings.Join(groupIDs(d), "|"); got != "outer|inner|Some Title" {
		t.Errorf("groups %s", got)
	}
	o, in := groupOf(t, d, "outer"), groupOf(t, d, "inner")
	if o.Label.Raw != "The outer" || o.Direction != diagram.DirTB || o.Parent != "" || o.Role != diagram.GroupPlain {
		t.Errorf("outer %+v", o)
	}
	if in.Parent != "outer" || in.Label.Raw != "inner" || in.Direction != diagram.DirUnset {
		t.Errorf("inner %+v", in)
	}
	for id, want := range map[string]string{"A": "outer", "B": "inner", "C": "inner", "D": "Some Title"} {
		if got := nodeOf(t, d, id).Group; got != want {
			t.Errorf("%s is in %q, want %q", id, got, want)
		}
	}
	if e := d.Graph.Edges[1]; e.From != "outer" || e.To != "D" {
		t.Errorf("an edge to a subgraph: %+v", e)
	}
	// An entity named like a subgraph is the subgraph; inside its own body a
	// subgraph is not yet there, so a relationship there joins entities.
	d = mustParse(t, "erDiagram\n  subgraph A\n    A ||--o{ B : has\n  end\n")
	if got := strings.Join(nodeIDs(d), " "); got != "B" || d.Graph.Edges[0].From != "A" || nodeOf(t, d, "B").Group != "A" || groupOf(t, d, "A").Parent != "" {
		t.Errorf("nodes %s edges %s", got, erEdges(d))
	}
	// Containment cannot loop.
	d = mustParse(t, "erDiagram\n  subgraph A\n    subgraph B\n      A\n    end\n  end\n")
	if groupOf(t, d, "B").Parent != "A" || groupOf(t, d, "A").Parent != "" {
		t.Errorf("A in %q, B in %q", groupOf(t, d, "A").Parent, groupOf(t, d, "B").Parent)
	}
	// An entity is in the first subgraph that lists it, the inner one.
	d = mustParse(t, "erDiagram\n  subgraph s1\n    X\n  end\n  subgraph s2\n    X\n    Y\n  end\n")
	if nodeOf(t, d, "X").Group != "s1" || nodeOf(t, d, "Y").Group != "s2" {
		t.Errorf("X in %q, Y in %q", nodeOf(t, d, "X").Group, nodeOf(t, d, "Y").Group)
	}
	// classes and styles of a subgraph, and a name the statements inside it list
	// as a member (Mermaid's database holds the value of an accTitle there).
	d = mustParse(t, "erDiagram\n  subgraph G\n    X\n    accTitle: Z\n  end\n  Z\n  classDef c fill:red\n  class G c\n  style G stroke:blue\n")
	if g := groupOf(t, d, "G"); strings.Join(g.Classes, ",") != "c" || styleSrc(g.Style.Decls) != "stroke:blue" {
		t.Errorf("G %+v", g)
	}
	if nodeOf(t, d, "Z").Group != "G" {
		t.Errorf("Z in %q", nodeOf(t, d, "Z").Group)
	}
	// No `end`: the first line is raw and the lines after it are read as top-level statements.
	d = mustParse(t, "erDiagram\n  subgraph G\n  A ||--o{ B : has\n")
	if len(d.Raw) != 1 || len(d.Graph.Groups) != 0 || len(d.Graph.Edges) != 1 {
		t.Errorf("raw %q groups %d edges %d", rawTexts(d), len(d.Graph.Groups), len(d.Graph.Edges))
	}
	// A stray `end` is raw.
	d = mustParse(t, "erDiagram\n  A\n  end\n")
	if len(d.Raw) != 1 {
		t.Errorf("raw %q", rawTexts(d))
	}
}

func groupIDs(d *diagram.Doc) []string {
	var out []string
	for _, g := range d.Graph.Groups {
		out = append(out, g.ID)
	}
	return out
}

func TestERRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "erDiagram\n  direction LR\n  A:::c ||--o{ B : has\n  A[a]\n  A {\n    int x\n  }\n  subgraph G\n    C\n  end\n  classDef c fill:red\n  class B c\n  style B fill:blue\n  accTitle: t\n")
	var kinds []string
	for _, st := range d.Source.Stmts {
		if st.Kind != "blank" {
			kinds = append(kinds, st.Kind)
		}
	}
	want := "header direction edge node entity attribute subgraph-end subgraph node subgraph-end classDef class style accTitle"
	if got := strings.Join(kinds, " "); got != want {
		t.Errorf("kinds\n got %s\nwant %s", got, want)
	}
	refs := func(i int) string {
		var out []string
		for _, r := range d.Source.Stmts[i].Refs {
			out = append(out, r.Elem+"/"+r.Part)
		}
		return strings.Join(out, " ")
	}
	if got := refs(2); !strings.Contains(got, "edge:e0/decl") || !strings.Contains(got, "node:A/classes") || !strings.Contains(got, "node:B/decl") {
		t.Errorf("edge refs %s", got)
	}
	if got := refs(3); !strings.Contains(got, "node:A/label") {
		t.Errorf("alias refs %s", got)
	}
	if got := refs(5); !strings.Contains(got, "node:A/attr:0") {
		t.Errorf("attribute refs %s", got)
	}
}

func TestERRead_Positions(t *testing.T) {
	d := mustParse(t, readFile(t, filepath.Join("testdata", "edits", "er", "positions.mmd")))
	if p := nodeOf(t, d, "A").Pos; p == nil || *p != (diagram.Point{X: 10, Y: 20}) {
		t.Errorf("A at %v", p)
	}
}

// Text Mermaid cannot read, in every cut: the reader never panics, and what it
// cannot read is raw.
func TestERRead_Garbage(t *testing.T) {
	for _, src := range []string{
		"erDiagram\n  A {\n", "erDiagram\n  }\n  A ||--\n  B", "erDiagram\n  subgraph\n", "erDiagram\n  A {\n  string `open\n}\n",
		"erDiagram\n  A ||--o{ B :\n", "erDiagram\n  A[\n", "erDiagram\n  classDef\n", "erDiagram\n  style A\n", "erDiagram\n  accDescr {\n",
		"erDiagram\n  A:::\n", "erDiagram\n  A ||--o{ B : has\n  C ||\n", "erDiagram\n  \"open\n", "erDiagram\n  A { B { int x } }\n",
	} {
		d := mustParse(t, src)
		if len(d.Raw) == 0 {
			t.Errorf("%q read whole", src)
		}
	}
}

// --- writing ----------------------------------------------------------------------

func attrsOf(d *diagram.Doc, id string) *[]diagram.EntityAttribute {
	n := node(d, id)
	if n.Entity == nil {
		n.Entity = &diagram.EntityData{}
	}
	return &n.Entity.Attributes
}

var erEditCases = []editCase{
	{"alias-added", "basic", func(d *diagram.Doc) { node(d, "ORDER").Label.Raw = "Purchase" },
		nil, []string{"ORDER[Purchase]"}},
	{"alias-changed", "basic", func(d *diagram.Doc) { node(d, "c").Label.Raw = "Basket" },
		[]string{"c[Cart] {}"}, []string{"c[Basket] {}"}},
	{"alias-quoted", "basic", func(d *diagram.Doc) { node(d, "c").Label.Raw = "Shopping cart" },
		[]string{"c[Cart] {}"}, []string{`c["Shopping cart"] {}`}},
	{"alias-removed", "basic", func(d *diagram.Doc) { node(d, "c").Label.Raw = "c" },
		[]string{"c[Cart] {}"}, []string{"c {}"}},
	{"edge-label", "basic", func(d *diagram.Doc) { edgeBetween(d, "CUSTOMER", "ORDER").Label.Raw = "orders" },
		[]string{"CUSTOMER ||--o{ ORDER : places"}, []string{"CUSTOMER ||--o{ ORDER : orders"}},
	{"edge-label-quoted", "basic", func(d *diagram.Doc) { edgeBetween(d, "CUSTOMER", "ORDER").Label.Raw = "buys items" },
		[]string{"CUSTOMER ||--o{ ORDER : places"}, []string{`CUSTOMER ||--o{ ORDER : "buys items"`}},
	{"edge-label-empty", "basic", func(d *diagram.Doc) { edgeBetween(d, "ORDER", "LINE-ITEM").Label.Raw = "" },
		[]string{"ORDER ||--|{ LINE-ITEM : contains"}, []string{`ORDER ||--|{ LINE-ITEM : ""`}},
	{"cardinality", "basic", func(d *diagram.Doc) { edgeBetween(d, "CUSTOMER", "ORDER").ToMarker = diagram.MarkerZeroOrOne },
		[]string{"CUSTOMER ||--o{ ORDER : places"}, []string{"CUSTOMER ||--o| ORDER : places"}},
	{"line-dotted", "basic", func(d *diagram.Doc) { edgeBetween(d, "ORDER", "LINE-ITEM").Line = diagram.LineDotted },
		[]string{"ORDER ||--|{ LINE-ITEM : contains"}, []string{"ORDER ||..|{ LINE-ITEM : contains"}},
	{"edge-added", "basic", func(d *diagram.Doc) {
		e := addEdge(d, "LINE-ITEM", "c")
		e.Label.Raw, e.FromMarker, e.ToMarker = "in", diagram.MarkerOne, diagram.MarkerZeroOrMore
	}, nil, []string{"LINE-ITEM ||--o{ c : in"}},
	{"edge-removed", "basic", func(d *diagram.Doc) { removeEdge(d, "CUSTOMER", "ORDER") },
		[]string{"CUSTOMER ||--o{ ORDER : places"}, nil},
	{"node-added", "basic", func(d *diagram.Doc) { addNode(d, "DELIVERY", "DELIVERY", "") },
		nil, []string{"DELIVERY"}},
	{"node-added-with-attrs", "basic", func(d *diagram.Doc) {
		n := addNode(d, "DELIVERY", "Delivery", "")
		n.Entity = &diagram.EntityData{Attributes: []diagram.EntityAttribute{{Type: "string", Name: "address", Keys: []string{"PK", "FK"}, Comment: "where to"}, {Type: "date?", Name: "due"}}}
	}, nil, []string{"DELIVERY[Delivery] {", "string address PK, FK \"where to\"", "date? due", "}"}},
	{"node-removed", "basic", func(d *diagram.Doc) { removeNode(d, "LINE-ITEM") },
		[]string{"ORDER ||--|{ LINE-ITEM : contains", "LINE-ITEM"}, nil},
	{"node-removed-with-block", "basic", func(d *diagram.Doc) { removeNode(d, "ORDER") },
		[]string{"CUSTOMER ||--o{ ORDER : places", "ORDER ||--|{ LINE-ITEM : contains", "ORDER {", "int id PK", "}"}, nil},
	{"attr-added-end", "basic", func(d *diagram.Doc) {
		a := attrsOf(d, "CUSTOMER")
		*a = append(*a, diagram.EntityAttribute{Type: "date", Name: "born"})
	}, nil, []string{"date born"}},
	{"attr-added-middle", "basic", func(d *diagram.Doc) {
		a := attrsOf(d, "CUSTOMER")
		*a = []diagram.EntityAttribute{(*a)[0], {Type: "int", Name: "ref", Keys: []string{"FK"}}, (*a)[1], (*a)[2]}
	}, nil, []string{"int ref FK"}},
	{"attr-removed", "basic", func(d *diagram.Doc) {
		a := attrsOf(d, "CUSTOMER")
		*a = []diagram.EntityAttribute{(*a)[0], (*a)[2]}
	}, []string{`string email "contact"`}, nil},
	{"attr-changed", "basic", func(d *diagram.Doc) { (*attrsOf(d, "CUSTOMER"))[2].Type = "text" },
		[]string{"int age"}, []string{"text age"}},
	{"attr-key-added", "basic", func(d *diagram.Doc) { (*attrsOf(d, "CUSTOMER"))[2].Keys = []string{"UK"} },
		[]string{"int age"}, []string{"int age UK"}},
	{"attr-comment-removed", "basic", func(d *diagram.Doc) { (*attrsOf(d, "CUSTOMER"))[1].Comment = "" },
		[]string{`string email "contact"`}, []string{"string email"}},
	{"attr-block-created", "basic", func(d *diagram.Doc) {
		*attrsOf(d, "LINE-ITEM") = []diagram.EntityAttribute{{Type: "int", Name: "qty"}}
	}, nil, []string{"LINE-ITEM {", "int qty", "}"}},
	{"attr-into-empty-block", "basic", func(d *diagram.Doc) {
		*attrsOf(d, "c") = []diagram.EntityAttribute{{Type: "int", Name: "items"}}
	}, []string{"c[Cart] {}"}, []string{"c[Cart] {", "int items", "}"}},
	{"direction", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirTB },
		[]string{"direction LR"}, []string{"direction TB"}},
	{"direction-cleared", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirUnset },
		[]string{"direction LR"}, nil},
	{"acc-title-added", "basic", func(d *diagram.Doc) { d.AccTitle = "Shop" },
		nil, []string{"accTitle: Shop"}},
	{"positions-new", "basic", func(d *diagram.Doc) { node(d, "CUSTOMER").Pos = &diagram.Point{X: 1, Y: 2} },
		nil, []string{"%% glimmer: pos CUSTOMER 1,2"}},
	{"class-added", "styles", func(d *diagram.Doc) { n := node(d, "C"); n.Classes = append(n.Classes, "hot") },
		nil, []string{"class C hot"}},
	{"class-appended", "styles", func(d *diagram.Doc) { n := node(d, "B"); n.Classes = append(n.Classes, "hot") },
		nil, []string{"class B hot"}},
	{"class-removed-inline", "styles", func(d *diagram.Doc) { node(d, "A").Classes = nil },
		[]string{"A:::hot ||--o{ B : has"}, []string{"A ||--o{ B : has"}},
	{"class-removed-statement", "styles", func(d *diagram.Doc) { node(d, "B").Classes = nil },
		[]string{"class B cold"}, nil},
	{"class-replaced", "styles", func(d *diagram.Doc) { node(d, "B").Classes = []string{"hot"} },
		[]string{"class B cold"}, []string{"class B hot"}},
	{"class-dropped-from-list", "styles", func(d *diagram.Doc) { node(d, "D").Classes = []string{"cold"} },
		[]string{"class D hot,cold"}, []string{"class D cold"}},
	{"classdef-changed", "styles", func(d *diagram.Doc) { d.Classes["hot"].Style = setStyle("fill:#f00,stroke:#333") },
		[]string{"classDef hot fill:#f96,stroke:#333"}, []string{"classDef hot fill:#f00,stroke:#333"}},
	{"classdef-added", "styles", func(d *diagram.Doc) {
		d.Classes["warn"] = &diagram.ClassDef{Name: "warn", Style: setStyle("fill:#ff0")}
		d.ClassOrder = append(d.ClassOrder, "warn")
	}, nil, []string{"classDef warn fill:#ff0"}},
	{"style-changed", "styles", func(d *diagram.Doc) { node(d, "A").Style = setStyle("stroke-width:6px") },
		[]string{"style A stroke-width:4px"}, []string{"style A stroke-width:6px"}},
	{"style-added", "styles", func(d *diagram.Doc) { node(d, "B").Style = setStyle("fill:#fff") },
		nil, []string{"style B fill:#fff"}},
	{"style-removed", "styles", func(d *diagram.Doc) { node(d, "A").Style = diagram.Style{} },
		[]string{"style A stroke-width:4px"}, nil},
	{"acc-title", "styles", func(d *diagram.Doc) { d.AccTitle = "Other" },
		[]string{"accTitle: Shop"}, []string{"accTitle: Other"}},
	{"group-label", "groups", func(d *diagram.Doc) { group(d, "Sales").Label.Raw = "Revenue" },
		[]string{"subgraph Sales [Sales team]"}, []string{"subgraph Sales [Revenue]"}},
	{"group-label-added", "groups", func(d *diagram.Doc) { group(d, "Ops").Label.Raw = "Operations" },
		[]string{"subgraph Ops"}, []string{"subgraph Ops [Operations]"}},
	{"group-label-removed", "groups", func(d *diagram.Doc) { group(d, "Sales").Label.Raw = "Sales" },
		[]string{"subgraph Sales [Sales team]"}, []string{"subgraph Sales"}},
	{"group-direction", "groups", func(d *diagram.Doc) { group(d, "Ops").Direction = diagram.DirLR },
		nil, []string{"direction LR"}},
	{"group-direction-changed", "groups", func(d *diagram.Doc) { group(d, "Sales").Direction = diagram.DirRL },
		[]string{"direction LR"}, []string{"direction RL"}},
	{"group-node-added", "groups", func(d *diagram.Doc) { addNode(d, "BIN", "BIN", "Ops") },
		nil, []string{"BIN"}},
	{"group-nested-node-added", "groups", func(d *diagram.Doc) { addNode(d, "BOLT", "BOLT", "Inner") },
		nil, []string{"BOLT"}},
	{"group-added", "groups", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Fresh", Label: diagram.Text{Raw: "Fresh"}})
		addNode(d, "F1", "F1", "Fresh")
	}, nil, []string{"subgraph Fresh", "F1", "end"}},
	{"edge-label-in-group", "groups", func(d *diagram.Doc) { edgeBetween(d, "CUSTOMER", "ORDER").Label.Raw = "buys" },
		[]string{"CUSTOMER ||--o{ ORDER : places"}, []string{"CUSTOMER ||--o{ ORDER : buys"}},
	{"positions-changed", "positions", func(d *diagram.Doc) { node(d, "A").Pos = &diagram.Point{X: 11, Y: 21} },
		[]string{"%% glimmer: pos A 10,20", "%% glimmer: pos GONE 1,1"}, []string{"%% glimmer: pos A 11,21"}},
}

func TestEdit_ER(t *testing.T) {
	for _, c := range erEditCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "er")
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

func TestEdit_ERStableAndCRLF(t *testing.T) {
	for _, c := range erEditCases {
		dir := filepath.Join("testdata", "edits", "er")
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

func TestEdit_ERNoFinalNewline(t *testing.T) {
	src := "erDiagram\n    A ||--o{ B : has\n    B ||--|| C : owns"
	for name, edit := range map[string]func(d *diagram.Doc){
		"label of the last line": func(d *diagram.Doc) { edgeBetween(d, "B", "C").Label.Raw = "x" },
		"new node":               func(d *diagram.Doc) { addNode(d, "E", "E", "") },
		"new edge": func(d *diagram.Doc) {
			e := addEdge(d, "A", "C")
			e.Label.Raw, e.FromMarker, e.ToMarker = "n", diagram.MarkerOne, diagram.MarkerOne
		},
		"last edge removed": func(d *diagram.Doc) { removeEdge(d, "B", "C") },
		"attribute added": func(d *diagram.Doc) {
			*attrsOf(d, "C") = []diagram.EntityAttribute{{Type: "int", Name: "n"}}
		},
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "erDiagram\n    A ||--o{ B : has\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_ERRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "er", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 3 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	node(d, "C").Label.Raw = "See"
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
	node(d, "A").Group = "Nowhere"
	d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Nowhere", Label: diagram.Text{Raw: "Nowhere"}})
	out, _ = write(d)
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
}

// A document written from code reads back as the same model.
func TestWrite_ERCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindER, Direction: diagram.DirLR, Title: "Demo", AccTitle: "Acc", Graph: &diagram.GraphData{}}
	d.Graph.Groups = []*diagram.Group{
		{ID: "Outer", Label: diagram.Text{Raw: "Outer name"}, Direction: diagram.DirTB},
		{ID: "Inner", Parent: "Outer", Label: diagram.Text{Raw: "Inner"}},
	}
	n := func(id, label, g string) *diagram.Node {
		x := &diagram.Node{ID: id, Label: diagram.Text{Raw: label}, Group: g}
		d.Graph.Nodes = append(d.Graph.Nodes, x)
		return x
	}
	n("A", "A", "")
	b := n("B", "The B", "Outer")
	b.Entity = &diagram.EntityData{Attributes: []diagram.EntityAttribute{
		{Type: "string", Name: "id", Keys: []string{"PK"}, Comment: "the key"},
		{Type: "my type", Name: "weird name"},
		{Type: "int?", Name: "n", Keys: []string{"FK", "UK"}},
	}}
	c := n("C", "C", "Inner")
	c.Classes = []string{"hot"}
	c.Style = setStyle("fill:#fff")
	n("two words", "two words", "")
	n("to", "to", "")
	d.Classes = map[string]*diagram.ClassDef{"hot": {Name: "hot", Style: setStyle("fill:#f96")}}
	d.ClassOrder = []string{"hot"}
	ed := func(from, to, label string, l, r diagram.Marker, line diagram.LineKind) {
		d.Graph.Edges = append(d.Graph.Edges, &diagram.Edge{From: from, To: to, MinLen: 1, Label: diagram.Text{Raw: label}, FromMarker: l, ToMarker: r, Line: line})
	}
	ed("A", "B", "has", diagram.MarkerOne, diagram.MarkerZeroOrMore, diagram.LineSolid)
	ed("B", "C", "two words", diagram.MarkerZeroOrOne, diagram.MarkerOneOrMore, diagram.LineDotted)
	ed("two words", "to", "", diagram.MarkerMDParent, diagram.MarkerOne, diagram.LineSolid)
	ed("A", "Outer", "group", diagram.MarkerOne, diagram.MarkerOne, diagram.LineSolid)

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
	if again, _ := write(re); again != out {
		t.Errorf("writing the reparsed text again changes it:\n%s\n--- then\n%s", out, again)
	}
}

// --- mutation -----------------------------------------------------------------------

var erMutLabels = []string{"Plain", "Two  spaces", "café", "x", "1", "a-b", "end", "to", "u", "many", "has own", "a.b"}

var erMutAttrs = []diagram.EntityAttribute{
	{Type: "string", Name: "id", Keys: []string{"PK"}},
	{Type: "int", Name: "n"},
	{Type: "varchar(5)", Name: "code", Comment: "five"},
	{Type: "date?", Name: "born", Keys: []string{"FK", "UK"}, Comment: "when"},
	{Type: "my type", Name: "first name"},
}

var erMutMarkers = []diagram.Marker{diagram.MarkerOne, diagram.MarkerZeroOrOne, diagram.MarkerZeroOrMore, diagram.MarkerOneOrMore}

func erMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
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
	switch k := r.Intn(15); k {
	case 0:
		if n := pickNode(); n != nil {
			n.Label.Raw = erMutLabels[r.Intn(len(erMutLabels))]
			return "label " + n.ID
		}
	case 1, 2:
		*next++
		id := fmt.Sprintf("Mx%d", *next)
		n := addNode(d, id, id, pickGroup())
		if r.Intn(2) == 0 {
			n.Label.Raw = erMutLabels[r.Intn(len(erMutLabels))]
		}
		if r.Intn(2) == 0 {
			n.Entity = &diagram.EntityData{Attributes: []diagram.EntityAttribute{erMutAttrs[r.Intn(len(erMutAttrs))], erMutAttrs[r.Intn(len(erMutAttrs))]}}
		}
		return "add node " + id
	case 3:
		if n := pickNode(); n != nil {
			removeNode(d, n.ID)
			return "remove node " + n.ID
		}
	case 4, 5:
		if len(g.Nodes) > 0 {
			a, b := g.Nodes[r.Intn(len(g.Nodes))], g.Nodes[r.Intn(len(g.Nodes))]
			e := addEdge(d, a.ID, b.ID)
			e.FromMarker, e.ToMarker = erMutMarkers[r.Intn(4)], erMutMarkers[r.Intn(4)]
			if r.Intn(2) == 0 {
				e.Line = diagram.LineDotted
			}
			e.Label.Raw = erMutLabels[r.Intn(len(erMutLabels))]
			return "add edge"
		}
	case 6:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			removeEdge(d, e.From, e.To)
			return "remove edge"
		}
	case 7:
		if len(g.Edges) > 0 {
			g.Edges[r.Intn(len(g.Edges))].Label.Raw = erMutLabels[r.Intn(len(erMutLabels))]
			return "edge label"
		}
	case 8:
		if len(g.Edges) > 0 {
			e := g.Edges[r.Intn(len(g.Edges))]
			e.FromMarker, e.ToMarker = erMutMarkers[r.Intn(4)], erMutMarkers[r.Intn(4)]
			if r.Intn(2) == 0 {
				e.Line = diagram.LineSolid
			} else {
				e.Line = diagram.LineDotted
			}
			return "edge look"
		}
	case 9:
		d.Direction = []diagram.Direction{diagram.DirUnset, diagram.DirTB, diagram.DirLR, diagram.DirRL}[r.Intn(4)]
		return "direction"
	case 10:
		if n := pickNode(); n != nil {
			name := "mx"
			if d.Classes[name] == nil {
				if d.Classes == nil {
					d.Classes = map[string]*diagram.ClassDef{}
				}
				d.Classes[name] = &diagram.ClassDef{Name: name, Style: setStyle("fill:#cfc")}
				d.ClassOrder = append(d.ClassOrder, name)
			}
			if len(n.Classes) > 0 && r.Intn(2) == 0 {
				n.Classes = nil
			} else if len(n.Classes) == 0 {
				n.Classes = append(n.Classes, name)
			}
			return "classes " + n.ID
		}
	case 11:
		if n := pickNode(); n != nil && !strings.ContainsAny(n.ID, ". \"*#") {
			if r.Intn(3) == 0 {
				n.Style = diagram.Style{}
			} else {
				n.Style = setStyle("fill:#f96,stroke:#333")
			}
			return "style " + n.ID
		}
	case 12, 13, 14:
		if n := pickNode(); n != nil {
			if n.Entity == nil {
				n.Entity = &diagram.EntityData{}
			}
			at := &n.Entity.Attributes
			switch op := r.Intn(3); {
			case op == 0 || len(*at) == 0:
				a := erMutAttrs[r.Intn(len(erMutAttrs))]
				i := r.Intn(len(*at) + 1)
				*at = append((*at)[:i:i], append([]diagram.EntityAttribute{a}, (*at)[i:]...)...)
			case op == 1:
				i := r.Intn(len(*at))
				*at = append((*at)[:i:i], (*at)[i+1:]...)
			default:
				(*at)[r.Intn(len(*at))] = erMutAttrs[r.Intn(len(erMutAttrs))]
			}
			return "attributes " + n.ID
		}
	}
	return "nothing"
}

// Random model edits to every entity relationship diagram in the corpus never
// leave a text whose source map has a gap, and the text always reads back as the
// edited model, by splicing or, as a last resort, by writing the document
// canonically. The count of last resorts is held to a small share.
func TestMutation_ERNeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, dir := range []string{"mermaid-12.4.1/er"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			base := Parse(src)
			if base.Kind != diagram.KindER || len(base.Raw) > 0 || base.Graph == nil {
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
					log = append(log, erMutate(r, d, &next))
				}
				if err := d.Validate(); err != nil {
					continue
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
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*10 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// sigDiff lists the signature lines only one side has.
func sigDiff(a, b []string) string {
	in := func(l []string, s string) bool {
		for _, x := range l {
			if x == s {
				return true
			}
		}
		return false
	}
	var out []string
	for _, s := range a {
		if !in(b, s) {
			out = append(out, "model only: "+strings.ReplaceAll(s, "\x1e", " | "))
		}
	}
	for _, s := range b {
		if !in(a, s) {
			out = append(out, "text only:  "+strings.ReplaceAll(s, "\x1e", " | "))
		}
	}
	return strings.Join(out, "\n")
}

// FuzzER: whatever the text, Parse returns without panicking or hanging within
// a deadline bounded by the input, and an accepted document writes canonically.
func FuzzER(f *testing.F) {
	addFuzzCorpus(f, "mermaid-12.4.1/er")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindER, src)
	})
}
