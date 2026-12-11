package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

var drawOverlayVariantOptions = []catalog.FieldOption{
	{Value: DrawOverlayOverlay, Label: "Overlay"},
	{Value: DrawOverlayReadOnly, Label: "ReadOnly"},
}

func init() {
	catalog.Register(catalog.Widget{
		Name:        "DrawOverlay",
		Summary:     "Strokes and numbered marks drawn over any content child, normalised against its Fit-contain rectangle.",
		Category:    "inputs",
		Constructor: "NewDrawOverlay",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewDrawOverlay(id) },
		Methods: []catalog.MethodEntry{
			{Name: "SetTool", ParamTypes: []string{"inputs.OverlayTool"}, Doc: "Sets the pointer tool: Select, Pen, Arrow, Box or Erase."},
			{Name: "SelectMark", ParamTypes: []string{"int"}, Doc: "Selects the stroke with this mark (0 clears)."},
		},
		Features: []catalog.FieldSpec{
			{
				Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: DrawOverlayOverlay,
				Options: drawOverlayVariantOptions,
				Get:     func(w core.Widget) any { return w.(*DrawOverlay).Variant },
				Set:     func(w core.Widget, v any) { w.(*DrawOverlay).SetVariant(v.(DrawOverlayVariant)) },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "StrokeColor", Label: "Stroke color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Stroke and badge colour (unset = Primary). Resolved strokes always paint muted.",
				Get: func(w core.Widget) any { return w.(*DrawOverlay).effStrokeColor() },
				Set: func(w core.Widget, v any) { d := w.(*DrawOverlay); d.StrokeColor = v.(theme.ColorValue); d.Repaint() },
			},
			{
				Name: "FrameColor", Label: "Frame color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Doc: "Frame outline colour (unset = OutlineVariant).",
				Get: func(w core.Widget) any { return w.(*DrawOverlay).effFrameColor() },
				Set: func(w core.Widget, v any) { d := w.(*DrawOverlay); d.FrameColor = v.(theme.ColorValue); d.Repaint() },
			},
		},
	})
	catalog.RegisterEnumVariants("DrawOverlay", "Variant", []catalog.EnumVariant{
		{Name: "Overlay", Value: DrawOverlayOverlay, Summary: "Takes pointer input: draw, select and erase strokes (default)."},
		{Name: "ReadOnly", Value: DrawOverlayReadOnly, Summary: "Paints the same strokes and takes no input; clicks fall through to the content."},
	})
}
