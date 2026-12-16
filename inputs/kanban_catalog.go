package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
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
		New:    func(id string) core.Widget { return NewKanban(id) },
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
