package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the architecture reader against Mermaid 12.4.1, in the
// way of TestConformance_Block: the fixtures under testdata/conformance/architecture
// hold what Mermaid's own database holds after parsing (groups, services,
// junctions, edges, the alignment hints and the options its configuration gives
// the renderer) and the three structures it works out for the renderer from the
// edges (an adjacency list, the spatial maps and the alignment of groups), written
// by testdata/conformance/gen/gen.mjs. A text Mermaid rejects holds its error, and
// the reader must have made a statement of it raw.

type archFixture struct {
	OK       bool   `json:"ok"`
	Error    string `json:"error"`
	Title    string `json:"title"`
	AccTitle string `json:"accTitle"`
	AccDescr string `json:"accDescr"`
	Groups   []struct {
		ID    string  `json:"id"`
		Icon  *string `json:"icon"`
		Title *string `json:"title"`
		In    *string `json:"in"`
	} `json:"groups"`
	Services []struct {
		ID       string  `json:"id"`
		Icon     *string `json:"icon"`
		IconText *string `json:"iconText"`
		Title    *string `json:"title"`
		In       *string `json:"in"`
	} `json:"services"`
	Junctions []struct {
		ID string  `json:"id"`
		In *string `json:"in"`
	} `json:"junctions"`
	Edges []struct {
		LhsID    string  `json:"lhsId"`
		LhsDir   string  `json:"lhsDir"`
		LhsInto  bool    `json:"lhsInto"`
		LhsGroup bool    `json:"lhsGroup"`
		RhsID    string  `json:"rhsId"`
		RhsDir   string  `json:"rhsDir"`
		RhsInto  bool    `json:"rhsInto"`
		RhsGroup bool    `json:"rhsGroup"`
		Title    *string `json:"title"`
	} `json:"edges"`
	Hints []struct {
		Direction string   `json:"direction"`
		Members   []string `json:"members"`
	} `json:"hints"`
	Adj             [][]json.RawMessage `json:"adj"`
	Maps            [][][]any           `json:"maps"`
	GroupAlignments [][]string          `json:"groupAlignments"`
	Config          struct {
		IconSize                  *float64 `json:"iconSize"`
		Padding                   *float64 `json:"padding"`
		FontSize                  *float64 `json:"fontSize"`
		Randomize                 *bool    `json:"randomize"`
		NodeSeparation            *float64 `json:"nodeSeparation"`
		IdealEdgeLengthMultiplier *float64 `json:"idealEdgeLengthMultiplier"`
		EdgeElasticity            *float64 `json:"edgeElasticity"`
		NumIter                   *float64 `json:"numIter"`
		Seed                      *float64 `json:"seed"`
	} `json:"config"`
}

var archLetters = map[diagram.Side]string{diagram.SideLeft: "L", diagram.SideRight: "R", diagram.SideTop: "T", diagram.SideBottom: "B"}

// archText is what the database holds for a text, as the model holds it: its
// markers for `#35;` and the like turned back.
func archText(s string) string { return decodeEntities(s) }

func archKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return strconv.Quote(a) + "-" + strconv.Quote(b)
}

// archLines writes what the database holds (want) and what the model holds
// (got) as one line each, in the same form, for a comparison that shows where
// they part.
func archWantLines(fx *archFixture) []string {
	var out []string
	s := func(p *string) string {
		if p == nil {
			return ""
		}
		return archText(*p)
	}
	for _, g := range fx.Groups {
		out = append(out, fmt.Sprintf("group %s icon=%q title=%q in=%q", g.ID, s(g.Icon), s(g.Title), s(g.In)))
	}
	for _, v := range fx.Services {
		out = append(out, fmt.Sprintf("service %s icon=%q text=%q title=%q in=%q", v.ID, s(v.Icon), s(v.IconText), s(v.Title), s(v.In)))
	}
	for _, j := range fx.Junctions {
		out = append(out, fmt.Sprintf("junction %s in=%q", j.ID, s(j.In)))
	}
	for _, e := range fx.Edges {
		out = append(out, fmt.Sprintf("edge %s%s:%s %v %v %s:%s%s %s %q", e.LhsID, grp(e.LhsGroup), e.LhsDir, e.LhsInto, e.RhsInto, e.RhsDir, e.RhsID, grp(e.RhsGroup), "", s(e.Title)))
	}
	for _, h := range fx.Hints {
		out = append(out, "align "+h.Direction+" "+strings.Join(h.Members, " "))
	}
	return out
}

func grp(b bool) string {
	if b {
		return "{group}"
	}
	return ""
}

func archGotLines(d *diagram.Doc) []string {
	var out []string
	g := d.Graph
	for _, gr := range g.Groups {
		icon := ""
		if gr.Arch != nil {
			icon = gr.Arch.Icon
		}
		out = append(out, fmt.Sprintf("group %s icon=%q title=%q in=%q", gr.ID, icon, gr.Label.Raw, gr.Parent))
	}
	for _, n := range g.Nodes {
		if !n.Arch.Junction {
			out = append(out, fmt.Sprintf("service %s icon=%q text=%q title=%q in=%q", n.ID, n.Arch.Icon, n.Arch.IconText, n.Label.Raw, n.Group))
		}
	}
	for _, n := range g.Nodes {
		if n.Arch.Junction {
			out = append(out, fmt.Sprintf("junction %s in=%q", n.ID, n.Group))
		}
	}
	for _, e := range g.Edges {
		out = append(out, fmt.Sprintf("edge %s%s:%s %v %v %s:%s%s %s %q", e.From, grp(e.FromGroup), archLetters[e.FromSide], e.FromMarker == diagram.MarkerArrow, e.ToMarker == diagram.MarkerArrow, archLetters[e.ToSide], e.To, grp(e.ToGroup), "", e.Label.Raw))
	}
	for _, a := range g.Aligns {
		out = append(out, "align "+a.Dir+" "+strings.Join(a.Members, " "))
	}
	return out
}

// archPlacementLines writes the three structures of the database, from the
// fixture and from diagram.ArchSpatial.
func archPlacementWant(fx *archFixture) []string {
	var out []string
	for _, a := range fx.Adj {
		var id string
		var links [][]string
		_ = json.Unmarshal(a[0], &id)
		_ = json.Unmarshal(a[1], &links)
		var parts []string
		for _, l := range links {
			parts = append(parts, l[0]+">"+l[1])
		}
		out = append(out, "adj "+id+" "+strings.Join(parts, " "))
	}
	for i, m := range fx.Maps {
		for _, c := range m {
			out = append(out, fmt.Sprintf("map %d %s %v %v", i, c[0], c[1], c[2]))
		}
	}
	for _, ga := range fx.GroupAlignments {
		out = append(out, "groups "+ga[0]+" "+ga[1])
	}
	return out
}

func archPlacementGot(g *diagram.GraphData) []string {
	var out []string
	p := diagram.ArchSpatial(g)
	for _, a := range p.Adj {
		var parts []string
		for _, l := range a.Links {
			parts = append(parts, l.Pair+">"+l.To)
		}
		out = append(out, "adj "+a.ID+" "+strings.Join(parts, " "))
	}
	for i, m := range p.Maps {
		for _, c := range m {
			out = append(out, fmt.Sprintf("map %d %s %v %v", i, c.ID, c.X, c.Y))
		}
	}
	for _, ga := range p.Groups {
		out = append(out, "groups "+archKey(ga.A, ga.B)+" "+ga.Axis)
	}
	return out
}

func compareArch(fx *archFixture, d *diagram.Doc) []string {
	var diffs []string
	want, got := archWantLines(fx), archGotLines(d)
	if strings.Join(want, "\n") != strings.Join(got, "\n") {
		diffs = append(diffs, "elements differ:\nwant\n"+strings.Join(want, "\n")+"\ngot\n"+strings.Join(got, "\n"))
	}
	pw, pg := archPlacementWant(fx), archPlacementGot(d.Graph)
	if strings.Join(pw, "\n") != strings.Join(pg, "\n") {
		diffs = append(diffs, "placement differs:\nwant\n"+strings.Join(pw, "\n")+"\ngot\n"+strings.Join(pg, "\n"))
	}
	// Mermaid leaves the front matter's title out of the database of this
	// kind; the model keeps it as the document's title.
	if title := archText(fx.Title); title != d.Title {
		if _, fm := d.Extras.Get("mermaid", "frontmatter"); !(fm && title == "") {
			diffs = append(diffs, fmt.Sprintf("title %q, want %q", d.Title, title))
		}
	}
	if archText(fx.AccTitle) != d.AccTitle {
		diffs = append(diffs, fmt.Sprintf("accTitle %q, want %q", d.AccTitle, fx.AccTitle))
	}
	if archText(fx.AccDescr) != d.AccDescr {
		diffs = append(diffs, fmt.Sprintf("accDescr %q, want %q", d.AccDescr, fx.AccDescr))
	}
	var set diagram.ArchSettings
	if d.Graph.Arch != nil {
		set = *d.Graph.Arch
	}
	c := fx.Config
	for _, x := range []string{
		compareFloatPtr("iconSize", c.IconSize, set.IconSize, diagram.ArchDefaultIconSize),
		compareFloatPtr("padding", c.Padding, set.Padding, diagram.ArchDefaultPadding),
		compareFloatPtr("fontSize", c.FontSize, set.FontSize, 16),
		compareFloatPtr("nodeSeparation", c.NodeSeparation, set.NodeSeparation, diagram.ArchDefaultNodeSep),
		compareFloatPtr("idealEdgeLengthMultiplier", c.IdealEdgeLengthMultiplier, set.IdealEdgeLengthMultiplier, diagram.ArchDefaultIdealMult),
		compareFloatPtr("edgeElasticity", c.EdgeElasticity, set.EdgeElasticity, diagram.ArchDefaultElasticity),
		compareFloatPtr("numIter", c.NumIter, set.NumIter, diagram.ArchDefaultNumIter),
		compareFloatPtr("seed", c.Seed, set.Seed, diagram.ArchDefaultSeed),
	} {
		if x != "" {
			diffs = append(diffs, x)
		}
	}
	switch {
	case set.Randomize == nil && c.Randomize != nil && *c.Randomize:
		diffs = append(diffs, "randomize: unset, want true")
	case set.Randomize != nil && (c.Randomize == nil || *c.Randomize != *set.Randomize):
		diffs = append(diffs, "randomize differs")
	}
	return diffs
}

// archCorpusDirs are the corpus folders with a fixture each: Mermaid's own inputs
// and the ones written to cover what those leave out.
var archCorpusDirs = []string{"mermaid-12.4.1/architecture", "architecture-odd"}

var archErrID = regexp.MustCompile(`\[([\w-]+)\]`)

func TestConformance_Architecture(t *testing.T) {
	n, rejected := 0, 0
	for _, dir := range archCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "architecture", dir, "*.json"))
		if len(files) != len(corpusFiles(t, dir)) {
			t.Fatalf("%s: %d fixtures for %d corpus files", dir, len(files), len(corpusFiles(t, dir)))
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx archFixture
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
				rejected++
				if strings.HasPrefix(fx.Error, "No diagram type detected") {
					if d.Kind == diagram.KindArchitecture {
						t.Errorf("%s: Mermaid detects no architecture diagram (%s), ours reads one", name, fx.Error)
					}
					continue
				}
				if d.Kind != diagram.KindArchitecture {
					t.Errorf("%s: kind %s", name, d.Kind)
					continue
				}
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
					continue
				}
				// A statement the database throws on is the one the message names.
				if !strings.HasPrefix(fx.Error, "Parsing failed") && !strings.HasPrefix(fx.Error, "Cannot read") {
					if m := archErrID.FindStringSubmatch(fx.Error); m != nil {
						found := false
						for _, r := range d.Raw {
							found = found || strings.Contains(r.Text, m[1])
						}
						if !found {
							t.Errorf("%s: %s, but no raw statement names %s: %q", name, fx.Error, m[1], rawTexts(d))
						}
					}
				}
				continue
			}
			if d.Kind != diagram.KindArchitecture {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			if len(d.Raw) != 0 {
				t.Errorf("%s: raw statements %q for a text Mermaid accepts", name, rawTexts(d))
			}
			for _, x := range compareArch(&fx, d) {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
