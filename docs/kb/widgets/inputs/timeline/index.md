# Timeline

Part of `inputs` — package overview: [../index.md](../index.md).

A vertical feed of events (`TimelineEvent`: actor, title, body, time).
`SetEvents` replaces the feed; `SetSource(TimelineSource)` pages a
shared log in and subscribes to its Changes: inserts splice mid-feed,
updates rewrite an event in place, reloads re-page the whole log.
`TimelineSliceSource` is the shipped in-memory log.

## Data states

While the first answer from a bound source is outstanding, the feed
shows skeleton event rows in the `Skeleton` tone and motion. A failed
fetch shows the shared error line ("Could not load data.") with a
"Try again" button; the button's hover text is the error, and clicking
it asks the source again. A failure never shows the empty feed. A
reload keeps the held events painted until the new answer arrives.
