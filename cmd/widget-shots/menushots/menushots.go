// Package menushots provides Menu widget shot factories for the widget-shots
// binary: the Complete-mode completion popup with two-line avatar rows (the
// design's Mention board) and command rows (the Command board), beside a
// one-line Standard menu that shows the plain rows are unchanged. Reference:
// the Completion board of the comment-thread design.
package menushots

import (
	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/popup"
	"github.com/ricochet2200/glimmer/render"
)

// Shot describes one Menu variant screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

func noop() {}

// mentionItems are the design board's three mention rows.
func mentionItems() []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "Alex Chen", Detail: "alex.chen@example.com", Initials: "AC", OnClick: noop},
		{Label: "Amy Marsh", Detail: "amy.marsh@example.com", Initials: "AM", OnClick: noop},
		{Label: "Aaron Reyes", Detail: "aaron.reyes@example.com", Initials: "AR", OnClick: noop},
	}
}

// commandItems are the design board's slash-command rows: usage line plus a
// quiet description, no avatar.
func commandItems() []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "/assign", Detail: "/assign @user — assign this ticket", OnClick: noop},
		{Label: "/archive", Detail: "/archive — archive this ticket", OnClick: noop},
	}
}

func standardItems() []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "Cut", OnClick: noop},
		{Label: "Copy", OnClick: noop},
		{Label: "Paste", OnClick: noop},
	}
}

func initialsOneLineItems() []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "Rick Smith", Initials: "RS", OnClick: noop},
		{Label: "Settings", OnClick: noop},
		{Label: "Sign out", OnClick: noop},
	}
}

// submenuItems is the nesting board's five rows: the middle row carries the
// two-project submenu. Rename's leading icon shows the chevron alignment
// against the reserved icon slot.
func submenuItems() []menus.MenuItem {
	return []menus.MenuItem{
		{Label: "Rename", IconName: "edit", OnClick: noop},
		{Label: "Duplicate", OnClick: noop},
		{Label: "Move to", Items: []menus.MenuItem{
			{Label: "Project A", OnClick: noop},
			{Label: "Project B", OnClick: noop},
		}},
		{Label: "Archive", OnClick: noop},
		{Label: "Delete", OnClick: noop},
	}
}

// stageSubmenu builds a scene around the nesting board: a text field as the
// anchor with a Standard menu beneath it. When open the "Move to" row is
// clicked — selecting it (the hot wash) and opening its submenu at once —
// so the shot shows the open submenu beside its parent row; both papers
// paint through the Menu's DrawOverlay. The closed shot skips the click.
func stageSubmenu(id string, open bool, w, h int) core.Widget {
	// The Menu opens on the popup layer, which needs a dispatcher.
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	dispatch.SetActiveDispatcher(d)

	in := inputs.NewTextInput(id + "_input")
	m := inputs.NewMenu(id, submenuItems())
	s := &scene{BaseWidget: core.NewBaseWidget(id + "_scene"), anchor: in, menu: m, w: w, h: h, below: true}
	s.SetSelf(s)
	in.SetBounds(render.Rect{Y: 0, W: 240, H: 36})
	m.ShowAnchored(in)
	s.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	if open {
		// Click the "Move to" row: the List selects it and the Menu
		// opens its submenu at once.
		rb := m.RowBounds(2)
		d.SimulateClick(s, core.MouseButtonLeft,
			render.ScreenPoint{X: rb.X + rb.W/2, Y: rb.Y + rb.H/2}, 0, clock.Now())
		if m.Submenu() == nil {
			m.OpenSubmenu(2)
		}
		s.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
	}
	return s
}

// scene stages an open Menu above (or below) an anchor field, the way a
// completion popup sits on its text input. It paints the popup through
// DrawOverlay, which the headless harness invokes after the main tree.
type scene struct {
	*core.BaseWidget
	anchor core.Widget
	menu   *inputs.Menu
	w, h   int
	below  bool
}

func (s *scene) Measure(render.Constraints) render.Size { return render.Size{W: s.w, H: s.h} }

func (s *scene) Layout(r render.Rect) {
	s.SetBounds(r)
	const aw = 240
	ah := s.anchor.Measure(render.Constraints{MaxW: aw, MaxH: r.H}).H
	ay := r.Y + r.H - ah
	if s.below {
		ay = r.Y
	}
	s.anchor.Layout(render.Rect{X: r.X, Y: ay, W: aw, H: ah})
	s.menu.ShowAnchored(s.anchor) // no-op once open
}

func (s *scene) Draw(screen canvas.Surface) { s.anchor.Draw(screen) }

func (s *scene) DrawOverlay(screen canvas.Surface) { s.menu.DrawOverlay(screen) }

// stage builds a scene around items: a text field showing text as the anchor,
// a Menu in the given mode filtered by query, and highlight steps applied.
func stage(id string, items []menus.MenuItem, complete bool, text, query string, down, w, h int) core.Widget {
	// The Menu opens on the popup layer, which needs a dispatcher.
	d := dispatch.NewDispatcher()
	d.AttachPopupLayer(popup.NewLayer())
	dispatch.SetActiveDispatcher(d)

	in := inputs.NewTextInput(id + "_input")
	in.SetText(text)
	m := inputs.NewMenu(id, items)
	m.SetComplete(complete)
	if complete {
		m.SetFilter(query)
	}
	s := &scene{BaseWidget: core.NewBaseWidget(id + "_scene"), anchor: in, menu: m, w: w, h: h, below: !complete}
	s.SetSelf(s)
	// Open now so the highlight can step on a built list.
	in.SetBounds(render.Rect{Y: h - 36, W: 240, H: 36})
	m.ShowAnchored(in)
	for i := 0; i < down; i++ {
		m.MoveHighlight(1)
	}
	return s
}

// All returns every Menu completion shot in stable order.
func All() []Shot {
	return []Shot{
		{
			Name: "menu-complete-mention", W: 300, H: 240,
			Desc:   "Complete-mode Menu with Initials+Detail rows, trigger @: three matches for \"a\" over a text field reading \"@a\". The top match carries the Complete highlight.",
			Expect: "The Completion board's Mention / open-matches cell: a popup above the field with three two-line rows, each a leading purple initials Avatar (AC, AM, AR), the name on the first line and a quiet muted email beneath. The first row is highlighted.",
			Make: func() core.Widget {
				return stage("menu_mention", mentionItems(), true, "@a", "a", 0, 300, 240)
			},
		},
		{
			Name: "menu-complete-mention-single", W: 300, H: 200,
			Desc:   "Complete-mode Menu with Initials+Detail rows narrowed to one match (\"alex\") over a field reading \"@alex\".",
			Expect: "The Mention / single-match cell: a popup shrunk to one two-line row, AC avatar, \"Alex Chen\" over \"alex.chen@example.com\", highlighted, sitting directly above the field.",
			Make: func() core.Widget {
				return stage("menu_mention_one", mentionItems(), true, "@alex", "alex", 0, 300, 200)
			},
		},
		{
			Name: "menu-complete-mention-highlight", W: 300, H: 240,
			Desc:   "Complete-mode Menu with Initials+Detail rows after one Down key: the highlight has moved to the second row.",
			Expect: "The Mention / keyboard-highlighted cell: the same three rows with the second (Amy Marsh, AM) carrying the tinted highlight band; the first and third are plain.",
			Make: func() core.Widget {
				return stage("menu_mention_hl", mentionItems(), true, "@a", "a", 1, 300, 240)
			},
		},
		{
			Name: "menu-complete-command", W: 300, H: 200,
			Desc:   "Complete-mode Menu with command rows (label plus quiet usage Detail, no Initials) for trigger /: two matches for \"a\" over a field reading \"/a\".",
			Expect: "The Command / open-matches cell: two two-line rows with no avatar, the command (\"/assign\", \"/archive\") over a muted usage line; the text sits at the row's left padding. The first row is highlighted.",
			Make: func() core.Widget {
				return stage("menu_command", commandItems(), true, "/a", "a", 0, 300, 200)
			},
		},
		{
			Name: "menu-complete-command-highlight", W: 300, H: 200,
			Desc:   "Complete-mode Menu with command rows after one Down key: the highlight is on /archive.",
			Expect: "The Command / keyboard-highlighted cell: both command rows, the second (\"/archive\") carrying the tinted highlight band.",
			Make: func() core.Widget {
				return stage("menu_command_hl", commandItems(), true, "/a", "a", 1, 300, 200)
			},
		},
		{
			Name: "menu-standard-one-line", W: 300, H: 200,
			Desc:   "Standard (non-Complete) Menu of plain one-line items, opened beneath a field: shown beside the two-line shots to confirm one-line rows are unchanged.",
			Expect: "A popup below the field with three single-line rows (Cut, Copy, Paste) at the regular row height, no avatar and no second line.",
			Make: func() core.Widget {
				return stage("menu_standard", standardItems(), false, "", "", 0, 300, 200)
			},
		},
		{
			Name: "menu-standard-initials-one-line", W: 300, H: 200,
			Desc:   "Standard (non-Complete) Menu with a one-line Initials row (\"Rick Smith\" / RS) above plain one-line rows, opened beneath a field.",
			Expect: "A popup below the field with three rows at the same height: the first row's RS Avatar beside \"Rick Smith\", the label vertically centred on the avatar; the Settings and Sign out rows are plain one-line rows at the same height.",
			Make: func() core.Widget {
				return stage("menu_standard_initials", initialsOneLineItems(), false, "", "", 0, 300, 200)
			},
		},
		{
			Name: "menu-submenu-open", W: 420, H: 260,
			Desc:   "Standard Menu with a Move to submenu row open: Rename, Duplicate, Move to (hot, chevron), Archive, Delete, with Project A / Project B beside the Move to row.",
			Expect: "The nesting board's open cell: the parent paper below the field with the Move to row highlighted, and the submenu paper one gap to its right with its first row level with Move to.",
			Make: func() core.Widget {
				return stageSubmenu("menu_sub_open", true, 420, 260)
			},
		},
		{
			Name: "menu-submenu-chevron", W: 260, H: 260,
			Desc:   "Standard Menu with a Move to submenu row closed: the chevron sits in the trailing slot, aligned with the rows around it.",
			Expect: "The nesting board's closed cell: five rows with the trailing chevron at the Move to row's end padding, lined up with the leading-icon slot the Rename row reserves.",
			Make: func() core.Widget {
				return stageSubmenu("menu_sub_chev", false, 260, 260)
			},
		},
	}
}
