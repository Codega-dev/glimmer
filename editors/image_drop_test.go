package editors

import (
	"errors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

var errDropTest = errors.New("boom")

func dropPointOverBlock(e *Editor, idx int) render.Point {
	blocks := e.Doc.Children()
	if idx < 0 || idx >= len(blocks) {
		return render.Point{X: e.Bounds().X + 4, Y: e.Bounds().Y + 4}
	}
	for _, leaf := range LeavesInOrder(blocks[idx]) {
		if lo, ok := e.layoutCache[leaf.NodeID()]; ok {
			return render.Point{X: e.Bounds().X + lo.Origin.X + 2, Y: e.Bounds().Y + lo.Origin.Y + 2}
		}
	}
	return render.Point{X: e.Bounds().X + 4, Y: e.Bounds().Y + 4}
}

func TestDropImageInsertsAfterBlockUnderPointer(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		return "stored-1.png", nil
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})

	ev := &core.FileDropEvent{
		Pos:   dropPointOverBlock(e, 1),
		Files: []core.DroppedFile{{Name: "x.png", Data: []byte("PNG")}},
	}
	e.DropFiles(ev)

	if !ev.Handled {
		t.Fatal("drop should be handled")
	}
	if got := e.Source(); got != "a\n\nb\n\n![](stored-1.png)" {
		t.Fatalf("Source = %q", got)
	}
}

func TestDropSeveralImagesKeepsOrderOneUndo(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		if string(data) == "PNG1" {
			return "stored-1.png", nil
		}
		return "stored-2.png", nil
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})

	ev := &core.FileDropEvent{
		Pos: dropPointOverBlock(e, 1),
		Files: []core.DroppedFile{
			{Name: "x.png", Data: []byte("PNG1")},
			{Name: "y.png", Data: []byte("PNG2")},
		},
	}
	e.DropFiles(ev)

	if !ev.Handled {
		t.Fatal("drop should be handled")
	}
	if got := e.Source(); got != "a\n\nb\n\n![](stored-1.png)\n\n![](stored-2.png)" {
		t.Fatalf("Source = %q", got)
	}
	if !e.Undo() {
		t.Fatal("Undo should succeed")
	}
	if got := e.Source(); got != "a\n\nb" {
		t.Fatalf("after Undo Source = %q", got)
	}
}

func TestDropNonImageIsNotHandled(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		return "stored.png", nil
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})

	ev := &core.FileDropEvent{
		Pos:   dropPointOverBlock(e, 1),
		Files: []core.DroppedFile{{Name: "notes.txt", Data: []byte("text")}},
	}
	e.DropFiles(ev)

	if ev.Handled {
		t.Fatal("non-image drop should not be handled")
	}
	if got := e.Source(); got != "a\n\nb" {
		t.Fatalf("Source = %q", got)
	}
}

func TestDropOnReadOnlyIsNotHandled(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(false)
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		return "stored.png", nil
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})

	ev := &core.FileDropEvent{
		Pos:   dropPointOverBlock(e, 1),
		Files: []core.DroppedFile{{Name: "x.png", Data: []byte("PNG")}},
	}
	e.DropFiles(ev)

	if ev.Handled {
		t.Fatal("read-only drop should not be handled")
	}
	if got := e.Source(); got != "a\n\nb" {
		t.Fatalf("Source = %q", got)
	}
}

func TestDropSkipsFileWithError(t *testing.T) {
	e := NewEditorFromSource("e", "a\n\nb", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	e.OnInsertImage = func(data []byte, ext string) (string, error) {
		return "stored.png", nil
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})

	ev := &core.FileDropEvent{
		Pos: dropPointOverBlock(e, 1),
		Files: []core.DroppedFile{
			{Name: "bad.png", Data: []byte("PNG"), Err: errDropTest},
			{Name: "good.png", Data: []byte("PNG2")},
		},
	}
	e.DropFiles(ev)

	if !ev.Handled {
		t.Fatal("drop with a usable image should be handled")
	}
	if got := e.Source(); got != "a\n\nb\n\n![](stored.png)" {
		t.Fatalf("Source = %q", got)
	}
}
