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
}
