// Package chipshots provides Chip (MUI Chip) widget shot factories shared
// by the widget-shots binary and any inputs state-assertion tests.
// Covers the MUI Chip matrix: filled/outlined variants, the WidgetColor role
// sweep, the Soft status row and the ten Label palette slots, Small density,
// leading icon, the trailing delete affordance, the clickable hover state,
// and the selectable Filter chip (a row with two selected, and a selected
// chip whose check replaces its own icon).
package chipshots

import (
	"fmt"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// chipW and chipH are the one canvas every chip scene shares (the scenes
// registry keeps one canvas per widget): wide enough for the widest scene,
// the row of four Filter chips (two of them selected, each grown by its
// check), then the row of ten Label chips and the Soft status row.
const (
	chipW = 420
	chipH = 60
)

// Shot describes one Chip variant. Make returns the configured widget as a
// core.Widget so state tests can type-assert back to *inputs.Chip.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// chip builds a medium filled chip with the given label as the common base;
// each factory tweaks the public fields from there.
func chip(label string) *inputs.Chip { return inputs.NewChip("chip", label) }

// chipRow lays chips out side by side at the inline-chip gap, in a plain
// (unpainted, unpadded) container so the scene background is the page.
func chipRow(chips ...*inputs.Chip) core.Widget {
	row := inputs.NewContainer("chips")
	row.SetVariant(theme.ContainerPlain)
	row.SetLayout(layout.NewHorizontalLayout(theme.Active().Tokens.Space(theme.GapUnitTight)))
	for _, c := range chips {
		row.AddChild(c)
	}
	return row
}

// filterChip builds a Filter chip (the catalog builtin: Outlined, Clickable,
// Checkable) labelled label, selected when checked.
func filterChip(label string, checked bool) *inputs.Chip {
	c := inputs.NewChip("chip-"+label, label)
	if err := catalog.ApplyVariant(c, "Chip", "Filter"); err != nil {
		panic(err)
	}
	c.SetChecked(checked)
	return c
}

// All returns every Chip shot in stable order: the variant/color sweep
// first, then sizes, then the icon / delete / state affordances.
func All() []Shot {
	return []Shot{
		// ── Filled variant — WidgetColor role sweep ──────────────────────
		{
			Name: "chip-filled", W: chipW, H: chipH,
			Desc:   "Filled medium Chip, default color (WidgetColorDefault → an OnSurface wash at SoftContainerOpacity / OnSurface text). MUI's color=\"default\" pill.",
			Expect: "A 32dp-tall fully-rounded pill in a visible pale grey fill (darker than the page) with dark 'Filled' text, 12dp label padding each side. Corners are a true half-height radius (16dp).",
			Make:   func() core.Widget { return chip("Filled") },
		},
		{
			Name: "chip-filled-primary", W: chipW, H: chipH,
			Desc:   "Filled Chip with Color=Primary — the saturated brand pill.",
			Expect: "A Primary-tone (purple) pill with OnPrimary (white) 'Primary' text.",
			Make: func() core.Widget {
				c := chip("Primary")
				c.Color = inputs.WidgetColorPrimary
				return c
			},
		},
		{
			Name: "chip-filled-error", W: chipW, H: chipH,
			Desc:   "Filled Chip with Color=Error.",
			Expect: "An Error-tone (red) pill with OnError text.",
			Make: func() core.Widget {
				c := chip("Error")
				c.Color = inputs.WidgetColorError
				return c
			},
		},
		{
			Name: "chip-filled-success", W: chipW, H: chipH,
			Desc:   "Filled Chip with Color=Success.",
			Expect: "A Success-tone (green) pill with white text.",
			Make: func() core.Widget {
				c := chip("Success")
				c.Color = inputs.WidgetColorSuccess
				return c
			},
		},
		{
			Name: "chip-filled-warning", W: chipW, H: chipH,
			Desc:   "Filled Chip with Color=Warning.",
			Expect: "A Warning-tone (amber) pill with white text.",
			Make: func() core.Widget {
				c := chip("Warning")
				c.Color = inputs.WidgetColorWarning
				return c
			},
		},
		{
			Name: "chip-filled-info", W: chipW, H: chipH,
			Desc:   "Filled Chip with Color=Info (mapped to the Tertiary role).",
			Expect: "An Info/Tertiary-tone pill with its on-color text.",
			Make: func() core.Widget {
				c := chip("Info")
				c.Color = inputs.WidgetColorInfo
				return c
			},
		},

		// ── Outlined variant ─────────────────────────────────────────────
		{
			Name: "chip-outlined", W: chipW, H: chipH,
			Desc:   "Outlined medium Chip, default color: a transparent fill with a 1dp Outline-tone border.",
			Expect: "A transparent pill with a thin neutral 1dp border and dark 'Outlined' text. No fill — the surface shows through.",
			Make: func() core.Widget {
				c := chip("Outlined")
				c.ChipVariant = inputs.ChipOutlined
				return c
			},
		},
		{
			Name: "chip-outlined-primary", W: chipW, H: chipH,
			Desc:   "Outlined Chip with Color=Primary — border and text both take the Primary ink (Primary moved toward OnSurface until it reads as text on every surface).",
			Expect: "A transparent chip with a 1dp Primary-ink border and matching Primary-ink 'Primary' text.",
			Make: func() core.Widget {
				c := chip("Primary")
				c.ChipVariant = inputs.ChipOutlined
				c.Color = inputs.WidgetColorPrimary
				return c
			},
		},
		{
			Name: "chip-outlined-error", W: chipW, H: chipH,
			Desc:   "Outlined Chip with Color=Error — border and text in OnErrorContainer.",
			Expect: "A transparent chip with a 1dp dark-red (OnErrorContainer) border and matching dark-red text that reads at 4.5:1.",
			Make: func() core.Widget {
				c := chip("Error")
				c.ChipVariant = inputs.ChipOutlined
				c.Color = inputs.WidgetColorError
				return c
			},
		},

		// ── Soft variant — the status chip for tables ────────────────────
		{
			Name: "chip-soft-status", W: chipW, H: chipH,
			Desc:   "Soft Small Chips in a row, one per status colour (Success, Warning, Error, Info) and the neutral Default: each role's pale *Container fill under its On*Container ink, no ring. The status chip for table cells.",
			Expect: "Five short pills side by side: pale green, pale amber, pale red and pale blue fills with dark text of the same hue, then a pale grey 'Neutral' pill with dark text. Every fill is visible against the page; no borders.",
			Make: func() core.Widget {
				var chips []*inputs.Chip
				for _, r := range []struct {
					label string
					color inputs.WidgetColor
				}{
					{"Success", inputs.WidgetColorSuccess},
					{"Warning", inputs.WidgetColorWarning},
					{"Error", inputs.WidgetColorError},
					{"Info", inputs.WidgetColorInfo},
					{"Neutral", inputs.WidgetColorDefault},
				} {
					c := inputs.NewChip("chip-"+r.label, r.label)
					c.ChipVariant = inputs.ChipSoft
					c.ChipSize = inputs.ChipSizeSmall
					c.Color = r.color
					chips = append(chips, c)
				}
				return chipRow(chips...)
			},
		},

		// ── Label variant — tags from the categorical palette ────────────
		{
			Name: "chip-label-slots", W: chipW, H: chipH,
			Desc:   "Ten Label Chips (NewLabelChip), one per categorical palette slot 0-9, each labelled with its slot: the slot's Soft fill under its Ink.",
			Expect: "Ten short pills in a row, labelled 0 to 9, each a different pale hue with dark text of the same hue (at least 5:1). No borders; no two neighbours share a hue.",
			Make: func() core.Widget {
				var chips []*inputs.Chip
				for slot := 0; slot < theme.CategoricalCount; slot++ {
					chips = append(chips, inputs.NewLabelChip(fmt.Sprintf("chip-slot-%d", slot), fmt.Sprint(slot), slot))
				}
				return chipRow(chips...)
			},
		},

		// ── Size ─────────────────────────────────────────────────────────
		{
			Name: "chip-small", W: chipW, H: chipH,
			Desc:   "Filled Chip at Size=Small — MUI's size=\"small\" (24dp tall, 8dp label padding).",
			Expect: "A visibly shorter (24dp) pill than chip-filled, still fully rounded, with tighter horizontal padding.",
			Make: func() core.Widget {
				c := chip("Small")
				c.ChipSize = inputs.ChipSizeSmall
				return c
			},
		},
		{
			Name: "chip-small-outlined", W: chipW, H: chipH,
			Desc:   "Outlined Chip at Size=Small.",
			Expect: "A short 24dp transparent pill with a thin 1dp border — the small-density outlined variant.",
			Make: func() core.Widget {
				c := chip("Small")
				c.ChipVariant = inputs.ChipOutlined
				c.ChipSize = inputs.ChipSizeSmall
				return c
			},
		},

		// ── Leading icon ─────────────────────────────────────────────────
		{
			Name: "chip-icon", W: chipW, H: chipH,
			Desc:   "Filled Primary Chip with a leading Icon (\"home\"). The icon nestles ~5dp from the left edge, then the label.",
			Expect: "A Primary pill: a white 'home' glyph on the leading edge, a small gap, then white 'Home' text. The icon is vertically centered.",
			Make: func() core.Widget {
				c := chip("Home")
				c.Color = inputs.WidgetColorPrimary
				c.Icon = "home"
				return c
			},
		},
		{
			Name: "chip-icon-outlined", W: chipW, H: chipH,
			Desc:   "Outlined Primary Chip with a leading Icon — icon and text both in the Primary ink.",
			Expect: "A transparent chip with a 1dp Primary-ink border, a Primary-ink 'home' glyph, then 'Home' text in the same tone.",
			Make: func() core.Widget {
				c := chip("Home")
				c.ChipVariant = inputs.ChipOutlined
				c.Color = inputs.WidgetColorPrimary
				c.Icon = "home"
				return c
			},
		},

		// ── Delete affordance ────────────────────────────────────────────
		{
			Name: "chip-deletable", W: chipW, H: chipH,
			Desc:   "Filled Primary Chip with Deletable — a trailing Material 'close' glyph sits inside the pill, ~3dp from the right edge.",
			Expect: "A Primary pill: 'Deletable' text, a small gap, then a white ✕ glyph clearly INSIDE the pill near the right edge (not floating outside it).",
			Make: func() core.Widget {
				c := chip("Deletable")
				c.Color = inputs.WidgetColorPrimary
				c.Deletable = true
				return c
			},
		},
		{
			Name: "chip-deletable-outlined", W: chipW, H: chipH,
			Desc:   "Outlined default Chip with Deletable.",
			Expect: "A transparent bordered pill with 'Deletable' text and a trailing ✕ glyph inside the border, near the right edge.",
			Make: func() core.Widget {
				c := chip("Deletable")
				c.ChipVariant = inputs.ChipOutlined
				c.Deletable = true
				return c
			},
		},
		{
			Name: "chip-icon-deletable", W: chipW, H: chipH,
			Desc:   "Filled Primary Chip with BOTH a leading Icon and the trailing delete affordance — exercises symmetric leading/trailing slot reservation.",
			Expect: "A Primary pill: leading 'home' glyph, 'Home' text, then a trailing ✕ — all inside the pill, icon near the left edge and ✕ near the right.",
			Make: func() core.Widget {
				c := chip("Home")
				c.Color = inputs.WidgetColorPrimary
				c.Icon = "home"
				c.Deletable = true
				return c
			},
		},
		{
			Name: "chip-small-deletable", W: chipW, H: chipH,
			Desc:   "Small filled Chip with Deletable — verifies the delete glyph scales down with the 24dp pill.",
			Expect: "A short 24dp pill with 'Small' text and a proportionally smaller trailing ✕ inside the pill.",
			Make: func() core.Widget {
				c := chip("Small")
				c.ChipSize = inputs.ChipSizeSmall
				c.Deletable = true
				return c
			},
		},

		// ── States ───────────────────────────────────────────────────────
		{
			Name: "chip-clickable-hover", W: chipW, H: chipH,
			Desc:   "Clickable filled Chip forced into the hover state — the M3 hover state-layer overlays the fill.",
			Expect: "A neutral pill a little darker than the plain chip-filled: the hover state-layer opacity is added to the OnSurface wash.",
			Make: func() core.Widget {
				c := chip("Clickable")
				c.Clickable = true
				c.SetHovered(true)
				return c
			},
		},

		// ── Status chips — one per Tone ──────────────────────────────────
		{
			Name: "chip-status-chips", W: chipW, H: chipH,
			Desc:   "Six Status Chips (NewStatusChip) in a row, one per Tone (Info, Success, Warning, Error, Primary, Neutral), each with its standard icon and tone name.",
			Expect: "Six short 24dp pills side by side: pale blue with 'info' icon, pale green with 'check_circle', pale amber with 'warning', pale red with 'block', pale purple with 'star', and pale grey with 'radio_button_unchecked', each with dark text of the same hue.",
			Make: func() core.Widget {
				var chips []*inputs.Chip
				for _, t := range []inputs.Tone{inputs.ToneInfo, inputs.ToneSuccess, inputs.ToneWarning, inputs.ToneError, inputs.TonePrimary, inputs.ToneNeutral} {
					var icon string
					switch t {
					case inputs.ToneInfo:
						icon = "info"
					case inputs.ToneSuccess:
						icon = "check_circle"
					case inputs.ToneWarning:
						icon = "warning"
					case inputs.ToneError:
						icon = "block"
					case inputs.TonePrimary:
						icon = "star"
					case inputs.ToneNeutral:
						icon = "radio_button_unchecked"
					}
					chips = append(chips, inputs.NewStatusChip("status-"+icon, t.String(), icon, t))
				}
				return chipRow(chips...)
			},
		},

		// ── Selectable (Filter) chips ────────────────────────────────────
		{
			Name: "chip-filter-row", W: chipW, H: chipH,
			Desc:   "Four Filter chips in a row (Mine, Open, This week, Bugs), the first two selected: a selected chip is filled Primary under OnPrimary with a leading check and no outline; an unselected one is outlined.",
			Expect: "Four chips side by side: 'Mine' and 'Open' are solid Primary (purple) chips with white text and a white check glyph before the label, no border; 'This week' and 'Bugs' are transparent with a thin neutral outline and dark text, no icon.",
			Make: func() core.Widget {
				return chipRow(
					filterChip("Mine", true),
					filterChip("Open", true),
					filterChip("This week", false),
					filterChip("Bugs", false),
				)
			},
		},
		{
			Name: "chip-filter-selected-icon", W: chipW, H: chipH,
			Desc:   "A selected Filter chip whose own Icon is \"label\": while selected the check replaces the icon in the leading slot.",
			Expect: "One solid Primary chip with white 'Labelled' text led by a white check glyph (not the label/tag glyph), no border.",
			Make: func() core.Widget {
				c := filterChip("Labelled", true)
				c.Icon = "label"
				return c
			},
		},
	}
}
