// Package tabviewshots provides TabView (MUI Tabs / Navigation Rail)
// widget shot factories shared by the widget-shots binary (which renders
// each Shot to a PNG) and by the glimmer/containers state-assertion tests
// (which build the same widget and inspect its observable state without
// rendering).
//
// Mirrors the cmd/widget-shots/autocompleteshots layout: a single Shot
// struct with a factory, dimensions, human-facing Desc, and Expect lines
// that the verification doc reads back to a human reviewer.
package tabviewshots

import (
	"fmt"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Shot describes one TabView variant.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.TabView
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.TabView into a core.Widget
// so the widget-shots binary can render through its shared render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every TabView shot in stable order. The widget-shots binary
// appends these to its shots slice; the state-assertion suite iterates
// over the same slice.
func All() []Shot {
	return []Shot{
		// Basic horizontal
		shotStandard(),
		shotPrimaryEmphasis(),
		shotStandardActiveMid(),
		shotFullWidth(),
		shotScrollable(),
		shotCentered(),
		shotSingleTab(),
		shotManyTabsNoScroll(),
		shotManyTabsScrollableEditor(),

		// Icons & badges & tooltips
		shotWithIcons(),
		shotWithBadges(),
		shotCountBadges(),
		shotTabWithTooltip(),

		// Vertical / rail
		shotVertical(),
		shotVerticalIconOnly(),
		shotVerticalNarrowRail(),

		// Closable
		shotClosable(),
		shotClosableHovered(),
		shotClosableDirtyDot(),
		shotClosableDirtyHovered(),
		shotClosableOneTab(),

		// Designer affordances
		shotWithAddButton(),
		shotScrollableWithAddButton(),

		// Sparse rail: spacers + action buttons
		shotVerticalSpacer(),
		shotHorizontalSpacer(),
		shotVerticalActionTrailing(),
		shotVerticalSpacerAndAction(),

		// Density / chrome
		shotCustomStripHeight(),
	}
}

// ── helpers ──────────────────────────────────────────────────────────────

// pageLabel builds the per-tab content widget: a padded body so no text
// sits on the content border. A Container with a Space(2) inset holds the
// label, keeping body text off the border in every shot.
func pageLabel(id, text string) core.Widget {
	c := inputs.NewContainer(id + "-body")
	pad := theme.Active().Tokens.Space(2)
	c.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
	c.AddChild(inputs.NewLabel(id, text))
	return c
}

// ── shot factories ───────────────────────────────────────────────────────

func shotStandard() Shot {
	return Shot{
		Name: "tabview-standard", W: 720, H: 480,
		Desc:   "Default TabView, three tabs, Variant=Standard. Tab 0 active — the active-tab Primary underline sits under the first label.",
		Expect: "Strip across the top with three left-aligned tab labels ('One', 'Two', 'Three'). 3dp Primary underline beneath 'One'. Content area below shows 'Page 1 content'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("standard")
			tv.AddTab("One", pageLabel("p1", "Page 1 content"))
			tv.AddTab("Two", pageLabel("p2", "Page 2 content"))
			tv.AddTab("Three", pageLabel("p3", "Page 3 content"))
			return tv
		},
	}
}

func shotPrimaryEmphasis() Shot {
	return Shot{
		Name: "tabview-primary-emphasis", W: 720, H: 480,
		Desc:   "TabView with Emphasis=TabPrimary + FullWidth tabs — the M3 primary-tab style. The active indicator is a label-width bar with rounded top corners, clearly shorter than the (wide) tab slot.",
		Expect: "Three equal-width tabs; beneath the centred 'One' label a short, rounded-top Primary indicator the width of the label — not the full tab slot.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("primary")
			tv.Emphasis = inputs.TabPrimary
			tv.SetVariant(inputs.TabVariantFullWidth)
			tv.AddTab("One", pageLabel("p1", "Page 1 content"))
			tv.AddTab("Two", pageLabel("p2", "Page 2 content"))
			tv.AddTab("Three", pageLabel("p3", "Page 3 content"))
			return tv
		},
	}
}

func shotStandardActiveMid() Shot {
	return Shot{
		Name: "tabview-standard-active-mid", W: 720, H: 480,
		Desc:   "Same Standard variant, but tab 1 is selected — the Primary indicator has moved to the middle label.",
		Expect: "Three tab labels at the top; 3dp Primary underline beneath the middle label ('Two'). Content area shows 'Page 2 content'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("standard-mid")
			tv.AddTab("One", pageLabel("p1", "Page 1 content"))
			tv.AddTab("Two", pageLabel("p2", "Page 2 content"))
			tv.AddTab("Three", pageLabel("p3", "Page 3 content"))
			tv.Select(1)
			return tv
		},
	}
}

func shotFullWidth() Shot {
	return Shot{
		Name: "tabview-fullwidth", W: 720, H: 480,
		Desc:   "Variant=TabVariantFullWidth — each of the three tabs claims an equal third of the strip width, regardless of label length.",
		Expect: "Three tab buttons spanning the full strip in equal thirds. Active indicator under the first tab. Labels centered within their slots.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("fullwidth")
			tv.SetVariant(inputs.TabVariantFullWidth)
			tv.AddTab("One", pageLabel("p1", "Page 1 content"))
			tv.AddTab("Two", pageLabel("p2", "Page 2 content"))
			tv.AddTab("Three", pageLabel("p3", "Page 3 content"))
			return tv
		},
	}
}

func shotScrollable() Shot {
	return Shot{
		Name: "tabview-scrollable", W: 720, H: 480,
		Desc:   "Eight long-labelled tabs with the strip capped at 320px wide (Standard — overflow pans automatically). A wheel gesture drives scrollX past zero so the first tab is partially hidden and both edge chevrons are usable.",
		Expect: "Strip with chevron-left and chevron-right arrows in OnSurfaceVariant tone at the left/right edges (both active because there's overflow on both sides), the middle band showing the visible slice of tabs clipped to the inner span.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("scrollable")
			// Labels chosen long enough that 8 of them naturally exceed the
			// 320px strip, leaving scroll room for the wheel gesture below.
			labels := []string{
				"Overview", "Details", "Settings", "Permissions",
				"History", "Audit Log", "Integrations", "Webhooks",
			}
			for i, lbl := range labels {
				tv.AddTab(lbl, pageLabel(fmt.Sprintf("p%d", i), fmt.Sprintf("Page %s", lbl)))
			}
			// Cap the widget so the harness lays it out at 320 wide (the
			// kanbanBoardScene precedent): the strip then overflows and the
			// wheel offset applies at the width the harness will use.
			tv.SetMaxSize(320, 0)
			// Drive scrollX through the public OnWheel handler so the shot
			// reflects what a user's wheel gesture would produce. Layout
			// first so OnWheel sees a non-empty Bounds (the handler hit-
			// tests Pos.Y against the strip's vertical extent) and so the
			// active tab has a measured width to use as the scroll step.
			tv.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
			if tv.OnWheel != nil {
				ev := &core.WheelEvent{Pos: render.Point{X: 10, Y: 10}, DY: -1}
				tv.OnWheel(ev)
			}
			return tv
		},
	}
}

func shotCentered() Shot {
	return Shot{
		Name: "tabview-centered", W: 720, H: 480,
		Desc:   "Variant=Standard + Centered=true. Three short tabs, natural width well under the strip — the run is horizontally centered.",
		Expect: "Three tab labels grouped in the middle of the strip with equal left/right margins; not anchored to the left edge.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("centered")
			tv.Centered = true
			tv.AddTab("A", pageLabel("pa", "Page A"))
			tv.AddTab("B", pageLabel("pb", "Page B"))
			tv.AddTab("C", pageLabel("pc", "Page C"))
			return tv
		},
	}
}

func shotSingleTab() Shot {
	return Shot{
		Name: "tabview-single-tab", W: 720, H: 480,
		Desc:   "Edge case: only one tab. Strip still draws the divider; the lone tab is active and its underline spans its natural width.",
		Expect: "One tab labelled 'Only' at the top-left, with a Primary underline beneath it. Content area below shows 'Page only'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("single")
			tv.AddTab("Only", pageLabel("po", "Page only"))
			return tv
		},
	}
}

func shotManyTabsNoScroll() Shot {
	return Shot{
		Name: "tabview-many-tabs-no-scroll", W: 720, H: 480,
		Desc:   "Five short tabs in a wide-enough strip — Variant=Standard so each tab takes its natural width, no overflow, no scrolling.",
		Expect: "Five short tab labels (A B C D E) left-aligned across the strip with their natural widths; no scroll affordance, full strip visible.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("many-no-scroll")
			for _, lbl := range []string{"A", "B", "C", "D", "E"} {
				tv.AddTab(lbl, pageLabel("p"+lbl, "Page "+lbl))
			}
			return tv
		},
	}
}

// editorTabLabels mirrors the long-filename tabs that the designer's
// canvas tab strip accumulates as the user opens .glimmer.go files —
// the user-reported scenario where the rightmost tab clips off the
// strip's right edge at typical window widths.
var editorTabLabels = []string{
	"Untitled",
	"people.glimmer.go",
	"groups.glimmer.go",
	"templates.glimmer.go",
	"ticket_links.glimmer.go",
	"tickets.glimmer.go",
	"workflow.glimmer.go",
	"workflow_states.glimmer.go",
}

func shotManyTabsScrollableEditor() Shot {
	return Shot{
		Name: "tabview-many-tabs-scrollable-editor", W: 720, H: 480,
		Desc:   "Same eight long file-name tabs as tabview-many-tabs-overflow on a standard strip. Tabs keep their natural widths; the strip overflows via wheel + edge chevrons instead of clipping.",
		Expect: "Tab strip with a chevron-right arrow at the right edge (the left chevron appears once the strip scrolls). Tab labels fit at natural widths inside the inner span; the rightmost tab(s) are off-screen but reachable via the right chevron / mouse wheel. No tab is silently clipped at the strip edge.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("many-scrollable")
			tv.Closable = true
			for i, lbl := range editorTabLabels {
				tv.AddTab(lbl, pageLabel(fmt.Sprintf("p%d", i), "Page "+lbl))
			}
			return tv
		},
	}
}

func shotWithIcons() Shot {
	return Shot{
		Name: "tabview-with-icons", W: 720, H: 480,
		Desc:   "Each tab carries a leading Material Symbols icon set via SetTabIcon. The icon renders to the left of the label via the underlying Button's StartIcon path (sized to 18dp so it doesn't crowd the active-tab underline).",
		Expect: "Three tabs labelled 'Home', 'Search', 'Settings' each with an icon glyph to the left of the label, all three fully inside the widget. Active underline under the first tab.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("with-icons")
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Search", pageLabel("p2", "Search page"))
			tv.AddTab("Settings", pageLabel("p3", "Settings page"))
			tv.SetTabIcon(0, "home")
			tv.SetTabIcon(1, "search")
			tv.SetTabIcon(2, "settings")
			return tv
		},
	}
}

func shotWithBadges() Shot {
	return Shot{
		Name: "tabview-with-badges", W: 720, H: 480,
		Desc:   "Mix of label widths and badge variants: a long-label dot tab ('Notifications'), a short-label dot tab ('Drafts'), a single-digit count tab ('Spam' = 5), and a multi-digit count tab ('Updates' = 42). Dots anchor at the end of their label (X = label end + small inset, Y = top inset). Single-digit counts render as a true circle in UIFaceSmall; multi-digit counts grow horizontally into a rounded pill.",
		Expect: "Five tabs ('Inbox', 'Notifications', 'Drafts', 'Spam', 'Updates'). 'Notifications' and 'Drafts' each have a small Primary dot right after the last letter, near the top edge — at different X positions because the labels are different widths. 'Spam' has an Error-toned '5' circle; 'Updates' has a wider '42' pill — both with the count centered vertically and horizontally in the badge, in the smaller UI font.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("with-badges")
			tv.AddTab("Inbox", pageLabel("p1", "Inbox"))
			tv.AddTab("Notifications", pageLabel("p2", "Notifications"))
			tv.AddTab("Drafts", pageLabel("p3", "Drafts"))
			tv.AddTab("Spam", pageLabel("p4", "Spam"))
			tv.AddTab("Updates", pageLabel("p5", "Updates"))
			longDot := inputs.NewBadge("dot-long")
			tv.SetTabBadge(1, longDot)
			shortDot := inputs.NewBadge("dot-short")
			tv.SetTabBadge(2, shortDot)
			count := inputs.NewBadge("count")
			count.SetCount(5)
			tv.SetTabBadge(3, count)
			countBig := inputs.NewBadge("count-big")
			countBig.SetCount(42)
			tv.SetTabBadge(4, countBig)
			return tv
		},
	}
}

func shotCountBadges() Shot {
	return Shot{
		Name: "tabview-count-badges", W: 720, H: 480,
		Desc:   "Tabs Inbox, Drafts, Sent with count badges via SetTabBadgeCount: Inbox 12, Drafts 3, Sent none. Inbox selected.",
		Expect: "Three tabs ('Inbox', 'Drafts', 'Sent'). 'Inbox' shows a count badge reading '12', 'Drafts' shows '3', 'Sent' shows no badge. Inbox is the active tab with its underline.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("count-badges")
			tv.AddTab("Inbox", pageLabel("p1", "Inbox"))
			tv.AddTab("Drafts", pageLabel("p2", "Drafts"))
			tv.AddTab("Sent", pageLabel("p3", "Sent"))
			tv.SetTabBadgeCount(0, 12)
			tv.SetTabBadgeCount(1, 3)
			return tv
		},
	}
}

func shotTabWithTooltip() Shot {
	return Shot{
		Name: "tabview-tab-with-tooltip", W: 720, H: 480,
		Desc:   "Tab 1 carries an explicit SetTabTooltip text. The tooltip is dormant in a static shot (the pointer isn't hovering it), but the field is set — the state assertion proves it.",
		Expect: "Three tabs ('Edit', 'Preview', 'Diff'). Visually identical to the standard shot; the tooltip on 'Preview' only appears on hover at runtime.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("with-tooltip")
			tv.AddTab("Edit", pageLabel("p1", "Edit"))
			tv.AddTab("Preview", pageLabel("p2", "Preview"))
			tv.AddTab("Diff", pageLabel("p3", "Diff"))
			tv.SetTabTooltip(1, "Toggle preview pane")
			return tv
		},
	}
}

func shotVertical() Shot {
	return Shot{
		Name: "tabview-vertical", W: 720, H: 480,
		Desc:   "Vertical=true — left-edge rail with content on the right. Four tabs, labels visible. Active indicator is a 3dp Primary bar on the rail's right edge.",
		Expect: "Left rail (default 160px wide) holding four uppercase labels ('HOME', 'INBOX', 'OUTBOX', 'TRASH') stacked vertically. Primary 3dp vertical bar on the rail's right edge aligned with the active (first) row. Content 'Home page' to the right of the rail.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical")
			tv.Vertical = true
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Inbox", pageLabel("p2", "Inbox page"))
			tv.AddTab("Outbox", pageLabel("p3", "Outbox page"))
			tv.AddTab("Trash", pageLabel("p4", "Trash page"))
			return tv
		},
	}
}

func shotVerticalIconOnly() Shot {
	return Shot{
		Name: "tabview-vertical-icon-only", W: 720, H: 480,
		Desc:   "Vertical + IconOnly — labels demoted to tooltips; only the icon glyphs render in the rail. With IconOnly set and RailWidth unset, the rail auto-narrows to 48dp — just wide enough to seat the 18dp icon with breathing room for the state-layer hover ring, no empty drawer expanse.",
		Expect: "Tight 48dp rail with three icon glyphs stacked vertically and no labels under them. Primary 3dp vertical bar on the rail's right edge aligned with the first icon. Content 'Home page' to the right takes nearly all of the canvas width.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical-icon-only")
			tv.Vertical = true
			tv.IconOnly = true
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Search", pageLabel("p2", "Search page"))
			tv.AddTab("Settings", pageLabel("p3", "Settings page"))
			tv.SetTabIcon(0, "home")
			tv.SetTabIcon(1, "search")
			tv.SetTabIcon(2, "settings")
			return tv
		},
	}
}

func shotVerticalNarrowRail() Shot {
	return Shot{
		Name: "tabview-vertical-narrow-rail", W: 720, H: 480,
		Desc:   "Vertical with RailWidth=80 — a narrower rail than the 160px default. Labels still visible but the rail occupies less horizontal real estate.",
		Expect: "Left rail noticeably narrower than the default (80px). Three uppercase short labels stacked. Content 'Item 1' to the right takes most of the canvas width.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical-narrow")
			tv.Vertical = true
			tv.RailWidth = 80
			tv.AddTab("A", pageLabel("p1", "Item 1"))
			tv.AddTab("B", pageLabel("p2", "Item 2"))
			tv.AddTab("C", pageLabel("p3", "Item 3"))
			return tv
		},
	}
}

func shotClosable() Shot {
	return Shot{
		Name: "tabview-closable", W: 720, H: 480,
		Desc:   "Closable=true with no tab hovered — the active tab shows its close × at rest; the other tabs reveal theirs only on hover (Chrome / VS Code convention).",
		Expect: "Three tabs ('File 1', 'File 2', 'File 3'). Active 'File 1' shows its ×; 'File 2' and 'File 3' show none and their labels sit centred in their tabs. Active indicator under 'File 1'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("closable")
			tv.Closable = true
			tv.AddTab("File 1", pageLabel("p1", "File 1 content"))
			tv.AddTab("File 2", pageLabel("p2", "File 2 content"))
			tv.AddTab("File 3", pageLabel("p3", "File 3 content"))
			return tv
		},
	}
}

func shotClosableHovered() Shot {
	return Shot{
		Name: "tabview-closable-hovered", W: 720, H: 480,
		Desc:   "Closable=true with the middle tab hovered — the active tab and the hovered tab each show their ×, anchored in their top-right corners.",
		Expect: "Three tabs ('File 1', 'File 2', 'File 3'). 'File 1' (active) and 'File 2' (hovered, slightly darker label) each show a small × in their top-right corner; 'File 3' shows none.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("closable-hovered")
			tv.Closable = true
			tv.AddTab("File 1", pageLabel("p1", "File 1 content"))
			tv.AddTab("File 2", pageLabel("p2", "File 2 content"))
			tv.AddTab("File 3", pageLabel("p3", "File 3 content"))
			if btn := tv.HeaderButton(1); btn != nil {
				btn.SetHovered(true)
			}
			return tv
		},
	}
}

// dirtyEditorTabs builds the shared scaffold for the dirty-tab pair:
// three "open file" tabs, Closable=true, with a dirty-dot badge on the
// middle tab. The two shots below only differ in which tab (if any)
// is hovered.
func dirtyEditorTabs(id string) *inputs.TabView {
	tv := inputs.NewTabView(id)
	tv.Closable = true
	tv.AddTab("layout.go", pageLabel("p1", "// layout.go"))
	tv.AddTab("widget.go *", pageLabel("p2", "// widget.go (unsaved)"))
	tv.AddTab("button.go", pageLabel("p3", "// button.go"))
	// Strip the trailing " *" from the label so the user reads the
	// dirty status from the dot alone — keeps the dot's reason visible
	// in shots that read both forms.
	if btn := tv.HeaderButton(1); btn != nil {
		btn.Text = "widget.go"
	}
	dot := inputs.NewBadge("widget-dirty-dot")
	tv.SetTabBadge(1, dot)
	return tv
}

func shotClosableDirtyDot() Shot {
	return Shot{
		Name: "tabview-closable-dirty-dot", W: 720, H: 480,
		Desc:   "Closable=true + a dirty-dot Badge on the middle tab ('widget.go'). No tab hovered. The active tab ('layout.go') shows its close × at rest; on the badged tab the dot occupies the close-button slot at the tab's top-right corner, signaling the unsaved state.",
		Expect: "Three tabs ('layout.go', 'widget.go', 'button.go'). The active tab 'layout.go' shows its × in its top-right corner. 'widget.go' shows a small Primary dot in its top-right corner, with no × beside it. 'button.go' shows no corner affordance.",
		Make: func() *inputs.TabView {
			return dirtyEditorTabs("closable-dirty-dot")
		},
	}
}

func shotClosableDirtyHovered() Shot {
	return Shot{
		Name: "tabview-closable-dirty-hovered", W: 720, H: 480,
		Desc:   "Same dirty-tab scaffold as tabview-closable-dirty-dot, but the dirty tab ('widget.go') is hovered. The active tab ('layout.go') shows its × at rest, and on the hovered tab the close × wins the corner slot so the user can still close a dirty file — this is the swap-on-hover convention from VS Code / IntelliJ. The dot is hidden while the × is visible.",
		Expect: "Three tabs ('layout.go', 'widget.go', 'button.go'). 'widget.go' shows a small × in its top-right corner; the dirty dot is NOT visible while the tab is hovered. The active tab 'layout.go' shows its × too; 'button.go' has no corner affordance. Before the fix to TabView.shouldPaintCloseAt, the dot stayed and the × never painted — making it impossible to close a dirty tab via the mouse.",
		Make: func() *inputs.TabView {
			tv := dirtyEditorTabs("closable-dirty-hovered")
			if btn := tv.HeaderButton(1); btn != nil {
				btn.SetHovered(true)
			}
			return tv
		},
	}
}

func shotClosableOneTab() Shot {
	return Shot{
		Name: "tabview-closable-one-tab", W: 720, H: 480,
		Desc:   "Closable=true on the single-tab edge case, not hovered — the tab is the active one, so its close × shows at rest, same as the active tab of the multi-tab case.",
		Expect: "One tab labelled 'Only' showing its × (the active tab always shows it). Active indicator spans the tab's full width.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("closable-one")
			tv.Closable = true
			tv.AddTab("Only", pageLabel("po", "Page only"))
			return tv
		},
	}
}

func shotWithAddButton() Shot {
	return Shot{
		Name: "tabview-with-add-button", W: 720, H: 480,
		Desc:   "ShowAddButton=true with a designer-add subscriber — TabView renders a '+' affordance at the right edge of the strip. The button appears only when the field opts in; a subscription alone reserves nothing. Hosts (e.g. garnish's designer) use this to surface 'add tab' from the canvas.",
		Expect: "Three tabs left-aligned across the strip with a small '+' button anchored to the right edge of the strip. The '+' sits on a SurfaceHigh fill with a left divider.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("with-add")
			tv.ShowAddButton = true
			tv.SubscribeAddTab(func() {})
			tv.AddTab("One", pageLabel("p1", "Page 1"))
			tv.AddTab("Two", pageLabel("p2", "Page 2"))
			tv.AddTab("Three", pageLabel("p3", "Page 3"))
			return tv
		},
	}
}

// shotScrollableWithAddButton is the reported designer scene: an
// overflowing strip with the add button opted in. The right chevron must
// sit left of the "+" reservation — never painted under it — so both edge
// arrows stay visible and clickable.
func shotScrollableWithAddButton() Shot {
	return Shot{
		Name: "tabview-scrollable-with-add-button", W: 720, H: 480,
		Desc:   "Overflowing strip capped at 320px wide plus ShowAddButton. The left chevron sits at the strip edge; the right chevron sits left of the '+' slot; the '+' anchors to the strip's right edge.",
		Expect: "Strip with a chevron-left at the left edge, visible middle tabs, a chevron-right, then a '+' button at the right edge. No chevron hides under the '+'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("scrollable-add")
			tv.ShowAddButton = true
			tv.SubscribeAddTab(func() {})
			labels := []string{
				"Overview", "Details", "Settings", "Permissions",
				"History", "Audit Log", "Integrations", "Webhooks",
			}
			for i, lbl := range labels {
				tv.AddTab(lbl, pageLabel(fmt.Sprintf("q%d", i), fmt.Sprintf("Page %s", lbl)))
			}
			tv.SetMaxSize(320, 0)
			tv.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
			return tv
		},
	}
}

func shotVerticalSpacer() Shot {
	return Shot{
		Name: "tabview-vertical-spacer", W: 720, H: 480,
		Desc:   "Vertical rail with a spacer between two tab groups. AddTab → AddTab → AddSpacer → AddTab pushes the trailing destination to the bottom of the rail — the M3 Navigation Rail / VS Code activity-bar pattern. The spacer occupies the leftover main-axis space; railHasSpacer() expands the rail to fill the canvas height so the spacer has room to claim.",
		Expect: "Left rail (160px) with three uppercase labels: 'HOME' and 'INBOX' clustered at the top, then a large empty band, then 'TRASH' anchored near the bottom of the rail. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). Content 'Home page' to the right of the rail.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical-spacer")
			tv.Vertical = true
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Inbox", pageLabel("p2", "Inbox page"))
			tv.AddSpacer()
			tv.AddTab("Trash", pageLabel("p3", "Trash page"))
			tv.SetMinSize(0, 480-16)
			return tv
		},
	}
}

func shotHorizontalSpacer() Shot {
	return Shot{
		Name: "tabview-horizontal-spacer", W: 720, H: 480,
		Desc:   "Horizontal strip with a spacer between two tab groups. AddTab → AddTab → AddSpacer → AddTab pushes the trailing tab to the right edge of the strip — useful when a 'Help' / 'Profile' tab should sit far from the primary navigation.",
		Expect: "Strip across the top. Tabs 'One' and 'Two' clustered at the left; a large empty band in the middle; 'Help' anchored to the right edge of the strip (before the right border). 3dp Primary underline beneath 'One' (active). Content area below shows 'Page 1 content'.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("horizontal-spacer")
			tv.AddTab("One", pageLabel("p1", "Page 1 content"))
			tv.AddTab("Two", pageLabel("p2", "Page 2 content"))
			tv.AddSpacer()
			tv.AddTab("Help", pageLabel("p3", "Help content"))
			tv.SetMinSize(720-16, 0)
			return tv
		},
	}
}

func shotVerticalActionTrailing() Shot {
	return Shot{
		Name: "tabview-vertical-action-trailing", W: 720, H: 480,
		Desc:   "Vertical rail with an action button trailing the destination tabs (no spacer). AddActionTab renders a tab-styled button whose click fires a callback instead of selecting — useful for 'Settings' or 'Profile' triggers that open a menu / dialog rather than swap content. The action never shows the active-tab indicator.",
		Expect: "Left rail (160px) with two uppercase labels 'HOME' and 'INBOX' at the top — and an 'OPEN MENU' entry beneath them styled identically to the tabs. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). 'OPEN MENU' carries no indicator regardless of clicks. Content 'Home page' to the right of the rail.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical-action")
			tv.Vertical = true
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Inbox", pageLabel("p2", "Inbox page"))
			tv.AddActionTab("Open Menu", func() {})
			tv.SetMinSize(0, 480-16)
			return tv
		},
	}
}

func shotVerticalSpacerAndAction() Shot {
	return Shot{
		Name: "tabview-vertical-spacer-and-action", W: 720, H: 480,
		Desc:   "Vertical rail in the typical 'destinations + spacer + settings action' VS Code / Slack composition. AddTab → AddTab → AddSpacer → AddActionTab places two destinations at the top, the spacer fills the leftover height, and the action button pins itself to the bottom — fires its callback (opens a menu) without ever becoming the active tab.",
		Expect: "Left rail (160px) with 'HOME' and 'INBOX' clustered at the top, a large empty band, then 'SETTINGS' anchored at the bottom of the rail. Primary 3dp vertical bar on the rail's right edge aligned with 'HOME' (active). 'SETTINGS' never shows the indicator. Content 'Home page' to the right of the rail.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("vertical-spacer-action")
			tv.Vertical = true
			tv.AddTab("Home", pageLabel("p1", "Home page"))
			tv.AddTab("Inbox", pageLabel("p2", "Inbox page"))
			tv.AddSpacer()
			tv.AddActionTab("Settings", func() {})
			tv.SetMinSize(0, 480-16)
			return tv
		},
	}
}

func shotCustomStripHeight() Shot {
	return Shot{
		Name: "tabview-custom-strip-height", W: 720, H: 480,
		Desc:   "StripHeight=48 — a taller strip than the 32px default. The active underline still sits 3dp from the strip's bottom.",
		Expect: "Visibly taller strip (48px) than the standard shot. Three labels, active underline under tab 0. Content area takes up correspondingly less of the canvas height.",
		Make: func() *inputs.TabView {
			tv := inputs.NewTabView("tall")
			tv.StripHeight = 48
			tv.AddTab("One", pageLabel("p1", "Page 1"))
			tv.AddTab("Two", pageLabel("p2", "Page 2"))
			tv.AddTab("Three", pageLabel("p3", "Page 3"))
			return tv
		},
	}
}
