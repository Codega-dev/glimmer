// Package spacershots provides Spacer (and its HSpacer / VSpacer
// flavours) shot factories shared by the widget-shots binary and the
// glimmer/display state-assertion tests. The shots exercise both the
// "standalone Spacer placeholder" rendering and the "Spacer reflows
// its siblings" composition pattern, plus the runtime no-op state.
package spacershots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one Spacer use case. Make returns the rendered widget
// — sometimes the Spacer itself, sometimes a Container that composes
// the spacer with sibling widgets (so the shot demonstrates the
// reflow effect Spacer exists for).
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' helper used by the state-
// assertion tests; same call as Make for this suite since Shot.Make
// already returns the generic widget type.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Spacer shot in stable order. Standalone shots
// first (so the rendered placeholder's dashed-border + arrows are
// auditable on their own), composition shots next (Spacer + siblings
// in horizontal / vertical / both-end framings), runtime-mode shots
// last (InDesigner=false and the tiny-bounds early-out).
func All() []Shot {
	return []Shot{
		// Standalone — the placeholder rendering on its own.
		shotDefault(),
		shotHSpacer(),
		shotVSpacer(),
		shotWide(),
		shotTall(),

		// Composition — Spacer pushing its siblings apart in a row /
		// column. These are the typical authoring shapes ("trailing
		// action button, leading menu, content between"), and they
		// also exercise the cross-axis stretch in the layout engine.
		shotHRowPushesButtons(),
		shotVColumnPushesInputs(),
		shotDoubleHSpacerCentersButton(),

		// Runtime — Draw is a no-op when InDesigner is false, which
		// is the production-app state. Shot demonstrates the
		// invariant by rendering an empty canvas (nothing leaks
		// through from a stale dashed border or arrow).
		shotRuntimeInvisible(),

		// Edge case — Spacer asked to render in a sub-4px box.
		// DrawSpacerPlaceholder early-returns; nothing should paint
		// (no half-dashes, no clipped arrowheads).
		shotTinyBounds(),
	}
}

// ── helpers ────────────────────────────────────────────────────────────

// sceneBox wraps a child widget and reports a fixed natural size, then
// lays the child out to that exact rect. Required because Spacer's
// natural Measure is 0×0 — without a fixed-size wrapper, the shot
// harness's "lay out at natural size, centered" path would collapse
// every spacer-only scene to a single pixel. Wrapping in sceneBox
// turns each scene into "render the child filling this region" which
// is the framing Spacer needs to display its placeholder.
type sceneBox struct {
	*core.BaseWidget
	child  core.Widget
	fixedW int
	fixedH int
}

func newSceneBox(id string, w, h int, child core.Widget) *sceneBox {
	s := &sceneBox{
		BaseWidget: core.NewBaseWidget(id),
		child:      child,
		fixedW:     w,
		fixedH:     h,
	}
	if child != nil {
		child.SetParent(s)
	}
	return s
}

func (b *sceneBox) Measure(_ render.Constraints) render.Size {
	return render.Size{W: b.fixedW, H: b.fixedH}
}

func (b *sceneBox) Layout(r render.Rect) {
	b.SetBounds(r)
	if b.child != nil {
		b.child.Layout(r)
	}
}

func (b *sceneBox) Draw(s canvas.Surface) {
	if b.child != nil {
		b.child.Draw(s)
	}
}

func (b *sceneBox) Children() []core.Widget { return []core.Widget{b.child} }

// hRow builds a small Horizontal layout container holding the given
// children. Used by composition shots so the Spacer sits inside a
// real row whose layout reflows around it.
func hRow(id string, children ...core.Widget) core.Widget {
	row := core.NewBaseWidget(id)
	row.SetLayout(layout.NewHorizontalLayout(8))
	for _, ch := range children {
		row.AddChild(ch)
	}
	return row
}

// vCol mirrors hRow for vertical layouts.
func vCol(id string, children ...core.Widget) core.Widget {
	col := core.NewBaseWidget(id)
	col.SetLayout(layout.NewVerticalLayout(8))
	for _, ch := range children {
		col.AddChild(ch)
	}
	return col
}

// inDesigner marks the spacer visible in designer mode (the canvas
// would normally do this when materializing a Spacer in the
// designer; shots set it explicitly because there's no canvas).
func inDesigner(s *inputs.Spacer) *inputs.Spacer {
	s.InDesigner = true
	return s
}

// scene wraps a shot's "outer widget" in a sceneBox sized to the
// shot's scene dimensions minus the 8px-each-side inset the
// widget-shots harness applies. Use this at the end of every Make.
func scene(w, h int, inner core.Widget) core.Widget {
	const inset = 8
	return newSceneBox("scene", w-2*inset, h-2*inset, inner)
}

// ── standalone shots ───────────────────────────────────────────────────

func shotDefault() Shot {
	const W, H = 200, 120
	return Shot{
		Name: "spacer-default", W: 480, H: 320,
		Desc:   "Default Spacer via NewSpacer — 2D stretch (StretchH=1, StretchV=1) with InDesigner enabled so the placeholder paints. With no host layout (parent isn't a VerticalLayout), the chrome commits to a single horizontal spring rather than a doubled cross that reads as a box.",
		Expect: "Centered placeholder filling most of the canvas. A single horizontal coil spring ↔ anchored between two end plates, centred vertically with a fixed thin amplitude.",
		Make: func() core.Widget {
			return scene(W, H, inDesigner(inputs.NewSpacer("spacer-default")))
		},
	}
}

func shotHSpacer() Shot {
	const W, H = 200, 80
	return Shot{
		Name: "spacer-hspacer", W: 480, H: 320,
		Desc:   "NewSpacer — horizontal-only stretch (StretchH=1, StretchV=0). Equivalent to MUI Box sx={{ flexGrow: 1 }} inside a Stack direction='row'. Standalone here so only the H arrow is visible.",
		Expect: "Centered placeholder. Dashed border in Tokens.Outline on all four edges. A single horizontal arrow ↔ at the vertical center; no vertical arrow.",
		Make: func() core.Widget {
			return scene(W, H, inDesigner(inputs.NewSpacer("spacer-hspacer")))
		},
	}
}

func shotVSpacer() Shot {
	const W, H = 100, 200
	return Shot{
		Name: "spacer-vspacer", W: 480, H: 320,
		Desc:   "NewSpacer — vertical-only stretch (StretchH=0, StretchV=1). The Stack direction='column' counterpart to HSpacer. Standalone here so only the V arrow is visible.",
		Expect: "Centered placeholder. Dashed border in Tokens.Outline on all four edges. A single vertical arrow ↕ at the horizontal center; no horizontal arrow.",
		Make: func() core.Widget {
			return scene(W, H, inDesigner(inputs.NewSpacer("spacer-vspacer")))
		},
	}
}

func shotWide() Shot {
	const W, H = 480, 64
	return Shot{
		Name: "spacer-wide", W: 480, H: 320,
		Desc:   "HSpacer at a wide-and-short aspect — checks that the horizontal arrow shaft scales with width while staying centered vertically. The arrow shaft uses the shaftMargin constant capped at b.W/2-3, so on a 480px-wide cell the shaft is centered around the rect midpoint with the arrowheads near the edges.",
		Expect: "Wide dashed-border rectangle filling the canvas. A horizontal arrow ↔ exactly centered along the rect's mid-line. The arrowheads sit a few pixels from each end of the shaft, not at the very edge.",
		Make: func() core.Widget {
			return scene(W, H, inDesigner(inputs.NewSpacer("spacer-wide")))
		},
	}
}

func shotTall() Shot {
	const W, H = 80, 320
	return Shot{
		Name: "spacer-tall", W: 480, H: 320,
		Desc:   "VSpacer at a tall-and-narrow aspect — the column counterpart to spacer-wide. Verifies the vertical-arrow shaft length scales with height and stays centered horizontally.",
		Expect: "Narrow dashed-border rectangle filling the canvas vertically. A vertical arrow ↕ centered along the rect's mid-line. Arrowheads near top and bottom edges.",
		Make: func() core.Widget {
			return scene(W, H, inDesigner(inputs.NewSpacer("spacer-tall")))
		},
	}
}

// ── composition shots ──────────────────────────────────────────────────

func shotHRowPushesButtons() Shot {
	const W, H = 480, 80
	return Shot{
		Name: "spacer-h-row-pushes-buttons", W: 480, H: 320,
		Desc:   "Horizontal row of [Button, HSpacer, Button]. Demonstrates the typical 'leading action + trailing action with content between' authoring pattern — the HSpacer claims all leftover row width (StretchH=1) and pushes the two Buttons to opposite ends of the row.",
		Expect: "Two filled-tonal Buttons labeled 'Cancel' and 'Submit'. Cancel sits at the LEFT edge of the canvas, Submit at the RIGHT. Between them, a wide dashed-border Spacer placeholder with a horizontal arrow ↔ in the center. The Spacer's dashed border is clearly readable in Tokens.Outline.",
		Make: func() core.Widget {
			cancel := inputs.NewButton("cancel", "Cancel")
			cancel.SetVariant(theme.ButtonFilled)
			submit := inputs.NewButton("submit", "Submit")
			submit.SetVariant(theme.ButtonFilled)
			return scene(W, H, hRow("spacer-h-row",
				cancel,
				inDesigner(inputs.NewSpacer("spacer-mid")),
				submit,
			))
		},
	}
}

func shotVColumnPushesInputs() Shot {
	const W, H = 360, 320
	return Shot{
		Name: "spacer-v-column-pushes-inputs", W: 480, H: 320,
		Desc:   "Vertical column of [TextInput, VSpacer, TextInput]. Mirrors spacer-h-row-pushes-buttons on the cross axis: the VSpacer (StretchV=1) consumes the leftover column height and pushes the two TextInputs to top and bottom.",
		Expect: "A TextInput field at the TOP of the canvas, another at the BOTTOM. The vertical space between them is the Spacer placeholder — dashed border, centered vertical arrow ↕. Both TextInputs span the full width because the VerticalLayout's default cross-align stretches children horizontally.",
		Make: func() core.Widget {
			head := inputs.NewTextInput("name")
			head.SetLabel("Name")
			foot := inputs.NewTextInput("notes")
			foot.SetLabel("Notes")
			return scene(W, H, vCol("spacer-v-column",
				head,
				inDesigner(inputs.NewSpacer("spacer-mid-v")),
				foot,
			))
		},
	}
}

func shotDoubleHSpacerCentersButton() Shot {
	const W, H = 480, 80
	return Shot{
		Name: "spacer-double-h-centers-button", W: 480, H: 320,
		Desc:   "Two HSpacers flanking a single Button: [HSpacer, Button, HSpacer]. Each HSpacer claims StretchH=1, so the leftover row width splits evenly between them — the Button ends up centered. Common pattern for 'center one element in a horizontal stack'.",
		Expect: "A single filled-tonal Button labeled 'Center Me' sitting exactly at the horizontal center of the canvas. Equal-width dashed-border Spacer placeholders flanking it on the left and right, each with a centered horizontal arrow ↔.",
		Make: func() core.Widget {
			btn := inputs.NewButton("center", "Center Me")
			btn.SetVariant(theme.ButtonFilled)
			return scene(W, H, hRow("spacer-double-h",
				inDesigner(inputs.NewSpacer("spacer-left")),
				btn,
				inDesigner(inputs.NewSpacer("spacer-right")),
			))
		},
	}
}

// ── runtime / edge-case shots ──────────────────────────────────────────

func shotRuntimeInvisible() Shot {
	const W, H = 200, 120
	return Shot{
		Name: "spacer-runtime-invisible", W: 480, H: 320,
		Desc:   "Default Spacer with InDesigner LEFT FALSE — the production-app state. Spacer.Draw early-returns before any rasterization, so nothing should paint. Proves the runtime no-op invariant that lets the same Spacer instance live in a finished app without leaking debug chrome onto the user's UI.",
		Expect: "Completely empty canvas — the surface fill is the only thing rendered. No dashed border. No arrows. If anything paints, the invariant has regressed.",
		Make: func() core.Widget {
			// Explicitly do NOT call inDesigner here.
			return scene(W, H, inputs.NewSpacer("spacer-runtime"))
		},
	}
}

func shotTinyBounds() Shot {
	const W, H = 200, 80
	return Shot{
		Name: "spacer-tiny-bounds", W: 480, H: 320,
		Desc:   "HSpacer between two Buttons in a Horizontal layout. The Buttons claim most of the row's natural width; with the layout's distributeStretch path the HSpacer ends up with the remaining width — only a few px on this narrow scene. Spacer.Draw early-returns on bounds with W < 4 || H < 4. The shot asserts that the early-out doesn't leak a half-dash or stranded arrowhead at the edge of the row.",
		Expect: "Two filled-tonal Buttons rendered tightly side-by-side, with the HSpacer's tiny remaining width between them (it may be too small to render anything). NO half-dashes, NO stranded arrowheads, NO stray pixels — the Spacer's early-out leaves the gap clean.",
		Make: func() core.Widget {
			a := inputs.NewButton("a", "A")
			a.SetVariant(theme.ButtonFilled)
			b := inputs.NewButton("b", "B")
			b.SetVariant(theme.ButtonFilled)
			return scene(W, H, hRow("spacer-tiny",
				a,
				inDesigner(inputs.NewSpacer("spacer-zero")),
				b,
			))
		},
	}
}
