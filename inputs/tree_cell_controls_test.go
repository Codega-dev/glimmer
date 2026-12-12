package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// controlCellTree builds a flat one-row tree whose column 0 is a text label
// and whose column 1 mounts ctrl as its cell. The Tree bares the cell on
// mount via UseCellVariant, the same path CellFor yields.
func controlCellTree(ctrl core.Widget) (*Tree, *TreeNode) {
	tt := NewTree("cellctrl")
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.SetColumns([]TreeColumn{
		{Title: "A", Sizing: ColumnFixed, Width: 120},
		{Title: "B", Sizing: ColumnFixed, Width: 160},
	})
	node := &TreeNode{
		Label: "Ada",
		Cells: []core.Widget{NewLabel("l0", "Ada"), ctrl},
	}
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{node}})
	return tt, node
}

// TestTreeCellButtonIsSmallAndInset pins the in-cell density contract for a
// text button: a Medium button mounts Small (the 32dp dense floor) and the
// row grows a Space(cellBoxGapUnits) band above and below it, so the button
// no longer fills the row and touches both dividers.
func TestTreeCellButtonIsSmallAndInset(t *testing.T) {
	gridTheme(t)
	b := NewButton("save", "Save")
	tt, _ := controlCellTree(b)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if b.Size != theme.ButtonSizeSmall {
		t.Errorf("button size = %v, want Small (UseCellVariant on mount)", b.Size)
	}
	gap := theme.Active().Tokens.Space(cellBoxGapUnits)
	h := theme.Active().Tokens.Space(buttonSmallHeightUnits)
	rect := tt.columnRectInRow(1, 0)
	if got := b.Bounds().H; got != h {
		t.Errorf("button H = %d, want %d (the Small floor)", got, h)
	}
	if got, want := rect.H, h+2*gap; got != want {
		t.Errorf("row H = %d, want %d (button %d + 2*gap %d)", got, want, h, 2*gap)
	}
	if got, want := b.Bounds().Y, rect.Y+gap; got != want {
		t.Errorf("button Y = %d, want row top %d + gap %d", got, rect.Y, gap)
	}
}

// TestTreeCellLargeButtonKept pins that an explicit Large is the author's
// choice and survives UseCellVariant: the row grows to the button plus its
// bands instead of shrinking the button.
func TestTreeCellLargeButtonKept(t *testing.T) {
	gridTheme(t)
	b := NewButton("save", "Save")
	b.SetSize(theme.ButtonSizeLarge)
	tt, _ := controlCellTree(b)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if b.Size != theme.ButtonSizeLarge {
		t.Errorf("button size = %v, want Large (kept through UseCellVariant)", b.Size)
	}
	gap := theme.Active().Tokens.Space(cellBoxGapUnits)
	h := theme.Active().Tokens.Space(buttonLargeHeightUnits)
	rect := tt.columnRectInRow(1, 0)
	if got := b.Bounds().H; got != h {
		t.Errorf("button H = %d, want %d (the Large floor)", got, h)
	}
	if got, want := rect.H, h+2*gap; got != want {
		t.Errorf("row H = %d, want %d (button %d + 2*gap %d)", got, want, h, 2*gap)
	}
	if got, want := b.Bounds().Y, rect.Y+gap; got != want {
		t.Errorf("button Y = %d, want row top %d + gap %d", got, rect.Y, gap)
	}
}

// TestTreeCellNumberInputSmall pins the field half of the contract: a Medium
// NumberInput mounts Small (the 24dp dense box) and centres in the
// text-sized row, clear of both dividers.
func TestTreeCellNumberInputSmall(t *testing.T) {
	gridTheme(t)
	ni := NewNumberInput("qty")
	tt, _ := controlCellTree(ni)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	if ni.Size() != theme.TextInputSizeSmall {
		t.Errorf("field size = %v, want Small (UseCellVariant on mount)", ni.Size())
	}
	h := theme.Active().Tokens.Space(6) // the 24dp Small field box
	rect := tt.columnRectInRow(1, 0)
	if got := ni.Bounds().H; got != h {
		t.Errorf("field H = %d, want %d (the Small box)", got, h)
	}
	if got, want := rect.H, tt.rowH(); got != want {
		t.Errorf("row H = %d, want the text baseline %d (the field and its bands fit inside)", got, want)
	}
	if got, want := ni.Bounds().Y, rect.Y+(rect.H-h)/2; got != want {
		t.Errorf("field Y = %d, want row top %d + centring %d", got, rect.Y, (rect.H-h)/2)
	}
}

// TestTreeCellChipUnchanged pins that Chip overrides UseCellVariant as a
// no-op: a chip keeps its own Medium pill height in a cell instead of
// joining the Small ladder.
func TestTreeCellChipUnchanged(t *testing.T) {
	gridTheme(t)
	ch := NewChip("tag", "Tag")
	tt, _ := controlCellTree(ch)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	standalone := NewChip("tag-solo", "Tag")
	want := standalone.Measure(render.Constraints{}).H
	if got := ch.Bounds().H; got != want {
		t.Errorf("chip H in cell = %d, want its standalone %d (UseCellVariant is a no-op)", got, want)
	}
	rect := tt.columnRectInRow(1, 0)
	if got, want := rect.H, tt.rowH(); got != want {
		t.Errorf("row H = %d, want the text baseline %d", got, want)
	}
}

// TestTreeRowNoneAddsNoInset pins the RowNone escape: with no dividers the
// row hugs the control — no Space(cellBoxGapUnits) bands — so a control-only
// row is exactly the button's 32dp.
func TestTreeRowNoneAddsNoInset(t *testing.T) {
	gridTheme(t)
	tt := NewTree("cellctrl-none")
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.RowSeparator = RowNone
	tt.SetColumns([]TreeColumn{{Title: "B", Sizing: ColumnFixed, Width: 160}})
	b := NewButton("save", "Save")
	node := &TreeNode{Label: "x", Cells: []core.Widget{b}}
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{node}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 200})

	h := theme.Active().Tokens.Space(buttonSmallHeightUnits)
	rect := tt.columnRectInRow(0, 0)
	if got, want := rect.H, h; got != want {
		t.Errorf("row H = %d, want %d (the button alone — RowNone adds no bands)", got, want)
	}
	if got, want := b.Bounds().Y, rect.Y; got != want {
		t.Errorf("button Y = %d, want row top %d (no inset)", got, want)
	}
	if got, want := b.Bounds().H, h; got != want {
		t.Errorf("button H = %d, want %d", got, want)
	}
}
