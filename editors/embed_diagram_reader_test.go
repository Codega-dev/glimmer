package editors

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/render"
)

// readerSample is a diagram of a kind the Mermaid codec reads: the first of
// that kind's corpus, which is Mermaid's own first example of it.
func readerSample(t *testing.T, kind diagram.Kind) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "diagram", "mermaid", "testdata", "corpus", "mermaid-12.4.1", string(kind), "001.mmd"))
	if err != nil {
		t.Fatalf("the codec reads %s and its corpus has no sample: %v", kind, err)
	}
	return strings.TrimRight(string(b), "\n")
}

// A kind the codec reads and the view cannot draw yet is shown as its source
// under the note that says so, kept as written, with no widget (so a Word
// export keeps the source alone); one the view draws is a widget.
func TestDiagramEmbed_ReadKindWithNoDrawingShowsSource(t *testing.T) {
	diagramTheme(t)
	codec, ok := diagram.Lookup("mermaid")
	if !ok {
		t.Fatal("the Mermaid codec is not registered")
	}
	undrawn := 0
	for _, kind := range codec.Capabilities().Kinds {
		body := readerSample(t, kind)
		if got := mermaid.Parse(body).Kind; got != kind {
			t.Fatalf("sample of %s reads as %s", kind, got)
		}
		e := buildDiagramFenceEmbed("mermaid", body, nil).(*diagramEmbed)
		if e.Body() != body {
			t.Errorf("%s: Body %q", kind, e.Body())
		}
		if view.Draws(kind) {
			if e.Widget() == nil || e.code != nil {
				t.Errorf("%s: a drawn kind must be a widget", kind)
			}
			continue
		}
		undrawn++
		if e.Widget() != nil {
			t.Errorf("%s: a kind with no drawing must have no widget", kind)
		}
		kw, _ := mermaid.Header(body)
		if !strings.Contains(e.note, kw+" diagrams aren't drawn yet") || !strings.Contains(e.note, "kept as written") {
			t.Errorf("%s: note %q", kind, e.note)
		}
		if e.code == nil || e.code.CodeText() != body {
			t.Errorf("%s: source not kept: %+v", kind, e.code)
		}
		sz := e.Measure()
		if sz.W <= 0 || sz.H <= e.code.Measure(render.Constraints{}, nil).H {
			t.Errorf("%s: Measure %+v must hold the note over the source", kind, sz)
		}
		surf := canvas.NewCPUSurface(sz.W+20, sz.H+20)
		e.Paint(surf, render.Point{X: 10, Y: 10})
		if !inkIn(surf.Image(), image.Rect(10, 10, 10+sz.W, 10+sz.H/3)) {
			t.Errorf("%s: the note was not painted", kind)
		}
		// Through an editor the document still serialises byte for byte.
		src := "intro\n\n```mermaid\n" + body + "\n```\n\nend"
		doc := MarkdownFlavor{}.Parse(src)
		if got := (MarkdownFlavor{}).Serialize(doc); got != src {
			t.Errorf("%s: round-trip got %q", kind, got)
		}
	}
	t.Logf("%d kinds read and not drawn", undrawn)
}
