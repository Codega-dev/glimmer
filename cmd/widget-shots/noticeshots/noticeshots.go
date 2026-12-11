// Package noticeshots provides Notice (single-message) shot factories
// shared by the widget-shots binary and the noticeshots state-assertion
// tests. All twelve shots share one canvas (shotW x shotH) so every
// surface and severity of the single-message widget renders at the same
// native size under the Notice catalog entry.
package noticeshots

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// shotW and shotH are the one shared canvas for every notice-* scene.
const shotW, shotH = 480, 200

// Shot describes one Notice state screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() *inputs.Notice
	Desc   string
	Expect string
}

// MakeWidget returns the shot's Notice as a core.Widget for the widget-shots render path.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// All returns every Notice shot in stable order.
func All() []Shot {
	return []Shot{
		shotStandardInfo(),
		shotStandardSuccess(),
		shotStandardWarning(),
		shotStandardError(),
		shotFilledError(),
		shotOutlinedWarning(),
		shotInverseInfo(),
		shotRowInfo(),
		shotActionAndDismiss(),
		shotUnreadMeta(),
		shotLongBodyWraps(),
		shotLongTitle(),
	}
}

func baseNotice(id string, sev inputs.NoticeSeverity) *inputs.Notice {
	n := inputs.NewNotice(id, "Your changes were saved.")
	n.SetTitle("Heads up")
	n.SetSeverity(sev)
	return n
}

func shotStandardInfo() Shot {
	return Shot{
		Name: "notice-standard-info", W: shotW, H: shotH,
		Desc:   "Standard surface, Info severity: title \"Heads up\" with a one-line body.",
		Expect: "Soft-tone info surface with the info icon, title on its own line and a single-line body, nothing clipped.",
		Make: func() *inputs.Notice {
			return baseNotice("notice-standard-info", inputs.NoticeInfo)
		},
	}
}

func shotStandardSuccess() Shot {
	return Shot{
		Name: "notice-standard-success", W: shotW, H: shotH,
		Desc:   "Standard surface, Success severity: title \"Heads up\" with a one-line body.",
		Expect: "Soft-tone success surface with the success icon, title on its own line and a single-line body, nothing clipped.",
		Make: func() *inputs.Notice {
			return baseNotice("notice-standard-success", inputs.NoticeSuccess)
		},
	}
}

func shotStandardWarning() Shot {
	return Shot{
		Name: "notice-standard-warning", W: shotW, H: shotH,
		Desc:   "Standard surface, Warning severity: title \"Heads up\" with a one-line body.",
		Expect: "Soft-tone warning surface with the warning icon, title on its own line and a single-line body, nothing clipped.",
		Make: func() *inputs.Notice {
			return baseNotice("notice-standard-warning", inputs.NoticeWarning)
		},
	}
}

func shotStandardError() Shot {
	return Shot{
		Name: "notice-standard-error", W: shotW, H: shotH,
		Desc:   "Standard surface, Error severity: title \"Heads up\" with a one-line body.",
		Expect: "Soft-tone error surface with the error icon, title on its own line and a single-line body, nothing clipped.",
		Make: func() *inputs.Notice {
			return baseNotice("notice-standard-error", inputs.NoticeError)
		},
	}
}

func shotFilledError() Shot {
	return Shot{
		Name: "notice-filled-error", W: shotW, H: shotH,
		Desc:   "Filled surface, Error severity: title \"Heads up\" with a one-line body.",
		Expect: "Saturated error fill with on-accent icon, title and body; no outline ring, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-filled-error", inputs.NoticeError)
			n.Surface = inputs.NoticeFilled
			return n
		},
	}
}

func shotOutlinedWarning() Shot {
	return Shot{
		Name: "notice-outlined-warning", W: shotW, H: shotH,
		Desc:   "Outlined surface, Warning severity: title \"Heads up\" with a one-line body.",
		Expect: "Transparent fill with a warning-toned outline ring, warning icon and title, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-outlined-warning", inputs.NoticeWarning)
			n.Surface = inputs.NoticeOutlined
			return n
		},
	}
}

func shotInverseInfo() Shot {
	return Shot{
		Name: "notice-inverse-info", W: shotW, H: shotH,
		Desc:   "Inverse surface, Info severity: title \"Heads up\" with a one-line body.",
		Expect: "Dark tone-agnostic bar with light title and body text and the inverse accent icon, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-inverse-info", inputs.NoticeInfo)
			n.Surface = inputs.NoticeInverse
			return n
		},
	}
}

func shotRowInfo() Shot {
	return Shot{
		Name: "notice-row-info", W: shotW, H: shotH,
		Desc:   "Row surface, Info severity: title \"Heads up\" with a one-line body, the flat list-row look.",
		Expect: "Flat row with no fill and no ring, info icon with default-ink title and body, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-row-info", inputs.NoticeInfo)
			n.Surface = inputs.NoticeRow
			return n
		},
	}
}

func shotActionAndDismiss() Shot {
	return Shot{
		Name: "notice-action-and-dismiss", W: shotW, H: shotH,
		Desc:   "Standard surface, Warning severity with ActionLabel \"Retry\" and Dismissible: title with a one-line body plus both affordances.",
		Expect: "Soft-tone warning surface showing both a Retry action button and a close button beside the title and body, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-action-and-dismiss", inputs.NoticeWarning)
			n.ActionLabel = "Retry"
			n.Dismissible = true
			return n
		},
	}
}

func shotUnreadMeta() Shot {
	return Shot{
		Name: "notice-unread-meta", W: shotW, H: shotH,
		Desc:   "Standard surface, Info severity with Unread and Meta \"3m\": title with a one-line body, the unread dot and trailing meta.",
		Expect: "Soft-tone info surface showing the unread dot and the trailing 3m meta on the title line, nothing clipped.",
		Make: func() *inputs.Notice {
			n := baseNotice("notice-unread-meta", inputs.NoticeInfo)
			n.Unread = true
			n.Meta = "3m"
			return n
		},
	}
}

func shotLongBodyWraps() Shot {
	return Shot{
		Name: "notice-long-body-wraps", W: shotW, H: shotH,
		Desc:   "Standard surface, Info severity with a three-sentence body of about 200 characters so the body wraps to several lines.",
		Expect: "Soft-tone info surface where the body text wraps onto several lines under the title; the notice grows vertically and no line is clipped.",
		Make: func() *inputs.Notice {
			n := inputs.NewNotice("notice-long-body-wraps", "The sync finished with warnings on three files that need review. Open the report to inspect each conflict and choose which version to keep. Retry the failed items once you have resolved every conflict.")
			n.SetTitle("Heads up")
			n.SetSeverity(inputs.NoticeInfo)
			return n
		},
	}
}

func shotLongTitle() Shot {
	return Shot{
		Name: "notice-long-title", W: shotW, H: shotH,
		Desc:   "Standard surface, Info severity with a 60-character title and a short body, no action: the long title wraps onto further lines at the canvas width instead of clipping.",
		Expect: "Soft-tone info surface where the 60-character title wraps onto further lines above the short body; no title glyph is clipped and the body starts below the title.",
		Make: func() *inputs.Notice {
			n := inputs.NewNotice("notice-long-title", "Your changes were saved.")
			n.SetTitle("Sync finished with warnings on three files that need review.")
			n.SetSeverity(inputs.NoticeInfo)
			return n
		},
	}
}
