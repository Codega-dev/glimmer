package buttonshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// IconTooltipName is the scene of an Icon-variant button showing the tooltip
// it hosts from its own Tooltip field. It is registered beside All() rather
// than in it: the hover text paints on the overlay layer, so the scene needs
// a host with DrawOverlay, not a bare *inputs.Button.
const IconTooltipName = "button-icon-tooltip"

// iconTooltipScene lays out an icon button near the top and forces its hosted
// tooltip open, the way the tooltipshots scenes force theirs, so the PNG shows
// the chip the button declares.
//
// **invariant:** the tooltip painted is the button's own hosted one (found
// among its children), never a second tooltip attached by the scene.
type iconTooltipScene struct {
	*core.BaseWidget
	btn *inputs.Button
	tip *inputs.ToolTip
}

// NewIconTooltipScene builds the button-icon-tooltip scene: an Icon-variant
// "undo" button with no label and Tooltip "Undo", its tooltip shown.
func NewIconTooltipScene() core.Widget {
	b := inputs.NewButton("undo", "")
	catalog.ApplyVariant(b, "Button", "Icon")
	b.SetStartIcon(theme.IconUndo)
	b.SetTooltip("Undo")
	s := &iconTooltipScene{BaseWidget: core.NewBaseWidget("scene"), btn: b}
	for _, c := range b.Children() {
		if tt, ok := c.(*inputs.ToolTip); ok {
			s.tip = tt
		}
	}
	return s
}

// Measure claims the registered canvas less the harness's 8px inset, like
// the tooltipshots scenes' fixed size.
func (s *iconTooltipScene) Measure(_ render.Constraints) render.Size {
	return render.Size{W: 304, H: 74}
}

func (s *iconTooltipScene) Layout(r render.Rect) {
	s.SetBounds(r)
	sz := s.btn.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	top := theme.Active().Tokens.Space(2)
	s.btn.Layout(render.Rect{X: r.X + (r.W-sz.W)/2, Y: r.Y + top, W: sz.W, H: sz.H})
	if s.tip != nil {
		s.tip.Open() // (re)position against the now-laid-out button
	}
}

func (s *iconTooltipScene) Draw(screen canvas.Surface) { s.btn.Draw(screen) }

// DrawOverlay paints the open tooltip; the headless harness calls it after
// the main tree.
func (s *iconTooltipScene) DrawOverlay(screen canvas.Surface) {
	if s.tip != nil {
		s.tip.DrawOverlay(screen)
	}
}
