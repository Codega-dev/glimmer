package editors

import (
	"math"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

const (
	// checkboxEmbedW is the inline rune-slot width: a checkboxBoxSize box
	// plus left padding and a gap before the following text.
	checkboxEmbedW = 20
	// checkboxBoxSize is the drawn box edge length, kept just under
	// render.BasicTextHeight (13) so the indicator sits inline with text.
	checkboxBoxSize = 12
	// checkboxIndicatorRadius is the indicator's corner radius. It must
	// stay a fixed 2px like the standalone Checkbox cell — never the
	// Soft role (fixed 8px, clamped to half the short dimension, which
	// on this 12px box produced a 6px radius: a circle, i.e. the radio
	// shape, instead of a checkbox).
	checkboxIndicatorRadius = 2
)

// checkboxBoxPx is the box edge at the current UI scale.
func checkboxBoxPx() int { return int(math.Round(checkboxBoxSize * render.UIScale())) }

// CheckboxEmbedRenderer renders a single Material 3 checkbox indicator inline within
// a paragraph. Paint draws the static box; Widget returns a thin hit target
// for event dispatch. checked state lives in the embed's "checked" attr —
// syncChecked must be called each frame (done by Editor.Children) so
// undo/redo propagates visually without renderer rebuild.
//
// **invariant:** Widget() returns the same *checkboxHitWidget for the
// renderer's lifetime (dispatcher identity guarantee).
type CheckboxEmbedRenderer struct {
	hitW     *checkboxHitWidget
	checked  bool
	OnToggle func(bool)
}

func NewCheckboxEmbedRenderer() *CheckboxEmbedRenderer {
	r := &CheckboxEmbedRenderer{}
	r.hitW = &checkboxHitWidget{BaseWidget: core.NewBaseWidget("chk-" + nextNodeID())}
	r.hitW.OnMouseDown = func(ev *core.MouseEvent) {
		r.checked = !r.checked
		if r.OnToggle != nil {
			r.OnToggle(r.checked)
		}
		ev.Handled = true
	}
	return r
}

func (r *CheckboxEmbedRenderer) Kind() string { return "checkbox" }

func (r *CheckboxEmbedRenderer) syncChecked(v bool) { r.checked = v }

func (r *CheckboxEmbedRenderer) Measure() render.Size {
	return render.Size{W: checkboxEmbedW * checkboxBoxPx() / checkboxBoxSize, H: render.BasicTextHeight}
}

func (r *CheckboxEmbedRenderer) Paint(layer canvas.Surface, origin render.Point) {
	size := checkboxBoxPx()
	pad := (render.BasicTextHeight - size) / 2
	box := render.Rect{X: origin.X + 2, Y: origin.Y + pad, W: size, H: size}
	paintCheckboxIndicator(layer, box, r.checked)
}

// paintCheckboxIndicator draws the Material 3 checkbox box at rect box: a Primary-
// filled box with an OnPrimary check when checked, an Outline-stroked empty
// box otherwise — all through the AA vector primitives. Shared by the inline
// checkbox embed and the task-list item marker so both read identically to the
// standalone Checkbox widget (and so neither depends on a font carrying the
// U+2610/U+2611 ballot-box glyphs, which the bundled faces don't).
//
// The corner radius is a fixed 2px like the standalone Checkbox cell
// (inputs.drawBoxIndicator), NOT the Soft role: Soft is a fixed 8px that
// clamps to half the short dimension, so on this 12px box it produced a
// 6px radius — a circle, i.e. the radio shape — instead of a checkbox.
// See checkboxIndicatorRadius.
func paintCheckboxIndicator(layer canvas.Surface, box render.Rect, checked bool) {
	tok := theme.Active().Tokens
	if checked {
		render.DrawRoundedFilled(layer, box, checkboxIndicatorRadius, tok.Primary)
		// Shared check geometry — same primitive the Checkbox widget uses; a
		// slightly thinner stroke to suit the smaller inline/list box.
		render.DrawCheckmark(layer, box, 1.6, tok.OnPrimary)
	} else {
		render.DrawRoundedOutline(layer, box, checkboxIndicatorRadius, tok.Space(0.5), tok.Outline)
	}
}

func (r *CheckboxEmbedRenderer) Widget() core.Widget { return r.hitW }

// checkboxHitWidget is a transparent hit-target; drawSelf is a no-op
// because CheckboxEmbedRenderer.Paint handles the static render.
type checkboxHitWidget struct{ *core.BaseWidget }

// Clone returns a new CheckboxEmbedRenderer with the same checked state.
func (r *CheckboxEmbedRenderer) Clone() EmbedRenderer {
	nr := NewCheckboxEmbedRenderer()
	nr.checked = r.checked
	return nr
}
