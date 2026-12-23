package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// --- helpers -------------------------------------------------------------------

func clMember(text string) diagram.ClassMember {
	m, ok := diagram.ParseClassMember(text, strings.Index(text, ")") > 0)
	if !ok {
		panic("member " + text)
	}
	return m
}

func clEdge(d *diagram.Doc, from, to string) *diagram.Edge { return edgeBetween(d, from, to) }

func clAddClass(d *diagram.Doc, id, group string) *diagram.Node {
	n := &diagram.Node{ID: id, Label: diagram.Text{Raw: id}, Group: group, Class: &diagram.ClassData{}}
	d.Graph.Nodes = append(d.Graph.Nodes, n)
	return n
}

func clRemoveClass(d *diagram.Doc, id string) {
	removeNode(d, id)
	// A note on it goes with it.
	for _, x := range append([]*diagram.Node(nil), d.Graph.Nodes...) {
		if x.Shape == diagram.ShapeNote && extra(x.Extras, "note-of") == id {
			removeNode(d, x.ID)
		}
	}
}

func clNoteOf(d *diagram.Doc, text string) *diagram.Node {
	for _, n := range d.Graph.Nodes {
		if n.Shape == diagram.ShapeNote && n.Label.Raw == text {
			return n
		}
	}
	panic("no note " + text)
}

func clGroup(d *diagram.Doc, id string) *diagram.Group { return group(d, id) }

// --- corpus --------------------------------------------------------------------

// The five spellings of every corpus file: as it is, with CRLF line breaks,
// with lone CR breaks, with no final line break and with blank lines before
// the header. Each reads into a document whose source map has no gap, whose
// Write is its text and which validates.
func TestClassCorpus_RoundTrip(t *testing.T) {
	n := 0
	files := append(corpusFiles(t, "mermaid-12.4.1/class"), corpusFiles(t, "wiki")[25])
	for _, f := range files {
		src := readFile(t, f)
		forms := map[string]string{
			"as is":         src,
			"CRLF":          strings.ReplaceAll(src, "\n", "\r\n"),
			"lone CR":       strings.ReplaceAll(src, "\n", "\r"),
			"no final EOL":  strings.TrimRight(src, "\r\n"),
			"leading blank": "\n\n" + src,
		}
		lf := Parse(src)
		for name, text := range forms {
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
			if name == "CRLF" || name == "lone CR" {
				if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind {
					t.Errorf("%s (%s): reads differently from the LF text: raw %d vs %d", f, name, len(d.Raw), len(lf.Raw))
				}
			}
		}
		n++
	}
	if n != 428 {
		t.Errorf("%d class corpus files, want 428", n)
	}
}

// Mermaid 12.4.1 itself rejects these inputs (the fixtures say so), and the
// reader makes a raw statement of what it cannot read; every other file reads
// with no raw statement.
func TestClassCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/class")
	if len(files) != 427 {
		t.Errorf("%d class corpus files, want 427", len(files))
	}
	rejected := 0
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		base := filepath.Base(f)
		if d.Kind != diagram.KindClass {
			t.Errorf("%s: kind %s", base, d.Kind)
		}
		fx, err := os.ReadFile(filepath.Join("testdata", "conformance", "class", "mermaid-12.4.1", "class", strings.TrimSuffix(base, ".mmd")+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(fx), `"ok": false`) {
			rejected++
			if len(d.Raw) == 0 {
				t.Errorf("%s: Mermaid rejects it but ours reads it whole", base)
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
	if rejected != 50 {
		t.Errorf("%d rejected files, want 50", rejected)
	}
}

// --- reading -------------------------------------------------------------------

func TestClassRead_Classes(t *testing.T) {
	d := mustParse(t, "classDiagram\n  class Animal\n  class Square~Shape~\n  class `Odd name!`\n  class Car[\"A car\"]\n  class A.B.C\n  Vehicle <|-- Car\n  class 2Fast\n")
	if got := strings.Join(nodeIDs(d), " "); got != "Animal Square Odd name! Car A.B.C Vehicle 2Fast" {
		t.Errorf("nodes %q", got)
	}
	if sq := nodeOf(t, d, "Square"); sq.Class.Generic != "Shape" || sq.Label.Raw != "Square" {
		t.Errorf("Square %+v", sq.Class)
	}
	if c := nodeOf(t, d, "Car"); c.Label.Raw != "A car" {
		t.Errorf("Car label %q", c.Label.Raw)
	}
	// A space is skipped by the lexer: two words are one name.
	d = mustParse(t, "classDiagram\n  class My Class\n")
	if nodeOf(t, d, "MyClass") == nil {
		t.Errorf("nodes %v", nodeIDs(d))
	}
	// The first mention keeps its generic.
	d = mustParse(t, "classDiagram\n  A --> B\n  class A~T~\n")
	if g := nodeOf(t, d, "A").Class.Generic; g != "" {
		t.Errorf("generic %q", g)
	}
}

func TestClassRead_Members(t *testing.T) {
	d := mustParse(t, "classDiagram\n  class A {\n    +int age\n    -name$\n    #run(speed int, x) bool*\n    ~pack() List~int~\n    <<service>>\n    plain\n  }\n  A : +extra()$\n  A : -List~string~ names\n")
	a := nodeOf(t, d, "A").Class
	if len(a.Members) != 7 || strings.Join(a.Annotations, ",") != "service" {
		t.Fatalf("members %d annotations %v", len(a.Members), a.Annotations)
	}
	want := []struct {
		text, vis, name, params, ret, cls string
		method                            bool
		display                           string
	}{
		{"+int age", "+", "int age", "", "", "", false, "+int age"},
		{"-name$", "-", "name", "", "", "$", false, "-name"},
		{"#run(speed int, x) bool*", "#", "run", "speed int, x", "bool", "*", true, "#run(speed int, x) : bool"},
		{"~pack() List~int~", "~", "pack", "", "List~int~", "", true, "~pack() : List<int>"},
		{"plain", "", "plain", "", "", "", false, "plain"},
		{"+extra()$", "+", "extra", "", "", "$", true, "+extra()"},
		{"-List~string~ names", "-", "List~string~ names", "", "", "", false, "-List<string> names"},
	}
	for i, w := range want {
		m := a.Members[i]
		if m.Text != w.text || m.Visibility != w.vis || m.Name != w.name || m.Params != w.params || m.ReturnType != w.ret ||
			m.Classifier != w.cls || m.Method != w.method || m.Display() != w.display || m.Key != "m"+strconv.Itoa(i) {
			t.Errorf("member %d: %+v display %q", i, m, m.Display())
		}
	}
	// A `<<x>>` after `Class :` is an attribute (the sanitiser has taken the
	// brackets by then), in a body it is an annotation.
	d = mustParse(t, "classDiagram\n  class A\n  A : <<x>>\n")
	if len(nodeOf(t, d, "A").Class.Members) != 1 || len(nodeOf(t, d, "A").Class.Annotations) != 0 {
		t.Errorf("A : <<x>> %+v", nodeOf(t, d, "A").Class)
	}
}

func TestClassRead_Annotations(t *testing.T) {
	d := mustParse(t, "classDiagram\n  class Shape <<interface>>\n  class Circle {\n    <<service>>\n  }\n  <<abstract>> Square\n  class Square\n")
	// The annotation before its class is an error in Mermaid.
	if len(d.Raw) != 1 || strings.TrimSpace(d.Raw[0].Text) != "<<abstract>> Square" {
		t.Errorf("raw %q", rawTexts(d))
	}
	d = mustParse(t, "classDiagram\n  class Square\n  <<abstract>> Square\n  class Shape <<interface>> {\n    +area() float\n  }\n")
	if a := nodeOf(t, d, "Square").Class.Annotations; len(a) != 1 || a[0] != "abstract" {
		t.Errorf("Square %v", a)
	}
	if s := nodeOf(t, d, "Shape").Class; len(s.Annotations) != 1 || len(s.Members) != 1 {
		t.Errorf("Shape %+v", s)
	}
}

func TestClassRead_Relations(t *testing.T) {
	d := mustParse(t, "classDiagram\n  A <|-- B\n  C *-- D : composes\n  E o-- F\n  G --> H\n  I ..> J\n  K ..|> L\n  M -- N\n  O .. P\n  Q <|--|> R\n  S \"1\" --> \"many\" T : has\n  U ()-- V\n  W --() X\n  Y ()--|> Z\n")
	type rel struct {
		from, to string
		fm, tm   diagram.Marker
		line     diagram.LineKind
		label    string
	}
	want := []rel{
		{"A", "B", diagram.MarkerTriangleOpen, 0, 0, ""},
		{"C", "D", diagram.MarkerDiamondFilled, 0, 0, "composes"},
		{"E", "F", diagram.MarkerDiamondOpen, 0, 0, ""},
		{"G", "H", 0, diagram.MarkerArrow, 0, ""},
		{"I", "J", 0, diagram.MarkerArrow, diagram.LineDotted, ""},
		{"K", "L", 0, diagram.MarkerTriangleOpen, diagram.LineDotted, ""},
		{"M", "N", 0, 0, 0, ""},
		{"O", "P", 0, 0, diagram.LineDotted, ""},
		{"Q", "R", diagram.MarkerTriangleOpen, diagram.MarkerTriangleOpen, 0, ""},
		{"S", "T", 0, diagram.MarkerArrow, 0, "has"},
		{"interface0", "V", diagram.MarkerLollipop, 0, 0, ""},
		{"W", "interface1", 0, diagram.MarkerLollipop, 0, ""},
		{"Y", "Z", diagram.MarkerLollipop, diagram.MarkerTriangleOpen, 0, ""},
	}
	if len(d.Graph.Edges) != len(want) {
		t.Fatalf("%d edges: %s", len(d.Graph.Edges), edgePairs(d))
	}
	for i, w := range want {
		e := d.Graph.Edges[i]
		if e.From != w.from || e.To != w.to || e.FromMarker != w.fm || e.ToMarker != w.tm || e.Line != w.line || e.Label.Raw != w.label || e.Key != "e"+strconv.Itoa(i) {
			t.Errorf("edge %d: %+v", i, *e)
		}
	}
	if e := d.Graph.Edges[9]; e.FromLabel.Raw != "1" || e.ToLabel.Raw != "many" {
		t.Errorf("cardinalities %q %q", e.FromLabel.Raw, e.ToLabel.Raw)
	}
	if i := nodeOf(t, d, "interface0"); i.Shape != diagram.ShapeInterface || i.Label.Raw != "U" {
		t.Errorf("interface %+v", i)
	}
	// A lollipop beside another end is an end like the others.
	if len(d.Graph.Nodes) != 26-2+2-2 && nodeOf(t, d, "Y").Shape == diagram.ShapeInterface {
		t.Errorf("Y is no interface")
	}
	// A space between two cardinality-less words is nothing: the lexer skips it.
	d = mustParse(t, "classDiagram\n  Long Name --> Other One\n")
	if edgePairs(d) != "LongName>OtherOne" {
		t.Errorf("edges %s", edgePairs(d))
	}
}

func TestClassRead_Namespaces(t *testing.T) {
	d := mustParse(t, "classDiagram\n  namespace Company.Project {\n    class User\n    note \"in the namespace\"\n  }\n  namespace Outer {\n    namespace Inner {\n      class Foo\n    }\n    class Baz\n  }\n  namespace A[\"Shown\"] {\n    class A\n  }\n")
	ids := ""
	for _, g := range d.Graph.Groups {
		ids += g.ID + "<" + g.Parent + ":" + g.Label.Raw + " "
		if g.Role != diagram.GroupNamespace {
			t.Errorf("%s role %v", g.ID, g.Role)
		}
	}
	// A namespace named like a class gets another id.
	if ids != "Company<:Company Company.Project<Company:Project Outer<:Outer Outer.Inner<Outer:Inner A-namespace<:Shown " {
		t.Errorf("groups %s", ids)
	}
	if g := groupOf(t, d, "A-namespace"); extra(g.Extras, "ns") != "A" {
		t.Errorf("A-namespace extras %v", g.Extras)
	}
	if _, implicit := groupOf(t, d, "Company").Extras.Get("mermaid", "implicit"); !implicit {
		t.Error("Company is made by Company.Project")
	}
	for id, want := range map[string]string{"User": "Company.Project", "Foo": "Outer.Inner", "Baz": "Outer", "A": "A-namespace"} {
		if g := nodeOf(t, d, id).Group; g != want {
			t.Errorf("%s in %q, want %q", id, g, want)
		}
	}
	if nt := nodeOf(t, d, "note0"); nt.Shape != diagram.ShapeNote || nt.Group != "Company.Project" {
		t.Errorf("note %+v", nt)
	}
	// An empty namespace is an error in Mermaid.
	d = mustParse(t, "classDiagram\n  namespace Empty {\n  }\n")
	if len(d.Raw) == 0 {
		t.Error("empty namespace read whole")
	}
}

func TestClassRead_NotesStylesLinks(t *testing.T) {
	d := mustParse(t, "classDiagram\n  accTitle: T\n  accDescr {\n    one\n    two\n  }\n  direction RL\n  note \"free\"\n  class A:::hot\n  class B\n  note for A \"about A\"\n  note for Ghost \"nobody\"\n  classDef hot fill:#f00,stroke:#333\n  classDef hot color:#fff\n  cssClass \"A,B\" cold\n  style A fill:#00f\n  style A stroke:#333\n  link A \"https://example.invalid\" \"tip\" _blank\n  click B call fn(1, 2)\n  callback B \"other\" \"B tip\"\n  click B href \"https://example.invalid/b\"\n")
	if d.AccTitle != "T" || d.AccDescr != "one\ntwo" || d.Direction != diagram.DirRL {
		t.Errorf("acc %q %q dir %v", d.AccTitle, d.AccDescr, d.Direction)
	}
	var notes []string
	for _, n := range d.Graph.Nodes {
		if n.Shape == diagram.ShapeNote {
			notes = append(notes, n.ID+"|"+extra(n.Extras, "note-of")+"|"+n.Label.Raw)
		}
	}
	if got := strings.Join(notes, ";"); got != "note0||free;note1|A|about A;note2|Ghost|nobody" {
		t.Errorf("notes %q", got)
	}
	var linked []string
	for _, e := range d.Graph.Edges {
		linked = append(linked, e.From+">"+e.To)
	}
	if strings.Join(linked, " ") != "note1>A" {
		t.Errorf("note links %v", linked)
	}
	if len(d.ClassOrder) != 1 || styleSrc(d.Classes["hot"].Style.Decls) != "fill:#f00,stroke:#333,color:#fff" {
		t.Errorf("classDef %v %+v", d.ClassOrder, d.Classes["hot"])
	}
	a, b := nodeOf(t, d, "A"), nodeOf(t, d, "B")
	if strings.Join(a.Classes, ",") != "hot,cold" || strings.Join(b.Classes, ",") != "cold" {
		t.Errorf("classes %v %v", a.Classes, b.Classes)
	}
	if styleSrc(a.Style.Decls) != "fill:#00f,stroke:#333" {
		t.Errorf("A style %q", styleSrc(a.Style.Decls))
	}
	if a.Link == nil || a.Link.Href != "https://example.invalid" || a.Link.Target != "_blank" || a.Tooltip != "tip" {
		t.Errorf("A link %+v tip %q", a.Link, a.Tooltip)
	}
	// The later statement wins each part: callback, tooltip, link.
	if b.Link == nil || b.Link.Callback != "other" || b.Link.Href != "https://example.invalid/b" || b.Tooltip != "B tip" {
		t.Errorf("B link %+v tip %q", b.Link, b.Tooltip)
	}
}

// What Mermaid accepts and does nothing with stays raw, and so does what it
// rejects.
func TestClassRead_RawStatements(t *testing.T) {
	src := "classDiagram\n  class A\n  Orphan\n  style Nope fill:#000\n  cssClass \"Nope\" c\n  link Nope \"x\"\n  <<ghost>> Missing\n  class\n  A --> B : x : y\n  A : x)\n"
	d := mustParse(t, src)
	var raw []string
	for _, r := range d.Raw {
		raw = append(raw, strings.TrimSpace(r.Text))
	}
	want := []string{"Orphan", "style Nope fill:#000", `cssClass "Nope" c`, `link Nope "x"`, "<<ghost>> Missing", "class", "A --> B : x : y", "A : x)"}
	if strings.Join(raw, "|") != strings.Join(want, "|") {
		t.Errorf("raw %q\nwant %q", raw, want)
	}
	// An inline comment ends the statement but swallows the line break, which
	// the grammar then misses.
	d = mustParse(t, "classDiagram\n  class A %% hi\n  class B\n")
	if len(d.Raw) == 0 {
		t.Errorf("raw %q", rawTexts(d))
	}
}

func TestClassRead_Garbage(t *testing.T) {
	for _, src := range []string{
		"classDiagram\n  class A {\n", "classDiagram\n  }\n  A --> \n  B", "classDiagramX\n  A", "classDiagram\n  note \"never ends\n",
		"classDiagram\n  namespace X {\n    class A\n", "classDiagram\n  class A~T\n", "classDiagram\n  accDescr {\n unclosed", "classDiagram\n  click A call fn(\n",
		"classDiagram", "classDiagram\n", "classDiagram A --> B", "classDiagram\n  class `unterminated", "classDiagram\n  A \"1\" \"2\" B\n",
	} {
		mustParse(t, src)
	}
}

// The first line after the keyword is not a statement: the grammar wants a
// line break there.
func TestClassRead_HeaderLine(t *testing.T) {
	d := mustParse(t, "classDiagram A --> B\n  class C\n")
	if len(d.Raw) != 1 || len(d.Graph.Nodes) != 1 {
		t.Errorf("raw %q nodes %v", rawTexts(d), nodeIDs(d))
	}
	d = mustParse(t, "---\ntitle: Zoo\n---\nclassDiagram-v2\n  class A\n")
	if d.Title != "Zoo" || len(d.Graph.Nodes) != 1 || extra(d.Extras, "keyword") != "classDiagram-v2" {
		t.Errorf("title %q nodes %v keyword %q", d.Title, nodeIDs(d), extra(d.Extras, "keyword"))
	}
}

// --- writing -------------------------------------------------------------------

var classEditCases = []editCase{
	{"label", "basic", func(d *diagram.Doc) { node(d, "Animal").Label.Raw = "Beast" },
		[]string{`class Animal~T~["An animal"] {`}, []string{`class Animal~T~["Beast"] {`}},
	{"label-removed", "basic", func(d *diagram.Doc) { n := node(d, "Animal"); n.Label.Raw = n.ID },
		[]string{`class Animal~T~["An animal"] {`}, []string{`class Animal~T~ {`}},
	{"label-added", "basic", func(d *diagram.Doc) { node(d, "Duck").Label.Raw = "The duck" },
		[]string{"class Duck"}, []string{`class Duck["The duck"]`}},
	{"generic", "basic", func(d *diagram.Doc) { node(d, "Animal").Class.Generic = "U" },
		[]string{`class Animal~T~["An animal"] {`}, []string{`class Animal~U~["An animal"] {`}},
	{"member-edited", "basic", func(d *diagram.Doc) {
		m := &node(d, "Animal").Class.Members[1]
		m.Text, m.Name = "+isHuman() bool", "isHuman"
	}, []string{"+isMammal() bool"}, []string{"+isHuman() bool"}},
	{"member-from-parts", "basic", func(d *diagram.Doc) {
		c := node(d, "Animal").Class
		c.Members = append(c.Members, diagram.ClassMember{Method: true, Visibility: "+", Name: "honk", Params: "loud bool", ReturnType: "int"})
	}, nil, []string{"+honk(loud bool) int"}},
	{"member-added-block", "basic", func(d *diagram.Doc) {
		c := node(d, "Animal").Class
		c.Members = append(c.Members, clMember("-id int"))
	}, nil, []string{"-id int"}},
	{"member-added-label", "basic", func(d *diagram.Doc) {
		c := node(d, "Duck").Class
		c.Members = append(c.Members, clMember("-weight float"))
	}, nil, []string{"Duck : -weight float"}},
	{"member-removed", "basic", func(d *diagram.Doc) {
		c := node(d, "Animal").Class
		c.Members = c.Members[1:]
	}, []string{"+int age"}, nil},
	{"member-removed-label", "basic", func(d *diagram.Doc) {
		c := node(d, "Duck").Class
		c.Members = c.Members[:1]
	}, []string{"Duck : +quack()"}, nil},
	{"annotation-added", "basic", func(d *diagram.Doc) {
		c := node(d, "Animal").Class
		c.Annotations = append(c.Annotations, "service")
	}, nil, []string{"<<service>>"}},
	{"annotation-removed", "basic", func(d *diagram.Doc) { node(d, "Animal").Class.Annotations = nil },
		[]string{"<<abstract>>"}, nil},
	{"relation-label", "basic", func(d *diagram.Doc) { clEdge(d, "Animal", "Duck").Label.Raw = "extends" },
		[]string{"Animal <|-- Duck : is a"}, []string{"Animal <|-- Duck : extends"}},
	{"relation-label-removed", "basic", func(d *diagram.Doc) { clEdge(d, "Animal", "Duck").Label.Raw = "" },
		[]string{"Animal <|-- Duck : is a"}, []string{"Animal <|-- Duck"}},
	{"relation-kind", "basic", func(d *diagram.Doc) {
		e := clEdge(d, "Animal", "Duck")
		e.FromMarker, e.ToMarker, e.Line = diagram.MarkerNone, diagram.MarkerTriangleOpen, diagram.LineDotted
	}, []string{"Animal <|-- Duck : is a"}, []string{"Animal ..|> Duck : is a"}},
	{"relation-cardinality", "basic", func(d *diagram.Doc) { clEdge(d, "Duck", "Egg").ToLabel.Raw = "*" },
		[]string{`Duck "1" *-- "0..*" Egg`}, []string{`Duck "1" *-- "*" Egg`}},
	{"relation-added", "basic", func(d *diagram.Doc) {
		e := addEdge(d, "Egg", "Duck")
		e.ToMarker, e.Line, e.Label.Raw = diagram.MarkerNone, diagram.LineDotted, "hatches"
	}, nil, []string{"Egg .. Duck : hatches"}},
	{"relation-removed", "basic", func(d *diagram.Doc) { removeEdge(d, "Duck", "Egg") },
		[]string{`Duck "1" *-- "0..*" Egg`}, []string{"class Egg"}},
	{"interface-label", "basic", func(d *diagram.Doc) { node(d, "interface0").Label.Raw = "Swimmer" },
		[]string{"Foo ()-- Duck"}, []string{"Swimmer ()-- Duck"}},
	{"class-added", "basic", func(d *diagram.Doc) { clAddClass(d, "Goose", "") },
		nil, []string{"class Goose"}},
	{"class-added-full", "basic", func(d *diagram.Doc) {
		n := clAddClass(d, "Goose", "")
		n.Class.Generic = "G"
		n.Class.Members = []diagram.ClassMember{clMember("+honk()"), clMember("-age int")}
		n.Class.Annotations = []string{"final"}
		n.Label.Raw = "Goose!"
	}, nil, []string{`class Goose~G~["Goose!"] {`, "<<final>>", "+honk()", "-age int", "}"}},
	{"class-removed", "basic", func(d *diagram.Doc) { clRemoveClass(d, "Duck") },
		[]string{"class Duck", "Animal <|-- Duck : is a", `Duck "1" *-- "0..*" Egg`, "Duck : +String beakColor", "Duck : +quack()", `note for Duck "quacks"`, "Foo ()-- Duck"},
		[]string{"class Egg"}},
	{"note-text", "basic", func(d *diagram.Doc) { clNoteOf(d, "quacks").Label.Raw = "squawks" },
		[]string{`note for Duck "quacks"`}, []string{`note for Duck "squawks"`}},
	{"note-added", "basic", func(d *diagram.Doc) {
		d.Graph.Nodes = append(d.Graph.Nodes, &diagram.Node{ID: "note9", Shape: diagram.ShapeNote, Label: diagram.Text{Raw: "free text"}})
	}, nil, []string{`note "free text"`}},
	{"note-removed", "basic", func(d *diagram.Doc) { removeNode(d, clNoteOf(d, "quacks").ID) },
		[]string{`note for Duck "quacks"`}, nil},
	{"direction", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirTB },
		[]string{"direction LR"}, []string{"direction TB"}},
	{"direction-cleared", "basic", func(d *diagram.Doc) { d.Direction = diagram.DirUnset },
		[]string{"direction LR"}, nil},
	{"acc-title-added", "basic", func(d *diagram.Doc) { d.AccTitle = "Zoo" },
		nil, []string{"accTitle: Zoo"}},
	{"acc-descr-added", "basic", func(d *diagram.Doc) { d.AccDescr = "one\ntwo" },
		nil, []string{"accDescr {", "one", "two", "}"}},

	{"class-added-css", "styles", func(d *diagram.Doc) { n := node(d, "Plant"); n.Classes = append(n.Classes, "hot") },
		nil, []string{`cssClass "Plant" hot`}},
	{"class-removed-inline", "styles", func(d *diagram.Doc) { node(d, "Animal").Classes = nil },
		[]string{"class Animal:::hot"}, []string{"class Animal"}},
	{"class-removed-statement", "styles", func(d *diagram.Doc) { node(d, "Plant").Classes = nil },
		[]string{`cssClass "Plant" cold`}, nil},
	{"class-replaced", "styles", func(d *diagram.Doc) { node(d, "Plant").Classes = []string{"hot"} },
		[]string{`cssClass "Plant" cold`}, []string{`cssClass "Plant" hot`}},
	{"classdef-changed", "styles", func(d *diagram.Doc) { d.Classes["hot"].Style = setStyle("fill:#f00,stroke:#333") },
		[]string{"classDef hot fill:#f96,stroke:#333"}, []string{"classDef hot fill:#f00,stroke:#333"}},
	{"classdef-grown", "styles", func(d *diagram.Doc) {
		d.Classes["cold"].Style = setStyle("fill:#69f,stroke:#00f")
	}, nil, []string{"classDef cold stroke:#00f"}},
	{"classdef-added", "styles", func(d *diagram.Doc) {
		d.Classes["warn"] = &diagram.ClassDef{Name: "warn", Style: setStyle("fill:#ff0")}
		d.ClassOrder = append(d.ClassOrder, "warn")
	}, nil, []string{"classDef warn fill:#ff0"}},
	{"style-changed", "styles", func(d *diagram.Doc) { node(d, "Animal").Style = setStyle("fill:#000,stroke-width:6px") },
		[]string{"style Animal fill:#fff,stroke-width:4px"}, []string{"style Animal fill:#000,stroke-width:6px"}},
	{"style-grown", "styles", func(d *diagram.Doc) { node(d, "Plant").Style = setStyle("fill:#fff,stroke:#000") },
		nil, []string{"style Plant stroke:#000"}},
	{"style-added", "basic", func(d *diagram.Doc) { node(d, "Duck").Style = setStyle("fill:#fff") },
		nil, []string{"style Duck fill:#fff"}},
	{"style-removed", "styles", func(d *diagram.Doc) { node(d, "Animal").Style = diagram.Style{} },
		[]string{"style Animal fill:#fff,stroke-width:4px"}, nil},
	{"link-changed", "styles", func(d *diagram.Doc) { node(d, "Animal").Link.Href = "https://example.invalid/b" },
		[]string{`link Animal "https://example.invalid/a" "About animals" _blank`}, []string{`link Animal "https://example.invalid/b" "About animals" _blank`}},
	{"tooltip-changed", "styles", func(d *diagram.Doc) { node(d, "Plant").Tooltip = "New tip" },
		[]string{`click Plant call onPlant(a, b) "Plant tip"`}, []string{`click Plant call onPlant(a, b) "New tip"`}},
	{"tooltip-removed", "styles", func(d *diagram.Doc) { node(d, "Plant").Tooltip = "" },
		[]string{`click Plant call onPlant(a, b) "Plant tip"`}, []string{"click Plant call onPlant(a, b)"}},
	{"callback-changed", "styles", func(d *diagram.Doc) { node(d, "Plant").Link.Callback = "grow(x)" },
		[]string{`click Plant call onPlant(a, b) "Plant tip"`}, []string{`click Plant call grow(x) "Plant tip"`}},
	{"link-removed", "styles", func(d *diagram.Doc) {
		n := node(d, "Animal")
		n.Link, n.Tooltip = nil, ""
	}, []string{`link Animal "https://example.invalid/a" "About animals" _blank`}, nil},
	{"link-added", "styles", func(d *diagram.Doc) {
		node(d, "Plant").Link.Href = "https://example.invalid/p"
	}, nil, []string{`link Plant "https://example.invalid/p"`}},

	{"namespace-class-added", "namespaces", func(d *diagram.Doc) { clAddClass(d, "Shipment", "Billing") },
		nil, []string{"class Shipment"}},
	{"namespace-label", "namespaces", func(d *diagram.Doc) { clGroup(d, "Billing").Label.Raw = "Money" },
		[]string{"namespace Billing {"}, []string{`namespace Billing["Money"] {`}},
	{"namespace-member-added", "namespaces", func(d *diagram.Doc) {
		c := node(d, "Line").Class
		c.Members = append(c.Members, clMember("+price float"))
	}, nil, []string{"+price float"}},
	{"namespace-added", "namespaces", func(d *diagram.Doc) {
		d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Stock", Label: diagram.Text{Raw: "Stock"}, Role: diagram.GroupNamespace})
		clAddClass(d, "Crate", "Stock")
	}, nil, []string{"namespace Stock {", "class Crate", "}"}},
	{"namespace-removed", "namespaces", func(d *diagram.Doc) {
		removeEdge(d, "Order", "Invoice")
		clRemoveClass(d, "Invoice")
		d.Graph.Groups = d.Graph.Groups[:len(d.Graph.Groups)-1]
	}, []string{"namespace Billing {", "}", "class Invoice", `note for Invoice "monthly"`, "Order --> Invoice"}, nil},

	{"positions-new", "basic", func(d *diagram.Doc) { node(d, "Duck").Pos = &diagram.Point{X: 1, Y: 2} },
		nil, []string{"%% glimmer: pos Duck 1,2"}},
	{"positions-changed", "positions", func(d *diagram.Doc) { node(d, "A").Pos = &diagram.Point{X: 11, Y: 21} },
		[]string{"%% glimmer: pos A 10,20", "%% glimmer: pos GONE 1,1"}, []string{"%% glimmer: pos A 11,21"}},
}

func TestEdit_Class(t *testing.T) {
	for _, c := range classEditCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "class")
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

func TestEdit_ClassStableAndCRLF(t *testing.T) {
	for _, c := range classEditCases {
		dir := filepath.Join("testdata", "edits", "class")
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

func TestEdit_ClassNoFinalNewline(t *testing.T) {
	src := "classDiagram\n    class A\n    A --> B"
	for name, edit := range map[string]func(d *diagram.Doc){
		"label of the last line": func(d *diagram.Doc) { edgeBetween(d, "A", "B").Label.Raw = "x" },
		"new class":              func(d *diagram.Doc) { clAddClass(d, "E", "") },
		"new relation":           func(d *diagram.Doc) { addEdge(d, "B", "A") },
		"last relation removed":  func(d *diagram.Doc) { removeEdge(d, "A", "B") },
		"new member":             func(d *diagram.Doc) { n := node(d, "B"); n.Class.Members = append(n.Class.Members, clMember("+x")) },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "classDiagram\n    class A\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_ClassRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "class", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 4 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	node(d, "A").Label.Raw = "Start"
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
	node(d, "A").Group = "Elsewhere"
	d.Graph.Groups = append(d.Graph.Groups, &diagram.Group{ID: "Elsewhere", Label: diagram.Text{Raw: "E"}, Role: diagram.GroupNamespace})
	out, fell = write(d)
	if !fell {
		t.Errorf("moving a class to a namespace is not spliced")
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
}

// A document written from code reads back as the same model.
func TestWrite_ClassCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindClass, Direction: diagram.DirLR, Title: "Demo", AccTitle: "Acc", Graph: &diagram.GraphData{}}
	d.Graph.Groups = []*diagram.Group{
		{ID: "Shop", Label: diagram.Text{Raw: "Shop"}, Role: diagram.GroupNamespace},
		{ID: "Shop.Orders", Parent: "Shop", Label: diagram.Text{Raw: "The orders"}, Role: diagram.GroupNamespace},
	}
	add := func(id, group string) *diagram.Node {
		n := clAddClass(d, id, group)
		return n
	}
	a := add("Animal", "")
	a.Class.Generic = "T"
	a.Label.Raw = "An animal"
	a.Class.Annotations = []string{"abstract", "service"}
	a.Class.Members = []diagram.ClassMember{clMember("+int age"), clMember("+isMammal() bool"), {Method: true, Visibility: "-", Name: "sleep", Classifier: "$"}}
	a.Classes = []string{"hot", "cold"}
	a.Style = setStyle("fill:#fff,stroke:#333")
	a.Link = &diagram.NodeLink{Href: "https://example.invalid", Target: "_blank", Callback: "go(1, 2)"}
	a.Tooltip = "tip"
	b := add("Duck", "")
	b.Pos = &diagram.Point{X: 3, Y: 4}
	add("Order", "Shop.Orders").Class.Members = []diagram.ClassMember{clMember("+total() float")}
	add("A name with spaces", "Shop")
	d.Graph.Nodes = append(d.Graph.Nodes,
		&diagram.Node{ID: "note0", Shape: diagram.ShapeNote, Label: diagram.Text{Raw: "about ducks"}, Extras: diagram.Extras{"mermaid": {"note-of": "Duck"}}},
		&diagram.Node{ID: "note1", Shape: diagram.ShapeNote, Label: diagram.Text{Raw: "free"}},
		&diagram.Node{ID: "interface0", Shape: diagram.ShapeInterface, Label: diagram.Text{Raw: "Swimmer"}})
	d.Graph.Edges = []*diagram.Edge{
		{From: "Animal", To: "Duck", MinLen: 1, FromMarker: diagram.MarkerTriangleOpen, Label: diagram.Text{Raw: "is a"}},
		{From: "Duck", To: "Order", MinLen: 1, FromMarker: diagram.MarkerDiamondFilled, ToMarker: diagram.MarkerArrow, Line: diagram.LineDotted,
			FromLabel: diagram.Text{Raw: "1"}, ToLabel: diagram.Text{Raw: "0..*"}},
		{From: "interface0", To: "Duck", MinLen: 1, FromMarker: diagram.MarkerLollipop},
	}
	d.Classes = map[string]*diagram.ClassDef{"hot": {Name: "hot", Style: setStyle("fill:#f96")}, "cold": {Name: "cold", Style: setStyle("fill:#69f")}}
	d.ClassOrder = []string{"hot", "cold"}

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

var classMutLabels = []string{"Plain words", "Two  spaces", "Check (it) now", "unicode café", "x", "1", "100%", "a-b", "end of line", "pipe | inside", "[brackets]"}
var classMutMembers = []string{"+int age", "-name$", "#run(speed int) bool", "~pack() List~int~", "plain", "+go()*", "-List~string~ names", "+total() float$", "x : y"}
var classMutStyles = []string{"fill:#f96", "fill:#f96,stroke:#333", "color:#fff,fill:#000"}

// classMutate applies one random model edit that the format can say.
func classMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
	var classes []*diagram.Node
	for _, n := range g.Nodes {
		if clIsClass(n) {
			classes = append(classes, n)
		}
	}
	pick := func() *diagram.Node {
		if len(classes) == 0 {
			return nil
		}
		return classes[r.Intn(len(classes))]
	}
	var rels []*diagram.Edge
	for _, e := range g.Edges {
		if !clIsNoteLink(e) {
			rels = append(rels, e)
		}
	}
	pickGroup := func() string {
		var cands []string
		for _, x := range g.Groups {
			if _, implicit := x.Extras.Get("mermaid", "implicit"); !implicit {
				cands = append(cands, x.ID)
			}
		}
		if len(cands) == 0 || r.Intn(3) != 0 {
			return ""
		}
		return cands[r.Intn(len(cands))]
	}
	switch k := r.Intn(19); k {
	case 0:
		if n := pick(); n != nil {
			n.Label.Raw = classMutLabels[r.Intn(len(classMutLabels))]
			return "label " + n.ID
		}
	case 1, 2:
		*next++
		id := fmt.Sprintf("Mx%d", *next)
		n := clAddClass(d, id, pickGroup())
		if r.Intn(2) == 0 {
			n.Class.Members = []diagram.ClassMember{clMember(classMutMembers[r.Intn(len(classMutMembers)-1)])}
		}
		return "add class " + id
	case 3:
		if n := pick(); n != nil {
			clRemoveClass(d, n.ID)
			return "remove class " + n.ID
		}
	case 4, 5:
		if len(classes) > 0 {
			e := addEdge(d, pick().ID, pick().ID)
			e.ToMarker = []diagram.Marker{0, diagram.MarkerArrow, diagram.MarkerTriangleOpen, diagram.MarkerDiamondFilled}[r.Intn(4)]
			e.FromMarker = []diagram.Marker{0, 0, diagram.MarkerDiamondOpen, diagram.MarkerLollipop}[r.Intn(4)]
			if e.ToMarker == 0 && e.FromMarker == diagram.MarkerLollipop {
				// A lollipop with nothing at the other end is an interface's.
				e.FromMarker = 0
			}
			e.Line = diagram.LineKind(r.Intn(2))
			if r.Intn(2) == 0 {
				e.Label.Raw = classMutLabels[r.Intn(len(classMutLabels))]
			}
			if r.Intn(3) == 0 {
				e.FromLabel.Raw, e.ToLabel.Raw = "1", "0..*"
			}
			return "add relation"
		}
	case 6:
		if len(rels) > 0 {
			e := rels[r.Intn(len(rels))]
			removeEdge(d, e.From, e.To)
			return "remove relation"
		}
	case 7:
		if len(rels) > 0 {
			rels[r.Intn(len(rels))].Label.Raw = classMutLabels[r.Intn(len(classMutLabels))]
			return "relation label"
		}
	case 8:
		if n := pick(); n != nil {
			n.Class.Members = append(n.Class.Members, clMember(classMutMembers[r.Intn(len(classMutMembers)-1)]))
			return "add member " + n.ID
		}
	case 9:
		if n := pick(); n != nil && len(n.Class.Members) > 0 {
			i := r.Intn(len(n.Class.Members))
			keep := n.Class.Members[i].Key
			m := clMember(classMutMembers[r.Intn(len(classMutMembers)-1)])
			m.Key = keep
			n.Class.Members[i] = m
			return "edit member " + n.ID
		}
	case 10:
		if n := pick(); n != nil && len(n.Class.Members) > 0 {
			i := r.Intn(len(n.Class.Members))
			n.Class.Members = append(n.Class.Members[:i:i], n.Class.Members[i+1:]...)
			return "remove member " + n.ID
		}
	case 11:
		if n := pick(); n != nil {
			if len(n.Class.Annotations) > 0 && r.Intn(2) == 0 {
				n.Class.Annotations = n.Class.Annotations[1:]
			} else {
				n.Class.Annotations = append(n.Class.Annotations, []string{"interface", "abstract", "service"}[r.Intn(3)])
			}
			return "annotation " + n.ID
		}
	case 12:
		if n := pick(); n != nil {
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
			} else {
				n.Classes = append(n.Classes, name)
			}
			return "classes " + n.ID
		}
	case 13:
		// `style` names its class with one word token.
		if n := pick(); n != nil && regexp.MustCompile(`^\w+$`).MatchString(n.ID) {
			if r.Intn(3) == 0 {
				n.Style = diagram.Style{}
			} else {
				n.Style = setStyle(classMutStyles[r.Intn(len(classMutStyles))])
			}
			return "style " + n.ID
		}
	case 14:
		if n := pick(); n != nil {
			switch r.Intn(3) {
			case 0:
				n.Link, n.Tooltip = nil, ""
			case 1:
				n.Link = &diagram.NodeLink{Href: fmt.Sprintf("https://example.invalid/%d", r.Intn(100)), Target: []string{"", "_blank", "_self"}[r.Intn(3)]}
				n.Tooltip = []string{"", "a tip"}[r.Intn(2)]
			default:
				n.Link = &diagram.NodeLink{Callback: []string{"fn", "go(1, 2)"}[r.Intn(2)]}
				n.Tooltip = ""
			}
			return "link " + n.ID
		}
	case 15:
		d.Direction = []diagram.Direction{diagram.DirUnset, diagram.DirTB, diagram.DirLR, diagram.DirRL}[r.Intn(4)]
		return "direction"
	case 16:
		var notes []*diagram.Node
		for _, n := range g.Nodes {
			if n.Shape == diagram.ShapeNote {
				notes = append(notes, n)
			}
		}
		switch {
		case len(notes) > 0 && r.Intn(2) == 0:
			n := notes[r.Intn(len(notes))]
			if r.Intn(2) == 0 {
				removeNode(d, n.ID)
			} else {
				n.Label.Raw = classMutLabels[r.Intn(len(classMutLabels))]
			}
		default:
			*next++
			n := &diagram.Node{ID: fmt.Sprintf("note%d", 100+*next), Shape: diagram.ShapeNote, Label: diagram.Text{Raw: classMutLabels[r.Intn(len(classMutLabels))]}}
			if c := pick(); c != nil && r.Intn(2) == 0 {
				n.Extras = n.Extras.Set("mermaid", "note-of", c.ID)
				g.Edges = append(g.Edges, &diagram.Edge{Key: "", From: n.ID, To: c.ID, MinLen: 1, Line: diagram.LineDotted, Extras: diagram.Extras{"mermaid": {"note": c.ID}}})
			}
			g.Nodes = append(g.Nodes, n)
		}
		return "note"
	case 17:
		if n := pick(); n != nil {
			if r.Intn(2) == 0 {
				n.Pos = nil
			} else {
				n.Pos = &diagram.Point{X: r.Intn(500), Y: r.Intn(500)}
			}
			return "pos " + n.ID
		}
	case 18:
		if n := pick(); n != nil {
			n.Class.Generic = []string{"", "T", "K"}[r.Intn(3)]
			return "generic " + n.ID
		}
	}
	return "nothing"
}

// classMutantOK reports whether the model holds only what the writer can say.
func classMutantOK(d *diagram.Doc) bool {
	used := map[string]bool{}
	for _, e := range d.Graph.Edges {
		used[e.From], used[e.To] = true, true
	}
	for _, n := range d.Graph.Nodes {
		if n.Link != nil && n.Link.Href == "" && n.Link.Callback == "" {
			return false
		}
		if n.Tooltip != "" && n.Link == nil {
			return false
		}
		// A namespace with nothing in it is an error in Mermaid.
	}
	for _, gr := range d.Graph.Groups {
		if _, implicit := gr.Extras.Get("mermaid", "implicit"); implicit {
			continue
		}
		held := false
		for _, n := range d.Graph.Nodes {
			if n.Group == gr.ID {
				held = true
			}
		}
		if !held {
			return false
		}
	}
	return true
}

// Random model edits to every class diagram in both corpora never leave a text
// whose source map has a gap, and the text always reads back as the edited
// model, by splicing or, as a last resort, by writing the document
// canonically. The count of last resorts is held to a small share.
func TestMutation_ClassNeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	var all []string
	all = append(all, corpusFiles(t, "mermaid-12.4.1/class")...)
	all = append(all, corpusFiles(t, "wiki")[25])
	for _, f := range all {
		src := readFile(t, f)
		base := Parse(src)
		if base.Kind != diagram.KindClass || len(base.Raw) > 0 || base.Graph == nil || !classMutantOK(base) {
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
				log = append(log, classMutate(r, d, &next))
			}
			if err := d.Validate(); err != nil || !classMutantOK(d) {
				continue
			}
			out, fb := write(d)
			total++
			if fb {
				fell++
				if os.Getenv("MUT_DEBUG") != "" {
					kw := kindWriters[d.Kind]
					w := &writer{d: d, orig: d.Source.Orig, src: d.Source, kw: kw, nl: docNL(d.Source.Text)}
					spliced := w.splice()
					t.Logf("FALLBACK %s seed %d %v\n--- source\n%s\n--- spliced\n%s\n--- model\n%q\n--- reread\n%q", f, seed, log, text, spliced, kw.signature(d), kw.signature(Parse(spliced)))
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
				t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*20 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// A document with a hole punched anywhere still reads: the reader never panics
// and its source map never loses a byte, whatever the damage.
func TestClassParse_TotalOnMutations(t *testing.T) {
	files := append(corpusFiles(t, "mermaid-12.4.1/class"), corpusFiles(t, "wiki")[25])
	r := rand.New(rand.NewSource(1))
	const alphabet = "[]{}()|\"-=>.%;:@\n\r#& \t`xo<~*"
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
				d := mustParse(t, string(s))
				// Writing an edited copy never panics either.
				if d.Kind == diagram.KindClass && d.Graph != nil && len(d.Graph.Nodes) > 0 {
					node := d.Graph.Nodes[0]
					node.Label.Raw += "x"
					_, _ = write(d)
				}
			}()
		}
	}
}

// FuzzClass: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzClass(f *testing.F) {
	addFuzzCorpus(f, "wiki", "mermaid-12.4.1/class")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindClass, src)
	})
}
