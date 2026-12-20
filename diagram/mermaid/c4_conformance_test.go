package mermaid

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// Parser conformance of the C4 reader against Mermaid 12.4.1, on the plan of
// the other kinds: the fixtures under testdata/conformance/c4 hold what Mermaid's
// own database holds after parsing (shapes, boundaries, relations, the layout
// numbers and the title), written by testdata/conformance/gen/gen.mjs; the test
// projects our reading of the file to the same shape and compares.

type c4Fixture struct {
	OK            bool             `json:"ok"`
	Error         string           `json:"error"`
	C4Type        string           `json:"c4Type"`
	Title         string           `json:"title"`
	AccTitle      string           `json:"accTitle"`
	AccDescr      string           `json:"accDescr"`
	ShapeInRow    int              `json:"shapeInRow"`
	BoundaryInRow int              `json:"boundaryInRow"`
	Shapes        []map[string]any `json:"shapes"`
	Boundaries    []map[string]any `json:"boundaries"`
	Rels          []map[string]any `json:"rels"`
}

// c4ConformanceKnown lists the files whose reading differs from Mermaid's on
// purpose, with the reason; the test fails on one that no longer differs.
var c4ConformanceKnown = map[string]string{
	"c4-quirks/019": "a relation to a name nothing declares has no ends in the model: it is raw",
	"c4-quirks/022": "an element and a boundary of one name cannot both be a node or group of that id: the later is raw",
	"c4-quirks/023": "a boundary inside itself would be its own ancestor: the inner header is raw",
	"c4-quirks/032": "a named argument that renames the alias cannot be modelled: the statement is raw",
	"c4-quirks/040": "an unquoted last argument swallows the `)` and the lines after it in Mermaid; here it ends at the line",
	"c4-quirks/050": "a named label makes Mermaid's relation label an object: the statement is raw",
	"c4-quirks/051": "a named type replaces the relation's kind with an object: the statement is raw",
}

// c4Norm turns a fixture value into the string it is compared as: null is empty
// (the model does not tell an empty text from one never given), numbers are
// decimal, and the text goes through the same clean-up as the other kinds.
func c4Norm(v any) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return strings.NewReplacer("<br/>", "<br>", "<br />", "<br>").Replace(sameText(mermaidText(t)))
	case float64:
		return strconv.FormatFloat(t, 'f', -1, 64)
	case map[string]any:
		// A label that a named argument made an object.
		return ""
	}
	return fmt.Sprint(v)
}

// c4Project is the model in the shape of the fixture. Fields the model does not
// hold (a shape's `type`, which only a named argument can set) are left out of
// both sides.
func c4Project(d *diagram.Doc) (shapes, bounds, rels []map[string]any) {
	g := d.Graph
	parent := func(s string) string {
		if s == "" {
			return "global"
		}
		return s
	}
	for _, n := range g.Nodes {
		bg, border, font := c4StyleParts(n.Style)
		c := n.C4
		link := ""
		if n.Link != nil {
			link = n.Link.Href
		}
		sprite, techn := c.Sprite, c.Technology.Raw
		if c.StyleSprite != "" {
			sprite = c.StyleSprite
		}
		if c.StyleTechn != "" {
			techn = c.StyleTechn
		}
		shapes = append(shapes, map[string]any{
			"alias": n.ID, "label": n.Label.Raw, "typeC4Shape": c.Type, "descr": c.Description.Raw, "techn": techn,
			"sprite": sprite, "tags": c.Tags, "link": link, "parentBoundary": parent(n.Group),
			"bgColor": bg, "fontColor": font, "borderColor": border, "shadowing": c.Shadowing, "shape": c.Shape,
			"legendText": c.LegendText, "legendSprite": c.LegendSprite,
		})
	}
	for _, gr := range g.Groups {
		bg, border, font := c4StyleParts(gr.Style)
		x := gr.Extras
		sprite, techn := c4Extra(x, diagram.C4SpriteKey), c4Extra(x, diagram.C4TechnKey)
		if v := c4Extra(x, diagram.C4StyleSpriteKey); v != "" {
			sprite = v
		}
		if v := c4Extra(x, diagram.C4StyleTechnKey); v != "" {
			techn = v
		}
		bounds = append(bounds, map[string]any{
			"alias": gr.ID, "label": gr.Label.Raw, "type": c4Extra(x, diagram.C4TypeKey), "descr": c4Extra(x, diagram.C4DescrKey),
			"techn": techn, "tags": c4Extra(x, diagram.C4TagsKey), "link": c4Extra(x, diagram.C4LinkKey), "sprite": sprite,
			"nodeType": c4Extra(x, diagram.C4NodeKey), "parentBoundary": parent(gr.Parent),
			"bgColor": bg, "fontColor": font, "borderColor": border, "shadowing": c4Extra(x, diagram.C4ShadowingKey),
			"shape": c4Extra(x, diagram.C4ShapeKey), "legendText": c4Extra(x, diagram.C4LegendTextKey), "legendSprite": c4Extra(x, diagram.C4LegendSpriteKey),
		})
	}
	for _, e := range g.Edges {
		_, line, text := c4StyleParts(e.Style)
		x := e.Extras
		rels = append(rels, map[string]any{
			"type": c4Extra(x, diagram.C4TypeKey), "from": e.From, "to": e.To, "label": e.Label.Raw,
			"techn": c4Extra(x, diagram.C4TechnKey), "descr": c4Extra(x, diagram.C4DescrKey), "sprite": c4Extra(x, diagram.C4SpriteKey),
			"tags": c4Extra(x, diagram.C4TagsKey), "link": c4Extra(x, diagram.C4LinkKey), "textColor": text, "lineColor": line,
			"offsetX": c4Extra(x, diagram.C4OffsetXKey), "offsetY": c4Extra(x, diagram.C4OffsetYKey),
		})
	}
	return
}

func c4Row(m map[string]any, skip ...string) map[string]string {
	out := map[string]string{}
	for k, v := range m {
		out[k] = c4Norm(v)
	}
	for _, k := range skip {
		delete(out, k)
	}
	return out
}

func compareC4(fx *c4Fixture, d *diagram.Doc) []string {
	var diffs []string
	add := func(format string, a ...any) { diffs = append(diffs, fmt.Sprintf(format, a...)) }
	eq := func(what string, want, got any) {
		if !reflect.DeepEqual(want, got) {
			add("%s: Mermaid %#v, ours %#v", what, want, got)
		}
	}
	if d.Graph == nil {
		return []string{"no graph"}
	}
	eq("c4Type", fx.C4Type, c4HeaderWord(d.Sub))
	// Mermaid's C4 grammar hands `accTitle` to the diagram title; the model keeps
	// the accessibility title apart, so Mermaid's title is whichever of the two
	// statements came last.
	eq("title", c4Norm(fx.Title), c4Norm(c4MermaidTitle(d)))
	eq("accDescr", c4Norm(fx.AccDescr), c4Norm(d.AccDescr))
	shapesPer, bndPer := 4, 2
	if v := c4Extra(d.Extras, diagram.C4ShapesPerRowKey); v != "" {
		shapesPer, _ = strconv.Atoi(v)
	}
	if v := c4Extra(d.Extras, diagram.C4BoundariesPerRowKey); v != "" {
		bndPer, _ = strconv.Atoi(v)
	}
	eq("shapeInRow", fx.ShapeInRow, shapesPer)
	eq("boundaryInRow", fx.BoundaryInRow, bndPer)

	shapes, bounds, rels := c4Project(d)
	cmp := func(what string, want []map[string]any, got []map[string]any, skip ...string) {
		if len(want) != len(got) {
			add("%s: Mermaid has %d, ours %d", what, len(want), len(got))
			return
		}
		for i := range want {
			w, g := c4Row(want[i], skip...), c4Row(got[i], skip...)
			var keys []string
			for k := range w {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if k == "link" && sameURL(w[k], g[k]) {
					continue
				}
				if w[k] != g[k] {
					add("%s %d (%s) %s: Mermaid %q, ours %q", what, i, w["alias"]+w["from"], k, w[k], g[k])
				}
			}
		}
	}
	cmp("shape", fx.Shapes, shapes, "type")
	cmp("boundary", fx.Boundaries, bounds)
	cmp("rel", fx.Rels, rels)
	return diffs
}

// c4MermaidTitle is the title Mermaid's database ends up with: the value of the
// last `title` or `accTitle` statement.
func c4MermaidTitle(d *diagram.Doc) string {
	title := ""
	for _, st := range d.Source.Stmts {
		if st.Kind == "title" {
			title = d.Title
		} else if st.Kind == "accTitle" {
			title = d.AccTitle
		}
	}
	return title
}

// c4Lenient lists the files Mermaid rejects and the reader reads whole, with the
// reason. Everything else Mermaid rejects has a raw statement.
var c4Lenient = map[string]string{
	"c4-quirks/011": "an empty boundary is a group with no members",
	"c4-quirks/029": "words after the header on its line are read as a statement",
	"c4-quirks/030": "a header with no statements is an empty diagram",
}

func TestConformance_C4(t *testing.T) {
	n, rejected := 0, 0
	for _, dir := range []string{"mermaid-12.4.1/c4", "c4-quirks"} {
		root := filepath.Join("testdata", "conformance", "c4", dir)
		files, _ := filepath.Glob(filepath.Join(root, "*.json"))
		if len(files) == 0 {
			t.Fatalf("no fixtures in %s", dir)
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx c4Fixture
			b, err := os.ReadFile(f)
			if err == nil {
				err = json.Unmarshal(b, &fx)
			}
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			n++
			d := mustParse(t, readFile(t, filepath.Join("testdata", "corpus", dir, strings.TrimSuffix(filepath.Base(f), ".json")+".mmd")))
			if !fx.OK {
				rejected++
				if why, ok := c4Lenient[name]; ok {
					if len(d.Raw) != 0 {
						t.Errorf("%s: listed as read whole (%s) but has raw statements", name, why)
					}
					continue
				}
				if len(d.Raw) == 0 {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindC4 {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			diffs := compareC4(&fx, d)
			if why, known := c4ConformanceKnown[name]; known {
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
	t.Logf("%d fixtures, %d rejected by Mermaid", n, rejected)
}
