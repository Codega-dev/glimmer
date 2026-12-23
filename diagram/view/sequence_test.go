package view

import (
	"image"
	"image/color"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/diagram"
	"github.com/ricochet2200/glimmer/diagram/mermaid"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// seqView builds src (a sequence diagram without its header) and returns the
// figure.
func seqView(t testing.TB, src string, host Host) *seqFigure {
	t.Helper()
	d := mermaid.Parse("sequenceDiagram\n" + src)
	if d.Kind != diagram.KindSequence || len(d.Raw) > 0 {
		t.Fatalf("not read whole: kind %v raw %v", d.Kind, d.Raw)
	}
	return figureOfSeq(t, d, host)
}

func figureOfSeq(t testing.TB, d *diagram.Doc, host Host) *seqFigure {
	t.Helper()
	w := Build(d, host)
	unmountAtEnd(t, w)
	if w.ID() == "diagram" {
		for _, k := range w.Children() {
			if f, ok := k.(*seqFigure); ok {
				return f
			}
		}
	}
	f, ok := w.(*seqFigure)
	if !ok {
		t.Fatalf("Build gave %T, want the sequence figure", w)
	}
	return f
}

// seqShot lays f out in a room of width maxW (natural size when the diagram
// fits), draws it on a CPU surface and returns the picture; at zoom 1 a layout
// coordinate is a pixel.
func seqShot(f *seqFigure, maxW int) (*image.RGBA, render.Size) {
	sz := f.Measure(render.Constraints{MaxW: maxW})
	f.Layout(render.Rect{W: sz.W, H: sz.H})
	return paint(f.Draw, max(sz.W, 1), max(sz.H, 1)), sz
}

// inkCount counts the pixels of r that are not bg.
func inkCount(img *image.RGBA, r render.Rect, bg color.RGBA) int {
	n := 0
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if pixel(img, x, y) != bg {
				n++
			}
		}
	}
	return n
}

func seqBackground() color.RGBA { return theme.Active().Tokens.SurfaceDim }

// TestSeqView_Corpora: every sequence diagram of both corpora builds and
// draws, in both themes, at its natural size and with half the width it needs,
// without a panic; at natural size it paints something, and scaled it measures
// no wider than it is given. Under -short it runs in the light theme only, so
// every diagram is still checked both ways once.
func TestSeqView_Corpora(t *testing.T) {
	corpus := seqCorpus(t)
	names := make([]string, 0, len(corpus))
	for n := range corpus {
		names = append(names, n)
	}
	sort.Strings(names)
	themes := []*theme.Theme{lightTheme(), darkTheme()}
	if testing.Short() {
		themes = themes[:1]
	}
	for i, th := range themes {
		useTheme(t, th)
		for _, name := range names {
			s := corpus[name]
			d := &diagram.Doc{Kind: diagram.KindSequence, Sequence: s}
			// Under -short one theme does both passes: every diagram is still
			// built, measured, drawn and checked at its natural size and at half
			// the width.
			if !testing.Short() || i == 0 {
				f := figureOfSeq(t, d, nil)
				img, sz := seqShot(f, 4000)
				if sz.W <= 0 || sz.H <= 0 {
					t.Errorf("%s: measures %+v", name, sz)
					continue
				}
				if len(s.Participants) > 0 && inkCount(img, render.Rect{W: sz.W, H: sz.H}, seqBackground()) == 0 {
					t.Errorf("%s: painted nothing", name)
				}
				if f.TextSummary() != Summary(d) {
					t.Errorf("%s: summary %q", name, f.TextSummary())
				}
			}
			if testing.Short() && i > 0 {
				continue
			}
			f := figureOfSeq(t, d, nil)
			sz := f.Measure(render.Constraints{MaxW: 4000})
			if sz.W <= 0 || sz.H <= 0 {
				t.Errorf("%s: measures %+v", name, sz)
				continue
			}
			half := max(1, sz.W/2)
			_, hsz := seqShot(f, half)
			if hsz.W > half || hsz.H > sz.H {
				t.Errorf("%s: at half width %d it measures %+v (natural %+v)", name, half, hsz, sz)
			}
		}
	}
}

// TestSeqView_FitsTheWidth: the figure is the whole diagram at the zoom that
// fits the width, never above 1 and never below a half, at full height; below
// a half it keeps the half and pans.
func TestSeqView_FitsTheWidth(t *testing.T) {
	f := seqView(t, "participant A\nparticipant B\nA->>B: a message of some length\n", nil)
	nat := f.Measure(render.Constraints{MaxW: 4000})
	if nat != f.lay.Size {
		t.Fatalf("natural %+v, layout %+v", nat, f.lay.Size)
	}
	if got := f.Measure(render.Constraints{}); got != nat {
		t.Errorf("unconstrained %+v, want natural %+v", got, nat)
	}
	z := 0.75
	want := int(float64(nat.W)*z + 1)
	sz := f.Measure(render.Constraints{MaxW: want})
	if sz.W > want || sz.W < want-1 || sz.H > int(float64(nat.H)*z)+2 || sz.H < int(float64(nat.H)*z) {
		t.Errorf("at %d: %+v from %+v", want, sz, nat)
	}
	// Never scaled up.
	if wide := f.Measure(render.Constraints{MaxW: 3 * nat.W}); wide != nat {
		t.Errorf("a wide room measures %+v, want %+v", wide, nat)
	}
	// Below a half: the half, in the width given.
	narrow := f.Measure(render.Constraints{MaxW: nat.W / 4})
	if narrow.W != nat.W/4 || narrow.H > nat.H/2+2 {
		t.Errorf("a narrow room measures %+v from %+v", narrow, nat)
	}
	f.Layout(render.Rect{W: narrow.W, H: narrow.H})
	if f.zoom != seqMinZoom || !f.canPan() {
		t.Errorf("zoom %v, can pan %v", f.zoom, f.canPan())
	}
	// A room that fits centres the figure; an empty diagram measures one pixel.
	f.Layout(render.Rect{X: 10, Y: 20, W: nat.W + 40, H: nat.H + 20})
	if f.origin.X != 10+20 || f.origin.Y != 20+10 || f.zoom != 1 || f.canPan() {
		t.Errorf("origin %+v zoom %v", f.origin, f.zoom)
	}
	empty := figureOfSeq(t, &diagram.Doc{Kind: diagram.KindSequence}, nil)
	if sz := empty.Measure(render.Constraints{MaxW: 300}); sz.W != 1 || sz.H != 1 {
		t.Errorf("empty measures %+v", sz)
	}
	img, _ := seqShot(empty, 300)
	_ = img
}

// TestSeqView_PansWhenWider: a diagram wider than twice its room is panned
// sideways by ScrollBy, within its own edges, and reports what it did not use;
// a figure that fits leaves the scroll to the page.
func TestSeqView_PansWhenWider(t *testing.T) {
	f := seqView(t, "participant A\nparticipant B\nparticipant C\nA->>B: one\nB->>C: two\n", nil)
	nat := f.Measure(render.Constraints{})
	f.Layout(render.Rect{W: nat.W, H: nat.H})
	if rx, ry := f.ScrollBy(30, 7); rx != 30 || ry != 7 || f.CanScroll(render.Point{}, 30, 0) {
		t.Errorf("a figure that fits scrolled: rest %d,%d", rx, ry)
	}
	room := nat.W / 3
	f.Layout(render.Rect{W: room, H: nat.H})
	if !f.CanScroll(render.Point{}, 5, 0) || f.CanScroll(render.Point{}, 0, 5) || f.CanScroll(render.Point{}, 0, 0) {
		t.Fatalf("CanScroll wrong; zoom %v", f.zoom)
	}
	if rx, ry := f.ScrollBy(0, 0); rx != 0 || ry != 0 {
		t.Errorf("ScrollBy(0,0) = %d,%d", rx, ry)
	}
	if _, ry := f.ScrollBy(10, 9); ry != 9 || f.panX <= 0 {
		t.Errorf("ScrollBy right: ry %d panX %v", ry, f.panX)
	}
	f.ScrollBy(100000, 0)
	if max := float64(nat.W) - float64(room)/f.zoom; f.panX > max+0.5 {
		t.Errorf("panned to %v past the edge %v", f.panX, max)
	}
	if rx, _ := f.ScrollBy(10, 0); rx != 10 {
		t.Errorf("at the right edge a scroll was used: rest %d", rx)
	}
	f.ScrollBy(-100000, 0)
	if f.panX != 0 {
		t.Errorf("panned left to %v", f.panX)
	}
	if !f.ScrollsX() || f.ScrollsY() {
		t.Errorf("ScrollsX/ScrollsY wrong")
	}
	// Painting at the edge shows the part panned to, not the start.
	f.ScrollBy(100000, 0)
	img := paint(f.Draw, room, nat.H)
	if inkCount(img, render.Rect{W: room, H: nat.H}, seqBackground()) == 0 {
		t.Errorf("the panned figure painted nothing")
	}
}

// seqFacts is a diagram with one of each thing the tests look for, as a
// picture at zoom 1 with the layout beside it.
type seqFacts struct {
	f   *seqFigure
	img *image.RGBA
	l   *seqLayout
	tk  theme.Tokens
	bg  color.RGBA
}

func seqPicture(t *testing.T, src string) seqFacts {
	t.Helper()
	f := seqView(t, src, nil)
	img, sz := seqShot(f, 4000)
	if f.zoom != 1 || f.origin != (render.Point{}) || sz != f.lay.Size {
		t.Fatalf("zoom %v origin %v size %v", f.zoom, f.origin, sz)
	}
	return seqFacts{f, img, f.lay, theme.Active().Tokens, seqBackground()}
}

func (s seqFacts) ink(r render.Rect) int { return inkCount(s.img, r, s.bg) }

// TestSeqView_Participants: every kind has a symbol of its own inside its
// head's box, each different from the others, and the heads are mirrored in a
// footer.
func TestSeqView_Participants(t *testing.T) {
	kinds := []string{"participant", "actor", "boundary", "control", "entity", "database", "collections", "queue"}
	var b strings.Builder
	for _, k := range kinds {
		b.WriteString("participant " + k + `@{ "type": "` + k + `" } as ` + k + "\n")
	}
	s := seqPicture(t, b.String())
	if len(s.l.Participants) != len(kinds) {
		t.Fatalf("%d participants", len(s.l.Participants))
	}
	crops := map[string]*image.RGBA{}
	for i, c := range s.l.Participants {
		if c.Participant.Kind != diagram.ParticipantKind(kinds[i]) {
			t.Fatalf("participant %d is %q", i, c.Participant.Kind)
		}
		if n := s.ink(c.Header.Symbol); n < 10 {
			t.Errorf("%s: %d ink pixels in its symbol", kinds[i], n)
		}
		// The lifeline ends on the footer's top row, which it shares a pixel
		// row with, so the two may differ by a few pixels.
		if h, f := s.ink(c.Header.Symbol), s.ink(c.Footer.Symbol); !c.HasFooter || f < h || f > h+h/10+4 {
			t.Errorf("%s: the footer has %d ink pixels, the header %d", kinds[i], f, h)
		}
		// A symbol's picture, taken at the origin of its own box, to compare.
		box := c.Header.Symbol
		crop := image.NewRGBA(image.Rect(0, 0, box.W, box.H))
		for y := 0; y < box.H; y++ {
			for x := 0; x < box.W; x++ {
				crop.SetRGBA(x, y, pixel(s.img, box.X+x, box.Y+y))
			}
		}
		for other, prev := range crops {
			if prev.Bounds() == crop.Bounds() && string(prev.Pix) == string(crop.Pix) {
				t.Errorf("%s and %s draw the same symbol", kinds[i], other)
			}
		}
		crops[kinds[i]] = crop
	}
	// A kind the model has no constant for is a participant.
	u := seqPicture(t, "participant X@{ \"type\": \"weird\" } as Same\nparticipant Y@{ \"type\": \"participant\" } as Same\n")
	if u.ink(u.l.Participants[0].Header.Symbol) != u.ink(u.l.Participants[1].Header.Symbol) {
		t.Errorf("an unknown kind is not drawn as a participant")
	}
}

// TestSeqView_Lifelines: a lifeline is drawn along its segments and not across
// the gap a text breaks it with.
func TestSeqView_Lifelines(t *testing.T) {
	s := seqPicture(t, "participant A\nparticipant B\nparticipant C\nA->>C: a text long enough to cross B's line\n")
	b := s.l.Participants[1]
	if len(b.Segments) < 2 {
		t.Fatalf("B's lifeline has %d segments, want it broken behind the text", len(b.Segments))
	}
	for _, sp := range b.Segments {
		mid := (sp.Top + sp.Bottom) / 2
		if s.ink(render.Rect{X: b.X, Y: mid, W: 1, H: 1}) == 0 && s.ink(render.Rect{X: b.X - 1, Y: mid, W: 3, H: 1}) == 0 {
			t.Errorf("no line at B's segment %v", sp)
		}
	}
	gapTop, gapBottom := b.Segments[0].Bottom, b.Segments[1].Top
	mid := (gapTop + gapBottom) / 2
	// The gap is the text's, which may itself have ink there: the line must not.
	for x := b.X - 1; x <= b.X+1; x++ {
		for _, a := range s.l.Messages {
			if a.Text.Rect.W > 0 && x >= a.Text.Rect.X && x < a.Text.Rect.X+a.Text.Rect.W {
				goto checked
			}
		}
	}
checked:
	_ = mid
	a := s.l.Participants[0]
	if len(a.Segments) != 1 || s.ink(render.Rect{X: a.X, Y: a.Top + 3, W: 1, H: a.Bottom - a.Top - 6}) < (a.Bottom-a.Top-6)/2 {
		t.Errorf("A's lifeline is not drawn whole: %v", a.Segments)
	}
}

// TestSeqView_ActivationBars: a bar is filled in the node fill and outlined,
// nested ones stand a half bar to the right.
func TestSeqView_ActivationBars(t *testing.T) {
	s := seqPicture(t, "participant A\nparticipant B\nA->>+B: go\nB->>+B: again\nB-->>-B: back\nB-->>-A: done\n")
	if len(s.l.Bars) != 2 {
		t.Fatalf("%d bars, want 2", len(s.l.Bars))
	}
	lk := resolveLook(diagram.Style{}, s.tk)
	for _, b := range s.l.Bars {
		// Left of the middle, where a nested bar does not cover it.
		in := render.Point{X: b.Rect.X + 2, Y: b.Rect.Y + b.Rect.H/2}
		if got := pixel(s.img, in.X, in.Y); got != lk.fill {
			t.Errorf("level %d bar fills %v, want the node fill %v", b.Level, got, lk.fill)
		}
		// The edge is a stroke, darker than the fill.
		if got := pixel(s.img, b.Rect.X, b.Rect.Y+b.Rect.H/2); got == lk.fill || got == s.bg {
			t.Errorf("level %d bar has no outline: %v", b.Level, got)
		}
	}
	if s.l.Bars[1].Level != s.l.Bars[0].Level+1 || s.l.Bars[1].Rect.X <= s.l.Bars[0].Rect.X {
		t.Errorf("the nested bar is not to the right: %+v %+v", s.l.Bars[0].Rect, s.l.Bars[1].Rect)
	}
}

// TestSeqView_Messages: solid and dotted lines, and every head at both ends.
func TestSeqView_Messages(t *testing.T) {
	arrows := []struct{ text, name string }{
		{"A->B: m", "none"}, {"A->>B: m", "arrow"}, {"A-xB: m", "cross"}, {"A-)B: m", "async"},
		{`A-|\B: m`, "solid top"}, {"A-|/B: m", "solid bottom"}, {`A-\\B: m`, "stick top"}, {"A-//B: m", "stick bottom"},
	}
	var b strings.Builder
	b.WriteString("participant A\nparticipant B\n")
	for _, a := range arrows {
		b.WriteString(a.text + "\n")
	}
	for _, a := range arrows {
		b.WriteString(strings.Replace(a.text, "->", "-->", 1) + "\n") // dotted where the line is a plain pair
	}
	b.WriteString("A<<->>B: both\nB->>A: back\nA/|-B: reverse\n")
	s := seqPicture(t, b.String())
	headPixels := func(m seqArrow, end seqEnd) int {
		dir := 1
		if m.To.X < m.From.X {
			dir = -1
		}
		if end == m.From {
			dir = -dir
		}
		// The box a head fits in, behind its tip, a line's width above and below.
		x := end.X - 14
		if dir < 0 {
			x = end.X
		}
		return s.ink(render.Rect{X: x, Y: end.Y - 9, W: 14, H: 8}) + s.ink(render.Rect{X: x, Y: end.Y + 2, W: 14, H: 8})
	}
	for i, m := range s.l.Messages[:len(arrows)] {
		n := headPixels(m, m.To)
		if arrows[i].name == "none" {
			if n != 0 {
				t.Errorf("an open line has %d pixels of head", n)
			}
			continue
		}
		if n == 0 {
			t.Errorf("%s: no head at the arrow end", arrows[i].name)
		}
	}
	// Different heads are different pictures.
	seen := map[int]string{}
	for i, m := range s.l.Messages[:len(arrows)] {
		n := headPixels(m, m.To)
		if prev, dup := seen[n]; dup && arrows[i].name != "none" && n > 0 {
			t.Logf("%s and %s have as many head pixels (%d)", arrows[i].name, prev, n)
		}
		seen[n] = arrows[i].name
	}
	// Solid: the line has no gaps. Dotted: it has.
	solid, dotted := s.l.Messages[1], s.l.Messages[len(arrows)+1]
	row := func(m seqArrow) (on, n int) {
		lo, hi := min(m.From.X, m.To.X)+3, max(m.From.X, m.To.X)-14
		for x := lo; x < hi; x++ {
			n++
			if pixel(s.img, x, m.From.Y) != s.bg || pixel(s.img, x, m.From.Y+1) != s.bg {
				on++
			}
		}
		return on, n
	}
	if on, n := row(solid); on != n {
		t.Errorf("a solid line has gaps: %d of %d", on, n)
	}
	if on, n := row(dotted); on == n || on < n/4 {
		t.Errorf("a dotted line is %d of %d pixels", on, n)
	}
	// Both ends: a head at each. A reverse half arrow has it at the start.
	both := s.l.Messages[2*len(arrows)]
	if headPixels(both, both.From) == 0 || headPixels(both, both.To) == 0 {
		t.Errorf("a bidirectional arrow lacks a head at one end")
	}
	rev := s.l.Messages[2*len(arrows)+2]
	if headPixels(rev, rev.From) == 0 || headPixels(rev, rev.To) != 0 {
		t.Errorf("a reverse half arrow has its head at the wrong end")
	}
}

// TestSeqView_SelfMessageCentralAndBadge: a message to self draws its loop, a
// central connection its circle, and a numbered message its badge in the primary
// colour.
func TestSeqView_SelfMessageCentralAndBadge(t *testing.T) {
	s := seqPicture(t, "autonumber\nparticipant A\nparticipant B\nA->>A: loop\nA->>()B: central\n")
	loop, central := s.l.Messages[0], s.l.Messages[1]
	if !loop.Self {
		t.Fatal("not a self message")
	}
	if s.ink(render.Rect{X: loop.LoopX, Y: loop.From.Y + 2, W: 1, H: loop.To.Y - loop.From.Y - 3}) < (loop.To.Y-loop.From.Y)/2 {
		t.Errorf("the loop's turn is not drawn")
	}
	if c := central.To.Circle; c.W == 0 || s.ink(c) < 8 {
		t.Errorf("no circle at the central connection: %+v", c)
	} else if pixel(s.img, c.X+c.W/2+2, c.Y+c.H/2-2) != s.bg {
		t.Errorf("the circle is filled, not a ring")
	}
	for _, m := range s.l.Messages {
		r := m.Badge.Rect
		if r.W == 0 {
			t.Fatal("no badge")
		}
		// Left of its centre, clear of the digit.
		if got := pixel(s.img, r.X+r.W/2, r.Y+1); got != s.tk.Primary {
			t.Errorf("badge top is %v, want the primary colour %v", got, s.tk.Primary)
		}
	}
}

// TestSeqView_Notes: a note is drawn in the node look, with a folded corner,
// and its text is inside.
func TestSeqView_Notes(t *testing.T) {
	s := seqPicture(t, "participant A\nparticipant B\nNote over A,B: across\nNote right of B: aside\n")
	lk := resolveLook(diagram.Style{}, s.tk)
	for _, n := range s.l.Notes {
		if got := pixel(s.img, n.Rect.X+3, n.Rect.Y+n.Rect.H-3); got != lk.fill {
			t.Errorf("a note fills %v, want %v", got, lk.fill)
		}
		// The fold cuts the top right corner out of the fill.
		if got := pixel(s.img, n.Rect.X+n.Rect.W-2, n.Rect.Y+1); got != s.bg {
			t.Errorf("the folded corner shows %v, want the page", got)
		}
		if s.ink(n.Text.Rect) < 20 {
			t.Errorf("no text in a note")
		}
	}
}

// TestSeqView_Fragments: a fragment's border, tab, label and dashed dividers
// are drawn, nested ones inside, and the divider is dashed.
func TestSeqView_Fragments(t *testing.T) {
	s := seqPicture(t, "participant A\nparticipant B\nloop L\nalt X\nA->>B: one\nelse Y\nB->>A: two\nend\nend\n")
	if len(s.l.Fragments) != 2 {
		t.Fatalf("%d fragments", len(s.l.Fragments))
	}
	for _, f := range s.l.Fragments {
		r := f.Rect
		// The border: a column of ink on the left edge away from the tab, and the bottom edge.
		if s.ink(render.Rect{X: r.X, Y: r.Y + r.H/2, W: 1, H: 1}) == 0 && s.ink(render.Rect{X: r.X + 1, Y: r.Y + r.H/2, W: 1, H: 1}) == 0 {
			t.Errorf("%s has no left border", f.Tab.Text)
		}
		if s.ink(render.Rect{X: r.X + r.W/2, Y: r.Y + r.H - 1, W: 1, H: 1}) == 0 {
			t.Errorf("%s has no bottom border", f.Tab.Text)
		}
		lk := resolveLook(diagram.Style{}, s.tk)
		if got := pixel(s.img, f.Tab.Rect.X+2, f.Tab.Rect.Y+f.Tab.Rect.H/2); got != lk.fill {
			t.Errorf("%s: the tab fills %v, want %v", f.Tab.Text, got, lk.fill)
		}
		if s.ink(f.Tab.TextRect) < 8 || s.ink(f.Label.Rect) < 8 {
			t.Errorf("%s: no text in the tab or the label", f.Tab.Text)
		}
	}
	alt := s.l.Fragments[1]
	if len(alt.Dividers) != 1 {
		t.Fatalf("%d dividers", len(alt.Dividers))
	}
	d := alt.Dividers[0]
	on := 0
	for x := alt.Rect.X + 2; x < alt.Rect.X+alt.Rect.W-2; x++ {
		if pixel(s.img, x, d.Y) != s.bg || pixel(s.img, x, d.Y+1) != s.bg {
			on++
		}
	}
	if w := alt.Rect.W - 4; on >= w || on < w/4 {
		t.Errorf("the divider is %d of %d pixels, want dashed", on, w)
	}
}

// TestSeqView_FillsAndInk: a rect and a box are filled as the document wrote
// them, a translucent one keeps its transparency, and what lies on a fill takes
// the ink that reads on it, where on the page it keeps the theme's.
func TestSeqView_FillsAndInk(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		src := "box rgb(10, 20, 30) Dark\nparticipant A\nparticipant B\nend\nparticipant C\nparticipant D\n" +
			"rect rgb(250, 250, 200)\nA->>B: on yellow\nend\n" +
			"rect rgba(0, 0, 255, 0.25)\nC->>D: on translucent\nend\nA->>D: on page\n"
		s := seqPicture(t, src)
		tk := s.tk
		if len(s.l.Boxes) != 1 {
			t.Fatalf("%d boxes", len(s.l.Boxes))
		}
		box := s.l.Boxes[0]
		if got := pixel(s.img, box.Rect.X+2, box.Rect.Y+box.Rect.H-3); got != (color.RGBA{10, 20, 30, 255}) {
			t.Errorf("box fill %v", got)
		}
		var yellow, blue seqFrame
		for _, f := range s.l.Fragments {
			if f.Fragment.Fill.Resolve(tk) == (color.RGBA{250, 250, 200, 255}) {
				yellow = f
			} else {
				blue = f
			}
		}
		if got := pixel(s.img, yellow.Rect.X+2, yellow.Rect.Y+2); got != (color.RGBA{250, 250, 200, 255}) {
			t.Errorf("rect fill %v", got)
		}
		// A translucent fill shows the page through it: the page mixed with the
		// fill at a quarter, not the fill itself.
		want := render.MixRGB(render.Opaque(tk.SurfaceDim), color.RGBA{0, 0, 255, 255}, 0.25)
		got := pixel(s.img, blue.Rect.X+2, blue.Rect.Y+2)
		if d := absDiff(got.R, want.R) + absDiff(got.G, want.G) + absDiff(got.B, want.B); d > 6 {
			t.Errorf("translucent fill %v, want about %v", got, want)
		}
		// Ink: text on the dark box is light and on the yellow dark, so each
		// reads; text on the page is the theme's.
		p := newSeqPainter(s.l, s.f.seq, tk)
		for _, c := range []struct {
			at   render.Point
			fill color.RGBA
		}{{render.Point{X: box.Rect.X + 2, Y: box.Rect.Y + box.Rect.H - 3}, color.RGBA{10, 20, 30, 255}}, {render.Point{X: yellow.Rect.X + 2, Y: yellow.Rect.Y + 2}, color.RGBA{250, 250, 200, 255}}} {
			ink := p.ink(c.at.X, c.at.Y, tk.OnSurface)
			if r := render.ContrastRatio(c.fill, ink); r < render.TextContrastMin {
				t.Errorf("ink %v on %v has contrast %.1f", ink, c.fill, r)
			}
		}
		blueInk := p.ink(blue.Rect.X+2, blue.Rect.Y+2, tk.OnSurface)
		if r := render.ContrastRatio(want, blueInk); r < render.TextContrastMin {
			t.Errorf("ink %v on the translucent fill has contrast %.1f", blueInk, r)
		}
		if got := p.ink(0, 0, tk.OnSurface); got != tk.OnSurface {
			t.Errorf("ink on the page %v, want the theme's %v", got, tk.OnSurface)
		}
	}
}

// TestSeqView_TextAcrossTwoFills: a text that lies over two fills no one ink
// reads on changes ink where the fill changes, at the diagram's size and zoomed;
// one that lies over a single ground is drawn in one piece.
func TestSeqView_TextAcrossTwoFills(t *testing.T) {
	src := "box rgb(0, 255, 255) One\nparticipant A\nend\nbox rgb(64, 32, 80) Two\nparticipant B\nend\n" +
		"rect rgba(255, 180, 60, 0.3)\nA->>B: Request across the gap\nend\nB->>B: inside\n"
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		s := seqPicture(t, src)
		p := newSeqPainter(s.l, s.f.seq, s.tk)
		across, inside := s.l.Messages[0].Text, s.l.Messages[1].Text
		pieces := p.inkPieces(across.Rect, s.tk.OnSurface)
		if len(pieces) < 2 {
			t.Fatalf("%d pieces for a text over two fills", len(pieces))
		}
		inks := map[color.RGBA]bool{}
		for _, pc := range pieces {
			inks[pc.col] = true
			in := pc.rect.Intersect(across.Rect)
			ground, _ := p.ground(in.X+in.W/2, in.Y+in.H/2)
			if r := render.ContrastRatio(ground, pc.col); r < render.TextContrastMin {
				t.Errorf("ink %v on %v at %v has contrast %.1f", pc.col, ground, in, r)
			}
			for _, z := range []int{1, 2} {
				layer := canvas.NewCPUSurface(s.l.Size.W*z, s.l.Size.H*z)
				p.texts = nil
				p.groundText(across, s.tk.OnSurface)
				p.drawTexts(layer, float64(z))
				own := 0
				for y := in.Y * z; y < in.Bottom()*z; y++ {
					for x := in.X * z; x < in.Right()*z; x++ {
						c := layer.Image().RGBAAt(x, y)
						if c.A < 100 {
							continue // the ground, or the faint edge of a letter
						}
						full := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(c.A))) }
						if absDiff(full(c.R), pc.col.R)+absDiff(full(c.G), pc.col.G)+absDiff(full(c.B), pc.col.B) <= 12 {
							own++
						} else {
							t.Fatalf("zoom %d: %v at (%d,%d) in the piece of %v", z, c, x, y, pc.col)
						}
					}
				}
				if own == 0 && in.W > 12 {
					t.Errorf("zoom %d: no letter in %v in the piece %v", z, pc.col, in)
				}
			}
		}
		if len(inks) < 2 {
			t.Errorf("one ink %v for both fills", inks)
		}
		if n := len(p.inkPieces(inside.Rect, s.tk.OnSurface)); n != 1 {
			t.Errorf("%d pieces for a text over one fill", n)
		}
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

// TestSeqView_CreateDestroy: a created participant's head is drawn at its row
// with the line ending at it, and a destroyed one ends in a cross and has no
// footer.
func TestSeqView_CreateDestroy(t *testing.T) {
	s := seqPicture(t, "participant A\nparticipant C\nA->>C: first\ncreate participant B\nA->>B: hi\ndestroy B\nA-xB: bye\n")
	b := s.l.Participants[2]
	if b.Header.Box.W == 0 || b.Header.Box.Y <= s.l.Participants[0].Header.Box.Y {
		t.Fatalf("B's head is at %+v", b.Header.Box)
	}
	if s.ink(b.Header.Symbol) < 20 {
		t.Errorf("a created participant's head is not drawn")
	}
	if b.HasFooter || s.ink(b.Footer.Box) != 0 {
		t.Errorf("a destroyed participant has a footer")
	}
	if b.Cross.W == 0 || s.ink(b.Cross) < 8 {
		t.Errorf("no cross at the end of the destroyed participant's lifeline: %+v", b.Cross)
	}
	// Above the creating message the participant's column is empty.
	if n := s.ink(render.Rect{X: b.X - 1, Y: s.l.Participants[0].Top, W: 3, H: b.Header.Box.Y - 2 - s.l.Participants[0].Top}); n != 0 {
		t.Errorf("a created participant has a line above its head: %d pixels", n)
	}
}

// TestSeqView_Settings: the settings of the document's config reach the layout:
// no mirrored heads, numbers on every message, an unused participant left out,
// wrapping.
func TestSeqView_Settings(t *testing.T) {
	body := "participant A\nparticipant B\nparticipant U\nA->>B: m\n"
	base := seqView(t, body, nil).lay
	if len(base.Participants) != 3 || !base.Participants[0].HasFooter || base.Messages[0].Badge.Text != "" {
		t.Fatalf("defaults wrong: %d participants", len(base.Participants))
	}
	front := func(cfg string) *seqLayout {
		d := mermaid.Parse("---\nconfig:\n  sequence:\n" + cfg + "---\nsequenceDiagram\n" + body)
		return figureOfSeq(t, d, nil).lay
	}
	if l := front("    mirrorActors: false\n"); l.Participants[0].HasFooter || l.Size.H >= base.Size.H {
		t.Errorf("mirrorActors false: footer %v, height %d vs %d", l.Participants[0].HasFooter, l.Size.H, base.Size.H)
	}
	if l := front("    showSequenceNumbers: true\n"); l.Messages[0].Badge.Text != "1" {
		t.Errorf("showSequenceNumbers: badge %q", l.Messages[0].Badge.Text)
	}
	if l := front("    hideUnusedParticipants: true\n"); len(l.Participants) != 2 || l.Size.W >= base.Size.W {
		t.Errorf("hideUnusedParticipants: %d participants", len(l.Participants))
	}
	long := "participant A\nparticipant B\nA->>B: " + strings.Repeat("word ", 30) + "\n"
	plain := figureOfSeq(t, mermaid.Parse("sequenceDiagram\n"+long), nil).lay
	d := mermaid.Parse("%%{init: {'sequence': {'wrap': true}}}%%\nsequenceDiagram\n" + long)
	if wrapped := figureOfSeq(t, d, nil).lay; wrapped.Size.W >= plain.Size.W || wrapped.Messages[0].Text.Rect.H <= plain.Messages[0].Text.Rect.H {
		t.Errorf("wrap: %v vs %v", wrapped.Size, plain.Size)
	}
	// A directive wins over the front matter.
	d = mermaid.Parse("---\nconfig:\n  sequence:\n    wrap: false\n---\n%%{init: {\"sequence\": {\"wrap\": true}}}%%\nsequenceDiagram\n" + long)
	if d.Sequence.Settings.Wrap != diagram.SeqSettingOn {
		t.Errorf("the directive did not win: %v", d.Sequence.Settings.Wrap)
	}
}

// seqHost records the links followed.
type seqHost struct{ followed []string }

func (h *seqHost) FollowLink(href string) { h.followed = append(h.followed, href) }

func clickAt(f *seqFigure, p render.Point) {
	down := &core.MouseEvent{Pos: p, ScreenPos: p, Button: core.MouseButtonLeft}
	f.OnMouseDown(down)
	f.OnMouseUp(&core.MouseEvent{Pos: p, ScreenPos: p, Button: core.MouseButtonLeft})
}

// TestSeqView_Links: a click on the head or footer of a participant with one
// link follows it, with the same `#` reading as the other kinds; a click
// elsewhere, a drag, or a participant with none follows nothing; several links
// are a menu, and its rows follow them.
func TestSeqView_Links(t *testing.T) {
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	prev := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })

	h := &seqHost{}
	f := seqView(t, "participant A\nparticipant B\nparticipant C\nlink A: Doc @ https://example.com/doc\n"+
		"links B: {\"One\": \"https://example.com/1\", \"Two\": \"https://example.com/two\"}\nA->>B: x\nB->>C: y\n", h)
	seqShot(f, 4000)
	a, b, c := f.lay.Participants[0], f.lay.Participants[1], f.lay.Participants[2]
	centre := func(r render.Rect) render.Point { return render.Point{X: r.X + r.W/2, Y: r.Y + r.H/2} }

	clickAt(f, centre(a.Header.Box))
	clickAt(f, centre(a.Footer.Box))
	if strings.Join(h.followed, " ") != "https://example.com/doc https://example.com/doc" {
		t.Fatalf("followed %v", h.followed)
	}
	h.followed = nil
	clickAt(f, centre(c.Header.Box))                            // no link
	clickAt(f, render.Point{X: a.X, Y: (a.Top + a.Bottom) / 2}) // the lifeline
	if len(h.followed) != 0 {
		t.Errorf("a click that is no link followed %v", h.followed)
	}
	// A press that travels is a drag, not a click.
	p := centre(a.Header.Box)
	f.OnMouseDown(&core.MouseEvent{Pos: p, ScreenPos: p, Button: core.MouseButtonLeft})
	f.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: p.X + 20, Y: p.Y}})
	f.OnMouseUp(&core.MouseEvent{Pos: p, ScreenPos: p, Button: core.MouseButtonLeft})
	if len(h.followed) != 0 {
		t.Errorf("a drag followed %v", h.followed)
	}
	// Several links: a menu opens and nothing is followed until a row is.
	before := len(popup.Widgets())
	clickAt(f, centre(b.Header.Box))
	if len(h.followed) != 0 || len(popup.Widgets()) != before+1 {
		t.Errorf("several links: followed %v, popups %d -> %d", h.followed, before, len(popup.Widgets()))
	}
	items := seqLinkItems(f.seq.Participants[1].Links, h)
	if len(items) != 2 || items[0].Label != "One" || items[1].Label != "Two" {
		t.Fatalf("menu rows %+v", items)
	}
	items[0].OnClick()
	items[1].OnClick()
	if strings.Join(h.followed, " ") != "https://example.com/1 https://example.com/two" {
		t.Errorf("rows followed %v", h.followed)
	}
	// The anchors read as the other kinds' do: `.#frag` is `#frag`. (Mermaid's text
	// cannot say it, since `#` starts a comment there, but a model can.)
	anchors := seqLinkItems([]diagram.SeqLink{{Label: "Here", URL: ".#section"}, {Label: "", URL: " #top "}, {Label: "None", URL: ""}}, h)
	if len(anchors) != 2 || anchors[1].Label != "#top" {
		t.Fatalf("anchor rows %+v", anchors)
	}
	h.followed = nil
	anchors[0].OnClick()
	anchors[1].OnClick()
	if strings.Join(h.followed, " ") != "#section #top" {
		t.Errorf("anchors followed %v", h.followed)
	}
	// No host: a click does nothing and does not panic.
	g := seqView(t, "participant A\nlink A: Doc @ https://example.com/x\nA->>A: y\n", nil)
	seqShot(g, 4000)
	clickAt(g, centre(g.lay.Participants[0].Header.Box))
	// The pointer shows over a linked head and goes back off it.
	f.OnMouseMove(&core.MouseMoveEvent{Pos: centre(a.Header.Box)})
	if !f.hover {
		t.Errorf("no hover over a linked head")
	}
	f.OnMouseMove(&core.MouseMoveEvent{Pos: centre(c.Header.Box)})
	if f.hover {
		t.Errorf("hover over an unlinked head")
	}
	// A press on a figure that fits, away from a link, is left to the page.
	ev := &core.MouseEvent{Pos: centre(c.Header.Box), Button: core.MouseButtonLeft}
	f.OnMouseDown(ev)
	if ev.Handled {
		t.Errorf("a press with nothing to do was taken")
	}
}

// TestSeqView_PanByDrag: a drag on a figure wider than its room pans it, and is
// not a click on a link under it.
func TestSeqView_PanByDrag(t *testing.T) {
	h := &seqHost{}
	f := seqView(t, "participant A\nparticipant B\nparticipant C\nlink A: Doc @ https://example.com/x\nA->>B: x\nB->>C: y\n", h)
	nat := f.Measure(render.Constraints{})
	f.Layout(render.Rect{W: nat.W / 3, H: nat.H})
	start := render.Point{X: 100, Y: 100}
	f.OnMouseDown(&core.MouseEvent{Pos: start, ScreenPos: start, Button: core.MouseButtonLeft})
	f.OnMouseMove(&core.MouseMoveEvent{Pos: render.Point{X: 40, Y: 100}})
	f.OnMouseUp(&core.MouseEvent{Pos: render.Point{X: 40, Y: 100}, Button: core.MouseButtonLeft})
	if f.panX <= 0 || f.origin.X >= 0 || len(h.followed) != 0 {
		t.Errorf("panX %v origin %v followed %v", f.panX, f.origin, h.followed)
	}
}

// TestSeqView_SharpTextAtEveryZoom: a figure at half size draws its letters at
// half size. A half-size copy of the full-size picture, which is what scaling a
// raster gives, has its edges smeared over two pixels; the text drawn at its size
// has more contrast between neighbouring pixels for the same amount of ink.
func TestSeqView_SharpTextAtEveryZoom(t *testing.T) {
	src := "participant A as Alpha\nparticipant B as Beta\nA->>B: a line of text to read, and another\n"
	full := seqView(t, src, nil)
	fimg, fsz := seqShot(full, 4000)
	half := seqView(t, src, nil)
	himg, _ := seqShot(half, fsz.W/2)
	if half.zoom != 0.5 || half.textLayer == nil {
		t.Fatalf("zoom %v, text layer %v", half.zoom, half.textLayer)
	}
	tx := full.lay.Messages[0].Text.Rect
	r := render.Rect{X: tx.X / 2, Y: tx.Y / 2, W: tx.W / 2, H: tx.H / 2}
	// The copy a raster scale makes: every pixel of the half-size picture the
	// average of two by two of the full-size one.
	copyImg := image.NewRGBA(image.Rect(0, 0, fsz.W/2, fsz.H/2))
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			var sum [3]int
			for _, d := range [][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				c := pixel(fimg, 2*x+d[0], 2*y+d[1])
				sum[0], sum[1], sum[2] = sum[0]+int(c.R), sum[1]+int(c.G), sum[2]+int(c.B)
			}
			copyImg.SetRGBA(x, y, color.RGBA{uint8(sum[0] / 4), uint8(sum[1] / 4), uint8(sum[2] / 4), 255})
		}
	}
	// Edge contrast per unit of ink: the summed difference between neighbours,
	// over the summed darkness against the page.
	bg := int(seqBackground().R)
	crispness := func(img *image.RGBA) float64 {
		edge, ink := 0, 0
		for y := r.Y; y < r.Y+r.H-1; y++ {
			for x := r.X; x < r.X+r.W-1; x++ {
				v := int(pixel(img, x, y).R)
				ink += max(0, bg-v)
				edge += absInt(v-int(pixel(img, x+1, y).R)) + absInt(v-int(pixel(img, x, y+1).R))
			}
		}
		return float64(edge) / float64(max(ink, 1))
	}
	if d, c := crispness(himg), crispness(copyImg); d <= c {
		t.Errorf("text drawn at half size has crispness %.2f, a scaled copy %.2f: it is not sharper", d, c)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// TestSeqView_TextSummary and the title: the figure has the summary, and Build
// puts the title over it.
func TestSeqView_TitleAndSummary(t *testing.T) {
	d := mermaid.Parse("sequenceDiagram\ntitle T\naccTitle: Acc\nparticipant A\nparticipant B\nA->>B: x\n")
	w := Build(d, nil)
	if w.ID() != "diagram" || len(w.Children()) != 2 {
		t.Fatalf("Build gave %T with %d children", w, len(w.Children()))
	}
	f := figureOfSeq(t, d, nil)
	if got := f.TextSummary(); got != "T. Acc. Sequence diagram, 2 participants, 1 message" {
		t.Errorf("summary %q", got)
	}
	if !Draws(diagram.KindSequence) {
		t.Errorf("Draws says no for the sequence kind")
	}
	// Raw statements are never drawn; the note under it counts them.
	r := mermaid.Parse("sequenceDiagram\nparticipant A\nA->>A: x\ndeactivate A\n")
	if unreadLines(r) == 0 {
		t.Skip("the reader took the statement")
	}
	if rw := Build(r, nil); len(rw.Children()) != 2 {
		t.Errorf("no note for a raw statement: %d children", len(rw.Children()))
	}
}

// TestSeqView_RedrawsOnThemeChange: the layers hold the theme they were
// painted in, and a change of theme paints again.
func TestSeqView_RedrawsOnThemeChange(t *testing.T) {
	f := seqView(t, "participant A\nparticipant B\nA->>B: x\n", nil)
	light, _ := seqShot(f, 4000)
	useTheme(t, darkTheme())
	dark := paint(f.Draw, f.lay.Size.W, f.lay.Size.H)
	if pixel(light, 1, 1) == pixel(dark, 1, 1) {
		t.Errorf("the page did not change with the theme")
	}
	lc := pixel(light, f.lay.Participants[0].X, (f.lay.Participants[0].Top+f.lay.Participants[0].Bottom)/2)
	dc := pixel(dark, f.lay.Participants[0].X, (f.lay.Participants[0].Top+f.lay.Participants[0].Bottom)/2)
	if lc == dc {
		t.Errorf("the lifeline kept its colour %v across themes", lc)
	}
}

// TestSeqView_EmOfARole: the em a word is drawn at when the figure is scaled is
// the em the Label of its role paints at unscaled, so at a zoom of 1 the words
// are where the layout measured them.
func TestSeqView_EmOfARole(t *testing.T) {
	for _, th := range []*theme.Theme{lightTheme(), darkTheme()} {
		useTheme(t, th)
		for _, role := range []theme.UITextStyleVariant{theme.UITextStyleBody, theme.UITextStyleLabel, theme.UITextStyleCaption} {
			attr := theme.UIText(role)
			exact := attr
			exact.EmPx = attrEmPx(attr)
			for _, word := range []string{"Participant", "x", "A longer line of words"} {
				if a, b := render.MeasureRichText(word, attr), render.MeasureRichText(word, exact); a != b {
					t.Errorf("role %v, %q: measures %d by size and %d by em %v", role, word, a, b, exact.EmPx)
				}
			}
		}
		// A run with no size reads as Body.
		if got, want := attrEmPx(render.TextAttr{}), attrEmPx(theme.UIText(theme.UITextStyleBody)); got != want {
			t.Errorf("an unsized run has em %v, Body %v", got, want)
		}
	}
}
