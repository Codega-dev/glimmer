// eventdemo prints every dispatched event to stdout. Click, type, scroll, and
// hover the panel to verify the event pipeline.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/render"
)

func main() {
	root := core.NewBaseWidget("root")
	root.SetStyle(&render.Style{
		BackgroundColor: &color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff},
		Padding:         render.Box{Left: 12, Top: 12, Right: 12, Bottom: 12},
	})
	root.SetLayout(layout.NewVerticalLayout(8))

	panel := inputs.NewLabel("panel", "Click, type, scroll, hover. Events print to stdout.")
	panel.SetStyle(&render.Style{
		TextColor:       &color.RGBA{R: 0xee, G: 0xee, B: 0xee, A: 0xff},
		Padding:         render.Box{Left: 16, Top: 16, Right: 16, Bottom: 16},
		BackgroundColor: &color.RGBA{R: 0x36, G: 0x5a, B: 0xa8, A: 0xff},
		BorderRadius:    8,
	})
	panel.Focusable = true
	panel.OnMouseDown = func(e *core.MouseEvent) {
		fmt.Printf("mouse-down   pos=%v button=%d mods=%d\n", e.Pos, e.Button, e.Modifiers)
	}
	panel.OnMouseUp = func(e *core.MouseEvent) {
		fmt.Printf("mouse-up     pos=%v button=%d\n", e.Pos, e.Button)
	}
	panel.OnClick = func(e *core.MouseEvent) {
		fmt.Printf("click        pos=%v\n", e.Pos)
	}
	panel.OnDoubleClick = func(e *core.MouseEvent) {
		fmt.Printf("double-click pos=%v\n", e.Pos)
	}
	panel.OnHover = func(e *core.HoverEvent) {
		fmt.Printf("hover        entered=%v\n", e.Entered)
	}
	panel.OnWheel = func(e *core.WheelEvent) {
		fmt.Printf("wheel        dx=%.2f dy=%.2f\n", e.DX, e.DY)
	}
	panel.OnFocus = func(e *core.FocusEvent) {
		fmt.Printf("focus        gained=%v\n", e.Gained)
	}
	panel.OnKeyDown = func(e *core.KeyEvent) {
		fmt.Printf("key-down     key=%v mods=%d\n", e.Key, e.Modifiers)
	}
	panel.OnKeyUp = func(e *core.KeyEvent) {
		fmt.Printf("key-up       key=%v\n", e.Key)
	}
	panel.OnTextInput = func(r rune) {
		fmt.Printf("text-input   rune=%q\n", r)
	}
	root.AddChild(panel)

	mw := mainwindow.NewMainWindow(root)
	mw.MeasureAndLayout(640, 240)
	if err := mainwindow.NewGame(mw).Run("glimmer event demo", 640, 240); err != nil {
		log.Fatal(err)
	}
}
