package view

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// gridMeasurer is a monospaced face: every rune 7 px, every line 16. Geometry
// tests that name numbers use it, so a change of font moves none of them.
type gridMeasurer struct{}

func (gridMeasurer) Label(t diagram.Text, wrapW int) render.Size {
	var sz render.Size
	line := func(n int) { sz.W, sz.H = max(sz.W, 7*n), sz.H+16 }
	for _, ln := range strings.Split(t.Plain(), "\n") {
		n := 0
		for _, word := range strings.Fields(ln) {
			k := len([]rune(word))
			switch {
			case n == 0:
				n = k
			case wrapW > 0 && 7*(n+1+k) > wrapW:
				line(n)
				n = k
			default:
				n += 1 + k
			}
		}
		line(n)
	}
	if sz.W == 0 {
		return render.Size{}
	}
	return sz
}

func (gridMeasurer) Small(s string) render.Size {
	return render.Size{W: 6 * len([]rune(s)), H: 13}
}

func seqGrid() seqOptions {
	return seqOptions{Space: newSeqSpace(theme.Active().Tokens), Measure: gridMeasurer{}}
}

// seqOf reads a diagram and lays it out on the grid face.
func seqOf(t *testing.T, src string) (*diagram.Sequence, *seqLayout) {
	t.Helper()
	d := mermaid.Parse("sequenceDiagram\n" + src)
	if d.Sequence == nil || len(d.Raw) > 0 {
		t.Fatalf("not read whole: %v", d.Raw)
	}
	l := layoutSequence(d.Sequence, seqGrid())
	checkSeqLayout(t, d.Sequence, l, seqGrid().Space)
	return d.Sequence, l
}

// seqCorpus is every sequence diagram of both corpora, by file name.
func seqCorpus(t testing.TB) (out map[string]*diagram.Sequence, stepped bool) {
	t.Helper()
	out = map[string]*diagram.Sequence{}
	for _, dir := range []string{"mermaid-12.4.1/sequence", "wiki"} {
		files, err := filepath.Glob(filepath.Join("..", "mermaid", "testdata", "corpus", filepath.FromSlash(dir), "*.mmd"))
		if err != nil {
			t.Fatal(err)
		}
		var dirStepped bool
		files, dirStepped = sweepCorpus(files)
		stepped = stepped || dirStepped
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			if d := mermaid.Parse(string(b)); d.Kind == diagram.KindSequence {
				out[filepath.Base(f)] = d.Sequence
			}
		}
	}
	if len(out) < corpusLeastOf(180, stepped) {
		t.Fatalf("only %d sequence diagrams in the corpus", len(out))
	}
	return out, stepped
}

// seqBoxed is a rectangle that nothing else may overlap.
type seqBoxed struct {
	name string
	r    render.Rect
	// bare marks text with nothing painted behind it, which no lifeline may
	// run through.
	bare bool
}

func (b seqBoxed) String() string { return fmt.Sprintf("%s %v", b.name, b.r) }

func seqOverlap(a, b render.Rect) bool {
	return a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H
}

// seqInside is whether a lies in b with at least gap to every side.
func seqInside(a, b render.Rect, gap int) bool {
	return a.X >= b.X+gap && a.Y >= b.Y+gap && a.X+a.W <= b.X+b.W-gap && a.Y+a.H <= b.Y+b.H-gap
}

// seqLines is a message's line as rectangles one pixel thick.
func seqLines(m seqArrow) []render.Rect {
	h := func(a, b, y int) render.Rect { return render.Rect{X: min(a, b), Y: y, W: abs(b - a), H: 1} }
	if !m.Self {
		return []render.Rect{h(m.From.X, m.To.X, m.From.Y)}
	}
	return []render.Rect{
		h(m.From.X, m.LoopX, m.From.Y),
		{X: m.LoopX, Y: m.From.Y, W: 1, H: m.To.Y - m.From.Y},
		h(m.To.X, m.LoopX, m.To.Y),
	}
}

func seqHeadBoxes(c seqColumn) []seqBoxed {
	var out []seqBoxed
	add := func(name string, h seqHead) {
		if labelInside(c.Participant.Kind) {
			out = append(out, seqBoxed{name: name + " " + c.Participant.ID, r: h.Box})
			return
		}
		out = append(out, seqBoxed{name: name + " symbol " + c.Participant.ID, r: h.Symbol})
		if h.Label.Rect.W > 0 {
			out = append(out, seqBoxed{name: name + " label " + c.Participant.ID, r: h.Label.Rect})
		}
	}
	add("header", c.Header)
	if c.HasFooter {
		add("footer", c.Footer)
	}
	if c.Cross.W > 0 {
		out = append(out, seqBoxed{name: "cross " + c.Participant.ID, r: c.Cross})
	}
	return out
}

// seqSolids is everything with text in it, and the heads.
func seqSolids(l *seqLayout) []seqBoxed {
	var out []seqBoxed
	add := func(name string, r render.Rect, bare bool) {
		if r.W > 0 {
			out = append(out, seqBoxed{name, r, bare})
		}
	}
	for _, c := range l.Participants {
		out = append(out, seqHeadBoxes(c)...)
	}
	for _, b := range l.Boxes {
		add("box title", b.Title.Rect, false)
	}
	for i, f := range l.Fragments {
		add(fmt.Sprintf("tab %d", i), f.Tab.Rect, false)
		add(fmt.Sprintf("label %d", i), f.Label.Rect, true)
		for _, d := range f.Dividers {
			add(fmt.Sprintf("branch of %d", i), d.Label.Rect, true)
		}
	}
	for i, m := range l.Messages {
		add(fmt.Sprintf("message %d", i), m.Text.Rect, true)
		add(fmt.Sprintf("badge %d", i), m.Badge.Rect, false)
	}
	for i, n := range l.Notes {
		add(fmt.Sprintf("note %d", i), n.Rect, false)
	}
	return out
}

// checkSeqLayout holds l to every invariant of seqLayout.
func checkSeqLayout(t testing.TB, s *diagram.Sequence, l *seqLayout, sp seqSpace) {
	t.Helper()
	checkSeqLayoutFooters(t, s, l, sp, true)
}

// checkSeqLayoutFooters is checkSeqLayout for a layout that has footers or, with
// footers false, none: then only a destroyed participant ends in a cross.
func checkSeqLayoutFooters(t testing.TB, s *diagram.Sequence, l *seqLayout, sp seqSpace, footers bool) {
	t.Helper()
	cols := map[string]*seqColumn{}
	for i := range l.Participants {
		c := &l.Participants[i]
		cols[c.Participant.ID] = c
		if i > 0 && c.X <= l.Participants[i-1].X {
			t.Errorf("column %d at %d is not right of %d", i, c.X, l.Participants[i-1].X)
		}
		if c.Bottom <= c.Top {
			t.Errorf("lifeline %s runs from %d to %d", c.Participant.ID, c.Top, c.Bottom)
		}
		if footers && (c.HasFooter != (c.DestroyedBy == nil) || c.HasFooter == (c.Cross.W > 0)) ||
			!footers && (c.HasFooter || (c.Cross.W > 0) != (c.DestroyedBy != nil)) {
			t.Errorf("%s: footer %v, cross %v", c.Participant.ID, c.HasFooter, c.Cross)
		}
		if c.Header.Box.Y+c.Header.Box.H != c.Top {
			t.Errorf("%s: header ends at %d, lifeline starts at %d", c.Participant.ID, c.Header.Box.Y+c.Header.Box.H, c.Top)
		}
		at := c.Top
		for _, seg := range c.Segments {
			if seg.Top < at || seg.Bottom <= seg.Top || seg.Bottom > c.Bottom {
				t.Errorf("%s: segment %v after %d of %d..%d", c.Participant.ID, seg, at, c.Top, c.Bottom)
			}
			at = seg.Bottom
		}
	}

	// Rows: strictly down the page, and in the order the model reads.
	for i, r := range l.Rows {
		if r.Bottom < r.Top || i > 0 && r.Top <= l.Rows[i-1].Bottom {
			t.Errorf("row %d %d..%d after %d..%d", i, r.Top, r.Bottom, l.Rows[max(0, i-1)].Top, l.Rows[max(0, i-1)].Bottom)
		}
	}
	want := seqReading(s, cols)
	if len(want) != len(l.Rows) {
		t.Errorf("%d rows for %d drawn items", len(l.Rows), len(want))
	} else {
		for i, w := range want {
			if w.Item != l.Rows[i].Item || w.Branch != l.Rows[i].Branch || w.Kind != l.Rows[i].Kind {
				t.Errorf("row %d is out of reading order", i)
			}
		}
	}

	// Nothing on anything.
	solids := seqSolids(l)
	for i, a := range solids {
		for _, b := range solids[:i] {
			if seqOverlap(a.r, b.r) {
				t.Errorf("%v overlaps %v", a, b)
			}
		}
		for j, m := range l.Messages {
			for _, ln := range seqLines(m) {
				if seqOverlap(a.r, ln) {
					t.Errorf("%v lies on the line %v of message %d", a, ln, j)
				}
			}
		}
		if !a.bare {
			continue
		}
		for _, c := range l.Participants {
			for _, seg := range c.Segments {
				if seqOverlap(a.r, render.Rect{X: c.X, Y: seg.Top, W: 1, H: seg.Bottom - seg.Top}) {
					t.Errorf("%v has the lifeline %s through it", a, c.Participant.ID)
				}
			}
		}
	}

	// Texts are inside what holds them.
	tag := func(name string, g seqTag) {
		if g.Text != "" && (g.TextRect.X <= g.Rect.X || g.TextRect.X+g.TextRect.W >= g.Rect.X+g.Rect.W || !seqInside(g.TextRect, g.Rect, 0)) {
			t.Errorf("%s: word %v out of %v", name, g.TextRect, g.Rect)
		}
	}
	for _, f := range l.Fragments {
		tag("tab", f.Tab)
	}
	for _, m := range l.Messages {
		tag("badge", m.Badge)
	}
	for i, n := range l.Notes {
		if n.Text.Rect.W > 0 && !seqInside(n.Text.Rect, n.Rect, 1) {
			t.Errorf("note %d: text %v out of %v", i, n.Text.Rect, n.Rect)
		}
	}
	for _, b := range l.Boxes {
		if b.Title.Rect.W > 0 && !seqInside(b.Title.Rect, b.Rect, 1) {
			t.Errorf("box title %v out of %v", b.Title.Rect, b.Rect)
		}
		for i := range l.Participants {
			c := &l.Participants[i]
			in := c.X > b.Rect.X && c.X < b.Rect.X+b.Rect.W
			if in && c.Participant.Box != b.Box.ID {
				t.Errorf("box %s holds %s", b.Box.ID, c.Participant.ID)
			}
			for _, h := range seqHeadBoxes(*c) {
				if in && !seqInside(h.r, b.Rect, 1) {
					t.Errorf("%v out of its box %v", h, b.Rect)
				}
			}
		}
	}
	for i, a := range l.Boxes {
		for _, b := range l.Boxes[:i] {
			if seqOverlap(a.Rect, b.Rect) {
				t.Errorf("boxes %v and %v overlap", a.Rect, b.Rect)
			}
		}
	}

	checkSeqBars(t, l, cols, sp)
	checkSeqEnds(t, l, cols)
	checkSeqFrames(t, l, cols)

	// The size holds it all, with the margin, and no more than it.
	var all []seqBoxed
	all = append(all, solids...)
	for _, c := range l.Participants {
		all = append(all, seqBoxed{name: "lifeline", r: render.Rect{X: c.X, Y: c.Top, W: 1, H: c.Bottom - c.Top}})
	}
	for _, b := range l.Boxes {
		all = append(all, seqBoxed{name: "box", r: b.Rect})
	}
	for _, b := range l.Bars {
		all = append(all, seqBoxed{name: "bar", r: b.Rect})
	}
	for _, f := range l.Fragments {
		all = append(all, seqBoxed{name: "frame", r: f.Rect})
	}
	for _, m := range l.Messages {
		for _, ln := range seqLines(m) {
			all = append(all, seqBoxed{name: "line", r: ln})
		}
		for _, e := range []seqEnd{m.From, m.To} {
			if e.Circle.W > 0 {
				all = append(all, seqBoxed{name: "circle", r: e.Circle})
			}
		}
	}
	if len(all) == 0 {
		if l.Size != (render.Size{}) {
			t.Errorf("an empty layout is %v", l.Size)
		}
		return
	}
	const huge = 1 << 40
	if l.Size.W <= 0 || l.Size.H <= 0 || l.Size.W > huge || l.Size.H > huge {
		t.Errorf("size %v", l.Size)
	}
	page := render.Rect{W: l.Size.W, H: l.Size.H}
	for _, b := range all {
		if !seqInside(b.r, page, sp.margin-1) {
			t.Errorf("%v is out of the page %v", b, page)
		}
	}
}

// seqReading is the rows the model asks for, in reading order, leaving out what
// names no participant of the diagram.
func seqReading(s *diagram.Sequence, cols map[string]*seqColumn) []seqRow {
	var out []seqRow
	var walk func(items []diagram.SeqItem)
	walk = func(items []diagram.SeqItem) {
		for _, it := range items {
			switch v := it.(type) {
			case *diagram.SeqMessage:
				if v != nil && cols[v.From] != nil && cols[v.To] != nil {
					out = append(out, seqRow{Kind: seqRowMessage, Item: v})
				}
			case *diagram.SeqNote:
				if v == nil {
					continue
				}
				for i, id := range v.Participants {
					if cols[id] != nil && (i == 0 || v.Placement == diagram.NoteOver) {
						out = append(out, seqRow{Kind: seqRowNote, Item: v})
						break
					}
				}
			case *diagram.SeqFragment:
				if v == nil {
					continue
				}
				out = append(out, seqRow{Kind: seqRowFragment, Item: v})
				walk(v.Items)
				for _, b := range v.Branches {
					if b != nil {
						out = append(out, seqRow{Kind: seqRowBranch, Item: v, Branch: b})
						walk(b.Items)
					}
				}
			}
		}
	}
	if s != nil {
		walk(s.Items)
	}
	return out
}

// checkSeqBars: each bar on its lifeline and in its span, high enough to see,
// and apart from the other bars of its level.
func checkSeqBars(t testing.TB, l *seqLayout, cols map[string]*seqColumn, sp seqSpace) {
	t.Helper()
	type level struct {
		p *diagram.Participant
		n int
	}
	last := map[level]render.Rect{}
	for i, b := range l.Bars {
		c := cols[b.Participant.ID]
		if b.Rect.X != c.X+(b.Level-1)*sp.barHalf || b.Rect.W != 2*sp.barHalf {
			t.Errorf("bar %d %v is off the lifeline at %d", i, b.Rect, c.X)
		}
		if b.Rect.Y < c.Top || b.Rect.Y+b.Rect.H > c.Bottom || b.Rect.H < sp.barMin {
			t.Errorf("bar %d %v is not in the lifeline %d..%d", i, b.Rect, c.Top, c.Bottom)
		}
		if b.Closed == nil && b.Rect.Y+b.Rect.H != c.Bottom {
			t.Errorf("open bar %d ends at %d, not %d", i, b.Rect.Y+b.Rect.H, c.Bottom)
		}
		if prev, ok := last[level{b.Participant, b.Level}]; ok && b.Rect.Y <= prev.Y+prev.H {
			t.Errorf("bar %d %v meets %v", i, b.Rect, prev)
		}
		last[level{b.Participant, b.Level}] = b.Rect
		if b.Level > 0 {
			under, ok := last[level{b.Participant, b.Level - 1}]
			if !ok || b.Rect.Y < under.Y || b.Rect.Y+b.Rect.H > under.Y+under.H {
				t.Errorf("bar %d %v is not on the bar under it %v", i, b.Rect, under)
			}
		}
	}
}

// checkSeqEnds: each line from edge to edge.
func checkSeqEnds(t testing.TB, l *seqLayout, cols map[string]*seqColumn) {
	t.Helper()
	for i, m := range l.Messages {
		from, to := cols[m.Message.From], cols[m.Message.To]
		check := func(name string, e seqEnd, c *seqColumn, out int) {
			if e.Edge != c.X {
				ok := false
				for _, b := range l.Bars {
					side := b.Rect.X
					if out > 0 {
						side += b.Rect.W
					}
					ok = ok || b.Participant == c.Participant && side == e.Edge && b.Rect.Y <= e.Y && e.Y <= b.Rect.Y+b.Rect.H
				}
				if c.CreatedBy == m.Message {
					sym := c.Header.Symbol
					ok = ok || (e.Edge == sym.X || e.Edge == max(sym.X+sym.W, c.Header.Back.X+c.Header.Back.W)) && e.Y > sym.Y && e.Y < sym.Y+sym.H
				}
				if !ok {
					t.Errorf("message %d %s: edge %d is neither the lifeline %d nor a bar", i, name, e.Edge, c.X)
				}
			} else {
				for _, b := range l.Bars {
					if b.Participant == c.Participant && b.Rect.Y < e.Y && e.Y < b.Rect.Y+b.Rect.H {
						t.Errorf("message %d %s: ends on the lifeline, inside the bar %v", i, name, b.Rect)
					}
				}
			}
			off := 0
			if m.Badge.Text != "" && m.Badge.Rect.X+m.Badge.Rect.W/2 == e.Edge && (name == "from") == (m.Message.Ends != diagram.EndsFrom) {
				off = m.Badge.Rect.W / 2
			}
			if r := e.Circle; r.W > 0 {
				off = out*(r.X+r.W/2-e.Edge) + r.W/2
			}
			if e.X != e.Edge+out*off {
				t.Errorf("message %d %s: starts at %d from the edge %d", i, name, e.X, e.Edge)
			}
			if e.Circle.W > 0 && m.Badge.Text != "" && seqOverlap(e.Circle, m.Badge.Rect) {
				t.Errorf("message %d: circle %v on the badge %v", i, e.Circle, m.Badge.Rect)
			}
		}
		out := 1
		if m.Self {
			check("from", m.From, from, 1)
			check("to", m.To, to, 1)
			if m.To.Y <= m.From.Y || m.LoopX <= max(m.From.X, m.To.X) {
				t.Errorf("message %d: loop %v %v to %d", i, m.From, m.To, m.LoopX)
			}
			continue
		}
		if from.X > to.X {
			out = -1
		}
		check("from", m.From, from, out)
		check("to", m.To, to, -out)
		if m.From.Y != m.To.Y || out*(m.To.X-m.From.X) <= 0 {
			t.Errorf("message %d runs from %v to %v", i, m.From, m.To)
		}
	}
}

// checkSeqFrames: a frame holds everything its items draw, strictly.
func checkSeqFrames(t testing.TB, l *seqLayout, cols map[string]*seqColumn) {
	t.Helper()
	frames := map[*diagram.SeqFragment]*seqFrame{}
	for i := range l.Fragments {
		frames[l.Fragments[i].Fragment] = &l.Fragments[i]
	}
	drawn := map[diagram.SeqItem][]seqBoxed{}
	for i, m := range l.Messages {
		var bs []seqBoxed
		for _, ln := range seqLines(m) {
			bs = append(bs, seqBoxed{name: fmt.Sprintf("line %d", i), r: ln})
		}
		for _, r := range []render.Rect{m.Text.Rect, m.Badge.Rect, m.From.Circle, m.To.Circle} {
			if r.W > 0 {
				bs = append(bs, seqBoxed{name: fmt.Sprintf("part of message %d", i), r: r})
			}
		}
		for _, id := range []string{m.Message.From, m.Message.To} {
			c := cols[id]
			bs = append(bs, seqBoxed{name: "lifeline " + id, r: render.Rect{X: c.X, Y: m.From.Y, W: 1, H: 1}})
			if c.CreatedBy == m.Message {
				bs = append(bs, seqBoxed{name: "head " + id, r: c.Header.Box})
			}
			if c.DestroyedBy == m.Message {
				bs = append(bs, seqBoxed{name: "cross " + id, r: c.Cross})
			}
		}
		drawn[m.Message] = bs
	}
	for i, n := range l.Notes {
		drawn[n.Note] = []seqBoxed{{name: fmt.Sprintf("note %d", i), r: n.Rect}}
	}
	for i := range l.Fragments {
		f := &l.Fragments[i]
		if f.Label.Rect.W > 0 && !seqInside(f.Label.Rect, f.Rect, 1) {
			t.Errorf("frame %d: label %v out of %v", i, f.Label.Rect, f.Rect)
		}
		y := f.Rect.Y
		for _, d := range f.Dividers {
			if d.Y <= y || d.Y >= f.Rect.Y+f.Rect.H {
				t.Errorf("frame %d: divider at %d after %d in %v", i, d.Y, y, f.Rect)
			}
			if y = d.Y; d.Label.Rect.W > 0 && !seqInside(d.Label.Rect, f.Rect, 1) {
				t.Errorf("frame %d: branch label %v out of %v", i, d.Label.Rect, f.Rect)
			}
		}
		items := f.Fragment.Items
		for _, b := range f.Fragment.Branches {
			if b != nil {
				items = append(items[:len(items):len(items)], b.Items...)
			}
		}
		for _, it := range items {
			for _, b := range drawn[it] {
				if !seqInside(b.r, f.Rect, 1) {
					t.Errorf("frame %d %v does not hold %v", i, f.Rect, b)
				}
			}
			if v, ok := it.(*diagram.SeqFragment); ok && v != nil {
				if in := frames[v]; in.Depth != f.Depth+1 || !seqInside(in.Rect, f.Rect, 1) {
					t.Errorf("frame %v is not strictly inside %v", in.Rect, f.Rect)
				}
			}
		}
	}
}

// TestSeqLayout_Corpus: every sequence diagram of both corpora holds the
// invariants, measured with the labels the view draws and on the grid face,
// with texts unwrapped and wrapped, on three grids; twice gives the same, and
// the model is left alone.
func TestSeqLayout_Corpus(t *testing.T) {
	t.Parallel()
	seqs, _ := seqCorpus(t)
	for name, s := range seqs {
		t.Run(name, func(t *testing.T) {
			before := (&diagram.Doc{Sequence: s}).Clone().Sequence
			for _, m := range []seqMeasurer{seqLabelMeasurer{}, gridMeasurer{}} {
				for _, wrap := range []bool{false, true} {
					for _, base := range []int{0, 1, 4, 7} {
						o := seqOptions{Space: newSeqSpace(theme.Tokens{SpacingBase: base}), Measure: m, Wrap: wrap}
						l := layoutSequence(s, o)
						checkSeqLayout(t, s, l, o.Space)
						if !reflect.DeepEqual(l, layoutSequence(s, o)) {
							t.Error("two layouts of one diagram differ")
						}
						if t.Failed() {
							t.Fatalf("%T, wrap %v, base %d", m, wrap, base)
						}
					}
				}
			}
			// The diagram's settings keep every invariant too.
			for _, set := range []struct {
				name string
				set  func(*seqOptions)
			}{
				{"no footer", func(o *seqOptions) { o.NoFooter = true }},
				{"number all", func(o *seqOptions) { o.NumberAll = true }},
				{"hide unused", func(o *seqOptions) { o.HideUnused = true }},
				{"all three", func(o *seqOptions) { o.NoFooter, o.NumberAll, o.HideUnused = true, true, true }},
			} {
				o := seqOptions{Space: newSeqSpace(theme.Tokens{SpacingBase: 4}), Measure: seqLabelMeasurer{}}
				set.set(&o)
				l := layoutSequence(s, o)
				used := map[string]bool{}
				if o.HideUnused {
					used = seqMessageEnds(s)
				}
				checkSeqLayoutFooters(t, s, l, o.Space, !o.NoFooter)
				if t.Failed() {
					t.Fatalf("setting %s", set.name)
				}
				for _, c := range l.Participants {
					if o.NoFooter && c.HasFooter {
						t.Errorf("%s: %s has a footer", set.name, c.Participant.ID)
					}
					if o.HideUnused && !used[c.Participant.ID] {
						t.Errorf("%s: unused %s is drawn", set.name, c.Participant.ID)
					}
				}
				if o.NumberAll {
					for _, m := range l.Messages {
						if m.Badge.Text == "" {
							t.Errorf("%s: a message has no number", set.name)
						}
					}
				}
			}
			if !reflect.DeepEqual(before, s) {
				t.Error("the layout changed the model")
			}
		})
	}
}

// seqRandom writes a random diagram, one the reader could not always have
// made: empty fragments, participants nothing declares, creates and destroys
// with no message, boxes split by others.
func seqRandom(r *rand.Rand, parts, items, depth int) *diagram.Sequence {
	words := []string{"", "ok", "a few words here", "two<br/>lines", "Donaudampfschifffahrtsgesellschaft",
		"a much longer text that says what the message is for, and then says it once more to be sure",
		"<b>bold</b> and x<sup>2</sup>", " "}
	kinds := []diagram.ParticipantKind{"", diagram.PartParticipant, diagram.PartActor, diagram.PartBoundary, diagram.PartControl,
		diagram.PartEntity, diagram.PartDatabase, diagram.PartCollections, diagram.PartQueue, "other"}
	text := func() diagram.Text { return diagram.Text{Raw: words[r.Intn(len(words))]} }
	mark := func() diagram.SeqWrap { return diagram.SeqWrap(r.Intn(3)) }
	s := &diagram.Sequence{}
	for i := 0; i < 1+parts/4; i++ {
		s.Boxes = append(s.Boxes, &diagram.SeqBox{ID: fmt.Sprint("b", i), Name: text(), Wrap: mark()})
	}
	for i := 0; i < parts; i++ {
		p := &diagram.Participant{ID: fmt.Sprint("P", i), Kind: kinds[r.Intn(len(kinds))], Label: text(), Wrap: mark()}
		if r.Intn(2) == 0 {
			p.Box = fmt.Sprint("b", r.Intn(len(s.Boxes)))
		}
		s.Participants = append(s.Participants, p)
	}
	id := func() string { return fmt.Sprint("P", r.Intn(parts+1-r.Intn(2))) }
	var body func(n, depth int) []diagram.SeqItem
	body = func(n, depth int) []diagram.SeqItem {
		var out []diagram.SeqItem
		for i := 0; i < n; i++ {
			switch k := r.Intn(20); {
			case k < 9:
				m := &diagram.SeqMessage{From: id(), To: id(), Text: text(), Wrap: mark(), Head: diagram.SeqHead(r.Intn(8)),
					Ends: diagram.SeqEnds(r.Intn(3)), Central: diagram.SeqCentral(r.Intn(4)), Activate: r.Intn(4) == 0, Deactivate: r.Intn(4) == 0}
				out = append(out, m)
			case k < 12:
				n := &diagram.SeqNote{Placement: diagram.SeqPlacement(r.Intn(3)), Participants: []string{id()}, Text: text(), Wrap: mark()}
				if n.Placement == diagram.NoteOver && r.Intn(2) == 0 {
					n.Participants = append(n.Participants, id())
				}
				out = append(out, n)
			case k < 15:
				out = append(out, &diagram.SeqActivation{Participant: id(), On: r.Intn(2) == 0})
			case k < 16:
				out = append(out, &diagram.SeqAutonumber{Off: r.Intn(4) == 0, HasStart: r.Intn(2) == 0, Start: 100 * r.Float64(), HasStep: r.Intn(2) == 0, Step: 10 * r.Float64()})
			case k < 17:
				p := id()
				out = append(out, &diagram.SeqCreate{Participant: p}, &diagram.SeqMessage{From: id(), To: p, Text: text(), Activate: r.Intn(2) == 0})
			case k < 18:
				p := id()
				out = append(out, &diagram.SeqDestroy{Participant: p}, &diagram.SeqMessage{From: p, To: id(), Text: text(), Activate: r.Intn(2) == 0})
			default:
				if depth == 0 {
					continue
				}
				f := &diagram.SeqFragment{Kind: diagram.FragmentKind(r.Intn(8)), Label: text(), Wrap: mark(), Items: body(r.Intn(4), depth-1)}
				for b := r.Intn(3); b > 0; b-- {
					f.Branches = append(f.Branches, &diagram.SeqBranch{Label: text(), Wrap: mark(), Items: body(r.Intn(4), depth-1)})
				}
				out = append(out, f)
			}
		}
		return out
	}
	s.Items = body(items, depth)
	return s
}

// TestSeqLayout_Random holds generated diagrams to the same invariants.
func TestSeqLayout_Random(t *testing.T) {
	t.Parallel()
	for _, seed := range sweepSeeds(0, 1500) {
		r := rand.New(rand.NewSource(seed))
		s := seqRandom(r, 1+r.Intn(8), r.Intn(30), 6)
		o := seqGrid()
		o.Wrap = r.Intn(2) == 0
		checkSeqLayout(t, s, layoutSequence(s, o), o.Space)
		if t.Failed() {
			t.Fatalf("seed %d", seed)
		}
	}
	for _, seed := range sweepSeeds(0, 20) {
		r := rand.New(rand.NewSource(seed))
		s := seqRandom(r, 60, 120, 4)
		checkSeqLayout(t, s, layoutSequence(s, seqGrid()), seqGrid().Space)
		if t.Failed() {
			t.Fatalf("60 participants, seed %d", seed)
		}
	}
}
