package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
)

// stubFocusableEmbed is a minimal FocusableEmbed used by the focus-handoff
// tests — it records EnterFromEdge calls and captures the exit handler so a
// test can drive it directly without a real inputs.Tree.
type stubFocusableEmbed struct {
	fakeEmbedRenderer
	widget      *core.BaseWidget
	enteredEdge EmbedEdge
	enterCount  int
	exitHandler func(EmbedEdge)
}

func newStubFocusableEmbed(id string) *stubFocusableEmbed {
	return &stubFocusableEmbed{
		fakeEmbedRenderer: fakeEmbedRenderer{kind: "table", size: render.Size{W: 120, H: 48}},
		widget:            core.NewBaseWidget(id),
	}
}

func (s *stubFocusableEmbed) Widget() core.Widget { return s.widget }
func (s *stubFocusableEmbed) EnterFromEdge(edge EmbedEdge) {
	s.enteredEdge = edge
	s.enterCount++
}
func (s *stubFocusableEmbed) SetExitHandler(fn func(EmbedEdge)) { s.exitHandler = fn }

// focusEmbedDoc builds an editor whose document is the given blocks, with the
// OpLog pointed at the doc so applyOp-driven mutations stay consistent.
func focusEmbedDoc(t *testing.T, blocks ...Node) *Editor {
	t.Helper()
	e := NewEditor("e", PlainTextFlavor{})
	doc := NewDocNode()
	for _, b := range blocks {
		doc.AppendChild(b)
	}
	e.Doc = doc
	if l, ok := e.OpLog.(*LocalOpLog); ok {
		l.SetDoc(doc)
	}
	return e
}

func paraText(s string) *ParagraphNode {
	p := NewParagraphNode()
	p.AppendChild(NewTextRunNode(s))
	return p
}

func paraEmbed(r EmbedRenderer) (*ParagraphNode, *EmbedNode) {
	p := NewParagraphNode()
	eb := NewEmbedNode(r)
	p.AppendChild(eb)
	return p, eb
}

func collapsedAt(nodeID string, off int) Range {
	p := Position{NodeID: nodeID, Offset: off}
	return Range{Anchor: p, Focus: p}
}

func TestFocusEmbed_DownEntersTopEdge(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	stub := newStubFocusableEmbed("tbl")
	above := paraText("above")
	tblPara, _ := paraEmbed(stub)
	e := focusEmbedDoc(t, above, tblPara)
	defer e.Close()
	e.Selection = collapsedAt(above.Children()[0].NodeID(), 0)

	if !e.tryEnterEmbedVertical(e.Selection.Focus, +1) {
		t.Fatal("Down from the paragraph above the table embed should enter it")
	}
	if stub.enterCount != 1 || stub.enteredEdge != EmbedEdgeTop {
		t.Fatalf("EnterFromEdge: count=%d edge=%d, want 1/EmbedEdgeTop", stub.enterCount, stub.enteredEdge)
	}
	if dispatch.Focused() != core.Widget(stub.widget) {
		t.Fatal("focus should move to the embed widget")
	}
}

func TestFocusEmbed_UpEntersBottomEdge(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	stub := newStubFocusableEmbed("tbl")
	tblPara, _ := paraEmbed(stub)
	below := paraText("below")
	e := focusEmbedDoc(t, tblPara, below)
	defer e.Close()
	e.Selection = collapsedAt(below.Children()[0].NodeID(), 0)

	if !e.tryEnterEmbedVertical(e.Selection.Focus, -1) {
		t.Fatal("Up from the paragraph below the table embed should enter it")
	}
	if stub.enterCount != 1 || stub.enteredEdge != EmbedEdgeBottom {
		t.Fatalf("EnterFromEdge: count=%d edge=%d, want 1/EmbedEdgeBottom", stub.enterCount, stub.enteredEdge)
	}
}

func TestFocusEmbed_NonFocusableTargetIgnored(t *testing.T) {
	// A plain paragraph is not a focusable embed — Down must fall through to
	// ordinary caret movement (tryEnterEmbedVertical returns false).
	above := paraText("above")
	below := paraText("below")
	e := focusEmbedDoc(t, above, below)
	defer e.Close()
	e.Selection = collapsedAt(above.Children()[0].NodeID(), 0)

	if e.tryEnterEmbedVertical(e.Selection.Focus, +1) {
		t.Fatal("Down onto a plain paragraph must not be treated as an embed entry")
	}
}

func TestFocusEmbed_InteractiveButNotFocusableIgnored(t *testing.T) {
	// An InteractiveEmbed that does NOT implement FocusableEmbed (e.g. a
	// checkbox) is not an entry target.
	above := paraText("above")
	tblPara, _ := paraEmbed(newFakeInteractiveEmbed("chk", render.Size{W: 20, H: 13}))
	e := focusEmbedDoc(t, above, tblPara)
	defer e.Close()
	e.Selection = collapsedAt(above.Children()[0].NodeID(), 0)

	if e.tryEnterEmbedVertical(e.Selection.Focus, +1) {
		t.Fatal("a non-FocusableEmbed interactive embed must not be an entry target")
	}
}

func TestFocusEmbed_DocEdgeIgnored(t *testing.T) {
	// Down from the last block has no target sibling.
	only := paraText("only")
	e := focusEmbedDoc(t, only)
	defer e.Close()
	e.Selection = collapsedAt(only.Children()[0].NodeID(), 0)

	if e.tryEnterEmbedVertical(e.Selection.Focus, +1) {
		t.Fatal("Down from the last block should report no embed entry")
	}
}

func TestFocusEmbed_ExitBottomPlacesCaretAfter(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	stub := newStubFocusableEmbed("tbl")
	tblPara, tblEmbed := paraEmbed(stub)
	below := paraText("below")
	e := focusEmbedDoc(t, tblPara, below)
	defer e.Close()

	if !e.focusEmbed(tblEmbed.NodeID(), EmbedEdgeTop) {
		t.Fatal("focusEmbed should accept the table embed")
	}
	if stub.exitHandler == nil {
		t.Fatal("focusEmbed should install an exit handler")
	}
	// The embed's cursor walks off the bottom edge.
	stub.exitHandler(EmbedEdgeBottom)

	wantID := below.Children()[0].NodeID()
	if e.Selection.Focus.NodeID != wantID {
		t.Fatalf("caret after bottom exit: NodeID=%s, want %s (block below)", e.Selection.Focus.NodeID, wantID)
	}
	if dispatch.Focused() != core.Widget(e) {
		t.Fatal("exit should return focus to the editor")
	}
}

func TestFocusEmbed_ExitTopPlacesCaretBefore(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	stub := newStubFocusableEmbed("tbl")
	above := paraText("above")
	tblPara, tblEmbed := paraEmbed(stub)
	e := focusEmbedDoc(t, above, tblPara)
	defer e.Close()

	e.focusEmbed(tblEmbed.NodeID(), EmbedEdgeBottom)
	stub.exitHandler(EmbedEdgeTop)

	aboveLeaf := above.Children()[0]
	if e.Selection.Focus.NodeID != aboveLeaf.NodeID() {
		t.Fatalf("caret after top exit: NodeID=%s, want %s (block above)", e.Selection.Focus.NodeID, aboveLeaf.NodeID())
	}
	if e.Selection.Focus.Offset != aboveLeaf.RuneCount() {
		t.Errorf("caret should land at the end of the block above: offset=%d, want %d",
			e.Selection.Focus.Offset, aboveLeaf.RuneCount())
	}
}

func TestFocusEmbed_ExitBottomAtDocEndCreatesParagraph(t *testing.T) {
	d := dispatch.NewDispatcher()
	prev := dispatch.SetActiveDispatcher(d)
	defer dispatch.SetActiveDispatcher(prev)

	stub := newStubFocusableEmbed("tbl")
	tblPara, tblEmbed := paraEmbed(stub)
	e := focusEmbedDoc(t, tblPara) // the embed is the only — and last — block
	defer e.Close()

	e.focusEmbed(tblEmbed.NodeID(), EmbedEdgeTop)
	stub.exitHandler(EmbedEdgeBottom)

	if got := len(e.Doc.Children()); got != 2 {
		t.Fatalf("exiting the bottom of the last block should append a paragraph: doc has %d blocks, want 2", got)
	}
	last := e.Doc.Children()[1]
	if last.Type() != "paragraph" {
		t.Fatalf("appended block should be a paragraph, got %q", last.Type())
	}
	if e.Selection.Focus.NodeID != FirstPosition(last).NodeID {
		t.Error("caret should land in the newly appended paragraph")
	}
}
