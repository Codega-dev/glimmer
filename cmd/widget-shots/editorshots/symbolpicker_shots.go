package editorshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/editors"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// symbolPickerShots are the emoji and icon picker as it opens under its toolbar
// button: an emoji group, the theme's icons in a colour, a search, and the same
// icons on a phone.
func symbolPickerShots() []Shot {
	icons := func(p *editors.SymbolPicker) {
		p.OpenTab("Icons")
		p.SetColor("info")
	}
	return []Shot{
		shotSymbolPicker("symbol-picker-emoji", 490, 480, false,
			"The emoji and icon picker as it opens: the first emoji group",
			"Under a small face button a panel: a field labelled \"Search emoji\", a strip of nine tabs each headed by an emoji, and a tab \"Icons\" after them, with the first one underlined, and four rows of emoji over their small grey names, long ones cut with an ellipsis. No row of colours.",
			func(*editors.SymbolPicker) {}),
		shotSymbolPicker("symbol-picker-icons", 490, 480, false,
			"The icon tab with a colour chosen: every preview is drawn in it",
			"The field is labelled \"Search icons\", the \"Icons\" tab is underlined, four rows of icons are drawn in the theme's info blue over their names, and below them are two rows of colour swatches, the third one outlined as the chosen one.",
			icons),
		shotSymbolPicker("symbol-picker-search", 490, 480, false,
			"A search on an emoji tab: matches of every group, the first highlighted",
			"The field holds \"red\"; the grid shows emoji of several groups whose names hold it, the red heart first and highlighted in grey, a red apple among them.",
			func(p *editors.SymbolPicker) { p.SetSearch("red") }),
		shotSymbolPicker("symbol-picker-phone", 336, 480, true,
			"The icon tab on a narrow screen: the panel is as wide as the screen, with fewer columns",
			"The panel is as wide as the canvas allows; the strip is panned to its end, with the \"Icons\" tab underlined; the grid has four columns and nothing is cut at the right edge; the colours wrap to two rows.",
			icons),
	}
}

// symbolPickerScene is a button with the picker's popover under it, on a canvas
// that stands for the screen.
type symbolPickerScene struct {
	*core.BaseWidget
	button *inputs.Button
	pop    *inputs.Popover
	phone  *editors.SymbolPicker // drawn in pop's place, as wide as the scene
	w, h   int
}

func (s *symbolPickerScene) Measure(render.Constraints) render.Size {
	return render.Size{W: s.w, H: s.h}
}

func (s *symbolPickerScene) Layout(r render.Rect) {
	s.SetBounds(r)
	size := s.button.Measure(render.Constraints{})
	s.button.Layout(render.Rect{X: r.X, Y: r.Y, W: size.W, H: size.H})
	if s.phone != nil {
		top := r.Y + size.H
		s.phone.Layout(render.Rect{X: r.X, Y: top, W: r.W, H: min(s.phone.Measure(render.Constraints{MaxW: r.W}).H, r.Bottom()-top)})
	}
}

func (s *symbolPickerScene) Draw(screen canvas.Surface) {
	s.button.Draw(screen)
	if s.phone != nil {
		b := s.phone.Bounds()
		inputs.DrawDropdownChrome(screen, b, theme.Active().Tokens.Space(2))
		s.phone.Draw(screen)
		return
	}
	s.pop.Draw(screen)
}

func shotSymbolPicker(name string, w, h int, phone bool, desc, expect string, set func(*editors.SymbolPicker)) Shot {
	return Shot{
		Name: name, W: w, H: h, Desc: desc, Expect: expect,
		Make: func() core.Widget {
			b := inputs.NewButton("symbol-shot-button", "")
			catalog.ApplyVariant(b, "Button", "Icon")
			b.SetIconName("face")
			p := editors.NewSymbolPicker("symbol-shot")
			set(p)
			s := &symbolPickerScene{BaseWidget: core.NewBaseWidget(name + "-scene"), button: b,
				pop: inputs.NewPopover("symbol-shot-popover", b, p), w: w - 2*shotInset, h: h - 2*shotInset}
			s.SetSelf(s)
			if phone {
				s.phone = p
			}
			return s
		},
	}
}
