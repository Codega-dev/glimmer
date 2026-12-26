package editors

import (
	"maps"
	"math"
	"slices"
)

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
// their order. The array of a shared strip is never written to: own comes first.
type strip struct {
	pieces []piece
	shared bool // a copy has the same array
}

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
	tail  bool   // it was cut off what it is behind
	shut  bool   // the leaf was joined to the one before it, and the marker marks nothing
	made  opStamp
	with  opStamp // an op unknown to made's writer that p is here for: without it they do not see p
	ghost bool    // p is not here and never was, but its writer thinks so
	saved bool    // nobody put the child here: what it was in is gone, and it had to stand somewhere (stepIn)
	cuts  []pieceCut
	first string // the leaf it was in at first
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
//
// but is set for a move that came to nothing, by the ops that stood in its way: who
// knows of by and of none of those has it all the same (joinRuns). with is set for one
// that came about only because of that op, unknown to by's writer.
type pieceMove struct {
	by       opStamp
	from, to string
	but      []opStamp
	with     opStamp
}

// takes reports whether the move takes a piece out of leaf at for v's owner.
func (m *pieceMove) takes(at string, v opView) bool {
	return at == m.from && v(m.by) && v(m.with) && !slices.ContainsFunc(m.but, v)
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

// known reports whether v's owner knows of p.
func (p *piece) known(v opView) bool { return v(p.made) && v(p.with) }

// placed reports whether v's owner knows that p is where it is.
func (p *piece) placed(v opView) bool { return v(p.since()) && v(p.with) && p.where(v) == p.home }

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
	if p.size() == 0 || !p.known(v) {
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
	for i := range p.moves {
		if m := &p.moves[i]; m.takes(at, v) {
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
	return &strip{pieces: []piece{{id: pieceID{by: by, src: "^" + home}, opens: home, made: by, first: home, home: home}}}
}

func newTextStrip(home, text string, by opStamp) *strip {
	s := newStrip(home, by)
	if text != "" {
		s.pieces = append(s.pieces, piece{id: pieceID{by: by, src: home}, after: s.pieces[0].id, text: []rune(text), made: by, first: home, home: home})
	}
	return s
}

func newKidStrip(home string, kids []Node, by opStamp) *strip {
	s := newStrip(home, by)
	for _, k := range kids {
		s.pieces = append(s.pieces, piece{id: pieceID{by: by, src: k.NodeID()}, after: s.pieces[len(s.pieces)-1].id, node: k.NodeID(), made: by, first: home, home: home})
	}
	return s
}

// clone is a copy that costs nothing until one of the two is written to.
func (s *strip) clone() *strip {
	s.shared = true
	return &strip{pieces: s.pieces, shared: true}
}

// own makes the array of s its own, before a write.
func (s *strip) own() {
	if s.shared {
		s.pieces, s.shared = slices.Clone(s.pieces), false
	}
}

func (s *strip) insert(at int, p ...piece) {
	s.own()
	s.pieces = slices.Insert(s.pieces, at, p...)
}

// divide cuts piece i in two before its element k.
func (s *strip) divide(i, k int) {
	p := s.pieces[i]
	if k <= 0 || k >= len(p.text) {
		return
	}
	s.own()
	right := p
	right.id.n += k
	right.after = p.id
	right.after.n += k - 1
	right.text = p.text[k:]
	p.text = p.text[:k:k]
	s.pieces[i] = p
	s.insert(i+1, right)
}

func (s *strip) cut(i int, c pieceCut) {
	s.own()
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
	if any {
		s.own()
		s.pieces[i].cuts = cuts
	}
	return any
}

func (s *strip) move(i int, by opStamp, to string) {
	s.own()
	p := &s.pieces[i]
	p.shut = p.opens != ""
	p.moves = append(slices.Clip(p.moves), pieceMove{by: by, from: p.home, to: to})
	p.home = to
}

// recall makes everybody who knows of by and sees piece i in leaf or paragraph from see
// it in to. by moved what it saw in from, and others, unknown to it, had put the piece
// elsewhere, where it stays.
func (s *strip) recall(i int, by opStamp, from, to string, but []opStamp) {
	p := &s.pieces[i]
	if p.first != from && !slices.ContainsFunc(p.moves, func(m pieceMove) bool { return m.to == from }) {
		return
	}
	s.own()
	p = &s.pieces[i]
	p.moves = append(slices.Clip(p.moves), pieceMove{by: by, from: from, to: to, but: but})
}

// carry gives leaf or paragraph to what stands in home from index at on, and lets by,
// who saw all that in from, see it there. What lies ahead of at may have been in other
// leaves on its way to home: who does not know that it left one of those saw by cut that
// one, and so what they see in it from at on is in to for them as well. What by saw in
// that leaf (v is what by knew) lay outside of its cut, and stays.
func (s *strip) carry(at int, by opStamp, home, from, to string, v opView) {
	left := map[string][]opStamp{} // the ops that took what is ahead of at out of a leaf
	for i := at - 1; i >= 0; i-- {
		if p := &s.pieces[i]; p.home == home && p.opens != to {
			for _, m := range p.moves {
				if m.from != from && m.from != home && m.from != to {
					left[m.from] = append(left[m.from], m.by)
				}
			}
			break
		}
	}
	leaves := slices.Sorted(maps.Keys(left))
	for i := at; i < len(s.pieces); i++ {
		mine := s.pieces[i].home == home
		if mine {
			s.move(i, by, to)
		}
		// The place where to started before goes along too.
		if !mine || home != from {
			s.recall(i, by, from, to, nil)
		}
		for _, leaf := range leaves {
			if p := &s.pieces[i]; p.known(v) && p.where(v) == leaf {
				continue
			}
			s.recall(i, by, leaf, to, left[leaf])
		}
	}
}

// follow makes those who know of by, which has just moved pieces to home, see them in
// into, which is where its writer saw what stood there, until they know of what took
// that to home.
func (s *strip) follow(by opStamp, home, into string, v opView) {
	last := -1
	for i := range s.pieces {
		if p := &s.pieces[i]; p.home == home && len(p.moves) > 0 && p.moves[len(p.moves)-1].by == by {
			break
		}
		if p := &s.pieces[i]; p.home == home {
			last = i
		}
	}
	if last < 0 || home == into {
		return
	}
	s.own()
	for i := last + 1; i < len(s.pieces); i++ {
		p := &s.pieces[i]
		n := len(p.moves) - 1
		if p.home != home || n < 0 || p.moves[n].by != by {
			continue
		}
		p.moves = slices.Clone(p.moves)
		p.moves[n].to = into
		on := into
		for _, u := range s.pieces[last].moves {
			if !v(u.by) && u.from == on && len(u.but) == 0 {
				p.moves, on = append(p.moves, u), u.to
			}
		}
		if on != home {
			p.moves[n].to = home
			p.moves = p.moves[:n+1]
		}
	}
}

// opening is the index of the marker home starts at for v, or -1 when v's owner
// knew no such leaf.
func (s *strip) opening(home string, v opView) int {
	for i := range s.pieces {
		if p := &s.pieces[i]; p.opens == home && p.known(v) && p.where(v) == home {
			return i
		}
	}
	return -1
}

// start is the index of the marker home starts at now, or -1.
func (s *strip) start(home string) int {
	for i := range s.pieces {
		if p := &s.pieces[i]; p.opens == home && p.starts() {
			return i
		}
	}
	return -1
}

// fresh is a piece to put at g. It has the history of its neighbour, as if it had
// always been part of that: so all who know of it, and they know what its writer knew,
// see it where they see the neighbour.
func (s *strip) fresh(id pieceID, g gap) piece {
	next := &s.pieces[g.behind]
	return piece{id: id, made: id.by, first: next.first, moves: slices.Clip(next.moves), home: next.home}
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
	// A block that has taken the place of another has what follows that one behind it.
	from, own := behind, func(c pieceCut) bool { return c.by.author == self.author && v(c.by) && len(c.back) == 0 }
	for s.pieces[behind].node != "" && from > 0 && slices.ContainsFunc(s.pieces[from-1].cuts, own) {
		from--
	}
	at := s.past(behind, v)
	for ; at < len(s.pieces); at++ {
		p := &s.pieces[at]
		if p.starts() || p.opens == "" && p.known(v) || !p.made.before(self) {
			break
		}
		ours := p.after == s.pieces[behind].last()
		for j := from; j < at && !ours; j++ {
			ours = (j > behind || j < behind && p.tail) && s.pieces[j].holds(p.after)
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
// takes the very place of what its writer took out there last, which it most likely
// replaces, ahead of what others have put behind that.
func (s *strip) put(g gap, p piece, v opView) {
	if own := s.restore(g, p, v); own >= g.at {
		g = gap{own, own + 1}
	} else if own == restored {
		return
	}
	s.seat(g, p)
}

// seat adds p at g.
func (s *strip) seat(g gap, p piece) {
	p.after = s.pieces[g.behind].last()
	s.insert(g.at, p)
}

// seatTail is seat for p, just cut off what g is behind. What was cut off that before is
// behind p now.
func (s *strip) seatTail(g gap, p piece) {
	p.tail = true
	s.seat(g, p)
	id := s.pieces[g.behind].last()
	for i := g.at + 1; i < len(s.pieces); i++ {
		if q := &s.pieces[i]; q.tail && q.after == id {
			q.after = p.id
		}
	}
}

// past is where the pieces behind child piece i begin, not counting those, unknown to
// v's owner, that others have put in the place of that child.
func (s *strip) past(i int, v opView) int {
	q, at := &s.pieces[i], i+1
	if q.node == "" {
		return at
	}
	var took []int
	for j := at; j < len(s.pieces); j++ {
		p := &s.pieces[j]
		if p.node == "" {
			break
		}
		since := slices.ContainsFunc(q.cuts, func(c pieceCut) bool { return c.by.author == p.made.author && c.by.before(p.made) })
		if !p.known(v) && (since && s.instead(p, q.node) || slices.ContainsFunc(took, func(k int) bool { return s.pieces[k].holds(p.after) })) {
			took, at = append(took, j), j+1
		} else if p.live() {
			break
		}
	}
	return at
}

// instead reports whether p was put where child id had been.
func (s *strip) instead(p *piece, id string) bool {
	return id != "" && slices.ContainsFunc(s.pieces, func(q piece) bool { return q.node == id && q.last() == p.after })
}

// haunt makes by's writer, who wrote child id at g, see it there: it has gone
// elsewhere, because of an op they do not know.
func (s *strip) haunt(g gap, id string, by, because opStamp) {
	if because == (opStamp{}) {
		return
	}
	p := s.fresh(pieceID{by: by, src: id}, g)
	p.node, p.ghost, p.cuts = id, true, []pieceCut{{by: because}}
	s.seat(g, p)
}

// lay ends the haunting of child id by op by, which is to put it in after all.
func (s *strip) lay(id string, by opStamp) {
	for i := range s.pieces {
		if p := &s.pieces[i]; p.ghost && p.node == id && p.made == by {
			s.own()
			s.pieces[i].with = opStamp{math.MaxUint64, ""} // nobody sees it
		}
	}
}

const (
	nothingOwn = -1
	restored   = -2
)

// restore puts p back where put says so, and returns restored. Else it returns the
// index of the last piece that p's writer took out of the gap last, or nothingOwn.
func (s *strip) restore(g gap, p piece, v opView) int {
	var was []int
	var by, own opStamp
	ownAt, seen := nothingOwn, p.where(v)
	for i := g.behind + 1; i < len(s.pieces) && p.live(); i++ {
		q := &s.pieces[i]
		if q.seenIn(seen, v) && !q.cutBy(p.made) {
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
			if !c.by.before(own) {
				own, ownAt = c.by, i
			}
		}
	}
	if was != nil {
		for _, i := range was {
			s.lift(i, p.made, func(c pieceCut) bool { return c.leaf == "" && v(c.by) })
		}
		return restored
	}
	return ownAt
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
	s.insert(at, piece{id: pieceID{by: by, src: "^" + home}, after: s.pieces[g.behind].last(), opens: home, made: by, first: home, home: home})
	return at
}

// same returns the pieces from i on that by has taken out, if they are just what p
// holds, and all there is of that: who types the first letter of a word they have
// deleted does not undo that.
func (s *strip) same(i int, by opStamp, p piece, v opView) []int {
	var run []int
	rest, seen := p.text, p.where(v)
	part := func(q *piece) bool {
		return p.node == "" && q.size() > 0 && q.home == p.home && q.cutBy(by) && v(q.made)
	}
	for j := range i {
		if part(&s.pieces[j]) {
			return nil
		}
	}
	for ; i < len(s.pieces); i++ {
		q := &s.pieces[i]
		if !q.cutBy(by) {
			if q.seenIn(seen, v) && !q.cutBy(p.made) {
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
			for j := i + 1; j < len(s.pieces); j++ {
				if part(&s.pieces[j]) {
					return nil
				}
			}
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
	for i := range s.pieces {
		if s.pieces[i].cutBy(by) {
			return i
		}
	}
	return -1
}

// liveKid is the index of the piece for the child id that home has now, or -1.
func (s *strip) liveKid(home, id string) int {
	for i := range s.pieces {
		if p := &s.pieces[i]; p.node == id && p.home == home && p.live() {
			return i
		}
	}
	return -1
}

// placed reports whether v's owner knows that the child id of home is where it is.
func (s *strip) placed(home, id string, v opView) bool {
	i := s.liveKid(home, id)
	return i < 0 || s.pieces[i].placed(v)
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
