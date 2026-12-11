# Timeline

`inputs.Timeline` is a vertical event log: one row per `TimelineEvent`, in
insertion order (the widget never sorts). Rows are Plain containers that hug
their content and add no padding; the gap between rows comes from the variant.

## Variants

| Variant | Row gap | What it is |
|---|---|---|
| Comfortable (default) | `Space(GapUnitDefault)` | Roomy rows: marker, header line, title, body |
| Compact | `Space(GapUnitTight)` | The same rows, tighter, for dense queues |
| Feed | `Space(3)` (`timelineFeedGapMult`) | Activity feed: rail, day groups, one-line events with relative time |

`GapMult` overrides the gap in every variant. The generated pages
([comfortable](comfortable.md), [compact](compact.md),
[compact-dots](compact-dots.md)) show the first two.

## Event fields and the line rule

`TimelineEvent` carries `ID`, `Actor`, `Action` ("commented on", "moved"),
`Target` ("ENG-142"), `Title`, `Body`, `Timestamp` (unix seconds, 0 = none) and
`Kind`. One rule, `eventLine`, builds an event's line in every variant:
Actor (Strong), Action (Body), Target (Strong), Title (Body), each when
non-empty. With no Action and no Target the line is the Actor then the Title.
Strong is the Strong role (`theme.UITextStyleStrong`).

Feed draws the line as runs on one baseline (the same `textRunLine` the Tree's
text-parts cell uses), the last run ellipsized when the column is short.
Comfortable and Compact keep their header Label: when Action or Target is set
the header text is the whole line joined with spaces (plain, no runs);
otherwise it is the Actor, with the Title on its own line as before.

## Kind picks the marker

`TimelineSystem` events draw a small dot (`Space(2)` across, `OnSurfaceVariant`)
centred in the marker column on the first line's centre. Every other kind draws
the actor's Avatar. This holds in every variant.

## Icon and Tone

`TimelineEvent` gains two optional fields:

- **Icon** (`string`): an icon name from the theme's IconProvider. When non-empty,
  the event draws an `*Avatar` marker with the given icon, filled with the tone's
  soft colour and the glyph in its on-soft colour (both from `toneColors`).
  ToneNeutral uses the toneColors Neutral pair. If the event is a
  `TimelineSystem` event with no Icon, the dot is shown instead.

- **Tone** (`Tone`): the status tone. When `Icon` is non-empty, the tone determines
  the marker's fill and glyph colour. When `Icon` is empty, `Tone` has no effect and
  the marker renders as today's initials Avatar or system dot.

| Event Kind | Icon | Tone | Marker |
|---|---|---|---|
| `TimelineSystem` | empty | any | dot (`OnSurfaceVariant`) |
| `TimelineSystem` | non-empty | any | `*Avatar` with icon, tone-coloured fill/glyph |
| other | empty | any | initials Avatar (Tone has no effect) |
| other | non-empty | any | `*Avatar` with icon, tone-coloured fill/glyph |

## Feed

- **Rail.** A `Space(0.5)` `OutlineVariant` line through the marker column's
  centre, from `Space(1)` below one marker to `Space(1)` above the next. A group
  header breaks it. The Timeline paints it itself; nothing is painted over it.
- **Day groups.** Before the first event of each local calendar day a header
  Label ("Today", "Yesterday", else "Nov 24", or "Nov 24, 2025" in another
  year) in the Label role, `OnSurfaceVariant`. An event with `Timestamp` 0
  never opens a group; it joins the group in progress.
- **Relative time.** After the line, a muted "· 2h ago": "just now" under a
  minute, "Nm ago", "Nh ago", "Nd ago" under a week, then the date. It keeps its
  natural width — when the row is narrow the line shortens, never the time —
  and hosts a tooltip with the absolute time ("Nov 27, 2026, 2:00 PM", through
  the active locale).
- **Body.** In a Container filled with the `SurfaceHigh` token, equal padding
  of `Space(3)`, `RadiusMd` corners, hugging the text up to the column width
  and wrapping beyond it, `Space(1)` below the line.
- **Refresh.** Relative times and groups are computed when rows are built —
  `SetEvents`, `AppendEvent`, a `SetSource` refresh — not on a timer.
- **Children.** One header Label per day group followed by that day's row
  Containers; `Count()` is still the number of events.

## Empty state

`EmptyTitle`, `EmptyHint`, `EmptyAction` and `EmptyIcon` configure the
`EmptyState` shown in place of an empty feed, with the meaning they have on
Tree (icon "inbox" by default; title, hint and Filled action with an add
icon, each hidden while empty; a click on the action publishes `EmptyAction`
via `SubscribeEmptyAction`). Nothing shows while `EmptyTitle` is empty. When
set, the empty state fills the body only while the Timeline holds no events
and loading has finished (a Timeline with no source shows it at once; a
bound source shows it once its fetch completes empty).

## Example

```go
tl := inputs.NewTimeline("activity")
tl.SetVariant(inputs.TimelineFeed)
tl.SetEvents([]inputs.TimelineEvent{
	{ID: "1", Actor: "Ada Lovelace", Action: "commented on", Target: "ENG-142",
		Body: "Reproduced on staging.", Timestamp: time.Now().Add(-2 * time.Hour).Unix()},
	{ID: "2", Actor: "System", Action: "linked", Target: "PR #318",
		Timestamp: time.Now().Add(-3 * time.Hour).Unix(), Kind: inputs.TimelineSystem},
})
```

Shots: `timeline-feed`, `timeline-feed-dark`, `timeline-compact` and `timeline-empty`
(`cmd/widget-shots/timelineshots`).
