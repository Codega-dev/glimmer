package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestMarkdownTable_ParseProducesTableEmbed(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("| A | B |\n| --- | --- |\n| 1 | 2 |")

	blocks := doc.Children()
	if len(blocks) != 1 {
		t.Fatalf("doc blocks: got %d, want 1", len(blocks))
	}
	leaves := blocks[0].Children()
	if len(leaves) != 1 {
		t.Fatalf("table block leaves: got %d, want 1 (the embed)", len(leaves))
	}
	eb, ok := leaves[0].(*EmbedNode)
	if !ok {
		t.Fatalf("table block leaf is %T, want *EmbedNode", leaves[0])
	}
	if eb.Kind() != "table" {
		t.Errorf("embed kind: got %q, want table", eb.Kind())
	}
	if _, ok := eb.Renderer.(FocusableEmbed); !ok {
		t.Error("a parsed table embed must be a FocusableEmbed")
	}
}

func TestMarkdownTable_RoundTripWithAlignments(t *testing.T) {
	src := "| Name | Score | Note |\n" +
		"| --- | ---: | :---: |\n" +
		"| alice | 30 | ok |\n" +
		"| bob | 25 | fine |"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != src {
		t.Errorf("round-trip mismatch:\n in:  %q\n out: %q", src, got)
	}
}

func TestMarkdownTable_LeftDelimiterNormalises(t *testing.T) {
	// A ":---" (explicit left) delimiter normalises to a bare "---" —
	// GFM renders both left-aligned, and the parser maps both to
	// inputs.ColumnAlignLeft (never Auto). The data round-trips; the
	// delimiter spelling is canonicalised.
	src := "| A |\n| :--- |\n| x |"
	want := "| A |\n| --- |\n| x |"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != want {
		t.Errorf("left-delimiter normalisation:\n got:  %q\n want: %q", got, want)
	}
}

func TestMarkdownTable_RoundTripWithSurroundingText(t *testing.T) {
	src := "before\n\n| A | B |\n| --- | --- |\n| 1 | 2 |\n\nafter"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != src {
		t.Errorf("round-trip with surrounding text:\n in:  %q\n out: %q", src, got)
	}
}

func TestMarkdownTable_EmptyCellsRoundTrip(t *testing.T) {
	src := "| A | B |\n| --- | --- |\n|  |  |"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != src {
		t.Errorf("empty-cell round-trip:\n in:  %q\n out: %q", src, got)
	}
}

func TestMarkdownTable_CellMarksRoundTrip(t *testing.T) {
	// Marks inside cells survive parse→serialize: the cell keeps its
	// markdown source, not just its plain text.
	src := "| Name | Note |\n" +
		"| --- | --- |\n" +
		"| **bold** and *italic* | `code` and ~~strike~~ |"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != src {
		t.Errorf("cell-marks round-trip:\n in:  %q\n out: %q", src, got)
	}
	assertStable(t, src)
}

func TestMarkdownTable_MarkedHeaderAndLinkRoundTrip(t *testing.T) {
	src := "| **H** | [t](https://x.test) |\n" +
		"| --- | --- |\n" +
		"| ![alt](i.png) | plain |"
	got := MarkdownFlavor{}.Serialize(MarkdownFlavor{}.Parse(src))
	if got != src {
		t.Errorf("header/link/image cell round-trip:\n in:  %q\n out: %q", src, got)
	}
	assertStable(t, src)
}

func TestMarkdownTable_EditedCellKeepsUntouchedCellsMarks(t *testing.T) {
	// An edit replaces the touched cell's source with the edit text;
	// cells the user never touched keep their markdown bytes.
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("| A | B |\n| --- | --- |\n| **keep** | plain |")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))

	eb := doc.Children()[0].Children()[0].(*EmbedNode)
	r := eb.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires OnCommit + lays out the table

	commitCell(r, 0, 1, "changed")

	want := "| A | B |\n| --- | --- |\n| **keep** | changed |"
	if got := e.Source(); got != want {
		t.Errorf("edited table Source():\n got:  %q\n want: %q", got, want)
	}
}

func TestMarkdownTable_EditedCellKeepsItsMarks(t *testing.T) {
	// An edit replaces the cell's source with the edit text — markup the
	// edit carries is written back as-is.
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("| A | B |\n| --- | --- |\n| 1 | 2 |")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))

	eb := doc.Children()[0].Children()[0].(*EmbedNode)
	r := eb.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires OnCommit + lays out the table

	commitCell(r, 0, 1, "**x** y")

	want := "| A | B |\n| --- | --- |\n| 1 | **x** y |"
	if got := e.Source(); got != want {
		t.Errorf("edited cell Source():\n got:  %q\n want: %q", got, want)
	}
}

func TestMarkdownTable_EditedTableSerializesTheEdit(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("| A | B |\n| --- | --- |\n| 1 | 2 |")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	e.Draw(core.NewOffscreenSurface(600, 400))

	eb := doc.Children()[0].Children()[0].(*EmbedNode)
	r := eb.Renderer.(*tableEmbedRenderer)
	_ = e.Children() // wires OnCommit + lays out the table

	commitCell(r, 0, 0, "Z")

	want := "| A | B |\n| --- | --- |\n| Z | 2 |"
	if got := e.Source(); got != want {
		t.Errorf("edited table Source():\n got:  %q\n want: %q", got, want)
	}
}

func TestMarkdownTable_InsertTableBlockIsSerializable(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("hello")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Selection = collapsedAt(doc.Children()[0].Children()[0].NodeID(), 0)

	e.InsertTableBlock()

	want := "hello\n\n" +
		"| Column 1 | Column 2 |\n" +
		"| --- | --- |\n" +
		"|  |  |"
	if got := e.Source(); got != want {
		t.Errorf("InsertTableBlock Source():\n got:  %q\n want: %q", got, want)
	}
}
