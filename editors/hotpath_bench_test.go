package editors

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// BenchmarkEditorChildren is one Editor.Children call — made by every Draw and
// every hit-test — on a laid-out, painted 200-block document holding 10
// checkbox embeds.
func BenchmarkEditorChildren(b *testing.B) {
	e := NewEditor("e", PlainTextFlavor{})
	e.SetEditable(false) // present mode: every interactive embed is exposed
	doc := NewDocNode()
	for i := 0; i < 200; i++ {
		p := NewParagraphNode()
		if i%20 == 0 {
			p.AppendChild(NewEmbedNode(NewCheckboxEmbedRenderer()))
		}
		p.AppendChild(NewTextRunNode("block " + strconv.Itoa(i) + " of the benchmark document"))
		doc.AppendChild(p)
	}
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{W: 800, H: 600})
	e.Draw(canvas.NewCPUSurface(800, 600))
	if len(e.embedBounds) == 0 {
		b.Fatal("no embed painted")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = e.Children()
	}
}
