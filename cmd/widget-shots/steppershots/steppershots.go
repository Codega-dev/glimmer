// Package steppershots provides Stepper (MUI Stepper) widget shot factories
// shared by the widget-shots binary (which renders each Shot to a PNG) and by
// the glimmer/containers state-assertion tests (which build the same widget and
// inspect its observable state without rendering).
//
// Mirrors the cmd/widget-shots/tabviewshots layout: a single Shot struct with a
// factory, dimensions, human-facing Desc, and Expect lines that the
// verification doc reads back to a human reviewer.
package steppershots

import (
	_ "github.com/ricochet2200/glimmer/cmd/widget-shots/timelineshots"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// Shot describes one Stepper variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.Stepper
	Desc   string
	Expect string
}

// MakeWidget adapts the factory to the core.Widget the render loop expects.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Stepper shot in stable order.
func All() []Shot {
	return []Shot{
		shotHorizontal(),
		shotAlternativeLabel(),
		shotOptional(),
		shotError(),
		shotDisabled(),
		shotNonLinearAllComplete(),
		shotCompletedThrough(),
		shotVertical(),
		shotVerticalMidStep(),
	}
}

// threeSteps builds the common Account / Address / Review rail, header-only.
func threeSteps(id string) *inputs.Stepper {
	s := inputs.NewStepper(id)
	s.AddStep("Account", nil)
	s.AddStep("Address", nil)
	s.AddStep("Review", nil)
	return s
}

func shotHorizontal() Shot {
	return Shot{
		Name: "stepper-horizontal", W: 560, H: 320,
		Desc:   "Default horizontal linear Stepper. Step 0 completed, step 1 active, step 2 not yet reached.",
		Expect: "Row of three nodes: a Primary circle with a check ('Account'), a Primary circle numbered '2' ('Address', active), a muted circle numbered '3' ('Review'). The connector from node 1→2 is Primary (path done); node 2→3 is a muted OutlineVariant line. Labels sit to the right of each circle.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-horizontal")
			s.SetStepCompleted(0, true)
			s.SetActiveStep(1)
			return s
		},
	}
}

func shotAlternativeLabel() Shot {
	return Shot{
		Name: "stepper-alt-label", W: 560, H: 320,
		Desc:   "AlternativeLabel=true — each label sits centered beneath its circle; the connector runs between the circles above the labels.",
		Expect: "Three circles evenly spaced across the top with labels centered underneath ('Account', 'Address', 'Review'). Connectors run circle-to-circle at the icon centres. Step 0 is a completed check, step 1 the active '2', step 2 the muted '3'.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-alt-label")
			s.SetAlternativeLabel(true)
			s.SetStepCompleted(0, true)
			s.SetActiveStep(1)
			return s
		},
	}
}

func shotOptional() Shot {
	return Shot{
		Name: "stepper-optional", W: 560, H: 320,
		Desc:   "An optional step carries a caption beneath its label. Step 2 ('Review') is optional; step 0 active.",
		Expect: "Three-node row. 'Review' shows a small 'Optional' caption (OnSurfaceVariant) under its label. Step 0 is the active '1'; nothing completed so both connectors are muted.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-optional")
			s.SetStepOptional(2, "Optional")
			return s
		},
	}
}

func shotError() Shot {
	return Shot{
		Name: "stepper-error", W: 560, H: 320,
		Desc:   "An errored step: an Error-toned circle with an error glyph, and an Error-toned caption message. Step 1 ('Address') has an error; step 0 completed.",
		Expect: "Three-node row. 'Address' is an Error-filled circle with an error icon and a red 'Enter a valid address' caption under its label. Step 0 is a completed check with a Primary connector into the error node.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-error")
			s.SetStepCompleted(0, true)
			s.SetActiveStep(1)
			s.SetStepErrorText(1, "Enter a valid address")
			return s
		},
	}
}

func shotDisabled() Shot {
	return Shot{
		Name: "stepper-disabled", W: 560, H: 320,
		Desc:   "A disabled step is dimmed and inert. Step 2 ('Review') disabled; step 0 active.",
		Expect: "Three-node row where 'Review' (circle + label) is visibly dimmed (disabled content opacity) versus the other two. Step 0 is the active '1'.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-disabled")
			s.SetStepDisabled(2, true)
			return s
		},
	}
}

func shotNonLinearAllComplete() Shot {
	return Shot{
		Name: "stepper-nonlinear-complete", W: 560, H: 320,
		Desc:   "NonLinear=true with the first two steps completed — every node is a live click target at runtime (not visible in a static shot). Shows the all-connectors-done look.",
		Expect: "Three-node row: two Primary check circles ('Account', 'Address') joined by a Primary connector, then the active '3' ('Review'). The connector into 'Review' is Primary because step 1 is completed.",
		Make: func() *inputs.Stepper {
			s := threeSteps("stepper-nonlinear")
			s.SetNonLinear(true)
			s.SetStepCompleted(0, true)
			s.SetStepCompleted(1, true)
			s.SetActiveStep(2)
			return s
		},
	}
}

func shotVertical() Shot {
	return Shot{
		Name: "stepper-vertical", W: 560, H: 320,
		Desc:   "Vertical Stepper with inline StepContent under the active step. Step 0 active with a content panel; connector continues down the left rail.",
		Expect: "Column of three nodes top-to-bottom ('Account', 'Address', 'Review'). Under the active first node, an indented content line ('Enter your account details') sits between it and the next node. Vertical connectors join the circle centres down the left.",
		Make: func() *inputs.Stepper {
			s := inputs.NewStepper("stepper-vertical")
			s.SetOrientation(inputs.StepperVertical)
			s.AddStep("Account", inputs.NewLabel("vc0", "Enter your account details"))
			s.AddStep("Address", inputs.NewLabel("vc1", "Enter your shipping address"))
			s.AddStep("Review", inputs.NewLabel("vc2", "Review and submit"))
			return s
		},
	}
}

func shotVerticalMidStep() Shot {
	return Shot{
		Name: "stepper-vertical-midstep", W: 560, H: 320,
		Desc:   "Vertical Stepper mid-flow: step 0 completed, step 1 active and expanded, step 2 pending. The content panel moves to the active (middle) step and pushes step 2 down.",
		Expect: "Three vertical nodes. 'Account' is a completed check with a Primary connector down to the active 'Address' node, which shows an indented content line ('Enter your shipping address'); 'Review' sits below the content, muted. Connector below the content is muted.",
		Make: func() *inputs.Stepper {
			s := inputs.NewStepper("stepper-vertical-mid")
			s.SetOrientation(inputs.StepperVertical)
			s.AddStep("Account", inputs.NewLabel("mc0", "Enter your account details"))
			s.AddStep("Address", inputs.NewLabel("mc1", "Enter your shipping address"))
			s.AddStep("Review", inputs.NewLabel("mc2", "Review and submit"))
			s.SetStepCompleted(0, true)
			s.SetActiveStep(1)
			return s
		},
	}
}

func shotCompletedThrough() Shot {
	return Shot{
		Name: "stepper-completed-through", W: 560, H: 320,
		Desc:   "Linear Stepper with SetCompletedThrough(2): Cart and Ship completed, Pay current, Review upcoming.",
		Expect: "Row of four nodes: 'Cart' and 'Ship' are Primary check circles, 'Pay' is the active numbered circle, 'Review' is a muted upcoming circle. Connectors into Pay are Primary; the one into Review is muted.",
		Make: func() *inputs.Stepper {
			s := inputs.NewStepper("stepper-completed-through")
			s.AddStep("Cart", nil)
			s.AddStep("Ship", nil)
			s.AddStep("Pay", nil)
			s.AddStep("Review", nil)
			s.SetCompletedThrough(2)
			s.SetActiveStep(2)
			return s
		},
	}
}
