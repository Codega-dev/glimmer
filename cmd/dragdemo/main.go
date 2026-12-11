// dragdemo demonstrates the M5 drag-and-drop system: a row of colored boxes
// that swap colors when one is dragged onto another. Console logs each
// drag-enter, drag-leave, and drop event.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/render"
)

const dragMime = "application/x-dragdemo-color"

type colorBox struct {
	*core.BaseWidget
	idx int
	all []*colorBox
}

func newColorBox(id string, idx int, all *[]*colorBox, c color.RGBA) *colorBox {
	bw := core.NewBaseWidget(id)
	bw.SetStyle(&render.Style{
		BackgroundColor: &c,
		BorderWidth:     2,
		BorderColor:     &color.RGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff},
		BorderRadius:    8,
	})
	bw.SetPreferredSize(120, 120)
	box := &colorBox{BaseWidget: bw, idx: idx}
	*all = append(*all, box)
	box.all = *all
	return box
}

// StartDrag (DragSource): the box ships its current color as the payload.
func (b *colorBox) StartDrag(_ render.Point) *dnd.Payload {
	st := b.Style()
	if st == nil || st.BackgroundColor == nil {
		return nil
	}
	fmt.Printf("drag-start   %s color=%v\n", b.ID(), *st.BackgroundColor)
	return &dnd.Payload{Type: dragMime, Data: *st.BackgroundColor}
}

// AcceptedTypes / OnDragEnter / OnDragOver / OnDragLeave / OnDrop (DropTarget).
func (b *colorBox) AcceptedTypes() []string { return []string{dragMime} }
func (b *colorBox) OnDragEnter(_ *core.DragEvent) {
	fmt.Printf("drag-enter   %s\n", b.ID())
}
func (b *colorBox) OnDragOver(ev *core.DragEvent) { ev.Accept = true }
func (b *colorBox) OnDragLeave(_ *core.DragEvent) {
	fmt.Printf("drag-leave   %s\n", b.ID())
}
func (b *colorBox) OnDrop(ev *core.DropEvent) bool {
	dropped, ok := ev.Payload.(color.RGBA)
	if !ok {
		return false
	}
	fmt.Printf("drop         %s ← %v\n", b.ID(), dropped)
	// Find the source box by matching the payload color and swap.
	var src *colorBox
	for _, other := range b.all {
		if other == b {
			continue
		}
		if st := other.Style(); st != nil && st.BackgroundColor != nil && *st.BackgroundColor == dropped {
			src = other
			break
		}
	}
	if src == nil {
		return false
	}
	myCol := *b.Style().BackgroundColor
	srcCol := *src.Style().BackgroundColor
	swapStyle(b.BaseWidget, srcCol)
	swapStyle(src.BaseWidget, myCol)
	return true
}

func swapStyle(w *core.BaseWidget, c color.RGBA) {
	st := w.Style()
	updated := st.CloneForWrite()
	updated.BackgroundColor = &c
	w.SetStyle(updated)
}

func main() {
	root := core.NewBaseWidget("root")
	root.SetStyle(&render.Style{
		BackgroundColor: &color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff},
		Padding:         render.Box{Left: 16, Top: 16, Right: 16, Bottom: 16},
	})
	root.SetLayout(layout.NewVerticalLayout(12))

	hint := inputs.NewLabel("hint", "Drag any colored box onto another to swap their colors.")
	hint.SetStyle(&render.Style{TextColor: &color.RGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff}})
	root.AddChild(hint)

	row := core.NewBaseWidget("row")
	row.SetLayout(layout.NewHorizontalLayout(12))
	root.AddChild(row)

	colors := []color.RGBA{
		{R: 0xd9, G: 0x57, B: 0x57, A: 0xff},
		{R: 0x4c, G: 0xb0, B: 0x68, A: 0xff},
		{R: 0x36, G: 0x5a, B: 0xa8, A: 0xff},
		{R: 0xd9, G: 0xc2, B: 0x57, A: 0xff},
		{R: 0x94, G: 0x67, B: 0xd9, A: 0xff},
	}
	var all []*colorBox
	for i, c := range colors {
		box := newColorBox(fmt.Sprintf("box%d", i+1), i, &all, c)
		row.AddChild(box)
	}

	mw := mainwindow.NewMainWindow(root)
	mw.MeasureAndLayout(720, 220)
	if err := mainwindow.NewGame(mw).Run("glimmer drag demo", 720, 220); err != nil {
		log.Fatal(err)
	}
}
