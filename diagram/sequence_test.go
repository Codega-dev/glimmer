package diagram

import (
	"reflect"
	"strings"
	"testing"
)

func sampleSequence() *Doc {
	fill := ParseStyle("fill:aqua").Fill
	return &Doc{Kind: KindSequence, Sequence: &Sequence{
		Participants: []*Participant{
			{Key: "p0", ID: "A", Kind: PartActor, Label: Text{Raw: "Alice"}, Box: "b0",
				Links: []SeqLink{{Label: "Docs", URL: "https://example.org"}}, Properties: []SeqProperty{{Key: "n", Value: "3"}}},
			{Key: "p1", ID: "B", Label: Text{Raw: "B"}},
		},
		Boxes: []*SeqBox{{ID: "b0", Name: Text{Raw: "Front"}, Color: "aqua", Fill: fill}},
		Items: []SeqItem{
			&SeqAutonumber{Key: "i0", HasStart: true, Start: 1},
			&SeqMessage{Key: "i1", From: "A", To: "B", Text: Text{Raw: "hi"}, Activate: true},
			&SeqNote{Key: "i2", Placement: NoteOver, Participants: []string{"A", "B"}, Text: Text{Raw: "n"}},
			&SeqFragment{Key: "i3", Kind: FragAlt, Label: Text{Raw: "ok"}, Fill: fill,
				Items:    []SeqItem{&SeqMessage{Key: "i4", From: "B", To: "A"}},
				Branches: []*SeqBranch{{Key: "i5", Label: Text{Raw: "else"}, Items: []SeqItem{&SeqActivation{Key: "i6", Participant: "A"}}}}},
			&SeqCreate{Key: "i7", Participant: "B"},
			&SeqDestroy{Key: "i8", Participant: "B"},
		},
	}}
}

// Writing through a clone leaves the sequence it came from unchanged.
func TestSequenceClone_Deep(t *testing.T) {
	d := sampleSequence()
	want := sampleSequence()
	c := d.Clone()
	if !reflect.DeepEqual(c, d) {
		t.Fatal("clone differs from original")
	}
	s := c.Sequence
	s.Participants[0].ID = "X"
	s.Participants[0].Links[0].URL = "X"
	s.Participants[0].Properties[0].Value = "X"
	s.Boxes[0].Fill.Literal.R = 99
	s.Boxes[0].Name.Raw = "X"
	s.Items[1].(*SeqMessage).Text.Raw = "X"
	s.Items[2].(*SeqNote).Participants[0] = "X"
	f := s.Items[3].(*SeqFragment)
	f.Fill.Literal.G = 99
	f.Items[0].(*SeqMessage).From = "X"
	f.Branches[0].Label.Raw = "X"
	f.Branches[0].Items[0].(*SeqActivation).On = true
	s.Items = append(s.Items[:1], s.Items[2:]...)
	if !reflect.DeepEqual(d, want) {
		t.Errorf("writing through the clone changed the original")
	}
}

func TestSequenceValidate(t *testing.T) {
	if err := sampleSequence().Validate(); err != nil {
		t.Fatalf("sample: %v", err)
	}
	for name, edit := range map[string]func(s *Sequence){
		"empty id":         func(s *Sequence) { s.Participants[1].ID = "" },
		"duplicate id":     func(s *Sequence) { s.Participants[1].ID = "A" },
		"duplicate key":    func(s *Sequence) { s.Participants[1].Key = "p0" },
		"unknown box":      func(s *Sequence) { s.Participants[1].Box = "nope" },
		"unknown sender":   func(s *Sequence) { s.Items[1].(*SeqMessage).From = "Z" },
		"unknown target":   func(s *Sequence) { s.Items[1].(*SeqMessage).To = "Z" },
		"note of nobody":   func(s *Sequence) { s.Items[2].(*SeqNote).Participants = nil },
		"note of three":    func(s *Sequence) { s.Items[2].(*SeqNote).Participants = []string{"A", "B", "A"} },
		"left of two":      func(s *Sequence) { n := s.Items[2].(*SeqNote); n.Placement = NoteLeftOf },
		"create of nobody": func(s *Sequence) { s.Items[4].(*SeqCreate).Participant = "Z" },
		"nested message":   func(s *Sequence) { s.Items[3].(*SeqFragment).Items[0].(*SeqMessage).To = "Z" },
		"duplicate item":   func(s *Sequence) { s.Items[4].(*SeqCreate).Key = "i0" },
		"duplicate box":    func(s *Sequence) { s.Boxes = append(s.Boxes, &SeqBox{ID: "b0"}) },
		"box with no id":   func(s *Sequence) { s.Boxes = append(s.Boxes, &SeqBox{}) },
	} {
		d := sampleSequence()
		edit(d.Sequence)
		if err := d.Validate(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	// A destroy or an activation may name a participant nothing declared: Mermaid
	// reads such a statement without making one.
	d := sampleSequence()
	d.Sequence.Items = append(d.Sequence.Items, &SeqDestroy{Participant: "Z"}, &SeqActivation{Participant: "Z", On: true})
	if err := d.Validate(); err != nil {
		t.Errorf("destroy and activation of an undeclared participant: %v", err)
	}
	// The payload must match the kind.
	d = sampleSequence()
	d.Kind = KindFlowchart
	if err := d.Validate(); err == nil || !strings.Contains(err.Error(), "Sequence") {
		t.Errorf("flowchart with a sequence payload: %v", err)
	}
}

func TestSequenceWalk(t *testing.T) {
	s := sampleSequence().Sequence
	var got []string
	s.Walk(func(it SeqItem, depth int) { got = append(got, it.SeqKey()+strings.Repeat("'", depth)) })
	if want := "i0 i1 i2 i3 i4' i6' i7 i8"; strings.Join(got, " ") != want {
		t.Errorf("walk %v, want %s", got, want)
	}
	if n := s.MessageCount(); n != 2 {
		t.Errorf("%d messages", n)
	}
	if s.Participant("B") == nil || s.Participant("Q") != nil {
		t.Errorf("Participant lookup")
	}
}
