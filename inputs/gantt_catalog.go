package inputs

import (
	"github.com/ricochet2200/glimmer/clock"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "GanttBar",
		Summary:     "Timeline cell: a dated bar, milestone diamond, or summary bracket positioned against a shared timescale.",
		Category:    "display",
		Constructor: "NewGanttBar",
		Qualifier:   "inputs",
		New: func(id string) core.Widget {
			return NewGanttBar(id, NewGanttTimescale(clock.Now(), GanttZoomPixels(GanttZoomWeek)))
		},
		Example: func(w core.Widget) {
			b := w.(*GanttBar)
			if b.Scheduled {
				return
			}
			now := clock.Now()
			b.Start = now
			b.End = now.AddDate(0, 0, 5)
			b.Scheduled = true
			b.Progress = 50
			b.LabelText = "Sample task"
			b.Repaint()
		},
		Fields: []catalog.FieldSpec{
			{Name: "LabelText", Label: "Label", Type: catalog.FieldString, Default: "",
				Get: func(w core.Widget) any { return w.(*GanttBar).LabelText },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.LabelText = v.(string); b.Repaint() }},
			{Name: "Progress", Label: "Progress %", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*GanttBar).Progress },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.Progress = v.(int); b.Repaint() }},
			{Name: "Editable", Label: "Editable", Type: catalog.FieldBool, Default: false,
				Doc: "Arm drag-to-move, edge resize, and progress drags; commits publish through SubscribeMove/SubscribeResize/SubscribeProgress.",
				Get: func(w core.Widget) any { return w.(*GanttBar).Editable },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.Editable = v.(bool); b.Repaint() }},
			{Name: "Critical", Label: "Critical", Type: catalog.FieldBool, Default: false,
				Doc: "Paint the task in the error tone, its track tinted too, so it reads as critical before any of it is done.",
				Get: func(w core.Widget) any { return w.(*GanttBar).Critical },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.Critical = v.(bool); b.Repaint() }},
			{Name: "LabelOutside", Label: "Label beside the bar", Type: catalog.FieldBool, Default: false,
				Doc: "Keep the label beside the bar, never on it, where it reads on any fill.",
				Get: func(w core.Widget) any { return w.(*GanttBar).LabelOutside },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.LabelOutside = v.(bool); b.Repaint() }},
			{Name: "BarHeightUnits", Label: "Bar height (units)", Type: catalog.FieldFloat, Default: 5.0,
				Doc: "Bar thickness as a multiple of the spacing base; the cell pads one unit above and below.",
				Get: func(w core.Widget) any { return w.(*GanttBar).BarHeightUnits },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.BarHeightUnits = v.(float64); b.Repaint() }},
		},
		Features: []catalog.FieldSpec{
			{Name: "Kind", Label: "Shape", Type: catalog.FieldEnum, Default: GanttBarTask,
				Doc: "Which form the cell paints: a task bar, a milestone diamond or a summary bracket.",
				Options: []catalog.FieldOption{
					{Value: GanttBarTask, Label: "Task"},
					{Value: GanttBarMilestone, Label: "Milestone"},
					{Value: GanttBarSummary, Label: "Summary"},
				},
				Get: func(w core.Widget) any { return w.(*GanttBar).Kind },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.Kind = v.(GanttBarKind); b.Repaint() }},
		},
		Style: []catalog.FieldSpec{
			{Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*GanttBar).Fill },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.Fill = v.(theme.ColorValue); b.Repaint() }},
			{Name: "ProgressFill", Label: "Progress fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*GanttBar).ProgressFill },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.ProgressFill = v.(theme.ColorValue); b.Repaint() }},
			{Name: "MilestoneFill", Label: "Milestone fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*GanttBar).MilestoneFill },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.MilestoneFill = v.(theme.ColorValue); b.Repaint() }},
			{Name: "SummaryFill", Label: "Summary fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*GanttBar).SummaryFill },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.SummaryFill = v.(theme.ColorValue); b.Repaint() }},
			{Name: "TextColor", Label: "Text color", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*GanttBar).TextColor },
				Set: func(w core.Widget, v any) { b := w.(*GanttBar); b.TextColor = v.(theme.ColorValue); b.Repaint() }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "GanttBar",
		Name:            "Task",
		Summary:         "Dated bar with a progress fill; pins Kind to Task.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Kind", Value: GanttBarTask}},
		InspectorFields: []string{"Fill", "ProgressFill", "TextColor", "BarHeightUnits"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "GanttBar",
		Name:            "Milestone",
		Summary:         "Single-date diamond; pins Kind to Milestone.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Kind", Value: GanttBarMilestone}},
		InspectorFields: []string{"MilestoneFill", "TextColor"},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "GanttBar",
		Name:            "Summary",
		Summary:         "Bracket spanning its children's dates; pins Kind to Summary.",
		FieldOverrides:  []catalog.FieldOverride{{Field: "Kind", Value: GanttBarSummary}},
		InspectorFields: []string{"SummaryFill", "TextColor", "BarHeightUnits"},
	})
}
