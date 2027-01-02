package inputs

import (
	"github.com/ricochet2200/glimmer/clock"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/timefmt"
)

// TimelineKind selects the event's marker: a TimelineSystem event draws a
// small dot (Space(2) across, OnSurfaceVariant) in the marker column; every
// other kind draws the actor's Avatar. It is presentation only — workflow
// semantics stay in the consumer (e.g. the host maps its event-log kinds to
// these).
type TimelineKind int

const (
	TimelineComment TimelineKind = iota
	TimelineTransition
	TimelineWorklog
	TimelineSystem
)

// TimelineVariant selects density and shape.
type TimelineVariant int

const (
	TimelineComfortable TimelineVariant = iota
	TimelineCompact
	// TimelineFeed is the activity feed: a rail through the markers, day
	// group headers, a one-line actor / action / target per event with a
	// muted relative time, and the body in a SurfaceHigh box.
	TimelineFeed
)

// TimelineEvent is one feed entry. Pure data — no ticket/workflow fields —
// so any consumer (tickets, audit trails) can project onto it.
//
// An event with a non-empty Icon draws an `*Avatar` marker filled with the
// tone's soft colour and the glyph in its on-soft colour. An event with no
// Icon renders exactly as today; its Tone has no effect.
//
// **invariant:** none — see Timeline.
type TimelineEvent struct {
	ID    string
	Actor string
	// Action is the verb phrase between actor and target: "commented on",
	// "moved".
	Action string
	// Target is what the event acted on: "ENG-142".
	Target    string
	Title     string
	Body      string
	Timestamp int64 // unix seconds; 0 omits the time from the header
	Kind      TimelineKind
	Icon      string
	Tone      Tone
}

// eventLine is the one rule every variant reads an event's line by: Actor
// (Strong), Action (Body), Target (Strong), Title (Body), each when non-empty.
// With no Action and no Target it is the Actor then the Title.
func eventLine(ev TimelineEvent) []textRun {
	var runs []textRun
	add := func(text string, st TextPartStyle) {
		if text != "" {
			runs = append(runs, textRun{Text: text, Style: st})
		}
	}
	add(ev.Actor, TextPartStrong)
	add(ev.Action, TextPartBody)
	add(ev.Target, TextPartStrong)
	add(ev.Title, TextPartBody)
	return runs
}

// eventLineText is eventLine as one plain string, runs joined by a space.
func eventLineText(ev TimelineEvent) string {
	parts := make([]string, 0, 4)
	for _, r := range eventLine(ev) {
		parts = append(parts, r.Text)
	}
	return strings.Join(parts, " ")
}

// feedRelativeTime renders t against now: "just now" under a minute, "Nm ago"
// under an hour, "Nh ago" under a day, "Nd ago" under a week, else the date
// as a group header shows it.
func feedRelativeTime(now, t time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return strconv.Itoa(int(d/time.Minute)) + "m ago"
	case d < 24*time.Hour:
		return strconv.Itoa(int(d/time.Hour)) + "h ago"
	case d < 7*24*time.Hour:
		return strconv.Itoa(int(d/(24*time.Hour))) + "d ago"
	}
	return dateLabel(now, t)
}

// dateLabel is "Nov 24", or "Nov 24, 2025" in another year than now's, with
// month names through the active locale.
func dateLabel(now, t time.Time) string {
	t = t.In(now.Location())
	if t.Year() == now.Year() {
		return timefmt.Render(t, "Jan 2")
	}
	return timefmt.Render(t, "Jan 2, 2006")
}

// absoluteTime is the full date and time ("Nov 27, 2026, 2:00 PM", 24-hour
// on a Clock24 locale) shown in the relative time's tooltip.
func absoluteTime(now, t time.Time) string {
	t = t.In(now.Location())
	if timefmt.ActiveLocale().Clock24 {
		return timefmt.Render(t, "Jan 2, 2006, 15:04")
	}
	return timefmt.Render(t, "Jan 2, 2006, 3:04 PM")
}

// groupLabel names t's calendar day against now: "Today", "Yesterday", else
// the date.
func groupLabel(now, t time.Time) string {
	t = t.In(now.Location())
	if sameDay(now, t) {
		return "Today"
	}
	if sameDay(now.AddDate(0, 0, -1), t) {
		return "Yesterday"
	}
	return dateLabel(now, t)
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// Timeline is a vertical event feed: dot + actor/time header + title + body
// per event, newest last (insertion order). Rows compose Avatar, Label, and
// Container — Timeline paints no event chrome itself.
//
// Variants: Comfortable (default) / Compact (tighter gap) / Feed. Each row and
// its body column are Plain containers (chrome-free layout hosts); rows add no
// padding of their own. Row pitch equals the row's content height plus the
// variant gap (Compact: Space(GapUnitTight), Comfortable: Space(GapUnitDefault),
// Feed: Space(timelineFeedGapMult)).
//
// Every variant draws the Avatar of the actor as the marker, except a
// TimelineSystem event, which draws a small dot. Feed adds a Space(0.5)
// OutlineVariant rail through the marker centres (broken by day headers),
// "Today" / "Yesterday" / date group headers, a one-line actor / action /
// target (actor and target Strong) followed by a muted relative time whose
// tooltip is the absolute time, and the body in a SurfaceHigh box. Relative
// times and groups are computed when the rows are built — at SetEvents,
// AppendEvent or a source refresh — and do not refresh on a timer.
//
// **invariant:** in Comfortable and Compact, children are exactly one row
// Container per event in insertion order; in Feed, children are one header
// Label per day group followed by the row Containers of that day's events, in
// order. Count() == len(Events()) in every variant; rows add no padding.
// **invariant:** manual AddChild rows are allowed but break the first
// invariant — SetEvents/AppendEvent/Clear own membership; prefer them.
type Timeline struct {
	*core.BaseWidget

	variant TimelineVariant
	// GapMult overrides the inter-row gap as a Space multiple; 0 derives
	// from Variant (Compact GapUnitTight, Comfortable GapUnitDefault).
	GapMult int
	// DotSize overrides the event-dot diameter; zero derives 24 (20 in the
	// Compact variant via its FieldOverride). A style field so variants
	// have a slot to restyle through.
	DotSize theme.DimValue

	events []TimelineEvent

	// EmptyIcon is the icon name of the Timeline's empty state ("inbox" by
	// default, set by NewTimeline; empty hides the icon).
	EmptyIcon string
	// EmptyTitle is the title of the Timeline's empty state ("No events
	// yet"). Set, it fills the body while the Timeline holds no events
	// and has finished loading; empty shows none.
	EmptyTitle string
	// EmptyHint is the muted sentence under the Timeline's empty state's
	// title (empty hides it).
	EmptyHint string
	// EmptyAction is the label of the Timeline's empty state's Filled action
	// button, with an add icon (empty hides it). A click publishes the
	// EmptyAction signal.
	EmptyAction string
	// empty is the owned empty-state slot, built on first use
	// (emptyStateFor) and parented to the Timeline; its publisher
	// re-publishes the action.
	empty emptySlot
	// loading is true while a bound source's fetch is in flight; the empty
	// state stays hidden until it lands. See timeline_source.go.
	loading bool

	// feedRows records, in Feed, each event row with its marker extent so
	// Draw can lay the rail; breakBefore marks a row that follows a header.
	feedRows []timelineFeedRow

	// source, when set via SetSource, drives the feed instead of the
	// events slice (which then mirrors the last fetch). See
	// timeline_source.go. Do not assign directly.
	source      TimelineSource
	sourceUnsub func()
	fetch       data.FetchState
	dataTick    int
	dataErr     *DataError
}

// NewTimeline builds an empty feed from Build() (the timeline.glimmer.go
// declaration).
func NewTimeline(id string) *Timeline {
	t := &Timeline{BaseWidget: core.NewBaseWidget(id), EmptyIcon: timelineEmptyIconDefault}
	t.Build()
	return t
}

// SetEvents replaces the feed and rebuilds rows.
func (t *Timeline) SetEvents(events []TimelineEvent) {
	t.events = append([]TimelineEvent(nil), events...)
	t.rebuild()
}

// AppendEvent adds one entry.
func (t *Timeline) AppendEvent(ev TimelineEvent) {
	t.events = append(t.events, ev)
	t.rebuild()
}

// Clear empties the feed.
func (t *Timeline) Clear() {
	t.events = nil
	t.rebuild()
}

// Events returns a copy in display order.
func (t *Timeline) Events() []TimelineEvent {
	return append([]TimelineEvent(nil), t.events...)
}

// Count reports the event total.
func (t *Timeline) Count() int { return len(t.events) }

// Variant reports the density shape (Compact / Comfortable).
func (t *Timeline) Variant() TimelineVariant { return t.variant }

// SetVariant switches density and re-lays out.
func (t *Timeline) SetVariant(v TimelineVariant) {
	t.variant = v
	t.rebuild()
}

// SetGapMult overrides the row gap multiple and re-lays out.
func (t *Timeline) SetGapMult(mult int) {
	t.GapMult = mult
	t.applyLayout()
	t.Repaint()
}

// SetDotSize overrides the event-dot diameter and rebuilds rows.
func (t *Timeline) SetDotSize(v theme.DimValue) {
	t.DotSize = v
	t.rebuild()
}

// timelineDotPx is the fixed event-dot diameter (Compact variant reads 20
// through its FieldOverride): a glyph-box size, not spacing, so it does not
// scale with SpacingBase.
const timelineDotPx = 24

// effDotSize resolves the dot diameter: the override when set, else 24.
func (t *Timeline) effDotSize() int { return t.DotSize.Or(timelineDotPx) }

// effDotSizeValue reports the dot diameter as a DimValue for the editor.
func (t *Timeline) effDotSizeValue() theme.DimValue {
	if !t.DotSize.IsZero() {
		return t.DotSize
	}
	return theme.DimValue{Literal: t.effDotSize()}
}

// timelineFeedGapMult is the Feed variant's gap between rows and headers, as
// a Space multiple (the design sheet's Space(3)).
const timelineFeedGapMult = 3

// timelineSystemDotMult is the system-event dot's diameter, as a Space
// multiple.
const timelineSystemDotMult = 2

// timelineRailMult is the rail's width, as a Space multiple.
const timelineRailMult = 0.5

func (t *Timeline) gap() int {
	if t.GapMult > 0 {
		return t.GapMult
	}
	if t.variant == TimelineFeed {
		return timelineFeedGapMult
	}
	if t.variant == TimelineCompact {
		return theme.GapUnitTight
	}
	return theme.GapUnitDefault
}

func (t *Timeline) applyLayout() {
	tok := theme.Active().Tokens
	t.SetLayout(layout.NewVerticalLayout(tok.Space(float64(t.gap()))))
}

// timelineFeedRow is one Feed event row for the rail: its widget, whether its
// marker is the system dot (and where that dot's centre sits below the row's
// top), and whether a header precedes it.
type timelineFeedRow struct {
	row         core.Widget
	dotCenterY  int // -1 for an Avatar marker
	breakBefore bool
}

// timelineDot is the system event's marker: a filled disc of Space(2)
// diameter in OnSurfaceVariant, centred horizontally in its marker column and
// vertically on the first text line (lineH tall).
type timelineDot struct {
	*core.BaseWidget
	width, lineH int
}

func newTimelineDot(id string, width, lineH int) *timelineDot {
	d := &timelineDot{BaseWidget: core.NewBaseWidget(id), width: width, lineH: lineH}
	d.SetSelf(d)
	return d
}

func (d *timelineDot) Measure(c render.Constraints) render.Size {
	return d.ClampToHints(render.Size{W: d.width, H: d.lineH}, c)
}

func (d *timelineDot) Draw(s canvas.Surface) {
	b := d.Bounds()
	r := float64(theme.Active().Tokens.Space(timelineSystemDotMult)) / 2
	render.DrawFilledCircle(s, float64(b.X)+float64(b.W)/2, float64(b.Y)+float64(b.H)/2, r, theme.Active().Tokens.OnSurfaceVariant)
}

// timelineFeedLine is the Feed row's first line: the run line followed by the
// muted time at its natural width. When both do not fit, only the run line
// shortens (its last run ellipsizes).
//
// **invariant:** the time Label is never narrower than its natural width.
type timelineFeedLine struct {
	*core.BaseWidget
	line *textRunLine
	when *Label // nil when the event has no time
}

func (f *timelineFeedLine) gap() int { return theme.Active().Tokens.Space(1) }

func (f *timelineFeedLine) Measure(c render.Constraints) render.Size {
	ln := f.line.Measure(render.Constraints{})
	w, h := ln.W, ln.H
	if f.when != nil {
		wt := f.when.Measure(render.Constraints{})
		w += f.gap() + wt.W
		h = max(h, wt.H)
	}
	f.Hints.Min.W = f.line.Hints.Min.W
	if f.when != nil {
		f.Hints.Min.W += f.gap() + f.when.Measure(render.Constraints{}).W
	}
	if c.MaxW > 0 && w > c.MaxW {
		w = max(c.MaxW, f.Hints.Min.W)
	}
	return render.Size{W: w, H: h}
}

func (f *timelineFeedLine) Layout(r render.Rect) {
	f.SetBounds(r)
	ln := f.line.Measure(render.Constraints{})
	lw := ln.W
	var wt render.Size
	if f.when != nil {
		wt = f.when.Measure(render.Constraints{})
		if room := r.W - f.gap() - wt.W; lw > room {
			lw = max(room, f.line.Hints.Min.W)
		}
	} else if lw > r.W {
		lw = r.W
	}
	f.line.Layout(render.Rect{X: r.X, Y: r.Y, W: lw, H: r.H})
	if f.when != nil {
		f.when.Layout(render.Rect{X: r.X + lw + f.gap(), Y: r.Y, W: wt.W, H: r.H})
	}
}

func (t *Timeline) rebuild() {
	// Snapshot: Children() is the live slice — removing while ranging
	// it skips entries. Read the BaseWidget's rows directly so the owned
	// empty state (reported through Children only while shown) is never
	// removed or duplicated here.
	for _, ch := range append([]core.Widget(nil), t.BaseWidget.Children()...) {
		t.RemoveChild(ch)
	}
	t.feedRows = nil
	now := clock.Now()
	feed := t.variant == TimelineFeed
	var group time.Time // the day of the group in progress; zero before any
	headerBefore := false
	for i, ev := range t.events {
		sfx := strconv.Itoa(i) + "." + ev.ID
		if feed && ev.Timestamp != 0 {
			ts := time.Unix(ev.Timestamp, 0).In(now.Location())
			if group.IsZero() || !sameDay(group, ts) {
				group = ts
				h := NewLabel(t.ID()+".group."+sfx, groupLabel(now, ts))
				h.Typography = theme.UITextStyleLabel
				h.SetTextColor(theme.Active().Tokens.OnSurfaceVariant)
				t.AddChild(h)
				headerBefore = true
			}
		}
		row, dotY := t.buildRow(ev, sfx, now)
		t.AddChild(row)
		if feed {
			t.feedRows = append(t.feedRows, timelineFeedRow{row: row, dotCenterY: dotY, breakBefore: headerBefore || i == 0})
			headerBefore = false
		}
	}
	t.applyLayout()
	t.Repaint()
}

// buildRow composes one event row. dotY is the system dot's centre below the
// row's top, or -1 when the marker is an Avatar.
func (t *Timeline) buildRow(ev TimelineEvent, sfx string, now time.Time) (row *Container, dotY int) {
	tok := theme.Active().Tokens
	feed := t.variant == TimelineFeed
	row = NewContainer(t.ID() + ".row." + sfx)
	row.SetVariant(theme.ContainerPlain)
	rowGap := tok.Space(theme.GapUnitTight)
	if feed {
		rowGap = tok.Space(timelineFeedGapMult)
	}
	row.SetLayout(layout.NewHorizontalLayout(rowGap))
	row.SetLayoutCrossAlign(core.AlignStart)

	lineH := NewLabel("", "X").Measure(render.Constraints{}).H
	dotY = -1
	if ev.Icon != "" {
		dot := NewAvatar(t.ID()+".dot."+sfx, timelineInitials(ev.Actor))
		dot.Icon = ev.Icon
		dot.Size = t.effDotSize()
		dot.SetMinSize(dot.Size, dot.Size)
		_, soft, onSoft := toneColors(theme.Active().Tokens, ev.Tone)
		dot.Fill = theme.ColorValueForColor(soft)
		dot.TextColor = theme.LiteralColor(onSoft)
		row.AddChild(dot)
	} else if ev.Kind == TimelineSystem {
		row.AddChild(newTimelineDot(t.ID()+".dot."+sfx, t.effDotSize(), lineH))
		dotY = lineH / 2
	} else {
		dot := NewAvatar(t.ID()+".dot."+sfx, timelineInitials(ev.Actor))
		dot.Size = t.effDotSize()
		dot.SetMinSize(dot.Size, dot.Size)
		row.AddChild(dot)
	}

	body := NewContainer(t.ID() + ".body." + sfx)
	body.SetVariant(theme.ContainerPlain)
	if feed {
		body.SetLayout(layout.NewVerticalLayout(tok.Space(theme.GapUnitTight)))
		body.SetLayoutCrossAlign(core.AlignStart)
		body.SetStretch(1, 0)
		t.buildFeedBody(body, ev, sfx, now)
		row.AddChild(body)
		return row, dotY
	}
	body.SetLayout(layout.NewVerticalLayout(0))
	header := ev.Actor
	title := ev.Title
	if ev.Action != "" || ev.Target != "" {
		header, title = eventLineText(ev), ""
	}
	if ev.Timestamp > 0 {
		header += "  •  " + time.Unix(ev.Timestamp, 0).Format("Jan 2 15:04")
	}
	if header != "" {
		body.AddChild(NewLabel(t.ID()+".actor."+sfx, header))
	}
	if title != "" {
		body.AddChild(NewLabel(t.ID()+".title."+sfx, title))
	}
	if ev.Body != "" {
		b := NewLabel(t.ID()+".text."+sfx, ev.Body)
		b.Wrap = true
		body.AddChild(b)
	}
	row.AddChild(body)
	return row, dotY
}

// buildFeedBody fills a Feed row's content column: the line with its time,
// then the body box.
func (t *Timeline) buildFeedBody(col *Container, ev TimelineEvent, sfx string, now time.Time) {
	tok := theme.Active().Tokens
	line := newTextRunLine(t.ID() + ".line." + sfx)
	line.addRuns(eventLine(ev))
	fl := &timelineFeedLine{BaseWidget: core.NewBaseWidget(t.ID() + ".head." + sfx), line: line}
	fl.SetSelf(fl)
	fl.AddChild(line)
	if ev.Timestamp != 0 {
		ts := time.Unix(ev.Timestamp, 0)
		when := NewLabel(t.ID()+".time."+sfx, "· "+feedRelativeTime(now, ts))
		when.SetTextColor(tok.OnSurfaceVariant)
		when.SetSelectable(false)
		when.AddChild(AttachToolTip(when, absoluteTime(now, ts)))
		fl.when = when
		fl.AddChild(when)
	}
	col.AddChild(fl)
	if ev.Body != "" {
		box := NewContainer(t.ID() + ".box." + sfx)
		box.Fill = theme.TokenColor(theme.ColorSurfaceHigh)
		box.SetShape(render.Soft)
		pad := tok.Space(3)
		box.SetStyle(&render.Style{Padding: render.Box{Left: pad, Top: pad, Right: pad, Bottom: pad}})
		box.SetLayout(layout.NewVerticalLayout(0))
		b := NewLabel(t.ID()+".text."+sfx, ev.Body)
		b.Wrap = true
		box.AddChild(b)
		col.AddChild(box)
	}
}

// Draw paints the Feed rail — a Space(0.5) OutlineVariant line through the
// marker column's centre, from Space(1) below one marker to Space(1) above
// the next, none across a day header — then the children and, while it is
// shown, the empty state.
func (t *Timeline) Draw(s canvas.Surface) {
	if t.waitingData() {
		t.drawDataWaiting(s)
		return
	}
	if t.failedData() {
		t.drawDataError(s)
		return
	}
	if t.variant == TimelineFeed {
		tok := theme.Active().Tokens
		w := max(1, tok.Space(timelineRailMult))
		inset := tok.Space(1)
		col := tok.OutlineVariant
		for i := 1; i < len(t.feedRows); i++ {
			prev, cur := t.feedRows[i-1], t.feedRows[i]
			if cur.breakBefore {
				continue
			}
			pb, cb := prev.row.Bounds(), cur.row.Bounds()
			top := pb.Y + t.effDotSize()
			if prev.dotCenterY >= 0 {
				top = pb.Y + prev.dotCenterY + tok.Space(timelineSystemDotMult)/2
			}
			bottom := cb.Y
			if cur.dotCenterY >= 0 {
				bottom = cb.Y + cur.dotCenterY - tok.Space(timelineSystemDotMult)/2
			}
			top += inset
			bottom -= inset
			if bottom <= top {
				continue
			}
			x := pb.X + t.effDotSize()/2 - w/2
			s.FillRect(image.Rect(x, top, x+w, bottom), col)
		}
	}
	t.BaseWidget.Draw(s)
	t.drawEmptyState(s)
}

// waitingData reports whether the bound source has not answered yet.
func (t *Timeline) waitingData() bool {
	return t.source != nil && len(t.events) == 0 && fetchWaiting(&t.fetch)
}

// failedData reports whether the bound source's last fetch failed.
func (t *Timeline) failedData() bool {
	return t.source != nil && len(t.events) == 0 && fetchFailed(&t.fetch)
}

// dataErrorFor builds or refreshes the owned failed-fetch widget.
func (t *Timeline) dataErrorFor() *DataError {
	if t.dataErr == nil {
		t.dataErr = NewDataError(t.ID() + "-data-error")
		t.dataErr.SetParent(t)
		t.dataErr.SubscribeRetry(func() { t.refetchFromSource() })
	}
	_, err := t.fetch.Get()
	t.dataErr.SetError(err)
	return t.dataErr
}

// layoutDataError lays the failed-fetch widget out in the body.
func (t *Timeline) layoutDataError() {
	if !t.failedData() {
		return
	}
	d := t.dataErrorFor()
	b := t.Bounds()
	h := d.Measure(render.Constraints{MaxW: b.W}).H
	if h < 1 {
		h = 1
	}
	d.Layout(render.Rect{X: b.X, Y: b.Y + max(0, (b.H-h)/2), W: b.W, H: h})
}

// drawDataWaiting paints skeleton event rows while the first answer is
// outstanding.
func (t *Timeline) drawDataWaiting(s canvas.Surface) {
	b := t.Bounds()
	if b.W <= 0 || b.H <= 0 {
		return
	}
	rowH := theme.Active().Tokens.Space(8)
	if rowH < 1 {
		rowH = 1
	}
	indent := theme.Active().Tokens.Space(4)
	count := max(1, min(8, b.H/rowH))
	DrawDataSkeletonRows(s, render.Rect{X: b.X + indent, Y: b.Y, W: b.W - indent - 8, H: b.H}, rowH, min(280, max(1, b.W-indent-8)), count, t.dataTick)
}

// drawDataError paints the failed-fetch line and retry button.
func (t *Timeline) drawDataError(s canvas.Surface) {
	t.layoutDataError()
	if t.dataErr != nil {
		t.dataErr.Draw(s)
	}
}

// timelineInitials shortens "Ada Lovelace" to "AL" for the dot.
func timelineInitials(name string) string {
	var out []rune
	prevSpace := true
	for _, r := range name {
		if r == ' ' || r == '\t' {
			prevSpace = true
			continue
		}
		if prevSpace && len(out) < 2 {
			out = append(out, r)
		}
		prevSpace = false
	}
	if len(out) == 0 {
		return name
	}
	return string(out)
}
