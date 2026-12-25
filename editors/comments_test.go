package editors

import (
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func commentDoc(t *testing.T) *Editor {
	t.Helper()
	e := NewEditorFromSource("e",
		"alpha beta gamma delta epsilon zeta eta theta\n\nsecond block here",
		MarkdownFlavor{})
	return e
}

func TestCommentStore_CRUD(t *testing.T) {
	s := NewCommentStore()
	a := AnchorForDoc(NewDocNode())
	th := s.Add(a, "ada", "whole doc note")
	if th.ID == "" || !th.Open || th.Author != "ada" {
		t.Fatalf("Add: %+v", th)
	}
	if s.Get(th.ID) != th {
		t.Error("Get should return the thread")
	}
	if len(s.Threads()) != 1 {
		t.Fatalf("Threads: %d", len(s.Threads()))
	}
	s.Reply(th.ID, "bob", "ack", 7)
	if len(th.Replies) != 1 || th.Replies[0].At != 7 {
		t.Fatalf("Reply: %+v", th.Replies)
	}
	s.SetOpen(th.ID, false)
	if th.Open {
		t.Error("SetOpen(false) ignored")
	}
	s.Reply("missing", "x", "y", 0) // no-op, no panic
	s.SetOpen("missing", true)
	if !s.Remove(th.ID) || s.Remove(th.ID) {
		t.Error("Remove semantics wrong")
	}
	if len(s.Threads()) != 0 || s.Get(th.ID) != nil {
		t.Error("store not empty after remove")
	}
}

func TestCommentAnchor_RoundTrip(t *testing.T) {
	e := commentDoc(t)
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 10},
	}
	a := AnchorForRange(e.Doc, r)
	if a.Target != "beta" {
		t.Fatalf("target = %q, want beta", a.Target)
	}
	if a.Before == "" || a.After == "" {
		t.Fatalf("quotes missing: %+v", a)
	}
	s := NewCommentStore()
	s.Add(a, "ada", "on beta")
	r2, st2 := s.Resolve(s.Threads()[0], e.Doc)
	if st2 != AnchorAttached {
		t.Fatalf("status = %d, want attached", st2)
	}
	if r2 != r {
		t.Errorf("resolved %+v, want %+v", r2, r)
	}
}

func TestCommentAnchor_SurvivesDistantEdit(t *testing.T) {
	e := commentDoc(t)
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 10},
	}
	s := NewCommentStore()
	th := s.Add(AnchorForRange(e.Doc, r), "ada", "on beta")
	// Edit at the true block end (past the after-quote): the anchor must
	// not move. Note the block parses to two leaves; leaf[0]'s end is
	// mid-block, which would (correctly) orphan.
	leaves := LeavesInOrder(e.Doc)
	last := leaves[len(leaves)-1]
	e.InsertText(Position{NodeID: last.NodeID(), Offset: last.RuneCount()}, "!")
	got, st := s.Resolve(th, e.Doc)
	if st != AnchorAttached {
		t.Fatalf("status = %d after distant edit", st)
	}
	var buf strings.Builder
	for _, l := range LeavesInOrder(e.Doc) {
		if l.NodeID() == got.Anchor.NodeID {
			runes := []rune(l.Text())
			buf.WriteString(string(runes[got.Anchor.Offset:got.Focus.Offset]))
		}
	}
	if buf.String() != "beta" {
		t.Errorf("anchor drifted to %q", buf.String())
	}
}

func TestCommentAnchor_OrphansOnInnerEdit(t *testing.T) {
	e := commentDoc(t)
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 6},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 10},
	}
	s := NewCommentStore()
	th := s.Add(AnchorForRange(e.Doc, r), "ada", "on beta")
	// Edit inside the anchor: exact match breaks, thread orphans retained.
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 7}, "X")
	if _, st := s.Resolve(th, e.Doc); st != AnchorOrphaned {
		t.Fatalf("status = %d, want orphaned", st)
	}
	if len(s.Threads()) != 1 {
		t.Fatal("orphaned thread must be retained")
	}
}

func TestCommentAnchor_DuplicateText(t *testing.T) {
	e := NewEditorFromSource("e", "same same\n\nsame same", MarkdownFlavor{})
	defer e.Close()
	leaf := LeavesInOrder(e.Doc)[0]
	r := Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
	}
	s := NewCommentStore()
	th := s.Add(AnchorForRange(e.Doc, r), "ada", "which same?")
	// On the tree it was made on, the block's id says which one.
	if got, st := s.Resolve(th, e.Doc); st != AnchorAttached || got.Anchor != r.Anchor {
		t.Fatalf("status = %d range %+v, want attached at %+v", st, got, r)
	}
	// On another parse the same id proves nothing.
	other := MarkdownFlavor{}.Parse("new\n\nsame same\n\nsame same")
	if _, st := s.Resolve(th, other); st != AnchorOrphaned {
		t.Fatalf("status = %d, want orphaned on ambiguity", st)
	}
	// Repeats that overlap are still two candidates.
	aa := NewCommentStore()
	at := aa.Add(CommentAnchor{BlockHint: "x", Target: "aa"}, "ada", "")
	if _, st := aa.Resolve(at, MarkdownFlavor{}.Parse("aaa")); st != AnchorOrphaned {
		t.Fatalf("status = %d for an overlapping repeat, want orphaned", st)
	}
}

func TestCommentAnchor_InsideListAndQuote(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("- one alpha\n- two\n\n> three beta")
	s := NewCommentStore()
	for _, word := range []string{"alpha", "beta"} {
		for _, l := range LeavesInOrder(doc) {
			if i := strings.Index(l.Text(), word); i >= 0 {
				th := s.Add(AnchorForRange(doc, Range{
					Anchor: Position{NodeID: l.NodeID(), Offset: i},
					Focus:  Position{NodeID: l.NodeID(), Offset: i + len(word)},
				}), "ada", "")
				if _, st := s.Resolve(th, doc.Clone()); st != AnchorAttached {
					t.Errorf("%s: status = %d, want attached", word, st)
				}
			}
		}
	}
}

func TestCommentAnchor_WholeBlockAndDoc(t *testing.T) {
	e := commentDoc(t)
	defer e.Close()
	block := e.Doc.Children()[1]
	s := NewCommentStore()
	bt := s.Add(AnchorForBlock(block.NodeID()), "ada", "whole block")
	r, st := s.Resolve(bt, e.Doc)
	if st != AnchorAttached {
		t.Fatalf("block status = %d", st)
	}
	if r.Anchor.Offset != 0 {
		t.Errorf("block range should start at 0: %+v", r)
	}
	dt := s.Add(AnchorForDoc(e.Doc), "ada", "whole doc")
	if _, st := s.Resolve(dt, e.Doc); st != AnchorDocLevel {
		t.Fatalf("doc status = %d, want doc-level", st)
	}
	// Missing hint orphans; empty store resolves nothing.
	mt := s.Add(AnchorForBlock("nope"), "ada", "gone")
	if _, st := s.Resolve(mt, e.Doc); st != AnchorOrphaned {
		t.Fatalf("missing status = %d", st)
	}
	if _, st := s.Resolve(nil, e.Doc); st != AnchorOrphaned {
		t.Error("nil thread should orphan")
	}
	if _, st := s.Resolve(bt, nil); st != AnchorOrphaned {
		t.Error("nil doc should orphan")
	}
}

func TestCommentAnchor_AtomicBlockIdentity(t *testing.T) {
	e := NewEditorFromSource("e", "before\n\n| a |\n| --- |\n| b |\n\nafter", MarkdownFlavor{})
	defer e.Close()
	var embedID string
	for _, leaf := range LeavesInOrder(e.Doc) {
		if _, ok := leaf.(*EmbedNode); ok {
			embedID = leaf.NodeID()
			break
		}
	}
	s := NewCommentStore()
	th := s.Add(AnchorForRange(e.Doc, Range{
		Anchor: Position{NodeID: embedID, Offset: 0},
		Focus:  Position{NodeID: embedID, Offset: 1},
	}), "ada", "on table")
	if th.Anchor.Before != "" || th.Anchor.Target != "" || th.Anchor.After != "" {
		t.Errorf("atomic anchor should be quoteless: %+v", th.Anchor)
	}
	if _, st := s.Resolve(th, e.Doc); st != AnchorAttached {
		t.Fatalf("atomic status = %d", st)
	}
}

func TestCommentStore_Highlights(t *testing.T) {
	e := commentDoc(t)
	defer e.Close()
	s := NewCommentStore()
	leaf := LeavesInOrder(e.Doc)[0]
	th := s.Add(AnchorForRange(e.Doc, Range{
		Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
		Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
	}), "ada", "open thread")
	s.Add(AnchorForBlock("missing"), "bob", "orphan thread")
	s.Add(AnchorForDoc(e.Doc), "ada", "doc thread")
	hs := s.Highlights(e.Doc)
	if len(hs) != 1 || hs[0].ThreadID != th.ID || !hs[0].Open {
		t.Fatalf("highlights: %+v", hs)
	}
}

func TestMarkHighlights_PaintSmoke(t *testing.T) {
	// Host highlights paint without panicking: valid and cross-leaf
	// ranges tint; stale IDs and transparent colors skip.
	e := NewEditor("e", MarkdownFlavor{})
	defer e.Close()
	e.SetEditable(true)
	doc := MarkdownFlavor{}.Parse("hello world")
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	leaf := LeavesInOrder(e.Doc)[0]
	e.SetMarkHighlights([]MarkHighlight{
		{Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 5},
		}, Color: color.RGBA{R: 255, A: 60}},
		{Range: Range{
			Anchor: Position{NodeID: "missing", Offset: 0},
			Focus:  Position{NodeID: "missing", Offset: 3},
		}, Color: color.RGBA{R: 255, A: 60}},
		{Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 0},
			Focus:  Position{NodeID: "other", Offset: 0},
		}, Color: color.RGBA{R: 255, A: 60}},
		{Range: Range{
			Anchor: Position{NodeID: leaf.NodeID(), Offset: 2},
			Focus:  Position{NodeID: leaf.NodeID(), Offset: 4},
		}},
	})
	e.Draw(core.NewOffscreenSurface(600, 400))
	e.SetMarkHighlights(nil)
	e.Draw(core.NewOffscreenSurface(600, 400))
}

func TestCommentAnchor_LongBlockCutsQuotes(t *testing.T) {
	text := strings.Repeat("lorem ipsum dolor ", 8) +
		"TARGET-ANCHOR " + strings.Repeat("sit amet consectetur ", 8)
	e := NewEditorFromSource("e", text, MarkdownFlavor{})
	defer e.Close()
	leaves := LeavesInOrder(e.Doc)
	joined := ""
	for _, l := range leaves {
		joined += l.Text()
	}
	at := strings.Index(joined, "TARGET-ANCHOR")
	if at < 40 {
		t.Fatalf("setup needs >40 chars of lead: %d", at)
	}
	start, ok1 := offsetToPosition(leaves, at)
	end, ok2 := offsetToPosition(leaves, at+len("TARGET-ANCHOR"))
	if !ok1 || !ok2 {
		t.Fatal("setup mapping failed")
	}
	s := NewCommentStore()
	th := s.Add(AnchorForRange(e.Doc, Range{Anchor: start, Focus: end}), "ada", "long")
	if len([]rune(th.Anchor.Before)) > commentQuoteLen || len([]rune(th.Anchor.After)) > commentQuoteLen {
		t.Errorf("quotes exceed %d: %+v", commentQuoteLen, th.Anchor)
	}
	if th.Anchor.Target != "TARGET-ANCHOR" {
		t.Errorf("target = %q", th.Anchor.Target)
	}
	// Word-cut property: the cut edges fall on word boundaries (or the
	// block edges), never mid-word.
	if bi := strings.Index(joined, th.Anchor.Before); bi > 0 && joined[bi-1] != ' ' {
		t.Errorf("before cut mid-word: %q in %q", th.Anchor.Before, joined)
	}
	afterStart := at + len("TARGET-ANCHOR") + len(th.Anchor.After)
	if afterStart < len(joined) && joined[afterStart] != ' ' {
		t.Errorf("after cut mid-word: %q", th.Anchor.After)
	}
	r, st := s.Resolve(th, e.Doc)
	if st != AnchorAttached {
		t.Fatalf("status = %d", st)
	}
	var buf strings.Builder
	for _, span := range e.spansOfRange(r) {
		for _, l := range leaves {
			if l.NodeID() == span.id {
				runes := []rune(l.Text())
				buf.WriteString(string(runes[span.start:span.end]))
			}
		}
	}
	if buf.String() != "TARGET-ANCHOR" {
		t.Errorf("resolved %q", buf.String())
	}
}

func TestCommentAnchor_EdgeCases(t *testing.T) {
	// Zero-value store allocates on Add.
	var zs CommentStore
	th := zs.Add(AnchorForBlock("x"), "ada", "t")
	if zs.Get(th.ID) == nil || len(zs.Threads()) != 1 {
		t.Error("zero-value store broken")
	}
	// Nil doc anchor.
	if a := AnchorForDoc(nil); a.BlockHint != "" {
		t.Errorf("nil doc anchor: %+v", a)
	}
	e := commentDoc(t)
	defer e.Close()
	// Leaf-ID hint resolves through the enclosing block.
	leaf := LeavesInOrder(e.Doc)[0]
	s := NewCommentStore()
	lh := s.Add(CommentAnchor{BlockHint: leaf.NodeID(), Before: "alpha ", Target: "beta", After: ""}, "ada", "leaf hint")
	if _, st := s.Resolve(lh, e.Doc); st != AnchorAttached {
		t.Errorf("leaf-hint status = %d", st)
	}
	// Clamp helpers tolerate garbage without panicking.
	if _, ok := locateInLeaves(nil, Position{NodeID: "x", Offset: -5}); ok {
		t.Error("locate in nil leaves should fail")
	}
	if leafBaseOffset(nil, "x") != -1 {
		t.Error("base offset in nil leaves should be -1")
	}
	if _, ok := offsetToPosition(nil, 3); ok {
		t.Error("offset map with no leaves should fail")
	}
	if _, ok := offsetToPosition(LeavesInOrder(e.Doc), -99); !ok {
		t.Error("negative offset should clamp, not fail")
	}
}
