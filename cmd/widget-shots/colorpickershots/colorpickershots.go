// Package colorpickershots provides colour-picker widget shot factories
// shared by the widget-shots binary and the inputs state-assertion
// tests. Covers the two surfaces behind ColorPickerDialog's tabs: the Custom
// wheel (hue ring + saturation/lightness triangle, alpha track, H/S/L + hex)
// and the Themes swatch grid grouped by role.
package colorpickershots

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// shotInset mirrors cmd/widget-shots renderOneInFrame's canvas inset.
const shotInset = 8

// shotW, shotH is the single canvas every colour-picker shot shares. The
// dialog-wrapped shots (colorpicker-dialog-*) are scrim shots: the modal
// backdrop spans the full canvas, so they touch the canvas edge by design.
const shotW, shotH = 460, 680

// pickerScene stages ColorPickerDialog's modal against the full canvas so the
// backdrop, surface, tab strip and actions all land in the PNG. Mirrors
// dialogshots' dialogScene; it deliberately does not implement overlay.Overlay
// so the harness does not draw the scene twice.
type pickerScene struct {
	*core.BaseWidget
	d              *dialogs.Dialog
	sceneW, sceneH int
}

func newPickerScene(id string, d *dialogs.Dialog, sceneW, sceneH int) *pickerScene {
	return &pickerScene{BaseWidget: core.NewBaseWidget(id), d: d, sceneW: sceneW, sceneH: sceneH}
}

func (s *pickerScene) Measure(render.Constraints) render.Size {
	return render.Size{W: s.sceneW - 2*shotInset, H: s.sceneH - 2*shotInset}
}

func (s *pickerScene) Layout(render.Rect) { s.d.Show(s.sceneW, s.sceneH) }

func (s *pickerScene) Draw(screen canvas.Surface) { s.d.DrawOverlay(screen) }

// openPicker builds a picker, opens it on current, and returns its modal staged
// for the harness. A host with real bounds keeps Open's root-size probe honest.
func openPicker(id, current string, w, h int) core.Widget {
	p := inputs.NewColorPickerDialog(id)
	host := core.NewBaseWidget(id + "_host")
	host.SetBounds(render.Rect{W: w, H: h})
	p.OpenRef(host, current, func(string) {})
	return newPickerScene(id+"_scene", p.Dialog(), w, h)
}

// Shot describes one colour-picker variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every colour-picker shot in stable order.
func All() []Shot {
	return []Shot{
		shotWheel(),
		shotWheelNeutral(),
		shotChooser(),
		shotChooserNoAlpha(),
		shotThemeSwatches(),
		shotDialogCustom(),
		shotDialogThemes(),
		shotDialogNoLink(),
	}
}

func shotDialogCustom() Shot {
	return Shot{
		Name: "colorpicker-dialog-custom", W: shotW, H: shotH,
		Desc: "ColorPickerDialog opened on a literal (#6750A4FF), so it rests on the Custom tab.",
		Expect: "Scrim + dialog surface titled \"Pick a color\". Under the title: a was/now " +
			"preview split (both halves the same violet on first open) with the hex beside it. " +
			"Then a two-tab strip, Custom | Themes, with Custom underlined/active. Body is the " +
			"wheel, Alpha track, Hue/Sat/Light and Hex. Footer: a low-emphasis \"Cancel\" and a " +
			"FILLED \"Apply\" — Apply must clearly dominate.",
		Make: func() core.Widget { return openPicker("cpc", "#6750a4ff", shotW, shotH) },
	}
}

func shotDialogThemes() Shot {
	return Shot{
		Name: "colorpicker-dialog-themes", W: shotW, H: shotH,
		Desc: "ColorPickerDialog opened on the token ref token:Theme/Primary, so it rests on the Themes tab.",
		Expect: "Same frame as colorpicker-dialog-custom, but the Themes tab is active and the " +
			"body shows \"Linked to Primary\", a WCAG contrast readout against Surface, and the " +
			"role swatches grouped Brand / Status / Surface / Outline with the Primary tile " +
			"outlined as selected. The readout beside the preview reads the token name, not a hex.",
		Make: func() core.Widget {
			return openPicker("cpt", theme.EncodeColorRef(theme.ThemePaletteName, "Primary"), shotW, shotH)
		},
	}
}

func shotDialogNoLink() Shot {
	return Shot{
		Name: "colorpicker-dialog-nolink", W: shotW, H: shotH,
		Desc: "ColorPickerDialog with AllowLink=false — the configuration GradientEditor uses for literal-only stops.",
		Expect: "Same dialog, but NO tab strip at all: with only literals on offer there is no " +
			"second tab to reach, so the strip is omitted rather than shown with one dead tab. " +
			"Body is the Custom wheel directly under the preview row.",
		Make: func() core.Widget {
			p := inputs.NewColorPickerDialog("cpn")
			p.AllowLink = false
			host := core.NewBaseWidget("cpn_host")
			host.SetBounds(render.Rect{W: shotW, H: shotH})
			p.OpenRef(host, "#2e884fff", func(string) {})
			return newPickerScene("cpn_scene", p.Dialog(), shotW, shotH)
		},
	}
}

func shotWheel() Shot {
	return Shot{
		Name: "colorwheel", W: shotW, H: shotH,
		Desc: "Bare ColorWheel selection surface seeded to a saturated violet (#6750A4).",
		Expect: "A full 360° hue ring, red at twelve o'clock running clockwise through " +
			"yellow / green / cyan / blue / magenta back to red, with smooth anti-aliased " +
			"inner and outer edges. Inside sits an equilateral triangle, point up: its top " +
			"corner is the pure hue, bottom-right white, bottom-left black. Two two-tone " +
			"ring cursors — one on the ring at the current hue, one inside the triangle.",
		Make: func() core.Widget {
			w := inputs.NewColorWheel("w")
			w.SetColor(color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff})
			return w
		},
	}
}

func shotWheelNeutral() Shot {
	return Shot{
		Name: "colorwheel-neutral", W: shotW, H: shotH,
		Desc: "ColorWheel seeded to mid gray — the case the old 90° wedge could not address.",
		Expect: "Same ring and triangle, but the triangle cursor sits ON the bottom " +
			"(white→black) edge, roughly halfway along it. This is the neutral axis: every " +
			"gray is reachable as a distinct point rather than collapsing into a vertex.",
		Make: func() core.Widget {
			w := inputs.NewColorWheel("w")
			w.SetColor(color.RGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff})
			return w
		},
	}
}

func shotChooser() Shot {
	return Shot{
		Name: "colorwheel-chooser", W: shotW, H: shotH,
		Desc: "The picker's Custom tab: ColorWheelChooser with the alpha row shown, at 62% alpha.",
		Expect: "Ring + triangle on top. Below it a caption reading \"Alpha\" over a " +
			"horizontal checkerboard track washed left-to-right from transparent to the " +
			"working colour, with a two-tone marker about 62% along. Then a row of three " +
			"small fields labelled Hue / Sat / Light, and a full-width field labelled " +
			"\"Hex\" (NOT \"RGBA\") holding an #RRGGBBAA value.",
		Make: func() core.Widget {
			c := inputs.NewColorWheelChooser("c")
			c.SetColor(color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0x9e})
			return c
		},
	}
}

func shotChooserNoAlpha() Shot {
	return Shot{
		Name: "colorwheel-chooser-noalpha", W: shotW, H: shotH,
		Desc: "ColorWheelChooser with ShowAlpha=false — the opaque-only configuration.",
		Expect: "Identical to colorwheel-chooser except the \"Alpha\" caption and its track " +
			"are absent entirely — no greyed-out or inert track is drawn (no dead controls). " +
			"The Hue / Sat / Light row and Hex field sit directly under the wheel.",
		Make: func() core.Widget {
			c := inputs.NewColorWheelChooser("c")
			c.ShowAlpha = false
			c.SetColor(color.RGBA{R: 0x2e, G: 0x88, B: 0x4f, A: 0xff})
			return c
		},
	}
}

func shotThemeSwatches() Shot {
	return Shot{
		Name: "colorpicker-theme-swatches", W: shotW, H: shotH,
		Desc: "The picker's Themes tab body: SwatchPicker fed theme.RolePalette(), grouped by role.",
		Expect: "Four captioned sections in order — Brand, Status, Surface, Outline — each " +
			"followed by its swatch row. Brand holds Primary / Primary Container / Inverse " +
			"Primary / Accent; Status holds Error / Warning / Success / Info; Surface holds " +
			"the five surface tones; Outline holds Outline / Outline Variant / Inverse " +
			"Surface. Every tile is a rounded square with a thin outline.",
		Make: func() core.Widget {
			s := inputs.NewSwatchPicker("s")
			s.SetShowNames(true)
			return s
		},
	}
}
