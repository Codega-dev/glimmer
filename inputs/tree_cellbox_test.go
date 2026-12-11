package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// bareTree builds a flat one-row tree whose column-1 cell is a TextInput with
// the given text. The Tree bares the cell on mount via UseCellVariant, the
// same path CellFor yields.
func bareTree(colW0, colW1 int) (*Tree, *TreeNode, *TextInput) {
	tt := NewTree("cellbox")
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: colW0},
		{Title: "B", Sizing: ColumnFixed, Width: colW1},
	})
	ti := NewTextInput("ed")
	ti.SetText("Lovelace")
	node := &TreeNode{
		Label: "Ada",
		Cells: []core.Widget{NewLabel("l0", "Ada"), ti},
	}
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{node}})
	return tt, node, ti
}

func TestCellEditor_BareBoxGrowsOutwardAndKeepsTextX(t *testing.T) {
	gridTheme(t)
	tt, node, ti := bareTree(120, 160)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if ti.Variant() != theme.TextInputBare {
		t.Fatalf("editor variant = %v, want Bare (UseCellVariant on mount)", ti.Variant())
	}
	rect := tt.columnRectInRow(1, 0)
	pad := tt.cellPad()
	grow := tt.cellBoxGrow()
	if grow > pad {
		grow = pad
	}
	st := ti.themedStyle()
	left, _ := ti.textContentBounds(st)
	textX := ti.Bounds().X + left
	// The content origin (box edge + inset) sits exactly on the column
	// inset, so the idle text — content origin plus the Bare field's own
	// Space(0.5) inner padding — stays exactly where it was before the
	// box grew (old text X was rect.X+pad+Padding.Left with inset 0).
	if got, want := ti.Bounds().X+ti.ContentInsetX, rect.X+pad; got != want {
		t.Errorf("content origin = %d, want column inset %d (sibling labels sit at rect.X+pad)", got, want)
	}
	if want := rect.X + pad + st.Padding.Left; textX != want {
		t.Errorf("idle text X = %d, want unchanged %d (column inset plus the Bare inner padding)", textX, want)
	}
	// The sibling Label's content sits at its own column inset.
	lbl := tt.cellFor(node, 0)
	if want := tt.columnRectInRow(0, 0).X + pad; lbl.Bounds().X != want {
		t.Errorf("sibling label X = %d, want %d", lbl.Bounds().X, want)
	}
	if ti.ContentInsetX != grow {
		t.Errorf("ContentInsetX = %d, want grow %d", ti.ContentInsetX, grow)
	}
	if got, want := ti.Bounds().X, rect.X+pad-grow; got != want {
		t.Errorf("box X = %d, want text-region left grown outward %d", got, want)
	}
	if got, want := ti.Bounds().X+ti.Bounds().W, rect.X+rect.W-pad+grow; got != want {
		t.Errorf("box right = %d, want text-region right grown outward %d", got, want)
	}
	if ti.Bounds().X < rect.X {
		t.Errorf("box X %d leaves the column at %d", ti.Bounds().X, rect.X)
	}
	if right := ti.Bounds().X + ti.Bounds().W; right > rect.X+rect.W {
		t.Errorf("box right %d leaves the column at %d", right, rect.X+rect.W)
	}
}

func TestCellEditor_BareBoxKeepsGapToRowEdges(t *testing.T) {
	gridTheme(t)
	tt, _, ti := bareTree(120, 160)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	rect := tt.columnRectInRow(1, 0)
	gap := theme.Active().Tokens.Space(cellBoxGapUnits)
	if got := ti.Bounds().Y; got < rect.Y+gap {
		t.Errorf("box top %d is %d above the row top %d, want at least Space(1)=%d below",
			got, rect.Y+gap-got, rect.Y, gap)
	}
	if bottom := ti.Bounds().Y + ti.Bounds().H; bottom > rect.Y+rect.H-gap {
		t.Errorf("box bottom %d is %d past the row bottom %d, want at least Space(1)=%d above",
			bottom, bottom-(rect.Y+rect.H-gap), rect.Y+rect.H, gap)
	}
}

func TestCellEditor_NonBareEditorUnchanged(t *testing.T) {
	gridTheme(t)
	tt, _, ti := bareTree(120, 160)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	ti.SetVariant(theme.TextInputOutlined)
	tt.Layout(tt.Bounds())

	rect := tt.columnRectInRow(1, 0)
	pad := tt.cellPad()
	if ti.ContentInsetX != 0 {
		t.Errorf("ContentInsetX = %d, want 0 for a non-Bare editor", ti.ContentInsetX)
	}
	if got, want := ti.Bounds().X, rect.X+pad; got != want {
		t.Errorf("box X = %d, want pad inset %d", got, want)
	}
	if got, want := ti.Bounds().W, rect.W-2*pad; got != want {
		t.Errorf("box W = %d, want inset width %d", got, want)
	}
	if got := ti.Bounds().Y; got != rect.Y {
		t.Errorf("box Y = %d, want full row height at %d", got, rect.Y)
	}
	if got := ti.Bounds().H; got != rect.H {
		t.Errorf("box H = %d, want full row height %d", got, rect.H)
	}
}

func TestCellEditor_DraftFooterMatchesBody(t *testing.T) {
	gridTheme(t)
	tt := NewTree("draftmatch")
	tt.Insertable = true
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{{Title: "Name", Sizing: ColumnFixed, Width: 160}})
	bodyTI := NewTextInput("body")
	bodyTI.SetText("Lovelace")
	node := &TreeNode{Label: "x", Cells: []core.Widget{bodyTI}}
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{node}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 240})
	tt.beginDraft()

	if tt.draftNode == nil {
		t.Fatal("expected an open draft")
	}
	draftTI, ok := tt.draftNode.Cells[0].(*TextInput)
	if !ok {
		t.Fatalf("draft cell is %T, want *TextInput", tt.draftNode.Cells[0])
	}
	body := tt.cellFor(node, 0).(*TextInput)
	if draftTI.Bounds().X != body.Bounds().X {
		t.Errorf("draft X = %d, body X = %d, want equal", draftTI.Bounds().X, body.Bounds().X)
	}
	if draftTI.ContentInsetX != body.ContentInsetX {
		t.Errorf("draft inset = %d, body inset = %d, want equal",
			draftTI.ContentInsetX, body.ContentInsetX)
	}
	if draftTI.Bounds().W != body.Bounds().W {
		t.Errorf("draft W = %d, body W = %d, want equal", draftTI.Bounds().W, body.Bounds().W)
	}
}

func TestCellEditor_NarrowColumnNeverLeavesColumn(t *testing.T) {
	gridTheme(t)
	tt, _, ti := bareTree(120, 30)
	tt.CellPad = 12
	tt.Layout(render.Rect{X: 0, Y: 0, W: 300, H: 200})

	rect := tt.columnRectInRow(1, 0)
	b := ti.Bounds()
	if b.X < rect.X {
		t.Errorf("box X %d leaves the 30px column at %d", b.X, rect.X)
	}
	if right := b.X + b.W; right > rect.X+rect.W {
		t.Errorf("box right %d leaves the 30px column at %d", right, rect.X+rect.W)
	}
}
