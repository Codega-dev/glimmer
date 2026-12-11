package inputs

import (
	"image/color"
	"math"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// ColorWheelChooser is the inline HSL editor used as the modal
// [ColorPickerDialog]'s Custom tab: a [ColorWheel] (hue ring + saturation/
// lightness triangle) above a labelled alpha track, H/S/L steppers and a hex
// field that all stay in sync with it. The wheel owns the selection painting
// and pointer handling and publishes changes; the chooser wires the alpha
// track and text fields to it both ways. Reach the underlying surface via
// Wheel when you need to drive it directly. For a bare selection surface (no
// alpha track, no text fields) use [ColorWheel].
//
// Set ShowAlpha false to drop the alpha row for callers that edit opaque
// colours only; the row is hidden rather than disabled, so no dead control is
// ever rendered.
//
// **invariant:** the chooser holds no color state of its own — Color/SetColor
// and the subscriptions delegate to the embedded ColorWheel, which is the single
// source of truth. The alpha track and text fields are kept coherent by a
// subscription, never by a parallel copy of the color.
type ColorWheelChooser struct {
	*core.BaseWidget

	wheel *ColorWheel

	alphaLabel *Label
	alpha      *alphaSlider

	hexInput *TextInput
	hInput   *NumberInput
	sInput   *NumberInput
	lInput   *NumberInput

	// ShowAlpha toggles the alpha caption + track. Read at Measure/Layout so
	// callers that set it as a field (e.g. ColorPickerDialog) keep working.
	ShowAlpha bool

	// suppressEcho avoids feedback loops when a wheel change pushes new values
	// into the alpha track and text fields and they fire their own handlers.
	suppressEcho bool
}

// NewColorWheelChooser builds the composite with the alpha row shown from
// Build() (the color_wheel_chooser.glimmer.go declaration) and wires its
// behaviour. Call SetColor to seed an initial value.
func NewColorWheelChooser(id string) *ColorWheelChooser {
	c := &ColorWheelChooser{
		BaseWidget: core.NewBaseWidget(id),
		ShowAlpha:  true,
	}
	c.SetSelf(c)
	c.SetMinSize(cwWheelMin()+2*cwGap(), cwWheelMin()+2*cwGap()+40)
	c.SetMaxSize(theme.Active().Tokens.Space(90), theme.Active().Tokens.Space(100))
	c.Build()
	c.wire()

	c.syncInputs()
	return c
}

// wire resolves the widgets Build() declared — by their fixed ids — into
// the struct's fields, builds the parameterized alpha track and H/S/L
// fields, and attaches the behaviour: keeping the alpha track and text
// fields coherent with every wheel edit. It runs once from
// NewColorWheelChooser.
func (c *ColorWheelChooser) wire() {
	id := c.ID()
	c.wheel = core.FindByID(c, id+"_wheel").(*ColorWheel)
	// Keep the alpha track and text fields coherent with every wheel edit
	// (drag, undo, SetColor).
	c.wheel.SubscribeChanged(func(color.RGBA) { c.syncInputs() })
	c.alphaLabel = core.FindByID(c, id+"_alpha_lbl").(*Label)
	c.alpha = newAlphaSlider(id + "_alpha")
	c.alpha.SubscribeChanged(func(v float64) {
		if c.suppressEcho {
			return
		}
		c.wheel.SetA(v)
	})
	c.AddChild(c.alpha)
	c.hInput = newRangedInput(id+"_h", "Hue", 0, 360, func(v float64) {
		if c.suppressEcho {
			return
		}
		c.wheel.SetH(v)
	})
	c.sInput = newRangedInput(id+"_s", "Sat", 0, 100, func(v float64) {
		if c.suppressEcho {
			return
		}
		c.wheel.SetS(v)
	})
	c.lInput = newRangedInput(id+"_l", "Light", 0, 100, func(v float64) {
		if c.suppressEcho {
			return
		}
		c.wheel.SetL(v)
	})
	c.AddChild(c.hInput)
	c.AddChild(c.sInput)
	c.AddChild(c.lInput)
	c.hexInput = NewTextInput(id + "_hex")
	c.hexInput.SetSize(theme.TextInputSizeSmall)
	c.hexInput.SetLabel("Hex")
	c.hexInput.Columns = 9 // "#rrggbbaa"
	c.hexInput.SubscribeChanged(func(s string) {
		if c.suppressEcho {
			return
		}
		if rgb, ok := decodeHexColor(s); ok {
			c.wheel.SetColor(rgb)
		}
	})
	c.AddChild(c.hexInput)
}

// newRangedInput builds a stepperless NumberInput clamped to [min,max], used for
// the H (0-360) and S/L (0-100%) fields.
func newRangedInput(id, label string, min, max float64, onChange func(float64)) *NumberInput {
	n := NewNumberInput(id)
	n.SetSize(theme.TextInputSizeSmall)
	n.SetSpinnerStyle(NumberInputPlain)
	n.SetLabel(label)
	n.SetRange(min, max)
	n.Step = 1
	// The H/S/L cells sit above the left-aligned Hex field, so they align
	// left too rather than keeping NumberInput's default right alignment.
	n.SetAlign(TextAlignLeft)
	// Guarantee a full-width reading ("360", the widest H/S/L value) fits:
	// when the natural width falls short of the value plus its chrome, pin
	// the minimum to that need instead of widening the chooser past it.
	n.ensureValueFits("360")
	n.SubscribeChanged(onChange)
	return n
}

// ensureValueFits pins the field's minimum width to what value needs plus the
// field chrome around it, when the natural width falls short — so a 3-digit
// H/S/L reading never truncates. The chooser sizes its H/S/L cells from these
// natural widths, so the floor propagates without widening anything twice.
func (n *NumberInput) ensureValueFits(value string) {
	ti := n.Input()
	need := render.MeasureUITextWidth(value) + ti.chromeWidth(ti.themedStyle())
	if need > n.Measure(render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}).W {
		n.SetMinSize(need, 0)
	}
}

// Wheel returns the underlying selection surface, for callers that want to
// subscribe to it or drive it directly.
func (c *ColorWheelChooser) Wheel() *ColorWheel { return c.wheel }

// Color returns the current RGBA (delegated to the wheel).
func (c *ColorWheelChooser) Color() color.RGBA { return c.wheel.Color() }

// SetColor seeds the chooser's color (delegated to the wheel); the alpha track
// and text fields follow via the wheel subscription.
func (c *ColorWheelChooser) SetColor(col color.RGBA) { c.wheel.SetColor(col) }

// SubscribeChanged subscribes to RGBA changes on the underlying wheel.
func (c *ColorWheelChooser) SubscribeChanged(fn func(color.RGBA)) func() {
	return c.wheel.SubscribeChanged(fn)
}

// SubscribeHSLAChanged subscribes to HSLA changes on the underlying wheel.
func (c *ColorWheelChooser) SubscribeHSLAChanged(fn func(HSLA)) func() {
	return c.wheel.SubscribeHSLAChanged(fn)
}

func (c *ColorWheelChooser) syncInputs() {
	c.suppressEcho = true
	rgba := c.wheel.Color()
	hsla := c.wheel.HSLA()
	c.alpha.SetColor(rgba)
	c.hexInput.SetText(encodeHexColor(rgba))
	c.hInput.SetValue(math.Round(hsla.H))
	c.sInput.SetValue(math.Round(hsla.S * 100))
	c.lInput.SetValue(math.Round(hsla.L * 100))
	c.suppressEcho = false
}

// --- Layout ----------------------------------------------------------

// hslRow returns the H/S/L steppers, laid out as one shared-width row. Keeping
// the hex on its own full-width row below lets the whole chooser stay as narrow
// as the wheel needs.
func (c *ColorWheelChooser) hslRow() []core.Widget {
	return []core.Widget{c.hInput, c.sInput, c.lInput}
}

// rowHeight returns the tallest natural height across a row's widgets.
func rowHeight(row []core.Widget) int {
	loose := render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}
	h := 0
	for _, in := range row {
		if s := in.Measure(loose); s.H > h {
			h = s.H
		}
	}
	return h
}

// alphaRowHeight is the caption + track band, or 0 when alpha is hidden.
func (c *ColorWheelChooser) alphaRowHeight() int {
	if !c.ShowAlpha {
		return 0
	}
	loose := render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}
	return c.alphaLabel.Measure(loose).H + 2 + cwAlphaH()
}

// pagePadding is the inset the hosting tab page applies through the style:
// the colour picker dialog insets both tab pages by Space(theme.InsetUnitSm)
// in its glimmer file, and the chooser lays its rows inside it. Zero for a
// standalone chooser, which keeps its exact natural size.
func (c *ColorWheelChooser) pagePadding() render.Box {
	return render.StyleOrDefault(c.EffectiveStyle()).Padding
}

// hslCellMin is the shared H/S/L cell width: the widest of the three fields'
// natural widths, so Layout never crushes a field below what it measures
// (which truncated 3-digit hues to "2…").
func (c *ColorWheelChooser) hslCellMin() int {
	loose := render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}
	cellMin := 0
	for _, in := range c.hslRow() {
		if w := in.Measure(loose).W; w > cellMin {
			cellMin = w
		}
	}
	return cellMin
}

func (c *ColorWheelChooser) Measure(con render.Constraints) render.Size {
	ws := c.wheel.Measure(render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14})
	hexH := c.hexInput.Measure(render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}).H
	hslH := rowHeight(c.hslRow())

	natW := ws.W + 2*cwGap()
	// The H/S/L row needs its cells at their natural width plus the gaps
	// around them; grow the chooser when the wheel alone is narrower.
	if wide := 3*c.hslCellMin() + 2*cwGap() + 2*cwGap(); wide > natW {
		natW = wide
	}
	natH := 2*cwGap() + ws.H + cwGap() + hslH + cwGap() + hexH
	if ah := c.alphaRowHeight(); ah > 0 {
		natH += cwGap() + ah
	}
	pad := c.pagePadding()
	natW += pad.Left + pad.Right
	natH += pad.Top + pad.Bottom
	return c.ClampToHints(render.Size{W: natW, H: natH}, con)
}

func (c *ColorWheelChooser) Layout(r render.Rect) {
	c.SetBounds(r)

	pad := c.pagePadding()
	inner := render.Rect{
		X: r.X + pad.Left,
		Y: r.Y + pad.Top,
		W: max(0, r.W-pad.Left-pad.Right),
		H: max(0, r.H-pad.Top-pad.Bottom),
	}

	innerW := inner.W - 2*cwGap()
	if innerW < 0 {
		innerW = 0
	}
	left := inner.X + cwGap()

	hexH := c.hexInput.Measure(render.Constraints{MaxW: innerW, MaxH: 1 << 14}).H
	hslH := rowHeight(c.hslRow())
	alphaH := c.alphaRowHeight()

	// Rows stack up from the bottom: hex, H/S/L, alpha band, wheel takes the rest.
	hexY := inner.Bottom() - cwGap() - hexH
	hslY := hexY - cwGap() - hslH
	alphaBandY := hslY
	if alphaH > 0 {
		alphaBandY = hslY - cwGap() - alphaH
	}
	topH := alphaBandY - cwGap() - (inner.Y + cwGap())
	if topH < cwWheelMin() {
		topH = cwWheelMin()
	}

	c.wheel.Layout(render.Rect{X: left, Y: inner.Y + cwGap(), W: innerW, H: topH})

	if alphaH > 0 {
		lblH := alphaH - 2 - cwAlphaH()
		c.alphaLabel.Layout(render.Rect{X: left, Y: alphaBandY, W: innerW, H: lblH})
		c.alpha.Layout(render.Rect{X: left, Y: alphaBandY + lblH + 2, W: innerW, H: cwAlphaH()})
	} else {
		// Collapse off-bounds so a stale layout from a previous ShowAlpha=true
		// pass can't paint.
		c.alphaLabel.Layout(render.Rect{X: -1, Y: -1})
		c.alpha.Layout(render.Rect{X: -1, Y: -1})
	}

	hsl := c.hslRow()
	gapTotal := cwGap() * (len(hsl) - 1)
	cellW := (innerW - gapTotal) / len(hsl)
	// Never crush a cell below what its field measures; the last cell still
	// absorbs the remainder (shrinking when the host grants less than the
	// natural row, as before).
	if cellMin := c.hslCellMin(); cellW < cellMin {
		cellW = cellMin
	}
	if cellW < 0 {
		cellW = 0
	}
	px := left
	for i, in := range hsl {
		w := cellW
		if i == len(hsl)-1 {
			if rem := (left + innerW) - px; rem > 0 { // last field absorbs remainder
				w = rem
			} else {
				w = 0
			}
		}
		in.Layout(render.Rect{X: px, Y: hslY, W: w, H: hslH})
		px += w + cwGap()
	}

	c.hexInput.Layout(render.Rect{X: left, Y: hexY, W: innerW, H: hexH})
}

var _ core.Widget = (*ColorWheelChooser)(nil)
