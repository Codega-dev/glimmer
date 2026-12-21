// Package notificationlistshots provides NotificationList widget shot
// factories shared by the widget-shots binary. Each shot builds a feed over
// a SliceSource of field maps keyed by omni's core-notifications column
// names (title, body, severity, created_at, scope, action_label,
// action_url, read_at), so the fixtures exercise the same default field
// mapping an unbound consumer gets. Every factory calls Update after
// SetSource so the first page has landed before the harness measures — the
// empty-state shot otherwise reads "not yet loaded" instead of "no rows".
package notificationlistshots

import (
	"time"

	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// Shot describes one NotificationList state.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.NotificationList
	Desc   string
	Expect string
}

// MakeWidget converts the factory's *inputs.NotificationList into a
// core.Widget so the widget-shots binary can render through its shared
// render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every NotificationList shot in stable order: the List
// layout's two density variants over a mixed-severity feed, a folded
// narrow list, and the empty states (the muted label and the configured
// EmptyState); then the Stack and Toasts layouts
// (every built-in variant, a mixed-severity Stack, two Toasts anchors, and
// the Toasts Light folded and expanded footers), and the five Notice
// surfaces side by side.
func All() []Shot {
	return []Shot{
		shotDefault(),
		shotCompact(),
		shotNarrow(),
		shotEmpty(),
		shotEmptyState(),
		shotStackSingle(),
		shotStackMixedSeverity(),
		shotStackFilled(),
		shotStackOutlined(),
		shotToastsBottomCenter(),
		shotToastsTopRight(),
		shotToastsFolded(),
		shotToastsExpanded(),
		shotSurfaceStandard(),
		shotSurfaceFilled(),
		shotSurfaceOutlined(),
		shotSurfaceInverse(),
		shotSurfaceRow(),
	}
}

// applyVariant builds a NotificationList and applies the named catalog
// variant — the same path a designer takes — so the shots pin the
// variant's resolved state rather than a hand-assembled approximation of
// it. Mirrors alertshots.applyTone.
func applyVariant(id, variant string) *inputs.NotificationList {
	n := inputs.NewNotificationList(id)
	if err := catalog.ApplyVariant(n, "NotificationList", variant); err != nil {
		panic(err)
	}
	return n
}

// feedRow maps a field map onto a Tree Row with omni's default keys.
func feedRow(m map[string]any) inputs.Row {
	var label, detail string
	if s, ok := m["title"].(string); ok {
		label = s
	}
	if s, ok := m["body"].(string); ok {
		detail = s
	}
	var key inputs.RowKey
	if s, ok := m["id"].(string); ok {
		key = inputs.RowKey(s)
	}
	return inputs.Row{Key: key, Label: label, Detail: detail, Record: m}
}

// mixedFeed returns the shared four-notice fixture: every severity, a
// server scope chip, a group scope chip, rows with and without an action
// button, and one already-read row (no unread dot).
func mixedFeed(now time.Time) []map[string]any {
	return []map[string]any{
		{
			"id":           "n1",
			"title":        "Server rebooted",
			"body":         "The server came back clean after the kernel update.",
			"severity":     "warning",
			"created_at":   now.Add(-3 * time.Minute),
			"scope":        "server",
			"action_label": "View",
			"action_url":   "#/servers",
		},
		{
			"id":           "n2",
			"title":        "Build passed",
			"body":         "main is green on all six platforms.",
			"severity":     "success",
			"created_at":   now.Add(-2 * time.Hour),
			"scope":        "group",
			"action_label": "Details",
			"action_url":   "#/builds",
		},
		{
			"id":           "n3",
			"title":        "Deploy failed",
			"body":         "The canary never became healthy; traffic stayed on the old revision.",
			"severity":     "error",
			"created_at":   now.Add(-26 * time.Hour),
			"scope":        "user",
			"action_label": "Retry",
			"action_url":   "#/deploys",
		},
		{
			"id":         "n4",
			"title":      "Welcome to the feed",
			"body":       "",
			"severity":   "info",
			"created_at": now.Add(-9 * 24 * time.Hour),
			"scope":      "user",
			"read_at":    now.Add(-8 * 24 * time.Hour),
		},
	}
}

// bindFeed builds a NotificationList over the mixed fixture and loads the
// first page.
func bindFeed(id string) *inputs.NotificationList {
	n := inputs.NewNotificationList(id)
	items := mixedFeed(clock.Now())
	n.SetSource(&inputs.SliceSource[map[string]any]{
		Items: items,
		Key:   func(m map[string]any) inputs.RowKey { return feedRow(m).Key },
		Row:   feedRow,
	})
	n.Update()
	return n
}

func shotDefault() Shot {
	return Shot{
		Name: "notificationlist-default", W: 560, H: 400,
		Desc:   "Default variant over a mixed-severity feed: warning/success/error/info rows, server and group scope chips, action buttons on rows with a label, no button on the label-less row, unread dots on the three unread rows.",
		Expect: "Four two-line rows, each leading with its severity icon in the semantic colour (warning amber, success green, error red, info blue). Rows 1–3 carry a primary-coloured unread dot; row 4 (read) has none. 'Server' and 'Group' chips sit beside rows 1–2; no chip on the user-scoped rows. Trailing relative times ('3m', '2h', 'yesterday', a month-day). 'View', 'Details' and 'Retry' buttons on rows 1–3; no button — not a disabled one — on row 4.",
		Make: func() *inputs.NotificationList {
			return bindFeed("notificationlist-default")
		},
	}
}

func shotCompact() Shot {
	return Shot{
		Name: "notificationlist-compact", W: 560, H: 300,
		Desc:   "Compact variant over the same mixed-severity feed: headline-only rows, the detail line hidden, denser row padding.",
		Expect: "The same four rows as notificationlist-default but single-line: headlines, severity icons, unread dots, scope chips, times and action buttons all present; no supporting-line text under any headline. Noticeably shorter rows than the Default shot at the same width.",
		Make: func() *inputs.NotificationList {
			n := bindFeed("notificationlist-compact")
			n.SetVariant(inputs.NotificationListCompact)
			return n
		},
	}
}

func shotNarrow() Shot {
	return Shot{
		Name: "notificationlist-narrow", W: 220, H: 400,
		Desc:   "Default variant at a narrow grant with ActionsOverflowNarrow: the body column's minimum plus the two action buttons' natural widths cannot fit, so both buttons fold into the trailing kebab menu rather than clipping.",
		Expect: "The same four rows squeezed into a narrow column: headlines wrap, and no per-row 'View'/'Details'/'Retry' buttons or dismiss affordances are visible inline — each row ends in a single kebab affordance whose menu offers the row's actions by label (the button text, else 'Dismiss').",
		Make: func() *inputs.NotificationList {
			n := bindFeed("notificationlist-narrow")
			n.SetActionsOverflow(inputs.ActionsOverflowNarrow)
			return n
		},
	}
}

func shotEmpty() Shot {
	return Shot{
		Name: "notificationlist-empty", W: 560, H: 200,
		Desc:   "Default variant bound to a source that returns no rows: the list shows its muted empty state instead of rows.",
		Expect: "No rows, no buttons, no dots — a single centred muted 'No notifications' label on the surface. The label is chrome, not a row: nothing about it is clickable.",
		Make: func() *inputs.NotificationList {
			n := inputs.NewNotificationList("notificationlist-empty")
			n.SetSource(&inputs.SliceSource[map[string]any]{
				Items: []map[string]any{},
				Key:   func(m map[string]any) inputs.RowKey { return feedRow(m).Key },
				Row:   feedRow,
			})
			n.Update()
			return n
		},
	}
}

// shotEmptyState is the same empty feed with the Empty* fields configured:
// the owned EmptyState fills the body where the muted label shows by
// default. Nothing shows while EmptyTitle is empty, so this shot pins the
// opt-in look.
func shotEmptyState() Shot {
	return Shot{
		Name: "notificationlist-empty-state", W: 560, H: 320,
		Desc:   "Default variant bound to a source that returns no rows, with EmptyTitle \"All caught up\", EmptyHint \"New notices will show up here\" and EmptyAction \"Refresh\": the list shows its configured empty state instead of the muted label.",
		Expect: "No rows — centred in the body: the inbox glyph, bold 'All caught up', the muted 'New notices will show up here' and a Filled 'Refresh' button with a leading plus; the muted 'No notifications' label is hidden.",
		Make: func() *inputs.NotificationList {
			n := inputs.NewNotificationList("notificationlist-empty-state")
			n.EmptyTitle = "All caught up"
			n.EmptyHint = "New notices will show up here"
			n.EmptyAction = "Refresh"
			n.SetSource(&inputs.SliceSource[map[string]any]{
				Items: []map[string]any{},
				Key:   func(m map[string]any) inputs.RowKey { return feedRow(m).Key },
				Row:   feedRow,
			})
			n.Update()
			return n
		},
	}
}

// ── Stack layout ─────────────────────────────────────────────────────────

func shotStackSingle() Shot {
	return Shot{
		Name: "notificationlist-stack-single", W: 420, H: 100,
		Desc:   "Stack variant (Standard surface), used as a single banner: ShowError posts one item and opens the list — the single-message API that makes a lone Stack read like an Alert.",
		Expect: "A soft red banner — the same look an Error Alert rendered — with the error icon, body text 'Upload failed.', and a close ✕ at the right edge (ShowError's posted item is Dismissible).",
		Make: func() *inputs.NotificationList {
			n := applyVariant("stack-single", "Stack")
			n.ShowError("Upload failed.")
			return n
		},
	}
}

func shotStackMixedSeverity() Shot {
	return Shot{
		Name: "notificationlist-stack-mixed", W: 420, H: 320,
		Desc:   "Stack variant (Standard surface) with four posted items spanning every severity — a feed can mix an error and an info row because severity is per-notice data, not a variant.",
		Expect: "Four stacked soft banners top to bottom: info (blue), success (green), warning (amber), error (red). Each shows its tone icon and body text; the warning one is unread (shows its dot) and the rest are read.",
		Make: func() *inputs.NotificationList {
			n := applyVariant("stack-mixed", "Stack")
			n.Post(inputs.NoticeData{Body: "Here's some helpful info.", Severity: inputs.NoticeInfo})
			n.Post(inputs.NoticeData{Body: "Saved successfully.", Severity: inputs.NoticeSuccess})
			n.Post(inputs.NoticeData{Body: "Check your input.", Severity: inputs.NoticeWarning, Unread: true, Dismissible: true})
			n.Post(inputs.NoticeData{Body: "Something went wrong.", Severity: inputs.NoticeError, Dismissible: true})
			return n
		},
	}
}

func shotStackFilled() Shot {
	return Shot{
		Name: "notificationlist-stack-filled", W: 420, H: 100,
		Desc:   "Stack Filled variant: the saturated Filled surface instead of Stack's soft tone.",
		Expect: "A saturated solid-red banner with a white error icon and white body text 'Something went wrong.' — distinctly bolder than the Standard stack shots.",
		Make: func() *inputs.NotificationList {
			n := applyVariant("stack-filled", "Stack Filled")
			n.ShowError("Something went wrong.")
			return n
		},
	}
}

func shotStackOutlined() Shot {
	return Shot{
		Name: "notificationlist-stack-outlined", W: 420, H: 100,
		Desc:   "Stack Outlined variant: a border-only ring with a transparent fill instead of Stack's soft tone.",
		Expect: "A banner with a thin red border, a near-white interior fill, a red error icon and red body text. No solid background.",
		Make: func() *inputs.NotificationList {
			n := applyVariant("stack-outlined", "Stack Outlined")
			n.ShowError("Something went wrong.")
			return n
		},
	}
}

// ── Toasts layout ────────────────────────────────────────────────────────

// postToast builds n via the named Toasts variant and posts one item AFTER
// the layout mounts, so it shows as an active toast — only arrivals after
// mount ever do.
func postToast(id, variant string) *inputs.NotificationList {
	n := applyVariant(id, variant)
	n.Post(inputs.NoticeData{Title: "Deploy complete", Body: "main is live on all six platforms.", Severity: inputs.NoticeSuccess})
	return n
}

func shotToastsBottomCenter() Shot {
	return Shot{
		Name: "notificationlist-toasts-bottom-center", W: 480, H: 320,
		Desc:   "Toasts variant (Inverse surface, Snackbar's dark tone-agnostic bar), default Anchor (bottom center). The toast is posted after the layout mounts, so it shows.",
		Expect: "A dark pill-shaped bar centred near the bottom of the canvas with a white success icon and white text 'Deploy complete' / 'main is live on all six platforms.'. Nothing else on the canvas — Toasts take no inline layout space.",
		Make: func() *inputs.NotificationList {
			return postToast("toasts-bottom-center", "Toasts")
		},
	}
}

func shotToastsTopRight() Shot {
	return Shot{
		Name: "notificationlist-toasts-top-right", W: 480, H: 320,
		Desc:   "Toasts variant, Anchor set to top-right instead of the default bottom-center.",
		Expect: "The same dark toast bar as the bottom-center shot, but anchored near the top-right corner of the canvas instead of the bottom.",
		Make: func() *inputs.NotificationList {
			n := postToast("toasts-top-right", "Toasts")
			n.Anchor = inputs.NoticeAnchorTopRight
			return n
		},
	}
}

// toastLightBodies are the five persistent messages the folded/expanded
// Toasts Light shots hold, oldest first, so the newest ends on top.
var toastLightBodies = []string{
	"Server rebooted after the kernel update.",
	"Build passed on all six platforms.",
	"Deploy failed; traffic stayed on the old revision.",
	"Backup finished cleanly.",
	"Two team members joined the workspace.",
}

// shotToastsFolded shows five persistent Toasts Light toasts with MaxVisible 3:
// the newest three show (newest on top) and the footer reads "+2 more".
func shotToastsFolded() Shot {
	return Shot{
		Name: "notificationlist-toasts-folded", W: 480, H: 380,
		Desc:   "Toasts Light variant with five persistent toasts and MaxVisible 3: the newest three show newest-first and two older persistent toasts are folded behind the footer.",
		Expect: "Three light surface toast cards stacked newest on top near the bottom, each casting a level-3 shadow, with a Surface-filled footer row reading '+2 more' below them.",
		Make: func() *inputs.NotificationList {
			n := applyVariant("toasts-folded", "Toasts Light")
			for _, body := range toastLightBodies {
				n.Post(inputs.NoticeData{Body: body, Persistent: true, Dismissible: true})
			}
			return n
		},
	}
}

// shotToastsExpanded shows the same five Toasts Light toasts with Expanded
// true: every held toast shows newest-first and the footer holds "Show less"
// and "Close all".
func shotToastsExpanded() Shot {
	return Shot{
		Name: "notificationlist-toasts-expanded", W: 480, H: 520,
		Desc:   "Toasts Light variant with five persistent toasts expanded: every held toast shows newest-first and the footer holds the Show less and Close all text buttons.",
		Expect: "Five light surface toast cards stacked newest on top, each casting a level-3 shadow, with a Surface-filled footer row holding the text buttons 'Show less' and 'Close all' below them.",
		Make: func() *inputs.NotificationList {
			n := applyVariant("toasts-expanded", "Toasts Light")
			for i, body := range toastLightBodies {
				if i == len(toastLightBodies)-1 {
					// Toggle Expanded before the last arrival so the rebuild
					// presents every held toast expanded.
					n.Expanded = true
				}
				n.Post(inputs.NoticeData{Body: body, Persistent: true, Dismissible: true})
			}
			return n
		},
	}
}

// ── The five Notice surfaces, side by side ────────────────────────────────

// surfaceShot builds a single-item Stack over surface, holding severity and
// body constant across the five surface shots so they compare like Alert's
// tone × surface sweep (alertshots.go).
func surfaceShot(id string, surface inputs.NoticeSurface) *inputs.NotificationList {
	n := inputs.NewNotificationList(id)
	n.SetLayout(inputs.NotificationListLayoutStack)
	n.Surface = surface
	n.Post(inputs.NoticeData{Body: "Something went wrong.", Severity: inputs.NoticeError, Dismissible: true})
	return n
}

func shotSurfaceStandard() Shot {
	return Shot{
		Name: "notificationlist-surface-standard", W: 420, H: 100,
		Desc:   "Notice surface: Standard — the soft tone background (the default).",
		Expect: "A pale red banner with a red error icon, red body text, and a close ✕.",
		Make:   func() *inputs.NotificationList { return surfaceShot("surface-standard", inputs.NoticeStandard) },
	}
}

func shotSurfaceFilled() Shot {
	return Shot{
		Name: "notificationlist-surface-filled", W: 420, H: 100,
		Desc:   "Notice surface: Filled — the saturated background.",
		Expect: "A saturated solid-red banner with a white error icon, white body text, and a white close ✕.",
		Make:   func() *inputs.NotificationList { return surfaceShot("surface-filled", inputs.NoticeFilled) },
	}
}

func shotSurfaceOutlined() Shot {
	return Shot{
		Name: "notificationlist-surface-outlined", W: 420, H: 100,
		Desc:   "Notice surface: Outlined — border-only, transparent fill.",
		Expect: "A banner with a thin red border and a near-white interior, a red error icon, red body text, and a red close ✕. No solid background.",
		Make:   func() *inputs.NotificationList { return surfaceShot("surface-outlined", inputs.NoticeOutlined) },
	}
}

func shotSurfaceInverse() Shot {
	return Shot{
		Name: "notificationlist-surface-inverse", W: 420, H: 100,
		Desc:   "Notice surface: Inverse — Snackbar's dark, tone-agnostic bar. Severity is still Error here, but Inverse ignores it: the bar renders the same dark tone for every severity.",
		Expect: "A dark bar with light icon/text/close — NOT tinted red despite the Error severity, unlike the other four surface shots.",
		Make:   func() *inputs.NotificationList { return surfaceShot("surface-inverse", inputs.NoticeInverse) },
	}
}

func shotSurfaceRow() Shot {
	return Shot{
		Name: "notificationlist-surface-row", W: 420, H: 60,
		Desc:   "Notice surface: Row — flat, for List rows: no fill, no ring, just the icon and ink on the bare canvas background.",
		Expect: "No banner box at all: a red error icon and plain-ink body text sitting directly on the canvas background, with a close ✕ — the look every List row uses.",
		Make:   func() *inputs.NotificationList { return surfaceShot("surface-row", inputs.NoticeRow) },
	}
}
