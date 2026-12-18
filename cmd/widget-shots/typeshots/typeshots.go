// Package typeshots provides shot factories for the UI text roles and for
// Label.Runs: the display scale (Display Large, Display Medium, Display
// Small) stacked above Body text, and a Display Medium heading whose runs
// colour one word with the Primary token wrapped above a Body paragraph with
// a Strong phrase and a link run.
package typeshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one type-scale use case. Make returns the rendered widget
// so state tests can introspect the tree.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every type-scale shot in stable order.
func All() []Shot {
	return []Shot{
		shotDisplayRoles(),
		shotHeadlineColouredWord(),
	}
}

// ── helpers ────────────────────────────────────────────────────────────

// column stacks children in a plain Container of fixed width so wrapping
// labels break at that width and the stacked block reports its natural
// height to the scene harness.
func column(id string, w int, gap int, children ...core.Widget) *inputs.Container {
	c := inputs.NewContainer(id)
	c.SetVariant(theme.ContainerPlain)
	c.SetLayout(layout.NewVerticalLayout(gap))
	c.SetFixedSize(w, 0)
	for _, ch := range children {
		c.AddChild(ch)
	}
	return c
}

func styledLabel(id, text string, role theme.UITextStyleVariant) *inputs.Label {
	l := inputs.NewLabel(id, text)
	l.Typography = role
	return l
}

// ── shots ──────────────────────────────────────────────────────────────

func shotDisplayRoles() Shot {
	return Shot{
		Name: "typescale-display-roles", W: 640, H: 360,
		Desc:   "Display Large, Display Medium, Display Small and Body stacked in a plain column: the UI display scale down to body copy.",
		Expect: "Four left-aligned lines with clear size steps: 'Display Large' largest and light, 'Display Medium' smaller and light, the '1,000' figure in medium-weight Display Small, and the small Body sentence under it, all inset from the canvas edge.",
		Make: func() core.Widget {
			tok := theme.Active().Tokens
			gap := tok.Space(theme.GapUnitDefault)
			return column("typescale-display-roles", 480, gap,
				styledLabel("display-large", "Display Large", theme.UITextStyleDisplayLarge),
				styledLabel("display-medium", "Display Medium", theme.UITextStyleDisplayMedium),
				styledLabel("display-small", "1,000", theme.UITextStyleDisplaySmall),
				styledLabel("body", "Body text stays comfortable under the display roles.", theme.UITextStyleBody),
			)
		},
	}
}

func shotHeadlineColouredWord() Shot {
	const headingText = "Read every word twice today."
	return Shot{
		Name: "typescale-headline-coloured-word", W: 640, H: 320,
		Desc:   "A wrapping Display Medium heading built from Label.Runs whose third word carries the Primary token, above a wrapping Body paragraph whose runs include a Strong phrase and an inline link.",
		Expect: "The heading wraps to two lines with its third word ('word') coloured in the theme's Primary tone while the rest uses the display text colour. Below it the Body paragraph wraps, showing a bold Strong phrase and a link run in the theme's link colour.",
		Make: func() core.Widget {
			tok := theme.Active().Tokens
			gap := tok.Space(theme.GapUnitDefault)

			heading := inputs.NewLabel("headline", headingText)
			heading.Typography = theme.UITextStyleDisplayMedium
			heading.Wrap = true
			heading.Runs = []inputs.LabelRun{
				{Text: "Read every "},
				{Text: "word", Color: theme.TokenColor(theme.ColorPrimary)},
				{Text: " twice today."},
			}

			body := inputs.NewLabel("body", "This paragraph mixes strong emphasis with an inline documentation link that picks up the theme's link colour.")
			body.Typography = theme.UITextStyleBody
			body.Wrap = true
			body.Runs = []inputs.LabelRun{
				{Text: "This paragraph mixes "},
				{Text: "strong emphasis", Strong: true},
				{Text: " with an inline "},
				{Text: "documentation link", Link: "https://example.com"},
				{Text: " that picks up the theme's link colour."},
			}

			return column("typescale-headline-coloured-word", 420, gap, heading, body)
		},
	}
}
