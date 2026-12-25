package view

import (
	"image/color"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// stateFigure builds src as a state diagram, settles it at width 800 and
// returns the figure.
func stateFigure(t *testing.T, src string) *graphFigure {
	t.Helper()
	d := mermaid.Parse(src)
	if d.Kind != diagram.KindState {
		t.Fatalf("kind %v for %q", d.Kind, src)
	}
	f := figureOf(t, d, nil)
	settle(f, 800)
	return f
}

// modelRect is where model node id sits, in the graph's own space.
func modelRect(t *testing.T, f *graphFigure, id string) render.Rect {
	t.Helper()
	n := f.graph.Node(id)
	if n == nil {
		t.Fatalf("no graph node %q", id)
	}
	sz := n.Widget.Measure(render.Constraints{MaxW: 1024, MaxH: 1024})
	if n.W > 0 && n.H > 0 {
		sz = render.Size{W: n.W, H: n.H}
	}
	p := f.graph.NodePositions()[id]
	return render.Rect{X: p.X, Y: p.Y, W: sz.W, H: sz.H}
}

func shapeOfNode(t *testing.T, f *graphFigure, id string) *shapeNode {
	t.Helper()
	n := f.graph.Node(id)
	if n == nil {
		t.Fatalf("no graph node %q", id)
	}
	s, ok := n.Widget.(*shapeNode)
	if !ok {
		t.Fatalf("node %q is %T", id, n.Widget)
	}
	return s
}

// stateCorpus lists the state diagrams of both corpora.
func stateCorpus(t *testing.T) (out map[string]string, stepped bool) {
	t.Helper()
	out = map[string]string{}
	for name, src := range wikiCorpus(t) {
		if mermaid.Parse(src).Kind == diagram.KindState {
			out["wiki/"+name] = src
		}
	}
	files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", "mermaid-12.4.1", "state", "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no state corpus: %v", err)
	}
	files, stepped = sweepCorpus(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		out["mermaid/"+filepath.Base(f)] = string(b)
	}
	return out, stepped
}

// TestStateView_Corpus: every state diagram of the corpora builds without a
// panic, draws, and lays its nodes out at finite, non-empty, disjoint
// rectangles, in both themes. Under -short it runs the light theme only, so
// every diagram is still built, laid out and checked.
func TestStateView_Corpus(t *testing.T) {
	corpus, stepped := stateCorpus(t)
	if len(corpus) < corpusLeastOf(100, stepped) {
		t.Fatalf("only %d state diagrams in the corpora", len(corpus))
	}
	names := make([]string, 0, len(corpus))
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
		for _, name := range names {
			d := mermaid.Parse(corpus[name])
			f := figureOf(t, d, nil)
			sz, _ := settle(f, 800)
			if sz.W < 0 || sz.H < 0 || sz.W > 800 {
				t.Errorf("%s: size %v at width 800", name, sz)
			}
			if f.TextSummary() != Summary(d) {
				t.Errorf("%s: summary %q", name, f.TextSummary())
			}
			if d.Graph == nil {
				continue
			}
			var rects []render.Rect
			var ids []string
			for _, n := range d.Graph.Nodes {
				r := modelRect(t, f, n.ID)
				if r.W <= 0 || r.H <= 0 || math.Abs(float64(r.X)) > 1e6 || math.Abs(float64(r.Y)) > 1e6 {
					t.Errorf("%s: node %s at %v", name, n.ID, r)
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
		}
	}
}

// TestStateView_States: a plain state is a rounded box carrying its label, and
// every model node and composite is a graph node.
func TestStateView_States(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  Idle --> Busy : go\n  Busy : Working\n")
	if s := shapeOfNode(t, f, "Idle"); s.shape != diagram.ShapeRound {
		t.Errorf("state shape %q, want rounded", s.shape)
	}
	if got := shapeOfNode(t, f, "Busy").label.lines; len(got) != 1 || got[0][0].Text != "Working" {
		t.Errorf("label lines %v", got)
	}
	if len(f.graph.Nodes()) != 2 || len(f.graph.Edges()) != 1 || f.graph.Edges()[0].Label != "go" {
		t.Errorf("%d nodes, %d edges", len(f.graph.Nodes()), len(f.graph.Edges()))
	}
}

// TestStateView_ManyDescriptions: a state with several descriptions shows the
// first as its title, then a rule across the box, then the rest below; the
// box is taller than the same state with one.
func TestStateView_ManyDescriptions(t *testing.T) {
	multi := stateFigure(t, "stateDiagram-v2\n  S : Title\n  S : first detail\n  S : second detail\n")
	plain := stateFigure(t, "stateDiagram-v2\n  S : Title\n")
	m, p := modelRect(t, multi, "S"), modelRect(t, plain, "S")
	if m.H <= p.H*2-2*theme.Active().Tokens.Space(nodePadYMult) {
		t.Errorf("a state with detail is %d high, one without %d", m.H, p.H)
	}
	s := shapeOfNode(t, multi, "S")
	if s.detail == nil || len(s.detail.lines) != 2 {
		t.Fatalf("detail %+v", s.detail)
	}
	tb, db := s.label.Bounds(), s.detail.Bounds()
	if tb.Bottom() >= db.Y {
		t.Errorf("the title %v is not above the detail %v", tb, db)
	}
	if shapeOfNode(t, plain, "S").detail != nil {
		t.Errorf("a one-description state has a detail")
	}
	// The rule: a row of stroke-coloured pixels between title and detail, the
	// width of the box.
	img := paint(s.Draw, m.W+8, m.H+8)
	tk := theme.Active().Tokens
	b := s.Bounds()
	y := (tb.Bottom() + db.Y) / 2
	hits := 0
	for x := b.X + 4; x < b.X+b.W-4; x++ {
		if pixel(img, x, y) == tk.Outline || pixel(img, x, y-1) == tk.Outline || pixel(img, x, y+1) == tk.Outline {
			hits++
		}
	}
	if hits < b.W-12 {
		t.Errorf("rule covers %d of %d columns at y=%d", hits, b.W-8, y)
	}
}

// TestStateView_StartAndEnd: each scope has its own start and end, drawn as
// the dot and the ringed dot.
func TestStateView_StartAndEnd(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  [*] --> A\n  state A {\n    [*] --> B\n    B --> [*]\n  }\n  A --> [*]\n")
	starts, ends := 0, 0
	for _, n := range f.graph.Nodes() {
		if s, ok := n.Widget.(*shapeNode); ok {
			switch s.shape {
			case diagram.ShapeStateStart:
				starts++
			case diagram.ShapeStateEnd:
				ends++
			}
		}
	}
	if starts != 2 || ends != 2 {
		t.Errorf("%d starts and %d ends, want 2 and 2", starts, ends)
	}
}

// TestStateView_Composite: a composite is a group with its label, holding its
// states, and a composite's own direction orders them.
func TestStateView_Composite(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state \"Big one\" as C {\n    direction LR\n    a --> b\n    b --> c\n  }\n  z --> a\n")
	g := f.graph.Node("C")
	if g == nil || len(f.graph.Nodes()) != 5 {
		t.Fatalf("group %v, %d graph nodes", g, len(f.graph.Nodes()))
	}
	if g.Frameless || g.Divided {
		t.Errorf("a composite is framed: %+v", g)
	}
	lbl, ok := g.Widget.(*richLabel)
	if !ok || !strings.HasPrefix(lbl.lines[0][0].Text, "Big one") {
		t.Errorf("composite title widget %T", g.Widget)
	}
	a, b, c, z := modelRect(t, f, "a"), modelRect(t, f, "b"), modelRect(t, f, "c"), modelRect(t, f, "z")
	if !(a.X < b.X && b.X < c.X) || a.Y != b.Y {
		t.Errorf("a left-to-right composite holds a %v b %v c %v", a, b, c)
	}
	if z.Bottom() > a.Y {
		t.Errorf("z %v is not above the composite's first state %v", z, a)
	}
}

// TestStateView_NestedComposites: a composite inside a composite nests as
// groups, each with the label it was given.
func TestStateView_NestedComposites(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state Outer {\n    state Inner {\n      x --> y\n    }\n    w --> Inner\n  }\n")
	in, out := f.graph.Node("Inner"), f.graph.Node("Outer")
	if in == nil || out == nil || in.ParentID != "Outer" || f.graph.Node("x").ParentID != "Inner" {
		t.Fatalf("nesting: Inner %+v, x %+v", in, f.graph.Node("x"))
	}
}

// TestStateView_Regions: the regions of a composite are frameless groups with
// no title of their own, divided from each other, inside the composite's one
// frame, and the states of each stay in their region.
func TestStateView_Regions(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state C {\n    a --> b\n    --\n    c --> d\n    --\n    e\n  }\n")
	var regions []*graphs.GraphNode
	for _, n := range f.graph.Nodes() {
		if n.Frameless && n.Divided {
			regions = append(regions, n)
		}
	}
	if len(regions) != 3 {
		t.Fatalf("%d regions, want 3", len(regions))
	}
	for _, r := range regions {
		if r.Widget != nil || r.ParentID != "C" || !r.ZBack {
			t.Errorf("region %+v", r)
		}
	}
	framed := 0
	for _, n := range f.graph.Nodes() {
		if !n.Frameless && n.Widget != nil {
			if _, isLabel := n.Widget.(*richLabel); isLabel {
				framed++
			}
		}
	}
	if framed != 1 {
		t.Errorf("%d framed groups, want only C", framed)
	}
	region := func(id string) string { return f.graph.Node(id).ParentID }
	if region("a") != region("b") || region("a") == region("c") || region("c") != region("d") || region("e") == region("a") {
		t.Errorf("states in regions: a %s b %s c %s d %s e %s", region("a"), region("b"), region("c"), region("d"), region("e"))
	}
	// Each region is apart from the next, so a divider has a gap to sit in.
	ra, rc := modelRect(t, f, "a"), modelRect(t, f, "c")
	if !ra.Intersect(rc).IsEmpty() || (ra.X == rc.X && ra.Y == rc.Y) {
		t.Errorf("regions overlap: %v %v", ra, rc)
	}
}

// TestStateView_RegionDividerDrawn: the divider between two regions is
// painted, dashed, between their states.
func TestStateView_RegionDividerDrawn(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state C {\n    a\n    --\n    b\n  }\n")
	sz := f.Measure(render.Constraints{MaxW: 800})
	img := paint(f.Draw, sz.W, sz.H)
	ra, rb := modelRect(t, f, "a"), modelRect(t, f, "b")
	// a and b are stacked: some row of the gap between them is dashed, a run
	// of outline-coloured pixels with breaks in it.
	tk := theme.Active().Tokens
	found := false
	for y := ra.Bottom() + 1; y < rb.Y && !found; y++ {
		on, off := 0, 0
		for x := ra.X - 16; x < ra.Right()+16; x++ {
			if pixel(img, x, y) == tk.Outline {
				on++
			} else {
				off++
			}
		}
		found = on > 8 && off > 8
	}
	if !found {
		t.Errorf("no dashed divider between %v and %v", ra, rb)
	}
}

// TestStateView_ForkJoinOrientation: a fork or join is a bar across the flow:
// wider than tall in a top-to-bottom diagram, taller than wide in a
// left-to-right one, in a composite as well as at the top.
func TestStateView_ForkJoinOrientation(t *testing.T) {
	src := "stateDiagram-v2\n  %s\n  state f <<fork>>\n  state j <<join>>\n  [*] --> f\n  f --> a\n  f --> b\n  a --> j\n  b --> j\n"
	for _, tc := range []struct {
		dir  string
		wide bool
	}{{"direction TB", true}, {"direction LR", false}, {"direction RL", false}, {"direction BT", true}} {
		f := stateFigure(t, strings.Replace(src, "%s", tc.dir, 1))
		for _, id := range []string{"f", "j"} {
			if s := shapeOfNode(t, f, id); s.shape != diagram.ShapeFork {
				t.Errorf("%s: %s shape %q", tc.dir, id, s.shape)
			}
			if r := modelRect(t, f, id); (r.W > r.H) != tc.wide {
				t.Errorf("%s: bar %s is %dx%d", tc.dir, id, r.W, r.H)
			}
		}
	}
	// A composite that flows the other way turns its own bars.
	f := stateFigure(t, "stateDiagram-v2\n  state C {\n    direction LR\n    state k <<fork>>\n    k --> m\n    k --> n\n  }\n  state top <<fork>>\n  top --> C\n")
	if r := modelRect(t, f, "k"); r.W >= r.H {
		t.Errorf("a bar in a left-to-right composite is %dx%d", r.W, r.H)
	}
	if r := modelRect(t, f, "top"); r.W <= r.H {
		t.Errorf("a bar at the top of a top-down diagram is %dx%d", r.W, r.H)
	}
}

// TestStateView_Choice: a choice is the small diamond, with no label drawn.
func TestStateView_Choice(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state c <<choice>>\n  a --> c\n  c --> b : yes\n  c --> d : no\n")
	s := shapeOfNode(t, f, "c")
	if s.shape != diagram.ShapeChoice {
		t.Fatalf("shape %q", s.shape)
	}
	if r := modelRect(t, f, "c"); r.W != r.H || r.W > 5*theme.Active().Tokens.Space(1)+2 {
		t.Errorf("choice is %dx%d", r.W, r.H)
	}
}

// notesOf returns the notes of d with the state each is on and its side.
func notesOf(d *diagram.Doc) (notes []*diagram.Node, of, pos map[string]string) {
	of, pos = map[string]string{}, map[string]string{}
	for _, n := range d.Graph.Nodes {
		if n.Shape == diagram.ShapeNote {
			notes = append(notes, n)
			of[n.ID], _ = n.Extras.Get("mermaid", "note-of")
			pos[n.ID], _ = n.Extras.Get("mermaid", "note-pos")
		}
	}
	return notes, of, pos
}

// TestStateView_NoteSides: a note sits beside its state on the side the
// document names, in the note shape, level with it, joined to it by a dotted
// edge, and clear of every other node.
func TestStateView_NoteSides(t *testing.T) {
	src := `stateDiagram-v2
  [*] --> A
  A --> B
  B --> C
  note right of A : on the right
  note left of B : on the left
  note left of C : two
  note right of C
    on both
    sides
  end note
`
	d := mermaid.Parse(src)
	f := figureOf(t, d, nil)
	settle(f, 800)
	notes, of, pos := notesOf(d)
	if len(notes) != 4 {
		t.Fatalf("%d notes", len(notes))
	}
	dashed := map[string]bool{}
	for _, e := range f.graph.Edges() {
		if e.Line == graphs.LineDashed && e.TargetMarker == graphs.MarkerNone {
			dashed[e.FromID+">"+e.ToID] = true
		}
	}
	var all []render.Rect
	var allIDs []string
	for _, n := range d.Graph.Nodes {
		all, allIDs = append(all, modelRect(t, f, n.ID)), append(allIDs, n.ID)
	}
	for _, n := range notes {
		if s := shapeOfNode(t, f, n.ID); s.shape != diagram.ShapeNote {
			t.Errorf("note %s is drawn as %q", n.ID, s.shape)
		}
		nr, sr := modelRect(t, f, n.ID), modelRect(t, f, of[n.ID])
		switch pos[n.ID] {
		case "right of":
			if nr.X < sr.Right() {
				t.Errorf("note %s %v is not right of %s %v", n.ID, nr, of[n.ID], sr)
			}
			if !dashed[of[n.ID]+">"+n.ID] {
				t.Errorf("no dotted edge from %s to its note", of[n.ID])
			}
		case "left of":
			if nr.Right() > sr.X {
				t.Errorf("note %s %v is not left of %s %v", n.ID, nr, of[n.ID], sr)
			}
			if !dashed[n.ID+">"+of[n.ID]] {
				t.Errorf("no dotted edge from the note to %s", of[n.ID])
			}
		default:
			t.Errorf("note %s side %q", n.ID, pos[n.ID])
		}
		if nr.Bottom() <= sr.Y || sr.Bottom() <= nr.Y {
			t.Errorf("note %s %v is not level with %s %v", n.ID, nr, of[n.ID], sr)
		}
		for i, r := range all {
			if allIDs[i] != n.ID && !nr.Intersect(r).IsEmpty() {
				t.Errorf("note %s %v overlaps %s %v", n.ID, nr, allIDs[i], r)
			}
		}
	}
}

// TestStateView_NotesDoNotMoveTheState: a state with a note on one side stays
// in line with the states around it, as it would with none.
func TestStateView_NotesDoNotMoveTheState(t *testing.T) {
	with := stateFigure(t, "stateDiagram-v2\n  A --> B\n  B --> C\n  note right of B : a long note about this state\n")
	centre := func(f *graphFigure, id string) int { r := modelRect(t, f, id); return r.X + r.W/2 }
	if a, b, c := centre(with, "A"), centre(with, "B"), centre(with, "C"); a != b || b != c {
		t.Errorf("states are not in line: %d %d %d", a, b, c)
	}
}

// TestStateView_NoteOnComposite: a note on a composite sits beside it.
func TestStateView_NoteOnComposite(t *testing.T) {
	d := mermaid.Parse("stateDiagram-v2\n  state C {\n    a --> b\n  }\n  note left of C : about C\n")
	f := figureOf(t, d, nil)
	settle(f, 800)
	notes, _, _ := notesOf(d)
	if len(notes) != 1 {
		t.Fatalf("%d notes", len(notes))
	}
	if n, a := modelRect(t, f, notes[0].ID), modelRect(t, f, "a"); n.Right() > a.X {
		t.Errorf("the note %v is not left of the composite's state %v", n, a)
	}
}

// TestStateView_Transitions: labels, self-transitions and transitions to and
// from a composite all reach the graph.
func TestStateView_Transitions(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  state C {\n    x --> y\n  }\n  a --> C : into\n  C --> b : out of\n  a --> a : again\n  b --> a\n")
	var into, out, loop, plain *graphs.GraphEdge
	for _, e := range f.graph.Edges() {
		switch {
		case e.ToID == "C":
			into = e
		case e.FromID == "C":
			out = e
		case e.FromID == "a" && e.ToID == "a":
			loop = e
		case e.FromID == "b":
			plain = e
		}
	}
	if into == nil || into.Label != "into" || out == nil || out.Label != "out of" || loop == nil || loop.Label != "again" || plain == nil || plain.Label != "" {
		t.Fatalf("edges: %+v %+v %+v %+v", into, out, loop, plain)
	}
	for _, e := range []*graphs.GraphEdge{into, out, loop, plain} {
		if e.TargetMarker != graphs.MarkerArrow || e.Line != graphs.LineSolid {
			t.Errorf("%s: marker %v line %v", e.EdgeID, e.TargetMarker, e.Line)
		}
	}
	// The loop is drawn: ink beside the state on the side it leaves.
	sz := f.Measure(render.Constraints{MaxW: 800})
	img := paint(f.Draw, sz.W, sz.H)
	a := modelRect(t, f, "a")
	if !inkRect(img, render.Rect{X: a.Right(), Y: a.Y, W: 24, H: a.H}) {
		t.Errorf("no loop beside %v", a)
	}
}

// inkRect reports whether any pixel in r differs from the picture's corner.
func inkRect(img interface{ RGBAAt(x, y int) color.RGBA }, r render.Rect) bool {
	bg := img.RGBAAt(0, 0)
	for y := r.Y; y < r.Bottom(); y++ {
		for x := r.X; x < r.Right(); x++ {
			if img.RGBAAt(x, y) != bg {
				return true
			}
		}
	}
	return false
}

// TestStateView_Styles: classDef, class, :::, and style colour a state as the
// flowchart view colours a node, and a composite's chrome as a subgraph's;
// everything else keeps the theme.
func TestStateView_Styles(t *testing.T) {
	src := `stateDiagram-v2
  classDef hot fill:#ff0000,stroke:#00ff00,color:#0000ff
  [*] --> a
  a:::hot --> b
  b --> c
  state G {
    d --> e
  }
  style b fill:#112233
  style G fill:#eeeeee,stroke:#333333,stroke-dasharray:4 2
  class c hot
`
	d := mermaid.Parse(src)
	if len(d.Raw) != 0 {
		t.Fatalf("raw statements %v", d.Raw)
	}
	tk := theme.Active().Tokens
	f := figureOf(t, d, nil)
	look := func(id string) look { return resolveLook(shapeOfNode(t, f, id).style, tk) }
	if lk := look("a"); lk.fill.R != 0xff || lk.stroke.G != 0xff || lk.text.B != 0xff {
		t.Errorf(":::hot: %+v", lk)
	}
	if lk := look("c"); lk.fill.R != 0xff {
		t.Errorf("class: %+v", lk)
	}
	if lk := look("b"); lk.fill.B != 0x33 || lk.stroke != tk.Outline {
		t.Errorf("style over theme: %+v", lk)
	}
	if lk := look("d"); lk.fill != tk.SurfaceHigh || lk.stroke != tk.Outline || lk.text != tk.OnSurface {
		t.Errorf("an unstyled state left the theme: %+v", lk)
	}
	g := f.graph.Node("G")
	if g.ChromeFill.IsZero() || g.ChromeStroke.IsZero() || !g.ChromeDash {
		t.Errorf("composite chrome %+v", g)
	}
	// The start dot draws in the theme.
	if lk := resolveLook(shapeOfNode(t, f, "root_start").style, tk); lk.solid != tk.OnSurface {
		t.Errorf("start dot tone %v", lk.solid)
	}
}

// TestStateView_RawStatementsNotDrawn: statements the reader kept raw draw
// nothing and break nothing; the figure is the same as without them, and the
// note under the drawing counts them.
func TestStateView_RawStatementsNotDrawn(t *testing.T) {
	clean := "stateDiagram-v2\n  [*] --> A\n  A --> B\n"
	raw := clean + "  click A href \"x\"\n  hide empty description\n  scale 350 width\n  A --> \n"
	dc, dr := mermaid.Parse(clean), mermaid.Parse(raw)
	if len(dr.Raw) == 0 {
		t.Fatal("the reader found nothing raw")
	}
	fc, fr := figureOf(t, dc, nil), figureOf(t, dr, nil)
	if len(fc.graph.Nodes()) != len(fr.graph.Nodes()) || len(fc.graph.Edges()) != len(fr.graph.Edges()) {
		t.Errorf("raw statements changed the graph: %d/%d nodes, %d/%d edges", len(fc.graph.Nodes()), len(fr.graph.Nodes()), len(fc.graph.Edges()), len(fr.graph.Edges()))
	}
	pc, pr := fc.graph.NodePositions(), fr.graph.NodePositions()
	for id, p := range pc {
		if pr[id] != p {
			t.Errorf("%s moved from %v to %v", id, p, pr[id])
		}
	}
	if w := Build(dr, nil); len(w.Children()) != 2 {
		t.Errorf("a diagram with raw lines has %d parts, want the figure and the note", len(w.Children()))
	}
}

// TestStateView_Empty: a state diagram with nothing in it builds, measures and
// draws.
func TestStateView_Empty(t *testing.T) {
	for _, src := range []string{"stateDiagram-v2\n", "stateDiagram\n", "stateDiagram-v2\n  state A {\n  }\n"} {
		f := figureOf(t, mermaid.Parse(src), nil)
		settle(f, 400)
	}
}

// TestStateView_Deterministic: the same document arranges the same way.
func TestStateView_Deterministic(t *testing.T) {
	states, _ := stateCorpus(t)
	for name, src := range states {
		d := mermaid.Parse(src)
		a, b := figureOf(t, d, nil).graph.NodePositions(), figureOf(t, d, nil).graph.NodePositions()
		for id, p := range a {
			if b[id] != p {
				t.Errorf("%s: %s at %v then %v", name, id, p, b[id])
			}
		}
	}
}

// TestStateView_Summary: the figure's text names the diagram kind and counts.
func TestStateView_Summary(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  accTitle: Door\n  [*] --> Open\n  Open --> Closed\n")
	for _, want := range []string{"Door", "State diagram, 3 nodes, 2 edges"} {
		if !strings.Contains(f.TextSummary(), want) {
			t.Errorf("summary %q lacks %q", f.TextSummary(), want)
		}
	}
	if !Draws(diagram.KindState) {
		t.Errorf("a state diagram is not drawn")
	}
}

// TestStateView_BackAndForthLabelsAreClear: states that go back and forth keep
// the two labels apart, each on its own line. States wide enough for both labels side
// by side stand no further apart than with one transition; narrow ones have the labels
// one after the other.
func TestStateView_BackAndForthLabelsAreClear(t *testing.T) {
	f := stateFigure(t, "stateDiagram-v2\n  A --> B : go\n  B --> A : back\n")
	if a := f.graph.AuditRoutes(); a.Labels != 2 || a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes != 0 {
		t.Errorf("audit %+v", a)
	}
	gap := func(src string) int {
		f := stateFigure(t, "stateDiagram-v2\n"+src)
		return modelRect(t, f, "B").Y - modelRect(t, f, "A").Bottom()
	}
	one, two := gap("  A --> B : go\n"), gap("  A --> B : go\n  B --> A : back\n")
	if lineH, _ := theme.UITextMetrics(theme.UITextStyleBody); two-one > 2*lineH {
		t.Errorf("the gap with two labels is %d, with one %d: more than another label takes", two, one)
	}
	wide := "  state \"Waiting for an answer\" as A\n  state \"Looking at the answer\" as B\n"
	if one, two := gap(wide+"  A --> B : go\n"), gap(wide+"  A --> B : go\n  B --> A : back\n"); one != two {
		t.Errorf("between wide states the gap with two labels is %d, with one %d: the pair should share it", two, one)
	}
}

// TestStateView_GoAndReturnLabelsApart: two transitions between a composite and
// the state below it do not cross, and each label is clear of both lines, of the
// other label and of the arrowheads.
func TestStateView_GoAndReturnLabelsApart(t *testing.T) {
	a := auditOf(t, `stateDiagram-v2
    [*] --> Active
    state Active {
        [*] --> Idle
        Idle --> Working : start
        Working --> Idle : done
    }
    Active --> Paused : pause
    Paused --> Active : resume
    Active --> [*] : quit
`)
	if a.Labels != 5 || a.LabelsOnEdges+a.LabelsOnLabels+a.LabelsOnNodes+a.LabelsOnOwnEnds+a.RoutesOverlapping > 0 {
		t.Errorf("labels not clear: %+v", a)
	}
}
