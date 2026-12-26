package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	emptyFields, emptySignal := kanbanEmptyCatalog()
	catalog.Register(catalog.Widget{
		Name:        "Kanban",
		Summary:     "Drag-and-drop board: lanes of selectable card tiles, moves persisted through a move source.",
		Category:    "inputs",
		Constructor: "NewKanban",
		Qualifier:   "inputs",
		DataShape:   catalog.DataShapeBoard,
		Outputs: []catalog.BindOutput{{
			Field: "selectedCard", Type: "string",
			Accessor: "SelectedCardKey", Subscribe: "SubscribeSelectedChanged", EventArg: "string",
		}},
		Signals: []catalog.SignalEntry{
			{Name: "SelectedChanged", ParamType: "string"},
			{Name: "CardClicked", ParamType: "string"},
			{Name: "CardActivated", ParamType: "string"},
			{Name: "MoveFailed", ParamType: "KanbanMoveFailure"},
			emptySignal,
		},
		New: func(id string) core.Widget { return NewKanban(id) },
		Example: func(w core.Widget) {
			kb := w.(*Kanban)
			if len(kb.Columns()) > 0 {
				return
			}
			kb.SetColumns([]KanbanColumn{
				{Key: "todo", Title: "To Do"},
				{Key: "doing", Title: "Doing", WipLimit: 3},
				{Key: "done", Title: "Done"},
			})
			kb.SetCardFields([]KanbanCardField{
				{Key: "changed", Label: "Changed", Shown: true},
				{Key: "steps", Label: "Steps", Shown: true},
			})
			kb.SetCards([]KanbanCard{
				{Key: "1", Column: "todo", Title: "Fix login redirect", Icon: theme.IconFilter, IconLabel: "Bug"},
				{Key: "2", Column: "todo", Title: "Write release notes"},
				{Key: "3", Column: "doing", Title: "Board keyboard support", Badge: "P1", Labels: []string{"ui"}, Assignees: []string{"Ada Lovelace"}, Values: []KanbanCardValue{
					{Key: "changed", Text: "12m"},
					{Key: "steps", Text: "2 of 5", Progress: 0.4, HasProgress: true, Tone: ToneInfo},
				}},
				{Key: "4", Column: "doing", Title: "Lane limit", Values: []KanbanCardValue{{Key: "changed", Text: "3h"}}},
				{Key: "5", Column: "done", Title: "Split kanban.go"},
			})
		},
		Fields: emptyFields,
		Features: []catalog.FieldSpec{
			{Name: "LaneLimit", Label: "Cards shown per lane", Type: catalog.FieldInt, Default: kanbanDefaultLaneLimit,
				Get: func(w core.Widget) any { return w.(*Kanban).LaneLimit },
				Set: func(w core.Widget, v any) { w.(*Kanban).SetLaneLimit(v.(int)) }},
			{Name: "Movable", Label: "Cards can be moved", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Kanban).Movable },
				Set: func(w core.Widget, v any) { w.(*Kanban).SetMovable(v.(bool)) }},
		},
		Style: []catalog.FieldSpec{
			{Name: "GapMult", Label: "Lane gap", Type: catalog.FieldInt, Default: 0,
				Get: func(w core.Widget) any { return w.(*Kanban).GapMult },
				Set: func(w core.Widget, v any) { w.(*Kanban).SetGapMult(v.(int)) }},
		},
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "Kanban",
		Name:            "Default",
		Summary:         "Lanes of selectable cards with drag-and-drop moves; surfaces the lane gap.",
		InspectorFields: []string{},
	})
}
