package graphs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "Graph",
		Summary:     "DAG node/edge editor canvas.",
		Category:    "display",
		Constructor: "NewGraph",
		Qualifier:   "graphs",
		// A Graph stamps one node per row through its item template — the
		// same appetite class as a stamping Container, routed to the graph
		// flow (nodes + edges) rather than the columns flow.
		DataShape: catalog.DataShapeRows,
		Signals: []catalog.SignalEntry{
			{Name: "NodeActivated", ParamType: "string"},
			{Name: "SelectionChanged", ParamType: "[]string"},
		},
		New: func(id string) core.Widget { return NewGraph(id) },
		Example: func(w core.Widget) {
			g := w.(*Graph)
			if !g.ReadOnly || len(g.Nodes()) > 0 {
				return
			}
			for i, label := range []string{"Start", "Check", "Done"} {
				c := inputs.NewCard("seed-" + label)
				c.CardVariant = inputs.CardFilled
				c.SetHeadline(label)
				_ = g.AddNode(&GraphNode{NodeID: label, X: i * 120, Y: (i % 2) * 70, Widget: c})
			}
			_ = g.AddEdge(&GraphEdge{FromID: "Start", ToID: "Check", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
			_ = g.AddEdge(&GraphEdge{FromID: "Check", ToID: "Done", Style: EdgeOrthogonal, TargetMarker: MarkerArrow})
		},
		Features: []catalog.FieldSpec{
			{
				Name: "ShowGrid", Label: "Show grid", Type: catalog.FieldBool, Default: true,
				Get: func(w core.Widget) any { return w.(*Graph).ShowGrid },
				Set: func(w core.Widget, v any) { w.(*Graph).ShowGrid = v.(bool) },
			},
			{
				Name: "Zoom", Label: "Zoom", Type: catalog.FieldFloat, Default: 1.0,
				Get: func(w core.Widget) any { return w.(*Graph).Zoom },
				Set: func(w core.Widget, v any) { w.(*Graph).Zoom = v.(float64) },
			},
			{
				Name: "MinZoom", Label: "Minimum zoom", Type: catalog.FieldFloat, Default: 0.2,
				Doc: "Lower clamp applied to Zoom.",
				Get: func(w core.Widget) any { return w.(*Graph).MinZoom },
				Set: func(w core.Widget, v any) { w.(*Graph).MinZoom = v.(float64) },
			},
			{
				Name: "MaxZoom", Label: "Maximum zoom", Type: catalog.FieldFloat, Default: 4.0,
				Doc: "Upper clamp applied to Zoom.",
				Get: func(w core.Widget) any { return w.(*Graph).MaxZoom },
				Set: func(w core.Widget, v any) { w.(*Graph).MaxZoom = v.(float64) },
			},
			{
				Name: "Strategy", Label: "Arrange strategy", Type: catalog.FieldEnum, Default: ArrangeDagre,
				Options: []catalog.FieldOption{
					{Value: ArrangeDagre, Label: "Layered (Dagre)"},
					{Value: ArrangeHola, Label: "Stress (Hola)"},
				},
				Doc: "Node-placement algorithm AutoArrange runs.",
				Get: func(w core.Widget) any { return w.(*Graph).Strategy },
				Set: func(w core.Widget, v any) { w.(*Graph).Strategy = v.(ArrangeStrategy) },
			},
			{
				Name: "WaypointsEditable", Label: "Editable waypoints", Type: catalog.FieldBool, Default: false,
				Doc: "Gates the waypoint gestures on edges.",
				Get: func(w core.Widget) any { return w.(*Graph).WaypointsEditable },
				Set: func(w core.Widget, v any) { w.(*Graph).WaypointsEditable = v.(bool) },
			},
			{
				Name: "ReadOnly", Label: "Read only", Type: catalog.FieldBool, Default: false,
				Doc: "A figure: no selection, drag, resize, edge drawing or wheel zoom; the page scrolls over it.",
				Get: func(w core.Widget) any { return w.(*Graph).ReadOnly },
				Set: func(w core.Widget, v any) { w.(*Graph).SetReadOnly(v.(bool)) },
			},
			{
				Name: "FitWidth", Label: "Fit width", Type: catalog.FieldBool, Default: false,
				Doc: "Sizes the graph to its content at the available width: never scaled up, never below 0.5, whole height shown.",
				Get: func(w core.Widget) any { return w.(*Graph).FitWidth },
				Set: func(w core.Widget, v any) { g := w.(*Graph); g.FitWidth = v.(bool); g.relayout() },
			},
		},
		Style: []catalog.FieldSpec{
			{
				Name: "Fill", Label: "Fill", Type: catalog.FieldColor, Default: theme.ColorValue{},
				Get: func(w core.Widget) any { return w.(*Graph).effFill() },
				Set: func(w core.Widget, v any) { g := w.(*Graph); g.Fill = v.(theme.ColorValue); g.surfaceStyle = nil },
			},
			{
				Name: "GridSpacing", Label: "Grid spacing", Type: catalog.FieldInt, Default: 50,
				Doc: "World-space distance between grid lines; the grid scales with zoom.",
				Get: func(w core.Widget) any { return w.(*Graph).GridSpacing },
				Set: func(w core.Widget, v any) { g := w.(*Graph); g.GridSpacing = v.(int); g.Repaint() },
			},
			{
				Name: "EdgesVisible", Label: "Show edges", Type: catalog.FieldBool, Default: true,
				Doc: "Draws the committed edges; off leaves the nodes alone on the canvas.",
				Get: func(w core.Widget) any { return w.(*Graph).EdgesVisible },
				Set: func(w core.Widget, v any) { g := w.(*Graph); g.EdgesVisible = v.(bool); g.Repaint() },
			},
			{
				Name: "EdgeLabelsOnHover", Label: "Labels on hover", Type: catalog.FieldBool, Default: false,
				Doc: "Hides edge labels until the pointer is over their edge, which keeps a dense graph legible.",
				Get: func(w core.Widget) any { return w.(*Graph).EdgeLabelsOnHover },
				Set: func(w core.Widget, v any) { g := w.(*Graph); g.EdgeLabelsOnHover = v.(bool); g.Repaint() },
			},
		},
	})
	registerGraphVariants()
}
