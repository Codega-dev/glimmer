package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Stepper",
		Summary:         "Ordered step progress: numbered nodes + connectors (Horizontal / Vertical, linear / non-linear).",
		Category:        "containers",
		Constructor:     "NewStepper",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "StepChanged", ParamType: "int"}},
		Methods: []catalog.MethodEntry{
			{Name: "Next", Doc: "Advances to the next step."},
			{Name: "Back", Doc: "Returns to the previous step."},
			{Name: "SetActiveStep", ParamTypes: []string{"int"}, Doc: "Jumps to the step at the given index."},
			{Name: "SetActiveKey", ParamTypes: []string{"string"}, Doc: "Jumps to the step carrying the given workflow key."},
			{Name: "Reset", Doc: "Returns to the first step."},
		},
		Outputs: []catalog.BindOutput{
			{Field: "activeStep", Type: "int", Accessor: "ActiveStep", Subscribe: "SubscribeStepChanged", EventArg: "int"},
		},
		New: func(id string) core.Widget { return NewStepper(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "CompletedThrough", Label: "Completed through", Type: catalog.FieldInt, Default: 0,
				Doc: "Steps 1 through n show as done; 0 marks none.",
				Get: func(w core.Widget) any { return w.(*Stepper).CompletedThrough() },
				Set: func(w core.Widget, v any) { w.(*Stepper).SetCompletedThrough(v.(int)) },
			},
			{
				Name: "ActiveStep", Label: "Active step", Type: catalog.FieldInt, Default: 0,
				Doc: "Index of the active step.",
				Get: func(w core.Widget) any { return w.(*Stepper).ActiveStep() },
				Set: func(w core.Widget, v any) { w.(*Stepper).SetActiveStep(v.(int)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Orientation", Label: "Orientation", Type: catalog.FieldEnum,
				Default: StepperHorizontal,
				Options: stepperOrientationOptions,
				Get:     func(w core.Widget) any { return w.(*Stepper).Orientation },
				Set:     func(w core.Widget, v any) { w.(*Stepper).SetOrientation(v.(StepperOrientation)) },
			},
			{
				Name: "AlternativeLabel", Label: "Alternative label", Type: catalog.FieldBool,
				Default: false,
				Get:     func(w core.Widget) any { return w.(*Stepper).AlternativeLabel },
				Set:     func(w core.Widget, v any) { w.(*Stepper).SetAlternativeLabel(v.(bool)) },
			},
			{
				Name: "NonLinear", Label: "Non-linear", Type: catalog.FieldBool,
				Default: false,
				Get:     func(w core.Widget) any { return w.(*Stepper).NonLinear },
				Set:     func(w core.Widget, v any) { w.(*Stepper).SetNonLinear(v.(bool)) },
			},
			{
				Name: "RailWidth", Label: "Rail width", Type: catalog.FieldInt, Default: 160,
				Get: func(w core.Widget) any { return w.(*Stepper).RailWidth },
				Set: func(w core.Widget, v any) { w.(*Stepper).RailWidth = v.(int) },
			},
		},
	})
	registerStepperVariants()
}

// registerStepperVariants registers Stepper's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerStepperVariants() {
// registerStepperVariants names the Stepper's shapes, mirroring the demos MUI's
// Stepper page is built around (https://mui.com/material-ui/react-stepper/):
// Horizontal, Vertical, Alternative label, Non-linear. Each is field-driven —
// the Stepper draws from Orientation / AlternativeLabel / NonLinear — so the
// variant is those fields fixed to a named combination, with no style half.
//
// The InspectorFields allow-list is the point of naming them rather than leaving
// three loose checkboxes. It hides what the variant already decides, and on
// Vertical it also hides AlternativeLabel: that flag is documented Horizontal-only
// and is ignored when the rail runs down the side, so surfacing it would be a

	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "Horizontal",
		Summary: "Left-to-right rail of numbered nodes, labels beside the icons (MUI's default stepper).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperHorizontal},
			{Field: "AlternativeLabel", Value: false},
		},
		InspectorFields: []string{"NonLinear", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "Vertical",
		Summary: "Top-to-bottom rail down the left edge; content fills the right pane (TabView vertical split).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperVertical},
		},
		// AlternativeLabel is horizontal-only, so it is left out deliberately.
		InspectorFields: []string{"NonLinear", "RailWidth", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "AlternativeLabel",
		Summary: "Horizontal rail with each label centred beneath its icon (MUI alternativeLabel).",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Orientation", Value: StepperHorizontal},
			{Field: "AlternativeLabel", Value: true},
		},
		InspectorFields: []string{"NonLinear", "CompletedThrough"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:    "Stepper",
		Name:    "NonLinear",
		Summary: "Every step reachable in any order (MUI nonLinear) — orientation stays free.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "NonLinear", Value: true},
		},
		InspectorFields: []string{"Orientation", "AlternativeLabel", "CompletedThrough"},
	})
}
