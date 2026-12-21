// Package buttonshots provides Button widget shot factories shared by the
// widget-shots binary (which renders each Shot to a PNG) and by the
// inputs state-assertion tests (which build the same widget and
// inspect its observable state without rendering).
//
// Mirrors cmd/widget-shots/numberinputshots: a Shot struct with a factory,
// dimensions, human-facing Desc, and an Expect line that gen_review writes
// into docs/notes/button-verification.md.
package buttonshots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one Button variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.Button
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.Button into a core.Widget so the
// widget-shots binary can render through its shared render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Button shot in stable order. The widget-shots binary
// appends these to its shots slice; the state-assertion suite iterates the
// same slice.
func All() []Shot {
	return []Shot{
		// ── Variants in their default (enabled, idle) state ─────────────
		shotFilled(),
		shotOutlined(),
		shotElevated(),
		shotText(),
		shotTab(),
		shotTabSelected(),

		// ── Disabled per variant (MUI shows disabled tone differs by variant) ─
		shotFilledDisabled(),
		shotOutlinedDisabled(),
		shotTextDisabled(),

		// ── Icons (MUI Button startIcon / endIcon) ───────────────────────
		shotStartIcon(),
		shotEndIcon(),
		shotStartAndEndIcon(),

		// ── Sizes (MUI size: small / medium / large) ─────────────────────
		shotSizeSmall(),
		shotSizeLarge(),

		// ── Loading (MUI loading prop) ───────────────────────────────────
		shotLoading(),
		shotLoadingOutlined(),

		// ── Layout (MUI fullWidth) ───────────────────────────────────────
		shotFullWidth(),

		// ── Checkable / Checked (toggle behaviour) ───────────────────────
		shotCheckableChecked(),
	}
}

// ── shot factories ────────────────────────────────────────────────────────

func shotFilled() Shot {
	return Shot{
		Name: "button-filled", W: 320, H: 90,
		Desc:   "Default Filled variant (MUI 'contained' Button): Primary fill, OnPrimary label, no border, M3 elevation 0 at rest.",
		Expect: "Filled pill with the Primary tone background, 'Submit' in OnPrimary text, fully-rounded corners (RadiusXL=28), no visible border.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("filled", "Submit")
			b.SetVariant(theme.ButtonFilled)
			return b
		},
	}
}

func shotOutlined() Shot {
	return Shot{
		Name: "button-outlined", W: 320, H: 90,
		Desc:   "Outlined variant: transparent fill, Outline-toned border, Primary label.",
		Expect: "Transparent pill with a 1dp Outline-coloured border, 'Cancel' label in Primary tone, no inner fill.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("outlined", "Cancel")
			b.SetVariant(theme.ButtonOutlined)
			return b
		},
	}
}

func shotElevated() Shot {
	return Shot{
		Name: "button-elevated", W: 320, H: 90,
		Desc:   "Elevated variant: SurfaceLow fill with an M3 elevation-1 shadow, Primary label.",
		Expect: "Pill with the very light Surface-level fill sitting on a soft shadow, 'Upload' in Primary tone, no border.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("elevated", "Upload")
			b.SetVariant(theme.ButtonElevated)
			return b
		},
	}
}

func shotText() Shot {
	return Shot{
		Name: "button-text", W: 320, H: 90,
		Desc:   "Text variant: transparent at rest, Primary label only — the lowest-emphasis M3 button.",
		Expect: "No fill, no border. Just 'Learn more' rendered in Primary tone with the same M3 padding as the other variants.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("text", "Learn more")
			b.SetVariant(theme.ButtonText)
			return b
		},
	}
}

func shotTab() Shot {
	return Shot{
		Name: "button-tab", W: 320, H: 90,
		Desc:   "Tab variant in its idle (unchecked) state: rectangular tab-strip button used by TabView.",
		Expect: "Rectangular (not pill) button with no fill, 'Tab one' in OnSurfaceVariant (muted) tone, no underline.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("tab", "Tab one")
			b.SetVariant(theme.ButtonTab)
			b.Checkable = true
			return b
		},
	}
}

func shotTabSelected() Shot {
	return Shot{
		Name: "button-tab-selected", W: 320, H: 90,
		Desc:   "Tab variant with Checked=true — the active tab in a TabView strip.",
		Expect: "Rectangular tab with 'Active tab' rendered in Primary tone; the underlying CheckedStyle paints the M3 tab indicator (Primary-toned underline / strip).",
		Make: func() *inputs.Button {
			b := inputs.NewButton("tab-selected", "Active tab")
			b.SetVariant(theme.ButtonTab)
			b.Checkable = true
			b.SetChecked(true)
			return b
		},
	}
}

func shotFilledDisabled() Shot {
	return Shot{
		Name: "button-filled-disabled", W: 320, H: 90,
		Desc:   "Filled variant with Enabled=false — clicks suppressed and disabled tone applied.",
		Expect: "Pill rendered in the Disabled tone (low-opacity OnSurface fill, OnSurface @ 38% label). No state-layer on hover.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("filled-disabled", "Unavailable")
			b.SetVariant(theme.ButtonFilled)
			b.SetEnabled(false)
			return b
		},
	}
}

func shotOutlinedDisabled() Shot {
	return Shot{
		Name: "button-outlined-disabled", W: 320, H: 90,
		Desc:   "Outlined variant disabled — border + label both faded.",
		Expect: "Transparent pill with the Outline-coloured border and label both rendered at the disabled (~38%) opacity. No state layer on hover.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("outlined-disabled", "Cancel")
			b.SetVariant(theme.ButtonOutlined)
			b.SetEnabled(false)
			return b
		},
	}
}

func shotTextDisabled() Shot {
	return Shot{
		Name: "button-text-disabled", W: 320, H: 90,
		Desc:   "Text variant disabled — label only, faded.",
		Expect: "No fill, no border. 'Learn more' rendered in the disabled tone (~38% OnSurface).",
		Make: func() *inputs.Button {
			b := inputs.NewButton("text-disabled", "Learn more")
			b.SetVariant(theme.ButtonText)
			b.SetEnabled(false)
			return b
		},
	}
}

func shotStartIcon() Shot {
	return Shot{
		Name: "button-start-icon", W: 320, H: 90,
		Desc:   "Filled with a leading 'save' icon (MUI Button.startIcon).",
		Expect: "Filled pill with the Material 'save' glyph tinted to OnPrimary on the leading edge, a 4dp gap, then the 'Save' label.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("start-icon", "Save")
			b.SetVariant(theme.ButtonFilled)
			b.SetStartIcon("save")
			return b
		},
	}
}

func shotEndIcon() Shot {
	return Shot{
		Name: "button-end-icon", W: 320, H: 90,
		Desc:   "Filled with a trailing 'arrow_forward' icon (MUI Button.endIcon).",
		Expect: "Filled pill: 'Continue' label followed by a 4dp gap and the Material 'arrow_forward' glyph tinted to OnPrimary on the trailing edge.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("end-icon", "Continue")
			b.SetVariant(theme.ButtonFilled)
			b.SetEndIcon("arrow_forward")
			return b
		},
	}
}

func shotStartAndEndIcon() Shot {
	return Shot{
		Name: "button-start-and-end-icon", W: 320, H: 90,
		Desc:   "Filled with BOTH startIcon ('cloud') and endIcon ('arrow_forward') — verifies icon slots render independently.",
		Expect: "Filled pill: leading 'cloud' glyph, 4dp gap, 'Upload' label, 4dp gap, trailing 'arrow_forward' glyph. All icons tinted to OnPrimary.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("both-icons", "Upload")
			b.SetVariant(theme.ButtonFilled)
			b.SetStartIcon("cloud")
			b.SetEndIcon("arrow_forward")
			return b
		},
	}
}

func shotSizeSmall() Shot {
	return Shot{
		Name: "button-size-small", W: 320, H: 90,
		Desc:   "Filled at Size=Small — denser vertical padding (≈SpacingCompact, ~32dp pill).",
		Expect: "Visibly shorter pill than the default Filled shot; same horizontal padding, smaller top/bottom inset.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("size-small", "Compact")
			b.SetVariant(theme.ButtonFilled)
			b.SetSize(theme.ButtonSizeSmall)
			return b
		},
	}
}

func shotSizeLarge() Shot {
	return Shot{
		Name: "button-size-large", W: 320, H: 90,
		Desc:   "Filled at Size=Large — taller vertical padding (≈SpacingMd, ~48dp pill).",
		Expect: "Visibly taller pill than the default Filled shot; same horizontal padding, larger top/bottom inset.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("size-large", "Roomy")
			b.SetVariant(theme.ButtonFilled)
			b.SetSize(theme.ButtonSizeLarge)
			return b
		},
	}
}

func shotLoading() Shot {
	return Shot{
		Name: "button-loading", W: 320, H: 90,
		Desc:   "Filled with Loading=true (MUI loading prop) — label is swapped for an indeterminate spinner.",
		Expect: "Filled-Primary pill chrome unchanged in size; no 'Submitting' text visible — a centred indeterminate CircularProgress paints in OnPrimary instead.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("loading", "Submitting")
			b.SetVariant(theme.ButtonFilled)
			b.SetLoading(true)
			tickSpinnerToFullArc(b)
			return b
		},
	}
}

func shotLoadingOutlined() Shot {
	return Shot{
		Name: "button-loading-outlined", W: 320, H: 90,
		Desc:   "Outlined with Loading=true — verifies the spinner replaces the label without losing the variant chrome.",
		Expect: "Outlined pill (border preserved, transparent fill) with a centred indeterminate spinner in Primary tone; no 'Refreshing' text.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("loading-outlined", "Refreshing")
			b.SetVariant(theme.ButtonOutlined)
			b.SetLoading(true)
			tickSpinnerToFullArc(b)
			return b
		},
	}
}

func shotFullWidth() Shot {
	return Shot{
		Name: "button-full-width", W: 320, H: 90,
		Desc:   "Filled with FullWidth=true — stretches to fill the parent's width hint instead of sizing to content.",
		Expect: "Filled pill spanning the full inset canvas width; 'Continue' centred horizontally inside it.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("full-width", "Continue")
			b.SetVariant(theme.ButtonFilled)
			b.SetFullWidth(true)
			return b
		},
	}
}

// tickSpinnerToFullArc advances the loading spinner's Update() enough
// frames that the indeterminate arc reaches near its maximum length
// (the pulse half-cycle), so static shot renders show a near-complete
// ring rather than the tick=0 stub. No-op when Loading isn't active.
func tickSpinnerToFullArc(b *inputs.Button) {
	for i := 0; i < 48; i++ {
		b.Update()
	}
}

func shotCheckableChecked() Shot {
	return Shot{
		Name: "button-checkable-checked", W: 320, H: 90,
		Desc:   "Filled with Checkable=true, Checked=true — used by toggle groups (e.g. ButtonGroup, ToggleButton).",
		Expect: "Filled pill in the CheckedStyle tone (Primary-derived check fill differs subtly from idle Filled — refer to themes/build.go); 'On' label rendered in OnPrimary.",
		Make: func() *inputs.Button {
			b := inputs.NewButton("checked", "On")
			b.SetVariant(theme.ButtonFilled)
			b.Checkable = true
			b.SetChecked(true)
			return b
		},
	}
}

// The split-button scenes are ButtonGroups, not Buttons, so they are
// registered beside All() rather than in it.
const (
	SplitFilledName   = "buttongroup-split-filled"
	SplitOutlinedName = "buttongroup-split-outlined"
	SplitOpenName     = "buttongroup-split-open"
)

func init() {
	scenes.Register(SplitFilledName, 320, 190, func() core.Widget { return newSplitScene("Split", false) })
	scenes.Register(SplitOutlinedName, 320, 190, func() core.Widget { return newSplitScene("SplitOutlined", false) })
	scenes.RegisterTop(SplitOpenName, 320, 190, func() core.Widget { return newSplitScene("Split", true) })
}

// splitScene hosts a Small split button and, when open, the menu its chevron
// opens, anchored under the whole group and painted through DrawOverlay (the
// headless harness calls it after the main tree).
type splitScene struct {
	*core.BaseWidget
	group *inputs.ButtonGroup
	menu  *inputs.Menu
	w, h  int
}

func newSplitScene(variant string, open bool) core.Widget {
	g := inputs.NewSplitButton("split", "Save", "Save and close", "Save as draft", "Duplicate")
	_ = catalog.ApplyVariant(g, "ButtonGroup", variant)
	g.SetSize(theme.ButtonSizeSmall)
	var items []menus.MenuItem
	for i, icon := range []string{theme.IconCheck, "draft", "content_copy"} {
		b := g.Button(i + 1)
		b.SetStartIcon(icon)
		items = append(items, menus.MenuItem{Label: b.Text, IconName: icon})
	}
	s := &splitScene{BaseWidget: core.NewBaseWidget("split_scene"), group: g, w: 304, h: 74}
	if open {
		s.h = 174
		s.menu = inputs.NewMenu("split_menu", items)
	}
	s.SetSelf(s)
	return s
}

func (s *splitScene) Measure(render.Constraints) render.Size { return render.Size{W: s.w, H: s.h} }

func (s *splitScene) Layout(r render.Rect) {
	s.SetBounds(r)
	sz := s.group.Measure(render.Constraints{MaxW: r.W, MaxH: r.H})
	s.group.Layout(render.Rect{X: r.X, Y: r.Y, W: sz.W, H: sz.H})
	if s.menu != nil {
		s.menu.ShowAnchored(s.group) // no-op once open
	}
}

func (s *splitScene) Draw(screen canvas.Surface) { s.group.Draw(screen) }

func (s *splitScene) DrawOverlay(screen canvas.Surface) {
	if s.menu != nil {
		s.menu.DrawOverlay(screen)
	}
}
