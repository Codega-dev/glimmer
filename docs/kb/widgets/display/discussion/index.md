# Discussion

`inputs.Discussion` is one general thread of posts — notes, messages,
anchored comments, suggestions, mentions — with authors, replies and a pinned
composer. Ticket, document and design-review hosts all bind it; it knows
nothing of any of them. It is data-driven: rows arrive from a
`DiscussionSource` (`SetSource`), the widget mutates nothing, and every user
intent leaves as a command; the rows change when the source publishes.

Variants: [Default](default.md). The shots under `docs/shots/discussion-*`
(light, `-dark`, 380px and 800px) cover the design's Main, States and
Document boards, and `discussion-flow-*` shows the Main rows with
`OverflowY = OverflowVisible`.

## Anatomy

Ids are the widget's id + `.` + the anatomy id of the comment-thread design.

| Part | Widget | Shown when |
|---|---|---|
| `thread-bar` → `thread-filter`, `thread-count` | Container, ButtonGroup (Segmented), Label | filters set and ≥ 2 comments (or a filter applied) |
| `timeline` | Container with the widget's `OverflowY` | always. Absorbing (default `Auto`): scrolls inside the height left over and follows the newest post only when scrolled to its end. `Visible`: as tall as its rows, never scrolls; the host's scroll follows instead (see below) |
| `comment-composer` | Container | always, at its natural height: pinned under an absorbing timeline, the last part after a `Visible` one |
| `empty` (`<id>-empty` when configured) | Label, or [EmptyState](../empty-state/index.md) | the label while `EmptyTitle` is empty; the state when it is set (see below) |
| `composer-mode` | ButtonGroup | two or more modes; an unavailable mode is disabled with a caption |
| `composer-audience` | ComboBox | mode `WithAudience` and audiences set |
| `composer-recipients`, `composer-recipients-cc` | [ChipInput](../../inputs/chip-input/index.md) | mode `WithRecipients` |
| `composer-text`, `composer-attach`, `composer-submit` | TextInput, Button, Button | submit disabled while the body (and, with recipients, To) is empty |

Per row (`<id>.<comment id>.<part>`): `comment-row`, `row-header`,
`row-avatar`, `row-author`, `row-audience` (filled group chip or outlined
channel chip), `row-time` (relative, absolute in the tooltip), `row-menu`
(only with entries), `row-body` (GLFM, read-only; `user:` links are chips),
`row-quote` + `row-jump`, `row-resolve` (Resolve / Reopen),
`row-resolved-label`, `row-proposal`, `row-proposal-detail`,
`row-proposal-accept` / `-reject`, `row-verdict`, `row-attachments`,
`row-delivery`, `row-delivery-retry`, `row-delivery-flag-N`, `row-reply`,
`replies-collapsed`.

Threading indents one `Space(6)` step per level, capped at three. A post with
more than three replies shows its newest two under "Show N earlier replies".
Rows are `Space(3)` apart and the composer sits the same row gap below the
last row (the stack reads the timeline's gap, so the two cannot drift);
inside the composer the visible parts are `Space(2)` apart.

## Empty state

Off by default: with `EmptyTitle` empty, an empty timeline shows the plain
`empty` label ("No comments yet") as today. Setting `EmptyTitle` swaps that
slot for an `EmptyState` with the same meaning it has on Tree — `EmptyIcon`
(`inbox` by default), `EmptyTitle`, `EmptyHint` (empty hides the icon and the
hint), and a Filled `EmptyAction` button with an add icon (empty hides it).
The state shows only under the label's rule — zero comments, finished
loading, no source error — and a click on its action publishes
`EmptyAction` (`SubscribeEmptyAction`). The owned widget is reported
through `Children` only while shown (and through `AllChildren` once built),
like Tree's. `discussion-states-empty-configured-*` shows it on the States
board.

## OverflowY: who scrolls

`OverflowY` (a catalog Field, default `OverflowAuto`) is the timeline's
vertical overflow and the only switch between the two layouts. It may be
written directly; each layout pass reads it.

- **Absorbing (`Auto`, `Scroll`, `Hidden`).** `Measure` reports the content
  height (bar, every row, any state part, the composer and the gaps)
  whatever `MaxH` is offered; the Discussion never claims the offered
  height itself. The host decides the box: give the Discussion a vertical
  stretch weight (`SetStretch(0, 1)`) or a fixed height and it is laid out
  at that height. Inside the box the thread bar, the empty / loading /
  error parts and the composer keep their natural heights; only the
  timeline gives up height and scrolls inside what is left, so the composer
  is never squeezed and its bottom edge is the widget's. Below the
  bar-plus-composer height the timeline has none and the stack shrinks the
  rest. Example: the **document margin** — a stretched column beside a
  document, where the comments scroll on their own and the composer stays
  pinned.
- **`OverflowVisible`.** The Discussion takes its content height (the same
  `Measure` as above). Every row is laid out, the composer follows the last
  row and is the last thing in the widget, and whatever hosts the
  Discussion does the scrolling. Example: the **ticket page** — the comments
  and the composer scroll with the rest of the ticket's detail column as one
  page.

Scroll intents follow the field. `SetTarget` reveals the row through the
timeline and then through every ancestor that implements `core.Revealer`,
walking outward, so a deep link lands in view in either layout; it stays
pending until the row exists and has bounds. Following the newest post:
absorbing, the timeline follows only while scrolled to its end; `Visible`,
the "end" is the composer — if its bottom edge was inside the nearest
vertically scrolling ancestor `Container`'s viewport when the comments grew,
the next layout reveals it there; otherwise (or with no such ancestor)
nothing moves. The first load after `SetSource` never moves the host, so
opening a thread does not jump the page to its end.

## Seams

- `SetSource(DiscussionSource)` — a `data.PagedSource[Comment]`; the widget
  fetches every page. `CommentSliceSource` is the in-memory source (tests, the
  catalog default). A source that also implements `DiscussionFilterer`
  receives the thread-bar filter; the widget never filters a window itself.
- `SetModes`, `SetAudiences`, `SetFilters`, `SetRecipientSuggestions`,
  `SetMentionSupplier`, `SetTarget`, `StageAttachment`.
- Commands: `SubscribeSubmitted` (`DiscussionSubmission`, with `Mentions`),
  `ReplyRequested`, `EditRequested`, `DeleteRequested`, `ResolveRequested`
  (Resolved / Unresolved = Reopen / Accepted / Rejected), `RetryRequested`,
  `JumpRequested`, `AttachmentOpened`, `OriginalRequested`,
  `AttachRequested`. Each publishes once per action.
- **Rows change under a reader.** A reload that shows the same rebuilds nothing.
  When rows do change, an open reply box moves to its new row as it is, with its
  text, caret and focus; when its post is gone, the text moves to the composer.
- `SetFollowNewest(false)` keeps an absorbing timeline where it is when posts
  arrive, for a list in the order of a document rather than of a conversation.
- `GiveBack(submission)` returns text the host could not take to where it was
  typed. `Unsent` reports text nobody has submitted.
- Body rendering: `inputs.RegisterDiscussionBodyView`; importing `editors`
  registers the read-only `GlimmerDocFlavor` editor. Without it bodies are a
  plain wrapped label with mentions flattened to `@Name`.
- Mentions: typing `@` calls the supplier, and so does each letter after it; the popup
  shows its last answer, and an answer to letters that are no longer the ones typed is
  dropped, as is one that comes after Escape or after the writer left the composer. A pick inserts plain `@Name`, leaves the caret after it,
  and the submission carries `Mentions []Mention{ID, Name}`. The host writes
  the GLFM form `[@Name](user:<id>)` (see [GLFM](../../../glfm.md)).

## Host examples

**Ticket.** Modes Note (`Tinted`, `WithAudience`) and Email
(`WithRecipients`); filters All / Notes / Email; a contact (inbound email)
author shows the mail icon; inbound email rows carry a `Flags` entry
"Unverified sender" when the host's check fails; a failed send is
error-toned with a Retry link (`Delivery.State = DeliveryFailed`) and the
host answers `RetryRequested`.

**Document.** Modes Selection and Document; rows carry an `Anchor` (a quote
the host resolves; `AnchorOrphaned` when it no longer does); filters Open /
Resolved; a suggestion is a `Proposal` with no body line, decided with `ResolveRequested`
(Accepted / Rejected). Adapt `editors.CommentStore` threads to `Comment` rows.

**A post may offer less, or more.** `NoReply` and `NoResolve` take those links
away for this viewer, and `CanDelete` offers Delete on a post that is not theirs. A
`Proposal` with `Undecidable` shows no buttons, and one with `Unplaced` says that
its text is gone and offers only Reject.

**Design review.** One mode "Comment"; anchors of kind `AnchorBoard` /
`AnchorWidget`; `JumpRequested` focuses the annotated element.

## Not covered by the first cut

The overflow button is always present when a row has entries rather than only
on hover; the two-line mention rows await the shared completer (Plan G):
candidates render as "Name — detail" menu rows.
