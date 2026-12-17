// Package layoutshots provides Layout (VerticalLayout, HorizontalLayout,
// GridLayout, WrapLayout) widget shot factories. Each shot hosts a mix of
// real widgets — buttons, text inputs, chips, switches, avatars — inside
// a Container with the layout under test, so the sizing rules
// (natural, stretch weights, Min/Max clamps, the stretch-only shrink and the
// overflow the host clips or scrolls, cross-axis alignment, padding) are
// visible against familiar children.
package layoutshots

import (
	"image"
	"image/color"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one Layout variant. Make returns the configured
// Container so state tests can introspect children's Bounds().
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Layout shot in stable order, grouped by layout kind.
func All() []Shot {
	return []Shot{
		// VerticalLayout
		shotVerticalNatural(),
		shotVerticalStretchOne(),
		shotVerticalStretchWeighted(),
		shotVerticalStretchMaxClamp(),
		shotVerticalShrinkOverflow(),
		shotVerticalShrinkMinFloor(),
		shotVerticalCrossStart(),
		shotVerticalCrossCenter(),
		shotVerticalCrossEnd(),
		shotVerticalPadding(),

		// HorizontalLayout
		shotHorizontalNatural(),
		shotHorizontalStretchMiddle(),
		shotHorizontalStretchWeighted(),
		shotHorizontalCrossCenter(),
		shotHorizontalCrossEnd(),

		// GridLayout
		shotGrid3Col(),
		shotGridRowStretch(),
		shotGridSparse(),
		shotGridMixedWidths(),
		shotGridAutofitWide(),
		shotGridAutofitNarrow(),

		// WrapLayout
		shotWrapMultiRow(),
		shotWrapNarrow(),

		// Squashed / not-enough-space
		shotWidgetsTooNarrow(),
		shotWidgetsTooShort(),

		// Hug, then scroll: non-stretch children keep their natural size and
		// the scrolling host takes the overflow
		shotColumnHugScroll(),

		// Fixed size keeps its size: a fixed Container left at Overflow
		// Default clips and scrolls content that is larger, in a row and in a
		// column
		shotFixedSizeRow(),
		shotFixedSizeColumn(),

		// Fixed-width next to stretch, at two screen sizes
		shotStretchVsFixedNarrow(),
		shotStretchVsFixedWide(),

		// Three-way stretch weights 1 : 2 : 3
		shotHorizontalStretch123(),

		// Responsive breakpoint demo — same Responsive widget at three widths
		shotBreakpointXs(),
		shotBreakpointMd(),
		shotBreakpointXl(),

		// LayoutStack (stack — children overlap in one area, each placed by alignment)
		shotLayoutStackHero(),
	}
}

// hostMinW / hostMinH force the Container to claim the canvas instead of
// shrinking to its children's natural size, so stretch/shrink behaviour
// has visible room to act.
func host(id string, minW, minH int, l core.Layout, children ...core.Widget) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerOutlined)
	c.Base().Hints.Min = render.Size{W: minW, H: minH}
	c.SetLayout(l)
	for _, ch := range children {
		c.AddChild(ch)
	}
	return c
}

// stretchH / stretchV set the main-axis stretch weight on a widget so a
// layout's distributeStretch can hand it leftover space.
func stretchH(w core.Widget, weight int) core.Widget {
	w.Base().Hints.StretchH = weight
	return w
}
func stretchV(w core.Widget, weight int) core.Widget {
	w.Base().Hints.StretchV = weight
	return w
}

// minH / maxH set vertical hint bounds (floor / ceiling) on a widget.
func minH(w core.Widget, v int) core.Widget {
	w.Base().Hints.Min.H = v
	return w
}
func maxH(w core.Widget, v int) core.Widget {
	w.Base().Hints.Max.H = v
	return w
}

// btn / input / chip / avatar / sw are tiny constructors that keep the
// shot factories readable.
func btn(id, label string) core.Widget {
	b := inputs.NewButton(id, label)
	b.SetVariant(theme.ButtonFilled)
	return b
}
func input(id, label string) core.Widget {
	t := inputs.NewTextInput(id)
	t.SetLabel(label)
	return t
}
func chip(id, label string) core.Widget  { return inputs.NewChip(id, label) }
func avatar(id, init string) core.Widget { return inputs.NewAvatar(id, init) }
func sw(id string, on bool) core.Widget {
	s := inputs.NewSwitchGroup(id, "Off", "On")
	s.SetSwitchOn(on)
	return s
}
func label(id, text string) core.Widget { return inputs.NewLabel(id, text) }

// ── VerticalLayout shots ─────────────────────────────────────────────────

func shotVerticalNatural() Shot {
	return Shot{
		Name: "layout-vertical-natural", W: 320, H: 220,
		Desc:   "VerticalLayout spacing=8 with three real widgets — TextInput, Button, Chip — at their natural heights. No StretchV set on any child; the unused vertical space accumulates at the bottom.",
		Expect: "Three widgets stacked top-down with 8px gaps. The TextInput, Button and Chip take their natural heights (~56, ~40, ~32) — empty space remains BELOW the chip because nothing claims vertical stretch.",
		Make: func() core.Widget {
			return host("v", 280, 200, layout.NewVerticalLayout(8),
				input("t", "Name"),
				btn("b", "Continue"),
				chip("c", "Optional"),
			)
		},
	}
}

func shotVerticalStretchOne() Shot {
	return Shot{
		Name: "layout-vertical-stretch-one", W: 320, H: 240,
		Desc:   "Same three widgets, but the middle Button has StretchV=1. Leftover vertical space goes to the button — it grows tall.",
		Expect: "TextInput at top (natural height), Button in the middle stretched to ABSORB ALL leftover vertical space, Chip pinned to the bottom at natural height.",
		Make: func() core.Widget {
			return host("v", 280, 220, layout.NewVerticalLayout(8),
				input("t", "Name"),
				stretchV(btn("b", "Stretchy"), 1),
				chip("c", "Bottom"),
			)
		},
	}
}

func shotVerticalStretchWeighted() Shot {
	return Shot{
		Name: "layout-vertical-stretch-weighted", W: 320, H: 280,
		Desc:   "Three Buttons with StretchV weights 1 : 2 : 1. Leftover vertical space splits proportionally — the middle button claims half, the outer two split the rest.",
		Expect: "Three full-width buttons; the MIDDLE button is roughly TWICE the height of the top/bottom buttons, with 8px gaps between them. The three heights together fill the container.",
		Make: func() core.Widget {
			return host("v", 280, 260, layout.NewVerticalLayout(8),
				stretchV(btn("b1", "One"), 1),
				stretchV(btn("b2", "Two (heavier)"), 2),
				stretchV(btn("b3", "Three"), 1),
			)
		},
	}
}

func shotVerticalStretchMaxClamp() Shot {
	return Shot{
		Name: "layout-vertical-stretch-max", W: 320, H: 260,
		Desc:   "StretchV=1 child with Hints.Max.H=60 — the stretch weight tries to claim leftover space but the Max clamps growth at 60. The unclaimed remainder stays below.",
		Expect: "TextInput at top (natural), Button in middle capped at ~60px tall (Max.H bites BEFORE the layout fills the area), Chip at bottom natural. Empty space SITS BELOW the chip because Max.H prevented the button from absorbing all leftover.",
		Make: func() core.Widget {
			b := btn("b", "Capped at 60")
			stretchV(b, 1)
			maxH(b, 60)
			return host("v", 280, 240, layout.NewVerticalLayout(8),
				input("t", "Name"),
				b,
				chip("c", "Bottom"),
			)
		},
	}
}

func shotVerticalShrinkOverflow() Shot {
	return Shot{
		Name: "layout-vertical-shrink", W: 320, H: 140,
		Desc:   "Four buttons whose natural heights exceed the container. None of them stretches, so none gives up height: only stretch children absorb a shortfall, and every other child keeps its natural size. The overflow is the host's — a non-scrolling Container clips it at its edge.",
		Expect: "Four buttons stacked top-down, each at its FULL natural ~40px with 8px gaps. The column runs past the container's bottom edge and is CLIPPED there: the last button(s) are cut off or not visible at all, and nothing paints below the container's outline.",
		Make: func() core.Widget {
			return host("v", 280, 120, layout.NewVerticalLayout(8),
				btn("b1", "One"), btn("b2", "Two"), btn("b3", "Three"), btn("b4", "Four"),
			)
		},
	}
}

func shotVerticalShrinkMinFloor() Shot {
	return Shot{
		Name: "layout-vertical-shrink-min-floor", W: 320, H: 120,
		Desc:   "A stretch child absorbs the shortfall: the same four buttons as layout-vertical-shrink, but the first has StretchV=1 and Hints.Min.H=24. When the area is short only stretch children give up space, down to their Hints.Min; the three non-stretch buttons keep their natural height. Whatever the stretch child cannot absorb past its floor still overflows, clipped by the host.",
		Expect: "The first button is visibly SHORTER than the others — squeezed toward its 24px floor. Buttons Two, Three and Four keep their full natural ~40px height; the column still runs past the container's bottom edge and is clipped there.",
		Make: func() core.Widget {
			b1 := btn("b1", "Stretch, min 24")
			stretchV(b1, 1)
			minH(b1, 24)
			return host("v", 280, 100, layout.NewVerticalLayout(8),
				b1, btn("b2", "Two"), btn("b3", "Three"), btn("b4", "Four"),
			)
		},
	}
}

func shotVerticalCrossStart() Shot {
	return Shot{
		Name: "layout-vertical-cross-start", W: 320, H: 200,
		Desc:   "VerticalLayout with CrossAlign=AlignStart. Narrow widgets (Chip, switch group) sit LEFT-aligned at their natural width instead of stretching to the container's full width.",
		Expect: "Three rows, each containing a narrow widget LEFT-aligned at the container's left edge. There is visible empty space to the RIGHT of each child.",
		Make: func() core.Widget {
			v := layout.NewVerticalLayout(12)
			v.CrossAlign = core.AlignStart
			return host("v", 300, 180, v,
				chip("c1", "left"),
				sw("s", true),
				chip("c2", "also left"),
			)
		},
	}
}

func shotVerticalCrossCenter() Shot {
	return Shot{
		Name: "layout-vertical-cross-center", W: 320, H: 200,
		Desc:   "VerticalLayout with CrossAlign=AlignCenter. Same narrow widgets are CENTERED horizontally — equal empty space on both sides.",
		Expect: "Three rows; each narrow widget sits at the horizontal CENTER with equal margin on left and right.",
		Make: func() core.Widget {
			v := layout.NewVerticalLayout(12)
			v.CrossAlign = core.AlignCenter
			return host("v", 300, 180, v,
				chip("c1", "centered"),
				sw("s", true),
				chip("c2", "also centered"),
			)
		},
	}
}

func shotVerticalCrossEnd() Shot {
	return Shot{
		Name: "layout-vertical-cross-end", W: 320, H: 200,
		Desc:   "VerticalLayout with CrossAlign=AlignEnd. Narrow widgets are RIGHT-aligned, with empty space to their left.",
		Expect: "Three rows; each narrow widget sits flush to the container's RIGHT edge with empty space on the left.",
		Make: func() core.Widget {
			v := layout.NewVerticalLayout(12)
			v.CrossAlign = core.AlignEnd
			return host("v", 300, 180, v,
				chip("c1", "right"),
				sw("s", true),
				chip("c2", "also right"),
			)
		},
	}
}

func shotVerticalPadding() Shot {
	return Shot{
		Name: "layout-vertical-padding", W: 320, H: 240,
		Desc:   "VerticalLayout with InnerPadding 24px on all sides. Inner area is the container minus 24px on each edge; children render INSIDE that inset.",
		Expect: "Three widgets stacked inside a visible padding rim — there's ~24px of empty container surface around the children on every side.",
		Make: func() core.Widget {
			v := layout.NewVerticalLayout(8)
			v.InnerPadding = render.Box{Left: 24, Top: 24, Right: 24, Bottom: 24}
			return host("v", 300, 200, v,
				input("t", "Padded"),
				btn("b", "Inside"),
				chip("c", "Tag"),
			)
		},
	}
}

// ── HorizontalLayout shots ───────────────────────────────────────────────

func shotHorizontalNatural() Shot {
	return Shot{
		Name: "layout-horizontal-natural", W: 480, H: 100,
		Desc:   "HorizontalLayout spacing=12 with three real widgets at natural widths — no StretchH set; unused horizontal space pools on the right.",
		Expect: "Avatar, Button, Chip in a left-to-right row, each at natural width. Empty space sits to the RIGHT of the chip because nothing claims horizontal stretch.",
		Make: func() core.Widget {
			return host("h", 440, 80, layout.NewHorizontalLayout(12),
				avatar("a", "RS"),
				btn("b", "Confirm"),
				chip("c", "Optional"),
			)
		},
	}
}

func shotHorizontalStretchMiddle() Shot {
	return Shot{
		Name: "layout-horizontal-stretch-middle", W: 520, H: 100,
		Desc:   "Avatar / TextInput / Button row — the TextInput has StretchH=1 and absorbs all leftover horizontal space.",
		Expect: "Avatar pinned LEFT at natural width, TextInput stretched to fill the middle and absorb leftover space, Button pinned RIGHT at natural width.",
		Make: func() core.Widget {
			return host("h", 480, 80, layout.NewHorizontalLayout(12),
				avatar("a", "RS"),
				stretchH(input("t", "Search"), 1),
				btn("b", "Go"),
			)
		},
	}
}

func shotHorizontalStretchWeighted() Shot {
	return Shot{
		Name: "layout-horizontal-stretch-weighted", W: 520, H: 100,
		Desc:   "Three Buttons with StretchH weights 1 : 2 : 1. Leftover horizontal space splits proportionally.",
		Expect: "Three buttons across the row; the MIDDLE button is roughly TWICE the width of the left/right buttons.",
		Make: func() core.Widget {
			return host("h", 480, 80, layout.NewHorizontalLayout(12),
				stretchH(btn("b1", "Left"), 1),
				stretchH(btn("b2", "Middle is wider"), 2),
				stretchH(btn("b3", "Right"), 1),
			)
		},
	}
}

func shotHorizontalCrossCenter() Shot {
	return Shot{
		Name: "layout-horizontal-cross-center", W: 480, H: 140,
		Desc:   "HorizontalLayout with CrossAlign=AlignCenter. Mixed-height widgets (Avatar 40, TextInput ~56, switch group ~40) are CENTERED vertically inside the row.",
		Expect: "Avatar, TextInput and switch group in a row; each is vertically CENTERED. The switch group and Avatar (shorter than the TextInput) sit visibly mid-band, not at the top.",
		Make: func() core.Widget {
			h := layout.NewHorizontalLayout(16)
			h.CrossAlign = core.AlignCenter
			return host("h", 440, 120, h,
				avatar("a", "JK"),
				input("t", "Email"),
				sw("s", true),
			)
		},
	}
}

func shotHorizontalCrossEnd() Shot {
	return Shot{
		Name: "layout-horizontal-cross-end", W: 480, H: 140,
		Desc:   "HorizontalLayout with CrossAlign=AlignEnd. Same mixed-height widgets are BOTTOM-aligned — their bottom edges line up.",
		Expect: "Avatar, TextInput and switch group with their BOTTOM EDGES on the same baseline. The shorter widgets (Avatar, switch group) sit lower than the TextInput's top.",
		Make: func() core.Widget {
			h := layout.NewHorizontalLayout(16)
			h.CrossAlign = core.AlignEnd
			return host("h", 440, 120, h,
				avatar("a", "JK"),
				input("t", "Email"),
				sw("s", true),
			)
		},
	}
}

// ── GridLayout shots ─────────────────────────────────────────────────────

func shotGrid3Col() Shot {
	return Shot{
		Name: "layout-grid-3col", W: 460, H: 220,
		Desc:   "GridLayout with 3 columns, spacing 12×12. Nine buttons fill three rows uniformly.",
		Expect: "A 3×3 grid of buttons. Columns are equal-width (each cell stretches horizontally because HorizontalLayout's CrossAlign defaults to Stretch); rows are equal-height; 12px gaps both ways.",
		Make: func() core.Widget {
			g := layout.NewGridLayout(3, 12, 12)
			c := inputs.NewContainer("g")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 420, H: 200}
			c.SetLayout(g)
			for i := 1; i <= 9; i++ {
				g.Add(btn("b", "Cell"))
			}
			return c
		},
	}
}

func shotGridRowStretch() Shot {
	return Shot{
		Name: "layout-grid-row-stretch", W: 460, H: 260,
		Desc:   "3-column grid where the MIDDLE row has buttons with StretchV=1 — the grid hands leftover vertical space to that row.",
		Expect: "Three rows of three buttons. The MIDDLE row is visibly TALLER than the top and bottom rows because StretchV claimed the leftover height.",
		Make: func() core.Widget {
			g := layout.NewGridLayout(3, 12, 12)
			c := inputs.NewContainer("g")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 420, H: 240}
			c.SetLayout(g)
			// Row 0
			g.Add(btn("a1", "A"))
			g.Add(btn("a2", "B"))
			g.Add(btn("a3", "C"))
			// Row 1 — stretchy
			g.Add(stretchV(btn("b1", "Tall"), 1))
			g.Add(stretchV(btn("b2", "Tall"), 1))
			g.Add(stretchV(btn("b3", "Tall"), 1))
			// Row 2
			g.Add(btn("c1", "X"))
			g.Add(btn("c2", "Y"))
			g.Add(btn("c3", "Z"))
			return c
		},
	}
}

func shotGridSparse() Shot {
	return Shot{
		Name: "layout-grid-sparse", W: 460, H: 220,
		Desc:   "GridLayout populated via AddAt with gaps — column 0 of row 1 and column 2 of row 2 are empty. The grid leaves those slots blank instead of collapsing.",
		Expect: "A 3-column grid with VISIBLE GAPS where nothing was placed. The remaining cells still align to their original column positions — sparse placement does NOT pack-left.",
		Make: func() core.Widget {
			g := layout.NewGridLayout(3, 12, 12)
			c := inputs.NewContainer("g")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 420, H: 200}
			c.SetLayout(g)
			g.AddAt(0, 0, btn("00", "0,0"))
			g.AddAt(0, 1, btn("01", "0,1"))
			g.AddAt(0, 2, btn("02", "0,2"))
			// row 1 col 0 left empty
			g.AddAt(1, 1, btn("11", "1,1"))
			g.AddAt(1, 2, btn("12", "1,2"))
			g.AddAt(2, 0, btn("20", "2,0"))
			g.AddAt(2, 1, btn("21", "2,1"))
			// row 2 col 2 left empty
			return c
		},
	}
}

// autofitGrid builds the tree both auto-fit shots share: an auto-fit grid of
// six Outlined Cards (a Caption and a Title Label each; the third carries one
// extra Body Label) and a seventh Card spanning the full row.
func autofitGrid() core.Widget {
	tk := theme.Active().Tokens
	g := layout.NewAutoGridLayout(tk.Space(55), tk.Space(4), tk.Space(4))
	c := inputs.NewContainer("g")
	c.SetVariant(theme.ContainerOutlined)
	c.SetLayout(g)
	card := func(i int, extra, full bool) core.Widget {
		k := inputs.NewCard("card" + itoa(i))
		k.SetCardVariant(inputs.CardOutlined)
		cap := inputs.NewLabel("cap"+itoa(i), "Caption "+itoa(i))
		cap.Typography = theme.UITextStyleCaption
		ttl := inputs.NewLabel("ttl"+itoa(i), "Title "+itoa(i))
		ttl.Typography = theme.UITextStyleTitle
		k.AddChild(cap)
		k.AddChild(ttl)
		if extra {
			k.AddChild(inputs.NewLabel("body"+itoa(i), "One extra line of body text"))
		}
		if full {
			k.SetGridSpan(core.SpanFull)
		}
		return k
	}
	for i := 1; i <= 6; i++ {
		c.AddChild(card(i, i == 3, false))
	}
	c.AddChild(card(7, false, true))
	return c
}

func shotGridAutofitWide() Shot {
	return Shot{
		Name: "layout-grid-autofit-wide", W: 1000, H: 360,
		Desc:   "Auto-fit GridLayout (Space(55) minimum column) of six Outlined Cards and a seventh Card spanning the full row, in a 1000px-wide host.",
		Expect: "Four columns: cards 1-4 on the first row, cards 5-6 on the second with two empty tracks; the third card is taller and its row-mates stretch to match; the seventh card runs across the whole row.",
		Make:   autofitGrid,
	}
}

func shotGridAutofitNarrow() Shot {
	return Shot{
		Name: "layout-grid-autofit-narrow", W: 420, H: 760,
		Desc:   "The same auto-fit GridLayout in a 420px-wide host: the column count follows the width.",
		Expect: "One column: all seven cards stacked at the full inner width, the third taller than the rest.",
		Make:   autofitGrid,
	}
}

func shotGridMixedWidths() Shot {
	return Shot{
		Name: "layout-grid-mixed-widths", W: 480, H: 200,
		Desc:   "GridLayout hosting Chips of varying label widths in 3 columns. Because HorizontalLayout's CrossAlign=Stretch, each column gets equal width regardless of the chip's natural width.",
		Expect: "A 3×2 grid of chips. Even though chip labels vary in length, the chips align into EQUAL-WIDTH columns — the layout stretches narrow chips and they appear pinned to the cell's full width.",
		Make: func() core.Widget {
			g := layout.NewGridLayout(3, 12, 12)
			c := inputs.NewContainer("g")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 440, H: 180}
			c.SetLayout(g)
			labels := []string{"S", "Medium Tag", "x", "Quite Long Label", "Mid", "OK"}
			for i, l := range labels {
				g.Add(chip("c"+itoa(i), l))
			}
			return c
		},
	}
}

// ── WrapLayout shots ─────────────────────────────────────────────────────

func shotWrapMultiRow() Shot {
	return Shot{
		Name: "layout-wrap-multi-row", W: 480, H: 180,
		Desc:   "WrapLayout with spacingX=8, spacingY=8 hosting a stream of chips of varying widths. Chips flow left-to-right and WRAP when the next chip would exceed the container's width.",
		Expect: "Chips packed left-to-right; when a chip won't fit, it wraps to the next row. Rows are evenly spaced 8px vertically; chips 8px apart horizontally.",
		Make: func() core.Widget {
			labels := []string{"Apple", "Banana", "Cherry", "Date", "Elderberry", "Fig", "Grape", "Honeydew", "Kiwi", "Lemon", "Mango", "Nectarine"}
			children := make([]core.Widget, len(labels))
			for i, l := range labels {
				children[i] = chip("c"+itoa(i), l)
			}
			return host("w", 440, 160, layout.NewWrapLayout(8, 8), children...)
		},
	}
}

func shotWrapNarrow() Shot {
	return Shot{
		Name: "layout-wrap-narrow", W: 300, H: 220,
		Desc:   "Same chip stream as layout-wrap-multi-row but in a narrower container — fewer chips fit per row, so the layout wraps into more, shorter rows.",
		Expect: "The same chips, but visibly more rows than the wider variant — typical 2 chips per row instead of 4–5. Last row is partially filled (ragged trailing edge).",
		Make: func() core.Widget {
			labels := []string{"Apple", "Banana", "Cherry", "Date", "Elderberry", "Fig", "Grape", "Honeydew"}
			children := make([]core.Widget, len(labels))
			for i, l := range labels {
				children[i] = chip("c"+itoa(i), l)
			}
			return host("w", 260, 200, layout.NewWrapLayout(8, 8), children...)
		},
	}
}

// ── Squashed / not-enough-space ──────────────────────────────────────────

func shotWidgetsTooNarrow() Shot {
	return Shot{
		Name: "layout-widgets-too-narrow", W: 200, H: 220,
		Desc:   "A vertical stack of real widgets (TextInput, Button, Chip, switch group) inside a Container narrower than any of them would naturally take. CrossAlign defaults to Stretch so each child reports its natural intrinsic width but is laid out at the container's tight width.",
		Expect: "Every widget renders SQUASHED to the container's width — labels truncate or wrap, chip text gets clipped at the pill edge, the TextInput's helper area collapses. The point is to verify nothing crashes when widgets are forced below their natural width.",
		Make: func() core.Widget {
			return host("vn", 160, 200, layout.NewVerticalLayout(8),
				input("t", "Long label that won't fit"),
				btn("b", "A button with a long label"),
				chip("c", "Chip with too much label"),
				sw("s", true),
			)
		},
	}
}

func shotWidgetsTooShort() Shot {
	return Shot{
		Name: "layout-widgets-too-short", W: 320, H: 80,
		Desc:   "A horizontal row of widgets given less HEIGHT than they naturally want (TextInput needs ~56 with label + helper line). Height is this row's CROSS axis, so the stretch-only shrink rule (a main-axis rule) does not apply: under CrossAlign=Stretch every child is laid at the row's height, the same as before. On the main axis (width) only the StretchH TextInput gives up space; the Avatar and the Button keep their natural width.",
		Expect: "Avatar, TextInput and Button on one row. The TextInput is visibly SHORTER than usual — label/helper bands collapse; Avatar and Button still render but the row is tight against the container's top and bottom edges. The Go button is at its full natural width; the TextInput is the one that is narrower than it wants.",
		Make: func() core.Widget {
			h := layout.NewHorizontalLayout(12)
			h.CrossAlign = core.AlignStretch
			return host("hsh", 280, 60, h,
				avatar("a", "TS"),
				input("t", "Tight"),
				btn("b", "Go"),
			)
		},
	}
}

// ── Hug, then scroll ─────────────────────────────────────────────────────

// shotColumnHugScroll is a form column taller than the area it is laid out
// in: a heading, a caption, three TextInputs, an "Advanced options"
// Accordion and a Back / Continue row in a Plain Container that scrolls
// vertically, fixed at 300 x 260. No child stretches vertically, so none is
// squeezed; the container scrolls the remainder.
func shotColumnHugScroll() Shot {
	return Shot{
		Name: "layout-column-hug-scroll", W: 340, H: 290,
		Desc:   "Hug, then scroll: a form column (heading, caption, three TextInputs, an expanded Accordion, a Back / Continue row) in a Plain Container with OverflowY=Auto, fixed at 300x260 — shorter than the column's natural height. No child stretches vertically, so every child keeps its natural height and the container scrolls the overflow instead of squeezing the heading, caption or Accordion.",
		Expect: "Heading and caption at full height and fully legible at the top; three TextInputs at their natural height, 8px apart; the Accordion header 'Advanced options' with its body partly visible; the Back / Continue row is BELOW the fold (not visible). A vertical scrollbar sits at the column's right edge, its thumb at the top and shorter than the track. No widget is squashed.",
		Make: func() core.Widget {
			tok := theme.Active().Tokens
			gap := tok.Space(theme.GapUnitDefault)

			heading := inputs.NewLabel("heading", "Create your workspace")
			heading.Typography = theme.UITextStyleTitle
			caption := inputs.NewLabel("caption", "You can change these later.")
			caption.Typography = theme.UITextStyleCaption

			acc := inputs.NewAccordion("advanced", "Advanced options")
			acc.AddChild(label("region", "Region: Europe"))
			acc.AddChild(label("backups", "Backups: daily"))

			back := inputs.NewButton("back", "Back")
			back.SetVariant(theme.ButtonOutlined)
			row := inputs.NewContainer("actions")
			row.SetVariant(theme.ContainerPlain)
			row.SetLayout(layout.NewHorizontalLayout(gap))
			row.AddChild(back)
			row.AddChild(inputs.NewSpacer("actions.spacer"))
			row.AddChild(btn("continue", "Continue"))

			col := inputs.NewContainer("form")
			col.SetVariant(theme.ContainerPlain)
			col.OverflowY = inputs.OverflowAuto
			col.SetFixedSize(300, 260)
			col.SetLayout(layout.NewVerticalLayout(gap))
			for _, ch := range []core.Widget{
				heading, caption,
				input("name", "Name"), input("email", "Email"), input("workspace", "Workspace"),
				acc, row,
			} {
				col.AddChild(ch)
			}
			return col
		},
	}
}

// ── Fixed size keeps its size ────────────────────────────────────────────

// fixedActivityBox is the fixed 240 x 140 Outlined box both fixed-size shots
// show: a wrapping caption and six history rows, taller together than the
// box. Its Overflow is left at Default, so the fixed height clips the rows
// and scrolls them.
func fixedActivityBox() *inputs.Container {
	tok := theme.Active().Tokens
	box := inputs.NewContainer("box")
	box.SetVariant(theme.ContainerOutlined)
	box.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitTight)))
	box.SetFixedSize(240, 140)
	caption := inputs.NewLabel("box.caption", "Recent activity for this workspace, newest first. Older items are archived after 30 days.")
	caption.Truncate = inputs.TruncateWrap
	box.AddChild(caption)
	for i, text := range []string{
		"Report exported", "Member invited", "Ticket closed",
		"Board renamed", "Filter saved", "Comment added",
	} {
		row := inputs.NewLabel("box.row"+itoa(i+1), text)
		row.Typography = theme.UITextStyleBody
		row.IconName = theme.IconHistory
		box.AddChild(row)
	}
	return box
}

// fixedSizeNeighbour is an Outlined box holding one label, the sibling the
// fixed box is measured against.
func fixedSizeNeighbour(id, text string, w int) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerOutlined)
	c.SetLayout(layout.NewVerticalLayout(0))
	c.SetFixedSize(w, 0)
	c.AddChild(inputs.NewLabel(id+".label", text))
	return c
}

func shotFixedSizeRow() Shot {
	return Shot{
		Name: "layout-fixed-size-row", W: 440, H: 300,
		Desc:   "A fixed 240x140 Outlined box (a wrapping caption and six history rows, taller together than the box) beside a 150px-wide 'Beside' box in a row, then a 'Below' box under the row. The box's Overflow is left at Default: SetFixedSize keeps exactly 240x140, so the row measures 140 tall, 'Beside' stretches to 140, and the box clips its rows and scrolls them.",
		Expect: "The fixed box is exactly 240x140; its caption wraps inside it and the rows keep their natural height, cut off at the box's lower padding edge, with a vertical scrollbar at its right edge (thumb at the top, shorter than the track). 'Beside' is exactly as tall as the box (140px), not taller. 'Below' sits one gap under the row; nothing overlaps it.",
		Make: func() core.Widget {
			gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
			row := inputs.NewContainer("row")
			row.SetVariant(theme.ContainerPlain)
			row.SetLayout(layout.NewHorizontalLayout(gap))
			row.AddChild(fixedActivityBox())
			row.AddChild(fixedSizeNeighbour("beside", "Beside", 150))
			col := inputs.NewContainer("scene")
			col.SetVariant(theme.ContainerPlain)
			col.SetLayout(layout.NewVerticalLayout(gap))
			col.AddChild(row)
			col.AddChild(fixedSizeNeighbour("below", "Below", 0))
			return col
		},
	}
}

func shotFixedSizeColumn() Shot {
	return Shot{
		Name: "layout-fixed-size-column", W: 280, H: 280,
		Desc:   "The same fixed 240x140 box (Overflow left at Default) at the top of a column, with a 240px-wide 'Below' box under it (cross-align Start). SetFixedSize keeps the box at exactly 240x140 instead of growing to its content, so 'Below' sits right under it, and the box clips its rows and scrolls them.",
		Expect: "The fixed box is exactly 240x140 with a vertical scrollbar at its right edge (thumb at the top, shorter than the track); its caption wraps inside it and the last rows are clipped at its lower padding edge. 'Below' (240px wide) sits one gap under the box's bottom border, not 100px further down.",
		Make: func() core.Widget {
			gap := theme.Active().Tokens.Space(theme.GapUnitDefault)
			vl := layout.NewVerticalLayout(gap)
			vl.CrossAlign = core.AlignStart
			col := inputs.NewContainer("scene")
			col.SetVariant(theme.ContainerPlain)
			col.SetLayout(vl)
			col.AddChild(fixedActivityBox())
			col.AddChild(fixedSizeNeighbour("below", "Below", 240))
			return col
		},
	}
}

// ── Fixed-width next to stretch — two canvas sizes ───────────────────────

func shotStretchVsFixedNarrow() Shot {
	return Shot{
		Name: "layout-stretch-vs-fixed-narrow", W: 320, H: 100,
		Desc:   "Fixed-width Avatar next to a StretchH TextInput in a NARROW (300px-wide) container. The avatar takes its natural square, the TextInput claims the rest.",
		Expect: "Avatar on the left at fixed ~40×40; TextInput stretched to consume whatever horizontal space remains after the avatar + 12px gap. Compare side-by-side with layout-stretch-vs-fixed-wide.",
		Make: func() core.Widget {
			return host("svfn", 280, 80, layout.NewHorizontalLayout(12),
				avatar("a", "RS"),
				stretchH(input("t", "Search"), 1),
			)
		},
	}
}

func shotStretchVsFixedWide() Shot {
	return Shot{
		Name: "layout-stretch-vs-fixed-wide", W: 600, H: 100,
		Desc:   "Same content as layout-stretch-vs-fixed-narrow — fixed Avatar + StretchH TextInput — but in a WIDE (580px-wide) container. Confirms the avatar stays at the same fixed size while the TextInput absorbs all the extra width.",
		Expect: "Avatar identical to the narrow variant (same fixed ~40×40); TextInput VISIBLY WIDER, soaking up the extra horizontal space. The avatar does NOT grow with the container.",
		Make: func() core.Widget {
			return host("svfw", 560, 80, layout.NewHorizontalLayout(12),
				avatar("a", "RS"),
				stretchH(input("t", "Search"), 1),
			)
		},
	}
}

// ── Three-way weighted stretch ───────────────────────────────────────────

func shotHorizontalStretch123() Shot {
	return Shot{
		Name: "layout-horizontal-stretch-123", W: 600, H: 100,
		Desc:   "Three Buttons with StretchH weights 1, 2 and 3. Leftover horizontal space splits 1/6 : 2/6 : 3/6 — the rightmost button is widest, the leftmost narrowest.",
		Expect: "Three buttons across the row; widths grow LEFT→RIGHT in roughly 1 : 2 : 3 proportion. The third button is about THREE TIMES the width of the first.",
		Make: func() core.Widget {
			return host("s123", 560, 80, layout.NewHorizontalLayout(12),
				stretchH(btn("b1", "1×"), 1),
				stretchH(btn("b2", "2×"), 2),
				stretchH(btn("b3", "3×"), 3),
			)
		},
	}
}

// ── Responsive breakpoint switching ──────────────────────────────────────

// breakpointDemo builds a single Responsive widget the three breakpoint
// shots reuse, so the only thing that differs between the shots is the
// host container's width — which is exactly the variable the responsive
// resolver keys off of.
func breakpointDemo() core.Widget {
	r := layout.NewResponsive("r")
	// xs: stacked vertical — appropriate for narrow viewports.
	xs := host("xs", 0, 0, layout.NewVerticalLayout(8),
		avatar("a", "JK"),
		input("ti", "Name"),
		btn("b", "Submit"),
	)
	// sm: horizontal row — fits on tablet-ish widths.
	sm := host("sm", 0, 0, layout.NewHorizontalLayout(12),
		avatar("a", "JK"),
		stretchH(input("ti", "Name"), 1),
		btn("b", "Submit"),
	)
	// md+ : same horizontal row plus an extra side Chip — more breathing
	// room afforded by a wide viewport.
	md := host("md", 0, 0, layout.NewHorizontalLayout(12),
		avatar("a", "JK"),
		stretchH(input("ti", "Full name"), 1),
		chip("hint", "Required"),
		btn("b", "Submit"),
	)
	r.Below(core.BreakpointSm, xs)
	r.Below(core.BreakpointMd, sm)
	r.Default(md)
	return r
}

func shotBreakpointXs() Shot {
	return Shot{
		Name: "layout-breakpoint-xs", W: 360, H: 220,
		Desc:   "Responsive widget at viewport width <600 (BpXs). Resolver picks the STACKED vertical subtree appropriate for a narrow screen.",
		Expect: "Avatar, TextInput and Button stacked TOP-DOWN. The horizontal-row subtree (used by sm/md) is NOT visible — Responsive only renders its active child.",
		Make: func() core.Widget {
			c := inputs.NewContainer("xs")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 320, H: 200}
			c.Base().Hints.Max = render.Size{W: 320, H: 200}
			c.SetLayout(layout.NewVerticalLayout(0))
			c.AddChild(breakpointDemo())
			return c
		},
	}
}

func shotBreakpointMd() Shot {
	return Shot{
		Name: "layout-breakpoint-md", W: 800, H: 140,
		Desc:   "Same Responsive widget, but the host container is 760px wide — now in BpMd range so the resolver picks the horizontal row subtree.",
		Expect: "Avatar, TextInput and Button laid out HORIZONTALLY in a single row. The TextInput stretches across the middle.",
		Make: func() core.Widget {
			c := inputs.NewContainer("md")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 760, H: 120}
			c.Base().Hints.Max = render.Size{W: 760, H: 120}
			c.SetLayout(layout.NewVerticalLayout(0))
			c.AddChild(breakpointDemo())
			return c
		},
	}
}

func shotBreakpointXl() Shot {
	return Shot{
		Name: "layout-breakpoint-xl", W: 1000, H: 140,
		Desc:   "Responsive at >=1200px (BpXl) — resolver falls through every Below case and uses Default. That subtree includes an extra 'Required' chip alongside the row, signalling the affordance the wider viewport can spare room for.",
		Expect: "Same horizontal Avatar/TextInput/Button row PLUS a 'Required' chip between TextInput and Button. Confirms that wider viewports get the more detailed subtree.",
		Make: func() core.Widget {
			c := inputs.NewContainer("xl")
			c.SetVariant(theme.ContainerOutlined)
			c.Base().Hints.Min = render.Size{W: 960, H: 120}
			c.Base().Hints.Max = render.Size{W: 960, H: 120}
			c.SetLayout(layout.NewVerticalLayout(0))
			c.AddChild(breakpointDemo())
			return c
		},
	}
}

// itoa — small local int→string so the factories above stay readable
// without importing strconv only for the index suffix on IDs.
func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var buf [20]byte
	n := len(buf)
	for i > 0 {
		n--
		buf[n] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		n--
		buf[n] = '-'
	}
	return string(buf[n:])
}

// ── LayoutStack (stack — children overlap in one area, each placed by alignment) ─────────────────────

func shotLayoutStackHero() Shot {
	return Shot{
		Name:   "layout-stack-hero", W: 400, H: 300,
		Desc:   "Stack layout with children aligned by StackAlignH/StackAlignV: stretched photo, scrim, centered label, chip at end",
		Make: func() core.Widget {
			// Build a simple striped image for the photo stand-in.
			// 200x200 with vertical black/white stripes.
			stripes := image.NewRGBA(image.Rect(0, 0, 200, 200))
			for y := 0; y < 200; y++ {
				for x := 0; x < 200; x++ {
					if (x/20+y/20)%2 == 0 {
						stripes.Set(x, y, color.RGBA{255, 255, 255, 255})
					} else {
						stripes.Set(x, y, color.RGBA{0, 0, 0, 255})
					}
				}
			}
			photo := inputs.NewImage("photo", stripes)
			photo.Base().SetStackAlignH(core.StackAlignStretch)
			photo.Base().SetStackAlignV(core.StackAlignStretch)

			scrim := inputs.NewContainer("scrim")
			scrim.Base().Inert = true
			scrim.Base().SetStackAlignH(core.StackAlignStretch)
			scrim.Base().SetStackAlignV(core.StackAlignStretch)
			scrim.Fill = theme.ColorValue{Literal: theme.Active().Tokens.Scrim}

			label := inputs.NewLabel("title", "Welcome")
			label.Typography = theme.UITextStyleTitle
			label.Base().SetStackAlignH(core.StackAlignCenter)
			label.Base().SetStackAlignV(core.StackAlignCenter)

			chip := inputs.NewChip("action", "Save")
			chip.Base().SetStackAlignH(core.StackAlignEnd)
			chip.Base().SetStackAlignV(core.StackAlignEnd)

			c := inputs.NewContainer("stack-hero")
			c.SetLayout(layout.NewStackLayout())
			c.AddChild(photo)
			c.AddChild(scrim)
			c.AddChild(label)
			c.AddChild(chip)
			return c
		},
	}
}

// label is unused in the shot set above but exposed because the helper
// vocabulary (btn, input, chip, avatar, sw, label) is the parameter
// surface a reviewer would mix when sketching a new variant.
var _ = label
