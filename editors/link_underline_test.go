package editors

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ruled reports whether a line runs through the whole of r: an underline, which
// no row of glyphs is.
func ruled(img image.Image, r render.Rect) bool {
	paper := img.At(r.X-1, r.Y)
	for y := r.Y; y < r.Bottom(); y++ {
		n := 0
		for x := r.X + 1; x < r.X+r.W-1; x++ {
			if img.At(x, y) != paper {
				n++
			}
		}
		if n >= r.W-3 {
			return true
		}
	}
	return false
}

// underlineOnHover has the active theme underline only the pointed link, or all.
func underlineOnHover(on bool) {
	th := *theme.Active()
	th.Editor.LinkUnderlineOnHover = on
	theme.SetTheme(&th)
}

func (p *person) point(at render.Point) {
	p.in.MoveTo(at.X, at.Y)
	p.frame()
	p.frame()
}

func TestLinkUnderlineOnHover(t *testing.T) {
	shapeTheme(t, render.ShapeInherit)
	const src = "See [the office](office.md) or [the harbour](harbour.md).\n\nAsk [the office](office.md) again."
	e := NewEditorFromSource("e", src, MarkdownFlavor{})
	e.SetEditable(false)
	p := newPerson(t, e, 600, 400)
	want := func(when string, on ...bool) {
		t.Helper()
		if len(e.linkRegions) != len(on) {
			t.Fatalf("%s: %d links drawn, want %d", when, len(e.linkRegions), len(on))
		}
		for i, l := range e.linkRegions {
			if got := ruled(p.img, l.rect); got != on[i] {
				t.Errorf("%s: link %d underlined is %v, want %v", when, i, got, on[i])
			}
		}
	}
	want("by default", true, true, true)
	underlineOnHover(true)
	e.Repaint()
	p.frame()
	want("at rest", false, false, false)
	for i := range 3 {
		on := make([]bool, 3)
		on[i] = true
		p.point(p.middle(e.linkRegions[i].rect))
		want("on a link", on...)
	}
	p.point(render.Point{X: 590, Y: 390})
	want("beside the links", false, false, false)
	underlineOnHover(false)
	e.Repaint()
	p.frame()
	want("with the setting off again", true, true, true)
}

func TestLinkUnderlineOnHoverInATable(t *testing.T) {
	shapeTheme(t, render.ShapeInherit)
	underlineOnHover(true)
	p := readMarkdown(t, mooringTable, 700, 400)
	marks := func() (one, two bool) {
		c := p.cellAt(1, 1)
		at := func(n int) render.Rect {
			r := c.links[n].rect
			return render.Rect{X: c.Bounds().X + r.X, Y: c.Bounds().Y + r.Y + r.H/2, W: r.W, H: r.H / 2}
		}
		return ruled(p.img, at(0)), ruled(p.img, at(1))
	}
	if one, two := marks(); one || two {
		t.Errorf("at rest: underlined %v, %v", one, two)
	}
	p.point(p.linkIn(p.cellAt(1, 1), 1))
	if one, two := marks(); one || !two {
		t.Errorf("on the second link: underlined %v, %v, want only the second", one, two)
	}
}

// Paper has no pointer, so its links are always underlined.
func TestLinkUnderlineOnHoverLeavesPaperAlone(t *testing.T) {
	shapeTheme(t, render.ShapeInherit)
	underlineOnHover(true)
	par := MarkdownFlavor{}.Parse("[the office](office.md)").Children()[0]
	for _, print := range []bool{false, true} {
		var link render.Rect
		s := canvas.NewCPUSurface(300, 60)
		par.Paint(s, render.Point{X: 10, Y: 10}, &RenderCtx{
			Theme: theme.Active(), Flavor: MarkdownFlavor{}, MaxW: 280, Print: print,
			OnPaintLinkRun: func(_ string, r render.Rect) { link = r },
		})
		if got := ruled(s.Image(), link); got != print {
			t.Errorf("print %v: underlined is %v", print, got)
		}
	}
}
