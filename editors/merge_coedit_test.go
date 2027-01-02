package editors

import (
	"encoding/json"
	"fmt"
	"iter"
	"math/rand/v2"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/clock"
)

// coPeer is one person at one editor. clock is their Lamport counter: a real
// peer is a process of its own, and one counter for all would order stamps by the
// wall clock, which no two machines agree on.
type coPeer struct {
	ed    *Editor
	log   *MergeOpLog
	clock uint64
	out   [][]byte   // made here, not at the relay yet
	at    int        // how much of the relay's order has arrived
	from  [][][]byte // without a relay: what each other peer has sent, unread
	words int
	word  string // what the words typed here begin with
}

// coSim is a document several people edit at once, with a transport that takes
// its time.
type coSim struct {
	peers []*coPeer
	rng   *rand.Rand
	relay []coMsg // the relay's one order
	mesh  bool    // no relay: only what one peer sends another stays in order
	trace []string
	fail  string
	sent  [][]byte // every op, as sent
	again bool     // the transport repeats itself now and then
}

type coMsg struct {
	by   int
	data []byte
}

const coSource = "hello brave new world\n\nsecond para here with **some bold** in it\n\n* one item\n* two items\n\nthe last words"

// parsedSource returns the parsed document for src, built once per test
// binary and cloned for each peer. The cached node is never mutated: peers
// receive Clone() copies.
var parsedSource = sync.OnceValue(func() func(string) Node {
	cache := map[string]Node{}
	return func(src string) Node {
		if doc, ok := cache[src]; ok {
			return doc
		}
		doc := MarkdownFlavor{}.Parse(src)
		cache[src] = doc
		return doc
	}
})()

func newCoSim(seed uint64, n int, src string, mesh bool) *coSim {
	s := &coSim{rng: rand.New(rand.NewPCG(seed, 7)), mesh: mesh}
	base := parsedSource(src)
	for i := range n {
		p := &coPeer{clock: uint64(10 * i), from: make([][][]byte, n)}
		p.ed = NewEditor("co", MarkdownFlavor{})
		p.ed.Doc = base.Clone()
		p.ed.Author = string(rune('a' + i))
		p.word = strings.ToUpper(p.ed.Author)
		p.log = NewMergeOpLog(p.ed.Doc)
		p.ed.OpLog = p.log
		p.log.OnRemote(func(op Op) {
			data, err := MarshalOp(op)
			if err != nil {
				s.failf("marshal: %v", err)
				return
			}
			s.sent = append(s.sent, data)
			if testing.Verbose() {
				s.trace = append(s.trace, fmt.Sprintf("    %.300s\n      %q", data, p.ed.Source()))
			}
			if mesh {
				for j := range s.peers {
					if j != i {
						s.peers[j].from[i] = append(s.peers[j].from[i], data)
					}
				}
				return
			}
			p.out = append(p.out, data)
		})
		s.peers = append(s.peers, p)
	}
	return s
}

func (s *coSim) close() {
	for _, p := range s.peers {
		p.ed.Close()
	}
}

func (s *coSim) failf(f string, a ...any) {
	if s.fail == "" {
		s.fail = fmt.Sprintf(f, a...)
	}
}

// as runs fn on peer i's clock.
func (s *coSim) as(i int, fn func(p *coPeer)) {
	p := s.peers[i]
	atomic.StoreUint64(&lamportCounter, p.clock)
	fn(p)
	p.clock = atomic.LoadUint64(&lamportCounter)
}

func (s *coSim) receive(i int, data []byte) {
	op, err := UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
	if err != nil {
		s.failf("unmarshal: %v", err)
		return
	}
	s.as(i, func(p *coPeer) {
		p.ed.PostRemote(func() { p.log.Receive(op) })
		p.ed.drainRemote()
	})
	s.sound(s.peers[i])
	if s.again && s.rng.IntN(20) == 0 {
		s.again = false
		s.receive(i, s.sent[s.rng.IntN(len(s.sent))])
		s.again = true
	}
}

// step moves one message one hop, and reports whether peer i had any.
func (s *coSim) step(i int) bool {
	p := s.peers[i]
	if s.mesh {
		for _, j := range s.rng.Perm(len(s.peers)) {
			if q := p.from[j]; len(q) > 0 {
				p.from[j] = q[1:]
				s.receive(i, q[0])
				return true
			}
		}
		return false
	}
	if len(p.out) > 0 && s.rng.IntN(2) == 0 {
		s.relay = append(s.relay, coMsg{i, p.out[0]})
		p.out = p.out[1:]
		return true
	}
	for p.at < len(s.relay) {
		m := s.relay[p.at]
		p.at++
		if m.by != i {
			s.receive(i, m.data)
			return true
		}
	}
	if len(p.out) > 0 {
		s.relay = append(s.relay, coMsg{i, p.out[0]})
		p.out = p.out[1:]
		return true
	}
	return false
}

// settle delivers everything.
func (s *coSim) settle() {
	for busy := true; busy; {
		busy = false
		for i := range s.peers {
			for s.step(i) {
				busy = true
			}
		}
	}
}

// coTree is a document with its ids, to compare whole.
func coTree(doc Node) string {
	b, _ := json.Marshal(encodeNode(doc))
	return string(b)
}

// coShape is a document without its ids: what two editors that did the same hold
// alike. An attribute that is nothing is none.
func coShape(doc Node) string {
	var bare func(n Node) map[string]any
	bare = func(n Node) map[string]any {
		attrs := map[string]any{}
		for k, v := range n.Attrs() {
			if v != nil && k != highlightAttr {
				attrs[k] = encodeAttrValue(v)
			}
		}
		for _, m := range suggestMarks(n) {
			attrs[suggestAttr] = m.Kind // the rest is made up anew each time
		}
		for _, k := range suggestAttrs {
			if k != suggestAttr {
				delete(attrs, k)
			}
		}
		kids := []any{}
		for _, k := range n.Children() {
			kids = append(kids, bare(k))
		}
		return map[string]any{"type": n.Type(), "text": n.Text(), "attrs": attrs, "kids": kids}
	}
	b, _ := json.Marshal(bare(doc))
	return string(b)
}

// coText is a document's characters in order, without the breaks between
// paragraphs and the slots of embeds.
func coText(doc Node) string {
	var sb strings.Builder
	for _, l := range LeavesInOrder(doc) {
		if isTextRun(l) {
			sb.WriteString(l.Text())
		}
	}
	return strings.ReplaceAll(sb.String(), "\n", "")
}

// agree checks that everyone holds the same document, each node of it once, and
// that the log's own books are right.
func (s *coSim) agree() {
	for i, p := range s.peers {
		s.sound(p)
		if p.log.refused > 0 {
			s.failf("%s refused %d ops, or could not fold them", p.ed.Author, p.log.refused)
		}
		if n := p.log.Pending(); n > 0 {
			s.failf("%s still waits with %d ops, %d of them for others", p.ed.Author, n, len(p.log.held))
			for _, op := range p.log.held {
				d, _ := MarshalOp(op)
				s.trace = append(s.trace, fmt.Sprintf("held: %s, has %v", d, p.log.vv))
			}
		}
		if i == 0 {
			continue
		}
		if a, b := s.peers[0].ed.Source(), p.ed.Source(); a != b {
			s.failf("a and %s differ:\n  %q\n  %q", p.ed.Author, a, b)
		} else if a, b := coTree(s.peers[0].ed.Doc), coTree(p.ed.Doc); a != b {
			s.failf("a and %s have the same text in different trees:\n  %s\n  %s", p.ed.Author, a, b)
		}
	}
}

// sound checks a log's own books.
func (s *coSim) sound(p *coPeer) {
	seen := map[string]bool{}
	st := p.log.state
	if st == nil {
		st = newMergeState(p.ed.Doc)
	}
	for _, root := range append([]Node{p.ed.Doc}, st.trash...) {
		walkNodes(root, func(n Node) bool {
			if seen[n.NodeID()] {
				s.failf("%s holds node %q twice", p.ed.Author, n.NodeID())
			}
			seen[n.NodeID()] = true
			return true
		})
	}
	walkNodes(p.ed.Doc, func(n Node) bool {
		if k := st.kids[n.NodeID()]; k != nil && !slices.Equal(k.kids(n.NodeID()), nodeIDs(n.Children())) {
			s.failf("%s: the strip of %q lists %v, the node has %v", p.ed.Author, n.NodeID(), k.kids(n.NodeID()), nodeIDs(n.Children()))
		}
		if k := st.text[n.NodeID()]; k != nil && k.textOf(n.NodeID()) != n.Text() {
			s.failf("%s: the strip of %q holds %q, the leaf %q", p.ed.Author, n.NodeID(), k.textOf(n.NodeID()), n.Text())
		}
		return true
	})
}

// coGestures are the edits a person can make, by the calls the keys and the
// toolbar make.
var coGestures = []string{
	"type", "type", "type", "type", "delete", "replace", "wipe", "bold", "mark", "link", "unlink",
	"enter", "enter", "join", "join", "heading", "list", "quote", "code", "table", "checkbox",
	"suggest", "strike", "accept", "reject", "undo", "undo", "undo", "undo", "redo", "redo",
}

// coKeepText are the ones that take no text out and copy none.
var coKeepText = []string{"type", "type", "type", "enter", "join", "heading", "list", "quote"}

func coRuns(e *Editor) []Node {
	return slices.DeleteFunc(LeavesInOrder(e.Doc), func(l Node) bool { return !isTextRun(l) })
}

// coHalfWord is the start of a word that act types, with its end still to come.
var coHalfWord = regexp.MustCompile(`[A-Z]\d*$`)

// wordGap moves off to a place in text that is not inside a word, nor behind the
// half of one that has arrived.
func wordGap(text string, off int) (at int) {
	r := []rune(text)
	defer func() { at -= len(coHalfWord.FindString(string(r[:at]))) }()
	for off < len(r) && off > 0 && r[off-1] != ' ' && r[off] != ' ' {
		off++
	}
	return off
}

// act makes one edit. between, when set, runs after each key of what is typed.
func (s *coSim) act(i int, what string, between func()) (word string) {
	s.as(i, func(p *coPeer) {
		e := p.ed
		runs := coRuns(e)
		if len(runs) == 0 {
			return
		}
		at := func() Position {
			l := runs[s.rng.IntN(len(runs))]
			return Position{NodeID: l.NodeID(), Offset: wordGap(l.Text(), s.rng.IntN(l.RuneCount()+1))}
		}
		a, b := at(), at() // over paragraphs
		leaf := FindNode(e.Doc, a.NodeID)
		in := Range{Anchor: a, Focus: Position{NodeID: a.NodeID, Offset: s.rng.IntN(leaf.RuneCount() + 1)}}
		s.trace = append(s.trace, fmt.Sprintf("%s %s %q %d-%d", e.Author, what, leaf.Text(), in.Anchor.Offset, in.Focus.Offset))
		e.Selection = Range{Anchor: a, Focus: a}
		switch what {
		case "type":
			if between != nil && BlockOf(e.Doc, leaf.NodeID()).RuneCount() == 0 {
				return // others may take an empty paragraph out, and what is new in it
			}
			p.words++
			word = fmt.Sprintf("%s%dz", p.word, p.words)
			for _, c := range word {
				e.InsertText(e.Selection.Focus, string(c))
				if between != nil {
					p.clock = atomic.LoadUint64(&lamportCounter)
					between()
					atomic.StoreUint64(&lamportCounter, p.clock)
					if FindNode(e.Doc, e.Selection.Focus.NodeID) == nil {
						word = "" // somebody took the paragraph away
						return
					}
				}
			}
		case "delete":
			e.DeleteRange(in)
		case "wipe":
			if s.rng.IntN(3) == 0 { // it would leave little to work with
				e.DeleteRange(Range{Anchor: a, Focus: b})
			}
		case "replace":
			e.ReplaceRange(in, "r")
		case "bold":
			e.ApplyMark(in, "bold", s.rng.IntN(3) > 0)
		case "mark":
			e.ApplyMark(Range{Anchor: a, Focus: b}, "italic", true)
		case "link":
			if !in.IsCollapsed() {
				e.SetLink(in, "", "x.md")
			}
		case "unlink":
			e.Unlink(a)
		case "enter":
			e.SplitNode(a)
		case "join":
			e.JoinNodes(a.NodeID)
		case "heading":
			e.ToggleHeader(1 + s.rng.IntN(2))
		case "list":
			e.ToggleListType([]string{"bullet", "ordered"}[s.rng.IntN(2)])
		case "quote":
			e.ToggleBlockquote()
		case "code":
			e.ToggleCodeBlock()
		case "table":
			e.InsertTableBlock()
		case "checkbox":
			e.InsertCheckboxBlock()
		case "suggest", "strike":
			e.Suggesting = true
			if what == "suggest" {
				e.InsertText(a, "s")
			} else {
				e.DeleteRange(in)
			}
			e.Suggesting = false
		case "accept":
			e.AcceptSuggestions(Range{Anchor: a, Focus: b})
		case "reject":
			e.RejectSuggestions(Range{Anchor: a, Focus: b})
		case "undo":
			e.Undo()
		case "redo":
			e.Redo()
		}
	})
	return word
}

// coSeeds are the sessions each test plays: a few by default, as many as
// GLIMMER_COEDIT_SEEDS says for a long run ("3000", or "912-913" for a part).
func coSeeds(t *testing.T) iter.Seq[uint64] {
	first, last := uint64(0), uint64(150)
	found := []uint64{10679, 11865, 16533, 18257, 21270, 30269, 37073, 6485, 8677} // by long runs, and mended
	if testing.Short() {
		// The found seeds always run; only the plain range shrinks.
		last = 4
	}
	if v := os.Getenv("GLIMMER_COEDIT_SEEDS"); v != "" {
		from, to, ranged := strings.Cut(v, "-")
		if !ranged {
			from, to = "0", from
		}
		var err1, err2 error
		first, err1 = strconv.ParseUint(from, 10, 64)
		last, err2 = strconv.ParseUint(to, 10, 64)
		if err1 != nil || err2 != nil {
			t.Fatalf("GLIMMER_COEDIT_SEEDS=%q: want a count or a range", v)
		}
		found = nil
	}
	// A suggestion has the second it was made in. In half of the sessions no two have
	// the same, in the others all have.
	play := func(seed uint64, yield func(uint64) bool) bool {
		var now atomic.Int64
		defer clock.Set(func() time.Time { return time.Unix(1_800_000_000+now.Add(int64(seed/2%2)), 0) })()
		return yield(seed)
	}
	return func(yield func(uint64) bool) {
		for seed := first; seed < last; seed++ {
			if !play(seed, yield) {
				return
			}
		}
		for _, seed := range found {
			if !play(seed, yield) {
				return
			}
		}
	}
}

// report ends a session and fails the test with what happened in it.
func (s *coSim) report(t *testing.T, seed uint64) {
	t.Helper()
	s.close()
	if s.fail != "" {
		t.Fatalf("seed %d: %s\n%s", seed, s.fail, strings.Join(s.trace, "\n"))
	}
}

// Whatever two or three people do at once, undo and redo included, and however
// late and in whatever order it reaches the others, everyone ends with the same
// document. A log that gets all the ops at once ends with it too.
func TestCoEditConverges(t *testing.T) {
	for _, mesh := range []bool{false, true} {
		for n := 2; n <= 3; n++ {
			t.Run(fmt.Sprintf("mesh=%v/%d", mesh, n), func(t *testing.T) {
				for seed := range coSeeds(t) {
					s := newCoSim(seed, n, coSource, mesh)
					base := s.peers[0].ed.Doc.Clone()
					s.again = mesh
					lag := 1 + s.rng.IntN(12)
					some := func() {
						for range s.rng.IntN(lag) {
							s.step(s.rng.IntN(n))
						}
					}
					for range 10 + s.rng.IntN(shortCount(40, coEditConvergeActionsShort)) {
						s.act(s.rng.IntN(n), coGestures[s.rng.IntN(len(coGestures))], some)
						some()
					}
					s.settle()
					s.agree()
					var ops []Op
					for _, d := range s.sent {
						op, err := UnmarshalOp(d, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
						if err != nil {
							t.Fatal(err)
						}
						ops = append(ops, op)
					}
					l := NewMergeOpLog(base)
					if left := l.Converge(permuteOps(ops, seed+1)); len(left) > 0 {
						s.failf("Converge leaves %d ops", len(left))
					}
					if a, b := coTree(s.peers[0].ed.Doc), coTree(base); a != b {
						s.failf("Converge gives another tree:\n  %s\n  %s", a, b)
					}
					s.report(t, seed)
				}
			})
		}
	}
}

// People who take turns, each seeing all that was done before, lose nothing and
// see nothing twice: typing adds the word, what only changes looks or structure
// leaves the text alone, and an undo or redo takes nothing of anybody else's.
func TestCoEditTurnsKeepText(t *testing.T) {
	for n := 2; n <= 3; n++ {
		for seed := range coSeeds(t) {
			s := newCoSim(seed, n, coSource, false)
			type word struct {
				by   int
				text string
			}
			var words []word
			for range shortCount(40, coEditActionsShort) {
				i, what := s.rng.IntN(n), coGestures[s.rng.IntN(len(coGestures))]
				before := coText(s.peers[i].ed.Doc)
				typed := s.act(i, what, nil)
				after := coText(s.peers[i].ed.Doc)
				if typed != "" {
					words = append(words, word{i, typed})
				}
				switch what {
				case "type":
					if strings.Count(after, typed) != 1 || strings.Replace(after, typed, "", 1) != before {
						s.failf("typing %q made %q of %q", typed, after, before)
					}
				case "bold", "mark", "link", "unlink", "enter", "join", "heading", "list", "quote", "table", "checkbox":
					if after != before {
						s.failf("%s made %q of %q", what, after, before)
					}
				case "undo", "redo":
					for _, w := range words {
						was, is := strings.Count(before, w.text), strings.Count(after, w.text)
						if is > 1 || what == "undo" && w.by != i && is < was {
							s.failf("%s by %s: %q was there %d times and is %d times:\n  %q\n  %q", what, s.peers[i].ed.Author, w.text, was, is, before, after)
						}
					}
				}
				s.settle()
				s.agree()
				if s.fail != "" {
					break
				}
			}
			s.report(t, seed)
		}
	}
}

// While others type, break and join paragraphs, move them into lists and quotes
// and undo all that, every word typed at the same time is there once.
func TestCoEditConcurrentTypingSurvives(t *testing.T) {
	for n := 2; n <= 3; n++ {
		for seed := range coSeeds(t) {
			s := newCoSim(seed, n, coSource, seed%2 == 1)
			some := func() {
				for range s.rng.IntN(6) {
					s.step(s.rng.IntN(n))
				}
			}
			var words []string
			for range shortCount(30, coEditConcurrentShort) {
				i := s.rng.IntN(n)
				what := coKeepText[s.rng.IntN(len(coKeepText))]
				if i > 0 && s.rng.IntN(4) == 0 {
					what = []string{"undo", "undo", "redo"}[s.rng.IntN(3)]
				}
				if w := s.act(i, what, some); i == 0 && w != "" {
					words = append(words, w)
				}
				some()
			}
			s.settle()
			s.agree()
			text := coText(s.peers[0].ed.Doc)
			for _, w := range words {
				if c := strings.Count(text, w); c != 1 {
					s.failf("%q is there %d times: %q", w, c, text)
				}
			}
			s.report(t, seed)
		}
	}
}

// coOrder are the gestures that neither take text out nor move it past other text.
var coOrder = []string{"type", "type", "type", "bold", "mark", "link", "unlink", "enter", "enter", "join", "heading", "list", "quote", "code", "table"}

// coOrderText are those that leave blocks what they are and where they are.
var coOrderText = []string{"type", "type", "type", "bold", "mark", "link", "unlink", "enter", "enter", "join", "heading", "table"}

var coOrderWords = strings.Fields("alpha bravo charlie delta echo foxtrot golf hotel india juliet kilo lima")

const coOrderSource = "alpha bravo charlie delta.\n\necho foxtrot golf hotel\n\n* india juliet\n* kilo lima"

// original is the text of doc without spaces and without what coSim.act types, which
// shares no letter with coOrderSource.
func original(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("z .", r) {
			return -1
		}
		return r
	}, text)
}

// Whatever people do at the same time, everything stays where it was put: the words
// that were there at first are there once and in their order, and what somebody typed
// stands between the words they saw around it. When two people make a list, a quote or
// code of the same blocks again and again, not knowing of each other, the blocks may
// end up in another order; so with those the sessions are short.
func TestCoEditKeepsOrder(t *testing.T) {
	want := strings.Join(coOrderWords, "")
	for n := 2; n <= 3; n++ {
		for seed := range coSeeds(t) {
			s := newCoSim(seed, n, coOrderSource, seed%2 == 1)
			lag := 1 + s.rng.IntN(20)
			type spot struct{ word, before string }
			var typed []spot
			letters := 0
			gestures, long := coOrder, 4
			if seed%4 < 3 {
				gestures, long = coOrderText, 6+s.rng.IntN(20)
			}
			if testing.Short() && long > coEditKeepsOrderLongShort {
				long = coEditKeepsOrderLongShort
			}
			for range long {
				i := s.rng.IntN(n)
				for original(coText(s.peers[i].ed.Doc)) != want && s.step(i) {
					// In the middle of a move: the text is out of one place and not
					// in the other yet.
				}
				if original(coText(s.peers[i].ed.Doc)) != want {
					continue
				}
				if w := s.act(i, gestures[s.rng.IntN(len(gestures))], nil); w != "" {
					before, _, _ := strings.Cut(coText(s.peers[i].ed.Doc), w)
					typed = append(typed, spot{w, original(before)})
					letters += len(w)
				}
				for range s.rng.IntN(lag) {
					s.step(s.rng.IntN(n))
				}
			}
			s.settle()
			s.agree()
			text := coText(s.peers[0].ed.Doc)
			if original(text) != want {
				s.failf("the words are not what and where they were: %q", text)
			}
			if n := len(strings.NewReplacer(" ", "", ".", "").Replace(text)) - len(original(text)); n != letters {
				s.failf("%d letters were typed and %d are there: %q", letters, n, text)
			}
			for _, w := range typed {
				// One word may be in the middle of another, which somebody saw
				// half of; that one is not looked for.
				if before, _, ok := strings.Cut(text, w.word); ok && original(before) != w.before {
					s.failf("%q was typed behind %q and is behind %q: %q", w.word, w.before, original(before), text)
				}
			}
			s.report(t, seed)
		}
	}
}

// One person writing alone, with others only looking on, gets what an editor
// nobody shares gives, at every step.
func TestCoEditAloneIsAsUnshared(t *testing.T) {
	for seed := range coSeeds(t) {
		s, alone := newCoSim(seed, 2, coSource, false), newCoSim(seed, 1, coSource, false)
		alone.peers[0].ed.OpLog = NewLocalOpLog(alone.peers[0].ed.Doc)
		gestures := coGestures
		if seed%2 == 1 {
			gestures = []string{"type", "delete", "undo", "undo", "redo"}
		}
		for k := range shortCount(120, coEditAloneStepsShort) {
			what := "undo" // everything in the end, and then back
			if k < shortCount(40, coEditAlonePhaseShort) {
				g := s.rng.IntN(len(gestures))
				alone.rng.IntN(len(gestures))
				what = gestures[g]
			} else if k >= shortCount(80, coEditAloneRedoShort) {
				what = "redo"
			}
			s.act(0, what, nil)
			alone.act(0, what, nil)
			if k%6 == 5 { // a save is nothing to the steps
				s.peers[0].log.BeginNewEpoch()
			}
			if a, b := s.peers[0].ed.History, alone.peers[0].ed.History; len(a.undos["a"]) != len(b.undos["a"]) || len(a.redos["a"]) != len(b.redos["a"]) {
				s.failf("shared and alone have %d and %d steps to undo, %d and %d to redo", len(a.undos["a"]), len(b.undos["a"]), len(a.redos["a"]), len(b.redos["a"]))
				break
			}
			if a, b := s.peers[0].ed.Source(), alone.peers[0].ed.Source(); a != b {
				s.failf("shared and alone differ:\n  %q\n  %q", a, b)
				break
			}
			if a, b := coShape(s.peers[0].ed.Doc), coShape(alone.peers[0].ed.Doc); a != b {
				s.failf("shared and alone hold different trees:\n  %s\n  %s", a, b)
				break
			}
		}
		s.settle()
		s.agree()
		alone.close()
		s.report(t, seed)
	}
}
