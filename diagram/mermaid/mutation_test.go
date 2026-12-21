package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

var mutLabels = []string{"Plain words", "Two  spaces", "Check (it) now", "a <br> b", "Quote # and ; semicolon", "unicode café", "x", "1", "end of line", "pipe | inside", "[brackets]", "{braces}", "colon: here", "a-b", "--", "100%"}

var mutShapes = []diagram.Shape{
	diagram.ShapeRect, diagram.ShapeRound, diagram.ShapeStadium, diagram.ShapeSubroutine, diagram.ShapeCylinder,
	diagram.ShapeCircle, diagram.ShapeDoubleCircle, diagram.ShapeDiamond, diagram.ShapeHexagon, diagram.ShapeLeanRight,
	diagram.ShapeLeanLeft, diagram.ShapeTrapezoid, diagram.ShapeTrapezoidAlt, diagram.ShapeAsymmetric,
}

var mutStyles = []string{"fill:#f96", "fill:#f96,stroke:#333", "stroke-width:4px", "color:#fff,fill:#000"}

// mutate applies one random model edit that the format can say.
func mutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	g := d.Graph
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
	// ids lists everything an edge may join.
	ids := func() []string {
		var out []string
		for _, n := range g.Nodes {
			out = append(out, n.ID)
		}
		return out
	}
	switch k := r.Intn(18); k {
	case 0:
		// An ellipse takes bare text only: a label that needs quotes has no
		// spelling in that shape.
		if n := pickNode(); n != nil && n.Shape != diagram.ShapeEllipse {
			n.Label = diagram.Text{Raw: mutLabels[r.Intn(len(mutLabels))]}
			return "label " + n.ID
		}
	case 1:
		if n := pickNode(); n != nil && n.Extras["mermaid"]["shape"] == "" {
			n.Shape = mutShapes[r.Intn(len(mutShapes))]
			return "shape " + n.ID
		}
	case 2, 3:
		*next++
		id := fmt.Sprintf("Mx%d", *next)
		addNode(d, id, mutLabels[r.Intn(len(mutLabels))], pickGroup())
		return "add node " + id
	case 4:
		if n := pickNode(); n != nil {
			removeNode(d, n.ID)
			return "remove node " + n.ID
		}
	case 5, 6:
		if all := ids(); len(all) > 0 {
			e := addEdge(d, all[r.Intn(len(all))], all[r.Intn(len(all))])
			if r.Intn(2) == 0 {
				e.Label = diagram.Text{Raw: mutLabels[r.Intn(len(mutLabels))]}
			}
			e.Line = diagram.LineKind(r.Intn(3))
			if r.Intn(3) == 0 {
				e.MinLen = 1 + r.Intn(3)
			}
			if r.Intn(4) == 0 {
				e.Style = setStyle(mutStyles[r.Intn(len(mutStyles))])
			}
			return "add edge"
		}
	case 7:
		if e := pickEdge(); e != nil {
			removeEdge(d, e.From, e.To)
			return "remove edge"
		}
	case 8:
		if e := pickEdge(); e != nil {
			e.Label = diagram.Text{Raw: mutLabels[r.Intn(len(mutLabels))]}
			return "edge label"
		}
	case 9:
		if e := pickEdge(); e != nil {
			e.Line = diagram.LineKind(r.Intn(3))
			e.ToMarker = []diagram.Marker{diagram.MarkerNone, diagram.MarkerArrow, diagram.MarkerCross, diagram.MarkerCircle}[r.Intn(4)]
			e.FromMarker = diagram.MarkerNone
			if e.ToMarker != diagram.MarkerNone && r.Intn(3) == 0 {
				e.FromMarker = e.ToMarker
			}
			return "edge look"
		}
	case 10:
		if n := pickNode(); n != nil {
			name := "mx"
			for k := range d.Classes {
				if r.Intn(2) == 0 {
					name = k
				}
			}
			if d.Classes[name] == nil {
				if d.Classes == nil {
					d.Classes = map[string]*diagram.ClassDef{}
				}
				d.Classes[name] = &diagram.ClassDef{Name: name, Style: setStyle("fill:#cfc")}
				d.ClassOrder = append(d.ClassOrder, name)
			}
			if len(n.Classes) > 0 && r.Intn(2) == 0 {
				n.Classes = n.Classes[1:]
			} else {
				n.Classes = append(n.Classes, name)
			}
			return "classes " + n.ID
		}
	case 11:
		if n := pickNode(); n != nil {
			if r.Intn(3) == 0 {
				n.Style = diagram.Style{}
			} else {
				n.Style = setStyle(mutStyles[r.Intn(len(mutStyles))])
			}
			return "style " + n.ID
		}
	case 12:
		if n := pickNode(); n != nil {
			if r.Intn(2) == 0 {
				n.Pos = nil
			} else {
				n.Pos = &diagram.Point{X: r.Intn(500) - 100, Y: r.Intn(500)}
			}
			return "pos " + n.ID
		}
	case 13:
		d.Direction = []diagram.Direction{diagram.DirTB, diagram.DirBT, diagram.DirLR, diagram.DirRL}[r.Intn(4)]
		return "direction"
	case 14:
		if n := pickNode(); n != nil {
			if r.Intn(3) == 0 {
				n.Link, n.Tooltip = nil, ""
			} else {
				n.Link = &diagram.NodeLink{Href: fmt.Sprintf("https://example.com/%d", r.Intn(100))}
				n.Tooltip = ""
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
			gr.Label = diagram.Text{Raw: mutLabels[r.Intn(len(mutLabels))]}
			return "group label " + gr.ID
		}
	case 17:
		*next++
		id := fmt.Sprintf("Mg%d", *next)
		parent := pickGroup()
		g.Groups = append(g.Groups, &diagram.Group{ID: id, Parent: parent, Label: diagram.Text{Raw: id}})
		for i := r.Intn(3); i > 0; i-- {
			*next++
			addNode(d, fmt.Sprintf("Mx%d", *next), "m", id)
		}
		return "add group " + id
	}
	return "nothing"
}

// representable reports whether the model holds only what the writer can say:
// the mutation test skips the checks for a document that came with something
// no edit of ours could have made readable (a tooltip with no link, a group
// whose parent changed).
func mutantOK(d *diagram.Doc) bool {
	for _, n := range d.Graph.Nodes {
		if n.Tooltip != "" && n.Link == nil {
			return false
		}
	}
	return true
}

// Random model edits to every flowchart in both corpora never leave a text
// whose source map has a gap, and the text always reads back as the edited
// model, either by splicing or, as a last resort, by writing the document
// canonically. The count of last resorts is held to a small share.
func TestMutation_NeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, dir := range []string{"wiki", "mermaid-12.4.1/flowchart"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			base := Parse(src)
			if base.Kind != diagram.KindFlowchart || len(base.Raw) > 0 || !mutantOK(base) {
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
					log = append(log, mutate(r, d, &next))
				}
				if err := d.Validate(); err != nil {
					continue // the edit made an invalid model (a node left a group's parent behind)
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
					t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
				}
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*20 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}
