package uml

import (
	"errors"

	"github.com/ricochet2200/glimmer/graphs"
)

// markerFor maps a Relation end to the Graph marker that draws it.
func markerFor(e End) graphs.EdgeMarker {
	switch e {
	case EndArrow:
		return graphs.MarkerOpenArrow
	case EndInheritance:
		return graphs.MarkerOpenTriangle
	case EndComposition:
		return graphs.MarkerFilledDiamond
	case EndAggregation:
		return graphs.MarkerOpenDiamond
	case EndLollipop:
		return graphs.MarkerLollipop
	default:
		return graphs.MarkerNone
	}
}

// AddRelation draws one relationship between two classes. It is the general
// form of the Add* edge constructors: either end can carry any decoration,
// the line can be dashed, and each end and the middle can be named.
//
// **Requires:** r.From and r.To name classes, packages or notes already added.
// **Ensures:** the edge runs From to To, with FromEnd at From and ToEnd at To;
// the label sits on the line over a backing in the canvas colour, and the
// cardinalities sit beside their ends, off the line and clear of the marker,
// the boxes and the other labels (see Arrange for room between the boxes).
// **On error:** an unknown id returns the Graph's error and adds nothing.
func (d *Diagram) AddRelation(r Relation) error {
	e := &graphs.GraphEdge{
		FromID:         r.From,
		ToID:           r.To,
		Style:          graphs.EdgeOrthogonal,
		SourceMarker:   markerFor(r.FromEnd),
		TargetMarker:   markerFor(r.ToEnd),
		Label:          r.Label,
		LabelPlacement: graphs.LabelOnLine,
		SourceLabel:    r.FromCardinality,
		TargetLabel:    r.ToCardinality,
		EndLabelsClear: true,
	}
	if r.Dashed {
		e.Line = graphs.LineDashed
	}
	return d.graph.AddEdge(e)
}

// Note returns the Note registered for id, or nil.
func (d *Diagram) Note(id string) *Note { return d.notes[id] }

// AddNote registers a UML note. If n.TenantID is non-empty the named package
// must already be added.
//
// **On error:** an empty NodeID, a duplicate id or an unknown package returns
// an error and adds nothing.
func (d *Diagram) AddNote(n Note) error {
	if n.NodeID == "" {
		return errors.New("uml: Note.NodeID required")
	}
	if _, dup := d.notes[n.NodeID]; dup {
		return errors.New("uml: duplicate note id: " + n.NodeID)
	}
	stored := n
	if err := d.graph.AddNode(&graphs.GraphNode{
		NodeID:   n.NodeID,
		ParentID: n.TenantID,
		Widget:   newNoteWidget(n),
		UserData: &stored,
	}); err != nil {
		return err
	}
	d.notes[n.NodeID] = &stored
	return nil
}

// AddNoteLink ties a note to the class it is about with a dashed line that
// carries no decoration.
func (d *Diagram) AddNoteLink(noteID, targetID string) error {
	return d.graph.AddEdge(&graphs.GraphEdge{
		FromID: noteID,
		ToID:   targetID,
		Style:  graphs.EdgeOrthogonal,
		Line:   graphs.LineDashed,
	})
}
