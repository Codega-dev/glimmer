package view

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// erFigure builds src as an entity relationship diagram, settles it at width
// 800 and returns the figure.
func erFigure(t *testing.T, src string) *graphFigure {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindER {
		t.Fatalf("kind %v for %q", d.Kind, src)
	}
	f := figureOf(t, d, nil)
	settle(f, 800)
	return f
}

// findTable is the attribute table inside an entity's widget, nil when it has
// none.
func findTable(w core.Widget) *attrTable {
	if t, ok := w.(*attrTable); ok {
		return t
	}
	for _, c := range w.Children() {
		if t := findTable(c); t != nil {
			return t
		}
	}
	return nil
}

// laidEntity measures and lays out the widget of entity id at the origin and
// returns it with its table.
func laidEntity(t *testing.T, f *graphFigure, id string) (core.Widget, *attrTable) {
	t.Helper()
	n := f.graph.Node(id)
	if n == nil {
		t.Fatalf("no entity %q", id)
	}
	sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	n.Widget.Layout(render.Rect{W: sz.W, H: sz.H})
	return n.Widget, findTable(n.Widget)
}

// erCorpus lists the entity relationship diagrams of the Mermaid corpus.
func erCorpus(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "mermaid-12.4.1", "er", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no ER corpus: %v", err)
	}
	files, _ = sweepCorpus(files)
	out := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		if mermaid.Parse(string(b)).Kind == diagram.KindER {
			out["mermaid/er/"+filepath.Base(f)] = string(b)
		}
	}
	return out
}

// TestERView_Corpus: every entity relationship diagram of the corpus builds in
// both themes, with finite node bounds that do not overlap, and its labels
// meet no label, line or node and whose lines run through no group title. Under
// -short it runs the light theme only, so every diagram is still built, laid
// out and checked.
func TestERView_Corpus(t *testing.T) {
	corpus := erCorpus(t)
	if len(corpus) < corpusLeastOf(100, true) {
		t.Fatalf("only %d entity relationship diagrams in the corpus", len(corpus))
	}
	var names []string
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = []*theme.Theme{lightTheme()}
	}
	for _, th := range themes {
		useTheme(t, th)
		labels := 0
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			f := figureOf(t, d, nil)
			sz, _ := settle(f, 800)
			if sz.W < 0 || sz.H < 0 || sz.W > 800 {
				t.Errorf("%s: size %v at width 800", name, sz)
			}
			if d.Graph == nil {
				continue
			}
			var rects []render.Rect
			var ids []string
			for _, n := range d.Graph.Nodes {
				if f.graph.Node(n.ID) == nil {
					t.Errorf("%s: no graph node for entity %q", name, n.ID)
					continue
				}
				r := modelRect(t, f, n.ID)
				if r.W <= 0 || r.H <= 0 || math.Abs(float64(r.X)) > 1e6 || math.Abs(float64(r.Y)) > 1e6 {
					t.Errorf("%s: entity %s at %v", name, n.ID, r)
				}
				rects, ids = append(rects, r), append(ids, n.ID)
			}
			for i := range rects {
				for j := i + 1; j < len(rects); j++ {
					if !rects[i].Intersect(rects[j]).IsEmpty() {
						t.Errorf("%s: %s %v overlaps %s %v", name, ids[i], rects[i], ids[j], rects[j])
					}
				}
			}
			a := f.graph.AuditRoutes()
			labels += a.Labels
			if got := a.LabelsOnEdges + a.LabelsOnLabels + a.LabelsOnNodes; got > 0 {
				t.Errorf("%s: %d labels on lines, labels or nodes (%+v)", name, got, a)
			}
			if a.RoutesOnGroupTitles > 0 {
				t.Errorf("%s: %d routes through a group title", name, a.RoutesOnGroupTitles)
			}
		}
		t.Logf("%d labels in %d diagrams, none on a line, label or node", labels, len(names))
	}
}

// TestERView_EntityIsAFlatCardWithAlignedColumns: an entity is its name over
// its attributes, and every cell of a column starts at one x, in the order
// type, name, keys, comment.
func TestERView_EntityIsAFlatCardWithAlignedColumns(t *testing.T) {
	f := erFigure(t, "erDiagram\n  A {\n    string name PK \"the name\"\n    int number\n    uuid ref FK, UK \"another\"\n  }\n")
	w, tbl := laidEntity(t, f, "A")
	if tbl == nil || len(tbl.cells) != 3 {
		t.Fatalf("table %+v", tbl)
	}
	for c := 0; c < numCols; c++ {
		x, seen := 0, false
		for r := range tbl.cells {
			l := tbl.cells[r][c]
			if l == nil {
				continue
			}
			if !seen {
				x, seen = l.Bounds().X, true
			} else if l.Bounds().X != x {
				t.Errorf("column %d: row %d starts at %d, the first at %d", c, r, l.Bounds().X, x)
			}
		}
	}
	for c := 1; c < numCols; c++ {
		prev, cur := tbl.cells[0][c-1], tbl.cells[0][c]
		if prev != nil && cur != nil && cur.Bounds().X < prev.Bounds().Right() {
			t.Errorf("column %d starts at %d, inside column %d (ends %d)", c, cur.Bounds().X, c-1, prev.Bounds().Right())
		}
	}
	if k := tbl.cells[2][colKeys]; k == nil || k.Text != "FK, UK" {
		t.Errorf("keys cell %+v, want FK, UK", k)
	}
	// Every cell sits inside the card.
	card := w.Bounds()
	for r := range tbl.cells {
		for c, l := range tbl.cells[r] {
			if l != nil && (l.Bounds().Right() > card.Right() || l.Bounds().Bottom() > card.Bottom()) {
				t.Errorf("cell %d,%d %v sticks out of the card %v", r, c, l.Bounds(), card)
			}
		}
	}
}

// TestERView_UnusedColumnsTakeNoRoom: a column no attribute of the entity uses
// has no width and no gap, so the table is as wide as the columns it has.
func TestERView_UnusedColumnsTakeNoRoom(t *testing.T) {
	both := erFigure(t, "erDiagram\n  A {\n    string name PK \"c\"\n  }\n  B {\n    string name\n  }\n")
	_, ta := laidEntity(t, both, "A")
	_, tb := laidEntity(t, both, "B")
	if !ta.used[colKeys] || !ta.used[colComment] || tb.used[colKeys] || tb.used[colComment] || tb.used[colType] != true {
		t.Fatalf("used: A %v, B %v", ta.used, tb.used)
	}
	gap := theme.Active().Tokens.Space(entityColGapMult)
	wantB := tb.colW[colType] + tb.colW[colName] + gap
	if got := tb.measure(commentW()).W; got != wantB {
		t.Errorf("B's table is %d wide, want %d (two columns and one gap)", got, wantB)
	}
	if ta.measure(commentW()).W <= tb.measure(commentW()).W {
		t.Errorf("A, with four columns, is no wider than B with two")
	}
	if tb.colW[colKeys] != 0 || tb.colW[colComment] != 0 {
		t.Errorf("unused columns have widths %v", tb.colW)
	}
}

// TestERView_NoAttributesIsJustTheName: an entity with no attributes draws its
// name alone, with no table.
func TestERView_NoAttributesIsJustTheName(t *testing.T) {
	f := erFigure(t, "erDiagram\n  A\n  B {\n    int x\n  }\n  A ||--o{ B : has\n")
	_, ta := laidEntity(t, f, "A")
	if ta != nil {
		t.Errorf("A has a table: %+v", ta)
	}
	a := f.graph.Node("A").Widget.Measure(render.Constraints{MaxW: 1024})
	b := f.graph.Node("B").Widget.Measure(render.Constraints{MaxW: 1024})
	if a.H >= b.H || a.W <= 0 {
		t.Errorf("A %v is not shorter than B %v", a, b)
	}
}

// TestERView_LongCommentWrapsAndIsNotClipped: a long comment wraps at the
// markdown width, its row grows to hold every line, and no cell leaves the
// card.
func TestERView_LongCommentWrapsAndIsNotClipped(t *testing.T) {
	long := strings.Repeat("a long comment that goes on and on ", 8)
	f := erFigure(t, "erDiagram\n  A {\n    int x \""+long+"\"\n    int y\n  }\n")
	w, tbl := laidEntity(t, f, "A")
	c := tbl.cells[0][colComment]
	if c == nil {
		t.Fatal("no comment cell")
	}
	if cap := commentW(); c.Bounds().W > cap {
		t.Errorf("comment is %d wide, wraps at %d", c.Bounds().W, cap)
	}
	oneLine, _ := theme.UITextMetrics(theme.UITextStyleBody)
	if c.Bounds().H < 3*oneLine {
		t.Errorf("comment is %d high, one line is %d: it did not wrap", c.Bounds().H, oneLine)
	}
	if tbl.rowH[0] < c.Bounds().H {
		t.Errorf("row 0 is %d high, its comment %d", tbl.rowH[0], c.Bounds().H)
	}
	if c.Bounds().Bottom() > w.Bounds().Bottom() || c.Bounds().Right() > w.Bounds().Right() {
		t.Errorf("comment %v clipped by the card %v", c.Bounds(), w.Bounds())
	}
	// The row below starts under the comment, not over it.
	if y := tbl.cells[1][colName].Bounds().Y; y < c.Bounds().Bottom() {
		t.Errorf("next row at %d, comment ends at %d", y, c.Bounds().Bottom())
	}
}

// TestERView_CardinalityMarkers: each cardinality draws as its own marker at
// the end it was written on, and the parent cardinality draws as none, as
// Mermaid does.
func TestERView_CardinalityMarkers(t *testing.T) {
	cases := []struct {
		src      string
		from, to graphs.EdgeMarker
	}{
		{"A ||--|| B", graphs.MarkerOne, graphs.MarkerOne},
		{"A |o--o| B", graphs.MarkerZeroOrOne, graphs.MarkerZeroOrOne},
		{"A }o--o{ B", graphs.MarkerZeroOrMore, graphs.MarkerZeroOrMore},
		{"A }|--|{ B", graphs.MarkerOneOrMore, graphs.MarkerOneOrMore},
		{"A ||--o{ B", graphs.MarkerOne, graphs.MarkerZeroOrMore},
		{"A }o--|| B", graphs.MarkerZeroOrMore, graphs.MarkerOne},
		{"A }|--o| B", graphs.MarkerOneOrMore, graphs.MarkerZeroOrOne},
		{"A one or zero to many B", graphs.MarkerZeroOrOne, graphs.MarkerZeroOrMore},
		{"A u--|| B", graphs.MarkerNone, graphs.MarkerOne},
	}
	for _, c := range cases {
		f := erFigure(t, "erDiagram\n  "+c.src+" : r\n")
		es := f.graph.Edges()
		if len(es) != 1 {
			t.Fatalf("%s: %d edges", c.src, len(es))
		}
		if es[0].SourceMarker != c.from || es[0].TargetMarker != c.to {
			t.Errorf("%s: markers %v, %v; want %v, %v", c.src, es[0].SourceMarker, es[0].TargetMarker, c.from, c.to)
		}
	}
}

// TestERView_IdentifyingSolidAndNonIdentifyingDashed.
func TestERView_IdentifyingSolidAndNonIdentifyingDashed(t *testing.T) {
	f := erFigure(t, "erDiagram\n  A ||--o{ B : solid\n  A ||..o{ C : dashed\n  A ||--o{ D : \"optionally to\"\n  A one to many E : words\n  A one optionally to many F : words\n")
	want := map[string]graphs.LineStyle{"B": graphs.LineSolid, "C": graphs.LineDashed, "D": graphs.LineSolid, "E": graphs.LineSolid, "F": graphs.LineDashed}
	for _, e := range f.graph.Edges() {
		if w, ok := want[e.ToID]; ok && e.Line != w {
			t.Errorf("A to %s: line %v, want %v", e.ToID, e.Line, w)
		}
	}
}

// TestERView_RolesAndShapesOfRelationships: the role is the label, empty ones
// included; a relationship from an entity to itself is a loop with its label
// on it; several between one pair are separate edges, all drawn.
func TestERView_RolesAndShapesOfRelationships(t *testing.T) {
	f := erFigure(t, "erDiagram\n  A ||--o{ A : manages\n  A ||--o{ B : owns\n  A }o--o{ B : reviews\n  B ||--|| A : \"\"\n  B ||--o{ C : \"*bold* role\"\n")
	es := f.graph.Edges()
	if len(es) != 5 {
		t.Fatalf("%d edges", len(es))
	}
	labels := map[string]string{}
	for _, e := range es {
		labels[e.FromID+">"+e.ToID+":"+e.Label] = e.Label
	}
	for _, want := range []string{"A>A:manages", "A>B:owns", "A>B:reviews", "B>A:", "B>C:bold role"} {
		if _, ok := labels[want]; !ok {
			t.Errorf("no edge %q in %v", want, labels)
		}
	}
	for _, e := range es {
		if e.FromID == e.ToID && (e.LabelPlacement != graphs.LabelOnLine || e.LabelAt == nil) {
			t.Errorf("the loop's label is %v at %v, want on the loop", e.LabelPlacement, e.LabelAt)
		}
	}
	a := f.graph.AuditRoutes()
	if a.Labels != 4 {
		t.Errorf("%d labels drawn, want the four non-empty roles", a.Labels)
	}
}

// TestERView_MarkdownInNamesAndRoles: names and roles read as Markdown, though
// the codec keeps them as written; the document itself is not changed.
func TestERView_MarkdownInNamesAndRoles(t *testing.T) {
	d := mermaid.Parse("erDiagram\n  A[\"a **bold** name\"]\n  A ||--o{ B : \"*soft* role\"\n")
	before := d.Graph.Nodes[0].Label.Markdown || d.Graph.Edges[0].Label.Markdown
	f := figureOf(t, d, nil)
	settle(f, 800)
	if before || d.Graph.Nodes[0].Label.Markdown || d.Graph.Edges[0].Label.Markdown {
		t.Error("the view changed the document's labels")
	}
	if got := f.graph.Edges()[0].Label; got != "soft role" {
		t.Errorf("role %q, want the Markdown read", got)
	}
	// The name's bold word is a bold run in its label.
	var bold bool
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if l, ok := w.(*inputs.Label); ok && l.Text == "bold" && l.TextAttr != nil && l.TextAttr.Bold {
			bold = true
		}
		for _, c := range w.Children() {
			walk(c)
		}
	}
	walk(f.graph.Node("A").Widget)
	if !bold {
		t.Error("the bold word of a name is not bold")
	}
}

// TestERView_SubgraphsAreNestedGroups: subgraphs draw as groups inside groups,
// an entity inside the one that lists it, each with the direction it names.
func TestERView_SubgraphsAreNestedGroups(t *testing.T) {
	f := erFigure(t, "erDiagram\n  subgraph outer\n    direction LR\n    subgraph inner [Inner group]\n      A ||--o{ B : x\n    end\n    C ||--o{ A : y\n  end\n  D\n")
	g := f.graph
	if n := g.Node("inner"); n == nil || n.ParentID != "outer" {
		t.Fatalf("inner group %+v", n)
	}
	if n := g.Node("outer"); n == nil || n.ParentID != "" {
		t.Fatalf("outer group %+v", n)
	}
	if g.Node("A").ParentID != "inner" || g.Node("C").ParentID != "outer" || g.Node("D").ParentID != "" {
		t.Errorf("parents: A %q C %q D %q", g.Node("A").ParentID, g.Node("C").ParentID, g.Node("D").ParentID)
	}
	inner, outer := g.Node("inner"), g.Node("outer")
	if !(inner.ZBack && outer.ZBack) {
		t.Errorf("groups are not drawn behind their members")
	}
	// An LR group lays its members left to right.
	pos := g.NodePositions()
	if !(pos["C"].X < pos["A"].X) {
		t.Errorf("C at %v, A at %v: the outer group is not left to right", pos["C"], pos["A"])
	}
	if a := g.AuditRoutes(); a.RoutesOnGroupTitles != 0 {
		t.Errorf("%d routes through a group title", a.RoutesOnGroupTitles)
	}
}

// TestERView_DirectionOfTheDiagram: `direction LR` lays entities left to right.
func TestERView_DirectionOfTheDiagram(t *testing.T) {
	tb := erFigure(t, "erDiagram\n  A ||--o{ B : x\n")
	lr := erFigure(t, "erDiagram\n  direction LR\n  A ||--o{ B : x\n")
	p, q := tb.graph.NodePositions(), lr.graph.NodePositions()
	if !(p["B"].Y > p["A"].Y && math.Abs(float64(p["B"].X-p["A"].X)) < 4) {
		t.Errorf("top to bottom: A %v B %v", p["A"], p["B"])
	}
	if !(q["B"].X > q["A"].X && math.Abs(float64(q["B"].Y-q["A"].Y)) < 4) {
		t.Errorf("left to right: A %v B %v", q["A"], q["B"])
	}
}

// TestERView_StyleColoursAsTheFlowchartTreatsThem: classDef, class, `:::` and
// style colour an entity's fill, outline and text; an unstyled entity keeps the
// theme's.
func TestERView_StyleColoursAsTheFlowchartTreatsThem(t *testing.T) {
	src := "erDiagram\n  classDef c fill:#d4f4dd,stroke:#2e7d32,color:#1b5e20\n  A:::c {\n    string name\n  }\n  B {\n    string name\n  }\n  C {\n    string name\n  }\n  A ||--o{ B : x\n  B ||--o{ C : y\n  style B fill:#ffffff,stroke:#ff0000,stroke-width:3px,color:#0000ff\n"
	f := erFigure(t, src)
	tk := theme.Active().Tokens
	box := func(id string) *inputs.Container {
		c, ok := f.graph.Node(id).Widget.(*inputs.Container)
		if !ok {
			t.Fatalf("%s is %T", id, f.graph.Node(id).Widget)
		}
		return c
	}
	if got, want := box("A").Fill.Resolve(tk), (color.RGBA{0xd4, 0xf4, 0xdd, 0xff}); got != want {
		t.Errorf("A fill %v, want %v", got, want)
	}
	if got, want := box("A").BorderColor.Resolve(tk), (color.RGBA{0x2e, 0x7d, 0x32, 0xff}); got != want {
		t.Errorf("A outline %v, want %v", got, want)
	}
	if got, want := box("B").BorderColor.Resolve(tk), (color.RGBA{0xff, 0, 0, 0xff}); got != want {
		t.Errorf("B outline %v, want %v", got, want)
	}
	if w := box("B").BorderWidth.Literal; w != 3 {
		t.Errorf("B outline is %d wide, want 3", w)
	}
	if got, want := box("C").Fill.Resolve(tk), tk.SurfaceHigh; got != want {
		t.Errorf("C fill %v, want the theme's %v", got, want)
	}
	// The text colour reaches the name and the cells.
	_, ta := laidEntity(t, f, "A")
	if got, want := ta.cells[0][colName].ResolvedTextColor(), (color.RGBA{0x1b, 0x5e, 0x20, 0xff}); got != want {
		t.Errorf("A's attribute text %v, want %v", got, want)
	}
	_, tb := laidEntity(t, f, "B")
	if got, want := tb.cells[0][colName].ResolvedTextColor(), (color.RGBA{0, 0, 0xff, 0xff}); got != want {
		t.Errorf("B's attribute text %v, want %v", got, want)
	}
}

// TestERView_RawStatementsAreNotDrawn: a statement the reader could not
// understand is never drawn and does not break the rest.
func TestERView_RawStatementsAreNotDrawn(t *testing.T) {
	d := mermaid.Parse("erDiagram\n  A ||--o{ B : has\n  class Nope c\n  C {\n    int x\n")
	if len(d.Raw) == 0 {
		t.Fatal("the sample has no raw statement")
	}
	f := figureOf(t, d, nil)
	settle(f, 800)
	for _, n := range f.graph.Nodes() {
		if n.NodeID == "Nope" || n.NodeID == "C" {
			t.Errorf("raw text became node %q", n.NodeID)
		}
	}
	if len(f.graph.Edges()) != len(d.Graph.Edges) || f.graph.Node("A") == nil || f.graph.Node("B") == nil {
		t.Errorf("%d edges for %d relationships", len(f.graph.Edges()), len(d.Graph.Edges))
	}
	// Build adds the muted note for the unread lines under the figure.
	if w := Build(d, nil); w.ID() != "diagram" {
		t.Errorf("no note under a diagram with raw statements: %q", w.ID())
	}
}

// TestERView_DrawsAndIsDeterministic: the same document builds the same
// arrangement, and it draws ink.
func TestERView_DrawsAndIsDeterministic(t *testing.T) {
	src := "erDiagram\n  A ||--o{ B : x\n  B }o--|{ C : y\n  A {\n    int id PK\n  }\n"
	var pos [2]map[string]render.Point
	for i := range pos {
		f := erFigure(t, src)
		if _, drawn := settle(f, 800); !drawn {
			t.Fatal("nothing drawn")
		}
		pos[i] = f.graph.NodePositions()
	}
	for id, p := range pos[0] {
		if pos[1][id] != p {
			t.Errorf("%s moved between builds: %v, %v", id, p, pos[1][id])
		}
	}
	if !Draws(diagram.KindER) {
		t.Error("the view does not draw the kind")
	}
}

// TestERView_SpacingHoldsBothMarkersAndTheRole: between two entities the gap is
// wide enough for a marker at each end and the role between them.
func TestERView_SpacingHoldsBothMarkersAndTheRole(t *testing.T) {
	f := erFigure(t, "erDiagram\n  A ||--o{ B : places\n")
	a, b := modelRect(t, f, "A"), modelRect(t, f, "B")
	gap := b.Y - a.Bottom()
	in1, _ := graphs.MarkerExtent(graphs.MarkerOne, edgeWidthNormal)
	in2, _ := graphs.MarkerExtent(graphs.MarkerZeroOrMore, edgeWidthNormal)
	lineH, _ := theme.UITextMetrics(theme.UITextStyleBody)
	if need := int(in1+in2) + lineH; gap < need {
		t.Errorf("gap %d between the entities, markers and role need %d", gap, need)
	}
}

// TestParentFirst: a group comes after the one that holds it, whatever order
// the model lists them in, and a group whose parent is missing stays.
func TestParentFirst(t *testing.T) {
	groups := []*diagram.Group{{ID: "c", Parent: "d"}, {ID: "d"}, {ID: "x", Parent: "gone"}, {ID: "e", Parent: "c"}}
	var order []string
	for _, g := range parentFirst(groups) {
		order = append(order, g.ID)
	}
	if got := strings.Join(order, ","); got != "d,c,x,e" {
		t.Errorf("order %s, want d,c,x,e", got)
	}
	// A cycle (which the reader never makes) still places every group once.
	cyc := []*diagram.Group{{ID: "a", Parent: "b"}, {ID: "b", Parent: "a"}}
	if n := len(parentFirst(cyc)); n != 2 {
		t.Errorf("a cycle placed %d groups", n)
	}
}
