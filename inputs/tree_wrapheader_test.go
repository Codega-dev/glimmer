package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

func headerTree(v TreeVariant, w int, titles ...string) *Tree {
	tt := NewTree("t")
	tt.SetVariant(v)
	var cols []TreeColumn
	for _, title := range titles {
		cols = append(cols, TreeColumn{Title: title, Sortable: true})
	}
	tt.SetColumns(cols)
	tt.AppendRow(&TreeNode{Label: "a", Texts: make([]string, len(cols))})
	tt.Layout(render.Rect{W: w, H: tt.Measure(render.Constraints{MaxW: w}).H})
	return tt
}

// A column whose title wraps is as wide as the title's longest word is drawn,
// not as the body face would be.
func TestTreeTitleFitsItsColumn(t *testing.T) {
	titles := []string{"Change Control", "Effective date", "Responsibility"}
	tt := headerTree(TreeEmbedded, headerTree(TreeEmbedded, 10, titles...).TotalColumnsWidth(), titles...)
	for _, run := range tt.PaintedText() {
		if run.NaturalW > run.Box.W {
			t.Errorf("%q needs %d and has %d", run.Text, run.NaturalW, run.Box.W)
		}
	}
}

// With room to spare a title stays on one line, whatever the cells need.
func TestTreeAsksForTitlesOnOneLine(t *testing.T) {
	tt := headerTree(TreeEmbedded, 900, "Change Control", "Effective date")
	natural := tt.Measure(render.Constraints{MaxW: 900}).W
	alone := headerTree(TreeEmbedded, natural, "Change Control", "Effective date")
	if got, want := alone.HeaderHeightPx(), tt.HeaderHeightPx(); got != want {
		t.Errorf("at its natural width %d the header is %d tall, want %d", natural, got, want)
	}
}

func TestTreeWrapsItsHeader(t *testing.T) {
	one := headerTree(TreeEmbedded, 900, "Change Control", "Effective date")
	two := headerTree(TreeEmbedded, 170, "Change Control", "Effective date")
	if got, want := two.HeaderHeightPx(), one.HeaderHeightPx()+two.headingLineH(); got != want {
		t.Errorf("the header is %d tall, want %d", got, want)
	}
	var lines []string
	last := core.TextRun{}
	for _, run := range two.PaintedText() {
		lines = append(lines, run.Text)
		if run.NaturalW > run.Box.W {
			t.Errorf("%q needs %d and has %d", run.Text, run.NaturalW, run.Box.W)
		}
		if run.Text == "Control" && run.Box.Y <= last.Box.Y {
			t.Errorf("the second line is at %d, the first at %d", run.Box.Y, last.Box.Y)
		}
		last = run
	}
	if got := strings.Join(lines, "/"); got != "Change/Control/Effective/date" {
		t.Errorf("the header reads %q", got)
	}
	// The rows start below it, and a click there reaches them.
	if row, _ := two.CellAt(render.Point{X: 20, Y: two.HeaderTop() + two.HeaderHeightPx() + 4}); row != 0 {
		t.Errorf("below the header is row %d", row)
	}
	if row, col := two.CellAt(render.Point{X: 20, Y: two.HeaderTop() + two.HeaderHeightPx() - 4}); row != -1 || col != 0 {
		t.Errorf("the header's second line is row %d, column %d", row, col)
	}
}
