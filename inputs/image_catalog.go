package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Image",
		Summary:     "Static or path-loaded image with object-fit scaling.",
		Category:    "display",
		Constructor: "NewImage",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewImage(id, nil) },
		// A record field holding an image path/URL drives the image source.
		Inputs: []catalog.BindInput{{
			Field: "path", Type: "string", Setter: "SetPath",
		}},
		Methods: []catalog.MethodEntry{
			{Name: "SetPath", ParamTypes: []string{"string"}, Doc: "Loads the image at a path or URL."},
		},
		Fields: []catalog.FieldSpec{
			{Name: "Path", Label: "Source", Type: catalog.FieldString, Default: "",
				Doc: "Local path, http(s):// URL, or omni:// URL — resolved through the bound files.FS.",
				Get: func(w core.Widget) any { return w.(*Image).path },
				Set: func(w core.Widget, v any) { w.(*Image).SetPath(v.(string)) }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Fit", Label: "Fit", Type: catalog.FieldEnum, Default: FitContain,
				Options: imageFitOptions,
				Get:     func(w core.Widget) any { return w.(*Image).Fit },
				Set:     func(w core.Widget, v any) { w.(*Image).Fit = v.(ImageFit) }},
			{Name: "Align", Label: "Alignment", Type: catalog.FieldEnum, Default: ImageAlignCenter,
				Options: imageAlignOptions,
				Get:     func(w core.Widget) any { return w.(*Image).Align },
				Set:     func(w core.Widget, v any) { w.(*Image).Align = v.(ImageAlign) }},
			{
				Name: "Loading", Label: "Loading", Type: catalog.FieldBool, Default: false,
				Doc: "Shows the loading placeholder instead of the image.",
				Get: func(w core.Widget) any { return w.(*Image).Loading },
				Set: func(w core.Widget, v any) { x := w.(*Image); x.Loading = v.(bool); x.Repaint() },
			},
		},
		Style: []catalog.FieldSpec{
			{Name: "AspectRatio", Label: "Aspect ratio", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Image).AspectRatio },
				Set: func(w core.Widget, v any) { w.(*Image).AspectRatio = v.(float64) }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Image",
		Name:            "Contain",
		Summary:         "Whole image visible inside the box, letterboxed when aspect ratios differ; pins Fit to Contain.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Fit", Value: FitContain}},
		InspectorFields: []string{"Align", "AspectRatio"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Image",
		Name:            "Cover",
		Summary:         "Image fills the box and crops the overflow; pins Fit to Cover.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Fit", Value: FitCover}},
		InspectorFields: []string{"Align", "AspectRatio"},
	})
}
