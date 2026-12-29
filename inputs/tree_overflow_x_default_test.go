package inputs

import (
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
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

// defaultXExpand expands the first visible row carrying key; defaultXCollapse
// collapses it. The source-mode toggle is symmetric, so one walk drives both.
func defaultXExpand(tt *Tree, key string, expand bool) {
	for _, n := range tt.VisibleNodes() {
		if tt.RowKeyOf(n) == RowKey(key) && n.Expanded != expand {
			tt.ToggleExpand(n)
			return
		}
	}
}

func defaultXAssertEq(t *testing.T, what string, got, want any) {
	t.Helper()
	if got != want {
		t.Errorf("%s = %v, want %v (explicit OverflowVisible)", what, got, want)
	}
}

// tasklistNavScene builds the garnish tasklist sidebar: a 248px fixed-width
// Outlined container with the variant's padding, a head row and a search
// TextInput above the Tree. The Tree carries the Tree variant, SuppressHeader,
// OverflowY Auto, MinimalChrome and SetStretch(1,1), columns {Name
// ColumnStretch, ValueIcons ColumnFixed 24, count ColumnFixed 40}, and nested
// expandable rows with the real labels. Returns the sidebar and its Tree.
func tasklistNavScene(id string, visible bool) (*Container, *Tree) {
	side := NewContainer(id + "-sidebar")
	side.SetVariant(theme.ContainerOutlined)
	side.SetFixedSize(248, 0)
	vl := layout.NewVerticalLayout(8)
	side.SetLayout(vl)
	head := NewLabel(id+"-head", "Tasklist")
	head.SetFixedSize(0, 24)
	side.AddChild(head)
	search := NewTextInput(id + "-search")
	search.SetFixedSize(0, 32)
	side.AddChild(search)
	tt := NewTree(id + "-nav")
	_ = catalog.ApplyVariant(tt, "Tree", "Tree")
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Sizing: ColumnStretch},
		{Title: "Icons", Sizing: ColumnFixed, Width: 24, ValueIcons: []ValueIcon{
			{Value: "folder", Icon: "folder"}, {Value: "doc", Icon: "description"},
		}},
		{Title: "Count", Sizing: ColumnFixed, Width: 40},
	})
	tt.SuppressHeader = true
	tt.OverflowY = OverflowAuto
	tt.MinimalChrome = true
	tt.SetStretch(1, 1)
	if visible {
		tt.OverflowX = OverflowVisible
	}
	kids := map[RowKey][]Row{
		"infra": {
			{Key: RowKey("infra-a"), Label: "Servers", Texts: []string{"", "doc", "12"}},
			{Key: RowKey("infra-b"), Label: "Networks", Texts: []string{"", "doc", "3"}},
		},
		"content": {
			{Key: RowKey("content-a"), Label: "Content calendar", Texts: []string{"", "doc", "7"}},
		},
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: RowKey("infra"), Label: "Infrastructure", HasKids: true, Texts: []string{"", "folder", "15"}},
			{Key: RowKey("content"), Label: "Content", HasKids: true, Texts: []string{"", "folder", "7"}},
		},
		Key:  func(r Row) RowKey { return r.Key },
		Row:  func(r Row) Row { return r },
		Kids: func(r Row) []Row { return kids[r.Key] },
	})
	tt.Refresh()
	defaultXExpand(tt, "infra", true)
	defaultXExpand(tt, "content", true)
	side.AddChild(tt)
	return side, tt
}

func TestTree_DefaultOverflowX_TasklistNavShape(t *testing.T) {
	// The default-X Tree in the real tasklist-nav geometry must lay out
	// exactly as the explicit-OverflowVisible one: same bounds, same
	// ColumnWidths, same TotalRowsHeight, after every pass, including
	// collapse and expand cycles. Its column floors plainly fit the
	// sidebar's inner width, so the default axis must not absorb the
	// offered width and wrap the rows.
	// Compare the two scenes pass by pass, driving collapse/expand
	// between passes and asserting after each MeasureAndLayout.
	defSide, defTT := tasklistNavScene("d", false)
	visSide, visTT := tasklistNavScene("v", true)
	defMW := mainwindow.NewMainWindow(defSide)
	defer defMW.Close()
	visMW := mainwindow.NewMainWindow(visSide)
	defer visMW.Close()
	steps := []struct {
		key    string
		expand bool
	}{
		{"", false},
		{"infra", false},
		{"content", false},
		{"infra", true},
		{"content", true},
		{"infra", false},
		{"infra", true},
	}
	for i, st := range steps {
		if st.key != "" {
			defaultXExpand(defTT, st.key, st.expand)
			defaultXExpand(visTT, st.key, st.expand)
		}
		defMW.MeasureAndLayout(248, 840)
		visMW.MeasureAndLayout(248, 840)
		defaultXAssertEq(t, "step "+strconv.Itoa(i)+" bounds", defTT.Bounds(), visTT.Bounds())
		if got, want := defTT.ColumnWidths(), visTT.ColumnWidths(); len(got) != len(want) {
			t.Fatalf("step %d: ColumnWidths = %v, want %v", i, got, want)
		} else {
			for j := range got {
				if got[j] != want[j] {
					t.Errorf("step %d: ColumnWidths[%d] = %d, want %d (all %v vs %v)", i, j, got[j], want[j], got, want)
				}
			}
		}
		defaultXAssertEq(t, "step "+strconv.Itoa(i)+" TotalRowsHeight", defTT.TotalRowsHeight(), visTT.TotalRowsHeight())
		// The sidebar's own bounds must agree too.
		defaultXAssertEq(t, "step "+strconv.Itoa(i)+" sidebar bounds", defSide.Bounds(), visSide.Bounds())
	}
	// The Name column must be wide enough for "Infrastructure" at depth 0:
	// the whole point of the garnish failure (68px was reported).
	if w := defTT.ColumnWidths()[0]; w < 110 {
		t.Errorf("Name column width = %d, want at least 110 for \"Infrastructure\"", w)
	}
}

// mailinboxFolders builds the folders Table: Icon ColumnContent ValueIcons
// HideTitle, Name ColumnStretch, Count ColumnContent right.
func mailinboxFolders(id string, visible bool) *Tree {
	tt := NewTable(id)
	tt.SetColumns([]TreeColumn{
		{Title: "Icon", Sizing: ColumnContent, HideTitle: true, ValueIcons: []ValueIcon{
			{Value: "inbox", Icon: "inbox"}, {Value: "sent", Icon: "send"},
			{Value: "draft", Icon: "draft"}, {Value: "label", Icon: "label"},
		}},
		{Title: "Name", Sizing: ColumnStretch},
		{Title: "Count", Sizing: ColumnContent, Align: ColumnAlignRight},
	})
	tt.SuppressHeader = true
	tt.MinimalChrome = true
	tt.Frameless = true
	if visible {
		tt.OverflowX = OverflowVisible
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: RowKey("inbox"), Label: "Inbox", Texts: []string{"inbox", "", "12"}},
			{Key: RowKey("sent"), Label: "Sent", Texts: []string{"sent", "", "5"}},
			{Key: RowKey("drafts"), Label: "Drafts", Texts: []string{"draft", "", "3"}},
			{Key: RowKey("spam"), Label: "Spam", Texts: []string{"label", "", "48"}},
			{Key: RowKey("trash"), Label: "Trash", Texts: []string{"label", "", "9"}},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Refresh()
	return tt
}

// mailinboxLabels builds the labels Table: Icon ColumnContent ValueIcons,
// Name ColumnStretch.
func mailinboxLabels(id string, visible bool) *Tree {
	tt := NewTable(id)
	tt.SetColumns([]TreeColumn{
		{Title: "Icon", Sizing: ColumnContent, ValueIcons: []ValueIcon{
			{Value: "label", Icon: "label"},
		}},
		{Title: "Name", Sizing: ColumnStretch},
	})
	tt.SuppressHeader = true
	tt.MinimalChrome = true
	tt.Frameless = true
	if visible {
		tt.OverflowX = OverflowVisible
	}
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{
			{Key: RowKey("work"), Label: "Work", Texts: []string{"label"}},
			{Key: RowKey("personal"), Label: "Personal", Texts: []string{"label"}},
			{Key: RowKey("news"), Label: "Newsletters", Texts: []string{"label"}},
			{Key: RowKey("todo"), Label: "To Do", Texts: []string{"label"}},
			{Key: RowKey("archive"), Label: "Archive", Texts: []string{"label"}},
		},
		Key: func(r Row) RowKey { return r.Key },
		Row: func(r Row) Row { return r },
	})
	tt.Refresh()
	return tt
}

// mailinboxNavScene builds the garnish mailinbox-nav: a 240px fixed-width
// vertical container with cross-align start holding a FAB, the folders
// Table, a subtitle Label and the labels Table.
func mailinboxNavScene(id string, visible bool) (*Container, *Tree, *Tree) {
	root := NewContainer(id)
	root.SetFixedSize(240, 0)
	vl := layout.NewVerticalLayout(8)
	vl.SetCrossAlign(core.AlignStart)
	root.SetLayout(vl)
	root.AddChild(NewFAB(id+"-fab", "add"))
	folders := mailinboxFolders(id+"-folders", visible)
	root.AddChild(folders)
	root.AddChild(NewLabel(id+"-sub", "Labels"))
	labels := mailinboxLabels(id+"-labels", visible)
	root.AddChild(labels)
	return root, folders, labels
}

func TestTree_DefaultOverflowX_MailinboxNavShape(t *testing.T) {
	// The default-X Tables in the real mailinbox-nav geometry must lay
	// out exactly as the explicit-OverflowVisible ones after every pass:
	// same bounds, ColumnWidths and TotalRowsHeight. Their columns fit
	// the 240px container, so neither Table may absorb the offered width.
	defRoot, defFolders, defLabels := mailinboxNavScene("d", false)
	visRoot, visFolders, visLabels := mailinboxNavScene("v", true)
	defMW := mainwindow.NewMainWindow(defRoot)
	defer defMW.Close()
	visMW := mainwindow.NewMainWindow(visRoot)
	defer visMW.Close()
	for i := range 4 {
		defMW.MeasureAndLayout(240, 840)
		visMW.MeasureAndLayout(240, 840)
		defaultXAssertEq(t, "pass "+strconv.Itoa(i)+" folders bounds", defFolders.Bounds(), visFolders.Bounds())
		defaultXAssertEq(t, "pass "+strconv.Itoa(i)+" labels bounds", defLabels.Bounds(), visLabels.Bounds())
		if got, want := defFolders.ColumnWidths(), visFolders.ColumnWidths(); len(got) != len(want) {
			t.Fatalf("pass %d: folders ColumnWidths = %v, want %v", i, got, want)
		} else {
			for j := range got {
				if got[j] != want[j] {
					t.Errorf("pass %d: folders ColumnWidths[%d] = %d, want %d (all %v vs %v)", i, j, got[j], want[j], got, want)
				}
			}
		}
		if got, want := defLabels.ColumnWidths(), visLabels.ColumnWidths(); len(got) != len(want) {
			t.Fatalf("pass %d: labels ColumnWidths = %v, want %v", i, got, want)
		} else {
			for j := range got {
				if got[j] != want[j] {
					t.Errorf("pass %d: labels ColumnWidths[%d] = %d, want %d (all %v vs %v)", i, j, got[j], want[j], got, want)
				}
			}
		}
		defaultXAssertEq(t, "pass "+strconv.Itoa(i)+" folders TotalRowsHeight", defFolders.TotalRowsHeight(), visFolders.TotalRowsHeight())
		defaultXAssertEq(t, "pass "+strconv.Itoa(i)+" labels TotalRowsHeight", defLabels.TotalRowsHeight(), visLabels.TotalRowsHeight())
	}
	// Both scenes grant the same bounds, so the default-X Tables escape
	// (if at all) exactly as the explicit-Visible ones do — never further.
	if defFolders.Bounds().Right() != visFolders.Bounds().Right() || defLabels.Bounds().Right() != visLabels.Bounds().Right() {
		t.Errorf("default right edges %v/%v differ from Visible %v/%v",
			defFolders.Bounds(), defLabels.Bounds(), visFolders.Bounds(), visLabels.Bounds())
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
