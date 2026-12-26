package editors

import "slices"

// opStamp names an op: its Lamport time and its author. The zero stamp stands
// for what the document held before any op.
type opStamp struct {
	hlc    uint64
	author string
}

func stampOf(op Op) opStamp { return opStamp{op.LTS(), op.Author()} }

// before is the total order of ops that every replica folds by.
func (s opStamp) before(o opStamp) bool { return opOrder(s.hlc, s.author, o.hlc, o.author) < 0 }

// opView says which ops somebody had seen when they wrote an op: it answers for
// one stamp.
type opView func(opStamp) bool

// viewOf is what the sender of op had seen: its Base. An op without one is taken
// to have been written against the document as it was opened.
func viewOf(op Op) opView { return viewAt(op.Base()) }

func viewAt(base map[string]uint64) opView {
	return func(s opStamp) bool {
		if s == (opStamp{}) {
			return true
		}
		at, ok := base[s.author]
		return ok && s.hlc <= at
	}
}

// A strip is the text of one leaf, or of several that were one once or have
// become one, in order and with everything that was ever in it. Offsets in an op
// count what its sender saw; the strip finds that place again whatever has been
// put in, taken out, split off or joined on since, because nothing in it ever
// goes away or trades places. The children of a node are kept the same way, for
// the indexes in ops.
//
// **invariant:** two pieces that one leaf held at the same time never change
// their order.
type strip struct{ pieces []piece }

// pieceID names one character, or one child, for good: the op that put it there
// and its number in that op.
type pieceID struct {
	by  opStamp
	src string // the leaf or node, for what an op did not type
	n   int
}

// piece is a run of characters (or one child node) that always shared their fate.
type piece struct {
	id    pieceID // of its first element
	after pieceID // the element it was put behind
	text  []rune
	node  string // the child, in the strip of a node's children
	opens string // set on a marker of no length: the start of this leaf
	shut  bool   // the leaf was joined to the one before it, and the marker marks nothing
	made  opStamp
	cuts  []pieceCut
	first string // the leaf it was put in
	moves []pieceMove
	home  string // the leaf it is in now
}

// pieceCut takes a piece out. leaf is set when the text went with its leaf: it
// comes back when the leaf does. back are the ops that have put it back.
type pieceCut struct {
	by   opStamp
	leaf string
	back []opStamp
}

// pieceMove takes a piece from one leaf to another. Somebody who knows of the op but
// saw the piece elsewhere, because it had come to from by an op they did not know,
// still sees it there.
type pieceMove struct {
	by       opStamp
	from, to string
}

func (p *piece) size() int {
	if p.node != "" {
		return 1
	}
	return len(p.text)
}

func (p *piece) live() bool {
	return !slices.ContainsFunc(p.cuts, func(c pieceCut) bool { return len(c.back) == 0 })
}

// belongs reports whether p is text of leaf id: there now, or gone with that leaf
// and nothing else.
func (p *piece) belongs(id string) bool {
	return p.home == id && !slices.ContainsFunc(p.cuts, func(c pieceCut) bool { return c.leaf != id && len(c.back) == 0 })
}

// starts reports whether p is where a leaf starts now. A leaf that starts anew does
// so at a new marker; the old one goes along with it as a place behind which others
// may have typed.
func (p *piece) starts() bool { return p.opens != "" && !p.shut }

// cutBy reports whether by has taken p out and it was not put back since; plain
// text only, not what went with its leaf.
func (p *piece) cutBy(by opStamp) bool {
	return slices.ContainsFunc(p.cuts, func(c pieceCut) bool { return c.by == by && c.leaf == "" && len(c.back) == 0 })
}

// since is the op that put p where it is, or put it back there last.
func (p *piece) since() opStamp {
	at := p.made
	for _, c := range p.cuts {
		for _, b := range c.back {
			if at.before(b) {
				at = b
			}
		}
	}
	return at
}

// seenIn reports whether v's owner saw p in home.
func (p *piece) seenIn(home string, v opView) bool {
	if p.size() == 0 || !v(p.made) {
		return false
	}
	for _, c := range p.cuts {
		if v(c.by) && !slices.ContainsFunc(c.back, v) {
			return false
		}
	}
	return p.where(v) == home
}

// where is the leaf that v's owner, who knew p, saw it in.
func (p *piece) where(v opView) string {
	at := p.first
	for _, m := range p.moves {
		if v(m.by) && at == m.from {
			at = m.to
		}
	}
	return at
}

// holds reports whether the element id is in p.
func (p *piece) holds(id pieceID) bool {
	return p.id.by == id.by && p.id.src == id.src && id.n >= p.id.n && id.n < p.id.n+max(p.size(), 1)
}

// last is the id of p's last element.
func (p *piece) last() pieceID {
	id := p.id
	id.n += max(p.size(), 1) - 1
	return id
}

// newStrip is the strip of home as it stands, put there by by.
func newStrip(home string, by opStamp) *strip {
	return &strip{[]piece{{id: pieceID{by: by, src: "^" + home}, opens: home, made: by, first: home, home: home}}}
}

func newTextStrip(home, text string, by opStamp) *strip {
	s := newStrip(home, by)
	if text != "" {
		s.pieces = append(s.pieces, piece{id: pieceID{by: by, src: home}, after: s.pieces[0].id, text: []rune(text), made: by, first: home, home: home})
	}
	return s
}

func newKidStrip(home string, kids []Node) *strip {
	s := newStrip(home, opStamp{})
	for _, k := range kids {
		s.pieces = append(s.pieces, piece{id: pieceID{src: k.NodeID()}, after: s.pieces[len(s.pieces)-1].id, node: k.NodeID(), first: home, home: home})
	}
	return s
}

func (s *strip) clone() *strip { return &strip{slices.Clone(s.pieces)} }

// divide cuts piece i in two before its element k.
func (s *strip) divide(i, k int) {
	p := s.pieces[i]
	if k <= 0 || k >= len(p.text) {
		return
	}
	right := p
	right.id.n += k
	right.after = p.id
	right.after.n += k - 1
	right.text = p.text[k:]
	p.text = p.text[:k:k]
	s.pieces[i] = p
	s.pieces = slices.Insert(s.pieces, i+1, right)
}

func (s *strip) cut(i int, c pieceCut) {
	s.pieces[i].cuts = append(slices.Clip(s.pieces[i].cuts), c)
}

// lift marks the cuts of piece i that which picks as undone by by, and reports
// whether there were any.
func (s *strip) lift(i int, by opStamp, which func(pieceCut) bool) bool {
	cuts, any := slices.Clone(s.pieces[i].cuts), false
	for j, c := range cuts {
		if which(c) {
			cuts[j].back = append(slices.Clip(c.back), by)
			any = true
		}
	}
	s.pieces[i].cuts = cuts
	return any
}

func (s *strip) move(i int, by opStamp, to string) {
	s.pieces[i].shut = s.pieces[i].opens != ""
	s.pieces[i].moves = append(slices.Clip(s.pieces[i].moves), pieceMove{by, s.pieces[i].home, to})
	s.pieces[i].home = to
}

// opening is the index of the marker home starts at for v, or -1 when v's owner
// knew no such leaf.
func (s *strip) opening(home string, v opView) int {
	return slices.IndexFunc(s.pieces, func(p piece) bool { return p.opens == home && v(p.made) && p.where(v) == home })
}

// start is the index of the marker home starts at now, or -1.
func (s *strip) start(home string) int {
	return slices.IndexFunc(s.pieces, func(p piece) bool { return p.starts() && p.opens == home })
}

// fresh is a piece to put at g that its writer, v's owner, saw going into home.
// Since then it has gone where its neighbour went.
func (s *strip) fresh(id pieceID, g gap, home string, v opView) piece {
	next := &s.pieces[g.behind]
	p := piece{id: id, made: id.by, first: home, home: next.home}
	at := next.first
	for _, m := range next.moves {
		if v(m.by) && at == m.from {
			at = m.to
			continue
		}
		p.moves = append(p.moves, m)
	}
	return p
}

// gap is a place between two elements: at is the index in the strip that
// something put there gets, and behind the index of the element (or the marker)
// it goes behind.
type gap struct{ behind, at int }

// place finds the gap at offset off of home as v's owner saw it. A place past
// the end is the end. What others put in the same gap, unknown to v's owner,
// stays ahead when its stamp is lower than self, so of two writers at one spot
// the text of each stays in one piece.
func (s *strip) place(home string, off int, v opView, self opStamp) (gap, bool) {
	behind := s.opening(home, v)
	if behind < 0 {
		return gap{}, false
	}
	for i := 0; i < len(s.pieces) && off > 0; i++ {
		if !s.pieces[i].seenIn(home, v) {
			continue
		}
		s.divide(i, off)
		off -= s.pieces[i].size()
		behind = i
	}
	at := behind + 1
	behindID := s.pieces[behind].last()
	for ; at < len(s.pieces); at++ {
		p := &s.pieces[at]
		if p.starts() || p.opens == "" && v(p.made) || !p.made.before(self) {
			break
		}
		ours := p.after == behindID
		for j := behind + 1; j < at && !ours; j++ {
			ours = s.pieces[j].holds(p.after)
		}
		if !ours {
			break
		}
	}
	return gap{behind, at}, true
}

// put adds p at g. When p's writer took that very thing out of the same gap, as
// when they undo an edit, it is put back rather than written
// anew: so it is still what earlier ops, and other undos, are about. Anything else
// goes behind what its writer took out there last, which it most likely replaces.
func (s *strip) put(g gap, p piece, v opView) {
	var was []int
	var by, own opStamp
	ownAt, bare := 0, true
	for i := g.behind + 1; i < len(s.pieces) && p.live(); i++ {
		q := &s.pieces[i]
		if q.seenIn(p.first, v) && !q.cutBy(p.made) {
			break
		}
		if q.home != p.home {
			continue // another leaf's, which may lie between two pieces of this one
		}
		for _, c := range q.cuts {
			if len(c.back) > 0 || c.leaf != "" || c.by.author != p.made.author || c.by != p.made && !v(c.by) {
				continue
			}
			if c.by != p.made && by.before(c.by) {
				if run := s.same(i, c.by, p, v); run != nil {
					was, by = run, c.by
				}
			}
			if bare && !c.by.before(own) {
				own, ownAt = c.by, i+1
			}
		}
		bare = bare && (q.size() == 0 || !q.live())
	}
	if was != nil {
		for _, i := range was {
			s.lift(i, p.made, func(c pieceCut) bool { return c.leaf == "" && v(c.by) })
		}
		return
	}
	g.at = max(g.at, ownAt)
	p.after = s.pieces[g.behind].last()
	s.pieces = slices.Insert(s.pieces, g.at, p)
}

// mark makes leaf home start at g, where it started before when the split undoes a
// join, and returns the index of the marker.
func (s *strip) mark(g gap, home string, by opStamp) int {
	at := g.at
	for i := g.behind + 1; i < len(s.pieces); i++ {
		p := &s.pieces[i]
		if p.home != s.pieces[g.behind].home {
			continue
		}
		if p.opens == home {
			at = i
		}
		if p.opens == home || p.size() > 0 && p.live() {
			break
		}
	}
	s.pieces = slices.Insert(s.pieces, at, piece{id: pieceID{by: by, src: "^" + home}, after: s.pieces[g.behind].last(), opens: home, made: by, first: home, home: home})
	return at
}

// same returns the pieces from i on that by has taken out, if they are just what p
// holds.
func (s *strip) same(i int, by opStamp, p piece, v opView) []int {
	var run []int
	rest := p.text
	for ; i < len(s.pieces); i++ {
		q := &s.pieces[i]
		if !q.cutBy(by) {
			if q.seenIn(p.first, v) && !q.cutBy(p.made) {
				return nil
			}
			continue // it was gone before, has come since, or is another leaf's
		}
		if q.home != p.home {
			return nil
		}
		if slices.ContainsFunc(q.cuts, func(c pieceCut) bool { return c.leaf != "" && len(c.back) == 0 }) {
			return nil
		}
		if !v(q.made) || q.size() == 0 {
			continue // somebody typed it into the text that was taken out
		}
		run = append(run, i)
		if p.node != "" {
			// A child must stand once it is put back.
			if q.node == p.node && !slices.ContainsFunc(q.cuts, func(c pieceCut) bool { return len(c.back) == 0 && !v(c.by) }) {
				return run
			}
			return nil
		}
		if len(q.text) > len(rest) || !slices.Equal(q.text, rest[:len(q.text)]) {
			return nil
		}
		if rest = rest[len(q.text):]; len(rest) == 0 {
			return run
		}
	}
	return nil
}

// buried reports whether g lies strictly inside text that one op, unknown to v's
// owner, has deleted, and names the op. Deletion wins over what was typed into
// the text it took.
func (s *strip) buried(home string, g gap, v opView) (opStamp, bool) {
	left := &s.pieces[g.behind]
	if left.size() == 0 {
		return opStamp{}, false
	}
	for i := g.behind + 1; i < len(s.pieces); i++ {
		right := &s.pieces[i]
		if !right.seenIn(home, v) {
			continue
		}
		for _, c := range left.cuts {
			if c.leaf == "" && len(c.back) == 0 && right.cutBy(c.by) {
				return c.by, true
			}
		}
		break
	}
	return opStamp{}, false
}

// seenRange cuts the strip at the ends of [a,b) of home as v's owner saw it, and
// returns the indexes of the pieces in it.
func (s *strip) seenRange(home string, a, b int, v opView) []int {
	var out []int
	at := 0
	for i := 0; i < len(s.pieces) && at < b; i++ {
		if !s.pieces[i].seenIn(home, v) {
			continue
		}
		if at < a {
			s.divide(i, a-at)
		}
		s.divide(i, b-at)
		if at >= a {
			out = append(out, i)
		}
		at += s.pieces[i].size()
	}
	return out
}

// textOf is what home holds now.
func (s *strip) textOf(home string) string {
	var out []rune
	for i := range s.pieces {
		if p := &s.pieces[i]; p.live() && p.home == home {
			out = append(out, p.text...)
		}
	}
	return string(out)
}

// liveBefore counts what stands in home now ahead of index at.
func (s *strip) liveBefore(home string, at int) int {
	n := 0
	for i := range at {
		if p := &s.pieces[i]; p.live() && p.home == home {
			n += p.size()
		}
	}
	return n
}

// kids are the children that home has now, in order.
func (s *strip) kids(home string) []string {
	var out []string
	for i := range s.pieces {
		if p := &s.pieces[i]; p.node != "" && p.live() && p.home == home {
			out = append(out, p.node)
		}
	}
	return out
}

// taken is the index of the first piece that by took out, or -1.
func (s *strip) taken(by opStamp) int {
	return slices.IndexFunc(s.pieces, func(p piece) bool { return p.cutBy(by) })
}

// liveKid is the index of the piece for the child id that home has now, or -1.
func (s *strip) liveKid(home, id string) int {
	return slices.IndexFunc(s.pieces, func(p piece) bool { return p.node == id && p.home == home && p.live() })
}

// sinceKid is the op that put the child id of home where it is.
func (s *strip) sinceKid(home, id string) opStamp {
	if i := s.liveKid(home, id); i >= 0 {
		return s.pieces[i].since()
	}
	return opStamp{}
}

// behind is the gap right behind the child id of home.
func (s *strip) behind(home, id string) gap {
	at := s.liveKid(home, id)
	return gap{at, at + 1}
}

// end is the gap behind all that home has.
func (s *strip) end(home string) gap {
	at := len(s.pieces) - 1
	for at > 0 && s.pieces[at].home != home {
		at--
	}
	return gap{at, at + 1}
}
