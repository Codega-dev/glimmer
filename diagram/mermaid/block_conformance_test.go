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

// Parser conformance of the block reader against Mermaid 12.4.1, in the way of
// TestConformance_Mindmap: the fixtures under testdata/conformance/block hold the
// hierarchy of blocks Mermaid's own database holds after parsing (each block's
// id, text, shape type, span, columns, arrow directions, classes and style, with a
// nested block's children inside it), its edges and classes, and the options its
// configuration gives the renderer, written by testdata/conformance/gen/gen.mjs.

type blockFixtureBlock struct {
	Space      int                 `json:"space"`
	ID         string              `json:"id"`
	Type       string              `json:"type"`
	Label      *string             `json:"label"`
	Span       *int                `json:"span"`
	Columns    *int                `json:"columns"`
	Directions []string            `json:"directions"`
	Classes    []string            `json:"classes"`
	Styles     []string            `json:"styles"`
	Children   []blockFixtureBlock `json:"children"`
}

type blockFixture struct {
	OK      bool                `json:"ok"`
	Error   string              `json:"error"`
	Columns *int                `json:"columns"`
	Blocks  []blockFixtureBlock `json:"blocks"`
	Hidden  []string            `json:"hidden"`
	Edges   []struct {
		Start          *string `json:"start"`
		End            *string `json:"end"`
		Label          string  `json:"label"`
		ArrowTypeStart string  `json:"arrowTypeStart"`
		ArrowTypeEnd   string  `json:"arrowTypeEnd"`
		Thickness      string  `json:"thickness"`
		Pattern        string  `json:"pattern"`
	} `json:"edges"`
	Classes []struct {
		ID     string   `json:"id"`
		Styles []string `json:"styles"`
	} `json:"classes"`
	Config struct {
		Padding *float64 `json:"padding"`
	} `json:"config"`
}

// blockTypes is the database's name for a model shape.
var blockTypes = map[diagram.Shape]string{
	"": "na", diagram.ShapeRect: "square", diagram.ShapeRound: "round", diagram.ShapeCircle: "circle",
	diagram.ShapeAsymmetric: "rect_left_inv_arrow", diagram.ShapeDiamond: "diamond", diagram.ShapeHexagon: "hexagon",
	diagram.ShapeStadium: "stadium", diagram.ShapeSubroutine: "subroutine", diagram.ShapeCylinder: "cylinder",
	diagram.ShapeDoubleCircle: "doublecircle", diagram.ShapeLeanRight: "lean_right", diagram.ShapeLeanLeft: "lean_left",
	diagram.ShapeTrapezoid: "trapezoid", diagram.ShapeTrapezoidAlt: "inv_trapezoid", diagram.ShapeBlockArrow: "block_arrow",
}

// blockStyleKey is a style list as the two sides can agree on: the declarations that
// have a property and a value, in order. Mermaid splits the text at every comma
// and keeps what has no colon; the model reads the text as a style.
func blockStyleKey(raw []string) string {
	return styleSrc(diagram.ParseStyle(mermaidText(strings.Join(raw, ","))).Decls)
}

func blockLine(depth int, id, typ, label string, span, cols int, dirs, classes []string, style string) string {
	clean := []string{}
	for _, c := range classes {
		if c != "" {
			clean = append(clean, blockText(c))
		}
	}
	return fmt.Sprintf("%s%q %s %q span=%d cols=%d dirs=%q classes=%q style=%q", strings.Repeat("  ", depth), blockText(id), typ, blockText(label), span, cols, dirs, clean, style)
}

// blockText puts a text in the form both sides compare: placeholders undone, markup
// the way DOMPurify writes it.
func blockText(s string) string {
	return mindBreakRe.ReplaceAllString(sameText(mermaidText(s)), "<br>")
}

// project writes the hierarchy of a fixture one block per line, children indented.
func (fx *blockFixture) project() []string {
	var out []string
	var walk func(bs []blockFixtureBlock, depth int)
	walk = func(bs []blockFixtureBlock, depth int) {
		for _, b := range bs {
			if b.Space > 0 {
				out = append(out, fmt.Sprintf("%sspace %d", strings.Repeat("  ", depth), b.Space))
				continue
			}
			span, cols := 1, 0
			if b.Span != nil {
				span = *b.Span
			}
			if b.Columns != nil {
				cols = *b.Columns
			}
			label := ""
			if b.Label != nil {
				label = *b.Label
			}
			dirs := []string{}
			for _, d := range b.Directions {
				dirs = append(dirs, strings.TrimSpace(d))
			}
			out = append(out, blockLine(depth, b.ID, b.Type, label, span, cols, dirs, b.Classes, blockStyleKey(b.Styles)))
			walk(b.Children, depth+1)
		}
	}
	walk(fx.Blocks, 0)
	return out
}

// blockProject writes the hierarchy of a model as the fixtures hold it.
func blockProject(d *diagram.Doc) []string {
	if d.Graph == nil {
		return nil
	}
	tree := diagram.BlockTree(d.Graph)
	var out []string
	var walk func(parent string, depth int)
	walk = func(parent string, depth int) {
		for _, c := range tree[parent] {
			if c.Node != nil && c.Node.Block != nil && c.Node.Block.Space {
				out = append(out, fmt.Sprintf("%sspace %d", strings.Repeat("  ", depth), c.Node.Block.Span))
				continue
			}
			if c.Group != nil {
				g := c.Group
				cols := 0
				if g.Block != nil {
					cols = g.Block.Columns
				}
				id := g.ID
				if g.Block != nil && g.Block.Anon {
					id = "<block>"
				}
				out = append(out, blockLine(depth, id, "composite", g.Label.Raw, g.Block.BlockSpan(), cols, []string{}, g.Classes, styleSrc(g.Style.Decls)))
				walk(g.ID, depth+1)
				continue
			}
			n := c.Node
			dirs := []string{}
			if n.Block != nil {
				dirs = n.Block.Dirs
			}
			out = append(out, blockLine(depth, n.ID, blockTypes[n.Shape], n.Label.Raw, n.Block.BlockSpan(), 0, dirs, n.Classes, styleSrc(n.Style.Decls)))
			walk(n.ID, depth+1)
		}
	}
	walk("", 0)
	return out
}

// noID reports whether the database holds a block with no id: what a chain of three
// blocks (`A --> B --> C`) makes of its first. The reader keeps such a statement raw.
func (fx *blockFixture) noID() bool {
	var has func(bs []blockFixtureBlock) bool
	has = func(bs []blockFixtureBlock) bool {
		for _, b := range bs {
			if b.Space == 0 && b.ID == "" || has(b.Children) {
				return true
			}
		}
		return false
	}
	return has(fx.Blocks)
}

func compareBlock(fx *blockFixture, d *diagram.Doc) []string {
	var diffs []string
	if fx.noID() {
		if len(d.Raw) == 0 {
			diffs = append(diffs, "Mermaid holds a block with no id, and no statement is raw")
		}
		return diffs
	}
	want, got := fx.project(), blockProject(d)
	if strings.Join(want, "\n") != strings.Join(got, "\n") {
		diffs = append(diffs, "blocks differ:\nwant\n"+strings.Join(want, "\n")+"\ngot\n"+strings.Join(got, "\n"))
	}
	rootCols := -1
	if d.Graph.Block != nil && d.Graph.Block.Columns != 0 {
		rootCols = d.Graph.Block.Columns
	}
	// (A `columns 0` is raw here: Mermaid's own renderer fails on it.)
	if fx.Columns != nil && *fx.Columns != 0 && *fx.Columns != rootCols {
		diffs = append(diffs, fmt.Sprintf("top-level columns %d, want %d", rootCols, *fx.Columns))
	}
	// Edges, in order.
	var ew, eg []string
	hidden := map[string]bool{}
	for _, h := range fx.Hidden {
		hidden[h] = true
	}
	for _, e := range fx.Edges {
		// An edge to a block the database keeps out of the drawing is not drawn.
		if hidden[str(e.Start)] || hidden[str(e.End)] {
			continue
		}
		line, start, end := diagram.LineSolid, diagram.MarkerNone, diagram.MarkerNone
		switch {
		case e.Thickness == "thick":
			line = diagram.LineThick
		case e.Pattern == "dotted":
			line = diagram.LineDotted
		}
		mk := map[string]diagram.Marker{"arrow_point": diagram.MarkerArrow, "arrow_cross": diagram.MarkerCross, "arrow_circle": diagram.MarkerCircle}
		start, end = mk[e.ArrowTypeStart], mk[e.ArrowTypeEnd]
		ew = append(ew, fmt.Sprintf("%s>%s %q %d %d %d", blockText(str(e.Start)), blockText(str(e.End)), blockText(e.Label), line, start, end))
	}
	for _, e := range d.Graph.Edges {
		eg = append(eg, fmt.Sprintf("%s>%s %q %d %d %d", e.From, e.To, blockText(e.Label.Raw), e.Line, e.FromMarker, e.ToMarker))
	}
	if strings.Join(ew, "\n") != strings.Join(eg, "\n") {
		diffs = append(diffs, "edges differ:\nwant\n"+strings.Join(ew, "\n")+"\ngot\n"+strings.Join(eg, "\n"))
	}
	// Classes: the declaration order is the order Mermaid lists them in.
	var cw, cg []string
	for _, c := range fx.Classes {
		cw = append(cw, c.ID+" "+blockStyleKey(c.Styles))
	}
	for _, name := range d.ClassOrder {
		cg = append(cg, name+" "+styleSrc(d.Classes[name].Style.Decls))
	}
	if strings.Join(cw, "\n") != strings.Join(cg, "\n") {
		diffs = append(diffs, "classDefs differ:\nwant\n"+strings.Join(cw, "\n")+"\ngot\n"+strings.Join(cg, "\n"))
	}
	var pad *float64
	if d.Graph.Block != nil {
		pad = d.Graph.Block.Padding
	}
	if s := compareFloatPtr("padding", fx.Config.Padding, pad, 8); s != "" {
		diffs = append(diffs, s)
	}
	return diffs
}

// blockCorpusDirs are the corpus folders with a fixture each: Mermaid's own inputs
// and the ones written to cover what those leave out.
var blockCorpusDirs = []string{"mermaid-12.4.1/block", "block-odd"}

func TestConformance_Block(t *testing.T) {
	n, rejected, withRaw := 0, 0, 0
	for _, dir := range blockCorpusDirs {
		files, _ := filepath.Glob(filepath.Join("testdata", "conformance", "block", dir, "*.json"))
		if len(files) != len(corpusFiles(t, dir)) {
			t.Fatalf("%s: %d fixtures for %d corpus files", dir, len(files), len(corpusFiles(t, dir)))
		}
		for _, f := range files {
			name := dir + "/" + strings.TrimSuffix(filepath.Base(f), ".json")
			var fx blockFixture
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
				// What Mermaid rejects, the reader reads in part: a statement it cannot
				// read is raw. A diagram with nothing in it has no statement at fault.
				if len(d.Raw) == 0 && d.Kind == diagram.KindBlock && (len(d.Graph.Nodes) > 0 || len(d.Graph.Groups) > 0) {
					t.Errorf("%s: Mermaid rejects it (%s) but ours reads it whole", name, fx.Error)
				}
				continue
			}
			if d.Kind != diagram.KindBlock {
				t.Errorf("%s: kind %s", name, d.Kind)
				continue
			}
			if len(d.Raw) != 0 {
				withRaw++
				if !blockIgnoredOnly(d) {
					t.Errorf("%s: raw statements %q for a text Mermaid accepts", name, rawTexts(d))
				}
			}
			for _, x := range compareBlock(&fx, d) {
				t.Errorf("%s: %s", name, x)
			}
		}
	}
	t.Logf("%d fixtures, %d rejected by Mermaid, %d accepted with raw statements", n, rejected, withRaw)
}

// blockIgnorable are the statements Mermaid accepts and does nothing with, which
// the reader keeps raw: a `columns` of 0, a `space` of 0, a `class` with no name
// or for ids no block has, a `style` with nothing to apply, a mention of a hidden
// block, and a nested block that reuses an id (the database keeps the first).
var blockIgnorable = []*regexp.Regexp{
	regexp.MustCompile(`^columns\s+0+$`),
	regexp.MustCompile(`^space:0+$`),
	regexp.MustCompile(`^class\s+\S+(\s+.*)?$`),
	regexp.MustCompile(`^style\s+\w+\s*$`),
	regexp.MustCompile(`^\w+$`),
	regexp.MustCompile(`^block(:\w+.*)?$`),
	regexp.MustCompile(`^end$`),
}

// blockIgnoredOnly reports whether every raw statement of d is one Mermaid reads and
// makes nothing of.
func blockIgnoredOnly(d *diagram.Doc) bool {
	for _, r := range d.Raw {
		text := strings.TrimSpace(r.Text)
		ok := false
		for _, re := range blockIgnorable {
			if re.MatchString(text) {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return len(d.Raw) > 0
}
