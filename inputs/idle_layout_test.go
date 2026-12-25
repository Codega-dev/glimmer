package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// idleHost holds w in a container at access a, laid out, drawn and settled.
// pass runs one frame's Measure, Layout and Update; draw paints it.
func idleHost(t *testing.T, w core.Widget, a core.Access) (host *Container, pass, draw func()) {
	t.Helper()
	prev := theme.Active()
	// Icons and a few distinct colours, so glyphs are baked and tints differ.
	theme.SetTheme(&theme.Theme{Icons: material.Set, Tokens: theme.Tokens{
		SpacingBase: 4, MotionDurationShort: 6,
		OnSurface:        color.RGBA{R: 0x1b, G: 0x1b, B: 0x1f, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x46, G: 0x46, B: 0x4f, A: 0xff},
		Info:             color.RGBA{R: 0x00, G: 0x61, B: 0xa4, A: 0xff},
	}})
	t.Cleanup(func() { theme.SetTheme(prev) })

	host = NewContainer("idle-host")
	host.AddChild(w)
	host.SetAccess(a)
	r := render.Rect{W: 360, H: 160}
	surf := canvas.NewCPUSurface(r.W, r.H)
	pass = func() {
		host.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
		host.Layout(r)
		updateSubtree(host)
	}
	draw = func() { host.Draw(surf) }
	for i := 0; i < 30; i++ { // past the label's float animation
		pass()
		draw()
	}
	core.ClearSubtreeRepaint(host)
	return host, pass, draw
}

func updateSubtree(w core.Widget) {
	w.Update()
	for _, ch := range w.Children() {
		updateSubtree(ch)
	}
}

// ChipInput.Layout follows an ancestor's access, so it syncs its frame on every
// pass. The sync used to repaint whether or not anything had changed, which
// kept every window that held a recipient field drawing at the frame rate.
func TestChipInput_SettledPassesDirtyNothing(t *testing.T) {
	states := map[string]func(*ChipInput){
		"chips":    func(*ChipInput) {},
		"empty":    func(c *ChipInput) { c.SetValues(nil) },
		"error":    func(c *ChipInput) { c.SetErrorText("Pick one"); c.SetError(true) },
		"refused":  func(c *ChipInput) { c.setRefusal("Not an address") },
		"required": func(c *ChipInput) { c.SetValues(nil); c.SetRequired(true); c.Validate() },
		"disabled": func(c *ChipInput) { c.SetEnabled(false) },
		"readonly": func(c *ChipInput) { c.SetReadOnly(true) },
	}
	for name, set := range states {
		for _, a := range []core.Access{core.AccessWrite, core.AccessRead} {
			t.Run(name+"/"+a.String(), func(t *testing.T) {
				c := NewChipInput("to")
				c.SetLabel("To")
				c.SetValues([]string{"jane@acme.com", "sales@example.com"})
				set(c)
				host, pass, _ := idleHost(t, c, a)
				gen := core.FrameGeneration()
				for i := 0; i < 3; i++ {
					pass()
				}
				if core.FrameGeneration() != gen {
					t.Error("settled passes invalidated the frame")
				}
				if host.NeedsRepaint() || c.NeedsRepaint() || c.field.NeedsRepaint() {
					t.Error("settled passes dirtied the field or its host")
				}
			})
		}
	}
}

// The other half of the rule: a real change of access still reaches the paint,
// in both directions, though only an ancestor moved.
func TestChipInput_AccessChangeRepaints(t *testing.T) {
	c := NewChipInput("to")
	c.SetValues([]string{"jane@acme.com"})
	host, pass, draw := idleHost(t, c, core.AccessWrite)
	for _, a := range []core.Access{core.AccessRead, core.AccessWrite} {
		host.SetAccess(a)
		pass()
		if !c.field.NeedsRepaint() {
			t.Errorf("to %s: the frame was not repainted", a)
		}
		write := a == core.AccessWrite
		if c.entry.IsVisible() != write || c.chips[0].Deletable != write {
			t.Errorf("to %s: entry visible %v, chip deletable %v, want both %v", a, c.entry.IsVisible(), c.chips[0].Deletable, write)
		}
		draw()
	}
}

// The other widgets here whose Layout or Draw re-applied an unchanged state: a
// spinner NumberInput baked its step glyphs again on every pass, a Notice set
// its text and icon colours on every draw, and a NotificationList placed its
// hidden empty label and then collapsed it.
func TestReappliedStateDirtiesNothing(t *testing.T) {
	spinner := func() core.Widget {
		n := NewNumberInput("n")
		n.SetSpinnerStyle(NumberInputSpinner)
		return n
	}
	notice := func() core.Widget {
		n := NewNotice("notice", "Saved")
		n.Title, n.Dismissible, n.ActionLabel = "Done", true, "Undo"
		return n
	}
	for name, build := range map[string]func() core.Widget{
		"NumberInput spinner": spinner,
		"Notice":              notice,
		"NotificationList":    func() core.Widget { return NewNotificationList("list") },
	} {
		for _, a := range []core.Access{core.AccessWrite, core.AccessRead} {
			t.Run(name+"/"+a.String(), func(t *testing.T) {
				_, pass, draw := idleHost(t, build(), a)
				gen := core.FrameGeneration()
				pass()
				if core.FrameGeneration() != gen {
					t.Error("a settled pass invalidated the frame")
				}
				gen = core.FrameGeneration()
				draw()
				if core.FrameGeneration() != gen {
					t.Error("a settled draw invalidated the frame")
				}
			})
		}
	}
}
