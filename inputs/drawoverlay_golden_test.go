package inputs_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/internal/typesetting"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// overlayGoldenStrokes is the shared fixture: a pen scribble (mark 1,
// selected), an arrow (mark 2) and a resolved box (mark 3).
func overlayGoldenStrokes() []inputs.Stroke {
	return []inputs.Stroke{
		{Mark: 1, Tool: inputs.ToolPen, Points: []inputs.Point{
			{X: .08, Y: .52}, {X: .16, Y: .40}, {X: .26, Y: .56}, {X: .36, Y: .38}, {X: .44, Y: .52}}},
		{Mark: 2, Tool: inputs.ToolArrow, Points: []inputs.Point{{X: .90, Y: .36}, {X: .62, Y: .62}}},
		{Mark: 3, Tool: inputs.ToolBox, Resolved: true, Points: []inputs.Point{{X: .12, Y: .68}, {X: .52, Y: .94}}},
	}
}

// gradientImage is a deterministic 4:3 test picture.
func gradientImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 160, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 160; x++ {
			img.SetRGBA(x, y, color.RGBA{R: uint8(60 + x), G: uint8(90 + y), B: 0xb0, A: 0xff})
		}
	}
	return img
}

// widgetTree is a small live tree: a heading over a button.
func widgetTree() core.Widget {
	root := inputs.NewContainer("tree")
	root.SetLayout(layout.NewVerticalLayout(8))
	root.AddChild(inputs.NewLabel("tree-title", "Alternative B"))
	btn := inputs.NewButton("tree-btn", "Pick")
	btn.SetVariant(theme.ButtonFilled)
	root.AddChild(btn)
	return root
}

func TestDrawOverlay_Goldens(t *testing.T) {
	overlayTheme(t)
	contents := map[string]func() core.Widget{
		"image": func() core.Widget { return inputs.NewImage("img", gradientImage()) },
		"tree":  widgetTree,
	}
	variants := map[string]inputs.DrawOverlayVariant{
		"overlay":  inputs.DrawOverlayOverlay,
		"readonly": inputs.DrawOverlayReadOnly,
	}
	for cname, mk := range contents {
		for vname, v := range variants {
			t.Run(vname+"_"+cname, func(t *testing.T) {
				d := inputs.NewDrawOverlay("ov")
				d.SetVariant(v)
				d.SetContent(mk())
				d.SetStrokes(overlayGoldenStrokes())
				d.SelectMark(1)
				d.Layout(render.Rect{X: 0, Y: 0, W: ovW, H: ovH})
				surf := canvas.NewCPUSurface(ovW, ovH)
				surf.FillRect(image.Rect(0, 0, ovW, ovH), theme.Active().Tokens.SurfaceDim)
				d.Draw(surf)
				// The tree carries text, so its picture is one golden per
				// go-text/typesetting release: the unsuffixed file is the BASE
				// golden (v0.3.0) and is kept as it was; "_ts035" is what
				// v0.3.5 draws (internal/typesetting, docs/kb/ebiten-upgrade.md).
				golden := "testdata/drawoverlay_" + vname + "_" + cname
				if cname == "tree" {
					golden += typesetting.Pick(map[string]string{"v0.3.0": "", "v0.3.5": "_ts035"})
				}
				testutil.AssertGoldenPNG(t, surf.Image(), golden+".png")
			})
		}
	}
}
