package editors

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/render"
)

// person sits before an editor with a mouse and a keyboard. What it does goes
// through the dispatcher, a frame at a time, with the editor drawn between
// frames as it is on a screen.
type person struct {
	t    *testing.T
	e    *Editor
	d    *dispatch.Dispatcher
	in   *dispatch.ScriptInput
	w, h int
	img  image.Image
	// surface is the frame's backing surface, reused across frames at the
	// same size (cleared first) so repeated frames do not reallocate.
	surface *canvas.CPUSurface
}

func newPerson(t *testing.T, e *Editor, w, h int) *person {
	t.Helper()
	prevD := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	p := &person{t: t, e: e, d: dispatch.NewDispatcher(), in: dispatch.NewScriptInput(), w: w, h: h}
	dispatch.SetActiveDispatcher(p.d)
	prevIn := dispatch.SetInputSource(p.in)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	p.d.AttachDragLayer(dnd.NewController())
	clipboard.SetClipboardAPI(clipboard.NewStubClipboard())
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
	t.Cleanup(e.Close)
	p.frame()
	dispatch.SetFocus(e)
	p.frame()
	return p
}

func readMarkdown(t *testing.T, src string, w, h int) *person {
	t.Helper()
	return newPerson(t, NewEditorFromSource("e", src, MarkdownFlavor{}), w, h)
}

func (p *person) frame() {
	p.d.DispatchFrame(p.e)
	p.in.NextFrame()
	_ = p.e.Measure(render.Constraints{MaxW: p.w, MaxH: p.h})
	p.e.Layout(render.Rect{W: p.w, H: p.h})
	if p.surface == nil || p.surface.Bounds().Dx() != p.w || p.surface.Bounds().Dy() != p.h {
		p.surface = canvas.NewCPUSurface(p.w, p.h)
	} else {
		p.surface.Clear()
	}
	p.e.Draw(p.surface)
	p.img = p.surface.Image()
}

// press presses keys together and lets them go, n times.
func (p *person) press(n int, keys ...core.Key) {
	for range n {
		for _, down := range []bool{true, false} {
			for _, k := range keys {
				p.in.SetKey(k, down)
			}
			p.frame()
		}
	}
}

func (p *person) write(s string) {
	for _, r := range s {
		p.in.Type(string(r))
		p.frame()
	}
}

func (p *person) click(at render.Point, times int) {
	p.in.MoveTo(at.X, at.Y)
	p.frame()
	// Nothing is drawn between the clicks: they have to follow each other in
	// real time to count as a double click, also on a busy machine.
	for i := range 2 * times {
		p.in.SetButton(core.MouseButtonLeft, i%2 == 0)
		p.d.DispatchFrame(p.e)
		p.in.NextFrame()
	}
	p.frame()
}

func (p *person) drag(from, to render.Point) {
	p.in.MoveTo(from.X, from.Y)
	p.frame()
	p.in.SetButton(core.MouseButtonLeft, true)
	p.frame()
	p.in.MoveTo(to.X, to.Y)
	p.frame()
	p.in.SetButton(core.MouseButtonLeft, false)
	p.frame()
}

// place is a point where a click puts the caret behind the first `before` of
// the document's text.
func (p *person) place(before string) render.Point {
	p.t.Helper()
	for y := 2; y < p.h; y += 4 {
		for x := 1; x < p.w; x += 2 {
			at := render.Point{X: x, Y: y}
			pos := p.e.caretFromPoint(at)
			if !pos.IsZero() && p.textBefore(pos) == before {
				return at
			}
		}
	}
	p.t.Fatalf("no point puts the caret behind %q", before)
	return render.Point{}
}

func (p *person) textBefore(pos Position) string {
	return p.e.textIn(Range{Anchor: FirstPosition(p.e.Doc), Focus: pos})
}

func (p *person) before() string { return p.textBefore(p.e.Selection.Focus) }

func (e *Editor) textIn(r Range) string {
	was := e.Selection
	defer func() { e.Selection = was }()
	e.Selection = r
	return e.selectedText()
}

func (p *person) source(want string) {
	p.t.Helper()
	if got := p.e.Source(); got != want {
		p.t.Errorf("the file has %q, want %q", got, want)
	}
}

func (p *person) copied(want string) {
	p.t.Helper()
	if got, _ := clipboard.GetClipboard(); got != want {
		p.t.Errorf("the clipboard has %q, want %q", got, want)
	}
}

// The find bar takes what is typed in a document without pictures or tables.
func TestFindBarTakesTyping(t *testing.T) {
	p := readMarkdown(t, "Go to the pier", 500, 200)
	p.press(1, primary, core.KeyF)
	p.write("to the")
	if q, sel := p.e.find.Query, p.e.selectedText(); q != "to the" || sel != "to the" {
		t.Errorf("the bar has %q and %q is selected", q, sel)
	}
	// Its keys stay in the bar, with nothing left to delete too.
	p.press(8, core.KeyBackspace)
	p.press(2, core.KeyArrowRight)
	p.press(1, core.KeyDelete)
	p.write("pier")
	if q := p.e.find.Query; q != "pier" {
		t.Errorf("the bar has %q, want pier", q)
	}
	p.source("Go to the pier")
}

func TestEndGoesToTheEndOfTheLine(t *testing.T) {
	for _, src := range []string{"Go to", "a **bold** word"} {
		p := readMarkdown(t, src, 500, 80)
		p.press(1, core.KeyEnd)
		p.write("!")
		p.source(src + "!")
		p.press(1, core.KeyHome)
		p.write("!")
		p.source("!" + src + "!")
	}
}
