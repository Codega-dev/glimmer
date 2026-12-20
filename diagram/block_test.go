package diagram

import (
	"strings"
	"testing"
)

// blockDoc is a block diagram: a top level of columns, a, a nested block g with
// b and an anonymous block inside it, a space, and an edge to the nested block.
func blockDoc() *Doc {
	return &Doc{Kind: KindBlock, Graph: &GraphData{
		Block: &BlockSettings{Columns: 3},
		Nodes: []*Node{
			{ID: "a", Label: Text{Raw: "a"}, Block: &BlockData{Span: 2, Seq: 1}},
			{ID: "b", Label: Text{Raw: "b"}, Group: "g", Block: &BlockData{Seq: 4}},
			{ID: "space:0", Block: &BlockData{Space: true, Span: 2, Seq: 3}},
			{ID: "c", Label: Text{Raw: "c"}, Group: "block:0", Shape: ShapeBlockArrow, Block: &BlockData{Dirs: []string{"up", "x"}, Seq: 6}},
		},
		Groups: []*Group{
			{ID: "g", Role: GroupBlock, Label: Text{Raw: "G"}, Block: &BlockData{Columns: BlockColumnsAuto, Seq: 2}},
			{ID: "block:0", Parent: "g", Role: GroupBlock, Block: &BlockData{Anon: true, Seq: 5}},
		},
		Edges: []*Edge{{Key: "e0", From: "a", To: "g"}},
	}}
}

func TestBlockTree(t *testing.T) {
	tree := BlockTree(blockDoc().Graph)
	ids := func(parent string) string {
		var out []string
		for _, k := range tree[parent] {
			out = append(out, k.ID())
		}
		return strings.Join(out, " ")
	}
	// In the order of Seq: nodes and nested blocks interleave as the text does.
	if got := ids(""); got != "a g space:0" {
		t.Errorf("top level: %q", got)
	}
	if got := ids("g"); got != "b block:0" {
		t.Errorf("g: %q", got)
	}
	if got := ids("block:0"); got != "c" {
		t.Errorf("anonymous: %q", got)
	}
	// A block with no Seq goes after those that have one, in the order of the lists.
	g := blockDoc().Graph
	g.Nodes = append(g.Nodes, &Node{ID: "z", Block: &BlockData{}}, &Node{ID: "y"})
	g.Groups = append(g.Groups, &Group{ID: "x", Role: GroupBlock})
	var order []string
	for _, k := range BlockTree(g)[""] {
		order = append(order, k.ID())
	}
	if got := strings.Join(order, " "); got != "a g space:0 z y x" {
		t.Errorf("unnumbered blocks: %q", got)
	}
	// The same graph gives the same tree.
	if a, b := BlockTree(g), BlockTree(g); len(a) != len(b) || len(a[""]) != len(b[""]) {
		t.Error("the tree changes between calls")
	}
	if BlockTree(&GraphData{})[""] != nil {
		t.Error("an empty graph has blocks")
	}
}

func TestBlockSpan(t *testing.T) {
	var none *BlockData
	for _, c := range []struct {
		b    *BlockData
		want int
	}{{none, 1}, {&BlockData{}, 1}, {&BlockData{Span: 1}, 1}, {&BlockData{Span: 3}, 3}, {&BlockData{Span: -2}, 1}} {
		if got := c.b.BlockSpan(); got != c.want {
			t.Errorf("%+v: %d, want %d", c.b, got, c.want)
		}
	}
}

func TestBlockValidate(t *testing.T) {
	if err := blockDoc().Validate(); err != nil {
		t.Fatalf("a good block diagram: %v", err)
	}
	if err := (&Doc{Kind: KindBlock, Graph: &GraphData{}}).Validate(); err != nil {
		t.Errorf("empty: %v", err)
	}
	for name, mut := range map[string]func(*Doc){
		"a plain group":                  func(d *Doc) { d.Graph.Groups[0].Role = GroupPlain },
		"a negative span":                func(d *Doc) { d.Graph.Nodes[0].Block.Span = -1 },
		"columns below auto":             func(d *Doc) { d.Graph.Groups[0].Block.Columns = -2 },
		"top level columns below auto":   func(d *Doc) { d.Graph.Block.Columns = -3 },
		"a negative Seq":                 func(d *Doc) { d.Graph.Nodes[0].Block.Seq = -1 },
		"a space with a label":           func(d *Doc) { d.Graph.Nodes[2].Label.Raw = "x" },
		"a space with columns":           func(d *Doc) { d.Graph.Nodes[2].Block.Columns = 2 },
		"a node with columns":            func(d *Doc) { d.Graph.Nodes[0].Block.Columns = 2 },
		"a node that is anonymous":       func(d *Doc) { d.Graph.Nodes[0].Block.Anon = true },
		"a bad direction":                func(d *Doc) { d.Graph.Nodes[3].Block.Dirs = []string{"north"} },
		"an edge to a space":             func(d *Doc) { d.Graph.Edges[0].To = "space:0" },
		"an edge to an anonymous":        func(d *Doc) { d.Graph.Edges[0].From = "block:0" },
		"a nested block that is a space": func(d *Doc) { d.Graph.Groups[0].Block.Space = true },
		"a nested block with arrows":     func(d *Doc) { d.Graph.Groups[0].Block.Dirs = []string{"up"} },
	} {
		d := blockDoc()
		mut(d)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: Validate accepts it", name)
		}
	}
}

func TestBlockClone_Deep(t *testing.T) {
	d := blockDoc()
	c := d.Clone()
	c.Graph.Block.Columns = 9
	c.Graph.Nodes[3].Block.Dirs[0] = "down"
	c.Graph.Nodes[0].Block.Span = 9
	c.Graph.Groups[0].Block.Columns = 9
	c.Graph.Groups[0].Label.Raw = "X"
	p := 4.0
	c.Graph.Block.Padding = &p
	if d.Graph.Block.Columns != 3 || d.Graph.Nodes[3].Block.Dirs[0] != "up" || d.Graph.Nodes[0].Block.Span != 2 ||
		d.Graph.Groups[0].Block.Columns != BlockColumnsAuto || d.Graph.Groups[0].Label.Raw != "G" || d.Graph.Block.Padding != nil {
		t.Error("Clone shares block data with the original")
	}
	q := 5.0
	d.Graph.Block.Padding = &q
	c = d.Clone()
	*c.Graph.Block.Padding = 6
	if *d.Graph.Block.Padding != 5 {
		t.Error("Clone shares the padding")
	}
}
