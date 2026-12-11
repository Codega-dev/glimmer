package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Chat",
		Summary:     "Chat transcript (user bubbles / assistant markdown / tool chips / system notices) with a send composer.",
		Category:    "inputs",
		Constructor: "NewChat",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "Send", ParamType: "ChatSubmission"},
			{Name: "KeyDown", ParamType: "*core.KeyEvent"},
		},
		New: func(id string) core.Widget { return NewChat(id) },
		Fields: []catalog.FieldSpec{
			{
				Name: "Placeholder", Label: "Placeholder", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*Chat).Placeholder() },
				Set: func(w core.Widget, v any) { w.(*Chat).SetPlaceholder(v.(string)) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: ChatBubbles,
				Options: chatVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Chat).Variant() },
				Set:     func(w core.Widget, v any) { w.(*Chat).SetVariant(v.(ChatVariant)) },
			},
			{
				Name: "Busy", Label: "Busy", Type: catalog.FieldBool, Default: false,
				Get: func(w core.Widget) any { return w.(*Chat).Busy() },
				Set: func(w core.Widget, v any) { w.(*Chat).SetBusy(v.(bool)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "FillIncoming", Label: "Incoming fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Chat).effFillIncoming() },
				Set: func(w core.Widget, v any) { w.(*Chat).FillIncoming = v.(theme.ColorValue); w.(*Chat).Repaint() },
			},
			{
				Name: "FillOutgoing", Label: "Outgoing fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Chat).effFillOutgoing() },
				Set: func(w core.Widget, v any) { w.(*Chat).FillOutgoing = v.(theme.ColorValue); w.(*Chat).Repaint() },
			},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Chat",
		Name:            "Bubbles",
		Summary:         "Default transcript look: incoming and outgoing bubbles separate by elevation, assistant on SurfaceHighest and user on SurfaceHigh.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: ChatBubbles}},
		InspectorFields: []string{"FillIncoming", "FillOutgoing", "Placeholder"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Chat",
		Name:            "Flat",
		Summary:         "Terminal-style transcript where both bubble fills resolve to the plain Surface, so speakers read by alignment alone.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: ChatFlat}},
		InspectorFields: []string{"Placeholder"},
	})
}
