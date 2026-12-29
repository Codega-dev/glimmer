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
	// A stretch column with Y scrolling: the same comparison, but the
	// columns are resolved against the width the vertical gutter left,
	// so the vertical bar's prediction must use the width being
	// measured. Heights above and below the bar threshold both count.
	t.Run("StretchYAuto", func(t *testing.T) {
		gutter := theme.Active().Tokens.ScrollbarGutter(theme.Active().Tokens.Space(theme.ScrollbarUnits))
		for _, height := range []int{80, 300} {
			for w := 300; w <= 900; w += 100 {
				tt := stretchTree("t", 10)
				tt.OverflowY = OverflowAuto
				vis := stretchTree("v", 10)
				vis.OverflowY = OverflowAuto
				vis.OverflowX = OverflowVisible
				delta := tt.Measure(render.Constraints{MaxW: w}).H -
					vis.Measure(render.Constraints{MaxW: w}).H
				tt.Layout(render.Rect{X: 0, Y: 0, W: w, H: height})
				want := 0
				if tt.showHBar {
					want = gutter
				}
				if delta != want {
					t.Errorf("h=%d w=%d: Measure delta = %d, want %d (showHBar=%v)", height, w, delta, want, tt.showHBar)
				}
			}
		}
	})
}

// stretchTree builds a Tree with one ColumnStretch column and rows rows,
// left at the default overflow modes.
func stretchTree(id string, rows int) *Tree {
	tt := NewTree(id)
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnStretch},
	})
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	items := make([]Row, 0, rows)
	for i := 0; i < rows; i++ {
		items = append(items, Row{Key: RowKey("r" + strconv.Itoa(i)), Label: "row " + strconv.Itoa(i)})
	}
	tt.SetSource(&SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Refresh()
	return tt
}

func TestTree_DefaultOverflowX_StretchMeasuresLikeVisible(t *testing.T) {
	// A Tree with a ColumnStretch column and Y Auto, with rows that do
	// and do not overflow vertically, must measure the same at the
	// default as with explicit OverflowVisible: its columns fit, so
	// the default reserves no horizontal gutter.
	for _, rows := range []int{2, 30} {
		for _, height := range []int{80, 300, 1000} {
			tt := stretchTree("t", rows)
			tt.OverflowY = OverflowAuto
			vis := stretchTree("v", rows)
			vis.OverflowY = OverflowAuto
			vis.OverflowX = OverflowVisible
			for _, w := range []int{300, 500, 800} {
				got, want := tt.Measure(render.Constraints{MaxW: w, MaxH: height}),
					vis.Measure(render.Constraints{MaxW: w, MaxH: height})
				if got != want {
					t.Errorf("rows=%d h=%d w=%d: default Measure = %v, want %v (OverflowVisible)",
						rows, height, w, got, want)
				}
			}
		}
	}
}

func TestTree_DefaultOverflowX_MinimumWidth(t *testing.T) {
	// Under Constraints{MaxW: 1, MaxH: 1} a default Tree must not
	// report less than a legible width: the floor of its first column
	// plus its lead and any vertical gutter, bounded by its natural
	// width, and at least 8.
	tt := fixedColsTree("t", 8, 120, 10)
	got := tt.Measure(render.Constraints{MaxW: 1, MaxH: 1})
	if got.W < 8 {
		t.Errorf("tight Measure W = %d, want at least 8", got.W)
	}
	if floor := tt.Hints.Min.W; floor < 8 || floor > got.W {
		t.Errorf("published Hints.Min.W = %d, want in [8, %d]", floor, got.W)
	}
	// A Tree whose floors do not fit its width still measures at that
	// width, shows the bar, and scrolls its last column into view.
	tt.Layout(render.Rect{X: 0, Y: 0, W: 500, H: 300})
	if !tt.showHBar {
		t.Fatal("horizontal bar did not show at 500 wide with 8×120 columns")
	}
	for tt.CanScroll(render.Point{X: 100, Y: 100}, 1, 0) {
		tt.ScrollBy(100, 0)
	}
	last := tt.columnRectInRow(7, 0)
	if last.X < tt.Bounds().X || last.Right() > tt.Bounds().Right() {
		t.Errorf("last column rect %v outside bounds %v at ScrollX=%d", last, tt.Bounds(), tt.ScrollX)
	}
}

func TestTree_DefaultOverflowX_TasklistNavShape(t *testing.T) {
	// The tasklist-nav shape: a fixed 248px-wide parent, Y Auto, a
	// stretch Name column plus fixed 24 and 40 columns, nested rows.
	// The default Tree must lay out and measure exactly as the
	// explicit-Visible one.
	build := func(id string, visible bool) *Tree {
		tt := NewTree(id)
		tt.SetColumns([]TreeColumn{
			{Title: "Name", Sizing: ColumnStretch},
			{Title: "Icon", Sizing: ColumnFixed, Width: 24},
			{Title: "Count", Sizing: ColumnFixed, Width: 40},
		})
		tt.OverflowY = OverflowAuto
		if visible {
			tt.OverflowX = OverflowVisible
		}
		tt.HideRoot = true
		kids := map[RowKey][]Row{"product": {
			{Key: RowKey("q4"), Label: "Q4 Launch"},
		}}
		tt.SetSource(&SliceSource[Row]{
			Items: []Row{
				{Key: RowKey("product"), Label: "Product", HasKids: true},
				{Key: RowKey("design"), Label: "Design"},
			},
			Key:  func(r Row) RowKey { return r.Key },
			Row:  func(r Row) Row { return r },
			Kids: func(r Row) []Row { return kids[r.Key] },
		})
		tt.Refresh()
		expandKey(t, tt, "product")
		return tt
	}
	tt, vis := build("t", false), build("v", true)
	// The default absorbs sideways overflow: it reports the 248 width
	// it is given (the Visible Tree reports its natural width).
	// Heights must agree.
	if got, want := tt.Measure(render.Constraints{MaxW: 248, MaxH: 840}),
		vis.Measure(render.Constraints{MaxW: 248, MaxH: 840}); got.H != want.H {
		t.Errorf("Measure H = %d, want %d (OverflowVisible)", got.H, want.H)
	}
	if got := tt.Measure(render.Constraints{MaxW: 248, MaxH: 840}).W; got != 248 {
		t.Errorf("default Measure W = %d, want the given 248", got)
	}
	tt.Layout(render.Rect{X: 0, Y: 0, W: 248, H: 840})
	vis.Layout(render.Rect{X: 0, Y: 0, W: 248, H: 840})
	if got, want := tt.ColumnWidths(), vis.ColumnWidths(); len(got) != len(want) {
		t.Fatalf("ColumnWidths = %v, want %v", got, want)
	} else {
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("ColumnWidths[%d] = %d, want %d (all %v vs %v)", i, got[i], want[i], got, want)
			}
		}
	}
	if got, want := tt.TotalRowsHeight(), vis.TotalRowsHeight(); got != want {
		t.Errorf("TotalRowsHeight = %d, want %d", got, want)
	}
}

func TestTree_DefaultOverflowX_MailinboxNavShape(t *testing.T) {
	// The mailinbox nav shape: two NewTables in a 240px fixed-width
	// vertical container with cross-align start, a ColumnContent icon
	// column and a stretch Name column. Each Table measures the same
	// height as with explicit Visible.
	build := func(id string, visible bool) *Tree {
		tt := NewTable(id)
		tt.SetColumns([]TreeColumn{
			{Title: "Icon", Sizing: ColumnContent, Width: 24},
			{Title: "Name", Sizing: ColumnStretch},
		})
		if visible {
			tt.OverflowX = OverflowVisible
		}
		items := []Row{
			{Key: RowKey("inbox"), Label: "Inbox"},
			{Key: RowKey("sent"), Label: "Sent"},
			{Key: RowKey("drafts"), Label: "Drafts"},
		}
		tt.SetSource(&SliceSource[Row]{
			Items: items,
			Key:   func(r Row) RowKey { return r.Key },
			Row:   func(r Row) Row { return r },
		})
		tt.Refresh()
		return tt
	}
	folders, labels := build("folders", false), build("labels", false)
	visFolders, visLabels := build("folders", true), build("labels", true)
	for _, pair := range [][2]*Tree{{folders, visFolders}, {labels, visLabels}} {
		if got, want := pair[0].Measure(render.Constraints{MaxW: 240}),
			pair[1].Measure(render.Constraints{MaxW: 240}); got.H != want.H {
			t.Errorf("%s Measure H = %d, want %d (OverflowVisible)",
				pair[0].ID(), got.H, want.H)
		}
	}
	// The same two Tables in a 240px fixed-width vertical container
	// with cross-align start: each Table keeps the Visible height.
	root := NewContainer("root")
	vl := layout.NewVerticalLayout(0)
	vl.SetCrossAlign(core.AlignStart)
	root.SetLayout(vl)
	root.SetFixedSize(240, 0)
	root.AddChild(folders)
	root.AddChild(labels)
	mw := mainwindow.NewMainWindow(root)
	defer mw.Close()
	for range 3 {
		mw.MeasureAndLayout(240, 840)
	}
	if got, want := folders.Bounds().H, visFolders.Measure(render.Constraints{MaxW: 240}).H; got != want {
		t.Errorf("folders laid-out H = %d, want %d (OverflowVisible)", got, want)
	}
	if got, want := labels.Bounds().H, visLabels.Measure(render.Constraints{MaxW: 240}).H; got != want {
		t.Errorf("labels laid-out H = %d, want %d (OverflowVisible)", got, want)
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
