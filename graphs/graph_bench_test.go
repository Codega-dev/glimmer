package graphs

import (
	"fmt"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// BenchmarkGraphRepaintUnchanged measures a graph Draw when nothing changed —
// the steady state of a graph sharing a page with other widgets.
func BenchmarkGraphRepaintUnchanged(b *testing.B) {
	g := NewGraph("g")
	const n = 12
	for i := 0; i < n; i++ {
		if err := g.AddNode(graphMakeNode(fmt.Sprintf("n%d", i), (i%4)*150, (i/4)*110, 110, 60)); err != nil {
			b.Fatal(err)
		}
	}
	for i := 1; i < n; i++ {
		if err := g.AddEdge(&GraphEdge{
			EdgeID: fmt.Sprintf("e%d", i),
			FromID: fmt.Sprintf("n%d", i-1),
			ToID:   fmt.Sprintf("n%d", i),
			Style:  EdgeOrthogonal,
			Label:  fmt.Sprintf("link %d", i),
		}); err != nil {
			b.Fatal(err)
		}
	}
	g.Layout(render.Rect{W: 800, H: 500})
	screen := canvas.NewCPUSurface(800, 500)
	g.Draw(screen) // warm the caches
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		g.Draw(screen)
	}
}
