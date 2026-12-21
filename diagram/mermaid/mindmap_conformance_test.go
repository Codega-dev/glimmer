package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the mindmap reader against Mermaid 12.4.1, in the way of
// TestConformance_Pie: the fixtures under testdata/conformance/mindmap hold the tree
// Mermaid's own database holds after parsing (each node's id, text, shape type,
// icon and classes, and the level it was given) and the options its
// configuration gives the renderer, written by testdata/conformance/gen/gen.mjs.

type mindFixtureNode struct {
	ID       string            `json:"id"`
	Descr    string            `json:"descr"`
	Type     int               `json:"type"`
	Icon     *string           `json:"icon"`
	Class    *string           `json:"class"`
	Level    int               `json:"level"`
	Children []mindFixtureNode `json:"children"`
}

type mindFixture struct {
	OK     bool             `json:"ok"`
	Error  string           `json:"error"`
	Root   *mindFixtureNode `json:"root"`
	Config struct {
		ColorBy      *string  `json:"colorBy"`
		Padding      *float64 `json:"padding"`
		MaxNodeWidth *float64 `json:"maxNodeWidth"`
	} `json:"config"`
}

// mindType is the database's node type of a model shape.
func mindTypeOf(s diagram.Shape) int {
	switch s {
	case diagram.ShapeRound:
		return mindRounded
	case diagram.ShapeRect:
		return mindRect
	case diagram.ShapeCircle:
		return mindCircle
	case diagram.ShapeMindCloud:
		return mindCloud
	case diagram.ShapeMindBang:
		return mindBang
	case diagram.ShapeHexagon:
		return mindHexagon
	}
	return mindDefault
}

// mindProject writes the tree of a model as the fixtures hold it, one node per
// line, children indented, for a comparison that shows where the trees part.
func mindProject(d *diagram.Doc) []string {
	if d.Graph == nil || len(d.Graph.Nodes) == 0 {
		return nil
	}
	t := diagram.MindTree(d.Graph)
	byID := map[string]*diagram.Node{}
	for _, n := range d.Graph.Nodes {
		byID[n.ID] = n
	}
	var out []string
	var walk func(id string, depth int)
	walk = func(id string, depth int) {
		n := byID[id]
		classes := strings.Join(n.Classes, " ")
		out = append(out, mindLine(depth, n.Mind.Ident, n.Label.Raw, mindTypeOf(n.Shape), n.Mind.Icon, classes))
		for _, c := range t.Children[id] {
			walk(c, depth+1)
		}
	}
	walk(t.Root, 0)
	return out
}

// mindBreakRe is a line break in any of its spellings; DOMPurify rewrites each
// to `<br>`, and the model keeps what was written.
var mindBreakRe = regexp.MustCompile(`(?i)<br\s*/?>`)

func mindText(s string) string {
	return mindBreakRe.ReplaceAllString(sameText(mermaidText(s)), "<br>")
}

func mindLine(depth int, id, descr string, typ int, icon, class string) string {
	return fmt.Sprintf("%s%q %q type=%d icon=%q class=%q", strings.Repeat("  ", depth), mindText(id), mindText(descr), typ, mindText(icon), strings.Join(strings.Fields(class), " "))
}

func (fx *mindFixture) project() []string {
	if fx.Root == nil {
		return nil
	}
	var out []string
	var walk func(n mindFixtureNode, depth int)
	walk = func(n mindFixtureNode, depth int) {
		icon, class := "", ""
		if n.Icon != nil {
			icon = *n.Icon
		}
		if n.Class != nil {
			class = *n.Class
		}
		out = append(out, mindLine(depth, n.ID, n.Descr, n.Type, icon, class))
		for _, c := range n.Children {
			walk(c, depth+1)
		}
	}
	walk(*fx.Root, 0)
	return out
}

func compareMindmap(fx *mindFixture, d *diagram.Doc) []string {
	var diffs []string
	want, got := fx.project(), mindProject(d)
	if strings.Join(want, "\n") != strings.Join(got, "\n") {
		diffs = append(diffs, "trees differ:\nwant\n"+strings.Join(want, "\n")+"\ngot\n"+strings.Join(got, "\n"))
	}
	var set diagram.MindSettings
	if d.Graph != nil && d.Graph.Mind != nil {
		set = *d.Graph.Mind
	}
	// The options: the model holds an option the document set; Mermaid's merged
	// configuration also holds its defaults.
	if fx.Config.ColorBy != nil && set.ColorBy != *fx.Config.ColorBy && !(set.ColorBy == "" && *fx.Config.ColorBy == "branch") {
		diffs = append(diffs, fmt.Sprintf("colorBy: %q, want %q", set.ColorBy, *fx.Config.ColorBy))
	}
	if s := compareFloatPtr("padding", fx.Config.Padding, set.Padding, 10); s != "" {
		diffs = append(diffs, s)
	}
	if s := compareFloatPtr("maxNodeWidth", fx.Config.MaxNodeWidth, set.MaxNodeWidth, 200); s != "" {
		diffs = append(diffs, s)
	}
	return diffs
}

// mindCorpusDirs are the corpus folders with a fixture each: Mermaid's own inputs
// and the ones written to cover what those leave out.
var mindCorpusDirs = []string{"mermaid-12.4.1/mindmap", "mindmap-odd"}

func TestConformance_Mindmap(t *testing.T) {
	n, rejected := 0, 0
	for _, dir := range mindCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "mindmap", dir, "*.json"))
		if len(files) != len(corpusFiles(t, dir)) {
			t.Fatalf("%s: %d fixtures for %d corpus files", dir, len(files), len(corpusFiles(t, dir)))
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx mindFixture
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
				// A mindmap with nothing in it is an error to Mermaid's grammar (a
				// document wants a statement). No line is at fault, so none is raw:
				// it reads as an empty diagram.
				if len(d.Raw) == 0 && d.Kind == diagram.KindMindmap && len(d.Graph.Nodes) > 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindMindmap {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			if len(d.Raw) != 0 && !mindIgnoredOnly(d) {
				t.Errorf("%s: raw statements %q for a text Mermaid accepts", name, rawTexts(d))
			}
			for _, x := range compareMindmap(&fx, d) {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}

// mindIgnoredOnly reports whether every raw statement of d is one Mermaid reads and
// ignores: `:::` or `::icon()` with nothing after it. They are raw here, as what
// the reader does not turn into the model.
func mindIgnoredOnly(d *diagram.Doc) bool {
	if len(d.Raw) == 0 {
		return false
	}
	for _, r := range d.Raw {
		for _, ln := range strings.Split(r.Text, "\n") {
			if ln = strings.TrimSpace(ln); ln != "" && ln != ":::" && ln != "::icon()" {
				return false
			}
		}
	}
	return true
}
