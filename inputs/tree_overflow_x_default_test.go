package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// fixedColsTree builds a Tree with n ColumnFixed columns of width px and
// rows rows, left at the default overflow modes.
func fixedColsTree(id string, n, px, rows int) *Tree {
	tt := NewTree(id)
	cols := make([]TreeColumn, n)
	for i := range cols {
		cols[i] = TreeColumn{Title: "C" + strconv.Itoa(i), Sizing: ColumnFixed, Width: px}
	}
	tt.SetColumns(cols)
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	items := make([]Row, 0, rows)
	for i := 0; i < rows; i++ {
		items = append(items, Row{Key: RowKey("r" + strconv.Itoa(i)), Label: "r" + strconv.Itoa(i)})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	return tt
}

func TestNewTree_OverflowXStartsAtDefault(t *testing.T) {
	for name, tt := range map[string]*Tree{
		"NewTree":  NewTree("t"),
		"NewTable": NewTable("t"),
		"NewList":  NewList("t"),
	} {
		if tt.OverflowX != OverflowDefault {
			t.Errorf("%s: OverflowX = %v, want OverflowDefault", name, tt.OverflowX)
		}
		if got := tt.EffectiveOverflowX(); got != OverflowAuto {
			t.Errorf("%s: EffectiveOverflowX() = %v, want OverflowAuto", name, got)
		}
	}
}

func TestTree_DefaultOverflowX_ScrollsWhenFloorsDoNotFit(t *testing.T) {
	tt := fixedColsTree("t", 8, 120, 10)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	if !tt.showHBar {
		t.Fatal("horizontal bar did not show at 500 wide with 8×120 columns")
	}
	if !tt.CanScroll(render.Point{X: 100, Y: 100}, 1, 0) {
		t.Error("CanScroll right = false, want true")
	}
	// Scroll to the end: the last column's cell must land inside bounds.
	for tt.CanScroll(render.Point{X: 100, Y: 100}, 1, 0) {
		tt.ScrollBy(100, 0)
	}
	last := tt.columnRectInRow(7, 0)
	if last.X < tt.Bounds().X || last.Right() > tt.Bounds().Right() {
		t.Errorf("last column rect %v outside bounds %v at ScrollX=%d", last, tt.Bounds(), tt.ScrollX)
	}
	// A frozen first column stays pinned at the left edge.
	tt.SetFrozenCols(1)
	tt.Layout(tt.Bounds())
	if got := tt.columnRectInRow(0, 0).X; got != tt.Bounds().X {
		t.Errorf("frozen column 0 X = %d, want bounds X %d", got, tt.Bounds().X)
	}
}

func TestTree_DefaultOverflowX_NoGutterWhenColumnsFit(t *testing.T) {
	tt := fixedColsTree("t", 8, 120, 10)
	tt.Layout(render.Rect{X: 0, Y: 0, W: 1200, H: 300})
	if tt.showHBar {
		t.Error("horizontal bar showed at 1200 wide with 8×120 columns")
	}
	vis := fixedColsTree("v", 8, 120, 10)
	vis.OverflowX = OverflowVisible
	for _, c := range []render.Constraints{{MaxW: 1200}, {}} {
		if got, want := tt.Measure(c), vis.Measure(c); got != want {
			t.Errorf("Measure(%v) = %v, want %v (OverflowVisible)", c, got, want)
		}
	}
}

func TestTree_DefaultOverflowX_MeasureMatchesLayout(t *testing.T) {
	for _, yCase := range []struct {
		name   string
		setup  func(*Tree)
		height int
	}{
		{"YVisible", func(tt *Tree) { tt.OverflowY = OverflowVisible }, 300},
		{"YAuto", func(tt *Tree) { tt.OverflowY = OverflowAuto }, 120},
	} {
		t.Run(yCase.name, func(t *testing.T) {
			gutter := theme.Active().Tokens.ScrollbarGutter(theme.Active().Tokens.Space(theme.ScrollbarUnits))
			for w := 300; w <= 1300; w += 100 {
				tt := fixedColsTree("t", 8, 120, 10)
				yCase.setup(tt)
				vis := fixedColsTree("v", 8, 120, 10)
				yCase.setup(vis)
				vis.OverflowX = OverflowVisible
				// Measure before Layout: the Height comparison must be
				// independent of the last laid-out bar state.
				delta := tt.Measure(render.Constraints{MaxW: w}).H -
					vis.Measure(render.Constraints{MaxW: w}).H
				tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: yCase.height})
				want := 0
				if tt.showHBar {
					want = gutter
				}
				if delta != want {
					t.Errorf("w=%d: Measure delta = %d, want %d (showHBar=%v)", w, delta, want, tt.showHBar)
				}
			}
		})
	}
}

func TestTree_ExplicitOverflowXUnchanged(t *testing.T) {
	for _, fit := range []int{1200, 500} {
		tt := fixedColsTree("t", 8, 120, 10)
		tt.OverflowX = OverflowAuto
		vis := fixedColsTree("v", 8, 120, 10)
		vis.OverflowX = OverflowVisible
		gutter := theme.Active().Tokens.ScrollbarGutter(theme.Active().Tokens.Space(theme.ScrollbarUnits))
		if delta := tt.Measure(render.Constraints{MaxW: fit}).H - vis.Measure(render.Constraints{MaxW: fit}).H; delta != gutter {
			t.Errorf("explicit Auto at %d: Measure delta = %d, want gutter %d", fit, delta, gutter)
		}
	}
	vis := fixedColsTree("v", 8, 120, 10)
	vis.OverflowX = OverflowVisible
	vis.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	if vis.ScrollsX() || vis.showHBar {
		t.Error("explicit Visible scrolls horizontally")
	}
	if vis.CanScroll(render.Point{X: 100, Y: 100}, 1, 0) {
		t.Error("explicit Visible CanScroll right = true")
	}
}

func TestTree_AxesAreIndependent(t *testing.T) {
	// Y Visible, X default: a hand-set ScrollY survives Layout and a
	// vertical wheel event is not consumed.
	tt := fixedColsTree("t", 8, 120, 10)
	tt.OverflowY = OverflowVisible
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	tt.ScrollY = 80
	tt.Layout(tt.Bounds())
	if tt.ScrollY != 80 {
		t.Errorf("ScrollY after Layout = %d, want hand-set 80", tt.ScrollY)
	}
	ev := &core.WheelEvent{Pos: render.Point{X: 100, Y: 100}, DY: -3}
	tt.OnWheel(ev)
	if ev.Handled {
		t.Error("vertical wheel consumed by a Visible-Y Tree")
	}
	// Mirror: X Visible, Y scrolling: a hand-set ScrollX survives Layout.
	tt2 := fixedColsTree("t2", 8, 120, 10)
	tt2.OverflowX = OverflowVisible
	tt2.OverflowY = OverflowAuto
	tt2.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 120})
	tt2.ScrollX = 60
	tt2.Layout(tt2.Bounds())
	if tt2.ScrollX != 60 {
		t.Errorf("ScrollX after Layout = %d, want hand-set 60", tt2.ScrollX)
	}
}

func TestTree_BarShownAfterNarrowerLayoutDoesNotCoverRows(t *testing.T) {
	// A horizontal layout measures the Tree at the full inner width, then
	// hands the stretched Tree the remainder beside a fixed sibling. The
	// horizontal bar then shows; the next pass must measure with the
	// gutter so the last row stays above the bar.
	root := NewContainer("root")
	root.SetLayout(layout.NewHorizontalLayout(0))
	tt := fixedColsTree("t", 8, 120, 5)
	tt.SetStretch(1, 0)
	sib := NewContainer("sib")
	sib.SetFixedSize(200, 0)
	root.AddChild(tt)
	root.AddChild(sib)
	mw := mainwindow.NewMainWindow(root)
	defer mw.Close()
	for range 3 {
		mw.MeasureAndLayout(800, 300)
	}
	if !tt.showHBar {
		t.Fatal("horizontal bar did not show after narrower layout")
	}
	last := tt.columnRectInRow(7, 4)
	barTop := tt.Bounds().Bottom() - tt.gutterH()
	if last.Bottom() > barTop {
		t.Errorf("last row bottom %d below horizontal bar top %d (bounds %v)", last.Bottom(), barTop, tt.Bounds())
	}
}
