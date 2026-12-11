package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
)

// TestColorWheelChooser_HexInputRoundTripsAlpha types an #RRGGBBAA value into
// the RGBA field and expects the full RGBA (including alpha) to reach the wheel.
func TestColorWheelChooser_HexInputRoundTripsAlpha(t *testing.T) {
	c := NewColorWheelChooser("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 320})
	c.hexInput.SetText("#ff000080")
	got := c.Color()
	want := color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0x80}
	if got != want {
		t.Errorf("hex #ff000080 -> %v, want %v", got, want)
	}
}

// TestColorWheelChooser_HSLInputDrivesWheel sets the Hue field and expects the
// wheel's color to follow (a green at hue 120).
func TestColorWheelChooser_HSLInputDrivesWheel(t *testing.T) {
	c := NewColorWheelChooser("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 320})
	c.SetColor(color.RGBA{R: 0xff, G: 0x00, B: 0x00, A: 0xff}) // red, S>0
	c.hInput.SetValue(120)                                     // → hue 120
	got := c.Color()
	if !(got.G > got.R && got.G > got.B) {
		t.Errorf("setting Hue=120 should yield a green-dominant color, got %v", got)
	}
}

// TestColorWheelChooser_WheelEditSyncsInputs drives the wheel and confirms the
// RGBA hex field reflects the new color (the chooser's one-way sync from wheel).
func TestColorWheelChooser_WheelEditSyncsInputs(t *testing.T) {
	c := NewColorWheelChooser("c")
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 320})
	c.Wheel().SetColor(color.RGBA{R: 0x12, G: 0x34, B: 0x56, A: 0x78})
	if got := c.hexInput.Text(); got != "#12345678" {
		t.Errorf("hex field after wheel edit = %q, want #12345678", got)
	}
}

// TestColorWheelChooser_DelegatesToWheel confirms Color/SetColor and the
// subscriptions delegate to the embedded wheel (single source of truth).
func TestColorWheelChooser_DelegatesToWheel(t *testing.T) {
	c := NewColorWheelChooser("c")
	var got color.RGBA
	c.SubscribeChanged(func(v color.RGBA) { got = v })
	want := color.RGBA{R: 0x10, G: 0x20, B: 0x30, A: 0xff}
	c.SetColor(want)
	if c.Color() != want || c.Wheel().Color() != want || got != want {
		t.Errorf("delegate mismatch: Color=%v Wheel=%v subscribed=%v want=%v",
			c.Color(), c.Wheel().Color(), got, want)
	}
}

// TestColorWheelChooser_HSLFieldsShowFullValues pins the H/S/L row fix: at
// the chooser's natural size with a 3-digit hue, every H/S/L cell is at
// least its field's natural width (no more "2…" truncation), the Hue text
// fits its content box, and the fields align left like Hex.
func TestColorWheelChooser_HSLFieldsShowFullValues(t *testing.T) {
	applyDefaultTheme(t)
	c := NewColorWheelChooser("hsl")
	c.hInput.SetValue(267)

	loose := render.Constraints{MaxW: 1 << 14, MaxH: 1 << 14}
	nat := c.Measure(loose)
	c.Layout(render.Rect{X: 0, Y: 0, W: nat.W, H: nat.H})
	// Draw so the resting-overflow seam records what ellipsized, the way the
	// text-overflow tests observe it.
	c.Draw(canvas.NewCPUSurface(nat.W, nat.H))

	for _, in := range []*NumberInput{c.hInput, c.sInput, c.lInput} {
		if in.Align() != TextAlignLeft {
			t.Errorf("%s: align = %v, want TextAlignLeft (like Hex)", in.ID(), in.Align())
		}
		if w, want := in.Bounds().W, in.Measure(loose).W; w < want {
			t.Errorf("%s: laid out %dpx wide, below its natural %dpx", in.ID(), w, want)
		}
		ti := in.Input()
		if ti.overflow.droppedNow() {
			t.Errorf("%s: value %q ellipsized (dropped %q)", in.ID(), ti.Text(), ti.overflow.full)
		}
		left, right := ti.textContentBounds(ti.themedStyle())
		if need := render.MeasureUITextWidth(ti.Text()); right-left < need {
			t.Errorf("%s: %q needs %dpx, text box is %dpx", in.ID(), ti.Text(), need, right-left)
		}
	}
}

// TestColorWheelChooser_Smoke runs Measure/Layout/Draw on the composite.
func TestColorWheelChooser_Smoke(t *testing.T) {
	c := NewColorWheelChooser("c")
	c.SetColor(color.RGBA{R: 0x33, G: 0x99, B: 0xcc, A: 0xc0})
	smokeTest(t, "ColorWheelChooser", c)
}
