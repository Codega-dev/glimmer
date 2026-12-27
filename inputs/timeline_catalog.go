package inputs

import (
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	emptyFields, emptyActionSignal := emptySlotCatalog(timelineEmptyIconDefault,
		func(w core.Widget) any { return w.(*Timeline).EmptyIcon },
		func(w core.Widget, v any) { tl := w.(*Timeline); tl.EmptyIcon = v.(string); tl.Repaint() },
		func(w core.Widget) any { return w.(*Timeline).EmptyTitle },
		func(w core.Widget, v any) { tl := w.(*Timeline); tl.EmptyTitle = v.(string); tl.Repaint() },
		func(w core.Widget) any { return w.(*Timeline).EmptyHint },
		func(w core.Widget, v any) { tl := w.(*Timeline); tl.EmptyHint = v.(string); tl.Repaint() },
		func(w core.Widget) any { return w.(*Timeline).EmptyAction },
		func(w core.Widget, v any) { tl := w.(*Timeline); tl.EmptyAction = v.(string); tl.Repaint() },
	)
	catalog.Register(catalog.Widget{
		Name:        "Timeline",
		Summary:     "Vertical event feed: avatar or dot, actor line, body; Feed adds a rail, day groups and relative time.",
		Category:    "display",
		Constructor: "NewTimeline",
		Qualifier:   "inputs",
		New:         func(id string) core.Widget { return NewTimeline(id) },
		Example: func(w core.Widget) {
			tl := w.(*Timeline)
			if tl.Count() > 0 {
				return
			}
			now := clock.Now()
			tl.SetEvents([]TimelineEvent{
				{ID: "1", Actor: "Ada Lovelace", Action: "commented on", Target: "ENG-142", Body: "The first version is ready for review.", Timestamp: now.AddDate(0, 0, -1).Unix()},
				{ID: "2", Actor: "Grace Hopper", Action: "moved", Target: "ENG-142", Body: "Moved to in progress.", Timestamp: now.Add(-2 * time.Hour).Unix()},
				{ID: "3", Actor: "Alan Turing", Action: "commented on", Target: "ENG-143", Body: "The follow-up is scoped and ready.", Timestamp: now.Add(-time.Hour).Unix()},
			})
		},
		Methods: []catalog.MethodEntry{
			{Name: "Clear", Doc: "Empties the feed."},
		},
		Signals: []catalog.SignalEntry{emptyActionSignal},
		Fields:  emptyFields,
		Features: []catalog.FieldSpec{
			{Name: "Variant", Label: "Variant", Type: catalog.FieldEnum, Default: TimelineComfortable,
				Options: []catalog.FieldOption{
					{Value: TimelineComfortable, Label: "Comfortable"},
					{Value: TimelineCompact, Label: "Compact"},
					{Value: TimelineFeed, Label: "Feed"},
				},
				Get: func(w core.Widget) any { return w.(*Timeline).Variant() },
				Set: func(w core.Widget, v any) { w.(*Timeline).SetVariant(v.(TimelineVariant)) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "GapMult", Label: "Row gap", Type: catalog.FieldInt, Default: 0,
				Doc: "Gap between event rows, as a spacing-grid multiple.",
				Get: func(w core.Widget) any { return w.(*Timeline).GapMult },
				Set: func(w core.Widget, v any) { w.(*Timeline).SetGapMult(v.(int)) }},
			{Name: "DotSize", Label: "Dot size", Type: catalog.FieldDim, Default: theme.DimValue{},
				Get: func(w core.Widget) any { return w.(*Timeline).effDotSizeValue() },
				Set: func(w core.Widget, v any) { w.(*Timeline).SetDotSize(v.(theme.DimValue)) }},
		},
	})
	catalog.RegisterEnumVariants("Timeline", "Variant", []catalog.EnumVariant{
		{Name: "Comfortable", Value: TimelineComfortable, Summary: "Roomy event rows (default)."},
		{Name: "Compact", Value: TimelineCompact, Summary: "Tight event rows for dense queues."},
		{Name: "Feed", Value: TimelineFeed, Summary: "Activity feed: rail, day groups, one-line events with relative time."},
	})
	catalog.RegisterVariant(catalog.Variant{
		Base:    "Timeline",
		Name:    "CompactDots",
		Summary: "Compact density with smaller event dots.",
		FieldOverrides: []catalog.FieldOverride{
			{Field: "Variant", Value: TimelineCompact},
			{Field: "DotSize", Value: theme.DimValue{Literal: 20}},
		},
	})
	var _ = theme.Active
}
