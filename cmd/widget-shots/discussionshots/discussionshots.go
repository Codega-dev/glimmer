// Package discussionshots provides Discussion shot factories for the
// comment-thread design's boards: Main/States (ticket rows, empty, loading,
// source error, filtered), Flow (the Main rows with OverflowY Visible, the
// whole thread at its content height as a scrolling ticket page shows it)
// and Document (anchored, orphaned, resolved, suggestion rows with the
// Selection/Document composer), each at the narrow 380px and wide 800px
// widths. Dark renders come from widget-shots -dark.
package discussionshots

import (
	"errors"
	"fmt"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/scenes"
)

// Shot describes one Discussion board.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

var now = time.Date(2026, 1, 7, 12, 0, 0, 0, time.UTC)

func fixedNow() time.Time { return now }

var ticketModes = []inputs.DiscussionMode{
	{Key: "note", Label: "Note", Placeholder: "Write a note…", SubmitLabel: "Add note", Tinted: true, WithAudience: true},
	{Key: "email", Label: "Email", Placeholder: "Write an email…", SubmitLabel: "Send email", WithRecipients: true},
}

func ticket(src inputs.DiscussionSource, w int) *inputs.Discussion {
	d := inputs.NewDiscussion("discussion")
	d.SetNow(fixedNow)
	d.SetModes(ticketModes)
	d.SetAudiences([]inputs.ComboOption{{Value: "sales", Label: "Sales"}})
	d.SetFilters([]inputs.ComboOption{{Value: "", Label: "All"}, {Value: "notes", Label: "Notes"}, {Value: "email", Label: "Email"}})
	d.SetSource(src)
	d.SetMinSize(w-16, 0)
	return d
}

func document(items []inputs.Comment, w int) *inputs.Discussion {
	d := inputs.NewDiscussion("discussion")
	d.SetNow(fixedNow)
	d.SetModes([]inputs.DiscussionMode{
		{Key: "selection", Label: "Selection", Placeholder: "Comment on the selection…", SubmitLabel: "Comment"},
		{Key: "document", Label: "Document", Placeholder: "Comment on the document…", SubmitLabel: "Comment"},
	})
	d.SetFilters([]inputs.ComboOption{{Value: "", Label: "Open"}, {Value: "resolved", Label: "Resolved"}})
	d.SetSource(&inputs.CommentSliceSource{Items: items})
	d.SetMinSize(w-16, 0)
	return d
}

func person(id, parent, name, initials, body string, ago time.Duration) inputs.Comment {
	c := inputs.Comment{ID: id, ParentID: parent, Body: body, At: now.Add(-ago)}
	c.Author.Name, c.Author.Initials = name, initials
	return c
}

func documentRows() []inputs.Comment {
	a := person("d1", "", "Priya S.", "PS", "Is this still what legal wants?", 5*time.Hour)
	a.Anchor.Kind, a.Anchor.Before, a.Anchor.Target, a.Anchor.After = inputs.AnchorQuote, "renewal clause reads ", "\"auto-renews annually\"", " unless"
	r1 := person("d2", "d1", "Alex Chen", "AC", "Yes — confirmed this morning.", 4*time.Hour)
	r2 := person("d3", "d1", "Marco L.", "ML", "Adding the GDPR addendum too.", 2*time.Hour)
	o := person("d4", "", "Marco L.", "ML", "Section was rewritten.", 26*time.Hour)
	o.Anchor.Kind, o.Anchor.Target, o.Anchor.Status = inputs.AnchorQuote, "payment within 30 days", inputs.AnchorOrphaned
	res := person("d5", "", "Alex Chen", "AC", "Typo fixed.", 48*time.Hour)
	res.Anchor.Kind, res.Anchor.Target = inputs.AnchorQuote, "teh"
	res.Resolution.State = inputs.Resolved
	sug := person("d6", "", "Priya S.", "PS", "", time.Hour)
	sug.Proposal = &inputs.CommentProposal{Summary: `Suggests changing "Q1" to "Q2" in the rollout date.`, Detail: "- rollout in Q1\n+ rollout in Q2"}
	return []inputs.Comment{a, r1, r2, o, res, sug}
}

type pendingSource struct{ inputs.CommentSliceSource }

func (*pendingSource) Page(data.Key, int, int, func(data.Page[inputs.Comment], error)) {}

type failingSource struct{ inputs.CommentSliceSource }

func (*failingSource) Page(_ data.Key, _, _ int, done func(data.Page[inputs.Comment], error)) {
	done(data.Page[inputs.Comment]{}, errors.New("Couldn't load comments: relay unreachable"))
}

// All returns every Discussion shot in stable order.
func All() []Shot {
	var out []Shot
	for _, w := range []int{380, 800} {
		h, flowH := 1100, 1320
		if w == 380 {
			h, flowH = 1500, 1560
		}
		out = append(out,
			Shot{Name: fmt.Sprintf("discussion-flow-%d", w), W: w, H: flowH,
				Desc:   "Ticket host with OverflowY Visible: the Main board rows at their content height, the composer after the last row, as a scrolling ticket page hosts it.",
				Expect: "Every sample row whole, no scrollbar, the Note/Email composer last and one row gap below the last row.",
				Make: func() core.Widget {
					d := ticket(inputs.NewSampleCommentSource(now), w)
					d.OverflowY = inputs.OverflowVisible
					return d
				}},
			Shot{Name: fmt.Sprintf("discussion-main-%d", w), W: w, H: h,
				Desc:   "Ticket host over the Main board rows: inbound email, group notes with a reply, sent and failed outbound email, unverified inbound sender; Note/Email composer.",
				Expect: "Tinted note rows with audience chips, plain email rows with channel chips, Retry on the failed row, warning chip, pinned composer.",
				Make:   func() core.Widget { return ticket(inputs.NewSampleCommentSource(now), w) }},
			Shot{Name: fmt.Sprintf("discussion-document-%d", w), W: w, H: h,
				Desc:   "Document host: anchored thread with two replies, an orphaned comment, a collapsed resolved comment, a suggestion awaiting a verdict; Selection/Document composer.",
				Expect: "Quote lines with Jump to and Resolve, orphaned caption without Jump, one-line resolved row, Accept/Reject on the suggestion.",
				Make:   func() core.Widget { return document(documentRows(), w) }},
			Shot{Name: fmt.Sprintf("discussion-states-empty-%d", w), W: w, H: 280,
				Desc:   "Empty state.",
				Expect: "'No comments yet' above the composer.",
				Make:   func() core.Widget { return ticket(&inputs.CommentSliceSource{}, w) }},
			Shot{Name: fmt.Sprintf("discussion-states-empty-configured-%d", w), W: w, H: 560,
				Desc:   "Configured empty state: title, hint and action in place of the timeline.",
				Expect: "Inbox icon, title, hint and Filled action above the composer; no 'No comments yet' label.",
				Make: func() core.Widget {
					d := ticket(&inputs.CommentSliceSource{}, w)
					d.EmptyTitle = "No comments yet"
					d.EmptyHint = "Start the conversation below"
					d.EmptyAction = "Add note"
					return d
				}},
			Shot{Name: fmt.Sprintf("discussion-states-loading-%d", w), W: w, H: 380,
				Desc:   "Loading state: Skeleton rows while the source has not answered.",
				Expect: "Three skeleton bars above the composer.",
				Make:   func() core.Widget { return ticket(&pendingSource{}, w) }},
			Shot{Name: fmt.Sprintf("discussion-states-error-%d", w), W: w, H: 320,
				Desc:   "Source error: a Notice above the composer.",
				Expect: "Error notice with the failure text, composer still usable.",
				Make:   func() core.Widget { return ticket(&failingSource{}, w) }},
			Shot{Name: fmt.Sprintf("discussion-states-filtered-%d", w), W: w, H: 700,
				Desc:   "Filter applied: Notes only.",
				Expect: "Thread bar with Notes selected and only note rows.",
				Make: func() core.Widget {
					src := inputs.NewSampleCommentSource(now)
					d := ticket(src, w)
					selectNotesOnWidget(d, w)
					return d
				}},
		)
	}
	return out
}

func init() {
	for _, s := range All() {
		s := s
		scenes.Register(s.Name, s.W, s.H, func() core.Widget { return s.Make() })
	}
}

// selectNotesOnWidget drives the thread-filter toggle to "Notes" (index 1)
// through the same press path a user takes, so Changed publishes and the
// widget applies the filter itself. The widget must be laid out first so the
// toggle's segments resolve to their on-screen bounds.
func selectNotesOnWidget(d *inputs.Discussion, w int) {
	d.Layout(render.Rect{X: 0, Y: 0, W: w, H: 700})
	wgt := core.FindByID(d, "discussion.thread-filter")
	g, ok := wgt.(*inputs.ButtonGroup)
	if !ok || g == nil {
		return
	}
	btn := g.Button(1)
	if btn == nil || btn.OnMouseDown == nil || btn.OnClick == nil {
		return
	}
	bb := btn.Bounds()
	pos := render.Point{X: bb.X + bb.W/2, Y: bb.Y + bb.H/2}
	btn.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
	btn.OnClick(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: pos})
}
