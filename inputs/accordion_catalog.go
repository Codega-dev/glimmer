package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:            "Accordion",
		Summary:         "Collapsible titled section.",
		Category:        "containers",
		Constructor:     "NewAccordion",
		Qualifier:       "inputs",
		AcceptsChildren: true,
		Signals:         []catalog.SignalEntry{{Name: "Toggled", ParamType: "bool"}},
		Methods:         []catalog.MethodEntry{{Name: "Toggle", Doc: "Expands or collapses the section."}},
		New:             func(id string) core.Widget { return NewAccordion(id, "Section") },
		// The title input is what offers the Accordion as a container row
		// template: one stamped section per row, titled by column or by a
		// title function through the same input every display widget takes.
		Inputs: []catalog.BindInput{{
			Field: "title", Type: "string", Setter: "SetTitle", Property: "Title",
		}},
		Fields: []catalog.FieldSpec{
			{
				Name: "Title", Label: "Title", Type: catalog.FieldString,
				Default: "Section",
				Get:     func(w core.Widget) any { return w.(*Accordion).Title },
				Set:     func(w core.Widget, v any) { w.(*Accordion).SetTitle(v.(string)) },
			},
			{
				Name: "IconName", Label: "Icon", Type: catalog.FieldIcon,
				Default: "",
				Get:     func(w core.Widget) any { return w.(*Accordion).IconName },
				Set:     func(w core.Widget, v any) { w.(*Accordion).IconName = v.(string) },
			},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "IconPosition", Label: "Icon position", Type: catalog.FieldEnum,
				Default: AccordionIconStart,
				Options: accordionIconPositionOptions,
				Get:     func(w core.Widget) any { return w.(*Accordion).IconPosition },
				Set:     func(w core.Widget, v any) { w.(*Accordion).IconPosition = v.(AccordionIconPosition) },
			},
			{
				Name: "Expanded", Label: "Expanded", Type: catalog.FieldBool,
				Default: true,
				Get:     func(w core.Widget) any { return w.(*Accordion).Expanded },
				Set:     func(w core.Widget, v any) { w.(*Accordion).SetExpanded(v.(bool)) },
			},
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum,
				Default: AccordionRounded,
				Options: []catalog.FieldOption{
					{Value: AccordionRounded, Label: "Rounded"},
					{Value: AccordionSquare, Label: "Square"},
					{Value: AccordionBare, Label: "Bare"},
				},
				Get: func(w core.Widget) any { return w.(*Accordion).Variant() },
				Set: func(w core.Widget, v any) { w.(*Accordion).SetVariant(v.(AccordionVariant)) },
			},
			{
				Name: "Compact", Label: "Compact", Type: catalog.FieldBool, Default: false,
				Doc: "Tighter header band.",
				Get: func(w core.Widget) any { return w.(*Accordion).Compact },
				Set: func(w core.Widget, v any) { w.(*Accordion).SetCompact(v.(bool)) },
			},
			{
				Name: "DisableGutters", Label: "Disable gutters", Type: catalog.FieldBool, Default: false,
				Doc: "Drops the header and body side padding.",
				Get: func(w core.Widget) any { return w.(*Accordion).DisableGutters },
				Set: func(w core.Widget, v any) { x := w.(*Accordion); x.DisableGutters = v.(bool); x.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Accordion).effFill() },
				Set: func(w core.Widget, v any) { c := w.(*Accordion); c.Fill = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Accordion).effText() },
				Set: func(w core.Widget, v any) { c := w.(*Accordion); c.TextColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderColor", Label: "Border color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Accordion).effBorderColor() },
				Set: func(w core.Widget, v any) { c := w.(*Accordion); c.BorderColor = v.(theme.ColorValue); c.Repaint() },
			},
			{
				Name: "BorderWidth", Label: "Border width", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Accordion).effBorderWidth() },
				Set: func(w core.Widget, v any) { c := w.(*Accordion); c.BorderWidth = v.(theme.DimValue); c.Repaint() },
			},
		},
	})
	registerAccordionVariants()
}

// registerAccordionVariants registers Accordion's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerAccordionVariants() {
// registerAccordionVariants names the Accordion's outer chrome as built-ins:
// Rounded (soft corners, the default), Square (flush edges for stacked
// sections sharing borders, mirroring MUI's `square` prop) and Bare (no
// chrome: the inline disclosure chats use for reasoning). Each fixes the
// Variant enum and leaves the rest — title, icon, expansion, gutters, and the
// Fill / TextColor / BorderColor / BorderWidth style slots — to the instance,
// so the host's Fields/Features/Style come from the variant's allow-list
// instead of the unfiltered base set. The legacy Square bool is deliberately
// unlisted: the variant decides the chrome, so surfacing both would offer two
// controls for one shape.

	accordionInspector := []string{"Title", "IconName", "IconPosition", "Expanded",
		"Fill", "TextColor", "BorderColor", "BorderWidth"}
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Rounded",
		Summary:         "Soft-cornered section (default).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionRounded}},
		InspectorFields: accordionInspector,
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Square",
		Summary:         "Flush square edges for stacked sections sharing borders.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionSquare}},
		InspectorFields: append([]string{}, accordionInspector...),
	})
	// Bare decides the chrome away entirely (no fill, outline or divider),
	// so its inspector leaves out Fill and the two border slots and keeps
	// only the title tone.
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Accordion",
		Name:            "Bare",
		Summary:         "No outline or fill: a one-line, unpadded header with the chevron beside the title, and a flush body (chat Thinking).",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Variant", Value: AccordionBare}},
		InspectorFields: []string{"Title", "IconName", "IconPosition", "Expanded", "TextColor"},
	})
}
