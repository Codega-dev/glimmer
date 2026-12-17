package editors

import (
	"errors"
	"strings"
	"testing"
)

const metaOpSrc = "---\ntitle: One\n# keep this comment\nweight: 3\ntags: [a,   b]\n---\n\nBody text."

func metaEditor(src string) *Editor {
	e := NewEditor("meta-ed", fmFlavor())
	e.Reload(src)
	return e
}

func metaStr(s string) MetaValue { return MetaValue{Kind: MetaString, Str: s} }

func wantSource(t *testing.T, e *Editor, want string) {
	t.Helper()
	if got := e.Source(); got != want {
		t.Fatalf("source\n  got:  %q\n  want: %q", got, want)
	}
}

func TestMetaOp_SetUndoRedoKeepsOtherBytes(t *testing.T) {
	e := metaEditor(metaOpSrc)
	if !e.SetMetaValue("title", metaStr("Two")) {
		t.Fatal("SetMetaValue refused")
	}
	after := strings.Replace(metaOpSrc, "title: One\n", "title: \"Two\"\n", 1)
	wantSource(t, e, after)
	if !e.IsDirty() {
		t.Error("meta edit should make the editor dirty")
	}
	if !e.Undo() {
		t.Fatal("nothing to undo")
	}
	wantSource(t, e, metaOpSrc)
	if e.IsDirty() {
		t.Error("undo back to the baseline should read clean")
	}
	if !e.Redo() {
		t.Fatal("nothing to redo")
	}
	wantSource(t, e, after)
}

func TestMetaOp_NewKeyRemoveKeyUndo(t *testing.T) {
	e := metaEditor(metaOpSrc)
	e.SetMetaValue("owner", metaStr("Ada"))
	withOwner := strings.Replace(metaOpSrc, "---\n\nBody", "owner: \"Ada\"\n---\n\nBody", 1)
	wantSource(t, e, withOwner)
	e.Undo()
	wantSource(t, e, metaOpSrc)
	e.Redo()
	wantSource(t, e, withOwner)

	e.Undo()
	if !e.RemoveMetaKey("weight") {
		t.Fatal("RemoveMetaKey refused")
	}
	wantSource(t, e, strings.Replace(metaOpSrc, "weight: 3\n", "", 1))
	e.Undo() // re-inserts the key at its old position
	wantSource(t, e, metaOpSrc)
	e.Redo()
	e.Undo()
	wantSource(t, e, metaOpSrc)
	if e.RemoveMetaKey("nope") {
		t.Error("removing an absent key should report no change")
	}
}

func TestMetaOp_BlockOpsUndo(t *testing.T) {
	e := metaEditor(metaOpSrc)
	if !e.RemoveMeta() {
		t.Fatal("RemoveMeta refused")
	}
	wantSource(t, e, "Body text.")
	if !e.Undo() {
		t.Fatal("undo")
	}
	wantSource(t, e, metaOpSrc)
	e.Redo()
	wantSource(t, e, "Body text.")

	// Create from nothing, then undo to nothing.
	if !e.CreateMeta([]MetaPair{{Key: "title", Value: metaStr("New")}, {Key: "weight", Value: MetaValue{Kind: MetaNumber, Num: 2}}}) {
		t.Fatal("CreateMeta refused")
	}
	wantSource(t, e, "---\ntitle: \"New\"\nweight: 2\n---\n\nBody text.")
	e.Undo()
	wantSource(t, e, "Body text.")
	if e.CreateMeta([]MetaPair{{Key: "a", Value: metaStr("1")}, {Key: "a", Value: metaStr("2")}}) {
		t.Error("repeated key should refuse")
	}

	// A YAML-view edit, including text that is not a mapping.
	e2 := metaEditor(metaOpSrc)
	if !e2.SetMetaText("title: Edited\nextra: 1\n") {
		t.Fatal("SetMetaText refused")
	}
	wantSource(t, e2, "---\ntitle: Edited\nextra: 1\n---\n\nBody text.")
	if !e2.SetMetaText("title: [broken\n") {
		t.Fatal("broken YAML should still be held raw")
	}
	if e2.Meta().Valid() {
		t.Error("meta should be invalid after broken text")
	}
	if e2.SetMetaValue("x", metaStr("y")) {
		t.Error("key edit on an invalid block must refuse")
	}
	e2.Undo()
	e2.Undo()
	wantSource(t, e2, metaOpSrc)
	if e2.SetMetaText("a: 1\n---\nb: 2\n") {
		t.Error("text holding a delimiter line must refuse")
	}
}

func TestMetaOp_TitleRunUndoesInOneStepAndSplitsAtBody(t *testing.T) {
	e := metaEditor(metaOpSrc)
	for _, v := range []string{"T", "Ti", "Tit", "Titl", "Title"} {
		e.SetMetaValue("title", metaStr(v))
	}
	e.Undo()
	wantSource(t, e, metaOpSrc)

	// Same key, but body typing in between: three separate steps.
	e = metaEditor(metaOpSrc)
	e.SetMetaValue("title", metaStr("A"))
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "x")
	e.SetMetaValue("title", metaStr("B"))
	e.Undo()
	if v, _ := e.Meta().Get("title"); v.Str != "A" {
		t.Fatalf("first undo should only revert title B, got %q", v.Str)
	}
	e.Undo()
	if !strings.Contains(e.Source(), "Body text.") || strings.Contains(e.Source(), "xBody") {
		t.Fatalf("second undo should revert the body, got %q", e.Source())
	}
	e.Undo()
	wantSource(t, e, metaOpSrc)

	// Different keys never merge.
	e = metaEditor(metaOpSrc)
	e.SetMetaValue("title", metaStr("A"))
	e.SetMetaValue("weight", MetaValue{Kind: MetaNumber, Num: 9})
	e.Undo()
	if v, _ := e.Meta().Get("title"); v.Str != "A" {
		t.Fatalf("undo merged two keys: %q", v.Str)
	}
	e.Undo()
	wantSource(t, e, metaOpSrc)
}

func TestMetaOp_FirstKeyOnBareDocumentUndoesToNoBlock(t *testing.T) {
	e := metaEditor("Just body.")
	e.SetMetaValue("title", metaStr("A"))
	e.SetMetaValue("title", metaStr("AB"))
	wantSource(t, e, "---\ntitle: \"AB\"\n---\n\nJust body.")
	e.Undo()
	wantSource(t, e, "Just body.")
	if e.Meta() != nil {
		t.Error("undo should drop the block it created")
	}
	e.Redo()
	wantSource(t, e, "---\ntitle: \"AB\"\n---\n\nJust body.")
}

func TestMetaOp_UntouchedKeysByteForByte(t *testing.T) {
	src := "\xef\xbb\xbf---\r\ntitle:   'odd quoting'\r\n# note\r\n\r\nlist:\r\n- x\r\n-   y\r\nlast: 1.10\r\n---\r\n\r\nBody"
	e := metaEditor(src)
	e.SetMetaValue("added", metaStr("v"))
	got := e.Source()
	for _, keep := range []string{"\xef\xbb\xbf---\r\n", "title:   'odd quoting'\r\n# note\r\n\r\nlist:\r\n- x\r\n-   y\r\nlast: 1.10\r\n", "added: \"v\"\r\n---\r\n\r\n"} {
		if !strings.Contains(got, keep) {
			t.Errorf("lost %q in %q", keep, got)
		}
	}
	e.Undo()
	wantSource(t, e, src)
}

func TestMetaOp_ReadOnlyIsNoOp(t *testing.T) {
	e := metaEditor(metaOpSrc)
	e.SetEditable(false)
	if e.SetMetaValue("title", metaStr("x")) || e.RemoveMetaKey("title") || e.SetMetaText("a: 1\n") || e.RemoveMeta() || e.CreateMeta(nil) {
		t.Error("read-only editor accepted a metadata edit")
	}
	wantSource(t, e, metaOpSrc)
}

func TestMetaOp_ApplyErrors(t *testing.T) {
	doc := fmFlavor().Parse(metaOpSrc)
	bad := &OpSetMeta{NodeID: doc.NodeID(), Key: "a", Raw: "b: 1\n"}
	if bad.Apply(doc) == nil {
		t.Error("raw for a different key must fail")
	}
	badBlock := "---\na: 1\n---\nbody"
	if (&OpSetMetaBlock{NodeID: doc.NodeID(), Block: &badBlock}).Apply(doc) == nil {
		t.Error("block with a body must fail")
	}
	if (&OpSetMeta{NodeID: "missing", Key: "a", Raw: "a: 1\n"}).Apply(doc) == nil {
		t.Error("unknown root id should fail")
	}
}

func TestMetaChanged_FiresOncePerChange(t *testing.T) {
	e := metaEditor(metaOpSrc)
	n := 0
	unsub := e.SubscribeMetaChanged(func() { n++ })
	expect := func(what string, want int) {
		t.Helper()
		if n != want {
			t.Fatalf("%s: fired %d times, want %d", what, n, want)
		}
		n = 0
	}
	e.SetMetaValue("title", metaStr("A"))
	expect("local set", 1)
	e.SetMetaValue("title", metaStr("A"))
	expect("same value is not a change", 0)
	leaf := LeavesInOrder(e.Doc)[0]
	e.InsertText(Position{NodeID: leaf.NodeID(), Offset: 0}, "x")
	expect("body typing", 0)
	e.Undo()
	expect("body undo", 0)
	e.Undo()
	expect("undo", 1)
	e.Redo()
	expect("redo", 1)
	e.SetMetaText("a: 1\n")
	e.RemoveMeta()
	expect("block ops", 2)
	e.Reload(metaOpSrc)
	expect("Reload", 1)
	e.SetSource(metaOpSrc)
	expect("SetSource", 1)
	unsub()
	e.SetMetaValue("title", metaStr("Z"))
	expect("after unsubscribe", 0)
}

func TestMetaChanged_RemoteOpFiresOnce(t *testing.T) {
	doc := fmFlavor().Parse(metaOpSrc)
	remote := NewEditor("remote", fmFlavor())
	remote.Doc = doc.Clone()
	remote.OpLog = NewMergeOpLog(remote.Doc)
	var sent []Op
	remote.OpLog.OnRemote(func(op Op) { sent = append(sent, op) })
	remote.Author = "peer"
	remote.SetMetaValue("title", metaStr("From peer"))
	remote.SetMetaValue("extra", metaStr("1"))

	local := NewEditor("local", fmFlavor())
	local.Doc = doc.Clone()
	mlog := NewMergeOpLog(local.Doc)
	local.OpLog = mlog
	n := 0
	local.SubscribeMetaChanged(func() { n++ })
	for _, op := range sent {
		data, err := MarshalOp(op)
		if err != nil {
			t.Fatal(err)
		}
		back, err := UnmarshalOp(data, fmFlavor(), nil)
		if err != nil {
			t.Fatal(err)
		}
		local.PostRemote(func() { mlog.Receive(back) })
	}
	local.drainRemote()
	if n != 1 {
		t.Fatalf("a batch of remote meta ops should fire once, fired %d", n)
	}
	if v, _ := local.Meta().Get("title"); v.Str != "From peer" {
		t.Fatalf("remote edit not applied: %+v", v)
	}
	local.PostRemote(func() {})
	local.drainRemote()
	if n != 1 {
		t.Fatalf("a remote batch with no meta change fired: %d", n)
	}
}

func TestOpCodec_MetaOps(t *testing.T) {
	set := &OpSetMeta{NodeID: "p-00001", Key: "title", Raw: "title: \"x\"\n", Index: 2, AuthorID: "a", Stamp: 21}
	set.SetBase(map[string]uint64{"b": 4})
	got, ok := codecRoundTrip(t, set).(*OpSetMeta)
	if !ok || got.NodeID != "p-00001" || got.Key != "title" || got.Raw != "title: \"x\"\n" || got.Index != 2 || got.Remove || got.DropEmpty || got.Base()["b"] != 4 {
		t.Fatalf("set-meta: %+v", got)
	}
	rm := &OpSetMeta{NodeID: "p-00001", Key: "k", Remove: true, DropEmpty: true, Index: -1, AuthorID: "a", Stamp: 22}
	if got, ok := codecRoundTrip(t, rm).(*OpSetMeta); !ok || !got.Remove || !got.DropEmpty || got.Index != -1 {
		t.Fatalf("remove: %+v", got)
	}

	block := "\xef\xbb\xbf---\r\ntitle: é\r\n---\r\n\r\n"
	bo := &OpSetMetaBlock{NodeID: "p-00001", Block: &block, AuthorID: "a", Stamp: 23}
	if got, ok := codecRoundTrip(t, bo).(*OpSetMetaBlock); !ok || got.Block == nil || *got.Block != block {
		t.Fatalf("set-meta-block: %+v", got)
	}
	none := &OpSetMetaBlock{NodeID: "p-00001", AuthorID: "a", Stamp: 24}
	if got, ok := codecRoundTrip(t, none).(*OpSetMetaBlock); !ok || got.Block != nil {
		t.Fatalf("nil block: %+v", got)
	}
}

func TestOpCodec_UnknownOpTypeIsAnIdentifiableError(t *testing.T) {
	// What a build without the metadata ops sees: a type it has no case for.
	data := []byte(`{"v":2,"type":"set-future-thing","author":"a","hlc":1,"payload":{}}`)
	_, err := UnmarshalOp(data, fmFlavor(), nil)
	if !errors.Is(err, ErrUnknownOpType) {
		t.Fatalf("want ErrUnknownOpType, got %v", err)
	}
	if _, err := UnmarshalOp([]byte(`{"v":2,"type":"set-meta","author":"a","hlc":1,"payload":{"key":"k","raw":"k: 1\n","index":-1}}`), fmFlavor(), nil); err != nil {
		t.Fatalf("set-meta should decode here: %v", err)
	}
}

func TestMetaMutatorsRefuseWithoutFrontMatterFlavor(t *testing.T) {
	for name, fl := range map[string]Flavor{"markdown off": MarkdownFlavor{}, "plain": PlainTextFlavor{}} {
		e := NewEditor("nofm", fl)
		e.Reload("---\ntitle: x\n---\n\nbody")
		before := e.Source()
		if e.SetMetaValue("title", metaStr("y")) || e.RemoveMetaKey("title") || e.SetMetaText("a: 1\n") ||
			e.CreateMeta([]MetaPair{{Key: "a", Value: metaStr("1")}}) || e.RemoveMeta() {
			t.Errorf("%s: a mutator reported a change", name)
		}
		if e.Meta() != nil {
			t.Errorf("%s: Meta should read nil", name)
		}
		if e.Source() != before || e.IsDirty() {
			t.Errorf("%s: document changed: %q", name, e.Source())
		}
		if e.Undo() {
			t.Errorf("%s: nothing should be undoable", name)
		}
	}
	// The flavor variants that embed MarkdownFlavor inherit the switch.
	e := NewEditor("gd", &GlimmerDocFlavor{MarkdownFlavor: MarkdownFlavor{FrontMatter: true}})
	e.Reload("---\ntitle: x\n---\n\nbody")
	if !e.SetMetaValue("title", metaStr("y")) {
		t.Error("GlimmerDocFlavor with the switch on should accept the edit")
	}
}
