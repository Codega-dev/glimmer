package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the state diagram reader against Mermaid 12.4.1, on
// the same plan as TestConformance_Flowchart: the fixtures under
// testdata/conformance/state hold what Mermaid's own database gave the
// renderer (db.getData(): nodes and edges, the class table, the direction),
// written by testdata/conformance/gen/gen.mjs; the test projects our reading of
// the file to the same shape and compares.

type stFixture struct {
	OK        bool       `json:"ok"`
	Error     string     `json:"error"`
	Direction string     `json:"direction"`
	AccTitle  string     `json:"accTitle"`
	AccDescr  string     `json:"accDescr"`
	Nodes     []stFxNode `json:"nodes"`
	Edges     []stFxEdge `json:"edges"`
	Classes   []fxClass  `json:"classes"`
}

type stFxNode struct {
	ID          string   `json:"id"`
	Label       string   `json:"label"`
	Description []string `json:"description"`
	Shape       *string  `json:"shape"`
	IsGroup     bool     `json:"isGroup"`
	ParentID    *string  `json:"parentId"`
	Dir         *string  `json:"dir"`
	Classes     []string `json:"classes"`
	Styles      []string `json:"styles"`
	Position    *string  `json:"position"`
}

type stFxEdge struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Label string `json:"label"`
	Note  bool   `json:"note"`
}

// stateConformanceKnown lists the files whose reading differs from Mermaid's
// on purpose, with the reason; the test fails on one that no longer differs.
var stateConformanceKnown = map[string]string{}

// stShapes is what Mermaid's shape names mean in the model: the shape of a
// node, and for a state with more than one description the title form.
var stShapes = map[string]diagram.Shape{
	"stateStart": diagram.ShapeStateStart, "stateEnd": diagram.ShapeStateEnd,
	"fork": diagram.ShapeFork, "join": diagram.ShapeFork, "choice": diagram.ShapeChoice,
	"note": diagram.ShapeNote, "rect": "", "rectWithTitle": "",
}

func compareState(fx *stFixture, d *diagram.Doc) []string {
	var diffs []string
	add := func(format string, a ...any) { diffs = append(diffs, fmt.Sprintf(format, a...)) }
	eq := func(what string, want, got any) {
		if !reflect.DeepEqual(want, got) {
			add("%s: Mermaid %#v, ours %#v", what, want, got)
		}
	}
	g := d.Graph
	if g == nil {
		return []string{"no graph"}
	}
	dirOf := func(x diagram.Direction) string {
		if x == diagram.DirUnset || x == diagram.DirTB {
			return "TB"
		}
		return dirWord(x)
	}
	eq("direction", fx.Direction, dirOf(d.Direction))
	eq("accTitle", fx.AccTitle, d.AccTitle)
	eq("accDescr", fx.AccDescr, d.AccDescr)

	nodes := map[string]*diagram.Node{}
	for _, n := range g.Nodes {
		nodes[n.ID] = n
	}
	groups := map[string]*diagram.Group{}
	for _, gr := range g.Groups {
		groups[gr.ID] = gr
	}
	seen := map[string]bool{}
	// DOMPurify rewrites every `<br/>` form to `<br>`.
	br := regexp.MustCompile(`(?i)<br[\s/]*>`)
	norm := func(s string) string { return br.ReplaceAllString(sameText(mermaidText(s)), "<br>") }
	dedupe := func(in []string) []string {
		out := []string{}
		for _, c := range in {
			if !strings.Contains(strings.Join(out, "\x00")+"\x00", c+"\x00") || c == "" {
				out = append(out, c)
			}
		}
		return out
	}
	for _, x := range fx.Nodes {
		shape := str(x.Shape)
		if shape == "divider" && !x.IsGroup {
			// A `--` with no region after it draws as a state of its own; the
			// reader keeps the statement raw.
			continue
		}
		seen[x.ID] = true
		w := "node " + x.ID
		if x.IsGroup {
			gr := groups[x.ID]
			if gr == nil {
				add("%s: no group", w)
				continue
			}
			eq(w+" parent", str(x.ParentID), gr.Parent)
			eq(w+" dir", str(x.Dir), dirOf(gr.Direction))
			eq(w+" classes", dedupe(x.Classes), dedupe(append([]string{}, gr.Classes...)))
			eq(w+" styles", declStrings(x.Styles), styleStrings(gr.Style))
			if shape == "divider" {
				eq(w+" role", diagram.GroupStateRegion, gr.Role)
			} else {
				eq(w+" role", diagram.GroupStateComposite, gr.Role)
				eq(w+" label", norm(x.Label), norm(gr.Label.Raw))
			}
			continue
		}
		n := nodes[x.ID]
		if n == nil {
			add("%s: missing", w)
			continue
		}
		want, known := stShapes[shape]
		if !known {
			add("%s: unmodelled Mermaid shape %q", w, shape)
		}
		eq(w+" shape", want, n.Shape)
		label := x.Label
		if n.Shape == diagram.ShapeStateStart || n.Shape == diagram.ShapeStateEnd {
			label = ""
		}
		eq(w+" label", norm(label), norm(n.Label.Raw))
		var rest []string
		if r, ok := n.Extras.Get("mermaid", "descr"); ok {
			rest = strings.Split(r, "\n")
		}
		eq(w+" descriptions", normAll(x.Description, norm), normAll(rest, norm))
		if shape == "join" {
			k, _ := n.Extras.Get("mermaid", "fork-kind")
			eq(w+" fork kind", "join", k)
		}
		if n.Shape == diagram.ShapeNote {
			pos, _ := n.Extras.Get("mermaid", "note-pos")
			eq(w+" note side", str(x.Position), pos)
			continue
		}
		eq(w+" parent", str(x.ParentID), n.Group)
		eq(w+" classes", dedupe(x.Classes), dedupe(append([]string{}, n.Classes...)))
		eq(w+" styles", declStrings(x.Styles), styleStrings(n.Style))
	}
	for _, n := range g.Nodes {
		if !seen[n.ID] {
			add("node %q: not in Mermaid's data", n.ID)
		}
	}
	for _, gr := range g.Groups {
		if !seen[gr.ID] {
			add("group %q: not in Mermaid's data", gr.ID)
		}
	}

	if len(fx.Edges) != len(g.Edges) {
		add("edges: Mermaid has %d, ours %d", len(fx.Edges), len(g.Edges))
	}
	for i, e := range fx.Edges {
		if i >= len(g.Edges) {
			break
		}
		o := g.Edges[i]
		w := fmt.Sprintf("edge %d (%s->%s)", i, e.Start, e.End)
		eq(w+" ends", [2]string{e.Start, e.End}, [2]string{o.From, o.To})
		eq(w+" label", norm(e.Label), norm(o.Label.Raw))
		_, isNote := o.Extras.Get("mermaid", "note")
		eq(w+" note", e.Note, isNote)
	}

	var wantClasses, gotClasses []string
	for _, c := range fx.Classes {
		wantClasses = append(wantClasses, c.ID+" "+strings.Join(declStrings(c.Styles), ";"))
	}
	for _, name := range d.ClassOrder {
		gotClasses = append(gotClasses, name+" "+strings.Join(styleStrings(d.Classes[name].Style), ";"))
	}
	eq("classes", wantClasses, gotClasses)
	return diffs
}

func normAll(in []string, f func(string) string) []string {
	out := []string{}
	for _, s := range in {
		out = append(out, f(s))
	}
	return out
}

func TestConformance_State(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "state")
	n, rejected := 0, 0
	for _, dir := range []string{"wiki", "mermaid-12.4.1/state"} {
		files, _ := filepath.Glob(filepath.Join(root, dir, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no fixtures in %s", dir)
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx stFixture
			b, err := os.ReadFile(f)
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			src := readFile(t, filepath.Join("testdata", "corpus", dir, strings.TrimSuffix(filepath.Base(f), ".json")+".mmd"))
			d := mustParse(t, src)
			n++
			if !fx.OK {
				// Mermaid rejects the input; the reader keeps the statement
				// it cannot read raw.
				rejected++
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindState {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			diffs := compareState(&fx, d)
			if why, known := stateConformanceKnown[name]; known {
				if len(diffs) == 0 {
					t.Errorf("%s: listed as differing (%s) but now matches", name, why)
				}
				continue
			}
			for _, x := range diffs {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	if n != 120 {
		t.Errorf("%d fixtures, want 120", n)
	}
	if rejected != 3 {
		t.Errorf("%d rejected fixtures, want 3", rejected)
	}
}

// The wiki fixture comes from the anonymised wiki corpus and holds no name it
// does not.
func TestConformance_StateWikiFixturesAnonymised(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "state", "wiki", "*.json"))
	if len(files) != 1 {
		t.Errorf("%d wiki fixtures, want the 1 state diagram", len(files))
	}
	for _, f := range files {
		src := readFile(t, f)
		if at, bad := deniedIn(src); bad {
			t.Errorf("%s holds a denied name at byte %d", f, at)
		}
	}
}
