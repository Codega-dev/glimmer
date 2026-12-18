package view

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
)

func seqCol(t *testing.T, l *seqLayout, id string) seqColumn {
	t.Helper()
	for _, c := range l.Participants {
		if c.Participant.ID == id {
			return c
		}
	}
	t.Fatalf("no participant %s", id)
	return seqColumn{}
}

// TestSeqLayout_Empty: a diagram with nothing in it has no size, and one with
// only fragments still draws them.
func TestSeqLayout_Empty(t *testing.T) {
	for _, s := range []*diagram.Sequence{nil, {}, {Boxes: []*diagram.SeqBox{{ID: "b"}}}} {
		if l := layoutSequence(s, seqGrid()); l.Size != (render.Size{}) || len(l.Rows) != 0 {
			t.Errorf("%+v: %+v", s, l)
		}
	}
	s := &diagram.Sequence{Items: []diagram.SeqItem{&diagram.SeqFragment{Items: []diagram.SeqItem{&diagram.SeqFragment{}}}}}
	l := layoutSequence(s, seqGrid())
	checkSeqLayout(t, s, l, seqGrid().Space)
	if len(l.Fragments) != 2 || l.Size.W == 0 {
		t.Errorf("%+v", l)
	}
}

// TestSeqLayout_BrokenModel: a model no reader makes lays out what it can.
func TestSeqLayout_BrokenModel(t *testing.T) {
	a := &diagram.Participant{ID: "A", Box: "gone"}
	s := &diagram.Sequence{
		Participants: []*diagram.Participant{nil, a, {ID: "A"}, {ID: ""}},
		Boxes:        []*diagram.SeqBox{nil, {ID: "x"}, {ID: "x"}},
		Items: []diagram.SeqItem{
			nil, (*diagram.SeqMessage)(nil), (*diagram.SeqNote)(nil), (*diagram.SeqFragment)(nil), (*diagram.SeqActivation)(nil),
			(*diagram.SeqAutonumber)(nil), (*diagram.SeqCreate)(nil), (*diagram.SeqDestroy)(nil),
			&diagram.SeqMessage{From: "A", To: "nobody"},
			&diagram.SeqNote{}, &diagram.SeqNote{Participants: []string{"nobody", "A"}},
			&diagram.SeqNote{Placement: diagram.NoteOver, Participants: []string{"nobody", "A", "A"}},
			&diagram.SeqActivation{Participant: "nobody", On: true}, &diagram.SeqActivation{Participant: "A"},
			&diagram.SeqFragment{Kind: 99, Branches: []*diagram.SeqBranch{nil, {}}},
			&diagram.SeqMessage{From: "", To: "A", Head: 99, Ends: 99, Central: 99},
		},
	}
	l := layoutSequence(s, seqGrid())
	checkSeqLayout(t, s, l, seqGrid().Space)
	if len(l.Participants) != 2 || len(l.Messages) != 1 || len(l.Notes) != 1 || len(l.Bars) != 0 {
		t.Errorf("%d participants, %d messages, %d notes, %d bars", len(l.Participants), len(l.Messages), len(l.Notes), len(l.Bars))
	}
}

// TestSeqLayout_Columns: columns stand at the least distance of their heads, a
// wide message moves only the gap it crosses, and one over several columns
// shares what it lacks among the gaps it spans.
func TestSeqLayout_Columns(t *testing.T) {
	gaps := func(src string) []int {
		_, l := seqOf(t, src)
		var out []int
		for i := 1; i < len(l.Participants); i++ {
			out = append(out, l.Participants[i].X-l.Participants[i-1].X)
		}
		return out
	}
	decl := "participant A\nparticipant B\nparticipant C\nparticipant D\n"
	sp := seqGrid().Space
	least := sp.headMinW + sp.headGap
	if got := gaps(decl); fmt.Sprint(got) != fmt.Sprint([]int{least, least, least}) {
		t.Errorf("plain: %v, want %d each", got, least)
	}
	wide := strings.Repeat("x", 40)
	if got, want := gaps(decl+"B->>C: "+wide), 40*7+2*sp.textPadX; fmt.Sprint(got) != fmt.Sprint([]int{least, want, least}) {
		t.Errorf("wide neighbours: %v, want %d between", got, want)
	}
	got := gaps(decl + "A->>D: " + strings.Repeat("x", 90))
	if sum := got[0] + got[1] + got[2]; sum != 90*7+2*sp.textPadX || got[0] != got[2] || got[0]-got[1] > 1 {
		t.Errorf("over three gaps: %v", got)
	}
	if got := gaps(decl + "A->>D: " + strings.Repeat("x", 30)); fmt.Sprint(got) != fmt.Sprint([]int{least, least, least}) {
		t.Errorf("a text that fits widened a gap: %v", got)
	}
	// A note beside a lifeline, and a message to self, fit before the next one.
	for _, src := range []string{"Note right of B: ", "Note left of C: ", "B->>B: "} {
		if got := gaps(decl + src + wide); got[0] != least || got[1] <= 40*7 || got[2] != least {
			t.Errorf("%s: %v", src, got)
		}
	}
}

// TestSeqLayout_Neighbours: what an item draws beside its participants, and the
// frames around it, stay off the lifelines and bars of those next to them.
func TestSeqLayout_Neighbours(t *testing.T) {
	wide := strings.Repeat("x", 40)
	open := strings.Repeat("opt\n", 12)
	shut := strings.Repeat("end\n", 12)
	decl := "participant A\nparticipant B\nparticipant C\nactivate A\nactivate A\nactivate C\n"
	for _, item := range []string{"Note over B: " + wide, "Note left of B: " + wide, "Note right of B: " + wide, "B->>B: " + wide, "Note over B: x"} {
		_, l := seqOf(t, decl+open+item+"\n"+shut)
		a, c := l.Bars[1].Rect, l.Bars[2].Rect
		if f := l.Fragments[0].Rect; f.X <= a.X+a.W || f.X+f.W >= c.X {
			t.Errorf("%s: the outer frame %v meets the bars %v and %v", item, f, a, c)
		}
	}
}

// TestSeqLayout_Sizes: one participant, sixty, and a very long text.
func TestSeqLayout_Sizes(t *testing.T) {
	if _, l := seqOf(t, "participant A"); len(l.Participants) != 1 || l.Size.W != seqGrid().Space.headMinW+2*seqGrid().Space.margin {
		t.Errorf("one participant: %v", l.Size)
	}
	var b strings.Builder
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "P%d->>P%d: step %d\n", i, (i+1)%60, i)
	}
	if _, l := seqOf(t, b.String()); len(l.Participants) != 60 || len(l.Rows) != 60 {
		t.Errorf("%d participants, %d rows", len(l.Participants), len(l.Rows))
	}
	long := strings.Repeat("word ", 20000)
	if _, l := seqOf(t, "A->>B: "+long); l.Size.W < 5*7*20000-7 {
		t.Errorf("an unwrapped text is cut to %v", l.Size)
	}
	if _, l := seqOf(t, "A->>B:wrap: "+long); l.Size.W > 600 {
		t.Errorf("a wrapped text is %v", l.Size)
	}
}

// TestSeqLayout_SelfMessage: the loop leaves the lifeline to the right and
// comes back lower, its text beside the lifeline and over the loop.
func TestSeqLayout_SelfMessage(t *testing.T) {
	sp := seqGrid().Space
	_, l := seqOf(t, "A->>B: one\nA->>A: think\nA->>B: two")
	x, m := seqCol(t, l, "A").X, l.Messages[1]
	if !m.Self || m.From.X != x || m.To.X != x || m.LoopX != x+sp.loopW || m.To.Y-m.From.Y < sp.loopH {
		t.Errorf("%+v", m)
	}
	if m.Text.Rect.X <= x || m.Text.Rect.Y+m.Text.Rect.H > m.From.Y {
		t.Errorf("text %v of the loop at %d,%d", m.Text.Rect, x, m.From.Y)
	}
	self, plain := l.Rows[1].Bottom-l.Rows[1].Top, l.Rows[0].Bottom-l.Rows[0].Top
	if self != plain+m.To.Y-m.From.Y {
		t.Errorf("row of %d beside %d", self, plain)
	}
	// A bar it opens starts where it comes back, and the return meets its side.
	_, l = seqOf(t, "A->>+A: in\nA-->>-A: out")
	if b := l.Bars[0].Rect; l.Messages[0].From.X != seqCol(t, l, "A").X || l.Messages[0].To.X != b.X+b.W || l.Messages[1].From.X != b.X+b.W {
		t.Errorf("bar %v, messages %+v", b, l.Messages)
	}
}

// TestSeqLayout_Notes: left of, right of, over one and over two.
func TestSeqLayout_Notes(t *testing.T) {
	sp := seqGrid().Space
	_, l := seqOf(t, "participant A\nparticipant B\nNote left of A: l\nNote right of B: r\nNote over A: o\nNote over B,A: a pair")
	a, b := seqCol(t, l, "A").X, seqCol(t, l, "B").X
	n := l.Notes
	if got := n[0].Rect; got.X+got.W != a-sp.noteGap {
		t.Errorf("left of %d: %v", a, got)
	}
	if got := n[1].Rect; got.X != b+sp.noteGap {
		t.Errorf("right of %d: %v", b, got)
	}
	if got := n[2].Rect; got.X+got.W/2 != a {
		t.Errorf("over %d: %v", a, got)
	}
	if got := n[3].Rect; got.X != a-sp.noteOver || got.X+got.W != b+sp.noteOver {
		t.Errorf("over %d to %d: %v", a, b, got)
	}
	if n[3].Note.Participants[0] != "B" {
		t.Error("a note does not name its item")
	}
}

// TestSeqLayout_Activations: nested bars step half a bar to the right, the
// statements and the shorthands give one drawing, a bar nothing closes runs to
// the end, and one with nothing in it can be seen.
func TestSeqLayout_Activations(t *testing.T) {
	sp := seqGrid().Space
	_, short := seqOf(t, "A->>+B: 1\nA->>+B: 2\nB-->>-A: 3\nB-->>-A: 4")
	x := seqCol(t, short, "B").X
	for i, b := range short.Bars {
		if b.Level != i || b.Rect.X != x-sp.barHalf+i*sp.barHalf {
			t.Errorf("bar %d: %+v on %d", i, b, x)
		}
	}
	if m := short.Messages; m[1].To.Edge != x-sp.barHalf || m[2].From.Edge != x-sp.barHalf {
		t.Errorf("lines from the left end at %d and %d", m[1].To.Edge, m[2].From.Edge)
	}
	_, long := seqOf(t, "A->>B: 1\nactivate B\nA->>B: 2\nactivate B\nB-->>A: 3\ndeactivate B\nB-->>A: 4\ndeactivate B")
	for i := range short.Bars {
		if short.Bars[i].Rect != long.Bars[i].Rect {
			t.Errorf("bar %d: %v by shorthand, %v by statement", i, short.Bars[i].Rect, long.Bars[i].Rect)
		}
	}
	if _, ok := long.Bars[0].Opened.(*diagram.SeqActivation); !ok || long.Bars[0].Closed == nil {
		t.Errorf("bar names %T and %T", long.Bars[0].Opened, long.Bars[0].Closed)
	}
	for i := range short.Messages {
		if short.Messages[i].From != long.Messages[i].From || short.Messages[i].To != long.Messages[i].To {
			t.Errorf("message %d: %+v and %+v", i, short.Messages[i], long.Messages[i])
		}
	}

	_, l := seqOf(t, "A->>+B: 1\nB->>A: 2")
	if c, b := seqCol(t, l, "B"), l.Bars[0]; b.Closed != nil || b.Rect.Y+b.Rect.H != c.Bottom || c.Bottom != c.Footer.Box.Y {
		t.Errorf("open bar %+v on %+v", b, c)
	}
	// A line from the right meets the outermost bar's right side.
	_, l = seqOf(t, "participant B\nparticipant C\nactivate B\nactivate B\nC->>B: x")
	if got, want := l.Messages[0].To.Edge, seqCol(t, l, "B").X+2*sp.barHalf; got != want {
		t.Errorf("ends at %d, want %d", got, want)
	}
	_, l = seqOf(t, "participant B\nactivate B\ndeactivate B\nactivate B\ndeactivate B")
	if len(l.Bars) != 2 || l.Bars[0].Rect.H < sp.barMin {
		t.Errorf("%+v", l.Bars)
	}
}

// TestSeqLayout_CreateDestroy: a participant appears on the line that creates
// it, which ends at its box, and ends under the line that destroys it, with no
// footer.
func TestSeqLayout_CreateDestroy(t *testing.T) {
	for _, kind := range []string{"participant", "actor"} {
		_, l := seqOf(t, "A->>B: 1\ncreate "+kind+" X\nB->>X: make\nX->>B: 2\ndestroy X\nB-xX: stop\nA->>B: 3")
		x, m := seqCol(t, l, "X"), l.Messages
		if x.CreatedBy != m[1].Message || x.DestroyedBy != m[3].Message || x.HasFooter {
			t.Fatalf("%s: %+v", kind, x)
		}
		if sym := x.Header.Symbol; m[1].To.X != sym.X || m[1].To.Y != sym.Y+sym.H/2 {
			t.Errorf("%s: the line ends at %+v, the symbol is %v", kind, m[1].To, sym)
		}
		if row := l.Rows[3]; x.Bottom <= m[3].To.Y || x.Bottom > row.Bottom || x.Cross.Y+x.Cross.H/2 != x.Bottom {
			t.Errorf("%s: ends at %d with the cross %v in the row %+v", kind, x.Bottom, x.Cross, row)
		}
		if a := seqCol(t, l, "A"); a.Top != seqCol(t, l, "B").Top || !a.HasFooter {
			t.Errorf("%s: %+v", kind, a)
		}
	}
	// The one that sends the message can be the one that ends, and its open
	// bar ends with it.
	_, l := seqOf(t, "A->>+B: 1\ndestroy B\nB-->>A: bye\nA->>A: 2")
	b, bar := seqCol(t, l, "B"), l.Bars[0]
	if bar.Closed != diagram.SeqItem(l.Messages[1].Message) || bar.Rect.Y+bar.Rect.H > b.Cross.Y {
		t.Errorf("bar %+v, cross %v", bar, b.Cross)
	}
	// A message cannot open a bar on the participant it ends.
	for _, src := range []string{"A->>+B: bye", "A->>B: bye\nactivate B"} {
		if _, l = seqOf(t, "A->>B: 1\ndestroy B\n"+src); len(l.Bars) != 0 {
			t.Errorf("%s: bars %+v on a participant that has ended", src, l.Bars)
		}
	}
}

// TestSeqLayout_Fragments: a frame spans the participants and rows it covers
// with a margin, a rect has no tab, sections have dividers, and an empty
// fragment takes the width of what is around it.
func TestSeqLayout_Fragments(t *testing.T) {
	sp := seqGrid().Space
	_, l := seqOf(t, `participant A
participant B
participant C
participant D
alt yes
  B->>C: 1
  rect rgb(1, 2, 3)
    C->>B: 2
  end
  opt
  end
else no
  B->>C: 3
else
  B->>C: 4
end`)
	b, c := seqCol(t, l, "B").X, seqCol(t, l, "C").X
	alt, rect, opt := l.Fragments[0], l.Fragments[1], l.Fragments[2]
	if rect.Rect.X != b-sp.frameX || rect.Rect.X+rect.Rect.W != c+sp.frameX || rect.Tab.Text != "" || rect.Label.Rect.W != 0 {
		t.Errorf("rect %+v over %d to %d", rect, b, c)
	}
	// The empty opt is a margin wider than the rect, and the alt than the opt.
	for _, f := range [][2]render.Rect{{opt.Rect, rect.Rect}, {alt.Rect, opt.Rect}} {
		if f[0].X != f[1].X-sp.frameX || f[0].X+f[0].W != f[1].X+f[1].W+sp.frameX {
			t.Errorf("%v around %v", f[0], f[1])
		}
	}
	if alt.Tab.Text != "alt" || alt.Label.Text.Raw != "[yes]" || alt.Tab.Rect.X != alt.Rect.X || alt.Tab.Rect.Y != alt.Rect.Y {
		t.Errorf("alt %+v", alt)
	}
	if len(alt.Dividers) != 2 || alt.Dividers[0].Label.Text.Raw != "[no]" || alt.Dividers[1].Label.Rect.W != 0 {
		t.Errorf("dividers %+v", alt.Dividers)
	}
	if opt.Depth != 1 {
		t.Errorf("empty opt %+v in %v", opt, alt.Rect)
	}
	if d := seqCol(t, l, "D").X; alt.Rect.X+alt.Rect.W >= d {
		t.Errorf("alt %v reaches D at %d", alt.Rect, d)
	}
	_, l = seqOf(t, "participant A\nparticipant B\nloop\nend")
	if f := l.Fragments[0].Rect; f.X >= seqCol(t, l, "A").X || f.X+f.W <= seqCol(t, l, "B").X {
		t.Errorf("an empty loop at the top is %v", f)
	}
	// A long label wraps in its frame, and one marked not to widens it.
	long := strings.Repeat("condition ", 12)
	_, l = seqOf(t, "loop "+long+"\nA->>B: x\nend")
	_, flat := seqOf(t, "loop nowrap:"+long+"\nA->>B: x\nend")
	if w, f := l.Fragments[0], flat.Fragments[0]; w.Label.Rect.H <= 16 || f.Label.Rect.H != 16 || w.Rect.W >= f.Rect.W {
		t.Errorf("wrapped %+v, flat %+v", w, f)
	}
}

// TestSeqLayout_Autonumber: the numbers Mermaid gives, the ones it counts
// without showing included, and the badge where the arrow starts.
func TestSeqLayout_Autonumber(t *testing.T) {
	_, l := seqOf(t, `A->>B: x
autonumber
A->>B: x
autonumber 10 5
A->>B: x
B->>A: x
autonumber off
A->>B: x
autonumber
A->>B: x
autonumber 1.01 .01
A->>B: x
A->>B: x
A/|-B: x`)
	var got []string
	for _, m := range l.Messages {
		got = append(got, m.Badge.Text)
	}
	if want := " 2 10 15  25 1.01 1.02 1.03"; strings.Join(got, " ") != want {
		t.Errorf("numbers %q, want %q", strings.Join(got, " "), want)
	}
	a, b := seqCol(t, l, "A").X, seqCol(t, l, "B").X
	mid := func(m seqArrow) int { return m.Badge.Rect.X + m.Badge.Rect.W/2 }
	if m := l.Messages; mid(m[2]) != a || mid(m[3]) != b || mid(m[8]) != b {
		t.Errorf("badges at %d, %d and %d, lifelines at %d and %d", mid(m[2]), mid(m[3]), mid(m[8]), a, b)
	}
	if m := l.Messages[2]; m.From.X != m.Badge.Rect.X+m.Badge.Rect.W || m.From.Edge != a {
		t.Errorf("the line starts at %+v under the badge %v", m.From, m.Badge.Rect)
	}
}

// TestSeqLayout_Ends: which end carries the head, and the circle of a central
// connection on its lifeline, past the badge when there is one.
func TestSeqLayout_Ends(t *testing.T) {
	_, l := seqOf(t, "A->>B: x\nA/|-B: x\nA<<->>B: x\nA->B: x\nA()->>()B: x\nautonumber\nA()->>B: x")
	a, b := seqCol(t, l, "A").X, seqCol(t, l, "B").X
	heads := [][2]diagram.SeqHead{
		{diagram.HeadNone, diagram.HeadArrow}, {l.Messages[1].Message.Head, diagram.HeadNone},
		{diagram.HeadArrow, diagram.HeadArrow}, {diagram.HeadNone, diagram.HeadNone},
	}
	for i, w := range heads {
		if m := l.Messages[i]; m.From.Head != w[0] || m.To.Head != w[1] {
			t.Errorf("message %d: heads %v and %v, want %v", i, m.From.Head, m.To.Head, w)
		}
	}
	r := seqGrid().Space.circleR
	if m := l.Messages[4]; m.From.Circle.X+r != a || m.To.Circle.X+r != b || m.From.X != a+r || m.To.X != b-r {
		t.Errorf("central %+v on %d and %d", m, a, b)
	}
	if m := l.Messages[5]; m.From.Circle.X != m.Badge.Rect.X+m.Badge.Rect.W || m.From.X != m.From.Circle.X+2*r {
		t.Errorf("central after the badge %+v", m)
	}
}

// TestSeqLayout_Wrap: the marks, the diagram's default, and a break.
func TestSeqLayout_Wrap(t *testing.T) {
	long := strings.TrimSpace(strings.Repeat("word ", 30))
	d := &diagram.Sequence{Participants: []*diagram.Participant{{ID: "A"}, {ID: "B"}}}
	for _, w := range []diagram.SeqWrap{diagram.SeqWrapDefault, diagram.SeqWrapOn, diagram.SeqWrapOff} {
		d.Items = append(d.Items, &diagram.SeqMessage{From: "A", To: "B", Text: diagram.Text{Raw: long}, Wrap: w},
			&diagram.SeqNote{Placement: diagram.NoteLeftOf, Participants: []string{"A"}, Text: diagram.Text{Raw: long}, Wrap: w})
	}
	for _, def := range []bool{false, true} {
		o := seqGrid()
		o.Wrap = def
		l := layoutSequence(d, o)
		checkSeqLayout(t, d, l, o.Space)
		// The unwrapped message makes the column wide, so the wrapped ones
		// spread into it; the notes beside it keep the wrap width.
		for i, wraps := range []bool{def, true, false} {
			if got := l.Notes[i].Text.Rect.H > 16; got != wraps {
				t.Errorf("default %v, mark %d: note text %v", def, i, l.Notes[i].Text.Rect)
			}
			if l.Messages[i].Text.Rect.H != 16 {
				t.Errorf("default %v, mark %d: message text %v", def, i, l.Messages[i].Text.Rect)
			}
		}
	}
	_, l := seqOf(t, "participant A as one<br/>two\nparticipant B\nA->>B: a<br/>b<br/>c")
	if l.Messages[0].Text.Rect.H != 48 || l.Participants[0].Header.Box.H != l.Participants[1].Header.Box.H {
		t.Errorf("breaks: %+v", l)
	}
}

// TestSeqLayout_TextClear: a text over a lifeline breaks it, and one that would
// lie on an open bar moves to the nearest stretch that is clear.
func TestSeqLayout_TextClear(t *testing.T) {
	_, l := seqOf(t, "participant A\nparticipant B\nparticipant C\nA->>C: middle")
	b, txt := seqCol(t, l, "B"), l.Messages[0].Text.Rect
	if txt.X+txt.W/2 != b.X || len(b.Segments) != 2 || b.Segments[0].Bottom != txt.Y || b.Segments[1].Top != l.Messages[0].From.Y {
		t.Errorf("text %v over %+v", txt, b)
	}
	_, l = seqOf(t, "participant A\nparticipant B\nparticipant C\nactivate B\nA->>C: middle")
	if txt := l.Messages[0].Text.Rect; seqOverlap(txt, l.Bars[0].Rect) {
		t.Errorf("text %v on the bar %v", txt, l.Bars[0].Rect)
	}
	_, l = seqOf(t, "participant A\nparticipant B\nparticipant C\nactivate B\nloop "+strings.Repeat("until ", 9)+"\nA->>C: x\nend")
	if txt := l.Fragments[0].Label.Rect; txt.H <= 16 || seqOverlap(txt, l.Bars[0].Rect) {
		t.Errorf("label %v on the bar %v", txt, l.Bars[0].Rect)
	}
}

// TestSeqLayout_Boxes: a box stands around its participants from top to bottom
// with its title over the heads, and is wide enough for the title.
func TestSeqLayout_Boxes(t *testing.T) {
	_, l := seqOf(t, "box Aqua "+strings.Repeat("a long title ", 5)+"\nparticipant A\nend\nbox\nparticipant B\nparticipant C\nend\nparticipant D\nA->>D: x")
	if len(l.Boxes) != 2 || l.Boxes[0].Title.Rect.W == 0 || l.Boxes[1].Title.Rect.W != 0 {
		t.Fatalf("%+v", l.Boxes)
	}
	for _, g := range l.Boxes {
		if g.Rect.Y != l.Boxes[0].Rect.Y || g.Rect.H != l.Boxes[0].Rect.H {
			t.Errorf("boxes of two heights: %+v", l.Boxes)
		}
	}
	// A participant between two of a box splits it.
	s := &diagram.Sequence{Boxes: []*diagram.SeqBox{{ID: "b", Name: diagram.Text{Raw: "Box"}}},
		Participants: []*diagram.Participant{{ID: "A", Box: "b"}, {ID: "B"}, {ID: "C", Box: "b"}}}
	l = layoutSequence(s, seqGrid())
	checkSeqLayout(t, s, l, seqGrid().Space)
	if len(l.Boxes) != 2 || l.Boxes[0].Title.Rect.W == 0 || l.Boxes[1].Title.Rect.W != 0 {
		t.Errorf("split box: %+v", l.Boxes)
	}
}

// TestSeqLayout_LabelFitsItsBox: a label built from a seqText and laid out in
// its Rect is arranged as it was measured, wrapped or not.
func TestSeqLayout_LabelFitsItsBox(t *testing.T) {
	for _, raw := range []string{"plain", "a text of several words that has to wrap somewhere", "x<sup>2</sup><br/>y"} {
		for _, wrapW := range []int{0, 60, 200} {
			txt := diagram.Text{Raw: raw}
			sz := seqLabelMeasurer{}.Label(txt, wrapW)
			l := newRichLabel("l", txt, false, false)
			l.wrapW = wrapW
			l.Layout(render.Rect{X: 5, Y: 7, W: sz.W, H: sz.H})
			if l.size != sz {
				t.Errorf("%q at %d: measured %v, drawn %v", raw, wrapW, sz, l.size)
			}
			for _, p := range l.all {
				if p.label == nil {
					continue
				}
				if b := p.label.Bounds(); b.X < 5 || b.X+b.W > 5+sz.W || b.Y+b.H > 7+sz.H {
					t.Errorf("%q at %d: word %v out of %v", raw, wrapW, b, sz)
				}
			}
		}
	}
}

// countingMeasurer counts the texts it is asked to measure.
type countingMeasurer struct {
	gridMeasurer
	n *int
}

func (m countingMeasurer) Label(t diagram.Text, w int) render.Size {
	*m.n++
	return m.gridMeasurer.Label(t, w)
}

// TestSeqLayout_MeasuresOnce: measuring is most of the cost of a layout, so
// twice the diagram is twice the texts measured and no more.
func TestSeqLayout_MeasuresOnce(t *testing.T) {
	count := func(messages int) int {
		s := &diagram.Sequence{Participants: []*diagram.Participant{{ID: "A"}, {ID: "B"}, {ID: "C"}}}
		for i := 0; i < messages; i++ {
			s.Items = append(s.Items, &diagram.SeqFragment{Label: diagram.Text{Raw: "l"},
				Items: []diagram.SeqItem{&diagram.SeqMessage{From: "A", To: "C", Text: diagram.Text{Raw: "some text"}, Wrap: diagram.SeqWrapOn}}})
		}
		n := 0
		o := seqGrid()
		o.Measure = countingMeasurer{n: &n}
		layoutSequence(s, o)
		return n
	}
	if a, b := count(100), count(200); b > 2*a || a > 3+3*100 {
		t.Errorf("%d texts measured for 100 messages, %d for 200", a, b)
	}
}

// seqSettingsLayout lays out src (a diagram body) with o's settings on the grid
// face.
func seqSettingsLayout(t *testing.T, src string, set func(*seqOptions)) (*diagram.Sequence, *seqLayout) {
	t.Helper()
	d := mermaid.Parse("sequenceDiagram\n" + src)
	if d.Sequence == nil || len(d.Raw) > 0 {
		t.Fatalf("not read whole: %v", d.Raw)
	}
	o := seqGrid()
	set(&o)
	return d.Sequence, layoutSequence(d.Sequence, o)
}

// TestSeqLayout_Settings: the three settings the document's config may make, as
// Mermaid has them. No mirror leaves the footers out and the lifelines where
// they were; numbering every message starts at 1, survives `autonumber off` and
// continues from a restart; an unused participant is left out with what names
// it, and one a message ends at stays.
func TestSeqLayout_Settings(t *testing.T) {
	_, base := seqSettingsLayout(t, "A->>B: x\n", func(*seqOptions) {})
	_, bare := seqSettingsLayout(t, "A->>B: x\n", func(o *seqOptions) { o.NoFooter = true })
	for i, c := range bare.Participants {
		if c.HasFooter || c.Footer.Box.W != 0 {
			t.Errorf("%s has a footer", c.Participant.ID)
		}
		if c.Bottom != base.Participants[i].Bottom || c.Top != base.Participants[i].Top {
			t.Errorf("the lifeline moved: %d-%d against %d-%d", c.Top, c.Bottom, base.Participants[i].Top, base.Participants[i].Bottom)
		}
	}
	if bare.Size.H >= base.Size.H || bare.Size.H < bare.Participants[0].Bottom {
		t.Errorf("height %d with no footer, %d with, lifelines end at %d", bare.Size.H, base.Size.H, bare.Participants[0].Bottom)
	}

	_, num := seqSettingsLayout(t, "A->>B: x\nautonumber off\nA->>B: x\nautonumber 10\nA->>B: x\n", func(o *seqOptions) { o.NumberAll = true })
	var got []string
	for _, m := range num.Messages {
		got = append(got, m.Badge.Text)
	}
	if want := "1 2 10"; strings.Join(got, " ") != want {
		t.Errorf("numbers %q, want %q", strings.Join(got, " "), want)
	}

	s, hid := seqSettingsLayout(t, "participant A\nparticipant U\nparticipant B\nparticipant V\nA->>B: x\nNote over U: gone\nactivate V\nB->>B: y\n", func(o *seqOptions) { o.HideUnused = true })
	if len(hid.Participants) != 2 || hid.Participants[0].Participant.ID != "A" || hid.Participants[1].Participant.ID != "B" {
		t.Fatalf("participants %v", hid.Participants)
	}
	if len(hid.Notes) != 0 || len(hid.Bars) != 0 || len(hid.Messages) != 2 {
		t.Errorf("a note, a bar and %d messages", len(hid.Messages))
	}
	if len(s.Participants) != 4 {
		t.Errorf("the model lost participants: %d", len(s.Participants))
	}
}
