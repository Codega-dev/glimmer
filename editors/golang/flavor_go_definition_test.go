package golang

import (
	"github.com/ricochet2200/glimmer/editors"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func TestGoDefinition_LocalFunction(t *testing.T) {
	src := "package main\n\nfunc helper() int { return 1 }\n\nfunc main() {\n\tx := helper()\n\t_ = x\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()

	// Click on `helper` in the call on line index 5 ("\tx := helper()"):
	// \t=0 x=1 ' '=2 :=3 ==4 ' '=5 h=6 e=7 l=8 p=9 e=10 r=11 ...
	callLeaf := editors.LeavesInOrder(blocks[5])[0]
	target, ok := (GoFlavor{}).LocalDefinition(e.Doc, editors.Position{NodeID: callLeaf.NodeID(), Offset: 8})
	if !ok {
		t.Fatal("expected helper() call to resolve to its declaration")
	}
	// Declaration: line index 2 ("func helper() int ..."): `helper` at rune 5.
	declLeaf := editors.LeavesInOrder(blocks[2])[0]
	if target.NodeID != declLeaf.NodeID() {
		t.Fatalf("target leaf: got %s want %s", target.NodeID, declLeaf.NodeID())
	}
	if target.Offset != 5 {
		t.Fatalf("target offset: got %d want 5 (start of `helper` on the func line)", target.Offset)
	}
}

func TestGoDefinition_LocalVar(t *testing.T) {
	src := "package main\n\nfunc main() {\n\tcount := 3\n\tprintln(count)\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()

	// Click on `count` in the println call on line index 4 ("\tprintln(count)"):
	// \t=0 p=1 r=2 i=3 n=4 t=5 l=6 n=7 (=8 c=9 o=10 u=11 n=12 t=13 )=14
	useLeaf := editors.LeavesInOrder(blocks[4])[0]
	target, ok := (GoFlavor{}).LocalDefinition(e.Doc, editors.Position{NodeID: useLeaf.NodeID(), Offset: 11})
	if !ok {
		t.Fatal("expected local var `count` to resolve to its `:=` declaration")
	}
	// Declaration: line index 3 ("\tcount := 3"): `count` at rune 1.
	declLeaf := editors.LeavesInOrder(blocks[3])[0]
	if target.NodeID != declLeaf.NodeID() || target.Offset != 1 {
		t.Fatalf("got {%s,%d} want {%s,1}", target.NodeID, target.Offset, declLeaf.NodeID())
	}
}

func TestGoDefinition_FunctionParam(t *testing.T) {
	src := "package main\n\nfunc add(a int, b int) int {\n\treturn a + b\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()

	// Click on `a` in "return a + b" (line index 3):
	// \t=0 r=1 e=2 t=3 u=4 r=5 n=6 ' '=7 a=8 ...
	useLeaf := editors.LeavesInOrder(blocks[3])[0]
	target, ok := (GoFlavor{}).LocalDefinition(e.Doc, editors.Position{NodeID: useLeaf.NodeID(), Offset: 8})
	if !ok {
		t.Fatal("expected param `a` to resolve to its declaration in the signature")
	}
	// Declaration: line index 2 ("func add(a int, b int) int {"): `a` at rune 9.
	declLeaf := editors.LeavesInOrder(blocks[2])[0]
	if target.NodeID != declLeaf.NodeID() || target.Offset != 9 {
		t.Fatalf("got {%s,%d} want {%s,9}", target.NodeID, target.Offset, declLeaf.NodeID())
	}
}

func TestGoDefinition_ImportedMemberUnresolved(t *testing.T) {
	src := "package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()

	// Click on `Println` (the selector) on line index 5 ("\tfmt.Println(\"hi\")"):
	// \t=0 f=1 m=2 t=3 .=4 P=5 r=6 i=7 n=8 t=9 l=10 n=11
	leaf := editors.LeavesInOrder(blocks[5])[0]
	if _, ok := (GoFlavor{}).LocalDefinition(e.Doc, editors.Position{NodeID: leaf.NodeID(), Offset: 7}); ok {
		t.Fatal("imported package member must not resolve via offline lookup")
	}
}

func TestGoDefinition_NoSymbol(t *testing.T) {
	src := "package main\n\nfunc main() {\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	blocks := e.Doc.Children()

	// Line index 3 is "}" — no identifier there.
	leaf := editors.LeavesInOrder(blocks[3])[0]
	if _, ok := (GoFlavor{}).LocalDefinition(e.Doc, editors.Position{NodeID: leaf.NodeID(), Offset: 0}); ok {
		t.Fatal("expected no resolution on `}`")
	}
	if e.GotoDefinitionAt(editors.Position{NodeID: leaf.NodeID(), Offset: 0}) {
		t.Fatal("gotoDefinitionAt should be a no-op when nothing resolves")
	}
}

func TestGoDefinition_CtrlClickMovesCaret(t *testing.T) {
	src := "package main\n\nfunc helper() {}\n\nfunc main() {\n\thelper()\n}\n"
	e := editors.NewEditorFromSource("e", src, GoFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 300})
	blocks := e.Doc.Children()

	// Ctrl+click inside `helper` in the call on line index 5 ("\thelper()"):
	// \t=0 h=1 e=2 l=3 ... — click at the left edge of rune 3.
	callLeaf := editors.LeavesInOrder(blocks[5])[0]
	pt := e.PointForPosition(editors.Position{NodeID: callLeaf.NodeID(), Offset: 3})
	e.OnMouseDown(&core.MouseEvent{
		Button:    core.MouseButtonLeft,
		Modifiers: core.ModCtrl,
		Pos:       render.Point{X: e.Bounds().X + pt.X, Y: e.Bounds().Y + pt.Y},
	})

	// Caret should have jumped to the `helper` declaration on line index 2.
	declLeaf := editors.LeavesInOrder(blocks[2])[0]
	if e.Selection.Focus.NodeID != declLeaf.NodeID() {
		t.Fatalf("caret leaf after Ctrl+click: got %s want %s (helper decl)",
			e.Selection.Focus.NodeID, declLeaf.NodeID())
	}
	if !e.Selection.IsCollapsed() {
		t.Fatal("Ctrl+click should leave a collapsed caret on the declaration")
	}
}
