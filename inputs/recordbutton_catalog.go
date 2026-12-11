package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "RecordButton",
		Summary:     "Press-and-hold voice-command affordance — pure UI + signals; the consumer does the audio capture.",
		Category:    "inputs",
		Constructor: "NewRecordButton",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "RecordStart"},
			{Name: "RecordStop", ParamType: "time.Duration"},
			{Name: "RecordCancel"},
		},
		New: func(id string) core.Widget { return NewRecordButton(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "RecordButton",
		Name:            "Default",
		Summary:         "Circular press-and-hold microphone button; the widget has no look to vary.",
		InspectorFields: []string{},
	})
}
