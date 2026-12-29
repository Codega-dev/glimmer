package editors

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func dropEditor(t *testing.T, src string) *Editor {
	t.Helper()
	e := newExploratoryEditor(t, src)
	e.Drop = DropSource{Types: []string{"test/page"}, Source: func(p any) string {
		name, _ := p.(string)
		if name == "" {
			return ""
		}
		return "[" + name + "](/" + strings.ToLower(name) + "/)"
	}}
	return e
}

// caretPoint is where the caret stands on the screen.
func caretPoint(t *testing.T, e *Editor, mark string) render.Point {
	t.Helper()
	caretAfter(t, e, mark)
	want := e.Selection.Focus
	b := e.Bounds()
	for y := b.Y; y < b.Y+b.H; y += 4 {
		for x := b.X; x < b.X+b.W; x += 2 {
			if e.dropPosition(render.Point{X: x, Y: y}) == want {
				return render.Point{X: x, Y: y}
			}
		}
	}
	t.Fatalf("no point is at %q", mark)
	return render.Point{}
}

func TestDrop_LinkAtThePointer(t *testing.T) {
	e := dropEditor(t, "first line\n\nsee  here")
	at := caretPoint(t, e, "see ")
	caretAfter(t, e, "first")
	was := e.Selection

	over := &core.DragEvent{Pos: at, PayloadType: "test/page", Payload: "Setup"}
	e.OnDragOver(over)
	if !over.Accept || e.Selection == was {
		t.Fatal("the drag shows no place")
	}
	e.OnDragLeave(over)
	if e.Selection != was {
		t.Error("a drag that left moved the caret")
	}
	e.OnDragOver(over)
	if !e.OnDrop(&core.DropEvent{Pos: at, PayloadType: "test/page", Payload: "Setup"}) {
		t.Fatal("the drop was refused")
	}
	typeRunes(e, "!")
	if got := strings.TrimSpace(e.Source()); got != "first line\n\nsee [Setup](/setup/)! here" {
		t.Errorf("source %q", got)
	}
	e.Undo()
	e.Undo()
	if e.IsDirty() {
		t.Errorf("after undo %q", e.Source())
	}
}

func TestDrop_Refused(t *testing.T) {
	e := dropEditor(t, "text")
	over := &core.DragEvent{Pos: render.Point{X: 5, Y: 5}, Payload: ""}
	e.OnDragOver(over)
	if over.Accept {
		t.Error("a payload without a source is taken")
	}
	e.SetEditable(false)
	if len(e.AcceptedTypes()) != 0 || e.OnDrop(&core.DropEvent{Pos: over.Pos, Payload: "Setup"}) || e.IsDirty() {
		t.Error("a read-only editor takes drops")
	}
}
