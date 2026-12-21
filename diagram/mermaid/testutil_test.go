package mermaid

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// mustParse parses src and holds the document to the invariants every parse
// owes: a gap-free source map, a lossless Write, a valid model.
func mustParse(t *testing.T, src string) *diagram.Doc {
	t.Helper()
	d := Parse(src)
	if err := d.Source.Check(); err != nil {
		t.Fatalf("source map of %q: %v", src, err)
	}
	if got := (codec{}).Write(d); got != src {
		t.Fatalf("Write(Parse(%q)) = %q", src, got)
	}
	if err := d.Validate(); err != nil {
		t.Fatalf("Validate of %q: %v", src, err)
	}
	return d
}

func nodeOf(t *testing.T, d *diagram.Doc, id string) *diagram.Node {
	t.Helper()
	for _, n := range d.Graph.Nodes {
		if n.ID == id {
			return n
		}
	}
	t.Fatalf("no node %q in %v", id, nodeIDs(d))
	return nil
}

func groupOf(t *testing.T, d *diagram.Doc, id string) *diagram.Group {
	t.Helper()
	for _, g := range d.Graph.Groups {
		if g.ID == id {
			return g
		}
	}
	t.Fatalf("no group %q", id)
	return nil
}

func nodeIDs(d *diagram.Doc) []string {
	var out []string
	for _, n := range d.Graph.Nodes {
		out = append(out, n.ID)
	}
	return out
}

func edgePairs(d *diagram.Doc) string {
	var out []string
	for _, e := range d.Graph.Edges {
		out = append(out, e.From+">"+e.To)
	}
	return strings.Join(out, " ")
}

// stmtTexts returns kind:text for every statement of the source map.
func stmtTexts(d *diagram.Doc) []string {
	var out []string
	for _, st := range d.Source.Stmts {
		out = append(out, st.Kind+":"+d.Source.Text[st.Start:st.End])
	}
	return out
}

func rawTexts(d *diagram.Doc) []string {
	var out []string
	for _, r := range d.Raw {
		out = append(out, r.Text)
	}
	return out
}
