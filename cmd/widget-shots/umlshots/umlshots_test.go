package umlshots

import (
	"testing"

	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/scenes"
	"github.com/ricochet2200/glimmer/uml"
)

// TestShots_AreReadOnlyFiguresWithTheirParts: every scene is registered, is a
// read-only diagram, and between them they show each part the figure adds.
func TestShots_AreReadOnlyFiguresWithTheirParts(t *testing.T) {
	registered := map[string]bool{}
	for _, s := range scenes.All() {
		registered[s.Name] = true
	}
	var classes, notes, lollipops, abstract, static int
	for _, s := range All() {
		if !registered[s.Name] {
			t.Errorf("%s is not registered as a scene", s.Name)
		}
		d, ok := s.Make().(*uml.Diagram)
		if !ok || !d.ReadOnly || !d.Graph().ReadOnly {
			t.Errorf("%s is not a read-only diagram", s.Name)
			continue
		}
		for _, n := range d.Graph().Nodes() {
			switch v := n.UserData.(type) {
			case *uml.ClassNode:
				classes++
				for _, f := range v.Fields {
					abstract += b2i(f.Classifier == uml.ClassifierAbstract)
					static += b2i(f.Classifier == uml.ClassifierStatic)
				}
				for _, m := range v.Methods {
					abstract += b2i(m.Classifier == uml.ClassifierAbstract)
					static += b2i(m.Classifier == uml.ClassifierStatic)
				}
			case *uml.Note:
				notes++
			}
		}
		for _, e := range d.Graph().Edges() {
			lollipops += b2i(e.SourceMarker == graphs.MarkerLollipop || e.TargetMarker == graphs.MarkerLollipop)
		}
	}
	if classes == 0 || notes == 0 || lollipops == 0 || abstract == 0 || static == 0 {
		t.Errorf("classes=%d notes=%d lollipops=%d abstract=%d static=%d: a part is not shown", classes, notes, lollipops, abstract, static)
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// TestShots_CardinalitiesClearOfEverything: in every scene, as it is placed on
// its canvas, no cardinality box meets a line, a marker, a box or another
// label.
func TestShots_CardinalitiesClearOfEverything(t *testing.T) {
	labels := 0
	for _, s := range scenes.All() {
		if len(s.Name) < 11 || s.Name[:11] != "uml-figure-" {
			continue
		}
		d, ok := scenes.Place(s).(*uml.Diagram)
		if !ok {
			t.Fatalf("%s is not a diagram", s.Name)
		}
		a := d.Graph().AuditEndLabels()
		labels += a.Labels
		if a.OnLines+a.OnMarkers+a.OnNodes+a.OnLabels != 0 {
			t.Errorf("%s: cardinalities meet something: %+v", s.Name, a)
		}
	}
	if labels < 8 {
		t.Errorf("only %d cardinalities across the scenes", labels)
	}
}

// TestShots_DenseSceneIsDense: about eight classes with mixed relations, two
// packages and a note.
func TestShots_DenseSceneIsDense(t *testing.T) {
	var dense Shot
	for _, s := range All() {
		if s.Name == "uml-figure-dense" {
			dense = s
		}
	}
	d := dense.Make().(*uml.Diagram)
	classes, packages, notes := 0, 0, 0
	for _, n := range d.Graph().Nodes() {
		switch n.UserData.(type) {
		case *uml.ClassNode:
			classes++
		case *uml.Package:
			packages++
		case *uml.Note:
			notes++
		}
	}
	kinds := map[graphs.EdgeMarker]bool{}
	for _, e := range d.Graph().Edges() {
		kinds[e.SourceMarker], kinds[e.TargetMarker] = true, true
	}
	if classes < 8 || packages != 2 || notes < 1 || len(kinds) < 6 {
		t.Errorf("classes=%d packages=%d notes=%d marker kinds=%d", classes, packages, notes, len(kinds))
	}
}
