package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// listMarkers walks blocks the way ListNode.Paint hands its context down and
// returns the marker of every ordered item, in document order.
func listMarkers(blocks []Node, ctx *RenderCtx) []string {
	var out []string
	for _, b := range blocks {
		switch v := b.(type) {
		case *ListNode:
			inner := v.itemsCtx(ctx, 300)
			for i, it := range v.Children() {
				if v.Ordered() {
					out = append(out, v.markerAt(i, ctx.listDepthOf()))
				}
				out = append(out, listMarkers(it.Children(), inner)...)
			}
		}
	}
	return out
}

func TestOrderedListLetters(t *testing.T) {
	fl := MarkdownFlavor{}
	ctx := &RenderCtx{Flavor: fl, MaxW: 300}

	t.Run("three depths, then again", func(t *testing.T) {
		src := "1. one\n   1. a\n      1. i\n         1. again\n"
		got := strings.Join(listMarkers(fl.Parse(src).Children(), ctx), " ")
		if want := "1. A. i. 1."; got != want {
			t.Errorf("markers = %q, want %q", got, want)
		}
	})

	t.Run("start other than 1", func(t *testing.T) {
		src := "5. five\n\n   3. three\n\n      4. four"
		got := strings.Join(listMarkers(fl.Parse(src).Children(), ctx), " ")
		if want := "5. C. iv."; got != want {
			t.Errorf("markers = %q, want %q", got, want)
		}
	})

	t.Run("28 items go on with AA", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("1. top\n")
		for i := 1; i <= 28; i++ {
			b.WriteString("   1. x\n")
		}
		list := fl.Parse(b.String()).Children()[0].(*ListNode)
		inner := list.Children()[0].Children()[1].(*ListNode)
		if n := len(inner.Children()); n != 28 {
			t.Fatalf("second depth holds %d items, want 28", n)
		}
		for i, want := range map[int]string{0: "A.", 25: "Z.", 26: "AA.", 27: "AB."} {
			if got := inner.markerAt(i, 1); got != want {
				t.Errorf("item %d = %q, want %q", i, got, want)
			}
		}
		if wide, narrow := inner.gutter(&RenderCtx{Flavor: fl, listDepth: 1}), themedListIndent(); wide < narrow {
			t.Errorf("gutter %d is under the theme's indent %d", wide, narrow)
		}
		w := render.MeasureRichText("AB.", inner.markerAttr(ctx))
		if g := inner.gutter(&RenderCtx{Flavor: fl, listDepth: 1}); g <= w {
			t.Errorf("gutter %d does not hold the widest marker (%d px)", g, w)
		}
	})

	t.Run("a bullet list in between does not count", func(t *testing.T) {
		src := "1. one\n   - bullet\n     1. inside\n"
		got := strings.Join(listMarkers(fl.Parse(src).Children(), ctx), " ")
		if want := "1. A."; got != want {
			t.Errorf("markers = %q, want %q", got, want)
		}
	})

	t.Run("paper lays the same markers out", func(t *testing.T) {
		src := "1. one\n   1. a\n      1. i\n"
		blocks := fl.Parse(src).Children()
		list := blocks[0].(*ListNode)
		ready := readyForPaper(list.Clone(), 400, fl, CalloutLabels{}, 0).(*ListNode)
		inner := ready.Children()[0].Children()[1].(*ListNode)
		pc := &RenderCtx{Flavor: fl, Print: true, listDepth: 1}
		if inner.gutter(pc) < themedListIndent() {
			t.Errorf("paper gutter under the theme indent")
		}
	})

	t.Run("the source is written back unchanged", func(t *testing.T) {
		for _, src := range []string{
			"1. one\n   1. a\n      1. i",
			"5. five\n\n   3. three\n\n      4. four",
			"1. one\n   - bullet\n     1. inside",
		} {
			if got := fl.Serialize(fl.Parse(src)); got != src {
				t.Errorf("round trip changed %q into %q", src, got)
			}
		}
	})
}
