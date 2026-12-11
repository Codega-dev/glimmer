package inputs

import (
	"bytes"
	"image"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// iconPairTree builds a Deletable Table, 640 wide, whose last column is an
// action column at a fixed 88px: each cell a ButtonGroup of two icon buttons
// (edit, archive). The two data columns grow, so the columns fill the grid.
func iconPairTree(t *testing.T, rows int) *Tree {
	t.Helper()
	cellTemplateTheme(t)
	tt := NewTree("pair")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = true
	tt.SetColumns([]TreeColumn{
		{Title: "Name", Field: "name"},
		{Title: "Owner", Field: "owner"},
		{Title: "Actions", HideTitle: true, CellType: "action", Sizing: ColumnFixed, Width: 88},
	})
	tt.Designer.CellFromType = func(n *TreeNode, col int, typeName string) core.Widget {
		g := NewButtonGroup(tt.cellID(n, col), theme.ButtonText)
		for i, icon := range []string{theme.IconEdit, "archive"} {
			b := g.AddActionButton(tt.cellID(n, col)+"-"+strconv.Itoa(i), "", func() { tt.FireRowAction(col, n) })
			g.SetButtonVariant(b, theme.ButtonIcon)
			b.SetStartIcon(icon)
		}
		return g
	}
	tt.SetSource(revealRows(rows))
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 240})
	return tt
}

// revealRows is a SliceSource of n rows with name / owner / status / updated
// fields.
func revealRows(n int) *SliceSource[Row] {
	items := make([]Row, n)
	for i := range items {
		name := "row" + strconv.Itoa(i)
		rec := map[string]any{"name": name, "owner": "owner" + strconv.Itoa(i), "status": "Open", "updated": "Nov " + strconv.Itoa(10+i)}
		items[i] = Row{Key: RowKey(name), Label: name, Texts: []string{name, rec["owner"].(string)}, Record: rec}
	}
	return &SliceSource[Row]{
		Items: items,
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	}
}

func rectInside(in, out render.Rect) bool {
	return in.X >= out.X && in.Y >= out.Y && in.Right() <= out.Right() && in.Bottom() <= out.Bottom()
}

// TestDeletableActionColumnNotClipped is the regression for an action column
// last in a Deletable Tree: the trash slot used to come out of the last
// column's BODY cells only, so they were 28px narrower than the header and the
// second icon of every row's pair was cut. Now the slot comes out of the width
// columnWidths distributes, for header and body alike.
func TestDeletableActionColumnNotClipped(t *testing.T) {
	tt := iconPairTree(t, 3)
	const col = 2
	hx, hw := tt.headerColBounds(col)
	for row := range tt.VisibleNodes() {
		cell := tt.columnRectInRow(col, row)
		if cell.X != hx || cell.W != hw {
			t.Errorf("row %d: action cell X=%d W=%d, header X=%d W=%d; header and body must agree", row, cell.X, cell.W, hx, hw)
		}
		g, ok := tt.cellFor(tt.VisibleNodes()[row], col).(*ButtonGroup)
		if !ok {
			t.Fatalf("row %d: action cell is %T, want the *ButtonGroup", row, tt.cellFor(tt.VisibleNodes()[row], col))
		}
		buttons := 0
		for _, ch := range g.Children() {
			b, ok := ch.(*Button)
			if !ok || !b.IsVisible() {
				continue
			}
			buttons++
			if bb := b.Bounds(); bb.IsEmpty() || !rectInside(bb, cell) {
				t.Errorf("row %d: button %d bounds %+v not inside the cell %+v (clipped)", row, buttons, bb, cell)
			}
		}
		if buttons != 2 {
			t.Errorf("row %d: %d visible buttons in the pair, want 2", row, buttons)
		}
	}

	hot := tt.VisibleNodes()[1]
	tt.SetHot(hot)
	tt.layoutDeleteBtn()
	trash := tt.rowDeleteRect(1)
	if trash.IsEmpty() {
		t.Fatal("the hot row of a Deletable Tree has no trash slot")
	}
	if cell := tt.columnRectInRow(col, 1); trash.Overlaps(cell) {
		t.Errorf("trash slot %+v overlaps the action cell %+v", trash, cell)
	}
	if b := tt.deleteBtnFor(hot).Bounds(); b.IsEmpty() || !rectInside(b, trash) {
		t.Errorf("trash button %+v not inside its slot %+v", b, trash)
	}

	if got, want := sumInts(tt.ColumnWidths())+tt.trailingReserveW(), tt.Bounds().W-tt.gutterW(); got != want {
		t.Errorf("sum(ColumnWidths)+reserve = %d, want the granted width less the gutter %d", got, want)
	}
	if tt.trailingReserveW() != tt.trailingSlotW() || tt.trailingSlotW() != theme.Active().Tokens.Space(trailingSlotMult) {
		t.Errorf("reserve = %d, slot = %d; want one Space(%v) slot", tt.trailingReserveW(), tt.trailingSlotW(), trailingSlotMult)
	}
}

// revealActionTitles / revealActionIcons are the action columns revealTree
// appends after its data columns, in order.
var (
	revealActionTitles = []string{"Edit", "Archive", "Flag"}
	revealActionIcons  = []string{theme.IconEdit, "archive", "flag"}
)

// revealOpts configures revealTree.
type revealOpts struct {
	mode      ActionsRevealMode
	rows      int
	actions   int  // action columns, 1..3
	deletable bool // Tree.Deletable
	anchor    bool // ActionsAnchor on a data column
	anchorCol int  // the data column index that gets ActionsAnchor; 0 keeps today's meaning (Updated, index 2)
	anchorW   int  // >0 pins Updated at this width
}

// drawCounter is a data cell that counts its draws, so a test can tell a cell
// that was painted from one the row draw left out.
type drawCounter struct {
	*Label
	draws int
}

func (d *drawCounter) Draw(s canvas.Surface) {
	d.draws++
	d.Label.Draw(s)
}

// revealTree builds a 640-wide Table: Issue (stretch), Owner and Updated (fit
// content), then o.actions icon-button action columns, each firing RowAction
// for its column. Every data cell is a drawCounter.
func revealTree(t *testing.T, o revealOpts) *Tree {
	t.Helper()
	cellTemplateTheme(t)
	tt := NewTree("reveal")
	tt.HideRoot = true
	tt.SuppressHierarchy = true
	tt.Deletable = o.deletable
	tt.ActionsReveal = o.mode
	data := []TreeColumn{
		{Title: "Issue", Field: "name", Sizing: ColumnStretch},
		{Title: "Owner", Field: "owner", Sizing: ColumnContent},
		{Title: "Updated", Field: "updated", Sizing: ColumnContent},
	}
	if o.anchorW > 0 {
		data[2].Sizing, data[2].Width = ColumnFixed, o.anchorW
	}
	if o.anchor {
		i := 2 // Updated: today's meaning, kept when anchorCol is zero
		if o.anchorCol > 0 {
			i = o.anchorCol
		}
		data[i].ActionsAnchor = true
	}
	cols := data
	for i := 0; i < o.actions; i++ {
		cols = append(cols, TreeColumn{Title: revealActionTitles[i], HideTitle: true, CellType: "action", Sizing: ColumnContent})
	}
	tt.SetColumns(cols)
	tt.CellFor = func(n *TreeNode, col int) core.Widget {
		if col >= 3 {
			b := NewButton(tt.cellID(n, col), "")
			b.SetVariant(theme.ButtonIcon)
			b.SetStartIcon(revealActionIcons[col-3])
			b.SubscribeClicked(func() { tt.FireRowAction(col, n) })
			return b
		}
		text, _ := n.Record[cols[col].Field].(string)
		return &drawCounter{Label: NewLabel(tt.cellID(n, col), text)}
	}
	tt.SetSource(revealRows(o.rows))
	tt.Refresh()
	tt.Layout(render.Rect{X: 0, Y: 0, W: 640, H: 240})
	return tt
}

// drawTree paints tt onto a CPU surface the size of its bounds.
func drawTree(tt *Tree) *image.RGBA {
	s := canvas.NewCPUSurface(tt.Bounds().Right()+8, tt.Bounds().Bottom()+8)
	tt.Draw(s)
	return s.Image()
}

// TestActionsRevealOnHoverTakesNoWidth inverts the width contract: under On
// hover an action column resolves to zero width with or without a hot row, the
// stretch column gets the Always-mode action width back (and the trash slot on
// a Deletable Tree), and the hot row's group ends at the row's right edge less
// the gutter and Space(2).
func TestActionsRevealOnHoverTakesNoWidth(t *testing.T) {
	for _, deletable := range []bool{false, true} {
		always := revealTree(t, revealOpts{mode: ActionsRevealAlways, rows: 3, actions: 3, deletable: deletable})
		hover := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3, deletable: deletable})
		aw, hw := always.ColumnWidths(), hover.ColumnWidths()
		actionW := 0
		for c := 3; c < 6; c++ {
			if aw[c] <= 0 {
				t.Fatalf("deletable=%v: Always action column %d has width %d, want its own width", deletable, c, aw[c])
			}
			actionW += aw[c]
			if hw[c] != 0 {
				t.Errorf("deletable=%v: On hover action column %d has width %d, want 0", deletable, c, hw[c])
			}
		}
		if hover.trailingReserveW() != 0 {
			t.Errorf("deletable=%v: On hover reserves %d for the trash, want 0", deletable, hover.trailingReserveW())
		}
		if got, want := hw[0], aw[0]+actionW+always.trailingReserveW(); got != want {
			t.Errorf("deletable=%v: stretch column %d under On hover, want %d (Always %d + actions %d + reserve %d)",
				deletable, got, want, aw[0], actionW, always.trailingReserveW())
		}
		if got, want := always.Measure(render.Constraints{}).W-hover.Measure(render.Constraints{}).W, actionW+always.trailingReserveW(); got != want {
			t.Errorf("deletable=%v: Measure differs by %d between the modes, want %d", deletable, got, want)
		}

		hoverRow(hover, 1)
		if hover.hot != hover.VisibleNodes()[1] {
			t.Fatalf("deletable=%v: hovering row 1 did not make it hot", deletable)
		}
		for c := 3; c < 6; c++ {
			if w := hover.ColumnWidths()[c]; w != 0 {
				t.Errorf("deletable=%v: with a hot row action column %d has width %d, want 0", deletable, c, w)
			}
		}
		g := hover.layoutRowActions(hover.hot)
		if g.IsEmpty() {
			t.Fatalf("deletable=%v: the hot row has no action group", deletable)
		}
		if got, want := g.Right(), hover.Bounds().Right()-hover.gutterW()-theme.Active().Tokens.Space(2); got != want {
			t.Errorf("deletable=%v: group right edge = %d, want %d (row edge less gutter and Space(2))", deletable, got, want)
		}
		members := hover.rowActionGroup(hover.hot)
		if want := 3 + map[bool]int{false: 0, true: 1}[deletable]; len(members) != want {
			t.Errorf("deletable=%v: group has %d widgets, want %d", deletable, len(members), want)
		}
		if deletable && members[len(members)-1] != core.Widget(hover.deleteBtnFor(hover.hot)) {
			t.Errorf("the trash is not the group's last widget")
		}
		for i, w := range members {
			if b := w.Bounds(); b.IsEmpty() || !rectInside(b, g) {
				t.Errorf("deletable=%v: group widget %d bounds %+v outside the group %+v", deletable, i, b, g)
			}
		}
	}
}

// TestActionsRevealAnchorColumn: with ActionsAnchor on the last data column the
// hot row's group is right-aligned in that column and replaces its cell, idle
// rows draw the cell as usual, and an anchor column narrower than the group
// lets the group keep its right edge and run left over the previous cell.
func TestActionsRevealAnchorColumn(t *testing.T) {
	inset := func() int { return theme.Active().Tokens.Space(2) }
	t.Run("wide", func(t *testing.T) {
		tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3, anchor: true, anchorW: 220})
		hoverRow(tt, 1)
		tt.Layout(tt.Bounds())
		const col = 2
		cell := tt.columnRectInRow(col, 1)
		g := tt.layoutRowActions(tt.hot)
		if g.Right() != cell.Right()-inset() {
			t.Errorf("group right = %d, want the anchor column's right %d less Space(2)", g.Right(), cell.Right()-inset())
		}
		if g.X < cell.X {
			t.Errorf("group X = %d left of a wide anchor column at %d", g.X, cell.X)
		}
		drawTree(tt)
		for row, n := range tt.VisibleNodes() {
			d := tt.cellFor(n, col).(*drawCounter)
			if n == tt.hot && d.draws != 0 {
				t.Errorf("row %d (hot): the anchor cell was drawn %d times, want 0 (the actions replace it)", row, d.draws)
			}
			if n != tt.hot && d.draws == 0 {
				t.Errorf("row %d (idle): the anchor cell was not drawn", row)
			}
			if owner := tt.cellFor(n, 1).(*drawCounter); owner.draws == 0 {
				t.Errorf("row %d: the Owner cell was not drawn", row)
			}
			// Drawn exactly when hit: the replaced cell is not a child.
			if isChild := childIndex(tt, d) >= 0; isChild == (n == tt.hot) {
				t.Errorf("row %d: anchor cell child=%v with hot=%v", row, isChild, n == tt.hot)
			}
		}
	})
	t.Run("narrow", func(t *testing.T) {
		tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3, anchor: true})
		hoverRow(tt, 1)
		tt.Layout(tt.Bounds())
		cell := tt.columnRectInRow(2, 1)
		g := tt.layoutRowActions(tt.hot)
		if g.W <= cell.W {
			t.Fatalf("group W %d fits the anchor column W %d; the case needs a narrower anchor", g.W, cell.W)
		}
		if g.Right() != cell.Right()-inset() {
			t.Errorf("group right = %d, want the anchor column's right %d less Space(2)", g.Right(), cell.Right()-inset())
		}
		if prev := tt.columnRectInRow(1, 1); g.X >= cell.X || g.X >= prev.Right() {
			t.Errorf("group X = %d does not run left over the previous cell [%d,%d)", g.X, prev.X, prev.Right())
		}
		drawTree(tt)
		if d := tt.cellFor(tt.VisibleNodes()[1], 1).(*drawCounter); d.draws == 0 {
			t.Error("the covered previous cell was skipped; it must be drawn and only covered")
		}
	})
}

// TestActionsRevealAnchorInnerColumn pins the anchor on a non-last data
// column: the hot row's group ends at that column's right edge less Space(2)
// and left of the row's trailing edge, the anchor cell is not drawn and not a
// child, the row's last data cell is still drawn, and the rendered image
// differs from the unanchored tree's.
func TestActionsRevealAnchorInnerColumn(t *testing.T) {
	inset := func() int { return theme.Active().Tokens.Space(2) }
	tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3, anchor: true, anchorCol: 1})
	hoverRow(tt, 1)
	tt.Layout(tt.Bounds())
	const col = 1 // Owner, the anchored inner column
	cell := tt.columnRectInRow(col, 1)
	g := tt.layoutRowActions(tt.hot)
	if g.IsEmpty() {
		t.Fatal("the hot row has no action group")
	}
	if got, want := g.Right(), cell.Right()-inset(); got != want {
		t.Errorf("group right = %d, want the anchor column's right %d less Space(2)", got, want)
	}
	if trailing := tt.Bounds().Right() - tt.gutterW() - inset(); g.Right() >= trailing {
		t.Errorf("group right = %d, want strictly less than the trailing edge %d", g.Right(), trailing)
	}
	plain := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3})
	hoverRow(plain, 1)
	plain.Layout(plain.Bounds())
	anchored, unanchored := drawTree(tt), drawTree(plain)
	if bytes.Equal(anchored.Pix, unanchored.Pix) {
		t.Error("the anchored render is byte-identical to the unanchored one")
	}
	ownerHot := tt.cellFor(tt.hot, col).(*drawCounter)
	if ownerHot.draws != 0 {
		t.Errorf("the hot row's anchor cell was drawn %d times, want 0 (the actions replace it)", ownerHot.draws)
	}
	if childIndex(tt, ownerHot) >= 0 {
		t.Error("the hot row's anchor cell is a child; it must be left out")
	}
	updatedHot := tt.cellFor(tt.hot, 2).(*drawCounter)
	if updatedHot.draws == 0 {
		t.Error("the hot row's Updated cell was not drawn")
	}
	if b := updatedHot.Bounds(); b.IsEmpty() || b.Overlaps(g) {
		t.Errorf("the hot row's Updated cell %+v must not overlap the group rect %+v", b, g)
	}
	for row, n := range tt.VisibleNodes() {
		if n == tt.hot {
			continue
		}
		if owner := tt.cellFor(n, col).(*drawCounter); owner.draws == 0 {
			t.Errorf("row %d (idle): the Owner cell was not drawn", row)
		}
	}
}

// childIndex returns w's index in tt.Children(), or -1.
func childIndex(tt *Tree, w core.Widget) int {
	for i, ch := range tt.Children() {
		if ch == w {
			return i
		}
	}
	return -1
}

// TestActionsRevealOnHoverHidesIdleRows: under On hover no action widget is a
// child while nothing is hot; a hot row puts exactly its own group among the
// children, after every cell widget.
func TestActionsRevealOnHoverHidesIdleRows(t *testing.T) {
	tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 1})
	rows := tt.VisibleNodes()
	for _, ch := range tt.Children() {
		if _, ok := ch.(*Button); ok {
			t.Fatalf("idle Tree exposes an action button %q in Children()", ch.ID())
		}
	}
	for row, n := range rows {
		if childIndex(tt, tt.cellFor(n, 3)) >= 0 {
			t.Errorf("row %d: idle action cell is a child", row)
		}
		if tt.rowActionsShown(n) {
			t.Errorf("row %d: actions shown with nothing hot", row)
		}
	}

	hoverRow(tt, 1)
	lastCell := -1
	for _, n := range rows {
		for col := 0; col < 3; col++ {
			if i := childIndex(tt, tt.cellFor(n, col)); i > lastCell {
				lastCell = i
			}
		}
	}
	var actionKids []core.Widget
	for _, ch := range tt.Children() {
		if _, ok := ch.(*Button); ok {
			actionKids = append(actionKids, ch)
		}
	}
	group := tt.rowActionGroup(rows[1])
	if len(actionKids) != len(group) || len(group) != 1 || actionKids[0] != group[0] {
		t.Fatalf("hot row 1: action children %v, want exactly row 1's group %v", actionKids, group)
	}
	if i := childIndex(tt, group[0]); i <= lastCell {
		t.Errorf("row 1's group at child %d, want after every cell widget (last cell at %d)", i, lastCell)
	}
	for _, row := range []int{0, 2} {
		if childIndex(tt, tt.cellFor(rows[row], 3)) >= 0 {
			t.Errorf("row %d (idle): action cell is a child while row 1 is hot", row)
		}
	}
}

// isOrUnder reports whether hit is w or one of w's descendants.
func isOrUnder(hit, w core.Widget) bool {
	for h := hit; h != nil; h = h.Base().Parent() {
		if h == w {
			return true
		}
	}
	return false
}

// TestActionsRevealHitGoesToGroup: a press at a group button's centre on the
// hot row hits that button, not the cell it floats over.
func TestActionsRevealHitGoesToGroup(t *testing.T) {
	tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 3, deletable: true})
	hoverRow(tt, 1)
	tt.Layout(tt.Bounds())
	hot := tt.VisibleNodes()[1]
	over := 0
	for i, w := range tt.rowActionGroup(hot) {
		b := w.Bounds()
		p := render.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
		for col := 0; col < 3; col++ {
			if tt.columnRectInRow(col, 1).ContainsPoint(p) && tt.cellFor(hot, col) != nil {
				over++
			}
		}
		if hit := dispatch.HitTest(tt, p); !isOrUnder(hit, w) {
			t.Errorf("group widget %d: HitTest at its centre %v = %v, want the widget %q", i, p, hit, w.ID())
		}
	}
	if over == 0 {
		t.Fatal("no group widget floats over a data cell; the case proves nothing")
	}
}

// TestActionsRevealAlwaysUnchanged: the default mode keeps every row's action
// cells as children in their own columns, drawn on every row; only the reserve
// fix applies (the trash keeps its slot, shown on the hot row).
func TestActionsRevealAlwaysUnchanged(t *testing.T) {
	tt := revealTree(t, revealOpts{mode: ActionsRevealAlways, rows: 3, actions: 3, deletable: true})
	if tt.ActionsReveal != ActionsRevealAlways || ActionsRevealAlways != 0 {
		t.Fatal("ActionsRevealAlways must be the zero value")
	}
	if tt.shownActionRows() != nil {
		t.Error("Always mode lists floating groups")
	}
	if got := tt.trailingReserveW(); got != tt.trailingSlotW() {
		t.Errorf("Always + Deletable reserves %d, want the slot %d", got, tt.trailingSlotW())
	}
	img := drawTree(tt)
	for row, n := range tt.VisibleNodes() {
		if !tt.rowActionsShown(n) {
			t.Errorf("row %d: Always mode does not show the actions", row)
		}
		for col := 3; col < 6; col++ {
			if w := tt.ColumnWidths()[col]; w <= 0 {
				t.Errorf("action column %d has width %d", col, w)
			}
			cell := tt.cellFor(n, col)
			if childIndex(tt, cell) < 0 {
				t.Errorf("row %d col %d: action cell is not a child", row, col)
			}
			cr, b := tt.columnRectInRow(col, row), cell.Bounds()
			if b.IsEmpty() || !rectInside(b, cr) {
				t.Errorf("row %d col %d: cell %+v not inside its column %+v", row, col, b, cr)
				continue
			}
			bg := img.RGBAAt(cr.X+1, cr.Y+1)
			ink := false
			for y := b.Y; y < b.Bottom() && !ink; y++ {
				for x := b.X; x < b.Right(); x++ {
					if img.RGBAAt(x, y) != bg {
						ink = true
						break
					}
				}
			}
			if !ink {
				t.Errorf("row %d col %d: the action button painted nothing", row, col)
			}
		}
	}
	if del := tt.deleteBtnFor(tt.VisibleNodes()[0]); childIndex(tt, del) >= 0 {
		t.Error("the trash is a child with no row hot")
	}
	hoverRow(tt, 1)
	if childIndex(tt, tt.deleteBtnFor(tt.hot)) < 0 || tt.rowDeleteRect(1).IsEmpty() {
		t.Error("the hot row's trash is not a child in its reserved slot")
	}
}

// treeKey sends one key-down to tt and returns the event, to read Handled.
func treeKey(tt *Tree, k core.Key, mods core.Modifiers) *core.KeyEvent {
	ev := &core.KeyEvent{Key: k, Modifiers: mods}
	tt.OnKeyDown(ev)
	return ev
}

// TestActionsRevealKeyboardCursorShows: with the Tree focused, moving the
// keyboard cursor to row 2 shows row 2's actions with no pointer anywhere.
func TestActionsRevealKeyboardCursorShows(t *testing.T) {
	tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 1})
	tt.Selection = SelectionMulti
	focusTree(tt, true)
	for i := 0; i < 3; i++ {
		treeKey(tt, core.KeyArrowDown, 0)
	}
	rows := tt.VisibleNodes()
	if tt.keyCursor != rows[2] || !tt.cursorRingVisible() {
		t.Fatalf("cursor = %v (ring %v), want row 2 with the ring visible", tt.keyCursor, tt.cursorRingVisible())
	}
	if tt.hot != nil {
		t.Fatalf("a row is hot (%v); the case needs no pointer", tt.hot)
	}
	for row, n := range rows {
		if got := tt.rowActionsShown(n); got != (row == 2) {
			t.Errorf("row %d: actions shown = %v, want %v", row, got, row == 2)
		}
	}
	btn := tt.cellFor(rows[2], 3)
	if childIndex(tt, btn) < 0 {
		t.Error("the cursor row's action is not a child")
	}
	drawTree(tt)
	if b := btn.Bounds(); b.IsEmpty() || b.Y < tt.bodyTop()+tt.rowYOf(2) || b.Bottom() > tt.bodyTop()+tt.rowYOf(3) {
		t.Errorf("the cursor row's action %+v is not laid out on row 2", b)
	}

	// Focus leaving the Tree hides the ring, and with it the actions.
	focusTree(tt, false)
	if tt.rowActionsShown(rows[2]) {
		t.Error("actions still shown after the Tree lost focus")
	}
}

// TestActionsRevealShiftF10OpensMenu: Shift+F10 opens the cursor row's actions
// menu (the row's actions by label, then Delete on a Deletable Tree); a pick
// fires RowAction for that row; the row stays shown while the menu is open;
// the chord works under Always too, and does nothing on a row with no actions.
func TestActionsRevealShiftF10OpensMenu(t *testing.T) {
	for _, mode := range []ActionsRevealMode{ActionsRevealOnHover, ActionsRevealAlways} {
		tt := revealTree(t, revealOpts{mode: mode, rows: 3, actions: 3, deletable: true})
		tt.Selection = SelectionMulti
		focusTree(tt, true)
		treeKey(tt, core.KeyArrowDown, 0)
		treeKey(tt, core.KeyArrowDown, 0)
		row1 := tt.VisibleNodes()[1]
		if tt.keyCursor != row1 {
			t.Fatalf("mode %d: cursor not on row 1", mode)
		}
		var got []RowActionEvent
		tt.SubscribeRowAction(func(ev RowActionEvent) { got = append(got, ev) })
		deleted := 0
		tt.SubscribeRowsChanged(func(ev RowsChanged) {
			if ev.Kind == RowsDeleted {
				deleted++
			}
		})

		if ev := treeKey(tt, core.KeyF10, core.ModShift); !ev.Handled {
			t.Fatalf("mode %d: Shift+F10 not handled", mode)
		}
		menu := tt.ActionsMenu()
		if menu == nil || !menu.IsOpen() {
			t.Fatalf("mode %d: Shift+F10 opened no actions menu", mode)
		}
		var labels []string
		for _, it := range menu.Items {
			labels = append(labels, it.Label)
		}
		if want := []string{"Edit", "Archive", "Flag", "Delete"}; !equalStrings(labels, want) {
			t.Errorf("mode %d: menu items %v, want %v", mode, labels, want)
		}

		// The menu took focus: the cursor ring is gone, the row stays shown.
		focusTree(tt, false)
		if !tt.rowActionsShown(row1) {
			t.Errorf("mode %d: row 1 hidden while its actions menu is open", mode)
		}
		if mode == ActionsRevealOnHover && childIndex(tt, tt.cellFor(row1, 3)) < 0 {
			t.Errorf("row 1's actions are not children while its menu is open")
		}

		menu.Items[1].OnClick() // Archive: column 4
		if len(got) != 1 || got[0].Col != 4 || tt.ActionRowKey() != "row1" {
			t.Errorf("mode %d: pick fired %+v (row %q), want one RowAction{Col: 4} for row1", mode, got, tt.ActionRowKey())
		}
		menu.Hide()
		if mode == ActionsRevealOnHover && tt.rowActionsShown(row1) {
			t.Error("row 1 still shown after its menu closed with no hover, cursor or focus")
		}

		focusTree(tt, true)
		treeKey(tt, core.KeyF10, core.ModShift)
		menu.Items[len(menu.Items)-1].OnClick() // Delete
		if deleted != 1 {
			t.Errorf("mode %d: the menu's Delete removed %d rows, want 1", mode, deleted)
		}
		menu.Hide()
	}

	bare := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 2, actions: 0})
	bare.Selection = SelectionMulti
	focusTree(bare, true)
	treeKey(bare, core.KeyArrowDown, 0)
	if ev := treeKey(bare, core.KeyF10, core.ModShift); ev.Handled || bare.ActionsMenu() != nil {
		t.Error("Shift+F10 on a row with no actions opened a menu")
	}
	if ev := treeKey(bare, core.KeyF10, 0); ev.Handled {
		t.Error("plain F10 was consumed")
	}
}

// TestActionsRevealFocusedActionShows: a row whose action holds keyboard focus
// shows its actions, and the frame update notices the focus move.
func TestActionsRevealFocusedActionShows(t *testing.T) {
	pd := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	t.Cleanup(func() { dispatch.SetActiveDispatcher(pd) })
	tt := revealTree(t, revealOpts{mode: ActionsRevealOnHover, rows: 3, actions: 1})
	rows := tt.VisibleNodes()
	btn := tt.cellFor(rows[0], 3)
	dispatch.SetFocus(btn)
	for row, n := range rows {
		if got := tt.rowActionsShown(n); got != (row == 0) {
			t.Errorf("row %d: shown = %v with row 0's action focused", row, got)
		}
	}
	tt.Update()
	if tt.actionsFold.revealFocus != btn {
		t.Error("the frame update did not record the focused action")
	}
	dispatch.SetFocus(tt)
	tt.Update()
	if tt.rowActionsShown(rows[0]) || tt.actionsFold.revealFocus != nil {
		t.Error("row 0 still shown after focus left its action")
	}
}

// TestActionsReveal_CatalogFeature: ActionsReveal is a Feature (it carries
// interaction), registered right after ActionsOverflow, Always by default.
func TestActionsReveal_CatalogFeature(t *testing.T) {
	w, ok := catalog.Get("Tree")
	if !ok {
		t.Fatal("Tree is not registered")
	}
	spec, ok := w.LookupField("ActionsReveal")
	if !ok {
		t.Fatal("Tree has no ActionsReveal field")
	}
	if g := w.Group("ActionsReveal"); g != "Features" {
		t.Errorf("ActionsReveal group = %q, want Features", g)
	}
	if spec.Default != ActionsRevealAlways || len(spec.Options) != 2 ||
		spec.Options[0].Label != "Always" || spec.Options[1].Label != "On hover" {
		t.Errorf("ActionsReveal default %v options %+v, want Always then On hover", spec.Default, spec.Options)
	}
	at := -1
	for i, f := range w.Features {
		if f.Name == "ActionsReveal" {
			at = i
		}
	}
	if at < 1 || w.Features[at-1].Name != "ActionsOverflow" {
		t.Errorf("ActionsReveal is not registered right after ActionsOverflow (index %d)", at)
	}
	tt := NewTree("t")
	spec.Set(tt, ActionsRevealOnHover)
	if spec.Get(tt) != ActionsRevealOnHover || tt.ActionsReveal != ActionsRevealOnHover {
		t.Errorf("Set/Get round trip failed: %v", spec.Get(tt))
	}
}
