# Chat

Part of `inputs` — package overview: [../index.md](../index.md).

Chat transcript (scrollable message list) above a composer: one outlined box
holding the staged attachments, a multiline input and a bar of controls (+
menu, dropdowns, Compact, and Send / Stop / busy spinner in one slot), with an
optional drawer docked on its top edge. `NewChat(id)`. The widget holds state and
renders only — it never speaks the network itself.

## Density and width

**invariant:** Chat is always compact. Row gap, bubble padding and the
transcript/accessory/composer gaps are fixed small `Space` multiples
(`Space(1)` gaps, `Space(1)` bubble padding) and do not scale with a
theme's density choice; there is no non-compact Chat.

The bubble owns the padding reduction. The registered message editor keeps
its own `Space(1)` padding (a zero box would let the Page variant's 16/12
reading margin back in), so message text sits 8 from the bubble edge per side
at the 4dp base. The plain-text fallback view (programs that do not import
`editors`) gets 4 per side.

The composer is compact too, at the 4dp base. It is one Outlined `Container`
with the Soft shape and `Space(2)` padding; inside it, `Space(1)` apart, sit
the staged-attachment chips (a wrapping row, only while something is staged),
the input and the bar. The input is the Bare `TextInputSizeSmall` field (20
tall on one empty line, growing with wrapped lines up to `ChatInputMaxRows`,
then scrolling) and draws no ring or underline of its own: the box shows focus
instead, its border taking the Primary token while the input has focus. The
bar is 28 tall whatever it holds: the +, Compact, Stop and Send icon buttons
are 28 square (a 20 glyph plus `Space(1)` padding, set through an unexported
icon-padding override on `Button`), Send and Stop filled with Primary, and the
dropdowns are borderless pickers no taller than the buttons. So an idle
composer is 8 + 20 + 4 + 28 + 8 = 68 tall, the same idle and busy, with or
without dropdowns, and the transcript does not jump when a turn starts. The
dropdowns' row (`.composer.options`) is the bar's one stretch child
(`StretchH` 1), and each layout pass caps its `Max.W` at its content width:
when the Chat is wide it stays at that width and the spacer pushes Compact and
Send to the end; when the Chat is narrow it alone gives up width and the
dropdowns shorten their text. The buttons do not stretch, so they never
shrink.

### Where the spacing lives

The three shells declare their layout in glimmer files, so the designer can
edit every gap; Go keeps behaviour and data only.

- `inputs/chat.glimmer.go` — the Chat's vertical stack: `Space(1)` between the
  transcript and the dock (the drawer over the composer). The transcript (`.transcript`) is a plain `Container`: a
  vertical layout whose `Space(1)` is the **gap between messages**, and
  `OverflowY = OverflowAuto`, which reserves the scrollbar gutter even while
  the bar is hidden (text never re-wraps when the bar appears) and draws the
  Container's standard scrollbar. `wire()` turns on its follow-end mode. The two size caps stay in Go (`chat_layout.go`): the composer
  never takes more than half the Chat's height and the drawer never more
  than half the space above the composer. They are pinned heights for one
  layout pass; the stack still does all the placing.
  The Chat's stack holds two children, the transcript and the dock
  (`.dock`), a plain vertical `Container` with no gap, so the drawer sits
  flush on the composer. The drawer is the accessory slot: a plain wrapper
  (`.accessory-slot`, hidden while no visible host widget is mounted) inset
  `Space(3)` left and right, holding a Filled panel
  (`.accessory-slot.panel`, `Space(1)` padding, Soft shape, scrolling
  vertically past its cap). The composer is declared in this same file
  (there is no separate composer widget or file): an Outlined `Container`
  (`.composer`, Soft shape, `Space(2)` padding), `Space(1)` between the
  attachment strip (`.composer.attachments`, hidden while nothing is staged),
  the input (`.composer.input`, Bare, Small) and the bar (`.composer.bar`), a
  horizontal `Space(1)` row centred on its cross axis of the + button, the
  dropdowns (`.composer.options`, hidden while there are none), a spacer,
  the composer bar accessory slot (`.composer.bar.accessory`, hidden while
  no visible host widget is mounted; it does not stretch and takes no height
  of its own), Compact, the busy spinner, Stop and Send. Send's and Stop's Primary fill
  are declared there too; the four icons are runtime chrome, set in `wire()` with their tooltips (Add, Compact, Stop, Send) set there too. Every Chat spacing value is
  edited in `chat.glimmer.go`. Run-time values stay in `wire()`
  (`wireComposer` in `chat_composer.go`): `MaxRows` from `ChatInputMaxRows`,
  the four icons and their padding, the spinner at the send button's size, the box's focus
  border, follow-end, the subscriptions and the id resolution.
- `inputs/chat_session.glimmer.go` — one `ChatTabs` tab's body: the error
  banner over the Chat, `Space(2)` apart; hidden, the banner takes neither
  space nor gap.
- `inputs/chat_<kind>_card.glimmer.go` — one file per message card (see
  [Cards](#cards)); each file's `Build()` controls the gap between the card's
  content and its accessory slot, and the message card also the bubble padding
  and the strip gap. The gap *between* cards is the transcript container's
  layout spacing in `chat.glimmer.go`.

## Cards

Each kind of message is its own private card widget, declared in its own
glimmer file; the Chat holds `[]chatCard` as the transcript container's children
(`insertCard` / `clearCards` in `chat_messages.go`, in step with the message
list; never `SetSource`, which stamps one template for every row) and `newChatCard` (the one
place a role chooses structure) picks the card. Go keeps only what the data
drives: which card a message gets and `sync` of the message into it. Every
card ends with a plain `.accessory` slot, hidden while empty, `Space(1)` below
the content.

| Card | File | Tree (ids under the row id) | Spacing the file controls |
|---|---|---|---|
| message (user, assistant) | `chat_message_card.glimmer.go` | `.row` > `.bubble` (`Container`, Plain, Soft shape) > `.bubble.attachments` (hidden while empty), `.view`; `.accessory` | `Space(1)` bubble padding, `Space(1)` strip-to-text gap, `Space(1)` bubble-to-accessory gap |
| thinking | `chat_thinking_card.glimmer.go` | `.thinking` (Accordion, Bare variant: a one-line muted header at the body text's size with the chevron beside the word, flush body) > `.view` (plain, subdued, selectable label); `.accessory` | `Space(1)` section-to-accessory gap |
| tool | `chat_tool_card.glimmer.go` | `.chips` > `.chip`; `.detail` (Accordion, hidden until a Detail arrives); `.accessory` | `Space(1)` between the visible section and the accessory |
| approval | `chat_approval_card.glimmer.go` | `.approval` > `.summary`, `.approve`, `.deny`; `.detail` (plain host, hidden until a Detail arrives); `.accessory` | `Space(1)` between summary and buttons, `Space(1)` to the detail, `Space(1)` to the accessory |
| notice (system) | `chat_notice_card.glimmer.go` | `.notice` (wrapping, centred, subdued, selectable); `.accessory` | `Space(1)` notice-to-accessory gap |

Behaviour, all by visibility rather than by adding and removing children:

- The **message card** serves both roles; `sync` sets which it is. The bubble
  is a real `Container`: its fill is `FillIncoming` / `FillOutgoing` when set,
  else the variant's derived token (Flat paints the plain Surface), and its
  shape is Soft. `SetVariant` re-resolves every bubble's fill.
- The **tool card** shows exactly one of the chip (no `Detail`) and the
  accordion (a `Detail`). The accordion starts collapsed, keeps its expanded
  state across syncs while a `Detail` is present, and collapses when the
  `Detail` goes. Its message view (it holds an editor) is mounted the first
  time a `Detail` arrives, not in `Build()`.
- The **approval card** hides its buttons once decided (the verdict shows in
  the summary) and hides whole when approved: zero height, no row gap, no
  accessory. An approved source-fed row whose `Meta["outcome"]` is not blank
  stays visible with its buttons hidden and the outcome as its label instead.
- Folding a thinking or tool section reflows the cards below it: the Chat
  subscribes to each card's fold once, at insert, and re-lays the container
  (a Container does not re-lay itself when a child's size changes).
- Following the newest message is the container's follow-end mode (see the
  [Container page](../../containers/container/index.md#follow-end)): a new
  message or streamed text keeps the view at the end while the user is there,
  scrolling up releases it, scrolling back re-engages it, and `Clear` returns
  to the end with it engaged. `Measure` reports content height and the offered
  width.

**The one piece of hand layout** is `chatBubbleRow` (`chat_card.go`), the
`.row` inside the message card: the bubble hugs its text, a user bubble capped
at `ChatBubbleMaxWidthPct` and right-aligned, an assistant bubble up to the
whole row and left-aligned, with its height measured at the width it is laid
out at (the invariant on `bubbleSize`, the fix for answers scrolling inside
their bubble). It is the only `Measure`/`Layout` override in the cards.

Every card implements `core.Previewable` with one sample (a short answer, a
reasoning line, a tool line with a status, a pending approval, a notice), so a
card opened in the designer is not empty; `Preview` is idempotent and a no-op
on a card that already shows a message. `Chat` itself is `core.Previewable`
too: `Preview` seeds an empty Chat with a short user / assistant / user exchange
and a placeholder, and is a no-op once the Chat holds messages or is bound to a
source.

**invariant:** width is asymmetric. User bubbles hug their text, are
right-aligned and capped at `Tokens.ChatBubbleMaxWidthPct` of the row.
Assistant answers and Thinking sections take the whole row width (an
assistant bubble still hugs short content when its view does).

## Roles

One `ChatMessage` per row (`Role`, `Text`, `Detail`, `Meta`, `Attachments`):

- `ChatRoleUser` — right-aligned bubble (`FillOutgoing`, default
  SurfaceHigh). `ChatRoleAssistant` — left-aligned bubble (`FillIncoming`,
  default SurfaceHighest). The two speakers separate by elevation, not hue.
- `ChatRoleThinking` — collapsible "Thinking" Accordion above the answer it
  produced. Starts expanded so reasoning reads as it streams; folds away
  after. Plain subdued body (no markdown pass per batch).
- `ChatRoleTool` — compact chip (`firstLine(Text)`, build icon) when
  `Detail` is empty (not clickable — no dead controls). With non-empty
  `Detail` (markdown) the row is a compact Accordion whose head is the
  tool line and whose body is the Detail; starts collapsed, toggling on
  head click. `Meta["status"]`, when present, appends a suffix to the head
  (`"ran tests (done)"`).
- `ChatRoleApproval` — proposal summary with Approve / Deny buttons while
  pending; hidden once approved, a `Denied:` line once denied.
- `ChatRoleSystem` — subdued centered notice (errors, `"Stopped."`).

`Meta` carries small host key/values (`status`, `decision`,
`proposal`).

## Writing messages

- Imperative: `AppendMessage(role, text, attachments...)` returns a stable
  index (static mode); `SetMessageText(i, text)` streams growing prefixes;
  `SetMessage(i, m)` replaces text, detail and meta together (what a
  source-driven `ChangeUpdate` of a tool row needs). `Clear()` empties,
  cancels any in-flight turn, denies pending approvals, resets retry history.
- `Messages()` snapshots the transcript (Meta maps cloned).

## Source mode

`SetSource(ChatSource)` pages a shared log in and subscribes to its Changes:
inserts land mid-transcript, reloads re-page. `ChatSliceSource` is the
shipped in-memory log (synchronous Page; `Append` / `Insert` / `SetText` /
`SetAll` / `Clear` publish Changes). Identity is `ChatMessage.ID` — consumers
track IDs, not indices. `ChangeRemove` is ignored by design; removal goes
through `ChangeReload`. Pass nil to detach (transcript keeps its contents).

## Data states

While the first answer from a bound source is outstanding, the transcript
shows skeleton message rows in the `Skeleton` tone and motion. A failed
fetch shows the shared error line ("Could not load data.") with a
"Try again" button in the transcript slot; the button's hover text is the
error, and clicking it asks the source again. A failure never shows the
empty transcript. A reload keeps the held messages painted until the new
answer arrives.

## Service mode

A submission takes exactly one backend path: explicit `SetService`
(`ChatService.Respond` with accumulated `ChatChunk` prefixes, marshalled to
the UI goroutine via `Update`), else a `Send` publication the host fulfills
(streaming back via `AppendMessage` / `SetMessageText` or a bound source). Service mode echoes the user turn
itself (carrying the composer's dropdown snapshot in `ChatRequest.Context`);
Send-publish mode leaves the echo to the subscriber. Failures record
one system line and clear busy. `Stop()` cancels the in-flight turn's
context (keeping the transcript plus one `"Stopped."` line); a service that
returns `context.Canceled` after a stop ends the turn without a failure
line. `RetryLast()` replays the last submission.

There is no fixed bound on a turn's total length: the turn's context is
cancelled when no chunk has arrived for five minutes (the idle cap), and
`Clear()` still cancels the turn outright. The idle clock does not run
while an approval requested through `AwaitApproval` is waiting for the
person — a turn blocked on a verdict never times out from under it.

A service whose loop only talks sinks `Text` / `Thinking` (accumulated
prefixes, as before). A service whose loop also calls tools sinks `Rows`
instead: the whole turn so far, in order — assistant text, thinking, tool
and system rows, each with a stable service-chosen `ID`. A chunk carrying
`Rows` ignores `Text` and `Thinking`. The widget keeps the turn's rows in
step: a new ID is appended after the turn's previous rows, a known ID is
updated in place (`Text`, `Detail`, `Meta`), a row the service no longer
lists is left as it is, and order within the turn follows `Rows`. Chunks
are accumulated state — sinking the same chunk twice changes nothing.

## Approvals

Two feeds, one card. `AwaitApproval(ctx, proposal)` (called off the
UI goroutine from `Respond`) appends the row and blocks until Approve / Deny
/ context end; first decision wins. An approval is silent: the card hides
and takes no height or gap (the tool chip that follows is the record), while
`Messages()[i].Text` keeps the `Approved: <summary>` string. A denial renders
inline as a `Denied: <summary>` line (`Denied (cancelled): ...` when the
context ended first). A
`ChatRoleApproval` message arriving through a bound source instead renders
the same buttons while `Meta["decision"]` is empty; once set,
`allow`/`approve`/`approved`/`true`/`yes` hide the card (the message text stays
as the host sent it) and any other non-empty value renders `Denied: <text>`. Clicks publish through
`SubscribeApprovalDecided(fn func(messageID string, allow bool))` and decide
nothing locally — the host's source update flips the row, so the transcript
stays the single record. Hosts using `AwaitApproval` are unaffected (those
rows resolve through the approvals map and never publish here).

### Detail and outcome

The card's `.detail` host draws the proposal's Detail while it is pending: a
`ChatToolProposal.Detail` on an `AwaitApproval` row, or a `ChatMessage.Detail`
on a source-fed one. It mounts one message view the first time a non-empty
Detail arrives (`newChatMessageView`, never in `Build()` — each view holds an
editor), re-sources that view on later changes, and hides again when the
Detail goes. A denied card hides it; a hidden (approved) card hides it with
the rest.

An approved source-fed row may stay visible instead of hiding: when
`Meta["outcome"]` is not blank, the buttons hide, `.detail` stays as it is,
and the summary label shows the outcome text (`"Saving…"`, then
`"Confirmed."`). A later sync with a different non-blank outcome updates that
label — the one case where a decided card's text changes. With a blank or
absent `Meta["outcome"]` the behaviour is as above, `AwaitApproval` rows
included.

## Composer menu and stop

`SetPlusMenu` / `AppendPlusMenuItem` hang workflow actions off the leading
`+` button (empty hides the affordance). Send is send-only. The bar's
trailing slot shows exactly one control: Send while idle; while busy, Stop
takes Send's place when a stop handler exists (a `SubscribeStop` subscriber
or an in-flight service turn), and an indeterminate spinner shows only when
nothing can stop the turn. The others are hidden, never disabled (no dead
controls); all three are the same square, so nothing moves. Clicking Stop
calls `Stop()`, which cancels the service turn and publishes to the stop
subscribers. While a stoppable turn runs nothing in the composer animates
(Stop replaced the spinner by the owner's choice). A Compact button sits
left of the slot only while idle with a compact handler
(`SubscribeCompactRequest`; `RequestCompact` publishes programmatically) and
hides for the turn's duration. `SubscribeSend` / `SubscribeStop` return
unsubscribe handles. Up/Down on an empty composer recalls past sends (capped
at 50). `SetDropdowns` puts borderless pickers (Bare, small combos: text and
a chevron) in the bar after the + button; each submission carries the live
values in `ChatSubmission.Context`.

## Model picker

`SetModels([]ChatModel)` installs one model picker as the first control in
`.composer.options`, before any `SetDropdowns` picker. A `ChatModel` carries
an `ID` (what is sent), a `Label` (shown; empty shows the ID), a `Group`
(heading the entry sits under; empty means no heading), `Efforts` (reasoning
effort levels in display order, lowest first; empty means none) and
`DefaultEffort`. The picker is a searchable (by label) borderless combo
with no sorting: entries sit under their group headings in first-appearance
order, list order kept inside a group. `SetModels` keeps the current choice
when its model is still listed, otherwise the first model becomes the
choice; empty hides the picker. `Models()` returns a copy of the list;
`SetModelChoice(modelID, effort)` selects without publishing (unknown ids
are ignored, bad efforts are re-resolved by the rule below); `ModelChoice()`
returns the current pair, both empty when no models are set.
`SubscribeModelChanged` fires after the person picks a model or an effort.

Directly after the picker sits a small muted effort label showing the
chosen effort, first letter upper case (`xhigh` reads `XHigh`), hidden when
the chosen model has no effort levels. Open, the list pins a row at the
bottom with one segmented group, one button per effort level of the model
the keyboard cursor or the selection is on; picking an effort does not
close the list, and the row is absent when that model has no levels.

When the model changes, the effort is re-resolved: keep the current effort
if the new model lists it, else the model's `DefaultEffort`, else its first
level, else empty. Submissions carry the choice as `ChatContextModel`
(`"model"`) and `ChatContextEffort` (`"effort"`) in `ChatSubmission.Context`;
the effort key is left out when the effort is empty. A `SetDropdowns`
dropdown whose ID is `model` or `effort` is refused (left out) while
models are set, so the two never collide.

When nothing is connected — no service bound and no `Send` subscriber —
pressing Send keeps the typed text and staged attachments, records nothing
for Up/Down recall, and shows one `ChatRoleSystem` row reading `No AI is
connected.` (not repeated while it is already the last message). Local `/`
actions still run as before.

Staged attachments (`Attach`, or an image pasted into the input) show as
removable chips inside the box above the input, in a wrapping row: left to
right `Space(1)` apart, a new row `Space(1)` below when the row is full. A
name longer than the strip is held to the strip's width on a row of its own.
A sent message's chips wrap the same way in its bubble, without the delete
affordance.

## Slash-command autocomplete

`SetCompletionItems` installs the consumer's slash rows; `SetCompletionSupplier`
installs the one-shot loader the composer calls when `/` is typed with no
consumer rows yet (the supplier refills through `SetCompletionItems` on the UI
goroutine). `SetActions(reg)` lists the application's local actions in the
same popup (nil detaches): each row names the action id, shows its parameter
names in order (optional ones in square brackets) as the usage, and carries
its label as the detail. Action rows list first, consumer rows after; a
same-named action wins. The list resolves from the chat widget itself and
rebuilds when the registry reports a change, so a chat inside a sealed scope
sees only that scope's actions. The supplier still runs once on the first `/`
for the consumer's items. The popup is the shared `inputs.Completer` on the
composer input with trigger `/` (see the Completer section of
[../menu/index.md](../menu/index.md)); Chat keeps only the trigger rune and
the default `/name ` commit text. A trailing `/word` opens the anchored
Menu "Complete" popup, which flips above the input when there is no room
below. Chat routes the keys through `Completer.HandleKey`: Up/Down step,
Enter/Tab commit, Esc dismisses; send and `Clear()` close it.

Sending `/id args` for a listed action runs it locally instead of the
service or `Send`: the typed line echoes as a user row, the rest parses with
`action.ParseArgs`, a parse error records the error with the usage and runs
nothing, and the run records `Result.Message` (or the error text) as a system
row. The busy state is never set and neither the service nor `Send` fires. A
`/word` naming no available action falls through down the existing path, so a
server-side command still reaches the consumer. See [actions](../../../actions.md)
for declaration, scopes, resolution and `ParseArgs`.

## Other trigger popups

`AddCompleter(trigger)` adds another popup to the composer input — a `#` page
search, an `@` mention — and returns its `inputs.Completer` (see the Completer
section of [../menu/index.md](../menu/index.md)). The host owns that popup: its
rows, supplier, query, word rule and what a pick commits, all set on the
returned value. A commit function may return `""`, which removes the trigger
word, and act on the pick itself, for example to navigate. Chat routes the
composer's keys to the slash popup first, then to each added one in the order
added, stopping at the first that consumes the key, and send and `Clear()`
close them all. `/` stays the Chat's own: adding it, or a trigger already
added, panics.

## Accessories

A host can place its own widgets in three spots. Chat lays them out but
never owns them: the host builds, caches and updates them.

- **Composer accessory (the drawer).** `SetComposerAccessory(w)` docks `w`
  between the transcript and the composer, outside the scroll, so it stays
  in view. `w` is the only child of the drawer's panel: a Filled, Soft panel
  with `Space(1)` padding, inset `Space(3)` from the composer's sides by its
  wrapper so it reads a little narrower than the box, its bottom edge flush
  on the box's top edge. It takes its measured height, capped at half the
  space above the composer; past the cap the panel scrolls.
  A widget hidden with `SetVisible(false)` takes no space, so hide it
  rather than detach it when it has nothing to show.
- **Composer bar accessory.** `SetComposerBarAccessory(w)` mounts `w` inside
  the composer bar, between the spacer and Compact, at its own measured width
  centred on the bar's cross axis — a context-usage meter or a microphone
  button. The slot does not stretch, and it never makes the bar taller: a
  widget taller than the bar is laid out at the bar's height. It shows only
  while a visible widget is mounted, so hide `w` with `SetVisible(false)`
  rather than detaching it; `nil` clears it.
- **Row accessories.** `SetRowAccessories(p)` installs a
  `ChatRowAccessories` provider. Chat asks `p.AccessoryFor(message)` when a
  row is built, when its message changes, and on
  `RefreshRowAccessories()`. A widget comes back beneath that row's
  content, in the card's `.accessory` slot: on the right for a user row,
  centred under a system notice, on the left otherwise, at its own measured
  width. Return the same widget again to keep it, and `nil` for none. The
  slot shows only while a visible widget is mounted in it, so call
  `RefreshRowAccessories()` when the host's own data changes an accessory —
  or hides or shows it — without changing the message. A hidden (approved)
  approval card shows no accessory.

The host decides what an accessory means. A message's `Meta` is the usual
place for the key that says a row has one.

**Use when:** a conversational transcript with a send composer.

## Links

A message body is a read-only editor, so inline links follow the same
signal the editor publishes. `Chat.SubscribeLinkActivated(fn)` registers
`fn(messageID string, target core.LinkTarget)` and returns an unsubscribe
handle; it fires whenever a link is followed in any message body, tagged
with that row's message ID. Chat opens nothing itself, so with no
subscriber it does nothing with a followed link. In-document anchors (`#section`) are
resolved by the view (scroll to the heading) and never reach this signal;
app URLs (`#/…`) and every other target are classified and published.
The host resolves the target: external targets (well-known web schemes)
go to `browser.OpenURL`, everything else (internal slugs, custom schemes,
app URLs) to the host's own navigation.

## Variants

- [Bubbles](bubbles.md) - default look, distinct incoming and outgoing bubbles.
- [Flat](flat.md) - terminal-style transcript, both fills on the plain surface.
