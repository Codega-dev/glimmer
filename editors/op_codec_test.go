package editors

import (
	"errors"
	"testing"
)

// codecRoundTrip marshals op and unmarshals it back through the markdown
// flavor, returning the result.
func codecRoundTrip(t *testing.T, op Op) Op {
	t.Helper()
	data, err := MarshalOp(op)
	if err != nil {
		t.Fatalf("MarshalOp(%T): %v", op, err)
	}
	back, err := UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
	if err != nil {
		t.Fatalf("UnmarshalOp(%T): %v", op, err)
	}
	if back.Type() != op.Type() || back.Author() != op.Author() || back.LTS() != op.LTS() || back.Origin() != op.Origin() {
		t.Fatalf("envelope mismatch: %+v vs %+v", back, op)
	}
	return back
}

func TestOpCodec_TextOps(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("hello world")
	leaf := LeavesInOrder(doc)[0]
	ins := &OpInsertText{NodeID: leaf.NodeID(), Offset: 5, Text: "!", AuthorID: "a", Stamp: 11}
	if got, ok := codecRoundTrip(t, ins).(*OpInsertText); !ok || got.Text != "!" || got.Offset != 5 {
		t.Fatalf("insert-text: %+v", got)
	}
	// Version vectors round-trip (nil stays nil).
	vec := &OpInsertText{NodeID: leaf.NodeID(), Offset: 0, Text: "x", AuthorID: "a", Stamp: 12}
	vec.SetBase(map[string]uint64{"a": 11, "b": 7})
	got, ok := codecRoundTrip(t, vec).(*OpInsertText)
	if !ok || got.Base()["a"] != 11 || got.Base()["b"] != 7 {
		t.Fatalf("base vector: %+v", got)
	}
	plain, ok := codecRoundTrip(t, ins).(*OpInsertText)
	if !ok || plain.Base() != nil {
		t.Fatalf("nil base should stay nil: %+v", plain)
	}
	del := &OpDeleteRange{
		Range:    Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf.NodeID(), Offset: 5}},
		AuthorID: "a", Stamp: 12,
	}
	if _, ok := codecRoundTrip(t, del).(*OpDeleteRange); !ok {
		t.Fatal("delete-range failed")
	}
	rep := &OpReplaceRange{
		Range:    Range{Anchor: Position{NodeID: leaf.NodeID(), Offset: 0}, Focus: Position{NodeID: leaf.NodeID(), Offset: 5}},
		NewText:  "bye",
		AuthorID: "a", Stamp: 13,
	}
	if got, ok := codecRoundTrip(t, rep).(*OpReplaceRange); !ok || got.NewText != "bye" {
		t.Fatalf("replace-range: %+v", got)
	}
}

func TestOpCodec_StructuralOps(t *testing.T) {
	split := &OpSplitNode{LeafID: "l", Offset: 2, NewBlockID: "nb", NewLeafID: "nl", ContinueCheckbox: true, NewEmbedID: "ne", AuthorID: "a", Stamp: 21}
	if got, ok := codecRoundTrip(t, split).(*OpSplitNode); !ok || !got.ContinueCheckbox || got.NewEmbedID != "ne" {
		t.Fatalf("split-node: %+v", got)
	}
	cut := &OpSplitRun{LeafID: "l", Offset: 3, NewLeafID: "nl", AuthorID: "a", Stamp: 25}
	if got, ok := codecRoundTrip(t, cut).(*OpSplitRun); !ok || got.LeafID != "l" || got.Offset != 3 || got.NewLeafID != "nl" {
		t.Fatalf("split-run: %+v", got)
	}
	fuse := &OpJoinRuns{LeftID: "l", RightID: "r", AuthorID: "a", Stamp: 26}
	if got, ok := codecRoundTrip(t, fuse).(*OpJoinRuns); !ok || got.LeftID != "l" || got.RightID != "r" {
		t.Fatalf("join-runs: %+v", got)
	}
	join := &OpJoinNodes{LeftBlockID: "l", RightBlockID: "r", AuthorID: "a", Stamp: 22}
	if _, ok := codecRoundTrip(t, join).(*OpJoinNodes); !ok {
		t.Fatal("join-nodes failed")
	}
	rm := &OpRemoveNode{NodeID: "x", AuthorID: "a", Stamp: 23}
	if _, ok := codecRoundTrip(t, rm).(*OpRemoveNode); !ok {
		t.Fatal("remove-node failed")
	}
	set := &OpSetAttr{NodeID: "x", Key: "bold", Value: true, AuthorID: "a", Stamp: 24}
	if got, ok := codecRoundTrip(t, set).(*OpSetAttr); !ok || got.Value != true {
		t.Fatalf("set-attr: %+v", got)
	}
	// Typed attr values survive: int stays int, nested maps recurse.
	setN := &OpSetAttr{NodeID: "x", Key: "grid", Value: map[string]any{"n": 2, "f": 1.5, "s": "x", "l": []any{1, "a"}}, AuthorID: "a", Stamp: 25}
	got, ok := codecRoundTrip(t, setN).(*OpSetAttr)
	if !ok {
		t.Fatal("set-attr map failed")
	}
	m := got.Value.(map[string]any)
	if m["n"] != 2 || m["f"] != 1.5 || m["s"] != "x" {
		t.Fatalf("attr numerics blurred: %#v", m)
	}
	if l, ok := m["l"].([]any); !ok || l[0] != 1 || l[1] != "a" {
		t.Fatalf("attr list blurred: %#v", m)
	}
}

func TestOpCodec_InsertNodeSubtree(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("# Title\n\nHello **bold** world\n\n- a\n- b")
	block := doc.Children()[1]
	op := &OpInsertNode{ParentID: doc.NodeID(), Index: 0, Inserted: block.Clone(), AuthorID: "a", Stamp: 31}
	back, ok := codecRoundTrip(t, op).(*OpInsertNode)
	if !ok {
		t.Fatal("insert-node failed")
	}
	if back.Inserted.NodeID() != block.NodeID() {
		t.Errorf("node ID not preserved: %q vs %q", back.Inserted.NodeID(), block.NodeID())
	}
	// Marks survive inside the subtree.
	found := false
	for _, l := range LeavesInOrder(back.Inserted) {
		if v, _ := l.Attr("bold").(bool); v && l.Text() == "bold" {
			found = true
		}
	}
	if !found {
		t.Error("bold mark lost in subtree")
	}
}

// A new code block has an empty run of its own. The one a peer builds holds what
// was sent and no more.
func TestOpCodec_CodeBlockHasOnlyWhatWasSent(t *testing.T) {
	code := MarkdownFlavor{}.Parse("```\nx := 1\n```").Children()[0]
	data, err := MarshalOp(&OpInsertNode{ParentID: "p", Inserted: code, AuthorID: "a", Stamp: 1})
	if err != nil {
		t.Fatal(err)
	}
	op, err := UnmarshalOp(data, MarkdownFlavor{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := op.(*OpInsertNode).Inserted; !sameTree(got, code) {
		t.Errorf("got %d children, want %d", len(got.Children()), len(code.Children()))
	}
}

func sameTree(a, b Node) bool {
	if a.NodeID() != b.NodeID() || a.Text() != b.Text() || len(a.Children()) != len(b.Children()) {
		return false
	}
	for i, k := range a.Children() {
		if !sameTree(k, b.Children()[i]) {
			return false
		}
	}
	return true
}

func TestOpCodec_EmbedRoundTrip(t *testing.T) {
	doc := MarkdownFlavor{}.Parse("see ![logo](x.png) here\n\n| A |\n| --- |\n| **b** |")
	var img, tbl *EmbedNode
	for _, l := range LeavesInOrder(doc) {
		if eb, ok := l.(*EmbedNode); ok {
			switch eb.Kind() {
			case "image":
				img = eb
			case "table":
				tbl = eb
			}
		}
	}
	if img == nil || tbl == nil {
		t.Fatal("setup embeds missing")
	}
	back, ok := codecRoundTrip(t, &OpInsertNode{ParentID: "p", Index: 0, Inserted: img.Clone(), AuthorID: "a", Stamp: 41}).(*OpInsertNode)
	if !ok {
		t.Fatal("image insert failed")
	}
	eb, ok := back.Inserted.(*EmbedNode)
	if !ok || eb.Kind() != "image" {
		t.Fatalf("image embed: %+v", back.Inserted)
	}
	if _, ok := eb.Renderer.(*imageEmbedRenderer); !ok {
		t.Error("image renderer not rebuilt")
	}
	back2, ok := codecRoundTrip(t, &OpInsertNode{ParentID: "p", Index: 0, Inserted: tbl.Clone(), AuthorID: "a", Stamp: 42}).(*OpInsertNode)
	if !ok {
		t.Fatal("table insert failed")
	}
	eb2, ok := back2.Inserted.(*EmbedNode)
	if !ok || eb2.Kind() != "table" {
		t.Fatalf("table embed: %+v", back2.Inserted)
	}
	if _, ok := eb2.Renderer.(*tableEmbedRenderer); !ok {
		t.Error("table renderer not rebuilt")
	}
	g := decodeGrid(eb2.Attr(tableGridAttr).(map[string]any))
	if len(g.rows) != 1 || g.rows[0][0].md != "**b**" {
		t.Errorf("table md lost: %+v", g.rows)
	}
}

func TestOpCodec_UnknownKindKeepsPlaceholder(t *testing.T) {
	eb := NewEmbedNode(nil)
	eb.SetAttr("kind", "widget")
	eb.SetAttr("id", "w1")
	eb.SetAttr("props", "keepme")
	back, ok := codecRoundTrip(t, &OpInsertNode{ParentID: "p", Index: 0, Inserted: eb, AuthorID: "a", Stamp: 43}).(*OpInsertNode)
	if !ok {
		t.Fatal("insert failed")
	}
	got, ok := back.Inserted.(*EmbedNode)
	if !ok || got.Kind() != "widget" {
		t.Fatalf("kind lost: %+v", back.Inserted)
	}
	if v, _ := got.Attr("props").(string); v != "keepme" {
		t.Errorf("attrs lost: %v", got.Attrs())
	}
	if got.Renderer != nil {
		t.Error("unknown kind should keep a nil renderer")
	}
}

func TestOpCodec_CrossApplyConverges(t *testing.T) {
	// Two replicas open the same snapshot (stable NodeIDs), then one
	// ships serialized ops and the other replays: both trees must match
	// exactly (the Phase 4 fuzzer's baby step, no network).
	doc := MarkdownFlavor{}.Parse("hello world")
	before := doc.Clone() // same NodeIDs: the shared starting state
	opLog := NewLocalOpLog(doc)
	reg := NewSharedAwarenessRegistry()
	a := NewSharedEditor("a", MarkdownFlavor{}, doc, opLog, NewSharedAwarenessLog(reg, "uA"), "uA")
	leaf := LeavesInOrder(a.Doc)[0]
	a.InsertText(Position{NodeID: leaf.NodeID(), Offset: 5}, "!")
	log2 := NewLocalOpLog(before)
	for _, op := range a.OpLog.History() {
		data, err := MarshalOp(op)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		back, err := UnmarshalOp(data, MarkdownFlavor{}, MarkdownFlavor{}.EmbedFactory)
		if err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		ObserveLTS(back.LTS())
		if err := log2.Apply(back); err != nil {
			t.Fatalf("replay: %v", err)
		}
	}
	if got := (MarkdownFlavor{}).Serialize(before); got != a.Source() {
		t.Errorf("replica = %q, want %q", got, a.Source())
	}
}

func TestOpCodec_Rejects(t *testing.T) {
	if _, err := UnmarshalOp([]byte("{bad"), MarkdownFlavor{}, nil); err == nil {
		t.Error("garbage accepted")
	}
	if _, err := UnmarshalOp([]byte(`{"v":99,"type":"insert-text","author":"a","hlc":1,"payload":{}}`), MarkdownFlavor{}, nil); err == nil {
		t.Error("future version accepted")
	}
	if _, err := UnmarshalOp([]byte(`{"v":1,"type":"teleport","author":"a","hlc":1,"payload":{}}`), MarkdownFlavor{}, nil); err == nil {
		t.Error("unknown op accepted")
	}
	if _, err := MarshalOp(&stubOpForCodec{}); err == nil {
		t.Error("foreign op marshalled")
	}
	if _, err := UnmarshalOp([]byte(`{"v":1,"type":"insert-node","author":"a","hlc":1,"payload":{"parent":"p","index":0,"node":{"type":"nonsense"}}}`), MarkdownFlavor{}, nil); err == nil {
		t.Error("unknown node accepted")
	}
}

type stubOpForCodec struct{}

func (o *stubOpForCodec) Type() string              { return "stub" }
func (o *stubOpForCodec) Author() string            { return "" }
func (o *stubOpForCodec) LTS() uint64               { return 0 }
func (o *stubOpForCodec) Base() map[string]uint64   { return nil }
func (o *stubOpForCodec) SetBase(map[string]uint64) {}
func (o *stubOpForCodec) Origin() uint64            { return 0 }
func (o *stubOpForCodec) SetOrigin(uint64)          {}
func (o *stubOpForCodec) Apply(Node) error          { return nil }
func (o *stubOpForCodec) Inverse(Node) Op           { return o }

func TestObserveLTS_Monotone(t *testing.T) {
	a := nextLamportTS()
	ObserveLTS(a + 100)
	if got := nextLamportTS(); got <= a+100 {
		t.Errorf("counter did not advance past observed: %d", got)
	}
	ObserveLTS(1) // older stamp: must not move the counter back
	b := nextLamportTS()
	if b <= a+100 {
		t.Errorf("counter moved backwards: %d", b)
	}
}

func TestMarkdownEmbedFactory_Kinds(t *testing.T) {
	fl := MarkdownFlavor{}
	if _, ok := fl.EmbedFactory("image", map[string]any{"url": "u", "alt": "a"}).(*imageEmbedRenderer); !ok {
		t.Error("image factory")
	}
	if _, ok := fl.EmbedFactory("table", map[string]any{}).(*tableEmbedRenderer); !ok {
		t.Error("table factory")
	}
	if fl.EmbedFactory("fence", map[string]any{"info": "go", "body": "x"}) != nil {
		t.Error("unregistered fence builder should yield nil")
	}
	if _, ok := fl.EmbedFactory("checkbox", nil).(*CheckboxEmbedRenderer); !ok {
		t.Error("checkbox factory")
	}
	if _, ok := fl.EmbedFactory("raw", nil).(*rawEmbedRenderer); !ok {
		t.Error("raw factory")
	}
	if fl.EmbedFactory("widget", nil) != nil {
		t.Error("widget without registry should yield nil")
	}
	if fl.NodeFactory("paragraph") == nil || fl.NodeFactory("nope") != nil {
		t.Error("NodeFactory shells wrong")
	}
}

func TestGlimmerDocEmbedFactory_Widget(t *testing.T) {
	fl := NewGlimmerDocFlavor()
	fl.EmbedRegistry["widget"] = func(id string, attrs map[string]any) EmbedRenderer {
		return badgeEmbed{label: id}
	}
	if _, ok := fl.EmbedFactory("widget", map[string]any{"id": "w"}).(badgeEmbed); !ok {
		t.Error("widget factory not consulted")
	}
	if _, ok := fl.EmbedFactory("image", map[string]any{}).(*imageEmbedRenderer); !ok {
		t.Error("markdown fallback broken")
	}
}

func TestHardBreak_RoundTripsThroughOpCodec(t *testing.T) {
	hb := NewHardBreakNode()
	op := &OpInsertNode{ParentID: "p", Index: 0, Inserted: hb.Clone(), AuthorID: "a", Stamp: 51}
	back, ok := codecRoundTrip(t, op).(*OpInsertNode)
	if !ok {
		t.Fatal("insert-node failed")
	}
	if _, ok := back.Inserted.(*HardBreakNode); !ok {
		t.Fatalf("decoded inserted node = %T, want *HardBreakNode", back.Inserted)
	}
	if back.Inserted.NodeID() != hb.NodeID() {
		t.Errorf("hard break node ID = %q, want %q", back.Inserted.NodeID(), hb.NodeID())
	}
}

// TestOtherVersionIsRefused — **invariant:** what a peer of another version
// sends is refused by name and changes nothing. The same words have other node
// ids there, so an op would land in another paragraph and a snapshot would save
// every escape twice.
func TestOtherVersionIsRefused(t *testing.T) {
	const src = `Low\-tide is at four.`
	fl := MarkdownFlavor{}
	for v, op := range map[int]string{
		opCodecVersion - 1: `{"v":3,"type":"insert-text","author":"ann","hlc":9,"payload":{"node":"p-00002","offset":0,"text":"At "}}`,
		opCodecVersion + 1: `{"v":5,"type":"insert-text","author":"ann","hlc":9,"payload":{"node":"p-00002","offset":0,"text":"At "}}`,
	} {
		if op, err := UnmarshalOp([]byte(op), fl, nil); op != nil || !errors.Is(err, ErrOtherVersion) {
			t.Errorf("an op of version %d gives %v and %v, want ErrOtherVersion", v, op, err)
		}
	}
	for _, snap := range []string{
		`{"v":1,"epoch":3,"vv":{"ann":9},"doc":{"type":"doc","id":"p-00001","children":[{"type":"paragraph","id":"p-00002","children":[{"type":"text-run","id":"p-00003","text":"Low\\-tide is at five."}]}]}}`,
		`{"v":3,"epoch":3}`,
	} {
		e := NewEditorFromSource("e", src, fl)
		log := NewMergeOpLog(e.Doc)
		e.OpLog = log
		doc := e.Doc
		if err := e.AdoptSnapshot([]byte(snap), fl.EmbedFactory); !errors.Is(err, ErrOtherVersion) {
			t.Errorf("a snapshot %.8s… gives %v, want ErrOtherVersion", snap, err)
		}
		if e.Doc != doc || log.epoch != 0 || e.Source() != src || e.IsDirty() {
			t.Errorf("a refused snapshot left %q, epoch %d, unsaved %v", e.Source(), log.epoch, e.IsDirty())
		}
	}
}
