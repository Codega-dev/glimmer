package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
	"github.com/ricochet2200/glimmer/theme"
)

// kanbanLabelsUnder collects every *Label under root in tree order.
func kanbanLabelsUnder(root core.Widget) []*Label {
	var out []*Label
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		if lbl, ok := w.(*Label); ok {
			out = append(out, lbl)
		}
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(root)
	return out
}

// kanbanIDsUnder collects every widget id under root in tree order.
func kanbanIDsUnder(root core.Widget) []string {
	var out []string
	var walk func(w core.Widget)
	walk = func(w core.Widget) {
		out = append(out, w.Base().ID())
		for _, ch := range w.Children() {
			walk(ch)
		}
	}
	walk(root)
	return out
}

func TestKanbanTileHeadRow(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "With", Badge: "P1", Icon: theme.IconFilter, IconLabel: "Bug"},
		{Key: "b", Column: "todo", Title: "Without"},
		{Key: "c", Column: "todo", Badge: "P2"},
		{Key: "d", Column: "todo", Title: "Bare icon", Icon: theme.IconFilter},
	})
	a := kb.tileByKey["a"]
	if a.CardVariant != CardElevated || !a.Selectable {
		t.Fatal("a tile is not an Elevated, selectable Card")
	}
	if a.Headline() != "" {
		t.Fatalf("tile headline = %q, want empty (the title lives in the head row)", a.Headline())
	}
	row, ok := a.Children()[0].(*Container)
	if !ok || row.ID() != "kb.head.a" {
		t.Fatalf("tile a's first slot = %v, want the head row kb.head.a", a.Children()[0])
	}
	if row.Variant() != theme.ContainerPlain {
		t.Fatal("the head row is not a Plain container")
	}
	hl, ok := row.LayoutEngine().(*layout.HorizontalLayout)
	if !ok {
		t.Fatalf("head row layout = %T, want *layout.HorizontalLayout", row.LayoutEngine())
	}
	if want := theme.Active().Tokens.Space(theme.GapUnitTight); hl.Spacing != want {
		t.Fatalf("head row gap = %d, want Space(GapUnitTight) = %d", hl.Spacing, want)
	}
	if hl.CrossAlign != core.AlignStart {
		t.Fatalf("head row cross-align = %v, want AlignStart", hl.CrossAlign)
	}
	kids := row.Children()
	if len(kids) != 2 {
		t.Fatalf("head row holds %d children, want the icon then the title", len(kids))
	}
	icon, ok := kids[0].(*Label)
	if !ok || icon.ID() != "kb.icon.a" {
		t.Fatalf("head row first child = %v, want the icon label kb.icon.a", kids[0])
	}
	if icon.IconName != theme.IconFilter {
		t.Fatalf("icon IconName = %q, want %q", icon.IconName, theme.IconFilter)
	}
	if want := theme.Active().Tokens.Space(theme.IconUnitSm); icon.IconSize != want {
		t.Fatalf("icon IconSize = %d, want Space(IconUnitSm) = %d", icon.IconSize, want)
	}
	if icon.TextColor != theme.TokenColor(theme.ColorPrimary) {
		t.Fatalf("icon TextColor = %+v, want the ColorPrimary token", icon.TextColor)
	}
	if icon.Text != "" {
		t.Fatalf("icon Text = %q, want empty (the icon carries no text)", icon.Text)
	}
	if icon.Selectable || icon.Focusable || icon.Editable {
		t.Fatal("the icon label must not be selectable, focusable or editable")
	}
	title, ok := kids[1].(*Label)
	if !ok || title.ID() != "kb.title.a" {
		t.Fatalf("head row second child = %v, want the title label kb.title.a", kids[1])
	}
	if title.Text != "With" {
		t.Fatalf("title text = %q, want the card's title", title.Text)
	}
	if title.Typography != theme.UITextStyleSubtitle {
		t.Fatalf("title typography = %v, want Subtitle", title.Typography)
	}
	if !title.Wrap {
		t.Fatal("the title label does not wrap")
	}
	if h, v := title.Base().Hints.StretchH, title.Base().Hints.StretchV; h != 1 || v != 0 {
		t.Fatalf("title stretch = (%d, %d), want (1, 0)", h, v)
	}
	// The icon's hover text is the kind's name; nothing on the tile prints it.
	tips := 0
	for _, ch := range icon.Children() {
		tip, ok := ch.(*ToolTip)
		if !ok {
			continue
		}
		tips++
		if tip.Text != "Bug" {
			t.Fatalf("icon tooltip = %q, want the IconLabel", tip.Text)
		}
	}
	if tips != 1 {
		t.Fatalf("icon hosts %d tooltips, want 1", tips)
	}
	for _, id := range kanbanIDsUnder(kb) {
		if strings.Contains(id, ".overline.") {
			t.Fatalf("board holds an overline id %q, want none", id)
		}
	}
	for _, lbl := range kanbanLabelsUnder(kb) {
		if lbl.Text == "Bug" {
			t.Fatalf("label %q prints the IconLabel, want it only as hover text", lbl.ID())
		}
	}
	// A card with no icon holds only the title in the head row.
	brow, ok := kb.tileByKey["b"].Children()[0].(*Container)
	if !ok || brow.ID() != "kb.head.b" {
		t.Fatalf("tile b's first slot = %v, want the head row kb.head.b", kb.tileByKey["b"].Children()[0])
	}
	if kids := brow.Children(); len(kids) != 1 || kids[0].ID() != "kb.title.b" {
		t.Fatalf("icon-less head row holds %v, want only the title", brow.Children())
	}
	// A card with neither icon nor title has no head row.
	c := kb.tileByKey["c"]
	if core.FindByID(c, "kb.head.c") != nil {
		t.Fatal("tile c with no icon or title has a head row")
	}
	if c.Headline() != "" {
		t.Fatalf("tile c headline = %q, want empty", c.Headline())
	}
	// An icon with no label carries no tooltip.
	dicon, ok := core.FindByID(kb, "kb.icon.d").(*Label)
	if !ok {
		t.Fatal("tile d has no icon label kb.icon.d")
	}
	for _, ch := range dicon.Children() {
		if _, ok := ch.(*ToolTip); ok {
			t.Fatal("an icon with an empty IconLabel carries a tooltip")
		}
	}
	// Clearing the head row's content removes it but keeps the tile.
	cards := kb.Cards()
	cards[0].Icon, cards[0].Title = "", ""
	kb.SetCards(cards)
	if kb.tileByKey["a"] != a {
		t.Fatal("clearing the icon and title rebuilt the tile")
	}
	if core.FindByID(a, "kb.head.a") != nil {
		t.Fatal("clearing icon and title left the head row")
	}
}

func TestKanbanTileAvatarIsSpaceMultiple(t *testing.T) {
	kb := testBoard()
	var av *Avatar
	for _, ch := range tileBodyRow(kb.tileByKey["a"]) {
		if a, ok := ch.(*Avatar); ok {
			av = a
		}
	}
	if av == nil || av.Size != theme.Active().Tokens.Space(kanbanAvatarUnits) {
		t.Fatalf("avatar = %+v, want Space(%d)", av, kanbanAvatarUnits)
	}
}

// TestKanbanTileIconKeepsClickDoubleClickDrag presses the icon itself: the
// tooltip must not swallow the gesture — a click on the icon selects the
// card, a double-click activates it, and a press starts a drag.
func TestKanbanTileIconKeepsClickDoubleClickDrag(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "With icon", Icon: theme.IconFilter, IconLabel: "Bug"},
		{Key: "b", Column: "todo", Title: "Plain"},
	})
	layoutBoard(kb, 600, 400)
	icon, ok := core.FindByID(kb, "kb.icon.a").(*Label)
	if !ok {
		t.Fatal("tile a has no icon label kb.icon.a")
	}
	mid := widgetMid(icon)

	// A press on the icon reaches the board, so a drag starts from it.
	hit := dispatch.HitTest(kb, mid)
	if hit == nil {
		t.Fatal("nothing hit at the icon's centre")
	}
	for w := hit; w != nil; w = w.Parent() {
		if w == core.Widget(kb) {
			goto reached
		}
	}
	t.Fatal("an icon press does not reach the *Kanban through the parent chain")
reached:
	if p := kb.StartDrag(mid); p == nil || p.Type != KanbanCardPayloadType {
		t.Fatalf("StartDrag at the icon = %+v, want a card payload", p)
	} else if drag, ok := p.Data.(KanbanCardDrag); !ok || drag.Key != "a" {
		t.Fatalf("icon drag payload = %+v, want a drag of card a", p.Data)
	}

	d := dispatch.NewDispatcher()
	prevD := dispatch.SetActiveDispatcher(d)
	t.Cleanup(func() { dispatch.SetActiveDispatcher(prevD) })
	si := dispatch.NewScriptInput()
	prevIn := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevIn) })
	ctrl := dnd.NewController()
	d.AttachDragLayer(ctrl)

	var selected, clicked, activated []string
	unsubClick := kb.SubscribeCardClicked(func(k string) { clicked = append(clicked, k) })
	defer unsubClick()
	unsubSel := kb.SubscribeSelectedChanged(func(k string) { selected = append(selected, k) })
	defer unsubSel()
	unsubAct := kb.SubscribeCardActivated(func(k string) { activated = append(activated, k) })
	defer unsubAct()

	for _, p := range testutil.RunGesture(t, kb, 600, 400, testutil.ClickGesture(mid), nil, d, si) {
		t.Error(p)
	}
	if len(selected) != 1 || selected[0] != "a" {
		t.Fatalf("click on the icon selected %v, want [a]", selected)
	}
	if len(clicked) != 1 || clicked[0] != "a" {
		t.Fatalf("click on the icon published CardClicked %v, want [a]", clicked)
	}
	// A second click right after is a double-click: the card activates.
	for _, p := range testutil.RunGesture(t, kb, 600, 400, testutil.ClickGesture(mid), nil, d, si) {
		t.Error(p)
	}
	if len(activated) != 1 || activated[0] != "a" {
		t.Fatalf("double-click on the icon activated %v, want [a]", activated)
	}
	// The card was already selected: the click still publishes.
	if len(clicked) != 2 || len(selected) != 1 {
		t.Fatalf("second click: clicked %v selected %v, want two clicks and one selection", clicked, selected)
	}
	// A press on the icon arms a drag through the production path.
	sawActive := false
	end := render.Point{X: mid.X + 60, Y: mid.Y + 60}
	for _, p := range testutil.RunGesture(t, kb, 600, 400, testutil.DragGesture(mid, end, 8), func(testutil.Frame) {
		if ctrl.Active() {
			sawActive = true
		}
	}, d, si) {
		t.Error(p)
	}
	if !sawActive {
		t.Fatal("a drag from the icon never went active")
	}
	if len(clicked) != 2 {
		t.Fatalf("a drag published CardClicked: %v", clicked)
	}
}

// TestKanbanSettingsButtonIsGear pins Board settings' affordance: the band's
// settings button (.band.settings, declared in kanban.glimmer.go) carries
// the gear icon with the "Board settings" hover text.
func TestKanbanSettingsButtonIsGear(t *testing.T) {
	kb := testBoard()
	if kb.settingsBtn.IconName != theme.IconSettings {
		t.Fatalf("settings button icon = %q, want the gear %q", kb.settingsBtn.IconName, theme.IconSettings)
	}
	found := false
	for _, ch := range kb.settingsBtn.Children() {
		if tip, ok := ch.(*ToolTip); ok && tip.Text == "Board settings" {
			found = true
		}
	}
	if !found {
		t.Fatal(`settings button lost its "Board settings" tooltip`)
	}
}

func TestKanbanActivation(t *testing.T) {
	kb := testBoard()
	var got []string
	unsub := kb.SubscribeCardActivated(func(k string) { got = append(got, k) })
	defer unsub()
	kb.tileByKey["b"].OnDoubleClick(&core.MouseEvent{Button: core.MouseButtonLeft})
	if len(got) != 1 || got[0] != "b" {
		t.Fatalf("double-click published %v, want [b]", got)
	}
	got = nil
	kb.handleKey(&core.KeyEvent{Key: core.KeyEnter})
	if len(got) != 0 {
		t.Fatal("Enter with nothing selected activated a card")
	}
	kb.selectCard("c")
	kb.handleKey(&core.KeyEvent{Key: core.KeyEnter})
	if len(got) != 1 || got[0] != "c" {
		t.Fatalf("Enter published %v, want [c]", got)
	}
	if !kb.Focusable {
		t.Fatal("the board does not take focus")
	}
}

func TestKanbanArrowKeys(t *testing.T) {
	kb := testBoard() // todo: a, b; doing: c; done: (empty)
	layoutBoard(kb, 600, 400)
	key := func(k core.Key) {
		ev := &core.KeyEvent{Key: k}
		kb.OnKeyDown(ev)
		if !ev.Handled {
			t.Fatalf("key %v not handled", k)
		}
	}
	key(core.KeyArrowDown) // nothing selected: the first card
	if kb.SelectedCardKey() != "a" {
		t.Fatalf("first arrow selected %q, want a", kb.SelectedCardKey())
	}
	key(core.KeyArrowDown)
	if kb.SelectedCardKey() != "b" {
		t.Fatalf("Down selected %q, want b", kb.SelectedCardKey())
	}
	key(core.KeyArrowDown) // end of the lane: stays
	if kb.SelectedCardKey() != "b" {
		t.Fatalf("Down at the lane end selected %q, want b", kb.SelectedCardKey())
	}
	key(core.KeyArrowRight) // doing has one card: the nearest is c
	if kb.SelectedCardKey() != "c" {
		t.Fatalf("Right selected %q, want c", kb.SelectedCardKey())
	}
	key(core.KeyArrowRight) // done is empty and the last lane: stays
	if kb.SelectedCardKey() != "c" {
		t.Fatalf("Right past empty lanes selected %q, want c", kb.SelectedCardKey())
	}
	key(core.KeyArrowLeft)
	if kb.SelectedCardKey() != "a" {
		t.Fatalf("Left selected %q, want a", kb.SelectedCardKey())
	}
	key(core.KeyArrowUp)
	if kb.SelectedCardKey() != "a" {
		t.Fatalf("Up at the lane top selected %q, want a", kb.SelectedCardKey())
	}
	key(core.KeyEscape)
	if kb.SelectedCardKey() != "" || kb.tileByKey["a"].Selected() {
		t.Fatal("Esc did not clear the selection")
	}
}

func TestKanbanArrowKeyScrollsTileIntoView(t *testing.T) {
	kb := boardWithLanes(1)
	kb.SetLaneLimit(0)
	kb.SetCards(laneCards("c0", 40))
	layoutBoard(kb, 600, 400)
	kb.selectCard("k38")
	kb.handleKey(&core.KeyEvent{Key: core.KeyArrowDown})
	body := kb.laneByKey["c0"].body
	if _, y := body.ScrollOffset(); y == 0 {
		t.Fatal("moving the selection to the last card did not scroll it into view")
	}
	tb := kb.tileByKey["k39"].Bounds()
	if vp := body.scroll.viewport; tb.Y < vp.Y || tb.Bottom() > vp.Bottom() {
		t.Fatalf("selected tile %v outside the body viewport %v", tb, vp)
	}
}

// TestKanbanTileHasEvenPadding pins the Card empty-body fix at the tile
// level: a tile with only a title (no badge, labels or avatars, so an empty
// body) hides its body and has equal space above and below the title; a
// tile with a badge has equal space above the title and below the badge
// chip's row.
func TestKanbanTileHasEvenPadding(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{
		{Key: "a", Column: "todo", Title: "Task"},
		{Key: "b", Column: "todo", Title: "Badged", Badge: "P2"},
	})
	layoutBoard(kb, 600, 400)
	tile := kb.tileByKey["a"]
	if tile.Body().IsVisible() {
		t.Fatal("tile body should be hidden when the card has no badge, labels or assignees")
	}
	title, ok := core.FindByID(tile, "kb.title.a").(*Label)
	if !ok || title.Text != "Task" {
		t.Fatalf("tile holds no title label kb.title.a: %v", core.VisibleChildren(tile.Children()))
	}
	tb := tile.Bounds()
	top := title.Bounds().Y - tb.Y
	bottom := tb.Y + tb.H - (title.Bounds().Y + title.Bounds().H)
	if d := top - bottom; d < -1 || d > 1 {
		t.Fatalf("tile padding uneven: top %d above title, bottom %d below it", top, bottom)
	}
	btile := kb.tileByKey["b"]
	btitle := core.FindByID(btile, "kb.title.b").(*Label)
	badge, ok := core.FindByID(btile, "kb.badge.b").(*Chip)
	if !ok || !btile.Body().IsVisible() {
		t.Fatal("a badged tile shows no badge chip")
	}
	bb := btile.Bounds()
	top = btitle.Bounds().Y - bb.Y
	bottom = bb.Y + bb.H - (badge.Bounds().Y + badge.Bounds().H)
	if d := top - bottom; d < -1 || d > 1 {
		t.Fatalf("badged tile padding uneven: top %d above title, bottom %d below the badge", top, bottom)
	}
}

func TestKanbanTileLabelsGiveWayAtLaneMinimum(t *testing.T) {
	kb := boardWithLanes(6)
	long1 := strings.Repeat("x", 30)
	long2 := strings.Repeat("y", 30)
	kb.SetCards([]KanbanCard{{Key: "a", Column: "c0", Title: "A", Badge: "ORB-142  High",
		Labels: []string{long1, long2}, Assignees: []string{"Ada Lovelace"}}})
	layoutBoard(kb, 600, 400)
	minW := theme.Active().Tokens.Space(kanbanLaneMinWidthUnits)
	lane := kb.laneByKey["c0"]
	if lane.Bounds().W != minW {
		t.Fatalf("lane width = %d, want %d", lane.Bounds().W, minW)
	}
	s := canvas.NewCPUSurface(600, 400)
	kb.Draw(s)
	row, ok := core.FindByID(kb, "kb.row.a").(*Container)
	if !ok {
		t.Fatal("no body row kb.row.a")
	}
	rb := row.Bounds()
	for _, ch := range row.Children() {
		b := ch.Base().Bounds()
		if b.X < rb.X || b.Right() > rb.Right() || b.Y < rb.Y || b.Bottom() > rb.Bottom() {
			t.Errorf("child %s %v outside row %v", ch.Base().ID(), b, rb)
		}
	}
	av := core.FindByID(kb, "kb.av.a.0")
	if av == nil {
		t.Fatal("kb.av.a.0 not found")
	}
	ab := av.Base().Bounds()
	if ab.X < rb.X || ab.Right() > rb.Right() || ab.Y < rb.Y || ab.Bottom() > rb.Bottom() {
		t.Errorf("kb.av.a.0 %v outside row %v", ab, rb)
	}

	chips := []*Chip{}
	for _, ch := range row.Children() {
		if c, ok := ch.(*Chip); ok && strings.Contains(c.Base().ID(), ".chip.") {
			chips = append(chips, c)
		}
	}
	dropped := false
	for _, c := range chips {
		if c.Label.overflow.droppedNow() {
			dropped = true
			if c.Label.overflow.full != c.Label.Text {
				t.Errorf("chip %s overflow.full = %q, want %q", c.Base().ID(), c.Label.overflow.full, c.Label.Text)
			}
		}
	}
	if !dropped {
		t.Fatal("no label chip dropped")
	}

	badge, ok := core.FindByID(kb, "kb.badge.a").(*Chip)
	if !ok {
		t.Fatal("no badge chip")
	}
	naturalBadge := badge.Measure(render.Constraints{}).W
	if badge.Bounds().W < naturalBadge {
		t.Errorf("badge width %d < natural %d", badge.Bounds().W, naturalBadge)
	}
}

func TestKanbanTileLabelChipsKeepNaturalWidth(t *testing.T) {
	kb := NewKanban("kb")
	kb.SetColumns([]KanbanColumn{{Key: "todo", Title: "To Do"}})
	kb.SetCards([]KanbanCard{{Key: "a", Column: "todo", Title: "A", Badge: "B",
		Labels: []string{"short1", "short2"}, Assignees: []string{"Ada Lovelace"}}})
	layoutBoard(kb, 1200, 400)
	row, ok := core.FindByID(kb, "kb.row.a").(*Container)
	if !ok {
		t.Fatal("no body row kb.row.a")
	}
	for _, ch := range row.Children() {
		chip, ok := ch.(*Chip)
		if !ok || !strings.Contains(chip.Base().ID(), ".chip.") {
			continue
		}
		natural := chip.Measure(render.Constraints{}).W
		if chip.Bounds().W != natural {
			t.Errorf("chip %s width %d != natural %d", chip.Base().ID(), chip.Bounds().W, natural)
		}
	}
}
