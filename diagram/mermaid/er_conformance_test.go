package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the entity relationship reader against Mermaid 12.4.1,
// on the same plan as TestConformance_Flowchart: the fixtures under
// testdata/conformance/er hold what Mermaid's own database holds after parsing
// (entities, relationships, subgraphs, the class table, and the parent of each
// name as getData() decides it), written by testdata/conformance/gen/gen.mjs;
// the test projects our reading of the file to the same shape and compares.

type erFixture struct {
	OK            bool         `json:"ok"`
	Error         string       `json:"error"`
	Direction     string       `json:"direction"`
	AccTitle      string       `json:"accTitle"`
	AccDescr      string       `json:"accDescr"`
	Entities      []erFxEntity `json:"entities"`
	Relationships []erFxRel    `json:"relationships"`
	Subgraphs     []erFxSub    `json:"subgraphs"`
	Nodes         []erFxNode   `json:"nodes"`
	Classes       []fxClass    `json:"classes"`
}

type erFxEntity struct {
	Name       string `json:"name"`
	Alias      string `json:"alias"`
	Attributes []struct {
		Type    string   `json:"type"`
		Name    string   `json:"name"`
		Keys    []string `json:"keys"`
		Comment string   `json:"comment"`
	} `json:"attributes"`
	Classes []string `json:"classes"`
	Styles  []string `json:"styles"`
}

type erFxRel struct {
	A       string `json:"a"`
	Role    string `json:"role"`
	B       string `json:"b"`
	CardA   string `json:"cardA"`
	CardB   string `json:"cardB"`
	RelType string `json:"relType"`
}

type erFxSub struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Nodes   []string `json:"nodes"`
	Dir     *string  `json:"dir"`
	Classes []string `json:"classes"`
	Styles  []string `json:"styles"`
}

type erFxNode struct {
	Name     string  `json:"name"`
	IsGroup  bool    `json:"isGroup"`
	ParentID *string `json:"parentId"`
}

// erConformanceKnown lists the files whose reading differs from Mermaid's on
// purpose, with the reason; the test fails on one that no longer differs.
var erConformanceKnown = map[string]string{}

// erCards is what Mermaid's cardinality names mean in the model, written out
// here and not read from the reader's own table.
var erCards = map[string]diagram.Marker{
	"ZERO_OR_ONE": diagram.MarkerZeroOrOne, "ZERO_OR_MORE": diagram.MarkerZeroOrMore,
	"ONE_OR_MORE": diagram.MarkerOneOrMore, "ONLY_ONE": diagram.MarkerOne, "MD_PARENT": diagram.MarkerMDParent,
}

// erDecls is declStrings without the entries that have no property name
// (`:#f9f`): the model keeps none, as diagram.ParseStyle drops them.
func erDecls(raw []string) []string {
	var out []string
	for _, d := range declStrings(raw) {
		if !strings.HasPrefix(d, ":") {
			out = append(out, d)
		}
	}
	return out
}

func compareER(fx *erFixture, d *diagram.Doc) []string {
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
	norm := func(s string) string { return sameText(mermaidText(s)) }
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
	dedupe := func(in []string) []string {
		out := []string{}
		seen := map[string]bool{}
		for _, c := range in {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
		return out
	}

	fxSubs := map[string]*erFxSub{}
	for i := range fx.Subgraphs {
		fxSubs[fx.Subgraphs[i].ID] = &fx.Subgraphs[i]
	}
	seen := map[string]bool{}
	for _, e := range fx.Entities {
		if fxSubs[e.Name] != nil {
			// An entity named like a subgraph is that subgraph.
			if nodes[e.Name] != nil {
				add("entity %q: also a node", e.Name)
			}
			continue
		}
		seen[e.Name] = true
		w := "entity " + e.Name
		n := nodes[e.Name]
		if n == nil {
			add("%s: missing", w)
			continue
		}
		label := e.Name
		if e.Alias != "" {
			label = e.Alias
		}
		eq(w+" label", norm(label), norm(n.Label.Raw))
		var got []string
		var want []string
		if n.Entity != nil {
			for _, a := range n.Entity.Attributes {
				got = append(got, norm(strings.Join([]string{a.Type, a.Name, strings.Join(a.Keys, ","), a.Comment}, "\x1f")))
			}
		}
		for _, a := range e.Attributes {
			want = append(want, norm(strings.Join([]string{a.Type, a.Name, strings.Join(a.Keys, ","), a.Comment}, "\x1f")))
		}
		eq(w+" attributes", want, got)
		eq(w+" classes", dedupe(e.Classes), dedupe(append([]string{}, n.Classes...)))
		eq(w+" styles", erDecls(e.Styles), styleStrings(n.Style))
	}
	for _, n := range g.Nodes {
		if !seen[n.ID] {
			add("node %q: not in Mermaid's data", n.ID)
		}
	}

	if len(fx.Relationships) != len(g.Edges) {
		add("relationships: Mermaid has %d, ours %d", len(fx.Relationships), len(g.Edges))
	}
	for i, r := range fx.Relationships {
		if i >= len(g.Edges) {
			break
		}
		o := g.Edges[i]
		w := fmt.Sprintf("relationship %d (%s-%s)", i, r.A, r.B)
		eq(w+" ends", [2]string{r.A, r.B}, [2]string{o.From, o.To})
		eq(w+" role", norm(r.Role), norm(o.Label.Raw))
		eq(w+" from marker", erCards[r.CardB], o.FromMarker)
		eq(w+" to marker", erCards[r.CardA], o.ToMarker)
		wantLine := diagram.LineDotted
		if r.RelType == "IDENTIFYING" {
			wantLine = diagram.LineSolid
		}
		eq(w+" line", wantLine, o.Line)
		if o.Key != fmt.Sprintf("e%d", i) {
			add("%s: key %q", w, o.Key)
		}
	}

	groupSeen := map[string]bool{}
	count := map[string]int{}
	for _, s := range fx.Subgraphs {
		count[s.ID]++
	}
	for _, s := range fx.Subgraphs {
		if groupSeen[s.ID] {
			continue
		}
		groupSeen[s.ID] = true
		w := "subgraph " + s.ID
		gr := groups[s.ID]
		if gr == nil {
			add("%s: no group", w)
			continue
		}
		if count[s.ID] > 1 {
			// Two subgraphs of one id are two nodes in Mermaid's data; the model has
			// one group, with the first one's title and direction.
			continue
		}
		eq(w+" title", norm(s.Title), norm(gr.Label.Raw))
		wantDir := "TB"
		if s.Dir != nil {
			wantDir = *s.Dir
		}
		if s.Dir == nil {
			eq(w+" dir", diagram.DirUnset, gr.Direction)
		} else {
			eq(w+" dir", wantDir, dirOf(gr.Direction))
		}
		if gr.Role != diagram.GroupPlain {
			add("%s: role %v", w, gr.Role)
		}
	}
	for _, gr := range g.Groups {
		if !groupSeen[gr.ID] {
			add("group %q: not in Mermaid's data", gr.ID)
		}
	}
	// The last subgraph of an id holds its classes and styles: it is the one
	// the lookup finds.
	last := map[string]*erFxSub{}
	for i := range fx.Subgraphs {
		last[fx.Subgraphs[i].ID] = &fx.Subgraphs[i]
	}
	for id, s := range last {
		if gr := groups[id]; gr != nil {
			eq("subgraph "+id+" classes", dedupe(s.Classes), dedupe(append([]string{}, gr.Classes...)))
			eq("subgraph "+id+" styles", erDecls(s.Styles), styleStrings(gr.Style))
		}
	}

	// getData: the parent of every entity and subgraph.
	for _, x := range fx.Nodes {
		want := str(x.ParentID)
		if x.IsGroup {
			if gr := groups[x.Name]; gr != nil {
				eq("group "+x.Name+" parent", want, gr.Parent)
			}
			continue
		}
		if n := nodes[x.Name]; n != nil {
			eq("node "+x.Name+" parent", want, n.Group)
		}
	}

	var wantClasses, gotClasses []string
	for _, c := range fx.Classes {
		wantClasses = append(wantClasses, c.ID+" "+strings.Join(erDecls(c.Styles), ";"))
	}
	for _, name := range d.ClassOrder {
		gotClasses = append(gotClasses, name+" "+strings.Join(styleStrings(d.Classes[name].Style), ";"))
	}
	eq("classes", wantClasses, gotClasses)
	return diffs
}

func TestConformance_ER(t *testing.T) {
	root := filepath.Join("testdata", "conformance", "er")
	dir := "mermaid-12.4.1/er"
	files, _ := filepath.Glob(filepath.Join(root, dir, "*.json"))
	if len(files) == 0 {
		t.Fatalf("no fixtures in %s", dir)
	}
	n, rejected := 0, 0
	for _, f := range files {
		name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
		var fx erFixture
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
			// Mermaid rejects the input; the reader keeps the statement it
			// cannot read raw.
			rejected++
			if len(d.Raw) == 0 {
				t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
			}
			continue
		}
		if d.Kind != diagram.KindER {
			t.Errorf("%s: kind %s", name, d.Kind)
			continue
		}
		diffs := compareER(&fx, d)
		if why, known := erConformanceKnown[name]; known {
			if len(diffs) == 0 {
				t.Errorf("%s: listed as differing (%s) but now matches", name, why)
			}
			continue
		}
		for _, x := range diffs {
			t.Errorf("%s: %s", name, x)
		}
	}
	if n != 162 {
		t.Errorf("%d fixtures, want 162", n)
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
