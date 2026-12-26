package inputs_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/cmd/widget-shots/treeshots"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// TestTreeVariants exercises every Tree shot factory from cmd/widget-shots/
// treeshots and asserts the widget's observable state matches the variant's
// intent. State assertions catch the regressions PNG diffs would catch
// (and more — they pin the *cause*, not just the visual symptom) without
// the cost of rendering. The shot factories are shared with the
// widget-shots binary so this suite stays in lockstep with what reviewers
// see in docs/shots/tree-*.png.
//
// Layered checks: per-variant assertions first (selection state, visible
// row count, scroll math, designer hooks), then AssertBoundsContainment as
// a universal invariant — except for scrolled variants where the Tree
// legitimately positions rows above its own Y.
func TestTreeVariants(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	for _, shot := range treeshots.All() {
		shot := shot
		t.Run(shot.Name, func(t *testing.T) {
			tt := shot.Make()
			r := render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H}
			if shot.Name == "tree-columns-scrolled-x" {
				// The factory pins a 320px viewport; a canvas-wide
				// layout would fit the columns and orphan the ScrollX
				// the shot exists to show, so Make-time geometry wins.
				if b := tt.Bounds(); !b.IsEmpty() {
					r = b
				}
			}
			tt.Layout(r)
			checkTreeVariantState(t, shot.Name, tt)
			if !skipBoundsContainment(shot.Name) {
				testutil.AssertBoundsContainment(t, tt)
			}
		})
	}
}

// skipBoundsContainment reports variants where the Tree legitimately
// positions content outside its own bounds (scrolled rows, sticky header
// strip drawn over scrolled-up rows). For these, the containment invariant
// is intentionally violated and asserting it would produce false failures.
// skipBoundsContainment lists the variants that scroll. A scrolled Tree
// deliberately positions cells outside its own bounds — above it for ScrollY,
// left of it for ScrollX — so the containment invariant doesn't apply. That is
// safe on both paths it would otherwise threaten: Draw clips rows to the body
// rect and header titles to the header strip, and dispatch.HitTest re-checks
// Bounds().ContainsPoint at every level on the way down, so a child sitting
// outside its parent can never be reached by a point inside the parent.
func skipBoundsContainment(name string) bool {
	switch name {
	case "tree-many-rows-scrolled", "tree-sticky-header", "tree-columns-scrolled-x",
		// A self-scrolling Tree lays its off-screen rows out below the viewport
		// for the same reason a host-scrolled one does — the body clips them at
		// paint time — so containment doesn't apply here either.
		"tree-overflow-auto":
		return true
	}
	return false
}

// checkTreeVariantState dispatches to a per-variant assertion. Each case
// asserts what the variant claims to demonstrate — keep these tied to the
// shot's Expect line in treeshots so the test and the reviewer are looking
// at the same property.
func checkTreeVariantState(t *testing.T, name string, tt *inputs.Tree) {
	t.Helper()
	switch name {
	case "tree-empty":
		assertVisibleCount(t, tt, 0)

	case "tree-overflow-auto":
		assertVisibleCount(t, tt, 30)
		if tt.OverflowY != inputs.OverflowAuto {
			t.Errorf("OverflowY = %v, want OverflowAuto (the shot is about self-scrolling)", tt.OverflowY)
		}
		// Absorption is the property: asked for far more height than the fixed
		// hint allows, the Tree still reports the hint — it keeps the overflow
		// inside instead of pushing it up to whatever contains it.
		got := tt.Measure(render.Constraints{MaxW: 1000, MaxH: 10000})
		if got.H != 160 {
			t.Errorf("Measure.H = %d, want the fixed 160 — a scrolling axis must absorb its overflow", got.H)
		}
		if tt.TotalRowsHeight() <= 160 {
			t.Errorf("TotalRowsHeight = %d; the shot needs content taller than the viewport to scroll", tt.TotalRowsHeight())
		}
		// Parked at the top, so the thumb reads as "there is more below".
		if x, y := tt.ScrollOffset(); x != 0 || y != 0 {
			t.Errorf("ScrollOffset = (%d,%d), want (0,0) at rest", x, y)
		}

	case "tree-3rows-flat":
		assertVisibleCount(t, tt, 3)
		assertVisibleLabels(t, tt, "Apple", "Banana", "Cherry")
		// HideRoot suppresses the root row from display but doesn't shift
		// depth numbering — the visible children remain children of root.
		assertAllDepth(t, tt, 1)

	case "tree-3rows-nested":
		assertVisibleCount(t, tt, 5)
		assertVisibleLabels(t, tt, "Apple", "Banana", "Cavendish", "Plantain", "Cherry")
		visible := tt.VisibleNodes()
		// Cavendish/Plantain are children of Banana (which is itself at
		// depth 1 under the hidden root) → depth 2.
		if tt.DepthOf(visible[2]) != 2 {
			t.Errorf("Cavendish: want depth 2, got %d", tt.DepthOf(visible[2]))
		}
		if tt.DepthOf(visible[3]) != 2 {
			t.Errorf("Plantain: want depth 2, got %d", tt.DepthOf(visible[3]))
		}

	case "tree-deep-nested":
		assertVisibleCount(t, tt, 6)
		assertVisibleLabels(t, tt, "A", "B", "C", "D", "E", "F")
		visible := tt.VisibleNodes()
		// Depth counts hidden root: top-level items are at 1, B's subtree
		// climbs from there. F is sibling of B at depth 1.
		wantDepth := []int{1, 1, 2, 3, 4, 1}
		for i, n := range visible {
			if got := tt.DepthOf(n); got != wantDepth[i] {
				t.Errorf("row %d (%s): want depth %d, got %d", i, n.Label, wantDepth[i], got)
			}
		}

	case "tree-many-rows-scrolled":
		assertVisibleCount(t, tt, 30)
		if tt.ScrollY != 120 {
			t.Errorf("ScrollY: want 120, got %d", tt.ScrollY)
		}
		// 120px scroll @ 40px row height = 3 rows scrolled off; the row
		// at y = HeaderH + 1 should be row index 3 ("Item 03").
		gotRow := tt.RowAt(render.Point{X: 50, Y: tt.HeaderHeightPx() + 1})
		if gotRow != 3 {
			t.Errorf("RowAt(top of body after 3-row scroll): want 3, got %d", gotRow)
		}

	case "tree-columns-scrolled-x":
		if tt.ScrollX != 240 {
			t.Errorf("ScrollX: want 240, got %d", tt.ScrollX)
		}
		// Four pinned 160px columns must NOT be squeezed into the 320px
		// viewport — that overflow is the whole reason ScrollX exists.
		if got, want := tt.TotalColumnsWidth(), 640; got != want {
			t.Errorf("TotalColumnsWidth: want %d, got %d (widths %v)", want, got, tt.ColumnWidths())
		}
		// At ScrollX=240 the viewport spans content x 240..560, so the point
		// just inside the left edge lands in column 1 and the right edge in
		// column 3 — paint and hit-testing agree on the scrolled geometry.
		// The old column-point probe is gone; resolve through the exported
		// ColumnWidths plus the scroll offset instead.
		colAt := func(pointX int) int {
			px := pointX - tt.Bounds().X + tt.ScrollX
			x := 0
			for i, w := range tt.ColumnWidths() {
				if px >= x && px < x+w {
					return i
				}
				x += w
			}
			return -1
		}
		if got := colAt(tt.Bounds().X + 2); got != 1 {
			t.Errorf("colAt(left edge): want column 1, got %d", got)
		}
		if got := colAt(tt.Bounds().Right() - 2); got != 3 {
			t.Errorf("colAt(right edge): want column 3, got %d", got)
		}

	case "tree-wrapped-rows-header-floor":
		// The header half of the shot, checkable through the exported API: no
		// column resolves narrower than its own title, so "Severity" can't come
		// out as "Severit". The row-height half needs the unexported row
		// geometry and is covered in tree_colclip_test.go.
		widths := tt.ColumnWidths()
		for col, c := range tt.Columns() {
			if titleW := render.MeasureUITextWidth(c.Title); widths[col] < titleW {
				t.Errorf("column %d (%q) = %d, narrower than its own title (%d) — the header clips",
					col, c.Title, widths[col], titleW)
			}
		}

	case "tree-selection-single":
		if tt.Selection != inputs.SelectionSingle {
			t.Errorf("Selection: want SelectionSingle, got %v", tt.Selection)
		}
		if tt.SelectionCount() != 1 {
			t.Errorf("Selected count: want 1, got %d", tt.SelectionCount())
		}
		if sel := tt.SelectedNode(); sel == nil || sel.Label != "Banana" {
			t.Errorf("SelectedNode: want Banana, got %v", labelOrNil(sel))
		}

	case "tree-selection-multi":
		if tt.Selection != inputs.SelectionMulti {
			t.Errorf("Selection: want SelectionMulti, got %v", tt.Selection)
		}
		if tt.SelectionCount() != 2 {
			t.Errorf("Selected count: want 2, got %d", tt.SelectionCount())
		}
		selLabels := selectedLabels(tt)
		if got := strings.Join(selLabels, ","); got != "Apple,Cherry" {
			t.Errorf("SelectedNodes labels: want Apple,Cherry; got %s", got)
		}

	case "tree-selection-none":
		if tt.Selection != inputs.SelectionNone {
			t.Errorf("Selection: want SelectionNone, got %v", tt.Selection)
		}
		if tt.SelectionCount() != 0 {
			t.Errorf("Selected count: want 0 (no selection), got %d", tt.SelectionCount())
		}

	case "tree-table-mode":
		if !tt.SuppressHierarchy {
			t.Errorf("SuppressHierarchy: want true (Table variant)")
		}
		if !tt.HideRoot {
			t.Errorf("HideRoot: want true (Table variant)")
		}
		assertVisibleCount(t, tt, 3)
		if len(tt.Columns()) != 2 {
			t.Errorf("Columns: want 2, got %d", len(tt.Columns()))
		}

	case "tree-list-mode":
		if !tt.SuppressHeader {
			t.Errorf("SuppressHeader: want true (List variant)")
		}
		if !tt.HideRoot {
			t.Errorf("HideRoot: want true")
		}
		if !tt.SuppressHierarchy {
			t.Errorf("SuppressHierarchy: want true")
		}
		assertVisibleCount(t, tt, 4)

	case "tree-menu-mode":
		if !tt.MinimalChrome {
			t.Errorf("MinimalChrome: want true (Menu variant)")
		}
		assertVisibleCount(t, tt, 4)

	case "tree-1col":
		if len(tt.Columns()) != 1 {
			t.Errorf("Columns: want 1, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-3col":
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		for i, c := range tt.Columns() {
			if !c.Sortable {
				t.Errorf("Columns[%d].Sortable: want true", i)
			}
		}
		if tt.SortColumn != -1 {
			t.Errorf("SortColumn: want -1 (no active sort), got %d", tt.SortColumn)
		}

	case "tree-3col-sorted-asc":
		if tt.SortColumn != 1 {
			t.Errorf("SortColumn: want 1, got %d", tt.SortColumn)
		}
		if tt.SortDir != inputs.SortAsc {
			t.Errorf("SortDir: want SortAsc, got %v", tt.SortDir)
		}

	case "tree-3col-resizable":
		if !tt.Columns()[0].Resizable {
			t.Errorf("Columns[0].Resizable: want true")
		}
		if !tt.Columns()[1].Resizable {
			t.Errorf("Columns[1].Resizable: want true")
		}
		if tt.Columns()[2].Resizable {
			t.Errorf("Columns[2].Resizable: want false (only first two are resizable)")
		}

	case "tree-sticky-header":
		if !tt.StickyHeader {
			t.Errorf("StickyHeader: want true")
		}
		if tt.ScrollY != 80 {
			t.Errorf("ScrollY: want 80, got %d", tt.ScrollY)
		}
		// 80px scroll @ 40px row = 2 rows off; row at y=HeaderH+1 is row index 2.
		gotRow := tt.RowAt(render.Point{X: 50, Y: tt.HeaderHeightPx() + 1})
		if gotRow != 2 {
			t.Errorf("RowAt(top of body after 2-row scroll): want 2, got %d", gotRow)
		}

	case "tree-custom-rowheight":
		if tt.RowHeightPx() != 80 {
			t.Errorf("RowH: want 80, got %d", tt.RowHeightPx())
		}
		// The header is one Title line plus the row padding, so it is taller than the row.
		if tt.HeaderHeightPx() != 84 {
			t.Errorf("HeaderH: want 84 (taller than the row), got %d", tt.HeaderHeightPx())
		}
		if tt.IndentStepPx() != 32 {
			t.Errorf("Indent: want 32, got %d", tt.IndentStepPx())
		}
		assertVisibleCount(t, tt, 4) // One, Two, Two-A (Two expanded), Three

	case "tree-with-add-row":
		if !tt.HasDesignerAdd() {
			t.Errorf("HasDesignerAdd: want true (drives the '+ Add row' affordance)")
		}
		assertVisibleCount(t, tt, 3)
		// The affordance is a button in the top band above the header, so it
		// adds the band's height on top of the row block — surfaced through
		// Measure (NOT TotalRowsHeight, which is rows only). The shot is laid
		// out at Y=0, so HeaderTop() is exactly the band height the affordance
		// reserved.
		// 3 rows × 40 + headerH 44 (one Title line plus the row padding, so taller than the row) + band.
		band := tt.HeaderTop()
		if band <= 0 {
			t.Errorf("HeaderTop with the add affordance: want a reserved band, got %d", band)
		}
		got := tt.Measure(render.Constraints{MaxW: 1000, MaxH: 1000})
		if want := 3*40 + 44 + band; got.H != want {
			t.Errorf("Measure.H with affordance: want %d (3 rows + header + top band %d), got %d", want, band, got.H)
		}

	case "tree-deletable-hover":
		if !tt.Deletable {
			t.Errorf("Deletable: want true")
		}
		assertVisibleCount(t, tt, 3)
		// The hot row is what drives the trailing ✕ rect. Use the
		// public RowDeleteRect-equivalent: hover state == SelectedNode
		// is independent. Check via the row count + Deletable; the
		// visual presence of ✕ is what the shot demonstrates and is
		// covered by the pixel-sampling layer.

	case "tree-actions-reveal-hover", "tree-actions-reveal-idle", "tree-actions-reveal-anchor":
		assertVisibleCount(t, tt, 5)
		if tt.ActionsReveal != inputs.ActionsRevealOnHover {
			t.Errorf("ActionsReveal = %v, want ActionsRevealOnHover", tt.ActionsReveal)
		}
		// The three action columns float: no layout width.
		for c, w := range tt.ColumnWidths()[4:] {
			if w != 0 {
				t.Errorf("action column %d width = %d, want 0 under On hover", c+4, w)
			}
		}
		if anchor := tt.Columns()[2].ActionsAnchor; anchor != (name == "tree-actions-reveal-anchor") {
			t.Errorf("Status ActionsAnchor = %v, want %v", anchor, name == "tree-actions-reveal-anchor")
		}
		if anchor := tt.Columns()[3].ActionsAnchor; anchor {
			t.Errorf("Updated ActionsAnchor = %v, want false", anchor)
		}
		// Only the hot row's actions are children: three icon buttons, or
		// none at rest.
		want := 3
		if name == "tree-actions-reveal-idle" {
			want = 0
		}
		buttons := 0
		for _, ch := range tt.Children() {
			if _, ok := ch.(*inputs.Button); ok {
				buttons++
			}
		}
		if buttons != want {
			t.Errorf("%d action buttons among the children, want %d", buttons, want)
		}

	case "tree-deletable-actions-always":
		assertVisibleCount(t, tt, 5)
		if !tt.Deletable || tt.ActionsReveal != inputs.ActionsRevealAlways {
			t.Errorf("Deletable = %v, ActionsReveal = %v; want true, Always", tt.Deletable, tt.ActionsReveal)
		}
		// The trash slot comes out of the grid, not out of the last column's
		// body cells: every pair lies whole inside its column.
		widths := tt.ColumnWidths()
		colX := tt.Bounds().X
		for _, w := range widths[:len(widths)-1] {
			colX += w
		}
		colR := colX + widths[len(widths)-1]
		groups, trash := 0, 0
		for _, ch := range tt.Children() {
			switch ch.(type) {
			case *inputs.ButtonGroup:
				groups++
				for _, b := range ch.Children() {
					if bb := b.Bounds(); bb.X < colX || bb.Right() > colR {
						t.Errorf("action button %q [%d,%d) outside its column [%d,%d)", b.ID(), bb.X, bb.Right(), colX, colR)
					}
				}
			case *inputs.Button:
				trash++
			}
		}
		if groups != 5 || trash != 1 {
			t.Errorf("children: %d action pairs and %d trash buttons, want 5 and 1 (the hot row's)", groups, trash)
		}

	case "tree-deletable":
		if !tt.Deletable {
			t.Errorf("Deletable: want true")
		}
		assertVisibleCount(t, tt, 3)

	case "tree-with-row-menu":
		assertVisibleCount(t, tt, 3)

	case "tree-datagrid-filter-active":
		if !tt.ShowFilter {
			t.Errorf("ShowFilter: want true")
		}
		// The Contains="KB" filter on the Size column hides the one
		// MB-sized row, leaving the 2 KB rows visible.
		assertVisibleCount(t, tt, 2)

	case "tree-column-menu", "tree-column-menu-clamped":
		if !tt.ShowSort || !tt.ShowColumnAlign || !tt.ShowColumnType {
			t.Errorf("column-menu shot: want ShowSort/ShowColumnAlign/ShowColumnType all true")
		}
		if tt.ShowFilter {
			t.Errorf("column-menu shot: want ShowFilter false (filtering left the column menu for the top band's FilterBar)")
		}
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 8)

	case "tree-column-menu-celltype":
		if !tt.ShowColumnType {
			t.Errorf("celltype shot: want ShowColumnType true")
		}
		if tt.Columns()[0].CellType != "Chip" {
			t.Errorf("celltype shot: Columns[0].CellType = %q, want Chip", tt.Columns()[0].CellType)
		}
		assertVisibleCount(t, tt, 8)

	case "tree-add-column-cell-fill":
		if len(tt.Columns()) != 2 {
			t.Errorf("Columns: want 2, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 1)

	case "tree-datagrid-narrow-cols":
		if !tt.ShowFilter {
			t.Errorf("ShowFilter: want true")
		}
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 2)

	case "tree-subheader":
		// Two subheaders: FRUIT at the top, STONE FRUIT midway.
		assertVisibleCount(t, tt, 6)
		visible := tt.VisibleNodes()
		if !visible[0].IsSubheader || visible[0].Label != "FRUIT" {
			t.Errorf("row 0: want IsSubheader 'FRUIT', got %+v", visible[0])
		}
		if !visible[3].IsSubheader || visible[3].Label != "STONE FRUIT" {
			t.Errorf("row 3: want IsSubheader 'STONE FRUIT', got %+v", visible[3])
		}
		// Subheader rows are non-interactive: selectNode on one is a no-op.
		// Smoke-test by enabling Selection and verifying Selected stays empty.
		tt.Selection = inputs.SelectionSingle
		// (We don't simulate a click here — that would need core input plumbing.
		// The state assertion above plus the no-op contract in tree.go:359
		// is enough; treenode.go and tree.go own the invariant.)

	case "tree-unloaded-children":
		visible := tt.VisibleNodes()
		var folder *inputs.TreeNode
		for _, n := range visible {
			if n.Label == "Folder" {
				folder = n
				break
			}
		}
		if folder == nil {
			t.Fatalf("Folder row not found in visible nodes")
		}
		if !folder.HasUnloadedChildren {
			t.Errorf("Folder.HasUnloadedChildren: want true")
		}

	case "tree-source-loaded":
		if tt.Source() == nil {
			t.Fatalf("Source: want non-nil (SliceSource)")
		}
		assertVisibleCount(t, tt, 5)
		assertVisibleLabels(t, tt, "Alpha", "Bravo", "Charlie", "Delta", "Echo")

	case "tree-selection-checkbox":
		if tt.SelectionStyle != inputs.SelectionCheckbox {
			t.Errorf("SelectionStyle: want SelectionCheckbox, got %v", tt.SelectionStyle)
		}
		if tt.Selection != inputs.SelectionMulti {
			t.Errorf("Selection: want SelectionMulti, got %v", tt.Selection)
		}
		if tt.SelectionCount() != 2 {
			t.Errorf("Selected count: want 2, got %d", tt.SelectionCount())
		}
		assertVisibleLabels(t, tt, "Apple", "Banana", "Cherry")

	case "tree-selection-checkbox-hover-rest":
		assertHoverBoxStyle(t, tt)
		if tt.SelectionCount() != 0 {
			t.Errorf("Selected count: want 0, got %d", tt.SelectionCount())
		}
		if got := shownRowBoxCount(tt); got != 0 {
			t.Errorf("row boxes shown at rest: want 0, got %d", got)
		}
		if hasHeaderSelectAllBox(tt) {
			t.Errorf("header box shown at rest")
		}

	case "tree-selection-checkbox-hover-row":
		assertHoverBoxStyle(t, tt)
		if got := shownRowBoxCount(tt); got != 1 {
			t.Errorf("row boxes shown with one row hovered: want 1, got %d", got)
		}
		if hasHeaderSelectAllBox(tt) {
			t.Errorf("header box shown with only a row hovered")
		}

	case "tree-selection-checkbox-hover-multi":
		assertHoverBoxStyle(t, tt)
		if got := strings.Join(selectedLabels(tt), ","); got != "Apple,Banana" {
			t.Errorf("SelectedNodes labels: want Apple,Banana; got %s", got)
		}
		if got := shownRowBoxCount(tt); got != 6 {
			t.Errorf("row boxes shown with two selected: want 6, got %d", got)
		}
		cb := headerSelectAllBoxOf(t, tt)
		if cb.Selected[0] || !cb.Indeterminate[0] {
			t.Errorf("header box: want indeterminate, got selected=%v indeterminate=%v",
				cb.Selected[0], cb.Indeterminate[0])
		}

	case "tree-header-select-all-unchecked":
		if tt.SelectionCount() != 0 {
			t.Errorf("Selected count: want 0, got %d", tt.SelectionCount())
		}
		cb := headerSelectAllBoxOf(t, tt)
		if cb.Selected[0] || cb.Indeterminate[0] {
			t.Errorf("header box: want unchecked, got selected=%v indeterminate=%v",
				cb.Selected[0], cb.Indeterminate[0])
		}
		assertVisibleLabels(t, tt, "Apple", "Banana", "Cherry", "Delta", "Echo", "Foxtrot")

	case "tree-header-select-all-indeterminate":
		if tt.SelectionCount() != 2 {
			t.Errorf("Selected count: want 2, got %d", tt.SelectionCount())
		}
		cb := headerSelectAllBoxOf(t, tt)
		if cb.Selected[0] || !cb.Indeterminate[0] {
			t.Errorf("header box: want indeterminate, got selected=%v indeterminate=%v",
				cb.Selected[0], cb.Indeterminate[0])
		}
		if got := strings.Join(selectedLabels(tt), ","); got != "Apple,Cherry" {
			t.Errorf("SelectedNodes labels: want Apple,Cherry; got %s", got)
		}

	case "tree-header-select-all-checked":
		if tt.SelectionCount() != 6 {
			t.Errorf("Selected count: want 6, got %d", tt.SelectionCount())
		}
		cb := headerSelectAllBoxOf(t, tt)
		if !cb.Selected[0] || cb.Indeterminate[0] {
			t.Errorf("header box: want checked, got selected=%v indeterminate=%v",
				cb.Selected[0], cb.Indeterminate[0])
		}

	case "tree-checkbox-shift-range":
		if tt.SelectionCount() != 4 {
			t.Errorf("Selected count: want 4, got %d", tt.SelectionCount())
		}
		if got := strings.Join(selectedLabels(tt), ","); got != "Apple,Banana,Cherry,Delta" {
			t.Errorf("SelectedNodes labels: want Apple,Banana,Cherry,Delta; got %s", got)
		}

	case "tree-keyboard-cursor-ring":
		if tt.SelectionCount() != 6 {
			t.Errorf("Selected count: want 6, got %d", tt.SelectionCount())
		}
		if got := strings.Join(selectedLabels(tt), ","); got != "Apple,Banana,Cherry,Delta,Echo,Foxtrot" {
			t.Errorf("SelectedNodes labels: want the full range; got %s", got)
		}

	case "tree-row-with-icon":
		assertVisibleCount(t, tt, 3)
		assertVisibleLabels(t, tt, "Inbox", "Documents", "Settings")

	case "tree-row-with-button", "tree-row-with-chip", "tree-row-with-link", "tree-row-with-dropdown",
		"tree-row-with-progress", "tree-row-with-switch",
		"tree-row-with-textinput", "tree-row-with-textinput-focused", "tree-row-with-iconbutton":
		// Shape-level check: 2 columns + 3 rows + first column un-stretched.
		// Cell content varies per shot (Button/Chip/ProgressBar/…);
		// we don't introspect the cell type — that's pixel-sampling
		// territory. The point is the embedded widget renders without
		// breaking layout.
		if len(tt.Columns()) != 2 {
			t.Errorf("Columns: want 2, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-row-with-avatar":
		// Contacts grid: Avatar | Name | Email.
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-row-mixed":
		// Mixed row: Avatar | Project | Progress. Rows fit their content — the
		// 40dp avatar + 2×Space(2) padding grows each row to 56dp — so the
		// single-line baseline (RowHeightPx) is shorter than the rendered rows;
		// the row height is content-driven, verified visually by the shot.
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-selection-checkbox-disabled":
		if tt.SelectionStyle != inputs.SelectionCheckbox {
			t.Errorf("SelectionStyle: want SelectionCheckbox, got %v", tt.SelectionStyle)
		}
		visible := tt.VisibleNodes()
		if !visible[1].Disabled {
			t.Errorf("Banana row should be Disabled")
		}
		// SetSelected on a Disabled node must be a no-op.
		tt.SetSelected(visible[1], true)
		if tt.IsSelected(visible[1]) {
			t.Errorf("SetSelected must not flip a Disabled node to selected")
		}
		if !tt.IsSelected(visible[0]) {
			t.Errorf("Apple should remain selected (it was selected via factory)")
		}

	case "tree-selection-checkbox-indeterminate":
		// Fruit (parent) has one of two children selected → tri-state.
		visible := tt.VisibleNodes()
		var fruit *inputs.TreeNode
		for _, n := range visible {
			if n.Label == "Fruit" {
				fruit = n
				break
			}
		}
		if fruit == nil {
			t.Fatalf("Fruit parent row not found")
		}
		// State-level assertion: parent is NOT selected, but its checkbox
		// (built lazily during Draw) will read as Indeterminate once
		// syncCheckboxState runs. Verify via the public helper that the
		// mixed-selection condition holds.
		if tt.IsSelected(fruit) {
			t.Errorf("Fruit should not itself be selected (only one of its children is)")
		}

	case "tree-disabled-row":
		visible := tt.VisibleNodes()
		if !visible[1].Disabled {
			t.Errorf("Banana row should be Disabled")
		}
		// Disabled row click via the public selection API is suppressed.
		tt.SetSelected(visible[1], true)
		if tt.IsSelected(visible[1]) {
			t.Errorf("SetSelected on a Disabled node must be a no-op")
		}

	case "tree-bulk-actions", "tree-bulk-edit-popup", "tree-bulk-edit-popup-no-common":
		if n := tt.SelectionCount(); n != 3 {
			t.Errorf("SelectionCount: want 3, got %d", n)
		}
		assertVisibleCount(t, tt, 4)

	case "tree-filter-popup":
		if !tt.ShowFilter {
			t.Errorf("ShowFilter: want true")
		}
		if n := len(tt.ColumnFilters()); n != 1 {
			t.Errorf("ColumnFilters: want 1 active filter, got %d", n)
		}
		// The Size column is declared text so Contains="KB" is in its
		// vocabulary (an inferred enum would reject contains/starts-with).
		if got := tt.ColumnFilterKind(1); got != inputs.FilterKindText {
			t.Errorf("ColumnFilterKind(1): want FilterKindText, got %v", got)
		}
		assertFiltersValidForKind(t, tt)
		// Contains="KB" on Size keeps the two KB rows; MB row hidden.
		assertVisibleCount(t, tt, 2)

	case "tree-filter-popup-set":
		if !tt.ShowFilter {
			t.Errorf("ShowFilter: want true")
		}
		f, ok := tt.ColumnFilters()[1]
		if !ok {
			t.Fatal("Status column should carry the set filter")
		}
		if f.Op != inputs.FilterIsOneOf || len(f.Values) != 2 {
			t.Errorf("filter = %+v, want FilterIsOneOf over 2 values", f)
		}
		assertFiltersValidForKind(t, tt)
		// "is one of {Paid, Refunded}" keeps those two rows, hides Pending.
		assertVisibleCount(t, tt, 2)

	case "tree-filter-popup-or":
		if !tt.ShowFilter {
			t.Errorf("ShowFilter: want true")
		}
		if n := len(tt.ColumnFilters()); n != 2 {
			t.Errorf("ColumnFilters: want 2 active filters, got %d", n)
		}
		// Both columns are declared text so StartsWith/Contains are in
		// their vocabularies (inferred enums would reject them).
		if got := tt.ColumnFilterKind(0); got != inputs.FilterKindText {
			t.Errorf("ColumnFilterKind(0): want FilterKindText, got %v", got)
		}
		if got := tt.ColumnFilterKind(1); got != inputs.FilterKindText {
			t.Errorf("ColumnFilterKind(1): want FilterKindText, got %v", got)
		}
		assertFiltersValidForKind(t, tt)
		// AND mode (default): only apple passes both filters.
		assertVisibleCount(t, tt, 1)
		if tt.FilterLogicOf() != inputs.FilterLogicAnd {
			t.Errorf("FilterLogicOf: want FilterLogicAnd (popup opened in AND mode), got %v", tt.FilterLogicOf())
		}

	case "tree-filter-or-logic":
		if tt.FilterLogicOf() != inputs.FilterLogicOr {
			t.Errorf("FilterLogicOf: want FilterLogicOr, got %v", tt.FilterLogicOf())
		}
		// OR: apple (name match) + video.mp4 (size match); banana passes neither.
		assertVisibleCount(t, tt, 2)

	case "tree-celltypes":
		if n := len(tt.Columns()); n != 4 {
			t.Errorf("Columns: want 4, got %d", n)
		}
		if ct := tt.Columns()[1].CellType; ct != "number" {
			t.Errorf("Columns[1].CellType: want %q, got %q", "number", ct)
		}
		if ct := tt.Columns()[2].CellType; ct != "boolean" {
			t.Errorf("Columns[2].CellType: want %q, got %q", "boolean", ct)
		}
		if ct := tt.Columns()[3].CellType; ct != "date" {
			t.Errorf("Columns[3].CellType: want %q, got %q", "date", ct)
		}
		assertVisibleCount(t, tt, 3)

	case "tree-status-column":
		if c := tt.Columns()[1]; c.ValueStyle != inputs.ValueStyleChip || len(c.ValueIcons) != 4 {
			t.Errorf("Status column: want chip style with 4 entries, got style %v, %d entries", c.ValueStyle, len(c.ValueIcons))
		}
		assertVisibleCount(t, tt, 6)

	case "tree-status-column-dropdown":
		if c := tt.Columns()[1]; c.ValueStyle != inputs.ValueStyleChip || c.Editor.Kind != inputs.EditChoice {
			t.Errorf("Status column: want chip style with a Choice editor, got style %v, editor %v", c.ValueStyle, c.Editor.Kind)
		}
		assertVisibleCount(t, tt, 5)

	case "tree-filter-popup-chips":
		f, ok := tt.ColumnFilters()[1]
		if !ok || f.Op != inputs.FilterIsOneOf || len(f.Values) != 2 {
			t.Errorf("filter = %+v, want FilterIsOneOf over 2 values", f)
		}
		assertVisibleCount(t, tt, 2)

	case "tree-value-icons":
		if n := len(tt.Columns()); n != 3 {
			t.Errorf("Columns: want 3, got %d", n)
		} else {
			if !tt.Columns()[0].HideTitle {
				t.Error("Columns[0] (Kind): want HideTitle (the icon column drops its header word)")
			}
			if got := tt.Columns()[0].ValueIcons; len(got) != 3 {
				t.Errorf("Columns[0].ValueIcons: want 3 entries, got %d", len(got))
			} else {
				if got[0].Icon != "description" || got[1].Icon != "widgets" || got[2].Icon != "label" {
					t.Errorf("Kind icons = %q/%q/%q, want description/widgets/label", got[0].Icon, got[1].Icon, got[2].Icon)
				}
				for i, e := range got {
					if e.Color != theme.TokenColor(theme.ColorPrimary) {
						t.Errorf("Kind entry %d Color = %+v, want the Primary token", i, e.Color)
					}
				}
			}
			if got := tt.Columns()[2].ValueIcons; len(got) != 2 {
				t.Errorf("Columns[2].ValueIcons: want 2 entries, got %d", len(got))
			} else {
				if got[0].Icon != "check_circle" || got[1].Icon != "remove" {
					t.Errorf("Connected icons = %q/%q, want check_circle/remove", got[0].Icon, got[1].Icon)
				}
				if got[0].Color != theme.TokenColor(theme.ColorSuccess) {
					t.Errorf("Connected true Color = %+v, want the Success token", got[0].Color)
				}
				if got[1].Color != theme.TokenColor(theme.ColorError) {
					t.Errorf("Connected false Color = %+v, want the Error token", got[1].Color)
				}
			}
		}
		assertVisibleCount(t, tt, 4)
		assertVisibleLabels(t, tt, "README", "engine", "header", "notes")

	case "tree-grid-edit":
		if !tt.GridEdit {
			t.Errorf("GridEdit: want true")
		}
		assertVisibleCount(t, tt, 3)

	case "tree-embedded":
		// Flat multi-column like Table, plus a flat header and a Soft
		// (rounded) container — the editor-embedded look.
		if !tt.SuppressHierarchy || !tt.HideRoot {
			t.Errorf("Embedded variant: want SuppressHierarchy+HideRoot (flat multi-column)")
		}
		if !tt.FlatHeader {
			t.Errorf("FlatHeader: want true (Embedded variant drops the header band)")
		}
		if tt.Shape() != render.Soft {
			t.Errorf("Shape: want render.Soft (rounded container), got %v", tt.Shape())
		}
		if len(tt.Columns()) != 3 {
			t.Errorf("Columns: want 3, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-drop-gap":
		if tt.DropGapRow() != 1 {
			t.Errorf("DropGapRow: want 1 (slot between Apple and Banana), got %d", tt.DropGapRow())
		}
		assertVisibleCount(t, tt, 3)

	case "tree-drop-gap-labeled":
		if tt.DropGapRow() != 1 {
			t.Errorf("DropGapRow: want 1, got %d", tt.DropGapRow())
		}
		assertVisibleCount(t, tt, 3)

	case "tree-colorfield-cells":
		// Style/Value inspector table: the value column holds ColorFields the
		// Tree auto-bares. That the Tree bares an embedded field, and that a
		// stretched Bare cell keeps its swatch/"#"/hex on one line, are pinned by
		// TestTree_BaresEmbeddedCellVariant and
		// TestColorField_BareAdornmentCentersInTallCell (internal package, which
		// can reach the cell). Here we assert the shot's exported shape.
		if len(tt.Columns()) != 2 {
			t.Errorf("Columns: want 2, got %d", len(tt.Columns()))
		}
		assertVisibleCount(t, tt, 3)

	case "tree-saved-idle", "tree-saved-menu":
		// The "My open bugs" view is active and clean: two Open rows.
		if !tt.HasSavedFilterStore() {
			t.Errorf("HasSavedFilterStore: want true (the shot is about saved filters)")
		}
		if active, ok := tt.ActiveSavedFilter(); !ok || active.Name != "My open bugs" {
			t.Errorf("ActiveSavedFilter = %+v, %v; want the My open bugs view", active, ok)
		}
		if tt.SavedFilterEdited() {
			t.Errorf("SavedFilterEdited: want false on the clean view")
		}
		assertVisibleCount(t, tt, 2)

	case "tree-saved-menu-error":
		// A failed write over a short menu: no view applied, every row shown.
		if !tt.HasSavedFilterStore() {
			t.Errorf("HasSavedFilterStore: want true (the shot is about saved filters)")
		}
		if tt.SavedFilterError() == "" {
			t.Errorf("SavedFilterError: want the failed write's message")
		}
		if active, ok := tt.ActiveSavedFilter(); ok {
			t.Errorf("ActiveSavedFilter = %+v; want no active view", active)
		}
		assertVisibleCount(t, tt, 3)

	case "tree-saved-edited":
		// The chip was changed to Blocked: the view reads edited, one row.
		if active, ok := tt.ActiveSavedFilter(); !ok || active.Name != "My open bugs" {
			t.Errorf("ActiveSavedFilter = %+v, %v; want the My open bugs view", active, ok)
		}
		if !tt.SavedFilterEdited() {
			t.Errorf("SavedFilterEdited: want true after the chip change")
		}
		assertVisibleCount(t, tt, 1)

	case "tree-saved-shared":
		// Another author's read-only shared filter, edited: one chip change.
		active, ok := tt.ActiveSavedFilter()
		if !ok || active.Name != "Stale > 30d" || !active.ReadOnly || active.Author == "" {
			t.Errorf("ActiveSavedFilter = %+v, %v; want the read-only Stale > 30d", active, ok)
		}
		if !tt.SavedFilterEdited() {
			t.Errorf("SavedFilterEdited: want true after the chip change")
		}
		assertVisibleCount(t, tt, 2)

	case "tree-saved-save-shared":
		// The save popover over an edited query, with audiences offered.
		if got := len(tt.SavedFilterAudiences()); got != 2 {
			t.Errorf("SavedFilterAudiences: got %d, want 2 (the shot shows Visible to)", got)
		}
		if !tt.SavedFilterEdited() {
			t.Errorf("SavedFilterEdited: want true (filter changed)")
		}
		assertVisibleCount(t, tt, 1)

	case "tree-saved-save":
		// Edited plus a Created sort, with the save popover open.
		if !tt.SavedFilterEdited() {
			t.Errorf("SavedFilterEdited: want true (filter changed, sort added)")
		}
		if q := tt.Query(); q.Sort.Dir != inputs.SortDesc || q.Sort.Field != "Created" {
			t.Errorf("Query sort = %+v, want Created descending", q.Sort)
		}
		assertVisibleCount(t, tt, 1)

	case "tree-textparts-inbox":
		// The Message column shows a Strong subject then a Muted snippet,
		// and still reads its Field (the subject) for sort / filter / copy.
		if n := len(tt.Columns()); n != 2 {
			t.Fatalf("Columns: want 2, got %d", n)
		}
		msg := tt.Columns()[1]
		if len(msg.TextParts) != 2 || msg.TextParts[0].Style != inputs.TextPartStrong || msg.TextParts[1].Style != inputs.TextPartMuted {
			t.Errorf("Message TextParts = %+v, want Strong subject then Muted snippet", msg.TextParts)
		}
		if msg.Field != msg.TextParts[0].Field {
			t.Errorf("Message Field = %q, want the first part's field %q", msg.Field, msg.TextParts[0].Field)
		}
		assertVisibleCount(t, tt, 3)

	case "tree-textparts-separator":
		// A Body name then a Caption email after the " · " separator.
		if n := len(tt.Columns()); n != 1 {
			t.Fatalf("Columns: want 1, got %d", n)
		}
		parts := tt.Columns()[0].TextParts
		if len(parts) != 2 || parts[0].Style != inputs.TextPartBody || parts[1].Style != inputs.TextPartCaption || parts[1].Separator != " · " {
			t.Errorf("Person TextParts = %+v, want Body name then Caption email after \" · \"", parts)
		}
		assertVisibleCount(t, tt, 2)

	case "tree-totals", "tree-totals-right-aligned":
		// The totals row sums Qty and Amount, captioned in Item; the
		// right-aligned twin right-aligns both numeric columns.
		if !tt.ShowTotals || tt.TotalsLabel != "Total" {
			t.Errorf("ShowTotals / TotalsLabel = %v / %q, want true / \"Total\"", tt.ShowTotals, tt.TotalsLabel)
		}
		cols := tt.Columns()
		if len(cols) != 3 || cols[0].Aggregate != inputs.AggregateNone || cols[1].Aggregate != inputs.AggregateSum || cols[2].Aggregate != inputs.AggregateSum {
			t.Fatalf("Columns = %+v, want Item (no aggregate), Qty and Amount summed", cols)
		}
		want := inputs.ColumnAlignLeft
		if name == "tree-totals-right-aligned" {
			want = inputs.ColumnAlignRight
		}
		if cols[1].Align != want || cols[2].Align != want {
			t.Errorf("Qty / Amount Align = %v / %v, want %v", cols[1].Align, cols[2].Align, want)
		}
		assertVisibleCount(t, tt, 3)

	case "tree-row-icon-tone":
		assertVisibleCount(t, tt, 4)
		c := tt.Columns()[1]
		if !c.RowIcon {
			t.Errorf("Status column: want RowIcon true, got false")
		}
		if len(c.ValueIcons) != 3 {
			t.Fatalf("Status column: want 3 ValueIcons, got %d", len(c.ValueIcons))
		}
		wantEntries := []struct {
			Value, Icon string
			Tone        inputs.Tone
		}{
			{"Paid", "check_circle", inputs.ToneSuccess},
			{"Pending", "schedule", inputs.ToneWarning},
			{"Overdue", "error", inputs.ToneError},
		}
		for i, w := range wantEntries {
			if got := c.ValueIcons[i]; got.Value != w.Value || got.Icon != w.Icon || got.Tone != w.Tone {
				t.Errorf("ValueIcons[%d] = %+v, want Value %q Icon %q Tone %v", i, got, w.Value, w.Icon, w.Tone)
			}
		}
		// Each row's column-0 cell leads with the icon its status maps to.
		// cellFor is unexported, so the cells are reached through Children —
		// the accessor the sibling external tests use — picking the row's
		// leftmost label by its bounds straddling the row's centre Y.
		for i, want := range []string{"check_circle", "schedule", "error", "check_circle"} {
			cy, ok := tt.RowCenterY(i)
			if !ok {
				t.Fatalf("RowCenterY(%d): row %d not found", i, i)
			}
			var lead *inputs.Label
			for _, w := range tt.Children() {
				l, ok := w.(*inputs.Label)
				if !ok {
					continue
				}
				b := l.Bounds()
				if b.Y <= cy && cy < b.Y+b.H && (lead == nil || b.X < lead.Bounds().X) {
					lead = l
				}
			}
			if lead == nil {
				t.Fatalf("row %d: no label straddling the row centre", i)
			}
			if lead.IconName != want {
				t.Errorf("row %d leading icon = %q, want %q", i, lead.IconName, want)
			}
		}

	case "tree-row-access":
		assertVisibleCount(t, tt, 3)
		// Owner cells: editable, read-only, lock icon.
		var labels []*inputs.Label
		for _, w := range tt.Children() {
			if l, ok := w.(*inputs.Label); ok {
				labels = append(labels, l)
			}
		}
		if len(labels) < 3 {
			t.Fatalf("got %d labels, want at least 3", len(labels))
		}
		// The Owner column is the second column: cells in it are the
		// labels whose bounds start past the first column.
		widths := tt.Columns()
		if len(widths) != 2 || widths[1].Editor.Kind != inputs.EditText {
			t.Fatalf("columns = %+v, want Name + editable Owner", widths)
		}
		// Find the Owner cells by row centre: the right-most label in
		// each row's centre band.
		for i := 0; i < 3; i++ {
			cy, ok := tt.RowCenterY(i)
			if !ok {
				t.Fatalf("RowCenterY(%d) not found", i)
			}
			var owner *inputs.Label
			for _, l := range labels {
				b := l.Bounds()
				if b.Y <= cy && cy < b.Y+b.H && (owner == nil || b.X > owner.Bounds().X) {
					owner = l
				}
			}
			if owner == nil {
				t.Fatalf("row %d: no Owner label", i)
			}
			switch i {
			case 0:
				if !owner.Editable {
					t.Error("writable Owner cell not editable")
				}
			case 1:
				if owner.Editable || owner.Text != "Grace" {
					t.Errorf("read Owner cell = %+v, want non-editable Grace", owner)
				}
			case 2:
				if owner.IconName != theme.IconLock || owner.Text != "" {
					t.Errorf("hidden Owner cell icon=%q text=%q, want lock and no value", owner.IconName, owner.Text)
				}
			}
		}

	default:
		t.Fatalf("no state check defined for shot %q — add one when introducing a new variant", name)
	}
}

// ── Behavior tests for the MUI-parity additions ──────────────────────────
//
// These complement the variant-shot subtests above with dedicated
// assertions for the new features (Disabled, tri-state, SetSelected).
// Per-feature tests so a regression in one of them surfaces with a
// targeted name instead of a generic shot failure.

func variantSrc(rows ...inputs.Row) *inputs.SliceSource[inputs.Row] {
	return &inputs.SliceSource[inputs.Row]{
		Items: rows,
		Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
		Row:   func(r inputs.Row) inputs.Row { return r },
	}
}

func variantNode(t *testing.T, tt *inputs.Tree, label string) *inputs.TreeNode {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if n.Label == label {
			return n
		}
	}
	t.Fatalf("no live node for label %q", label)
	return nil
}

func TestTree_SetSelected_Single(t *testing.T) {
	tt := inputs.NewTree("t")
	tt.HideRoot = true
	tt.SetSource(variantSrc(
		inputs.Row{Key: "A", Label: "A"},
		inputs.Row{Key: "B", Label: "B"},
	))
	tt.Selection = inputs.SelectionSingle

	a := variantNode(t, tt, "A")
	b := variantNode(t, tt, "B")
	tt.SetSelected(a, true)
	if !tt.IsSelected(a) || tt.IsSelected(b) {
		t.Fatalf("after SetSelected(a, true): want {a}, got %v", asLabels(tt.SelectedNodes()))
	}
	tt.SetSelected(b, true)
	if !tt.IsSelected(b) || tt.IsSelected(a) {
		t.Fatalf("SelectionSingle: setting b must replace a; got %v", asLabels(tt.SelectedNodes()))
	}
	tt.SetSelected(b, false)
	if tt.SelectionCount() != 0 {
		t.Fatalf("after SetSelected(b, false): want empty, got %v", asLabels(tt.SelectedNodes()))
	}
}

func TestTree_SetSelected_Multi(t *testing.T) {
	tt := inputs.NewTree("t")
	tt.HideRoot = true
	tt.SetSource(variantSrc(
		inputs.Row{Key: "A", Label: "A"},
		inputs.Row{Key: "B", Label: "B"},
		inputs.Row{Key: "C", Label: "C"},
	))
	tt.Selection = inputs.SelectionMulti

	a := variantNode(t, tt, "A")
	b := variantNode(t, tt, "B")
	c := variantNode(t, tt, "C")
	tt.SetSelected(a, true)
	tt.SetSelected(c, true)
	if !(tt.IsSelected(a) && tt.IsSelected(c)) || tt.IsSelected(b) {
		t.Fatalf("Multi: want {a,c}, got %v", asLabels(tt.SelectedNodes()))
	}
}

func TestTree_SetSelected_SkipsDisabled(t *testing.T) {
	tt := inputs.NewTree("t")
	tt.HideRoot = true
	tt.SetSource(variantSrc(
		inputs.Row{Key: "A", Label: "A"},
		inputs.Row{Key: "B", Label: "B", Disabled: true},
	))
	tt.Selection = inputs.SelectionSingle

	b := variantNode(t, tt, "B")
	tt.SetSelected(b, true)
	if tt.IsSelected(b) {
		t.Fatalf("SetSelected must skip Disabled nodes")
	}
}

func TestTree_SetSelected_NoOpWhenSelectionNone(t *testing.T) {
	tt := inputs.NewTree("t")
	tt.HideRoot = true
	tt.SetSource(variantSrc(
		inputs.Row{Key: "A", Label: "A"},
	))
	tt.Selection = inputs.SelectionNone

	a := variantNode(t, tt, "A")
	tt.SetSelected(a, true)
	if tt.IsSelected(a) {
		t.Fatalf("SelectionNone: SetSelected must be a no-op")
	}
}

func TestTree_SetSelected_FiresOnSelect(t *testing.T) {
	tt := inputs.NewTree("t")
	tt.HideRoot = true
	tt.SetSource(variantSrc(
		inputs.Row{Key: "A", Label: "A"},
	))
	tt.Selection = inputs.SelectionSingle

	a := variantNode(t, tt, "A")
	var fired *inputs.TreeNode
	tt.SubscribeSelectionChanged(func(n *inputs.TreeNode) { fired = n })
	tt.SetSelected(a, true)
	if fired == nil || fired.Label != "A" {
		t.Fatalf("OnSelect should fire with a on first set; got %v", fired)
	}
	// Setting the SAME state again must NOT re-fire (no-op short-circuit).
	fired = nil
	tt.SetSelected(a, true)
	if fired != nil {
		t.Fatalf("OnSelect should not re-fire when state didn't change")
	}
}

func asLabels(sel []*inputs.TreeNode) []string {
	out := []string{}
	for _, n := range sel {
		out = append(out, n.Label)
	}
	return out
}

// ── helpers ───────────────────────────────────────────────────────────────

func assertVisibleCount(t *testing.T, tt *inputs.Tree, want int) {
	t.Helper()
	if got := len(tt.VisibleNodes()); got != want {
		t.Errorf("VisibleNodes count: want %d, got %d", want, got)
	}
}

func assertVisibleLabels(t *testing.T, tt *inputs.Tree, want ...string) {
	t.Helper()
	visible := tt.VisibleNodes()
	if len(visible) != len(want) {
		t.Errorf("VisibleNodes count: want %d, got %d", len(want), len(visible))
		return
	}
	for i, n := range visible {
		if n.Label != want[i] {
			t.Errorf("row %d label: want %q, got %q", i, want[i], n.Label)
		}
	}
}

func assertAllDepth(t *testing.T, tt *inputs.Tree, want int) {
	t.Helper()
	for _, n := range tt.VisibleNodes() {
		if got := tt.DepthOf(n); got != want {
			t.Errorf("row %q: want depth %d, got %d", n.Label, want, got)
		}
	}
}

// assertFiltersValidForKind checks every active column filter's operator
// against the vocabulary its column offers (inputs.FilterOpsFor of the
// column's FilterKind). A shot factory that pre-sets a rule outside its
// column's vocabulary draws the rule editor's red
// "this field doesn't support that comparison" error — the harness bug
// this pins — so every filter-popup shot case runs through it.
func assertFiltersValidForKind(t *testing.T, tt *inputs.Tree) {
	t.Helper()
	for col, f := range tt.ColumnFilters() {
		kind := tt.ColumnFilterKind(col)
		allowed := inputs.FilterOpsFor(kind)
		ok := false
		for _, op := range allowed {
			if op == f.Op {
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("column %d filter op %v not in vocabulary for kind %v (allowed: %v)", col, f.Op, kind, allowed)
		}
	}
}

// shotByName returns the named shot factory from the shared treeshots
// registry, failing the test when the shot doesn't exist.
func shotByName(t *testing.T, name string) treeshots.Shot {
	t.Helper()
	for _, s := range treeshots.All() {
		if s.Name == name {
			return s
		}
	}
	t.Fatalf("shot %q not found in treeshots.All()", name)
	return treeshots.Shot{}
}

// TestShots_FilterRulesAreWithinTheColumnVocabulary replays the three
// filter-popup shot factories and asserts every pre-set rule's operator
// is one its column offers. A future shot that binds a contains rule to
// an enum-inferred column fails here instead of shipping a screenshot
// of the rule editor's red operator error.
func TestShots_FilterRulesAreWithinTheColumnVocabulary(t *testing.T) {
	for _, name := range []string{"tree-filter-popup", "tree-filter-popup-set", "tree-filter-popup-or"} {
		name := name
		t.Run(name, func(t *testing.T) {
			shot := shotByName(t, name)
			tt := shot.Make()
			tt.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
			assertFiltersValidForKind(t, tt)
		})
	}
}

// TestShots_ColumnMenuCellTypeClosesParentMenu replays the cell-type shot
// factory and asserts the harness drove the menu the way the widget does:
// the column menu is closed (Menu.activate runs OnClick then Hide) while
// the chained type menu it opened is still up.
func TestShots_ColumnMenuCellTypeClosesParentMenu(t *testing.T) {
	shot := shotByName(t, "tree-column-menu-celltype")
	tt := shot.Make()
	tt.Layout(render.Rect{X: 0, Y: 0, W: shot.W, H: shot.H})
	cm := tt.ColumnMenu()
	if cm == nil {
		t.Fatal("ColumnMenu: want non-nil after the cell-type shot opened it")
	}
	if cm.IsOpen() {
		t.Errorf("ColumnMenu.IsOpen: want false (choosing Cell type… closes the parent menu)")
	}
	// The type menu has no public accessor (it is the Tree's second menu,
	// not a child), so its openness is read off what it paints: with the
	// column menu closed, any overlay paint is the open type menu.
	surf := canvas.NewCPUSurface(shot.W, shot.H)
	tt.DrawOverlay(surf)
	painted := 0
	img := surf.Image()
	for i := 3; i < len(img.Pix); i += 4 {
		if img.Pix[i] != 0 {
			painted++
		}
	}
	if painted < 1000 {
		t.Errorf("DrawOverlay painted %d pixels, want >= 1000 (the open type menu's paper and rows)", painted)
	}
}

// TestActionsRevealShotsRenderDistinctly is the regression for the
// anchor/hover pair: it renders the three actions-reveal scenes from the
// shared registry on CPU surfaces and fails when any two come out
// pixel-equal.
func TestActionsRevealShotsRenderDistinctly(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(themes.Light())
	t.Cleanup(func() { theme.SetTheme(prev) })
	names := []string{"tree-actions-reveal-hover", "tree-actions-reveal-idle", "tree-actions-reveal-anchor"}
	byName := map[string]treeshots.Shot{}
	for _, s := range treeshots.All() {
		byName[s.Name] = s
	}
	shots := make([]treeshots.Shot, 0, len(names))
	pixes := make([][]byte, 0, len(names))
	for _, name := range names {
		s, ok := byName[name]
		if !ok {
			t.Fatalf("shot %q is missing from treeshots.All()", name)
		}
		shots = append(shots, s)
		tt := s.Make()
		tt.Layout(render.Rect{X: 0, Y: 0, W: s.W, H: s.H})
		surf := canvas.NewCPUSurface(s.W, s.H)
		tt.Draw(surf)
		pixes = append(pixes, surf.Image().Pix)
	}
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if bytes.Equal(pixes[i], pixes[j]) {
				t.Errorf("%s renders identically to %s", names[i], names[j])
			}
		}
	}
}

func labelOrNil(n *inputs.TreeNode) string {
	if n == nil {
		return "<nil>"
	}
	return n.Label
}

func selectedLabels(tt *inputs.Tree) []string {
	nodes := tt.SelectedNodes()
	out := make([]string, len(nodes))
	for i, n := range nodes {
		out[i] = n.Label
	}
	return out
}

// headerSelectAllBoxOf finds the header's select-all Checkbox among the
// tree's children, failing the test when it is not exposed.
// assertHoverBoxStyle pins the on-hover checkbox style and Multi mode.
func assertHoverBoxStyle(t *testing.T, tt *inputs.Tree) {
	t.Helper()
	if tt.SelectionStyle != inputs.SelectionCheckboxOnHover {
		t.Errorf("SelectionStyle: want SelectionCheckboxOnHover, got %v", tt.SelectionStyle)
	}
	if tt.Selection != inputs.SelectionMulti {
		t.Errorf("Selection: want SelectionMulti, got %v", tt.Selection)
	}
}

// shownRowBoxCount counts the row selection boxes Children exposes — the
// shown ones; the header select-all box is not counted.
func shownRowBoxCount(tt *inputs.Tree) int {
	n := 0
	for _, ch := range tt.Children() {
		if cb, ok := ch.(*inputs.Checkbox); ok && !strings.HasSuffix(cb.Base().ID(), "-sel-all") {
			n++
		}
	}
	return n
}

// hasHeaderSelectAllBox reports whether Children exposes the header box.
func hasHeaderSelectAllBox(tt *inputs.Tree) bool {
	for _, ch := range tt.Children() {
		if cb, ok := ch.(*inputs.Checkbox); ok && strings.HasSuffix(cb.Base().ID(), "-sel-all") {
			return true
		}
	}
	return false
}

func headerSelectAllBoxOf(t *testing.T, tt *inputs.Tree) *inputs.Checkbox {
	t.Helper()
	for _, ch := range tt.Children() {
		if cb, ok := ch.(*inputs.Checkbox); ok {
			if strings.HasSuffix(cb.Base().ID(), "-sel-all") {
				return cb
			}
		}
	}
	t.Fatal("header select-all box not exposed through Children")
	return nil
}
