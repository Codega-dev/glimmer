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

func tNode(d *diagram.Doc, id string) *diagram.Node { return node(d, id) }

// tAdd puts an element of the given type in a group.
func tAdd(d *diagram.Doc, id, typ, label, grp string) *diagram.Node {
	n := addNode(d, id, label, grp)
	n.C4 = &diagram.C4Data{Type: typ}
	n.Shape = c4ShapeOf(typ)
	return n
}

// tRel adds a relation of a kind.
func tRel(d *diagram.Doc, from, to, label, typ string) *diagram.Edge {
	e := addEdge(d, from, to)
	e.Label.Raw = label
	e.Extras = e.Extras.Set(diagram.C4Namespace, diagram.C4TypeKey, typ)
	e.FromMarker, e.ToMarker = c4Markers(typ)
	return e
}

func c4SetExtra(e *diagram.Extras, key, v string) { *e = e.Set(diagram.C4Namespace, key, v) }

var c4EditCases = []editCase{
	{"label", "basic", func(d *diagram.Doc) { tNode(d, "web").Label.Raw = "Web shop" },
		[]string{`Container(web, "Web app", "React", "Shows the shop")`}, []string{`Container(web, "Web shop", "React", "Shows the shop")`}},
	{"technology", "basic", func(d *diagram.Doc) { tNode(d, "db").C4.Technology.Raw = "Postgres" },
		[]string{`ContainerDb(db, "Database", "SQL", "Stores orders")`}, []string{`ContainerDb(db, "Database", "Postgres", "Stores orders")`}},
	{"technology-cleared", "basic", func(d *diagram.Doc) { tNode(d, "db").C4.Technology.Raw = "" },
		[]string{`ContainerDb(db, "Database", "SQL", "Stores orders")`}, []string{`ContainerDb(db, "Database", "", "Stores orders")`}},
	{"description", "basic", func(d *diagram.Doc) { tNode(d, "customer").C4.Description.Raw = "Buys many things" },
		[]string{`Person(customer, "Customer", "Buys things")`}, []string{`Person(customer, "Customer", "Buys many things")`}},
	{"description-removed", "basic", func(d *diagram.Doc) { tNode(d, "customer").C4.Description.Raw = "" },
		[]string{`Person(customer, "Customer", "Buys things")`}, []string{`Person(customer, "Customer")`}},
	{"description-added", "bare", func(d *diagram.Doc) { tNode(d, "a").C4.Description.Raw = "The first" },
		[]string{`Person(a, "A")`}, []string{`Person(a, "A", "The first")`}},
	{"description-appended", "deploy", func(d *diagram.Doc) { tNode(d, "app").C4.Description.Raw = "Serves" },
		[]string{`Container(app, "App", "Go")`}, []string{`Container(app, "App", "Go", "Serves")`}},
	{"link-added", "bare", func(d *diagram.Doc) { tNode(d, "b").Link = &diagram.NodeLink{Href: "https://example.org/b"} },
		[]string{`System(b, "B", "A system")`}, []string{`System(b, "B", "A system", $link="https://example.org/b")`}},
	{"rel-label", "basic", func(d *diagram.Doc) { edgeBetween(d, "customer", "web").Label.Raw = "Browses" },
		[]string{`Rel(customer, web, "Uses", "HTTPS")`}, []string{`Rel(customer, web, "Browses", "HTTPS")`}},
	{"rel-technology", "basic", func(d *diagram.Doc) {
		c4SetExtra(&edgeBetween(d, "customer", "web").Extras, diagram.C4TechnKey, "HTTP/2")
	},
		[]string{`Rel(customer, web, "Uses", "HTTPS")`}, []string{`Rel(customer, web, "Uses", "HTTP/2")`}},
	{"rel-description-added", "basic", func(d *diagram.Doc) {
		c4SetExtra(&edgeBetween(d, "web", "db").Extras, diagram.C4DescrKey, "SQL queries")
	},
		[]string{`Rel(web, db, "Reads and writes")`}, []string{`Rel(web, db, "Reads and writes", $descr="SQL queries")`}},
	{"rel-kind", "basic", func(d *diagram.Doc) {
		e := edgeBetween(d, "web", "mail")
		c4SetExtra(&e.Extras, diagram.C4TypeKey, "rel")
		e.FromMarker, e.ToMarker = c4Markers("rel")
	}, []string{`BiRel(web, mail, "Sends mails", "SMTP", "outbound")`}, []string{`Rel(web, mail, "Sends mails", "SMTP", "outbound")`}},
	{"rel-added", "basic", func(d *diagram.Doc) { tRel(d, "db", "mail", "Notifies", "rel_d") },
		nil, []string{`Rel_D(db, mail, "Notifies")`}},
	{"rel-removed", "basic", func(d *diagram.Doc) { removeEdge(d, "web", "db") },
		[]string{`Rel(web, db, "Reads and writes")`}, nil},
	{"element-added", "basic", func(d *diagram.Doc) { tAdd(d, "ops", "person", "Operator", "") },
		nil, []string{`Person(ops, "Operator")`}},
	{"element-added-to-boundary", "basic", func(d *diagram.Doc) { tAdd(d, "queue", "container_queue", "Orders", "shop").C4.Technology.Raw = "AMQP" },
		nil, []string{`ContainerQueue(queue, "Orders", "AMQP")`}},
	{"element-added-to-nested-boundary", "basic", func(d *diagram.Doc) { tAdd(d, "pay", "component", "Payment", "inner") },
		nil, []string{`Component(pay, "Payment")`}},
	{"element-removed", "basic", func(d *diagram.Doc) { removeNode(d, "cart") },
		[]string{`Component(cart, "Cart", "Go", "Holds items")`}, nil},
	{"element-moved", "basic", func(d *diagram.Doc) { tNode(d, "cart").Group = "shop" },
		[]string{`Component(cart, "Cart", "Go", "Holds items")`}, []string{`Component(cart, "Cart", "Go", "Holds items")`}},
	{"element-retyped", "basic", func(d *diagram.Doc) {
		n := tNode(d, "mail")
		n.C4.Type, n.Shape = "external_system_queue", c4ShapeOf("external_system_queue")
	}, []string{`System_Ext(mail, "Mail system", "Sends mails")`}, []string{`SystemQueue_Ext(mail, "Mail system", "Sends mails")`}},
	{"boundary-label", "basic", func(d *diagram.Doc) { group(d, "shop").Label.Raw = "Shopfront" },
		[]string{`Boundary(shop, "Shop", "system") {`}, []string{`Boundary(shop, "Shopfront", "system") {`}},
	{"boundary-type", "basic", func(d *diagram.Doc) { c4SetExtra(&group(d, "inner").Extras, diagram.C4TypeKey, "private") },
		[]string{`Boundary(inner, "Inner", "internal") {`}, []string{`Boundary(inner, "Inner", "private") {`}},
	{"boundary-added", "basic", func(d *diagram.Doc) {
		g := &diagram.Group{ID: "ext", Role: diagram.GroupC4Boundary, Label: diagram.Text{Raw: "Outside"}}
		c4SetExtra(&g.Extras, diagram.C4TypeKey, "company")
		d.Graph.Groups = append(d.Graph.Groups, g)
		tAdd(d, "x1", "system", "Ex", "ext")
	}, nil, []string{`Boundary(ext, "Outside", "company") {`, `System(x1, "Ex")`, "}"}},
	{"boundary-removed", "basic", func(d *diagram.Doc) {
		removeNode(d, "cart")
		for i, g := range d.Graph.Groups {
			if g.ID == "inner" {
				d.Graph.Groups = append(d.Graph.Groups[:i], d.Graph.Groups[i+1:]...)
				break
			}
		}
	}, []string{`Boundary(inner, "Inner", "internal") {`, `Component(cart, "Cart", "Go", "Holds items")`, "}"}, nil},
	{"style-changed", "basic", func(d *diagram.Doc) { tNode(d, "customer").Style = c4StyleOf("navy", "", "white") },
		[]string{`UpdateElementStyle(customer, $bgColor="grey", $fontColor="red")`}, []string{`UpdateElementStyle(customer, $bgColor="navy", $fontColor="white")`}},
	{"style-added", "basic", func(d *diagram.Doc) { tNode(d, "web").Style = c4StyleOf("", "red", "") },
		nil, []string{`UpdateElementStyle(web, $borderColor="red")`}},
	{"style-removed", "basic", func(d *diagram.Doc) { tNode(d, "customer").Style = diagram.Style{} },
		[]string{`UpdateElementStyle(customer, $bgColor="grey", $fontColor="red")`}, nil},
	{"rel-style-changed", "basic", func(d *diagram.Doc) {
		e := edgeBetween(d, "customer", "web")
		e.Style = c4StyleOf("", "green", "green")
		c4SetExtra(&e.Extras, diagram.C4OffsetYKey, "-10")
	}, []string{`UpdateRelStyle(customer, web, $textColor="blue", $lineColor="blue", $offsetY="-40")`}, []string{`UpdateRelStyle(customer, web, $textColor="green", $lineColor="green", $offsetY="-10")`}},
	{"rel-style-added", "basic", func(d *diagram.Doc) { edgeBetween(d, "web", "db").Style = c4StyleOf("", "red", "") },
		nil, []string{`UpdateRelStyle(web, db, $lineColor="red")`}},
	{"layout-changed", "basic", func(d *diagram.Doc) { c4SetExtra(&d.Extras, diagram.C4ShapesPerRowKey, "2") },
		[]string{`UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")`}, []string{`UpdateLayoutConfig($c4ShapeInRow="2", $c4BoundaryInRow="1")`}},
	{"layout-added", "bare", func(d *diagram.Doc) { c4SetExtra(&d.Extras, diagram.C4BoundariesPerRowKey, "3") },
		nil, []string{`UpdateLayoutConfig("", $c4BoundaryInRow="3")`}},
	{"layout-removed", "basic", func(d *diagram.Doc) { d.Extras = nil },
		[]string{`UpdateLayoutConfig($c4ShapeInRow="3", $c4BoundaryInRow="1")`}, nil},
	{"title", "basic", func(d *diagram.Doc) { d.Title = "Shop containers" },
		[]string{"title Container diagram for Shop"}, []string{"title Shop containers"}},
	{"title-removed", "basic", func(d *diagram.Doc) { d.Title = "" },
		[]string{"title Container diagram for Shop"}, nil},
	{"title-added", "bare", func(d *diagram.Doc) { d.Title = "Context" },
		nil, []string{"title Context"}},
	{"acc-title-added", "bare", func(d *diagram.Doc) { d.AccTitle = "Shop" },
		nil, []string{"accTitle: Shop"}},
	{"acc-descr-added", "bare", func(d *diagram.Doc) { d.AccDescr = "A shop and its users" },
		nil, []string{"accDescr: A shop and its users"}},
	{"level", "bare", func(d *diagram.Doc) { d.Sub = "container" },
		[]string{"C4Context"}, []string{"C4Container"}},
	{"deployment-node-label", "deploy", func(d *diagram.Doc) { group(d, "srv").Label.Raw = "Web server" },
		[]string{`Node(srv, "Server", "Debian", "Runs the app") {`}, []string{`Node(srv, "Web server", "Debian", "Runs the app") {`}},
	{"deployment-node-technology", "deploy", func(d *diagram.Doc) { c4SetExtra(&group(d, "dc").Extras, diagram.C4TypeKey, "Ubuntu") },
		[]string{`Deployment_Node(dc, "Data centre", "Linux") {`}, []string{`Deployment_Node(dc, "Data centre", "Ubuntu") {`}},
	{"deployment-element-added", "deploy", func(d *diagram.Doc) { tAdd(d, "db", "container_db", "Store", "srv") },
		nil, []string{`ContainerDb(db, "Store")`}},
	{"positions-new", "bare", func(d *diagram.Doc) { tNode(d, "a").Pos = &diagram.Point{X: 1, Y: 2} },
		nil, []string{"%% glimmer: pos a 1,2"}},
	{"positions-changed", "positions", func(d *diagram.Doc) { tNode(d, "a").Pos = &diagram.Point{X: 11, Y: 21} },
		[]string{"%% glimmer: pos a 10,20", "%% glimmer: pos GONE 1,1"}, []string{"%% glimmer: pos a 11,21"}},
}

func TestEdit_C4(t *testing.T) {
	for _, c := range c4EditCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "c4")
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

func TestEdit_C4StableAndCRLF(t *testing.T) {
	for _, c := range c4EditCases {
		dir := filepath.Join("testdata", "edits", "c4")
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

func TestEdit_C4NoFinalNewline(t *testing.T) {
	src := "C4Context\n    Person(a, \"A\")\n    System(b, \"B\")\n    Rel(a, b, \"Uses\")"
	for name, edit := range map[string]func(d *diagram.Doc){
		"label of the last element": func(d *diagram.Doc) { tNode(d, "b").Label.Raw = "Bee" },
		"relation label":            func(d *diagram.Doc) { edgeBetween(d, "a", "b").Label.Raw = "Calls" },
		"new element":               func(d *diagram.Doc) { tAdd(d, "c", "system", "C", "") },
		"new relation":              func(d *diagram.Doc) { tRel(d, "b", "a", "Replies", "rel") },
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: a final newline was added:\n%q", name, out)
		}
	}
}

// A document written from nothing reads back as the model.
func TestWrite_C4Canonical(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindC4, Sub: "container", Title: "Built in code", Graph: &diagram.GraphData{}}
	g := &diagram.Group{ID: "sys", Role: diagram.GroupC4Boundary, Label: diagram.Text{Raw: "System"}}
	c4SetExtra(&g.Extras, diagram.C4TypeKey, "SYSTEM")
	d.Graph.Groups = append(d.Graph.Groups, g)
	tAdd(d, "u", "person", "User", "").C4.Description.Raw = "Uses it"
	web := tAdd(d, "web", "container", "Web", "sys")
	web.C4.Technology.Raw = "Go"
	web.Style = c4StyleOf("grey", "", "")
	tAdd(d, "db", "container_db", "Store", "sys")
	tRel(d, "u", "web", "Uses", "rel_u").Label.Raw = "Uses"
	c4SetExtra(&d.Extras, diagram.C4ShapesPerRowKey, "2")
	out, fell := write(d)
	if fell {
		t.Errorf("canonical write fell back")
	}
	re := Parse(out)
	if len(re.Raw) != 0 || re.Validate() != nil {
		t.Fatalf("written text does not read cleanly:\n%s\n%v %v", out, re.Raw, re.Validate())
	}
	if !sameModel(kindWriters[diagram.KindC4], d, out) {
		t.Errorf("text does not read back as the model:\n%s", out)
	}
	for _, line := range []string{"C4Container", "title Built in code", `System_Boundary(sys, "System") {`, `Container(web, "Web", "Go")`,
		`UpdateElementStyle(web, $bgColor="grey")`, `Rel_U(u, web, "Uses")`, `UpdateLayoutConfig($c4ShapeInRow="2")`} {
		if !strings.Contains(out, line) {
			t.Errorf("missing %q in:\n%s", line, out)
		}
	}
}

// --- random edits -------------------------------------------------------------

var c4MutTypes = []string{"person", "external_person", "system", "system_db", "system_queue", "external_system", "container", "container_db",
	"container_queue", "external_container", "component", "component_db", "external_component_queue"}

var c4MutTexts = []string{"Plain words", "Two words", "Check (it) now", "a <br/> b", "unicode café", "x", "1", "end of line", "pipe | inside", "[brackets]", "colon: here", "a-b", "100%", "semi; colon"}

// c4Mutate applies one random model edit that the format can say.
func c4Mutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
	text := func() string { return c4MutTexts[r.Intn(len(c4MutTexts))] }
	pickNode := func() *diagram.Node {
		if len(g.Nodes) == 0 {
			return nil
		}
		return g.Nodes[r.Intn(len(g.Nodes))]
	}
	pickEdge := func() *diagram.Edge {
		if len(g.Edges) == 0 {
			return nil
		}
		return g.Edges[r.Intn(len(g.Edges))]
	}
	pickGroup := func() string {
		if len(g.Groups) == 0 || r.Intn(3) == 0 {
			return ""
		}
		return g.Groups[r.Intn(len(g.Groups))].ID
	}
	switch k := r.Intn(20); k {
	case 0:
		if n := pickNode(); n != nil {
			n.Label = diagram.Text{Raw: text()}
			return "label " + n.ID
		}
	case 1:
		if n := pickNode(); n != nil && n.C4 != nil && (diagram.C4Level(n.C4.Type) == "container" || diagram.C4Level(n.C4.Type) == "component") {
			n.C4.Technology = diagram.Text{Raw: text()}
			return "tech " + n.ID
		}
	case 2:
		if n := pickNode(); n != nil && n.C4 != nil {
			if r.Intn(3) == 0 {
				n.C4.Description = diagram.Text{}
			} else {
				n.C4.Description = diagram.Text{Raw: text()}
			}
			return "descr " + n.ID
		}
	case 3, 4:
		*next++
		tAdd(d, fmt.Sprintf("Mx%d", *next), c4MutTypes[r.Intn(len(c4MutTypes))], text(), pickGroup())
		return "add element"
	case 5:
		if n := pickNode(); n != nil {
			removeNode(d, n.ID)
			return "remove element " + n.ID
		}
	case 6, 7:
		if len(g.Nodes) > 0 {
			a, b := g.Nodes[r.Intn(len(g.Nodes))].ID, g.Nodes[r.Intn(len(g.Nodes))].ID
			for _, e := range g.Edges {
				if e.From == a && e.To == b {
					return "nothing"
				}
			}
			e := tRel(d, a, b, text(), []string{"rel", "birel", "rel_u", "rel_d", "rel_l", "rel_r", "rel_b"}[r.Intn(7)])
			if r.Intn(2) == 0 {
				c4SetExtra(&e.Extras, diagram.C4TechnKey, text())
			}
			return "add relation"
		}
	case 8:
		if e := pickEdge(); e != nil {
			removeEdge(d, e.From, e.To)
			return "remove relation"
		}
	case 9:
		if e := pickEdge(); e != nil {
			e.Label = diagram.Text{Raw: text()}
			return "relation label"
		}
	case 10:
		if e := pickEdge(); e != nil {
			c4SetExtra(&e.Extras, diagram.C4TechnKey, text())
			return "relation tech"
		}
	case 11:
		if e := pickEdge(); e != nil && c4Extra(e.Extras, diagram.C4IndexKey) == "" {
			typ := []string{"rel", "birel", "rel_u", "rel_d", "rel_l", "rel_r", "rel_b"}[r.Intn(7)]
			c4SetExtra(&e.Extras, diagram.C4TypeKey, typ)
			e.FromMarker, e.ToMarker = c4Markers(typ)
			return "relation kind"
		}
	case 12:
		if n := pickNode(); n != nil {
			if r.Intn(3) == 0 {
				n.Style = diagram.Style{}
			} else {
				n.Style = c4StyleOf([]string{"red", "#abc", ""}[r.Intn(3)], []string{"blue", ""}[r.Intn(2)], []string{"white", ""}[r.Intn(2)])
			}
			return "style " + n.ID
		}
	case 13:
		if n := pickNode(); n != nil {
			if r.Intn(2) == 0 {
				n.Pos = nil
			} else {
				n.Pos = &diagram.Point{X: r.Intn(500) - 100, Y: r.Intn(500)}
			}
			return "pos " + n.ID
		}
	case 14:
		if n := pickNode(); n != nil {
			if r.Intn(3) == 0 {
				n.Link = nil
			} else {
				n.Link = &diagram.NodeLink{Href: fmt.Sprintf("https://example.com/%d", r.Intn(100))}
			}
			return "link " + n.ID
		}
	case 15:
		if n := pickNode(); n != nil {
			n.Group = pickGroup()
			return "move " + n.ID
		}
	case 16:
		if len(g.Groups) > 0 {
			gr := g.Groups[r.Intn(len(g.Groups))]
			gr.Label = diagram.Text{Raw: text()}
			return "group label " + gr.ID
		}
	case 17:
		*next++
		id := fmt.Sprintf("Mg%d", *next)
		parent := pickGroup()
		gr := &diagram.Group{ID: id, Parent: parent, Role: diagram.GroupC4Boundary, Label: diagram.Text{Raw: id}}
		c4SetExtra(&gr.Extras, diagram.C4TypeKey, []string{"system", "SYSTEM", "boundary"}[r.Intn(3)])
		g.Groups = append(g.Groups, gr)
		for i := 1 + r.Intn(2); i > 0; i-- {
			*next++
			tAdd(d, fmt.Sprintf("Mx%d", *next), "container", "m", id)
		}
		return "add group " + id
	case 18:
		d.Title = []string{"", "A title", "Another"}[r.Intn(3)]
		return "title"
	case 19:
		if r.Intn(2) == 0 {
			d.Extras = nil
		} else {
			c4SetExtra(&d.Extras, diagram.C4ShapesPerRowKey, strconv.Itoa(1+r.Intn(5)))
		}
		return "layout"
	}
	return "nothing"
}

// Random model edits to every C4 document of both corpora never leave a text
// whose source map has a gap, and the text always reads back as the edited
// model, by splicing or, as a last resort, by writing the document canonically.
// The count of last resorts is held to a small share.
func TestMutation_C4NeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, dir := range []string{"mermaid-12.4.1/c4", "c4-quirks"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			base := Parse(src)
			if base.Kind != diagram.KindC4 || len(base.Raw) > 0 || len(base.Graph.Nodes) == 0 {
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
					log = append(log, c4Mutate(r, d, &next))
				}
				if err := d.Validate(); err != nil {
					continue // the edit made an invalid model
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
					t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s\n--- differences\n%s", f, seed, log, text, out, sigDiff(kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(Parse(out))))
				}
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*20 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// --- reading ------------------------------------------------------------------

func TestC4Corpus_Census(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/c4")
	if len(files) != 199 {
		t.Errorf("%d C4 corpus files, want 199", len(files))
	}
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindC4 || len(d.Raw) != 0 {
			t.Errorf("%s: kind %s, raw %q: Mermaid accepts every input of its own docs and specs", filepath.Base(f), d.Kind, rawTexts(d))
		}
	}
	quirks := corpusFiles(t, "c4-quirks")
	if len(quirks) != 77 {
		t.Errorf("%d quirk files, want 77", len(quirks))
	}
	withRaw := 0
	for _, f := range quirks {
		if len(mustParse(t, readFile(t, f)).Raw) > 0 {
			withRaw++
		}
	}
	if withRaw != 33 {
		t.Errorf("%d quirk files hold raw statements, want 33", withRaw)
	}
}

func c4One(t *testing.T, src string) *diagram.Doc {
	t.Helper()
	d := mustParse(t, src)
	if d.Kind != diagram.KindC4 {
		t.Fatalf("kind %s", d.Kind)
	}
	return d
}

func TestC4Read_AllMacros(t *testing.T) {
	want := map[string]string{
		"Person": "person", "Person_Ext": "external_person",
		"System": "system", "SystemDb": "system_db", "SystemQueue": "system_queue",
		"System_Ext": "external_system", "SystemDb_Ext": "external_system_db", "SystemQueue_Ext": "external_system_queue",
		"Container": "container", "ContainerDb": "container_db", "ContainerQueue": "container_queue",
		"Container_Ext": "external_container", "ContainerDb_Ext": "external_container_db", "ContainerQueue_Ext": "external_container_queue",
		"Component": "component", "ComponentDb": "component_db", "ComponentQueue": "component_queue",
		"Component_Ext": "external_component", "ComponentDb_Ext": "external_component_db", "ComponentQueue_Ext": "external_component_queue",
	}
	if len(want) != 20 {
		t.Fatal("the table lost a macro")
	}
	for word, typ := range want {
		d := c4One(t, "C4Context\n"+word+`(x, "X")`+"\n")
		if len(d.Raw) != 0 || len(d.Graph.Nodes) != 1 {
			t.Errorf("%s: raw %q nodes %d", word, rawTexts(d), len(d.Graph.Nodes))
			continue
		}
		n := d.Graph.Nodes[0]
		if n.C4 == nil || n.C4.Type != typ || !diagram.ValidC4Type(typ) {
			t.Errorf("%s: type %+v, want %s", word, n.C4, typ)
		}
		wantShape := diagram.ShapeRect
		switch {
		case strings.HasPrefix(typ, "person") || strings.HasPrefix(typ, "external_person"):
			wantShape = diagram.ShapeC4Person
		case strings.HasSuffix(typ, "_queue"):
			wantShape = diagram.ShapeQueue
		case strings.HasSuffix(typ, "_db"):
			wantShape = diagram.ShapeCylinder
		}
		if n.Shape != wantShape {
			t.Errorf("%s: shape %s, want %s", word, n.Shape, wantShape)
		}
	}
}

func TestC4Read_Headers(t *testing.T) {
	for word, sub := range map[string]string{"C4Context": "context", "C4Container": "container", "C4Component": "component", "C4Dynamic": "dynamic", "C4Deployment": "deployment"} {
		d := c4One(t, word+"\nPerson(a, \"A\")\n")
		if d.Sub != sub || c4HeaderWord(sub) != word {
			t.Errorf("%s: sub %q", word, d.Sub)
		}
	}
	// Mermaid takes a header that is not the first word as C4 only for the four
	// unanchored names; the reader then has no header and the whole text is raw.
	d := mustParse(t, "graph TD\nA[C4Container]\n")
	if d.Kind != diagram.KindC4 || len(d.Raw) != 1 || len(d.Graph.Nodes) != 0 {
		t.Errorf("flowchart naming C4Container: kind %s raw %q", d.Kind, rawTexts(d))
	}
}

func TestC4Read_Arguments(t *testing.T) {
	d := c4One(t, `C4Container
Container(a, "A", "tech", "descr", "sprite", "tags", "https://example.org")
Container(b, , "t2")
Container(c, "C", $descr="named", $techn="tn")
Container(d, "D", "", $tags="x")
Person(p, "P", $descr="d")
Person(q, "Q", "d", "s", "t", "l")
`)
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	byID := map[string]*diagram.Node{}
	for _, n := range d.Graph.Nodes {
		byID[n.ID] = n
	}
	a := byID["a"]
	if a.C4.Technology.Raw != "tech" || a.C4.Description.Raw != "descr" || a.C4.Sprite != "sprite" || a.C4.Tags != "tags" || a.Link == nil || a.Link.Href != "https://example.org" {
		t.Errorf("a: %+v link %+v", a.C4, a.Link)
	}
	if b := byID["b"]; b.Label.Raw != "" || b.C4.Technology.Raw != "t2" {
		t.Errorf("b: %q %+v", b.Label.Raw, b.C4)
	}
	if c := byID["c"]; c.C4.Description.Raw != "named" || c.C4.Technology.Raw != "tn" {
		t.Errorf("c: %+v", c.C4)
	}
	if dd := byID["d"]; dd.C4.Tags != "x" {
		t.Errorf("d: %+v", dd.C4)
	}
	// A named argument in the label's place is the label (an object, in Mermaid)
	// and sets nothing.
	if p := byID["p"]; p.Label.Raw != "P" || p.C4.Description.Raw != "d" {
		t.Errorf("p: %q %+v", p.Label.Raw, p.C4)
	}
	if q := byID["q"]; q.C4.Description.Raw != "d" || q.C4.Sprite != "s" || q.C4.Tags != "t" || q.Link.Href != "l" {
		t.Errorf("q: %+v", q.C4)
	}
}

func TestC4Read_Boundaries(t *testing.T) {
	d := c4One(t, `C4Deployment
Enterprise_Boundary(e, "E") {
    System_Boundary(s, "S", "tags1", "https://example.org") {
        Container(c, "C")
    }
    Boundary(b, "B", "company", "tg") {
        Container(c2, "C2")
    }
}
Container_Boundary(cb, "CB") {
    Container(c3, "C3")
}
Deployment_Node(dn, "DN", "Linux", "descr") {
    Node_L(nl, "NL") {
        Container(c4, "C4")
    }
}
Node_R(nr, "NR") {
    Container(c5, "C5")
}
`)
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	type want struct{ parent, typ, tags, node string }
	for id, w := range map[string]want{
		"e": {"", "ENTERPRISE", "", ""}, "s": {"e", "SYSTEM", "tags1", ""}, "b": {"e", "company", "tg", ""}, "cb": {"", "CONTAINER", "", ""},
		"dn": {"", "Linux", "", "node"}, "nl": {"dn", "node", "", "nodeL"}, "nr": {"", "node", "", "nodeR"},
	} {
		g := group(d, id)
		got := want{g.Parent, c4Extra(g.Extras, diagram.C4TypeKey), c4Extra(g.Extras, diagram.C4TagsKey), c4Extra(g.Extras, diagram.C4NodeKey)}
		if got != w || g.Role != diagram.GroupC4Boundary {
			t.Errorf("%s: %+v role %v, want %+v", id, got, g.Role, w)
		}
	}
	if l := c4Extra(group(d, "s").Extras, diagram.C4LinkKey); l != "https://example.org" {
		t.Errorf("link %q", l)
	}
	if got := c4Extra(group(d, "dn").Extras, diagram.C4DescrKey); got != "descr" {
		t.Errorf("descr %q", got)
	}
	if n := node(d, "c4"); n.Group != "nl" {
		t.Errorf("c4 is in %q", n.Group)
	}
	if err := d.Validate(); err != nil {
		t.Error(err)
	}
}

func TestC4Read_Relations(t *testing.T) {
	d := c4One(t, `C4Dynamic
Person(a, "A")
Person(b, "B")
Rel(a, b, "r1", "t1", "d1", "sp", "tg", "lk")
BiRel(b, a, "bi")
Rel_Up(a, b, "up")
RelIndex(7, b, b, "idx")
Rel_Back(a, a, "back")
`)
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	type want struct {
		typ, label       string
		fromMark, toMark diagram.Marker
	}
	// Rel(a, b) and Rel_Up(a, b) are one relation, the later statement winning.
	got := map[string]*diagram.Edge{}
	for _, e := range d.Graph.Edges {
		got[e.From+">"+e.To] = e
	}
	if len(d.Graph.Edges) != 4 {
		t.Fatalf("%d edges, want 4 (a>b once)", len(d.Graph.Edges))
	}
	ab := got["a>b"]
	if c4Extra(ab.Extras, diagram.C4TypeKey) != "rel_u" || ab.Label.Raw != "up" || c4Extra(ab.Extras, diagram.C4TechnKey) != "t1" || c4Extra(ab.Extras, diagram.C4DescrKey) != "d1" {
		t.Errorf("a>b: %+v %q", ab.Extras, ab.Label.Raw)
	}
	if e := got["b>a"]; e.FromMarker != diagram.MarkerArrow || e.ToMarker != diagram.MarkerArrow {
		t.Errorf("BiRel markers %v %v", e.FromMarker, e.ToMarker)
	}
	if e := got["a>a"]; e.FromMarker != diagram.MarkerArrow || e.ToMarker != diagram.MarkerNone {
		t.Errorf("Rel_Back markers %v %v", e.FromMarker, e.ToMarker)
	}
	if e := got["b>b"]; c4Extra(e.Extras, diagram.C4IndexKey) != "7" || c4Extra(e.Extras, diagram.C4TypeKey) != "rel" {
		t.Errorf("RelIndex %+v", e.Extras)
	}
}

func TestC4Read_Styles(t *testing.T) {
	d := c4One(t, `C4Context
Person(a, "A")
Person(b, "B")
Boundary(g, "G") {
    System(s, "S")
}
Rel(a, b, "x")
UpdateElementStyle(a, $bgColor="red", $fontColor="white", $borderColor="rgb(1,2,3)", $shadowing="true", $legendText="L")
UpdateElementStyle(g, "yellow", "black", "green", "x", "RoundedBoxShape()")
UpdateRelStyle(a, b, $textColor="blue", $lineColor="green", $offsetX="12px", $offsetY="-3")
UpdateLayoutConfig($c4ShapeInRow="2", $c4BoundaryInRow="3")
`)
	if len(d.Raw) != 0 {
		t.Fatalf("raw %q", rawTexts(d))
	}
	a := node(d, "a")
	if a.Style.Fill == nil || a.Style.Color == nil || a.Style.Stroke == nil || a.C4.Shadowing != "true" || a.C4.LegendText != "L" {
		t.Errorf("a style %+v %+v", a.Style, a.C4)
	}
	if bg, border, font := c4StyleParts(group(d, "g").Style); bg != "yellow" || border != "green" || font != "black" {
		t.Errorf("g style %q %q %q", bg, border, font)
	}
	if c4Extra(group(d, "g").Extras, diagram.C4ShapeKey) != "RoundedBoxShape()" {
		t.Errorf("g shape %+v", group(d, "g").Extras)
	}
	e := edgeBetween(d, "a", "b")
	if c4Extra(e.Extras, diagram.C4OffsetXKey) != "12" || c4Extra(e.Extras, diagram.C4OffsetYKey) != "-3" || e.Style.Stroke == nil || e.Style.Color == nil {
		t.Errorf("rel style %+v %+v", e.Style, e.Extras)
	}
	if c4Extra(d.Extras, diagram.C4ShapesPerRowKey) != "2" || c4Extra(d.Extras, diagram.C4BoundariesPerRowKey) != "3" {
		t.Errorf("layout %+v", d.Extras)
	}
}

func TestC4Read_Text(t *testing.T) {
	d := c4One(t, "C4Context\n  title  A title \naccTitle: An access title\naccDescr: one line\nPerson(a, \"A\")\n")
	if d.Title != " A title " || d.AccTitle != "An access title" || d.AccDescr != "one line" {
		t.Errorf("%q %q %q", d.Title, d.AccTitle, d.AccDescr)
	}
	d = c4One(t, "C4Context\naccDescr {\n   many\n     lines  \n}\naccDescription  another\nPerson(a, \"A\")\n")
	if d.AccDescr != " another" {
		t.Errorf("accDescription: %q", d.AccDescr)
	}
	d = c4One(t, "C4Context\naccDescr {\n   many\n     lines  \n}\nPerson(a, \"A\")\n")
	if d.AccDescr != "many\nlines" {
		t.Errorf("accDescr block: %q", d.AccDescr)
	}
}

func TestC4Read_Garbage(t *testing.T) {
	for _, src := range []string{
		"C4Context\nPerson(a, \"A\") %% trailing\nPerson(b, \"B\")\n",
		"C4Context\nPerson(a, \"A\") Person(b, \"B\")\n",
		"C4Context\nPerson (a, \"A\")\n",
		"C4Context\nPerson(a,\n \"A\")\n",
		"C4Context\nPerson()\n",
		"C4Context\nPerson(a, \"A)\n",
		"C4Context\nPerson(a, B)\n",
		"C4Context\nBoundary(b, \"B\") {\nPerson(a, \"A\")\n",
		"C4Context\n}\n",
		"C4Context\nLay_U(a, b)\n",
		"C4Context\ndirection LR\n",
		"C4Context\nPerson(a, \"A\");\n",
		"C4Context\nPerson(a, \"A\", $descr)\n",
		"C4Context\nPerson(a, \"A\")\nRel(a, nowhere, \"x\")\n",
		"C4Context\nPerson(a, \"A\")\nRel(a, a)\n",
		"C4Context\nUpdateElementStyle(nobody, $bgColor=\"red\")\n",
		"C4Context\nUpdateLayoutConfig(\"0\")\n",
		"C4Context\naccDescr {\n}\n",
		"C4Context\nC4Context\n",
	} {
		d := mustParse(t, src)
		if len(d.Raw) == 0 {
			t.Errorf("%q read whole", src)
		}
		if err := d.Validate(); err != nil {
			t.Errorf("%q: %v", src, err)
		}
	}
	// A faulty line leaves the lines around it alone.
	d := mustParse(t, "C4Context\nPerson(a, \"A\")\nLay_U(a, b)\nPerson(b, \"B\")\n")
	if len(d.Graph.Nodes) != 2 || len(d.Raw) != 1 || d.Raw[0].Text != "Lay_U(a, b)\n" || d.Raw[0].Line != 3 {
		t.Errorf("nodes %d raw %+v", len(d.Graph.Nodes), d.Raw)
	}
}

// Every statement kind says which model facets it declares.
func TestC4Read_Refs(t *testing.T) {
	d := c4One(t, `C4Container
title T
Boundary(b, "B") {
    Container(c, "C", "tech")
}
Person(p, "P")
Rel(p, c, "uses")
UpdateElementStyle(c, $bgColor="red")
UpdateLayoutConfig("2")
`)
	kinds := map[string][]string{}
	for _, st := range d.Source.Stmts {
		var rs []string
		for _, r := range st.Refs {
			rs = append(rs, r.Elem+"/"+r.Part)
		}
		kinds[st.Kind] = append(kinds[st.Kind], strings.Join(rs, " "))
	}
	for kind, want := range map[string]string{
		"header": "doc/sub", "title": "doc/title", "subgraph": "group:b/decl group:b/label",
		"subgraph-end": "group:b/end", "layout": "doc/layout",
	} {
		if len(kinds[kind]) != 1 || !strings.Contains(kinds[kind][0], want) {
			t.Errorf("%s: refs %q, want %q", kind, kinds[kind], want)
		}
	}
	if !strings.Contains(strings.Join(kinds["element"], "|"), "node:c/tech") || !strings.Contains(strings.Join(kinds["rel"], "|"), "edge:e0/label") ||
		!strings.Contains(strings.Join(kinds["update"], "|"), "node:c/style") {
		t.Errorf("refs %q", kinds)
	}
	// Elements in a boundary have it as Group.
	for _, st := range d.Source.Stmts {
		if st.Kind == "element" && strings.Contains(fmt.Sprint(st.Refs), "node:c/") && st.Group != "b" {
			t.Errorf("c is in group %q", st.Group)
		}
	}
}

// FuzzC4: whatever the text, Parse returns without panicking or hanging within
// a deadline bounded by the input, and an accepted document writes canonically.
func FuzzC4(f *testing.F) {
	addFuzzCorpus(f, "mermaid-12.4.1/c4", "c4-quirks")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindC4, src)
	})
}
