package mermaid

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

// seqRejects lists the corpus files Mermaid 12.4.1 itself rejects; the reader
// makes exactly the statements it cannot read raw.
var seqRejects = map[string]string{
	"055.mmd": "`autonumber 10.001`: a number has at most two decimals",
	"078.mmd": "`-` shorthand on a participant that is not active (the database raises an error)",
	"144.mmd": "participant metadata that is not YAML (a quote that never closes)",
	"145.mmd": "participant metadata with no colon",
	"146.mmd": "participant metadata with no closing brace",
	"157.mmd": "`<` in a participant id",
	"158.mmd": "`:` in a participant id",
}

func TestSequenceCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/sequence")
	if len(files) != 181 {
		t.Errorf("%d sequence corpus files, want 181", len(files))
	}
	withRaw := 0
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		base := filepath.Base(f)
		if at, bad := deniedIn(readFile(t, f)); bad {
			t.Errorf("%s holds a denied name at byte %d", base, at)
		}
		if d.Kind != diagram.KindSequence {
			t.Errorf("%s: kind %s", base, d.Kind)
		}
		if _, bad := seqRejects[base]; bad {
			withRaw++
			if len(d.Raw) == 0 {
				t.Errorf("%s: no raw statement, want the one Mermaid rejects", base)
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
	if withRaw != len(seqRejects) {
		t.Errorf("%d rejected of %d listed", withRaw, len(seqRejects))
	}
}

// --- reading -----------------------------------------------------------------------

func seqOf(t *testing.T, src string) *diagram.Sequence {
	t.Helper()
	return mustParse(t, "sequenceDiagram\n"+src).Sequence
}

func seqPart(t *testing.T, s *diagram.Sequence, id string) *diagram.Participant {
	t.Helper()
	if p := s.Participant(id); p != nil {
		return p
	}
	t.Fatalf("no participant %q", id)
	return nil
}

// seqMsgs lists the messages in reading order as `from>to text`.
func seqMsgs(s *diagram.Sequence) []string {
	var out []string
	s.Walk(func(it diagram.SeqItem, _ int) {
		if m, ok := it.(*diagram.SeqMessage); ok {
			out = append(out, m.From+">"+m.To+" "+m.Text.Raw)
		}
	})
	return out
}

func TestSequenceRead_Participants(t *testing.T) {
	s := seqOf(t, "  participant A as Alice\n  actor B\n  participant C@{ \"type\": \"database\" } as Cee\n  participant D@{ \"type\": \"queue\", \"alias\": \"Dee\" }\n  A->>E: x\n  participant A\n  participant B as Bob\n")
	got := ""
	for _, p := range s.Participants {
		got += fmt.Sprintf("%s:%s:%s ", p.ID, p.Kind, p.Label.Raw)
	}
	// A is not re-declared by a bare `participant A`; B takes its alias and its kind
	// (a `participant` after an `actor` replaces both).
	if want := "A:participant:Alice B:participant:Bob C:database:Cee D:queue:Dee E:participant:E "; got != want {
		t.Errorf("participants %q, want %q", got, want)
	}
	if k := seqOf(t, "  participant A\n  A->>B: x\n").Participants[0].Key; k != "p0" {
		t.Errorf("key %q", k)
	}
}

func TestSequenceRead_ArrowsAndShorthand(t *testing.T) {
	for _, c := range []struct {
		arrow string
		line  diagram.LineKind
		head  diagram.SeqHead
		ends  diagram.SeqEnds
	}{
		{"->>", diagram.LineSolid, diagram.HeadArrow, diagram.EndsTo}, {"-->>", diagram.LineDotted, diagram.HeadArrow, diagram.EndsTo},
		{"<<->>", diagram.LineSolid, diagram.HeadArrow, diagram.EndsBoth}, {"<<-->>", diagram.LineDotted, diagram.HeadArrow, diagram.EndsBoth},
		{"->", diagram.LineSolid, diagram.HeadNone, diagram.EndsTo}, {"-->", diagram.LineDotted, diagram.HeadNone, diagram.EndsTo},
		{"-x", diagram.LineSolid, diagram.HeadCross, diagram.EndsTo}, {"--x", diagram.LineDotted, diagram.HeadCross, diagram.EndsTo},
		{"-)", diagram.LineSolid, diagram.HeadAsync, diagram.EndsTo}, {"--)", diagram.LineDotted, diagram.HeadAsync, diagram.EndsTo},
		{`-|\`, diagram.LineSolid, diagram.HeadSolidTop, diagram.EndsTo}, {"--|/", diagram.LineDotted, diagram.HeadSolidBottom, diagram.EndsTo},
		{`-\\`, diagram.LineSolid, diagram.HeadStickTop, diagram.EndsTo}, {"--//", diagram.LineDotted, diagram.HeadStickBottom, diagram.EndsTo},
		{"/|-", diagram.LineSolid, diagram.HeadSolidTop, diagram.EndsFrom}, {`\|--`, diagram.LineDotted, diagram.HeadSolidBottom, diagram.EndsFrom},
		{"//-", diagram.LineSolid, diagram.HeadStickTop, diagram.EndsFrom}, {`\\--`, diagram.LineDotted, diagram.HeadStickBottom, diagram.EndsFrom},
	} {
		s := seqOf(t, "  A"+c.arrow+"B: hi\n")
		m, ok := s.Items[0].(*diagram.SeqMessage)
		if !ok || m.From != "A" || m.To != "B" || m.Line != c.line || m.Head != c.head || m.Ends != c.ends || m.Text.Raw != "hi" {
			t.Errorf("%s reads as %+v", c.arrow, s.Items[0])
		}
		if tok := seqArrowToken(m); tok != c.arrow {
			t.Errorf("%s is written %s", c.arrow, tok)
		}
	}
	s := seqOf(t, "  A->>+B: on\n  B-->>-A: off\n  A->>()B: c1\n  A()->>B: c2\n  A()->>()B: c3\n")
	var flags []string
	for _, it := range s.Items {
		m := it.(*diagram.SeqMessage)
		flags = append(flags, fmt.Sprintf("%v%v%d", m.Activate, m.Deactivate, m.Central))
	}
	if got := strings.Join(flags, " "); got != "truefalse0 falsetrue0 falsefalse1 falsefalse2 falsefalse3" {
		t.Errorf("shorthands %q", got)
	}
}

func TestSequenceRead_Text(t *testing.T) {
	s := seqOf(t, "  A->>B: wrap: long text\n  A->>B:nowrap: short\n  A->>B:\n  A->>B: a#59; b#35; c # comment\n  A->>B: one; B->>A: two\n  A->>B: x <br/> y\n")
	m := func(i int) *diagram.SeqMessage { return s.Items[i].(*diagram.SeqMessage) }
	if m(0).Wrap != diagram.SeqWrapOn || m(0).Text.Raw != "long text" || m(1).Wrap != diagram.SeqWrapOff || m(1).Text.Raw != "short" {
		t.Errorf("wrap marks: %+v %+v", m(0), m(1))
	}
	if m(2).Text.Raw != "" || m(3).Text.Raw != "a#59; b#35; c" {
		t.Errorf("text %q %q", m(2).Text.Raw, m(3).Text.Raw)
	}
	if len(s.Items) != 7 || m(4).Text.Raw != "one" || m(5).From != "B" {
		t.Errorf("a `;` ends a statement: %v", seqMsgs(s))
	}
}

func TestSequenceRead_Notes(t *testing.T) {
	s := seqOf(t, "  Note left of A: l\n  note right of B: r\n  Note over A: o\n  Note over A,B: o2\n")
	var got []string
	for _, it := range s.Items {
		n := it.(*diagram.SeqNote)
		got = append(got, fmt.Sprintf("%d:%s:%s", n.Placement, strings.Join(n.Participants, "+"), n.Text.Raw))
	}
	if want := "0:A:l 1:B:r 2:A:o 2:A+B:o2"; strings.Join(got, " ") != want {
		t.Errorf("notes %v, want %s", got, want)
	}
	if len(s.Participants) != 2 {
		t.Errorf("a note names its participants: %d", len(s.Participants))
	}
}

func TestSequenceRead_Fragments(t *testing.T) {
	s := seqOf(t, "  loop L\n    A->>B: in\n    alt a\n      A->>B: x\n    else b\n      B->>A: y\n    else c\n    end\n  end\n  par p\n    A->>B: 1\n  and q\n    A->>B: 2\n  end\n  par_over po\n    A->>B: 3\n  end\n  critical c\n    A->>B: 4\n  option o\n    A->>B: 5\n  end\n  break b\n    A->>B: 6\n  end\n  rect rgb(1,2,3)\n    A->>B: 7\n  end\n  opt o\n  end\n")
	var kinds []string
	for _, it := range s.Items {
		f := it.(*diagram.SeqFragment)
		kinds = append(kinds, fmt.Sprintf("%s/%d", f.Label.Raw, len(f.Branches)))
	}
	if want := "L/0 p/1 po/0 c/1 b/0 rgb(1,2,3)/0 o/0"; strings.Join(kinds, " ") != want {
		t.Errorf("fragments %v, want %s", kinds, want)
	}
	loop := s.Items[0].(*diagram.SeqFragment)
	alt := loop.Items[1].(*diagram.SeqFragment)
	if len(alt.Items) != 1 || len(alt.Branches) != 2 || alt.Branches[0].Label.Raw != "b" || len(alt.Branches[0].Items) != 1 || len(alt.Branches[1].Items) != 0 {
		t.Errorf("alt %+v", alt)
	}
	if rect := s.Items[5].(*diagram.SeqFragment); rect.Kind != diagram.FragRect || rect.Fill == nil {
		t.Errorf("rect %+v", rect)
	}
	if depth := 0; true {
		s.Walk(func(_ diagram.SeqItem, d int) { depth = max(depth, d) })
		if depth != 2 {
			t.Errorf("nesting depth %d", depth)
		}
	}
}

func TestSequenceRead_Boxes(t *testing.T) {
	s := seqOf(t, "  box Aqua Front end\n    participant A\n    actor B\n  end\n  box rgb(1, 2, 3) Back\n    participant C\n  end\n  box Group name\n    participant D\n  end\n  box transparent\n    participant E\n  end\n  participant F\n")
	var got []string
	for _, b := range s.Boxes {
		got = append(got, b.ID+":"+b.Color+":"+b.Name.Raw)
	}
	if want := "b0:Aqua:Front end b1:rgb(1, 2, 3):Back b2::Group name b3:transparent:"; strings.Join(got, " ") != want {
		t.Errorf("boxes %v, want %s", got, want)
	}
	if seqPart(t, s, "A").Box != "b0" || seqPart(t, s, "C").Box != "b1" || seqPart(t, s, "F").Box != "" {
		t.Errorf("membership: %+v %+v %+v", s.Participants[0], s.Participants[2], s.Participants[5])
	}
	if s.Boxes[0].Fill == nil {
		t.Errorf("fill of Aqua not parsed")
	}
}

func TestSequenceRead_Autonumber(t *testing.T) {
	s := seqOf(t, "  autonumber\n  autonumber 5\n  autonumber 5 2\n  autonumber off\n  autonumber 1.5\n")
	var got []string
	for _, it := range s.Items {
		a := it.(*diagram.SeqAutonumber)
		got = append(got, seqAutonumberSrc(a))
	}
	if want := "autonumber|autonumber 5|autonumber 5 2|autonumber off|autonumber 1.5"; strings.Join(got, "|") != want {
		t.Errorf("autonumbers %v", got)
	}
	if a := s.Items[1].(*diagram.SeqAutonumber); !a.HasStart || !a.HasStep || a.Step != 1 {
		t.Errorf("`autonumber 5` has step 1: %+v", a)
	}
}

func TestSequenceRead_CreateDestroy(t *testing.T) {
	s := seqOf(t, "  participant A\n  create participant B as Bee\n  A->>B: hi\n  create actor C\n  B->>C: hi\n  destroy C\n  C-->>B: bye\n  Note over B: after\n")
	var got []string
	for _, it := range s.Items {
		switch v := it.(type) {
		case *diagram.SeqCreate:
			got = append(got, "create "+v.Participant)
		case *diagram.SeqDestroy:
			got = append(got, "destroy "+v.Participant)
		case *diagram.SeqMessage:
			got = append(got, "msg")
		case *diagram.SeqNote:
			got = append(got, "note")
		}
	}
	if want := "create B|msg|create C|msg|destroy C|msg|note"; strings.Join(got, "|") != want {
		t.Errorf("items %v", got)
	}
	if p := seqPart(t, s, "C"); p.Kind != diagram.PartActor || seqPart(t, s, "B").Label.Raw != "Bee" {
		t.Errorf("created participants: %+v", p)
	}
}

func TestSequenceRead_LinksAndProperties(t *testing.T) {
	s := seqOf(t, "  participant A\n  link A: Docs @ https://example.org/a\n  links A: {\"Home\": \"https://example.org\", \"Docs\": \"https://example.org/b\"}\n  properties A: {\"class\": \"svc\", \"n\": 3}\n  details A: box-1\n")
	a := seqPart(t, s, "A")
	if got := fmt.Sprint(a.Links); got != "[{Docs https://example.org/b} {Home https://example.org}]" {
		t.Errorf("links %v", got)
	}
	if got := fmt.Sprint(a.Properties); got != `[{class "svc"} {n 3}]` || a.Details != "box-1" {
		t.Errorf("properties %v details %q", got, a.Details)
	}
	// A redeclaration with an alias starts the participant over.
	s = seqOf(t, "  participant A\n  link A: Docs @ https://example.org\n  participant A as Alpha\n")
	if a := seqPart(t, s, "A"); len(a.Links) != 0 || a.Label.Raw != "Alpha" {
		t.Errorf("redeclared: %+v", a)
	}
}

func TestSequenceRead_DocLines(t *testing.T) {
	d := mustParse(t, "---\ntitle: Front\n---\nsequenceDiagram\n  title Body title\n  accTitle: Acc\n  accDescr: Desc\n")
	if d.Title != "Body title" || d.AccTitle != "Acc" || d.AccDescr != "Desc" {
		t.Errorf("title %q acc %q/%q: the body's title replaces the front matter's", d.Title, d.AccTitle, d.AccDescr)
	}
	d = mustParse(t, "---\ntitle: Front\n---\nsequenceDiagram\n  A->>B: x\n")
	if d.Title != "Front" {
		t.Errorf("title %q", d.Title)
	}
	d = mustParse(t, "sequenceDiagram\n  title: Legacy\n  accDescr {\n    one\n    two\n  }\n")
	if d.Title != "Legacy" || d.AccDescr != "one\ntwo" {
		t.Errorf("title %q descr %q", d.Title, d.AccDescr)
	}
}

// Habits of the lexer found by reading Mermaid's own output on odd input.
func TestSequenceRead_LexerHabits(t *testing.T) {
	d := mustParse(t, "sequenceDiagram\n  title   Spaced   \n  A->>B: x\n")
	if d.Title != "  Spaced   " {
		t.Errorf("title %q is kept as the line has it", d.Title)
	}
	d = mustParse(t, "sequenceDiagram\n  autonumber 5 ")
	if len(d.Raw) != 0 || len(d.Sequence.Items) != 1 {
		t.Errorf("a last statement with a space after it: raw %q items %d", rawTexts(d), len(d.Sequence.Items))
	}
	s := seqOf(t, "  participant A\n  box Red\n    destroy A\n    participant B\n  end\n  A->>B: x\n")
	if _, ok := s.Items[0].(*diagram.SeqDestroy); !ok || len(s.Items) != 2 {
		t.Errorf("a destroy in a box is an item: %+v", s.Items)
	}
	s = seqOf(t, "  participant A\n  links A: [\"x\", \"y\"]\n  links A: \"hi\"\n")
	if got := fmt.Sprint(seqPart(t, s, "A").Links); got != "[{0 h} {1 i}]" {
		t.Errorf("links of an array and a string are read by index, as Mermaid walks them: %v", got)
	}
	s = seqOf(t, "  participant D@{ type: entity\nalias: Dee }\n  participant E@{\n  type: entity\n  alias: Ee\n}\n")
	if len(s.Participants) != 1 || s.Participants[0].Label.Raw != "Dee" {
		t.Errorf("an indented block mapping is not YAML to Mermaid: %+v", s.Participants)
	}
	s = seqOf(t, "  rect #fff\n    A->>B: x\n  end\n")
	if f := s.Items[0].(*diagram.SeqFragment); f.Label.Raw != "" {
		t.Errorf("the colour of a rect after # is a comment: %q", f.Label.Raw)
	}
}

func TestSequenceRead_StatementKinds(t *testing.T) {
	d := mustParse(t, "sequenceDiagram\n  participant A # first\n  # a comment\n  %% another\n  A->>B: x; # trailing\n  alt y\n    A->>B: z\n  end\n\n  box Aqua\n    participant C\n  end\n")
	var kinds []string
	for _, st := range d.Source.Stmts {
		kinds = append(kinds, st.Kind)
	}
	if got, want := strings.Join(kinds, " "), "header participant comment comment message comment subgraph message subgraph-end blank subgraph participant subgraph-end"; got != want {
		t.Errorf("kinds %s\nwant  %s", got, want)
	}
	// What is inside a fragment or a box is in its group.
	for _, st := range d.Source.Stmts {
		if st.Kind == "message" && strings.Contains(d.Source.Text[st.Start:st.End], "z") && st.Group == "" {
			t.Errorf("a message in a fragment is at the top level")
		}
	}
}

// What Mermaid rejects, or accepts and ignores, is raw, and the rest of the
// diagram still reads.
func TestSequenceRead_Errors(t *testing.T) {
	for _, c := range []struct {
		name, src string
		raw       int
		msgs      string
	}{
		{"deactivate inactive", "A->>B: x\n  deactivate A\n  A->>B: y\n", 1, "A>B x A>B y"},
		{"deactivate after activate", "A->>B: x\n  activate A\n  deactivate A\n", 0, "A>B x"},
		{"shorthand deactivate inactive", "A->>-B: x\n  A->>B: y\n", 1, "A>B y"},
		{"create of existing", "participant A\n  create participant A\n  B->>A: x\n", 1, "B>A x"},
		{"message after create names another", "create participant B\n  A->>C: x\n  A->>B: y\n", 1, "A>B y"},
		{"message after destroy names another", "participant A\n  participant B\n  destroy B\n  A->>A: x\n  A->>B: y\n", 1, "A>B y"},
		{"participant in two boxes", "box Aqua\n  participant A\n  end\n  box Red\n  participant A\n  end\n", 1, ""},
		{"links that are not JSON", "participant A\n  links A: nope\n  A->>B: x\n", 1, "A>B x"},
		{"stray character", "A->>B: x\n  )\n  B->>A: y\n", 1, "A>B x B>A y"},
		{"empty accDescr", "accDescr {  }\n  A->>B: x\n", 1, "A>B x"},
		{"unclosed fragment", "loop x\n  A->>B: y\n", 1, "A>B y"},
		{"stray end", "A->>B: x\n  end\n", 1, "A>B x"},
		{"else outside alt", "loop x\n  else y\n  end\n", 1, ""},
		{"message with no text", "A->>B\n  A->>B: ok\n", 1, "A>B ok"},
	} {
		d := mustParse(t, "sequenceDiagram\n  "+c.src)
		if len(d.Raw) != c.raw {
			t.Errorf("%s: raw %q, want %d", c.name, rawTexts(d), c.raw)
		}
		if got := strings.Join(seqMsgs(d.Sequence), " "); got != c.msgs {
			t.Errorf("%s: messages %q, want %q", c.name, got, c.msgs)
		}
	}
}

func TestSequenceRead_Garbage(t *testing.T) {
	for _, src := range []string{"sequenceDiagram\n  A->>", "sequenceDiagram\n  participant", "sequenceDiagram\n  box\n", "sequenceDiagram\n  note over", "sequenceDiagram\n  @{", "sequenceDiagram", "sequenceDiagramX\n  A->>B: x", "sequenceDiagram\n  A@{->>B: x"} {
		mustParse(t, src)
	}
}

// --- writing ------------------------------------------------------------------------

func seqFind(d *diagram.Doc, text string) *diagram.SeqMessage {
	var out *diagram.SeqMessage
	d.Sequence.Walk(func(it diagram.SeqItem, _ int) {
		if m, ok := it.(*diagram.SeqMessage); ok && m.Text.Raw == text && out == nil {
			out = m
		}
	})
	if out == nil {
		panic("no message " + text)
	}
	return out
}

func seqFrag(d *diagram.Doc, label string) *diagram.SeqFragment {
	var out *diagram.SeqFragment
	d.Sequence.Walk(func(it diagram.SeqItem, _ int) {
		if f, ok := it.(*diagram.SeqFragment); ok && f.Label.Raw == label && out == nil {
			out = f
		}
	})
	if out == nil {
		panic("no fragment " + label)
	}
	return out
}

func seqPartOf(d *diagram.Doc, id string) *diagram.Participant {
	if p := d.Sequence.Participant(id); p != nil {
		return p
	}
	panic("no participant " + id)
}

func seqMsg(from, to, text string) *diagram.SeqMessage {
	return &diagram.SeqMessage{From: from, To: to, Text: diagram.Text{Raw: text}, Head: diagram.HeadArrow}
}

// seqRemove takes the first item for which pred holds out of whatever list holds it.
func seqRemove(items *[]diagram.SeqItem, pred func(diagram.SeqItem) bool) bool {
	for i, it := range *items {
		if pred(it) {
			*items = append((*items)[:i:i], (*items)[i+1:]...)
			return true
		}
		if f, ok := it.(*diagram.SeqFragment); ok {
			if seqRemove(&f.Items, pred) {
				return true
			}
			for _, b := range f.Branches {
				if seqRemove(&b.Items, pred) {
					return true
				}
			}
		}
	}
	return false
}

func seqRemoveMsg(d *diagram.Doc, text string) {
	if !seqRemove(&d.Sequence.Items, func(it diagram.SeqItem) bool {
		m, ok := it.(*diagram.SeqMessage)
		return ok && m.Text.Raw == text
	}) {
		panic("no message " + text)
	}
}

func seqInsert(items *[]diagram.SeqItem, at int, it diagram.SeqItem) {
	*items = append((*items)[:at:at], append([]diagram.SeqItem{it}, (*items)[at:]...)...)
}

// seqRename gives a participant a new id everywhere the model names it.
func seqRename(d *diagram.Doc, from, to string) {
	p := seqPartOf(d, from)
	p.ID = to
	if p.Label.Raw == from {
		// A participant with no alias is drawn as its id.
		p.Label.Raw = to
	}
	d.Sequence.Walk(func(it diagram.SeqItem, _ int) {
		sw := func(s *string) {
			if *s == from {
				*s = to
			}
		}
		switch v := it.(type) {
		case *diagram.SeqMessage:
			sw(&v.From)
			sw(&v.To)
		case *diagram.SeqNote:
			for i := range v.Participants {
				sw(&v.Participants[i])
			}
		case *diagram.SeqActivation:
			sw(&v.Participant)
		case *diagram.SeqCreate:
			sw(&v.Participant)
		case *diagram.SeqDestroy:
			sw(&v.Participant)
		}
	})
}

func seqNote(d *diagram.Doc, text string) *diagram.SeqNote {
	var out *diagram.SeqNote
	d.Sequence.Walk(func(it diagram.SeqItem, _ int) {
		if n, ok := it.(*diagram.SeqNote); ok && n.Text.Raw == text && out == nil {
			out = n
		}
	})
	if out == nil {
		panic("no note " + text)
	}
	return out
}

var seqEditCases = []editCase{
	{"msg-text", "basic", func(d *diagram.Doc) { seqFind(d, "Place order").Text.Raw = "Place the order" },
		[]string{"C->>S: Place order"}, []string{"C->>S: Place the order"}},
	{"msg-text-cleared", "basic", func(d *diagram.Doc) { seqFind(d, "Packed").Text.Raw = "" },
		[]string{"W-->>S: Packed"}, []string{"W-->>S:"}},
	{"msg-arrow", "basic", func(d *diagram.Doc) {
		m := seqFind(d, "Confirmation")
		m.Line, m.Head = diagram.LineSolid, diagram.HeadCross
	}, []string{"S-->>C: Confirmation"}, []string{"S-xC: Confirmation"}},
	{"msg-from", "basic", func(d *diagram.Doc) { seqFind(d, "Sorry").From = "W" },
		[]string{"S-->>C: Sorry"}, []string{"W-->>C: Sorry"}},
	{"msg-wrap", "basic", func(d *diagram.Doc) { seqFind(d, "Place order").Wrap = diagram.SeqWrapOn },
		[]string{"C->>S: Place order"}, []string{"C->>S: wrap: Place order"}},
	{"msg-added-end", "basic", func(d *diagram.Doc) { d.Sequence.Items = append(d.Sequence.Items, seqMsg("S", "C", "Receipt")) },
		nil, []string{"S->>C: Receipt"}},
	{"msg-added-after-first", "basic", func(d *diagram.Doc) { seqInsert(&d.Sequence.Items, 1, seqMsg("C", "S", "Pay")) },
		nil, []string{"C->>S: Pay"}},
	{"msg-added-first", "basic", func(d *diagram.Doc) { seqInsert(&d.Sequence.Items, 0, seqMsg("C", "S", "Hello")) },
		nil, []string{"C->>S: Hello"}},
	{"msg-added-in-fragment", "basic", func(d *diagram.Doc) {
		f := seqFrag(d, "in stock")
		f.Items = append(f.Items, seqMsg("S", "W", "Reserve"))
	}, nil, []string{"S->>W: Reserve"}},
	{"msg-added-first-in-fragment", "basic", func(d *diagram.Doc) {
		f := seqFrag(d, "in stock")
		seqInsert(&f.Items, 0, seqMsg("S", "W", "Check"))
	}, nil, []string{"S->>W: Check"}},
	{"msg-added-in-branch", "basic", func(d *diagram.Doc) {
		b := seqFrag(d, "in stock").Branches[0]
		b.Items = append(b.Items, seqMsg("S", "W", "Cancel"))
	}, nil, []string{"S->>W: Cancel"}},
	{"msg-added-in-nested", "fragments", func(d *diagram.Doc) {
		f := seqFrag(d, "reply wanted")
		f.Items = append(f.Items, seqMsg("A", "B", "nested"))
	}, nil, []string{"A->>B: nested"}},
	{"msg-added-between-branches", "fragments", func(d *diagram.Doc) {
		f := seqFrag(d, "first")
		f.Items = append(f.Items, seqMsg("A", "B", "extra"))
	}, nil, []string{"A->>B: extra"}},
	{"msg-removed", "basic", func(d *diagram.Doc) { seqRemoveMsg(d, "Packed") },
		[]string{"W-->>S: Packed"}, nil},
	{"fragment-removed", "basic", func(d *diagram.Doc) {
		seqRemove(&d.Sequence.Items, func(it diagram.SeqItem) bool {
			f, ok := it.(*diagram.SeqFragment)
			return ok && f.Kind == diagram.FragAlt
		})
	}, []string{"alt in stock", "S->>W: Pick items", "W-->>S: Packed", "else out of stock", "S-->>C: Sorry", "end"}, nil},
	{"part-label", "basic", func(d *diagram.Doc) { seqPartOf(d, "C").Label.Raw = "Client" },
		[]string{"participant C as Customer"}, []string{"participant C as Client"}},
	{"part-alias-removed", "basic", func(d *diagram.Doc) { seqPartOf(d, "W").Label.Raw = "W" },
		[]string{"actor W as Warehouse"}, []string{"actor W"}},
	{"part-alias-added", "fragments", func(d *diagram.Doc) { seqPartOf(d, "A").Label.Raw = "Alice" },
		[]string{"participant A"}, []string{"participant A as Alice"}},
	{"part-kind", "basic", func(d *diagram.Doc) { seqPartOf(d, "S").Kind = diagram.PartDatabase },
		[]string{"participant S as Shop"}, []string{`participant S@{ "type": "database" } as Shop`}},
	{"part-actor", "basic", func(d *diagram.Doc) { seqPartOf(d, "C").Kind = diagram.PartActor },
		[]string{"participant C as Customer"}, []string{"actor C as Customer"}},
	{"part-rename", "basic", func(d *diagram.Doc) { seqRename(d, "C", "K") },
		[]string{"participant C as Customer", "C->>S: Place order", "S-->>C: Confirmation", "S-->>C: Sorry", "Note over C,S: Thanks"},
		[]string{"participant K as Customer", "K->>S: Place order", "S-->>K: Confirmation", "S-->>K: Sorry", "Note over K,S: Thanks"}},
	{"part-added", "basic", func(d *diagram.Doc) {
		d.Sequence.Participants = append(d.Sequence.Participants, &diagram.Participant{ID: "D", Kind: diagram.PartParticipant, Label: diagram.Text{Raw: "Delivery"}})
		d.Sequence.Items = append(d.Sequence.Items, seqMsg("S", "D", "Ship"))
	}, nil, []string{"participant D as Delivery", "S->>D: Ship"}},
	{"part-added-bare", "basic", func(d *diagram.Doc) {
		d.Sequence.Participants = append(d.Sequence.Participants, &diagram.Participant{ID: "E", Kind: diagram.PartParticipant, Label: diagram.Text{Raw: "E"}})
	}, nil, []string{"participant E"}},
	{"part-removed", "basic", func(d *diagram.Doc) { seqRemovePart(d, "W") },
		[]string{"actor W as Warehouse", "S->>W: Pick items", "W-->>S: Packed"}, nil},
	{"note-text", "basic", func(d *diagram.Doc) { seqNote(d, "Thanks").Text.Raw = "Many thanks" },
		[]string{"Note over C,S: Thanks"}, []string{"Note over C,S: Many thanks"}},
	{"note-participants", "basic", func(d *diagram.Doc) { seqNote(d, "Thanks").Participants = []string{"S"} },
		[]string{"Note over C,S: Thanks"}, []string{"Note over S: Thanks"}},
	{"note-placement", "basic", func(d *diagram.Doc) {
		n := seqNote(d, "Thanks")
		n.Placement, n.Participants = diagram.NoteRightOf, []string{"S"}
	}, []string{"Note over C,S: Thanks"}, []string{"Note right of S: Thanks"}},
	{"fragment-label", "basic", func(d *diagram.Doc) { seqFrag(d, "in stock").Label.Raw = "available" },
		[]string{"alt in stock"}, []string{"alt available"}},
	{"fragment-label-empty", "fragments", func(d *diagram.Doc) { seqFrag(d, "reply wanted").Label.Raw = "" },
		[]string{"opt reply wanted"}, []string{"opt"}},
	{"fragment-label-added", "fragments", func(d *diagram.Doc) {
		seqFrag(d, "reply wanted").Label.Raw = ""
		seqFrag(d, "").Label.Raw = "again"
	}, []string{"opt reply wanted"}, []string{"opt again"}},
	{"branch-label", "basic", func(d *diagram.Doc) { seqFrag(d, "in stock").Branches[0].Label.Raw = "sold out" },
		[]string{"else out of stock"}, []string{"else sold out"}},
	{"branch-label-and", "fragments", func(d *diagram.Doc) { seqFrag(d, "first").Branches[0].Label.Raw = "other" },
		[]string{"and second"}, []string{"and other"}},
	{"rect-colour", "fragments", func(d *diagram.Doc) { seqFrag(d, "rgb(191, 223, 255)").Label.Raw = "rgb(255, 0, 0)" },
		[]string{"rect rgb(191, 223, 255)"}, []string{"rect rgb(255, 0, 0)"}},
	{"fragment-added", "basic", func(d *diagram.Doc) {
		d.Sequence.Items = append(d.Sequence.Items, &diagram.SeqFragment{Kind: diagram.FragLoop, Label: diagram.Text{Raw: "retry"}, Items: []diagram.SeqItem{seqMsg("S", "W", "again")}})
	}, nil, []string{"loop retry", "S->>W: again", "end"}},
	{"fragment-added-inside", "fragments", func(d *diagram.Doc) {
		f := seqFrag(d, "every minute")
		f.Items = append(f.Items, &diagram.SeqFragment{Kind: diagram.FragBreak, Label: diagram.Text{Raw: "stop"}, Items: []diagram.SeqItem{seqMsg("A", "B", "halt")}})
	}, nil, []string{"break stop", "A->>B: halt", "end"}},
	{"branch-added", "basic", func(d *diagram.Doc) {
		f := seqFrag(d, "in stock")
		f.Branches = append(f.Branches, &diagram.SeqBranch{Label: diagram.Text{Raw: "backorder"}, Items: []diagram.SeqItem{seqMsg("S", "C", "Later")}})
	}, nil, []string{"else backorder", "S->>C: Later"}},
	{"title", "basic", func(d *diagram.Doc) { d.Title = "Checkout" },
		[]string{"title Order flow"}, []string{"title Checkout"}},
	{"title-removed", "basic", func(d *diagram.Doc) { d.Title = "" },
		[]string{"title Order flow"}, nil},
	{"title-added", "fragments", func(d *diagram.Doc) { d.Title = "Pings" },
		nil, []string{"title Pings"}},
	{"acc-title-added", "basic", func(d *diagram.Doc) { d.AccTitle = "The order flow" },
		nil, []string{"accTitle: The order flow"}},
	{"activation-added", "fragments", func(d *diagram.Doc) {
		seqInsert(&d.Sequence.Items, 0, &diagram.SeqActivation{Participant: "A", On: true})
		d.Sequence.Items = append(d.Sequence.Items, &diagram.SeqActivation{Participant: "A"})
	}, nil, []string{"activate A", "deactivate A"}},
	{"activation-removed", "basic", func(d *diagram.Doc) {
		for range 2 {
			seqRemove(&d.Sequence.Items, func(it diagram.SeqItem) bool { _, ok := it.(*diagram.SeqActivation); return ok })
		}
	}, []string{"activate S", "deactivate S"}, nil},
	{"autonumber-added", "fragments", func(d *diagram.Doc) {
		seqInsert(&d.Sequence.Items, 0, &diagram.SeqAutonumber{HasStart: true, Start: 1, HasStep: true, Step: 1})
	}, nil, []string{"autonumber 1"}},
	{"autonumber-changed", "shorthand", func(d *diagram.Doc) { d.Sequence.Items[0].(*diagram.SeqAutonumber).Step = 2 },
		[]string{"autonumber 10 5"}, []string{"autonumber 10 2"}},
	{"links-added", "basic", func(d *diagram.Doc) {
		seqPartOf(d, "S").Links = []diagram.SeqLink{{Label: "Docs", URL: "https://example.org"}}
	}, nil, []string{`links S: {"Docs": "https://example.org"}`}},
	{"box-name", "boxes", func(d *diagram.Doc) { d.Sequence.Boxes[0].Name.Raw = "Clients" },
		[]string{"box Aqua Frontend"}, []string{"box Aqua Clients"}},
	{"box-colour", "boxes", func(d *diagram.Doc) { d.Sequence.Boxes[1].Color = "Red" },
		[]string{"box Backend"}, []string{"box Red Backend"}},
	{"box-participant-label", "boxes", func(d *diagram.Doc) { seqPartOf(d, "M").Label.Raw = "Phone" },
		[]string{"participant M as Mobile"}, []string{"participant M as Phone"}},
	{"shorthand-text-shared-line", "shorthand", func(d *diagram.Doc) { seqFind(d, "start").Text.Raw = "begin" },
		[]string{"A->>+B: start; B->>+C: more # why"}, []string{"A->>+B: begin; B->>+C: more # why"}},
	{"shorthand-text-before-comment", "shorthand", func(d *diagram.Doc) { seqFind(d, "more").Text.Raw = "much more" },
		[]string{"A->>+B: start; B->>+C: more # why"}, []string{"A->>+B: start; B->>+C: much more # why"}},
	{"shorthand-removed", "shorthand", func(d *diagram.Doc) { seqRemoveMsg(d, "lost") },
		[]string{"A-xB: lost"}, nil},
	{"central-changed", "shorthand", func(d *diagram.Doc) { seqFind(d, "central").Central = diagram.CentralBoth },
		[]string{"A->>()B: central"}, []string{"A()->>()B: central"}},
	{"created-label", "shorthand", func(d *diagram.Doc) { seqPartOf(d, "D").Label.Raw = "Dora" },
		[]string{"create participant D as Dee"}, []string{"create participant D as Dora"}},
}

// seqRemovePart takes a participant out of the diagram with every message and
// note that names it.
func seqRemovePart(d *diagram.Doc, id string) {
	s := d.Sequence
	for i, p := range s.Participants {
		if p.ID == id {
			s.Participants = append(s.Participants[:i:i], s.Participants[i+1:]...)
			break
		}
	}
	for seqRemove(&s.Items, func(it diagram.SeqItem) bool {
		switch v := it.(type) {
		case *diagram.SeqMessage:
			return v.From == id || v.To == id
		case *diagram.SeqNote:
			return len(v.Participants) == 1 && v.Participants[0] == id
		}
		return false
	}) {
	}
}

func TestEdit_Sequence(t *testing.T) {
	for _, c := range seqEditCases {
		t.Run(c.name, func(t *testing.T) {
			dir := filepath.Join("testdata", "edits", "sequence")
			src := readFile(t, filepath.Join(dir, c.input+".mmd"))
			d := mustParse(t, src)
			c.edit(d)
			out := writeAndCheck(t, d)
			golden := filepath.Join(dir, c.name+".edited.mmd")
			if *update {
				if err := os.WriteFile(golden, []byte(out), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			if want := readFile(t, golden); out != want {
				t.Errorf("output differs from %s:\n--- got\n%s\n--- want\n%s", golden, out, want)
			}
			removed, added := lineDiff(src, out)
			if !equalLines(removed, sorted(c.removed)) || !equalLines(added, sorted(c.added)) {
				t.Errorf("changed lines:\n removed %q\n   want %q\n  added %q\n   want %q", removed, sorted(c.removed), added, sorted(c.added))
			}
		})
	}
}

func TestEdit_SequenceStableAndCRLF(t *testing.T) {
	for _, c := range seqEditCases {
		dir := filepath.Join("testdata", "edits", "sequence")
		lf := readFile(t, filepath.Join(dir, c.input+".mmd"))
		d := Parse(lf)
		c.edit(d)
		out, _ := write(d)
		if again, _ := write(Parse(out)); again != out {
			t.Errorf("%s: writing the output again changes it:\n%s\n--- then\n%s", c.name, out, again)
		}
		crlf := Parse(strings.ReplaceAll(lf, "\n", "\r\n"))
		c.edit(crlf)
		got := writeAndCheck(t, crlf)
		if bare := strings.Count(got, "\n") - strings.Count(got, "\r\n"); bare != 0 {
			t.Errorf("%s: %d line breaks are not CRLF", c.name, bare)
		}
		if strings.ReplaceAll(got, "\r\n", "\n") != out {
			t.Errorf("%s: CRLF output differs from the LF one", c.name)
		}
	}
}

func TestEdit_SequenceNoFinalNewline(t *testing.T) {
	src := "sequenceDiagram\n    A->>B: one\n    alt x\n        B->>A: two\n    end"
	for name, edit := range map[string]func(d *diagram.Doc){
		"text of the last message": func(d *diagram.Doc) { seqFind(d, "two").Text.Raw = "2" },
		"new message":              func(d *diagram.Doc) { d.Sequence.Items = append(d.Sequence.Items, seqMsg("A", "B", "three")) },
		"new message in fragment": func(d *diagram.Doc) {
			f := seqFrag(d, "x")
			f.Items = append(f.Items, seqMsg("A", "B", "three"))
		},
		"new participant": func(d *diagram.Doc) {
			d.Sequence.Participants = append(d.Sequence.Participants, &diagram.Participant{ID: "C", Kind: diagram.PartParticipant, Label: diagram.Text{Raw: "C"}})
		},
	} {
		d := Parse(src)
		edit(d)
		out := writeAndCheck(t, d)
		if strings.HasSuffix(out, "\n") {
			t.Errorf("%s: output ends with a line break: %q", name, out)
		}
		if !strings.HasPrefix(out, "sequenceDiagram\n    A->>B: one\n") {
			t.Errorf("%s: the untouched lines moved: %q", name, out)
		}
	}
}

// A statement the reader could not read is never dropped: not by an edit that
// splices around it, and not by the canonical fall-back.
func TestEdit_SequenceRawKept(t *testing.T) {
	src := readFile(t, filepath.Join("testdata", "edits", "sequence", "raw.mmd"))
	raws := rawTexts(Parse(src))
	if len(raws) != 3 {
		t.Fatalf("raw statements %q", raws)
	}
	d := Parse(src)
	seqFind(d, "later").Text.Raw = "afterwards"
	out, fell := write(d)
	if fell {
		t.Errorf("an edit away from the raw statements fell back:\n%s", out)
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("raw statement %q is gone:\n%s", r, out)
		}
	}
	// Reordering items has no spelling in the text, so the document is written
	// from the model.
	d = Parse(src)
	d.Sequence.Items[0], d.Sequence.Items[1] = d.Sequence.Items[1], d.Sequence.Items[0]
	out, fell = write(d)
	if !fell {
		t.Errorf("reordering items did not fall back")
	}
	for _, r := range raws {
		if !strings.Contains(out, strings.TrimSpace(r)) {
			t.Errorf("fall-back lost raw statement %q:\n%s", r, out)
		}
	}
}

// A document written from code reads back as the same model.
func TestWrite_SequenceCanonicalFromCode(t *testing.T) {
	d := &diagram.Doc{Kind: diagram.KindSequence, Title: "Demo", AccTitle: "Acc", AccDescr: "Long\ndescription", Sequence: &diagram.Sequence{}}
	s := d.Sequence
	txt := func(x string) diagram.Text { return diagram.Text{Raw: x} }
	s.Boxes = []*diagram.SeqBox{{ID: "front", Name: txt("Front"), Color: "Aqua"}}
	s.Participants = []*diagram.Participant{
		{ID: "A", Kind: diagram.PartActor, Label: txt("Alice"), Box: "front"},
		{ID: "B", Kind: diagram.PartDatabase, Label: txt("B"), Links: []diagram.SeqLink{{Label: "Docs", URL: "https://example.org"}}, Properties: []diagram.SeqProperty{{Key: "n", Value: "3"}}},
		{ID: "C", Kind: diagram.PartParticipant, Label: txt("Cee"), Wrap: diagram.SeqWrapOn},
		{ID: "D", Kind: diagram.PartParticipant, Label: txt("D")},
	}
	s.Items = []diagram.SeqItem{
		&diagram.SeqAutonumber{HasStart: true, Start: 3, HasStep: true, Step: 2},
		&diagram.SeqMessage{From: "A", To: "B", Text: txt("call#59; with #35;1"), Head: diagram.HeadArrow, Activate: true},
		&diagram.SeqMessage{From: "B", To: "A", Text: txt("back"), Line: diagram.LineDotted, Head: diagram.HeadAsync, Deactivate: true},
		&diagram.SeqMessage{From: "A", To: "A", Text: txt("self"), Head: diagram.HeadSolidTop, Ends: diagram.EndsFrom, Line: diagram.LineDotted},
		&diagram.SeqNote{Placement: diagram.NoteOver, Participants: []string{"A", "B"}, Text: txt("both")},
		&diagram.SeqNote{Placement: diagram.NoteLeftOf, Participants: []string{"A"}, Text: txt("left"), Wrap: diagram.SeqWrapOff},
		&diagram.SeqFragment{Kind: diagram.FragAlt, Label: txt("ok"), Items: []diagram.SeqItem{
			seqMsg("A", "C", "inside"),
			&diagram.SeqFragment{Kind: diagram.FragLoop, Label: txt("again"), Items: []diagram.SeqItem{seqMsg("C", "A", "deep")}},
		}, Branches: []*diagram.SeqBranch{{Label: txt("not ok"), Items: []diagram.SeqItem{seqMsg("C", "A", "no")}}, {Label: txt("")}}},
		&diagram.SeqFragment{Kind: diagram.FragPar, Label: txt("p"), Items: []diagram.SeqItem{seqMsg("A", "B", "1")}, Branches: []*diagram.SeqBranch{{Label: txt("q"), Items: []diagram.SeqItem{seqMsg("B", "A", "2")}}}},
		&diagram.SeqFragment{Kind: diagram.FragRect, Label: txt("rgb(1,2,3)"), Items: []diagram.SeqItem{seqMsg("A", "B", "tint")}},
		&diagram.SeqCreate{Participant: "D"},
		&diagram.SeqMessage{From: "A", To: "D", Text: txt("make"), Head: diagram.HeadArrow, Central: diagram.CentralBoth},
		&diagram.SeqDestroy{Participant: "D"},
		seqMsg("D", "A", "bye"),
		&diagram.SeqActivation{Participant: "A", On: true},
		&diagram.SeqActivation{Participant: "A"},
	}
	out, fell := write(d)
	if fell {
		t.Fatal("canonical writing reports a fall-back")
	}
	re := Parse(out)
	if err := re.Validate(); err != nil {
		t.Fatalf("Validate: %v\n%s", err, out)
	}
	if len(re.Raw) != 0 {
		t.Errorf("canonical text has raw statements %q:\n%s", rawTexts(re), out)
	}
	if !sameModel(kindWriters[d.Kind], d, out) {
		t.Errorf("canonical text does not read back as the model:\n%s\n%v\n%v", out, kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(re))
	}
	if again, _ := write(re); again != out {
		t.Errorf("writing the reparsed text again changes it:\n%s\n--- then\n%s", out, again)
	}
}

// --- mutation -----------------------------------------------------------------------

var seqMutTexts = []string{"Plain", "Two  spaces", "café", "x", "1", "a-b", "with#59; semicolon", "hash #35; tag", "end", "loop", "<b>bold</b>", "a<br/>b", "100%"}

var seqMutKinds = []diagram.ParticipantKind{diagram.PartParticipant, diagram.PartActor, diagram.PartDatabase, diagram.PartQueue, diagram.PartControl}

// seqContainers lists every item list of the diagram, each with the fragment it
// belongs to (nil for the top).
func seqContainers(s *diagram.Sequence) []*[]diagram.SeqItem {
	out := []*[]diagram.SeqItem{&s.Items}
	var walk func(items []diagram.SeqItem)
	walk = func(items []diagram.SeqItem) {
		for _, it := range items {
			if f, ok := it.(*diagram.SeqFragment); ok {
				out = append(out, &f.Items)
				walk(f.Items)
				for _, b := range f.Branches {
					out = append(out, &b.Items)
					walk(b.Items)
				}
			}
		}
	}
	walk(s.Items)
	return out
}

// seqPlain reports whether an item can leave the diagram without upsetting what
// the database checks: a plain message or note that no create, destroy or
// activation depends on.
func seqPlain(items []diagram.SeqItem, i int) bool {
	switch v := items[i].(type) {
	case *diagram.SeqMessage:
		if v.Activate || v.Deactivate {
			return false
		}
	case *diagram.SeqNote:
	default:
		return false
	}
	if i > 0 {
		switch items[i-1].(type) {
		case *diagram.SeqCreate, *diagram.SeqDestroy:
			return false
		}
	}
	return true
}

// seqCanInsertAt reports whether an item may go at index at: not between a
// create or destroy and the message that has to follow it.
func seqCanInsertAt(items []diagram.SeqItem, at int) bool {
	if at == 0 {
		return true
	}
	switch items[at-1].(type) {
	case *diagram.SeqCreate, *diagram.SeqDestroy:
		return false
	}
	return true
}

func seqMutate(r *rand.Rand, d *diagram.Doc, next *int) string {
	s := d.Sequence
	var msgs []*diagram.SeqMessage
	var notes []*diagram.SeqNote
	var frags []*diagram.SeqFragment
	s.Walk(func(it diagram.SeqItem, _ int) {
		switch v := it.(type) {
		case *diagram.SeqMessage:
			msgs = append(msgs, v)
		case *diagram.SeqNote:
			notes = append(notes, v)
		case *diagram.SeqFragment:
			frags = append(frags, v)
		}
	})
	pickText := func() string { return seqMutTexts[r.Intn(len(seqMutTexts))] }
	ids := func() string { return s.Participants[r.Intn(len(s.Participants))].ID }
	switch k := r.Intn(14); k {
	case 0, 1:
		if len(msgs) > 0 {
			m := msgs[r.Intn(len(msgs))]
			m.Text.Raw = pickText()
			return "message text"
		}
	case 2:
		if len(msgs) > 0 && len(s.Participants) > 0 {
			m := msgs[r.Intn(len(msgs))]
			if m.Activate || m.Deactivate || m.Central != diagram.CentralNone {
				return "nothing"
			}
			m.Line = diagram.LineKind(r.Intn(2))
			m.Head = []diagram.SeqHead{diagram.HeadArrow, diagram.HeadNone, diagram.HeadCross, diagram.HeadAsync}[r.Intn(4)]
			m.Ends = diagram.EndsTo
			return "message arrow"
		}
	case 3, 4:
		if len(s.Participants) > 0 {
			cs := seqContainers(s)
			c := cs[r.Intn(len(cs))]
			*next++
			m := seqMsg(ids(), ids(), fmt.Sprintf("added %d %s", *next, pickText()))
			at := r.Intn(len(*c) + 1)
			if !seqCanInsertAt(*c, at) {
				return "nothing"
			}
			seqInsert(c, at, m)
			return "add message"
		}
	case 5:
		cs := seqContainers(s)
		c := cs[r.Intn(len(cs))]
		if len(*c) > 0 {
			i := r.Intn(len(*c))
			if seqPlain(*c, i) {
				*c = append((*c)[:i:i], (*c)[i+1:]...)
				return "remove item"
			}
		}
	case 6:
		if len(s.Participants) > 0 {
			p := s.Participants[r.Intn(len(s.Participants))]
			p.Label.Raw = pickText()
			if p.Label.Raw == "" {
				p.Label.Raw = p.ID
			}
			return "participant label"
		}
	case 7:
		if len(s.Participants) > 0 {
			s.Participants[r.Intn(len(s.Participants))].Kind = seqMutKinds[r.Intn(len(seqMutKinds))]
			return "participant kind"
		}
	case 8:
		if len(s.Participants) > 0 {
			*next++
			seqRename(d, s.Participants[r.Intn(len(s.Participants))].ID, fmt.Sprintf("Rn%d", *next))
			return "rename"
		}
	case 9:
		*next++
		id := fmt.Sprintf("Np%d", *next)
		s.Participants = append(s.Participants, &diagram.Participant{ID: id, Kind: seqMutKinds[r.Intn(len(seqMutKinds))], Label: diagram.Text{Raw: id}})
		if r.Intn(2) == 0 && len(s.Participants) > 1 {
			s.Items = append(s.Items, seqMsg(ids(), id, "to new"))
		}
		return "add participant"
	case 10:
		if len(notes) > 0 {
			notes[r.Intn(len(notes))].Text.Raw = pickText()
			return "note text"
		}
	case 11:
		if len(frags) > 0 {
			f := frags[r.Intn(len(frags))]
			if f.Kind != diagram.FragRect {
				f.Label.Raw = pickText()
				return "fragment label"
			}
		}
	case 12:
		if len(s.Participants) > 0 {
			*next++
			cs := seqContainers(s)
			c := cs[r.Intn(len(cs))]
			f := &diagram.SeqFragment{Kind: []diagram.FragmentKind{diagram.FragLoop, diagram.FragOpt, diagram.FragBreak}[r.Intn(3)], Label: diagram.Text{Raw: pickText()},
				Items: []diagram.SeqItem{seqMsg(ids(), ids(), fmt.Sprintf("in new %d", *next))}}
			at := r.Intn(len(*c) + 1)
			if !seqCanInsertAt(*c, at) {
				return "nothing"
			}
			seqInsert(c, at, f)
			return "add fragment"
		}
	case 13:
		d.Title = []string{"", "Mutated", "Two words"}[r.Intn(3)]
		return "title"
	}
	return "nothing"
}

// mutantOKSeq reports whether a document can be mutated: no statement of it is
// raw and none uses a construct whose removal the model cannot say.
func mutantOKSeq(d *diagram.Doc) bool { return len(d.Raw) == 0 }

// Random model edits to every sequence diagram of the corpus never leave a text
// whose source map has a gap, and the text always reads back as the edited model,
// either by splicing or, as a last resort, by writing the document canonically.
// The count of last resorts is held to a small share.
func TestMutation_SequenceNeverBreaksSource(t *testing.T) {
	seeds := 8
	if testing.Short() {
		seeds = 2
	}
	if v, err := strconv.Atoi(os.Getenv("MUT_SEEDS")); err == nil {
		seeds = v
	}
	var files, fell, total int
	for _, dir := range []string{"wiki", "mermaid-12.4.1/sequence"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			base := Parse(src)
			if base.Kind != diagram.KindSequence || !mutantOKSeq(base) {
				continue
			}
			files++
			for seed := 0; seed < seeds; seed++ {
				r := rand.New(rand.NewSource(int64(seed*7919 + files)))
				text := []string{src, strings.ReplaceAll(src, "\n", "\r\n"), strings.TrimRight(src, "\r\n")}[seed%3]
				d := Parse(text)
				next := 0
				var log []string
				for i := 1 + r.Intn(5); i > 0; i-- {
					log = append(log, seqMutate(r, d, &next))
				}
				if err := d.Validate(); err != nil {
					continue
				}
				out, fb := write(d)
				total++
				if fb {
					fell++
					if os.Getenv("MUT_DEBUG") != "" {
						w := &writer{d: d, orig: d.Source.Orig, src: d.Source, kw: kindWriters[d.Kind], nl: docNL(d.Source.Text)}
						spliced := w.splice()
						t.Logf("FALLBACK %s seed %d %v\n--- source\n%s\n--- spliced\n%s\n--- differences\n%s", f, seed, log, text, spliced,
							sigDiff(kindWriters[d.Kind].signature(d), kindWriters[d.Kind].signature(Parse(spliced))))
					}
				}
				re := Parse(out)
				if err := re.Source.Check(); err != nil {
					t.Fatalf("%s seed %d %v: source map: %v\n%s", f, seed, log, err, out)
				}
				if err := re.Validate(); err != nil {
					t.Fatalf("%s seed %d %v: Validate: %v\n%s", f, seed, log, err, out)
				}
				if !sameModel(kindWriters[d.Kind], d, out) && !fb {
					t.Errorf("%s seed %d %v: output does not read back as the edited model\n--- source\n%s\n--- output\n%s", f, seed, log, text, out)
				}
			}
		}
	}
	t.Logf("%d files, %d writes, %d fell back to canonical text", files, total, fell)
	if fell*20 > total {
		t.Errorf("%d of %d writes fell back to canonical text", fell, total)
	}
}

// FuzzSequence: whatever the text, Parse returns without panicking or hanging
// within a deadline bounded by the input, and an accepted document writes
// canonically.
func FuzzSequence(f *testing.F) {
	addFuzzCorpus(f, "wiki", "mermaid-12.4.1/sequence")
	f.Fuzz(func(t *testing.T, src string) {
		fuzzParseRoundTrip(t, diagram.KindSequence, src)
	})
}
