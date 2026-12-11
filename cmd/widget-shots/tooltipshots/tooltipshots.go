// Package tooltipshots provides ToolTip (M3 plain + rich) widget shot
// factories for the widget-shots binary. Each scene anchors a tooltip to a
// button, forces it open, and renders the popup via DrawOverlay so the
// resulting PNG shows the tooltip body.
package tooltipshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one ToolTip variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// All returns every ToolTip shot in stable order.
func All() []Shot {
	return []Shot{
		shotPlain(),
		shotPlainArrow(),
		shotRich(),
		shotRichNoActions(),
	}
}

// tooltipScene anchors a tooltip to a button, opens it, and paints the popup
// in DrawOverlay (the headless harness invokes DrawOverlay after the main
// tree). The tooltip repositions itself against the laid-out anchor.
type tooltipScene struct {
	*core.BaseWidget
	anchor    core.Widget
	tt        *inputs.ToolTip
	w, h      int
	anchorTop bool // place anchor near the top (room below) vs bottom (room above)
}

func newScene(id string, anchor core.Widget, tt *inputs.ToolTip, w, h int, anchorTop bool) *tooltipScene {
	return &tooltipScene{
		BaseWidget: core.NewBaseWidget(id),
		anchor:     anchor,
		tt:         tt,
		w:          w,
		h:          h,
		anchorTop:  anchorTop,
	}
}

func (s *tooltipScene) Measure(_ render.Constraints) render.Size {
	return render.Size{W: s.w, H: s.h}
}

func (s *tooltipScene) Layout(r render.Rect) {
	s.SetBounds(r)
	asz := s.anchor.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	ax := r.X + (r.W-asz.W)/2
	ay := r.Y + 28
	if !s.anchorTop {
		ay = r.Y + r.H - asz.H - 28
	}
	s.anchor.Layout(render.Rect{X: ax, Y: ay, W: asz.W, H: asz.H})
	s.tt.Open() // (re)position the popup against the now-laid-out anchor
}

func (s *tooltipScene) Draw(screen canvas.Surface) {
	s.anchor.Draw(screen)
}

// DrawOverlay forwards to the tooltip so the harness paints the open body.
func (s *tooltipScene) DrawOverlay(screen canvas.Surface) {
	s.tt.DrawOverlay(screen)
}

func anchorButton(label string) *inputs.Button {
	b := inputs.NewButton("anchor", label)
	b.SetVariant(theme.ButtonOutlined)
	return b
}

func shotPlain() Shot {
	return Shot{
		Name: "tooltip-plain", W: 380, H: 240,
		Desc: `Plain M3 tooltip: short single-line text anchored below an outlined button, ` +
			`shown via Open(). PlacementBottom, no arrow.`,
		Expect: `An outlined "Save" button near the top. Directly below it, a small dark ` +
			`inverse-surface chip with light text "Save your changes" and 4dp rounded corners. ` +
			`Compact 8x4 padding; the chip is centered under the button.`,
		Make: func() core.Widget {
			btn := anchorButton("Save")
			tt := inputs.AttachToolTip(btn, "Save your changes")
			return newScene("scene", btn, tt, 280, 150, true)
		},
	}
}

func shotPlainArrow() Shot {
	return Shot{
		Name: "tooltip-plain-arrow", W: 380, H: 240,
		Desc: `Plain tooltip with Arrow=true and PlacementTop: a triangle points down at the ` +
			`anchor from a tooltip sitting above it.`,
		Expect: `An outlined "Delete" button near the bottom. Above it, a dark inverse-surface ` +
			`chip "Remove this item" with a small triangle on its lower edge pointing down at the ` +
			`button.`,
		Make: func() core.Widget {
			btn := anchorButton("Delete")
			tt := inputs.AttachToolTip(btn, "Remove this item")
			tt.Placement = inputs.PlacementTop
			tt.Arrow = true
			return newScene("scene", btn, tt, 280, 150, false)
		},
	}
}

func shotRich() Shot {
	return Shot{
		Name: "tooltip-rich", W: 380, H: 240,
		Desc: `M3 rich tooltip: Surface card with a subhead, a wrapped supporting ` +
			`paragraph, and two text action buttons. Anchored below the button; interactive ` +
			`(actions clickable; dismiss on click-outside) in the running app.`,
		Expect: `An outlined "Features" button near the top. Below it, a light Surface ` +
			`card with a drop shadow and 12dp rounded corners: a bold "Rich tooltip" subhead ` +
			`(OnSurface), a muted multi-line supporting paragraph (OnSurfaceVariant) that wraps ` +
			`within ~320px, then a bottom row of two text buttons "Dismiss" and "Learn more".`,
		Make: func() core.Widget {
			btn := anchorButton("Features")
			dismiss := inputs.NewButton("act_dismiss", "Dismiss")
			dismiss.SetVariant(theme.ButtonText)
			learn := inputs.NewButton("act_learn", "Learn more")
			learn.SetVariant(theme.ButtonText)
			tt := inputs.AttachRichToolTip(btn,
				"Rich tooltip",
				"Rich tooltips bring attention to a particular element or feature and can include a subhead, supporting text, and actions.",
				dismiss, learn)
			return newScene("scene", btn, tt, 380, 240, true)
		},
	}
}

func shotRichNoActions() Shot {
	return Shot{
		Name: "tooltip-rich-no-actions", W: 380, H: 240,
		Desc: `Rich tooltip without actions: subhead + supporting text only — the minimal rich ` +
			`variant (actions are optional in the M3 spec).`,
		Expect: `An outlined "Info" button near the top. Below it, a Surface card with a ` +
			`shadow and 12dp corners holding a bold "Keyboard shortcuts" subhead and a muted ` +
			`supporting paragraph. No action-button row.`,
		Make: func() core.Widget {
			btn := anchorButton("Info")
			tt := inputs.AttachRichToolTip(btn,
				"Keyboard shortcuts",
				"Press Ctrl+K to open the command palette, or ? to see the full list of shortcuts.")
			return newScene("scene", btn, tt, 360, 200, true)
		},
	}
}
