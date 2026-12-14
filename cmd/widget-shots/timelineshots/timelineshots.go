// Package timelineshots provides Timeline widget shot factories for the
// widget-shots binary: the Feed variant (rail, day groups, one-line events
// with relative time, the comment body in a SurfaceHigh box, a system dot) and
// the Compact variant showing the same system dot.
//
// The events' timestamps are taken from the wall clock (now minus a fixed
// number of hours), so the relative times read "2h ago" and the groups read
// "Today" / "Yesterday" whenever the shot is taken; the sole exception is a
// shot taken within a few hours after local midnight, when the "Today" events
// fall in the previous day. The dark pairing of timeline-feed comes from
// widget-shots -dark (which also suffixes the name); timeline-feed-dark is
// the same scene registered under the plan's name.
package timelineshots

import (
	"time"

	"github.com/ricochet2200/glimmer/clock"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
)

// Shot describes one Timeline screenshot.
type Shot struct {
	Name   string
	W, H   int
	Make   func() core.Widget
	Desc   string
	Expect string
}

// MakeWidget mirrors the other shot suites' generic accessor.
func (s Shot) MakeWidget() core.Widget { return s.Make() }

// ago is the unix time h hours before now.
func ago(h int) int64 { return clock.Now().Add(-time.Duration(h) * time.Hour).Unix() }

// feedEvents are the sheet's four events: a comment with a body, a system
// event (the dot), a transition, and a comment from the previous day.
func feedEvents() []inputs.TimelineEvent {
	return []inputs.TimelineEvent{
		{ID: "e1", Actor: "Ada Lovelace", Action: "commented on", Target: "ENG-142", Timestamp: ago(2), Kind: inputs.TimelineComment,
			Body: "Reproduced on staging: the retry loop never backs off, so the queue floods after a restart."},
		{ID: "e2", Actor: "System", Action: "linked", Target: "PR #318", Timestamp: ago(3), Kind: inputs.TimelineSystem},
		{ID: "e3", Actor: "Grace Hopper", Action: "moved", Target: "ENG-139", Title: "to In Review", Timestamp: ago(26), Kind: inputs.TimelineTransition},
		{ID: "e4", Actor: "Alan Turing", Action: "commented on", Target: "ENG-139", Timestamp: ago(28), Kind: inputs.TimelineComment,
			Body: "Looks good to me."},
	}
}

func feed(id string) core.Widget {
	tl := inputs.NewTimeline(id)
	tl.SetVariant(inputs.TimelineFeed)
	tl.SetEvents(feedEvents())
	return tl
}

// All returns the Timeline shots.
func All() []Shot {
	feedExpect := "A vertical activity feed: 'Today' group header, then Ada Lovelace's comment line with 'Ada Lovelace' and 'ENG-142' bold, a muted '· 2h ago', and her comment in a pale rounded box; a small grey dot (no avatar) for the System event; a thin rail runs through the markers; a 'Yesterday' header breaks the rail; then Grace Hopper's and Alan Turing's events."
	emptyExpect := "A centred empty state: an inbox glyph, the bold title 'No events yet', the muted hint 'Events will show up here' and a Filled 'Create event' button with an add icon."
	return []Shot{
		{Name: "timeline-feed", W: 760, H: 320, Make: func() core.Widget { return feed("tl-feed") },
			Desc: "Timeline Feed: rail, day groups, relative time, body box.", Expect: feedExpect},
		{Name: "timeline-icon-markers", W: 760, H: 320, Make: func() core.Widget {
			tl := inputs.NewTimeline("tl-icon-markers")
			tl.SetVariant(inputs.TimelineFeed)
			tl.SetEvents([]inputs.TimelineEvent{
				{ID: "e1", Actor: "Ana", Action: "approved", Target: "PO-118", Timestamp: ago(2), Icon: "check_circle", Tone: inputs.ToneSuccess},
				{ID: "e2", Actor: "Ben", Action: "flagged", Target: "PO-118 price over budget", Timestamp: ago(3), Icon: "flag", Tone: inputs.ToneWarning},
				{ID: "e3", Actor: "System", Action: "rejected", Target: "PO-117", Timestamp: ago(4), Icon: "cancel", Tone: inputs.ToneError},
			})
			return tl
		}, Desc: "Timeline Feed with toned icon markers.",
			Expect: "Three toned circles: a success-toned circle with check_circle for Ana's approval, a warning-toned circle with flag for Ben's flag, and an error-toned circle with cancel for System's rejection."},
		{Name: "timeline-compact", W: 760, H: 320, Make: func() core.Widget {
			tl := inputs.NewTimeline("tl-compact")
			tl.SetVariant(inputs.TimelineCompact)
			evs := feedEvents()[:3]
			tl.SetEvents(evs)
			return tl
		}, Desc: "Timeline Compact with a system dot.",
			Expect: "Three tight rows: an avatar row with plain header text, a row whose marker is a small grey dot instead of an avatar, and an avatar row."},
		{Name: "timeline-empty", W: 760, H: 320, Make: func() core.Widget {
			tl := inputs.NewTimeline("tl-empty")
			tl.EmptyTitle = "No events yet"
			tl.EmptyHint = "Events will show up here"
			tl.EmptyAction = "Create event"
			return tl
		}, Desc: "Timeline empty state: inbox glyph, title, hint and action.",
			Expect: emptyExpect},
	}
}
