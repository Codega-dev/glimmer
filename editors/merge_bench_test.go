package editors

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

// longSession is a document of 200 paragraphs that two people have typed in, turn by
// turn, a paragraph each at a time, with the ops they sent.
type longSession struct {
	a, b  *MergeOpLog
	runs  []Node
	clock uint64
	keys  int
	toB   []Op
	toA   []Op
}

func newLongSession(tb testing.TB, keys int) *longSession {
	base := MarkdownFlavor{}.Parse(strings.Repeat("some words that stand in a paragraph of this text\n\n", 200))
	s := &longSession{a: NewMergeOpLog(base.Clone()), b: NewMergeOpLog(base.Clone()), runs: LeavesInOrder(base), clock: 100}
	wire := func(op Op) Op {
		d, err := MarshalOp(op)
		if err != nil {
			tb.Fatal(err)
		}
		if op, err = UnmarshalOp(d, MarkdownFlavor{}, nil); err != nil {
			tb.Fatal(err)
		}
		return op
	}
	s.a.OnRemote(func(op Op) { s.toB = append(s.toB, wire(op)) })
	s.b.OnRemote(func(op Op) { s.toA = append(s.toA, wire(op)) })
	for range keys / 2 {
		s.key(tb)
		s.a.Converge(s.toA)
		s.b.Converge(s.toB)
		s.toA, s.toB = nil, nil
	}
	return s
}

// key is one more letter of each.
func (s *longSession) key(tb testing.TB) {
	i := s.keys
	s.keys++
	for half, l := range []*MergeOpLog{s.a, s.b} {
		s.clock++
		if err := l.Apply(&OpInsertText{NodeID: s.runs[(half*100+i/200)%200].NodeID(), Offset: i % 200, Text: "x", AuthorID: string(rune('a' + half)), Stamp: s.clock}); err != nil {
			tb.Fatal(err)
		}
	}
}

// Two people wrote 300 letters each while the line was down, 15,000 ops into the
// session. All of it arrives at once.
func BenchmarkMergeReconnect(b *testing.B) {
	s := newLongSession(b, 15000)
	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		for range 300 {
			s.key(b)
		}
		b.StartTimer()
		s.a.Converge(s.toA)
		b.StopTimer()
		s.b.Converge(s.toB)
		s.toA, s.toB = nil, nil
		if a, b2 := (MarkdownFlavor{}).Serialize(s.a.doc), (MarkdownFlavor{}).Serialize(s.b.doc); a != b2 {
			b.Fatal("the two differ")
		}
		b.StartTimer()
	}
}

// What a letter costs that a peer typed a few ops ago, 15,000 ops into the session.
func BenchmarkMergeLateKey(b *testing.B) {
	s := newLongSession(b, 15000)
	for range 5 {
		s.key(b)
	}
	b.ResetTimer()
	for b.Loop() {
		b.StopTimer()
		s.key(b)
		op := s.toA[0]
		s.toA = s.toA[1:]
		b.StartTimer()
		s.a.Receive(op)
	}
}

// What a letter of one's own costs then.
func BenchmarkMergeKey(b *testing.B) {
	s := newLongSession(b, 15000)
	b.ResetTimer()
	for i := 0; b.Loop(); i++ {
		s.clock++
		if err := s.a.Apply(&OpInsertText{NodeID: s.runs[i/200%200].NodeID(), Offset: i % 200, Text: "x", AuthorID: "a", Stamp: s.clock}); err != nil {
			b.Fatal(err)
		}
	}
}

// Somebody opens a document that has 15,000 ops, and what the log holds of them.
func BenchmarkMergeJoin(b *testing.B) {
	s := newLongSession(b, 15000)
	host := NewEditor("host", MarkdownFlavor{})
	defer host.Close()
	host.Doc, host.OpLog = s.a.doc, s.a
	var snap []byte
	var pack time.Duration
	for b.Loop() {
		b.StopTimer()
		at := time.Now()
		var err error
		if snap, err = host.DocSnapshot(); err != nil {
			b.Fatal(err)
		}
		pack += time.Since(at)
		e := NewEditor("new", MarkdownFlavor{})
		e.Doc = MarkdownFlavor{}.Parse("x")
		e.OpLog = NewMergeOpLog(e.Doc)
		b.StartTimer()
		if err := e.AdoptSnapshot(snap, nil); err != nil {
			b.Fatal(err)
		}
		b.StopTimer()
		if e.Source() != host.Source() {
			b.Fatal("the two differ")
		}
		e.Close()
		b.StartTimer()
	}
	b.ReportMetric(float64(len(snap)), "wire-bytes")
	b.ReportMetric(float64(pack.Milliseconds())/float64(b.N), "pack-ms/op")
}

func BenchmarkMergeMemory(b *testing.B) {
	heap := func() float64 {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return float64(m.HeapAlloc)
	}
	for b.Loop() {
		before := heap()
		s := newLongSession(b, 15000)
		b.ReportMetric((heap()-before)/2, "log-bytes")
		b.ReportMetric(float64(len(s.a.checkpoints)), "checkpoints")
		runtime.KeepAlive(s)
	}
}
