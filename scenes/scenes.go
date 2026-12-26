package scenes

import (
	"strconv"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Scene is one named widget state: the factory, and the canvas size the shot
// harness renders it at. Consumers that lay the widget out themselves (the bug
// preview) can ignore W/H.
type Scene struct {
	Name string
	W, H int
	Make func() core.Widget
	// Top pins the subject to the top inset rather than centring it; for
	// widgets that open a popup downwards.
	Top bool
}

var registered []Scene

// Register adds a scene to the registry. Each cmd/widget-shots/<x>shots
// package calls it from its own init, so this package never imports a shot
// package; a binary gets the scenes of exactly the shot packages it links.
// Register is meant for init time only and is not safe for concurrent use.
func Register(name string, w, h int, build func() core.Widget) {
	registered = append(registered, Scene{Name: name, W: w, H: h, Make: build})
}

// RegisterTop adds a scene like Register but pins the subject to the top
// inset rather than centring it; for widgets that open a popup downwards.
func RegisterTop(name string, w, h int, build func() core.Widget) {
	registered = append(registered, Scene{Name: name, W: w, H: h, Make: build, Top: true})
}

// All returns every scene: the ones defined here, then the registered ones in
// registration order, which is stable for a given binary because package
// initialisation order is.
func All() []Scene {
	scenes := []Scene{
		// ── Existing widgets we re-shot for visual reference ────────────
		{Name: "textinput-outlined", W: 320, H: 130, Make: func() core.Widget {
			t := inputs.NewTextInput("t")
			t.SetLabel("Email")
			t.SetText("user@example.com")
			return t
		}},
		{Name: "checkbox", W: 200, H: 80, Make: func() core.Widget {
			c := inputs.NewCheckbox("c", []string{"Subscribe to newsletter"})
			c.Selected[0] = true
			return c
		}},

		// Switch-variant shots live in switchshots; the loop below appends
		// them alongside the other per-widget shot suites.

		{Name: "chat-transcript", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleUser, "How do I center a container's children?")
			c.AppendMessage(inputs.ChatRoleThinking, "The user wants cross-axis centering. That is the layout's CrossAlign field, not a per-child setting — I should show the VerticalLayout case.")
			c.AppendMessage(inputs.ChatRoleAssistant, "Set the layout's cross-axis alignment to **center**. For a `VerticalLayout`:\n\n```go\nlay.CrossAlign = layout.AlignCenter\n```\n\nEach child is then centered on the cross axis.")
			c.AppendMessage(inputs.ChatRoleUser, "Thanks!")
			c.SetPlaceholder("Message…")
			return c
		}},

		// Same transcript with the reasoning folded away — the state a reader
		// leaves it in once the answer has landed.
		{Name: "chat-thinking-collapsed", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleUser, "How do I center a container's children?")
			c.AppendMessage(inputs.ChatRoleThinking, "The user wants cross-axis centering. That is the layout's CrossAlign field, not a per-child setting — I should show the VerticalLayout case.")
			c.AppendMessage(inputs.ChatRoleAssistant, "Set the layout's cross-axis alignment to **center**. For a `VerticalLayout`:\n\n```go\nlay.CrossAlign = layout.AlignCenter\n```\n\nEach child is then centered on the cross axis.")
			c.AppendMessage(inputs.ChatRoleUser, "Thanks!")
			c.SetPlaceholder("Message…")
			// Fold the reasoning and let the collapse animation drain. The
			// message-row ids are numbered by the Chat, not by the scene, so
			// the old chat.msg.1.thinking id is not used; find the accordion
			// by walking the tree instead.
			if acc := firstAccordion(c); acc != nil {
				acc.SetExpanded(false)
				for i := 0; i < 30; i++ {
					acc.Update()
				}
			}
			return c
		}},

		// Pasted-image attachments: one already sent (a chip on the user's
		// bubble, no delete affordance) and two staged in the composer box,
		// still removable, sharing one wrapping row above the input.
		{Name: "chat-attachment", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			sent := inputs.ChatAttachment{Name: "pasted-image-1.png", MIME: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}}
			c.AppendMessage(inputs.ChatRoleUser, "What's wrong with this layout?", sent)
			c.AppendMessage(inputs.ChatRoleAssistant, "The container's `CrossAlign` is stretching the buttons.")
			c.Attach(inputs.ChatAttachment{Name: "pasted-image-2.png", MIME: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}})
			c.Attach(inputs.ChatAttachment{Name: "pasted-image-3.png", MIME: "image/png", Data: []byte{0x89, 'P', 'N', 'G'}})
			c.SetPlaceholder("Message…")
			return c
		}},

		// The composer at rest: one outlined box, the empty input on top and
		// the bar under it — +, two borderless dropdowns, Compact (a compact
		// handler exists) and the filled Send at the right.
		{Name: "chat-composer", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleUser, "Can you tidy up the README?")
			c.AppendMessage(inputs.ChatRoleAssistant, "Done — I grouped the install steps and fixed the broken links.")
			c.SetDropdowns([]inputs.ChatDropdown{
				{ID: "one", Options: []string{"option one", "option one b"}, Selected: 0},
				{ID: "two", Options: []string{"option two", "option two b"}, Selected: 0},
			})
			c.SubscribeCompactRequest(func() {})
			c.SetPlaceholder("Message…")
			return c
		}},

		// A turn running: a host widget docked in the drawer, flush on the
		// box's top edge, and Stop in Send's place (a Stop subscriber exists).
		{Name: "chat-composer-busy", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleUser, "Run the test suite and fix what fails.")
			c.AppendMessage(inputs.ChatRoleAssistant, "Running the tests now…")
			c.SetDropdowns([]inputs.ChatDropdown{
				{ID: "one", Options: []string{"option one"}, Selected: 0},
				{ID: "two", Options: []string{"option two"}, Selected: 0},
			})
			c.SetComposerAccessory(inputs.NewLabel("chat.host", "Host widget: whatever the host docks here"))
			c.SubscribeStop(func() {})
			c.SetBusy(true)
			c.SetPlaceholder("Message…")
			return c
		}},

		// The model picker open on its second model: three models in two
		// groups, the second chosen with efforts low/medium/high and high
		// selected, the effort segmented group pinned at the bottom of the
		// open list.
		{Name: "chat-model-picker", W: 480, H: 620, Make: func() core.Widget {
			c := inputs.NewChat("chat")
			c.AppendMessage(inputs.ChatRoleUser, "Which model should write this?")
			c.AppendMessage(inputs.ChatRoleAssistant, "Pick one in the bar below — effort follows the model.")
			c.SetModels([]inputs.ChatModel{
				{ID: "local-fast", Label: "Local Fast", Group: "Local", Efforts: []string{"low", "medium", "high", "xhigh"}},
				{ID: "local-think", Label: "Local Thinker", Group: "Local", Efforts: []string{"low", "medium", "high"}, DefaultEffort: "medium"},
				{ID: "remote-pro", Label: "Remote Pro", Group: "Remote"},
			})
			c.SetModelChoice("local-think", "high")
			c.SetPlaceholder("Message…")
			c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 620})
			c.ModelPicker().SetExpanded(true)
			return chatModelPickerOverlay{c}
		}},

		{Name: "chat-tabs", W: 480, H: 620, Make: func() core.Widget {
			ct := inputs.NewChatTabs("ct")
			c1 := ct.NewSession("Design")
			c1.AppendMessage(inputs.ChatRoleUser, "Design a login page")
			c1.AppendMessage(inputs.ChatRoleAssistant, "A centered card with email + password fields and a primary **Sign in** button.")
			c2 := ct.NewSession("Debug")
			c2.AppendMessage(inputs.ChatRoleUser, "Ask the model to summarize the doc")
			ct.ShowError(c2, "Model connection failed: dial tcp 192.168.48.1:11434: connection refused")
			ct.Select(1) // show the tab whose session carries the error banner
			return ct
		}},

		// The Accordion's Bare variant: no outline or fill, a one-line
		// header at the body text's size with the chevron beside the title,
		// and a flush body — the chat's Thinking disclosure, open and folded.
		{Name: "accordion-bare", W: 360, H: 120, Make: func() core.Widget {
			a := inputs.NewAccordion("a", "Thinking")
			a.SetVariant(inputs.AccordionBare)
			body := inputs.NewLabel("a.body", "The user wants cross-axis centering, so the layout's CrossAlign field is the answer.")
			body.Wrap = true
			body.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
			a.AddChild(body)
			return a
		}},
		{Name: "accordion-bare-collapsed", W: 360, H: 120, Make: func() core.Widget {
			a := inputs.NewAccordion("a", "Thinking")
			a.SetVariant(inputs.AccordionBare)
			a.SetExpanded(false)
			for i := 0; i < 30; i++ {
				a.Update()
			}
			return a
		}},

		{Name: "avatar-initials", W: 80, H: 80, Make: func() core.Widget {
			return inputs.NewAvatar("a", "RS")
		}},
		{Name: "avatar-rounded", W: 80, H: 80, Make: func() core.Widget {
			a := inputs.NewAvatar("a", "RS")
			a.Variant = inputs.AvatarRounded
			return a
		}},
		{Name: "avatar-icon", W: 80, H: 80, Make: func() core.Widget {
			a := inputs.NewAvatar("a", "")
			a.Icon = "person"
			return a
		}},
		{Name: "avatar-different", W: 80, H: 80, Make: func() core.Widget {
			// Different initials get a different hash-derived background
			// — when this is dropped next to "RS" the colours should differ.
			return inputs.NewAvatar("a", "JK")
		}},
		{Name: "avatar-jq", W: 80, H: 80, Make: func() core.Widget {
			return inputs.NewAvatar("a", "JQ")
		}},
		{Name: "avatar-mw", W: 80, H: 80, Make: func() core.Widget {
			return inputs.NewAvatar("a", "MW")
		}},
		{Name: "togglebutton-group", W: 320, H: 160, Make: func() core.Widget {
			g := inputs.NewSegmentedGroup("g", "Left", "Center", "Right")
			g.SetActive(1)
			return g
		}},
		{Name: "togglebutton-vertical", W: 320, H: 160, Make: func() core.Widget {
			g := inputs.NewSegmentedGroup("g", "One", "Two", "Three")
			g.Vertical = true
			// Flipping Vertical after the members exist re-seats the
			// segment corners only through RefreshConnectedStyles.
			g.RefreshConnectedStyles()
			g.SetActive(0)
			return g
		}},
		{Name: "backdrop", W: 280, H: 200, Make: func() core.Widget {
			return backdropSceneWidget()
		}},
		{Name: "skeleton-text", W: 240, H: 120, Make: func() core.Widget {
			s := inputs.NewSkeleton("s")
			s.Variant = inputs.SkeletonText
			s.Width = 200
			return s
		}},
		{Name: "skeleton-rect", W: 240, H: 120, Make: func() core.Widget {
			s := inputs.NewSkeleton("s")
			s.Variant = inputs.SkeletonRounded
			s.Width = 220
			s.Height = 100
			return s
		}},
		{Name: "skeleton-circle", W: 240, H: 120, Make: func() core.Widget {
			s := inputs.NewSkeleton("s")
			s.Variant = inputs.SkeletonCircular
			s.Width = 60
			s.Height = 60
			return s
		}},
		// A work board: four lanes — one with 25 cards (the lane limit holds
		// five back behind "Show 5 more", and the body scrolls), one over its
		// WIP limit, one empty — with one card selected.
		{Name: "kanban-board", W: 1000, H: 560, Make: func() core.Widget { return kanbanBoardScene(1000, 560, 0, false) }},
		// The same board at the Compact density: no field caption, no
		// progress rows and InsetUnitMd padding, so every tile is shorter.
		{Name: "kanban-board-compact", W: 1000, H: 560, Make: func() core.Widget { return kanbanBoardScene(1000, 560, 0, true) }},
		// The same board capped at 480 wide, where the lanes row scrolls
		// sideways. The canvas matches kanban-board's (one canvas per widget).
		{Name: "kanban-board-narrow", W: 1000, H: 560, Make: func() core.Widget { return kanbanBoardScene(1000, 560, 480, false) }},
		// The same four lanes, bound to a source that has not answered:
		// every lane shows two loading placeholders, no count chip, no
		// "No cards".
		{Name: "kanban-loading", W: 1000, H: 560, Make: func() core.Widget { return kanbanLoadingScene(1000, 560) }},
		// A card mid-drag with a guide: two targets in Working, one in
		// Queued, the second row hovered. Rows show the faint ring, the
		// hovered one the solid ring.
		{Name: "kanban-drag", W: 1000, H: 560, Make: func() core.Widget { return kanbanDragScene(1000, 560) }},
		// A card mid-drag with no move source: one row per lane, staged
		// over the middle lane so it sits between two tiles.
		{Name: "kanban-drag-local", W: 1000, H: 560, Make: func() core.Widget { return kanbanDragLocalScene(1000, 560) }},
		// The lane editor open over a board of four lanes: a vocabulary of
		// twelve values, three of them on no lane (the pool), the rest
		// collected by the lanes.
		{Name: "kanban-lane-editor", W: 1000, H: 560, Make: func() core.Widget { return kanbanLaneEditorScene(1000, 560) }},
		// Board settings open on the Cards tab over a board coloured by an
		// untoned field (Parent): every card with a parent carries a stripe
		// in the avatar colour of its parent's text, equal parents alike.
		{Name: "kanban-card-settings", W: 1000, H: 560, Make: func() core.Widget { return kanbanCardSettingsScene(1000, 560) }},
		// A filtered board: four filter fields, two rules, and the active
		// saved filter edited, so the band shows the picker with its dot,
		// two chips and the add button above the lanes.
		{Name: "kanban-filter", W: 1000, H: 560, Make: func() core.Widget { return kanbanFilterScene(1000, 560) }},
		// The same board with the saved-filter menu open.
		{Name: "kanban-filter-menu", W: 1000, H: 560, Make: func() core.Widget { return kanbanFilterMenuScene(1000, 560) }},
		{Name: "drawer-permanent", W: 320, H: 240, Make: func() core.Widget {
			d := inputs.NewDrawer("d")
			d.SetVariant(inputs.DrawerPermanent)
			d.Open = true
			d.Size = 200
			// Navigation content: a heading plus text rows. The drawer lays
			// each child out to its full interior rect, so one vertical
			// container holds the rows.
			nav := inputs.NewContainer("d.nav")
			nav.SetVariant(theme.ContainerPlain)
			nav.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(1)))
			heading := inputs.NewLabel("d.heading", "Mail")
			// Align the heading's text with the row labels: text buttons
			// inset their text by Space(3) (InsetUnitMd), so the heading
			// takes the same left inset.
			heading.SetPaddingLeft(float64(theme.Active().Tokens.Space(theme.InsetUnitMd)))
			nav.AddChild(heading)
			for _, item := range []struct{ id, text string }{
				{"d.inbox", "Inbox"},
				{"d.sent", "Sent"},
				{"d.drafts", "Drafts"},
			} {
				b := inputs.NewButton(item.id, item.text)
				b.SetVariant(theme.ButtonText)
				nav.AddChild(b)
			}
			d.AddChild(nav)
			return d
		}},
	}

	return append(scenes, registered...)
}

// kanbanBoardScene builds the board the kanban-board scenes show on a w×h
// canvas, capped at maxW wide when maxW > 0. It declares three card fields
// (Changed and Parent as text, Steps as progress) and gives most cards
// values; r1 has none. The backlog lane is scrolled to
// its end, so one still shot shows both its scrollbar and its "Show 5 more"
// button: the board is laid out once at the size the shot harness gives it
// (the canvas less an 8px inset, within the cap) to scroll.
func kanbanBoardScene(w, h, maxW int, compact bool) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "backlog", Title: "Backlog"},
		{Key: "doing", Title: "In progress", WipLimit: 2, Tone: inputs.ToneInfo},
		{Key: "review", Title: "Review", Tone: inputs.ToneWarning},
		{Key: "done", Title: "Done", Tone: inputs.ToneSuccess},
	})
	// Three host fields: two text, one progress. The board gives none of
	// them a meaning; the scene just shows their values.
	kb.SetCardFields([]inputs.KanbanCardField{
		{Key: "changed", Label: "Changed", Shown: true},
		{Key: "parent", Label: "Parent", Shown: true},
		{Key: "steps", Label: "Steps", Shown: true},
	})
	cards := []inputs.KanbanCard{
		{Key: "d1", Column: "doing", Title: "Keyboard selection", Badge: "Blocked", BadgeTone: inputs.ToneError, Labels: []string{"ui"}, Assignees: []string{"Ada Lovelace"}, Values: []inputs.KanbanCardValue{
			{Key: "changed", Text: "12m"}, {Key: "parent", Text: "Board keyboard support"},
		}},
		{Key: "d2", Column: "doing", Title: "Lane limit", Badge: "Running", BadgeTone: inputs.ToneInfo, Icon: theme.IconFilter, IconLabel: "Feature", Values: []inputs.KanbanCardValue{
			{Key: "changed", Text: "3h"}, {Key: "steps", Text: "3 of 7", Progress: 3.0 / 7, HasProgress: true, Tone: inputs.ToneInfo},
		}},
		{Key: "d3", Column: "doing", Title: "Reconcile tiles by key without rebuilding them", Icon: "task_alt", IconLabel: "Plan task", Labels: []string{"perf", "board"}, Assignees: []string{"Grace Hopper", "Alan Turing"}, Values: []inputs.KanbanCardValue{
			{Key: "changed", Text: "2d"}, {Key: "parent", Text: "Plan 448 — review the lanes"}, {Key: "steps", Text: "6 of 7", Progress: 6.0 / 7, HasProgress: true, Tone: inputs.ToneSuccess},
		}},
		// r1 carries no values: its row keeps the spacer.
		{Key: "r1", Column: "review", Title: "Split kanban.go", Badge: "Needs review", BadgeTone: inputs.ToneWarning, Icon: "build", IconLabel: "Refactor"},
	}
	for i := 1; i <= 25; i++ {
		cards = append(cards, inputs.KanbanCard{
			Key: data.Key("b" + strconv.Itoa(i)), Column: "backlog",
			Title: "Backlog item " + strconv.Itoa(i), Badge: "P" + strconv.Itoa(1+i%3),
			Values: []inputs.KanbanCardValue{{Key: "changed", Text: strconv.Itoa(i) + "d"}},
		})
	}
	kb.SetCards(cards)
	kb.SetCardCompact(compact)
	if compact {
		// A choice, progress included, so the compact picture shows progress
		// on the body row instead of hiding every field.
		kb.SetShownCardFields([]string{"changed", "parent", "steps"})
	}
	// Select d2 the way a user does: a click on its tile.
	if tile, ok := core.FindByID(kb, "kb.card.doing.d2").(*inputs.Card); ok {
		tile.OnMouseUp(&core.MouseEvent{Button: core.MouseButtonLeft})
	}
	const inset = 8
	bw := w - 2*inset
	if maxW > 0 {
		kb.SetMaxSize(maxW, 0)
		bw = min(bw, maxW)
	}
	_ = kb.Measure(render.Constraints{MaxW: bw, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: bw, H: h - 2*inset})
	if body, ok := core.FindByID(kb, "kb.col.backlog.colbody").(*inputs.Container); ok {
		body.ScrollTo(0, h*10) // clamped to the end of the lane
	}
	return kb
}

// kanbanHeldSource is a KanbanSource whose pages are never answered, so a
// board bound to it stays awaiting its first answer.
type kanbanHeldSource struct {
	changes core.Publisher[data.Change[inputs.KanbanCard]]
}

func (s *kanbanHeldSource) Changes() *core.Publisher[data.Change[inputs.KanbanCard]] {
	return &s.changes
}

func (s *kanbanHeldSource) Page(_ data.Key, _, _ int, _ func(data.Page[inputs.KanbanCard], error)) {}

// kanbanLoadingScene builds the board the kanban-loading shot shows: the
// kanban-board lanes, bound to a source that has not answered, so every
// lane is a loading lane.
func kanbanLoadingScene(w, h int) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "backlog", Title: "Backlog"},
		{Key: "doing", Title: "In progress", WipLimit: 2, Tone: inputs.ToneInfo},
		{Key: "review", Title: "Review", Tone: inputs.ToneWarning},
		{Key: "done", Title: "Done", Tone: inputs.ToneSuccess},
	})
	kb.SetSource(&kanbanHeldSource{})
	const inset = 8
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	return kb
}

// kanbanDragGuide offers one fixed target list for the drag scenes: moves
// the shots stage, persisted nowhere.
type kanbanDragGuide struct {
	targets map[data.Key][]inputs.KanbanMoveTarget
}

func (g kanbanDragGuide) MoveCard(card data.Key, target inputs.KanbanMoveTarget, index int, done func(bool)) {
	done(true)
}

func (g kanbanDragGuide) MoveTargets(card data.Key) []inputs.KanbanMoveTarget {
	return g.targets[card]
}

// kanbanDragScene builds the board the kanban-drag shot shows: four lanes
// whose values collect several card values, one card mid-drag with a guide
// that offers two targets in Working and one in Queued, the second row
// hovered.
func kanbanDragScene(w, h int) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "queued", Title: "Queued", Values: []data.Key{"queued"}},
		{Key: "working", Title: "Working", Tone: inputs.ToneInfo, Values: []data.Key{"merging", "fixing"}},
		{Key: "needs", Title: "Needs me", Tone: inputs.ToneWarning, Values: []data.Key{"blocked"}},
		{Key: "done", Title: "Done", Tone: inputs.ToneSuccess, Values: []data.Key{"done"}},
	})
	kb.SetCards([]inputs.KanbanCard{
		{Key: "q1", Column: "queued", Title: "Import the archive"},
		{Key: "q2", Column: "queued", Title: "Draft the summary", Badge: "P2"},
		{Key: "q3", Column: "queued", Title: "File the receipts"},
		{Key: "w1", Column: "merging", Title: "Merge the index", Badge: "Merging", BadgeTone: inputs.ToneInfo},
		{Key: "w2", Column: "fixing", Title: "Fix the export"},
		{Key: "w3", Column: "merging", Title: "Review the charts"},
		{Key: "n1", Column: "blocked", Title: "Waiting on numbers", Badge: "Blocked", BadgeTone: inputs.ToneWarning},
		{Key: "n2", Column: "blocked", Title: "Waiting on art"},
	})
	kb.SetMoveSource(kanbanDragGuide{targets: map[data.Key][]inputs.KanbanMoveTarget{
		"n1": {
			{ID: "t-requeue", Value: "queued", Label: "Requeue"},
			{ID: "t-accept", Value: "merging", Label: "Accept"},
			{ID: "t-revise", Value: "fixing", Label: "Revise"},
		},
	}})
	kb.StageCardDrag("n1", 1)
	return kb
}

// kanbanDragLocalScene builds the board the kanban-drag-local shot shows:
// three plain lanes with no move source, a drag staged over the middle lane
// so its row sits between two tiles with the tiles parted around it.
func kanbanDragLocalScene(w, h int) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "Doing"},
		{Key: "done", Title: "Done"},
	})
	kb.SetCards([]inputs.KanbanCard{
		{Key: "a", Column: "doing", Title: "First"},
		{Key: "b", Column: "doing", Title: "Second"},
		{Key: "c", Column: "todo", Title: "Third"},
	})
	const inset = 8
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	ta := core.FindByID(kb, "kb.card.doing.a")
	tb := core.FindByID(kb, "kb.card.doing.b")
	if ta != nil && tb != nil {
		ab, bb := ta.Bounds(), tb.Bounds()
		if ab.Y > bb.Y {
			ab, bb = bb, ab
		}
		pos := render.Point{X: ab.X + ab.W/2, Y: (ab.Y + ab.H + bb.Y) / 2}
		kb.OnDragOver(&core.DragEvent{PayloadType: inputs.KanbanCardPayloadType,
			Payload: inputs.KanbanCardDrag{Source: kb, Key: "c"}, Pos: pos})
	}
	return kb
}

// kanbanLaneEditorAgeSource is the lane-editor scene's card source: an
// in-memory log that also implements inputs.KanbanAgeScopedSource so the
// editor offers "Days shown" and capped lanes caption their age. It ignores
// the caps.
type kanbanLaneEditorAgeSource struct{ *inputs.KanbanSliceSource }

// SetValueMaxAge implements inputs.KanbanAgeScopedSource (ignored).
func (s *kanbanLaneEditorAgeSource) SetValueMaxAge(map[data.Key]time.Duration) {}

// kanbanLaneEditorScene builds a board on a w×h canvas whose lanes collect
// several values each, with Board settings open on the Lanes tab. Board
// settings is a popover, so the scene paints it through DrawOverlay (the
// shot harness has no popup layer).
func kanbanLaneEditorScene(w, h int) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetValues([]inputs.KanbanValue{
		{Key: "queued", Label: "Queued"},
		{Key: "preparing", Label: "Preparing"},
		{Key: "running", Label: "Running"},
		{Key: "checking", Label: "Checking"},
		{Key: "reviewing", Label: "Reviewing"},
		{Key: "waiting", Label: "Waiting"},
		{Key: "failed", Label: "Failed"},
		{Key: "approval", Label: "Approval"},
		{Key: "done", Label: "Done"},
		{Key: "withdrawn", Label: "Withdrawn"},
		{Key: "dismissed", Label: "Dismissed"},
		{Key: "archived", Label: "Archived"},
	})
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "queued", Title: "Queued", Values: []data.Key{"queued"}},
		{Key: "working", Title: "Working", WipLimit: 3, Tone: inputs.ToneInfo, Values: []data.Key{"preparing", "running", "checking", "reviewing"}},
		{Key: "needs", Title: "Needs me", Tone: inputs.ToneWarning, Values: []data.Key{"waiting", "failed", "approval"}},
		{Key: "done", Title: "Done", MaxAgeDays: 14, Tone: inputs.ToneSuccess, Values: []data.Key{"done"}},
	})
	kb.SetSource(&kanbanLaneEditorAgeSource{KanbanSliceSource: inputs.NewKanbanSliceSource(
		inputs.KanbanCard{Key: "c1", Column: "queued", Title: "Import the archive"},
		inputs.KanbanCard{Key: "c2", Column: "running", Title: "Resize the thumbnails", Badge: "Running", BadgeTone: inputs.ToneInfo},
		inputs.KanbanCard{Key: "c3", Column: "checking", Title: "Rebuild the index"},
		inputs.KanbanCard{Key: "c4", Column: "failed", Title: "Send the digest", Badge: "Failed", BadgeTone: inputs.ToneError, Labels: []string{"retry"}},
		inputs.KanbanCard{Key: "c5", Column: "done", Title: "Rotate the keys"},
	)})
	kb.SetLayoutStore(inputs.NewMemoryKanbanLayoutStore())
	const inset = 8
	// The board fills the canvas, as a board does in a window; its few
	// cards alone would measure it short, and the editor is capped to it.
	kb.SetMinSize(w-2*inset, h-2*inset)
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	kb.OpenSettingsTab("Lanes")
	return kanbanSettingsOverlay{kb}
}

// kanbanSettingsOverlay paints a board's open Board settings on top of it.
type kanbanSettingsOverlay struct{ *inputs.Kanban }

// DrawOverlay paints the Board settings popover.
func (o kanbanSettingsOverlay) DrawOverlay(s canvas.Surface) { o.DrawSettingsOverlay(s) }

// kanbanCardSettingsScene builds a board on a w×h canvas with both settings
// vocabularies — lane values and six card fields, Changed and Parent shown —
// coloured by Parent, an untoned field, with Board settings open on the
// Cards tab. Board settings is a popover, so the scene paints it through
// DrawOverlay.
func kanbanCardSettingsScene(w, h int) core.Widget {
	kb := inputs.NewKanban("kb")
	kb.SetValues([]inputs.KanbanValue{
		{Key: "todo", Label: "To Do"}, {Key: "doing", Label: "In progress"}, {Key: "done", Label: "Done"},
	})
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "In progress", Tone: inputs.ToneInfo},
		{Key: "done", Title: "Done", Tone: inputs.ToneSuccess},
	})
	kb.SetCardFields([]inputs.KanbanCardField{
		{Key: "changed", Label: "Changed", Shown: true},
		{Key: "kind", Label: "Kind"},
		{Key: "state", Label: "State"},
		{Key: "assignee", Label: "Assignee"},
		{Key: "parent", Label: "Parent", Shown: true},
		{Key: "created", Label: "Created"},
	})
	parent := func(changed, p string) []inputs.KanbanCardValue {
		vals := []inputs.KanbanCardValue{{Key: "changed", Text: changed}}
		if p != "" {
			vals = append(vals, inputs.KanbanCardValue{Key: "parent", Text: p})
		}
		return vals
	}
	// Enough cards that each lane's lower tiles show below the popover.
	kb.SetCards([]inputs.KanbanCard{
		{Key: "t1", Column: "todo", Title: "Lane limit", Badge: "P2", Values: parent("3h", "Board polish")},
		{Key: "t2", Column: "todo", Title: "Remember the open tab", Values: parent("1d", "Board settings")},
		{Key: "t3", Column: "todo", Title: "Write the release notes", Values: parent("2d", "")},
		{Key: "t4", Column: "todo", Title: "Density per board", Values: parent("2d", "Board settings")},
		{Key: "t5", Column: "todo", Title: "Empty lane copy", Values: parent("3d", "Board polish")},
		{Key: "t6", Column: "todo", Title: "Tidy the band", Values: parent("4d", "")},
		{Key: "g1", Column: "doing", Title: "Colour cards by a field", Badge: "Running", BadgeTone: inputs.ToneInfo, Assignees: []string{"Ada Lovelace"}, Values: parent("12m", "Board settings")},
		{Key: "g2", Column: "doing", Title: "Keyboard selection", Labels: []string{"ui"}, Values: parent("40m", "Board polish")},
		{Key: "g3", Column: "doing", Title: "Stripe on the leading edge", Values: parent("1h", "Board settings")},
		{Key: "g4", Column: "doing", Title: "Show more button", Values: parent("2h", "Board polish")},
		{Key: "g5", Column: "doing", Title: "Compact tiles", Assignees: []string{"Grace Hopper"}, Values: parent("3h", "Board settings")},
		{Key: "n1", Column: "done", Title: "Split kanban.go", Values: parent("5d", "Board polish")},
		{Key: "n2", Column: "done", Title: "Card fields", Values: parent("6d", "Card fields")},
		{Key: "n3", Column: "done", Title: "Field caption", Values: parent("6d", "Card fields")},
		{Key: "n4", Column: "done", Title: "Progress rows", Values: parent("7d", "Card fields")},
		{Key: "n5", Column: "done", Title: "Lane tones", Values: parent("9d", "")},
	})
	kb.SetLayoutStore(inputs.NewMemoryKanbanLayoutStore())
	kb.SetCardColorBy("parent")
	const inset = 8
	kb.SetMinSize(w-2*inset, h-2*inset)
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	kb.OpenSettingsTab("Cards")
	return kanbanSettingsOverlay{kb}
}

// kanbanFilterBoard builds the board behind the kanban-filter shots: three
// lanes over five cards with four filter fields. The viewer owns "P1 perf"
// (priority P1), applied and then edited with a label rule, so the bar
// shows the picker with its dot, two chips and the add button.
func kanbanFilterBoard(id string) *inputs.Kanban {
	kb := inputs.NewKanban(id)
	kb.SetColumns([]inputs.KanbanColumn{
		{Key: "todo", Title: "To Do"},
		{Key: "doing", Title: "Doing", Tone: inputs.ToneInfo},
		{Key: "done", Title: "Done", Tone: inputs.ToneSuccess},
	})
	kb.SetCards([]inputs.KanbanCard{
		{Key: "a", Column: "todo", Title: "Split kanban.go", Badge: "P1", BadgeTone: inputs.ToneError, Labels: []string{"refactor"}, Assignees: []string{"Ada"}},
		{Key: "b", Column: "todo", Title: "Keyboard selection", Badge: "P2", Labels: []string{"ui"}, Assignees: []string{"Grace"}},
		{Key: "c", Column: "doing", Title: "Lane limit", Badge: "P1", BadgeTone: inputs.ToneError, Labels: []string{"perf"}, Assignees: []string{"Ada"}},
		{Key: "d", Column: "doing", Title: "Reconcile tiles", Badge: "P3", Labels: []string{"perf"}},
		{Key: "e", Column: "done", Title: "Rotate the keys", Badge: "P1", BadgeTone: inputs.ToneError, Labels: []string{"chore"}, Assignees: []string{"Grace"}},
	})
	kb.SetFilterFields([]inputs.KanbanFilterField{
		{Ref: "badge", Title: "Priority", Kind: inputs.FilterKindEnum, Options: []inputs.ComboOption{{Value: "P1", Label: "P1"}, {Value: "P2", Label: "P2"}, {Value: "P3", Label: "P3"}}},
		{Ref: "labels", Title: "Label", Kind: inputs.FilterKindText},
		{Ref: "assignees", Title: "Assignee", Kind: inputs.FilterKindText},
		{Ref: "title", Title: "Title", Kind: inputs.FilterKindText},
	})
	kb.SetSavedFilters(inputs.NewMemorySavedFilterStore())
	kb.SetColumnFilter(0, inputs.ColumnFilter{Op: inputs.FilterIsOneOf, Values: []string{"P1"}})
	if err := kb.SaveNewFilter("P1 perf", "", false); err != nil {
		panic(err)
	}
	// Edited after the save: the live query holds one rule more.
	kb.SetColumnFilter(1, inputs.ColumnFilter{Op: inputs.FilterContains, Value: "perf"})
	return kb
}

// kanbanFilterScene lays the filtered board out over a w×h canvas. The band
// with the picker and chips paints inline, so no overlay is needed.
func kanbanFilterScene(w, h int) core.Widget {
	kb := kanbanFilterBoard("kb")
	const inset = 8
	// The board fills the canvas, as a board does in a window; its few
	// cards alone would measure it short, and the band sits above the lanes.
	kb.SetMinSize(w-2*inset, h-2*inset)
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	return kb
}

// kanbanFilterMenuScene lays the same board out and opens the saved-filter
// menu. The menu is a popover, so the scene paints it through DrawOverlay
// (the shot harness has no popup layer).
func kanbanFilterMenuScene(w, h int) core.Widget {
	kb := kanbanFilterBoard("kb")
	const inset = 8
	kb.SetMinSize(w-2*inset, h-2*inset)
	_ = kb.Measure(render.Constraints{MaxW: w - 2*inset, MaxH: h - 2*inset})
	kb.Layout(render.Rect{X: inset, Y: inset, W: w - 2*inset, H: h - 2*inset})
	kb.OpenSavedFilterMenu()
	return kanbanFilterMenuOverlay{kb}
}

// chatModelPickerOverlay paints a chat's open model picker on top of it: the
// harness draws only the scene widget's own overlay, and the picker is a child.
type chatModelPickerOverlay struct{ *inputs.Chat }

// DrawOverlay paints the open model list.
func (o chatModelPickerOverlay) DrawOverlay(s canvas.Surface) { o.ModelPicker().DrawOverlay(s) }

// kanbanFilterMenuOverlay paints a board's open saved-filter menu on top of it.
type kanbanFilterMenuOverlay struct{ *inputs.Kanban }

// DrawOverlay paints the saved-filter picker's floating UI.
func (o kanbanFilterMenuOverlay) DrawOverlay(s canvas.Surface) { o.DrawSavedFilterOverlay(s) }

// backdropSceneWidget builds the backdrop shot: a card-like underlay (a
// heading label, a text input and a filled button) with an open Backdrop
// over it, so the shot shows content dimmed by the scrim.
func backdropSceneWidget() core.Widget {
	underlay := inputs.NewContainer("b.underlay")
	underlay.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(2)))
	underlay.AddChild(inputs.NewLabel("b.heading", "Share document"))
	search := inputs.NewTextInput("b.search")
	search.SetLabel("Search")
	search.SetText("quarterly report")
	underlay.AddChild(search)
	invite := inputs.NewButton("b.invite", "Send invite")
	invite.SetVariant(theme.ButtonFilled)
	underlay.AddChild(invite)

	scrim := inputs.NewBackdrop("b.scrim")
	scrim.Open = true
	// Drive fade to full so the snapshot shows the scrim at its
	// resting opacity rather than mid-fade-in.
	for i := 0; i < 30; i++ {
		scrim.Update()
	}

	wrap := &backdropScene{BaseWidget: core.NewBaseWidget("b")}
	wrap.SetSelf(wrap)
	wrap.AddChild(underlay)
	wrap.AddChild(scrim)
	return wrap
}

// backdropScene stacks an underlay and a Backdrop on top of each other.
//
// This is a scene-only exception: it exists only because no overlay layout
// exists (glimmer's layouts place children side by side, not on top of each
// other), it ships in no UI, and it is the one place the scenes package
// paints children by hand.
type backdropScene struct {
	*core.BaseWidget
}

// Measure returns the canvas-inset size.
func (b *backdropScene) Measure(c render.Constraints) render.Size {
	return b.ClampToHints(render.Size{W: c.MaxW, H: c.MaxH}, c)
}

// Layout places the underlay full-size and the backdrop over it.
func (b *backdropScene) Layout(r render.Rect) {
	b.SetBounds(r)
	for _, ch := range b.Children() {
		ch.Layout(r)
	}
}

// Draw paints the underlay then the backdrop.
func (b *backdropScene) Draw(s canvas.Surface) {
	for _, ch := range b.Children() {
		ch.Draw(s)
	}
}

// Lookup returns the scene with that name. The second result is false for an
// unknown name — a caller showing a widget must fall back visibly rather than
// render nothing, since a blank panel reads as a broken preview.
func Lookup(name string) (Scene, bool) {
	for _, s := range All() {
		if s.Name == name {
			return s, true
		}
	}
	return Scene{}, false
}

// firstAccordion returns the first Accordion under w in tree order, or nil.
func firstAccordion(w core.Widget) *inputs.Accordion {
	if a, ok := w.(*inputs.Accordion); ok {
		return a
	}
	for _, ch := range w.Children() {
		if a := firstAccordion(ch); a != nil {
			return a
		}
	}
	return nil
}
