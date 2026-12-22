package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Skeleton",
		Summary:     "Loading-state placeholder. MUI Skeleton.",
		Category:    "display",
		Constructor: "NewSkeleton",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewSkeleton(id) },
		Features: []catalog.FieldSpec{
			{Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: SkeletonText,
				Options: skeletonVariantOptions,
				Get:     func(w core.Widget) any { return w.(*Skeleton).Variant },
				Set:     func(w core.Widget, v any) { w.(*Skeleton).Variant = v.(SkeletonVariant) }},
			{Name: "Animation", Label: "Animation", Type: catalog.FieldEnum, Default: SkeletonAnimationPulse,
				Options: skeletonAnimationOptions,
				Get:     func(w core.Widget) any { return w.(*Skeleton).Animation },
				Set:     func(w core.Widget, v any) { w.(*Skeleton).Animation = v.(SkeletonAnimation) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Width", Label: "Width", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Skeleton).Width },
				Set: func(w core.Widget, v any) { w.(*Skeleton).Width = v.(int) }},
			{Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Skeleton).effFill() },
				Set: func(w core.Widget, v any) { s := w.(*Skeleton); s.Fill = v.(theme.ColorValue); s.RepaintSelf() }},
			{Name: "Height", Label: "Height", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Skeleton).Height },
				Set: func(w core.Widget, v any) { w.(*Skeleton).Height = v.(int) }},
			{Name: "WidthUnits", Label: "Width units", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Skeleton).WidthUnits },
				Set: func(w core.Widget, v any) { s := w.(*Skeleton); s.WidthUnits = v.(float64); s.RepaintSelf() }},
			{Name: "HeightUnits", Label: "Height units", Type: catalog.FieldFloat, Default: 0.0,
				Get: func(w core.Widget) any { return w.(*Skeleton).HeightUnits },
				Set: func(w core.Widget, v any) { s := w.(*Skeleton); s.HeightUnits = v.(float64); s.RepaintSelf() }},
		},
	})
	registerSkeletonVariants()
}

// registerSkeletonVariants registers Skeleton's built-in variants. Called from the
// init above, right after the base registers — base and variants in
// one init, so registration never depends on file-name order.
func registerSkeletonVariants() {
	catalog.RegisterEnumVariants("Skeleton", "Variant", []catalog.EnumVariant{
		{Name: "Text", Value: SkeletonText, Summary: "Single-line text placeholder."},
		{Name: "Rectangular", Value: SkeletonRectangular, Summary: "Rectangular block."},
		{Name: "Rounded", Value: SkeletonRounded, Summary: "Rounded rectangle."},
		{Name: "Circular", Value: SkeletonCircular, Summary: "Circle (e.g. avatar)."},
	})
}
