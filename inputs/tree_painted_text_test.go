package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

func newHeaderTree(t *testing.T, cols []TreeColumn, w int) *Tree {
	t.Helper()
	installLookTheme(t, false)
	tt := NewTree("tree")
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{{Label: "row"}}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: 160})
	return tt
}

func headerRuns(tt *Tree) []string {
	var out []string
	for _, r := range tt.PaintedText() {
		out = append(out, r.Text)
	}
	return out
}

func TestTreeReportsHeaderTitles(t *testing.T) {
	tt := newHeaderTree(t, []TreeColumn{{Title: "Name"}, {Title: "Status"}, {Title: "Owner"}}, 360)
	runs := tt.PaintedText()
	if len(runs) != 3 {
		t.Fatalf("runs = %+v, want 3", runs)
	}
	widths := tt.columnWidths()
	for i, r := range runs {
		if r.Text != tt.columns[i].Title {
			t.Errorf("run %d text %q, want %q", i, r.Text, tt.columns[i].Title)
		}
		left := tt.columnLeftW(widths, i)
		if r.Box.X < left || r.Box.Right() > left+widths[i] {
			t.Errorf("run %d box %+v outside column [%d,%d)", i, r.Box, left, left+widths[i])
		}
		if !boxInside(r.Box, tt.Bounds()) {
			t.Errorf("run %d box %+v outside bounds %+v", i, r.Box, tt.Bounds())
		}
		if want := measureSubheaderText(r.Text); r.NaturalW != want {
			t.Errorf("run %d NaturalW %d, want %d", i, r.NaturalW, want)
		}
	}
	testutil.AssertRunsInked(t, tt)
}

// The "Status" column is fixed at 40px; the header floor (headerMinWidth) widens
// it to fit its title, so the squeeze comes from a Tree too narrow to show the
// column whole: its title is clipped at the Tree's edge.
func TestTreeNarrowHeaderReportsTruncation(t *testing.T) {
	tt := newHeaderTree(t, []TreeColumn{{Title: "Name"}, {Title: "Status", Sizing: ColumnFixed, Width: 40}, {Title: "Owner"}}, 100)
	for _, r := range tt.PaintedText() {
		if r.Text != "Status" {
			continue
		}
		if r.NaturalW <= r.Box.W {
			t.Fatalf("NaturalW %d <= Box.W %d", r.NaturalW, r.Box.W)
		}
		return
	}
	t.Fatalf("no Status run in %v", headerRuns(tt))
}

func TestTreeHiddenTitleReportsNothing(t *testing.T) {
	tt := newHeaderTree(t, []TreeColumn{{Title: "Name", HideTitle: true}}, 200)
	if got := headerRuns(tt); len(got) != 0 {
		t.Fatalf("hidden title reported %v", got)
	}
	tt2 := newHeaderTree(t, []TreeColumn{{Title: "Name"}}, 200)
	tt2.SuppressHeader = true
	tt2.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 160})
	if got := headerRuns(tt2); len(got) != 0 {
		t.Fatalf("hidden header reported %v", got)
	}
}

func TestTreeReportsGroupRows(t *testing.T) {
	installLookTheme(t, false)
	tt := NewTree("grouped")
	tt.SetColumns([]TreeColumn{{Title: "Name"}})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.SuppressHeader = true
	tt.SetRoot(&TreeNode{Expanded: true, Children: []*TreeNode{
		{Label: "FRUIT", IsSubheader: true},
		{Label: "Apple"},
		{Label: "VEGETABLES", IsSubheader: true},
		{Label: "Leek"},
	}})
	tt.Layout(render.Rect{X: 0, Y: 0, W: 240, H: 240})
	got := headerRuns(tt)
	if len(got) != 2 || got[0] != "FRUIT" || got[1] != "VEGETABLES" {
		t.Fatalf("group runs = %v, want [FRUIT VEGETABLES]", got)
	}
	for _, r := range tt.PaintedText() {
		if !boxInside(r.Box, tt.Bounds()) {
			t.Errorf("run %q box %+v outside bounds %+v", r.Text, r.Box, tt.Bounds())
		}
	}
	testutil.AssertRunsInked(t, tt)
}
