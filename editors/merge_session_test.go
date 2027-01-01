package editors

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
)

// coNet is a coSim whose people come and go. There is a line between each two, which
// keeps its order and drops what is sent while one of them is away. They ask each
// other for what is missing, as a host's transport does: a hello says what somebody
// has, and is answered with the ops they lack, or with a snapshot when they have
// opened another text.
type coNet struct {
	*coSim
	lines   [][][]coNote // lines[from][to]
	away    []bool
	joining []bool // has opened the file, and has no snapshot yet
	people  int
	saved   string
	store   Review   // what everybody is told to show
	told    []uint64 // the latest review each has heard of
	shown   []Review // and what was in it
	careful bool     // nobody leaves with what others do not have
	reviews int
}

type coNote struct {
	ops    [][]byte
	hello  bool
	vv     map[string]uint64
	origin uint64
	snap   []byte
	review *Review
	saved  *string
	epoch  uint64 // which save, or which review
}

func newCoNet(seed uint64, n int) *coNet {
	s := &coNet{coSim: newCoSim(seed, n, coSource, false), away: make([]bool, n), joining: make([]bool, n), told: make([]uint64, n), shown: make([]Review, n), people: n}
	for i, p := range s.peers {
		s.lines = append(s.lines, make([][]coNote, n))
		s.wire(i, p)
	}
	s.saved = s.peers[0].ed.Source()
	if seed%4 == 0 { // the first two are one person at two windows
		s.peers[0].log.SetReplica("a~1")
		s.peers[1].log.SetReplica("a~2")
		s.peers[1].ed.Author = "a"
	}
	return s
}

func (s *coNet) wire(i int, p *coPeer) {
	p.ed.MarkSavedAs(p.ed.Source())
	p.log.OnRemote(func(op Op) {
		data, err := MarshalOp(op)
		if err != nil {
			s.failf("marshal: %v", err)
		}
		s.tell(i, coNote{ops: [][]byte{data}})
	})
}

// tell sends a note to everybody who is there.
func (s *coNet) tell(from int, m coNote) {
	for to := range s.peers {
		s.send(from, to, m)
	}
}

func (s *coNet) send(from, to int, m coNote) {
	if from != to && !s.away[from] && !s.away[to] {
		s.lines[from][to] = append(s.lines[from][to], m)
	}
}

func (s *coNet) hello(i int) {
	l := s.peers[i].log
	s.tell(i, coNote{hello: true, vv: l.VersionVector(), origin: l.Origin()})
}

// carry delivers the next note of a line, if there is one.
func (s *coNet) carry(from, to int) bool {
	q := s.lines[from][to]
	if len(q) == 0 {
		return false
	}
	m := q[0]
	s.lines[from][to] = q[1:]
	s.as(to, func(p *coPeer) {
		switch {
		case m.hello:
			switch {
			case s.joining[to]:
			case m.origin != p.log.Origin():
				snap, err := p.ed.DocSnapshot()
				if err != nil {
					s.failf("snapshot: %v", err)
				}
				s.send(to, from, coNote{snap: snap})
			default:
				var ops [][]byte
				for _, op := range p.log.Missing(m.vv) {
					d, err := MarshalOp(op)
					if err != nil {
						s.failf("marshal: %v", err)
					}
					ops = append(ops, d)
				}
				if len(ops) > 0 {
					s.send(to, from, coNote{ops: ops})
				}
				if !p.log.Covers(m.vv) {
					s.send(to, from, coNote{hello: true, vv: p.log.VersionVector(), origin: p.log.Origin()})
				}
			}
		case m.snap != nil:
			if err := p.ed.AdoptSnapshot(m.snap, MarkdownFlavor{}.EmbedFactory); err != nil {
				s.failf("%s adopts: %v", p.ed.Author, err)
			}
			s.trace = append(s.trace, p.ed.Author+" has joined")
			s.joining[to] = false
			s.hello(to)
		case m.review != nil && m.epoch < s.told[to]: // an older one
		case m.review != nil:
			// As a host does: what was changed here since the last one stays.
			want, _ := RebaseReview(s.shown[to], p.ed.SavePoint().Review, *m.review)
			s.told[to], s.shown[to] = m.epoch, *m.review
			s.trace = append(s.trace, p.ed.Author+" is told of the review")
			p.ed.SyncReview(want)
		case m.saved != nil:
			p.ed.MarkSavedAs(*m.saved)
			p.log.AdoptEpoch(m.epoch)
		default:
			var ops []Op
			for _, d := range m.ops {
				op, err := UnmarshalOp(d, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
				if err != nil {
					s.failf("unmarshal: %v", err)
					return
				}
				ops = append(ops, op)
			}
			p.log.Converge(ops)
		}
	})
	return true
}

func (s *coNet) some(most int) {
	for range s.rng.IntN(most + 1) {
		s.carry(s.rng.IntN(len(s.peers)), s.rng.IntN(len(s.peers)))
	}
}

func (s *coNet) event() {
	i := s.rng.IntN(len(s.peers))
	p := s.peers[i]
	switch s.rng.IntN(5) {
	case 0: // a save, with whatever is on its way
		if s.away[i] || s.joining[i] {
			return
		}
		s.trace = append(s.trace, p.ed.Author+" saves")
		s.saved = p.ed.Source()
		p.ed.MarkSavedAs(s.saved)
		saved := s.saved
		s.tell(i, coNote{saved: &saved, epoch: p.log.BeginNewEpoch()})
	case 1, 2: // the line drops, or is back
		s.away[i] = !s.away[i]
		s.trace = append(s.trace, fmt.Sprintf("%s is away: %t", p.ed.Author, s.away[i]))
		if s.away[i] {
			for j := range s.peers {
				s.lines[i][j], s.lines[j][i] = nil, nil
			}
			return
		}
		s.hello(i)
	case 3: // somebody closes the page, and somebody else opens the file as it is saved
		if s.away[i] || len(s.peers) < 3 && s.joining[1-i] {
			return
		}
		if !slices.ContainsFunc(s.others(i), func(j int) bool { return !s.joining[j] && !s.away[j] }) {
			return // nobody would be there who has the document
		}
		if s.careful {
			for j := range s.peers {
				s.away[j] = false
			}
			s.quiet()
		}
		for j := range s.peers {
			s.lines[i][j], s.lines[j][i] = nil, nil
		}
		p.ed.Close()
		s.people++
		s.trace = append(s.trace, fmt.Sprintf("%s goes, %c opens %q", p.ed.Author, 'a'+s.people-1, s.saved))
		p = &coPeer{ed: NewEditorFromSource("co", s.saved, MarkdownFlavor{})}
		p.ed.Author = string(rune('a' + s.people - 1))
		p.word = strings.ToUpper(p.ed.Author)
		p.log = NewMergeOpLog(p.ed.Doc)
		p.ed.OpLog = p.log
		s.peers[i], s.told[i], s.shown[i] = p, uint64(s.reviews), s.store
		s.wire(i, p)
		s.joining[i] = p.log.Origin() != s.origin(i)
		s.hello(i)
	case 4: // somebody who is not here suggests something on the saved text
		o := NewEditorFromSource("o", s.saved, MarkdownFlavor{})
		o.LoadReview(s.store)
		o.Author, o.Suggesting = "z", true
		runs := coRuns(o)
		if len(runs) > 0 {
			s.reviews++
			l := runs[s.rng.IntN(len(runs))]
			o.InsertText(Position{NodeID: l.NodeID(), Offset: s.rng.IntN(l.RuneCount() + 1)}, fmt.Sprintf("(%d)", s.reviews))
		}
		s.store = o.SavePoint().Review
		o.Close()
		r := s.store
		s.trace = append(s.trace, fmt.Sprintf("a review: %d suggestions", len(r.Suggestions)))
		for from, to := range s.rng.Perm(len(s.peers)) {
			s.send(from, to, coNote{review: &r, epoch: uint64(s.reviews)})
		}
	}
}

func (s *coNet) others(i int) (out []int) {
	for j := range s.peers {
		if j != i {
			out = append(out, j)
		}
	}
	return out
}

func (s *coNet) origin(but int) uint64 {
	for _, j := range s.others(but) {
		if !s.joining[j] {
			return s.peers[j].log.Origin()
		}
	}
	return 0
}

// end lets everybody back in and delivers everything.
func (s *coNet) end() {
	for i := range s.away {
		s.away[i] = false
	}
	s.quiet()
	here := map[string]bool{}
	for _, p := range s.peers {
		here[p.ed.Author], here[p.log.replica] = true, true
	}
	for _, p := range s.peers {
		// Somebody left before all they wrote was with others: what came of the rest
		// waits for good.
		p.log.held = slices.DeleteFunc(p.log.held, func(op Op) bool {
			return !here[strings.TrimSuffix(op.Author(), reviewer)]
		})
	}
	s.agree()
}

// quiet delivers everything between those who are there, and what they lack.
func (s *coNet) quiet() {
	for range 4 {
		for i := range s.peers {
			s.hello(i)
		}
		for busy := true; busy; {
			busy = false
			for from := range s.peers {
				for to := range s.peers {
					for s.carry(from, to) {
						busy = true
					}
				}
			}
		}
	}
}

// People save, lose their line, leave and join while others write, and somebody
// changes the review now and then. In the end all have the same.
func TestCoEditSavesJoinsReconnects(t *testing.T) {
	for n := 2; n <= 3; n++ {
		for seed := range coSeeds(t) {
			s := newCoNet(seed, n)
			gestures := coGestures
			if seed%3 == 1 {
				gestures = []string{"type", "type", "type", "delete", "bold", "enter", "join", "undo", "redo"}
			}
			for range 15 + s.rng.IntN(shortCount(40, coEditActionsShort)) {
				if s.rng.IntN(5) == 0 {
					s.event()
				} else if i := s.rng.IntN(n); !s.joining[i] {
					s.act(i, gestures[s.rng.IntN(len(gestures))], func() { s.some(2) })
				}
				s.some(6)
			}
			s.end()
			s.report(t, seed)
		}
	}
}

// The same with nothing taken out: every word stands there once in the end, and so
// does every suggestion everybody was told of.
func TestCoEditSavesLoseNothing(t *testing.T) {
	for seed := range coSeeds(t) {
		s := newCoNet(seed, 3)
		s.careful = true
		words := map[string]bool{}
		for range 15 + s.rng.IntN(shortCount(30, coEditSavesLoseNothingShort)) {
			if s.rng.IntN(5) == 0 {
				s.event()
			} else if i := s.rng.IntN(3); !s.joining[i] {
				if w := s.act(i, []string{"type", "type", "type", "bold", "enter", "link"}[s.rng.IntN(6)], nil); w != "" {
					words[w] = true
				}
			}
			s.some(6)
		}
		s.end()
		text := coText(s.peers[0].ed.Doc)
		for _, w := range slices.Sorted(maps.Keys(words)) {
			if n := strings.Count(text, w); n > 1 {
				s.failf("%q is there %d times: %q", w, n, text)
			}
		}
		letters := 0
		for _, w := range slices.Sorted(maps.Keys(words)) {
			letters += len(w)
		}
		s.trace = append(s.trace, fmt.Sprint(slices.Sorted(maps.Keys(words))))
		if n := len(typedLetters(text)); n < letters {
			s.failf("%d letters were typed, %d are there: %q", letters, n, text)
		}
		for i := range s.reviews {
			if n := strings.Count(text, fmt.Sprintf("(%d)", i+1)); n > 1 {
				s.failf("suggestion %d is there %d times: %q", i+1, n, text)
			}
		}
		s.report(t, seed)
	}
}

// typedLetters are the runes of text that coSim.act types: coSource has none.
func typedLetters(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r == 'z' || r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, text)
}
