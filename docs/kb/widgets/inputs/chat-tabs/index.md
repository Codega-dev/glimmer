# ChatTabs

Part of `inputs` — package overview: [../index.md](../index.md).

Tabbed workspace of independent chat sessions: a closable `TabView` whose
every tab is one `Chat`, with a dismissible error `Notice` banner (a
one-row `NotificationList` Stack) pinned above
that tab's transcript and a trailing `+` affordance for new sessions.
`NewChatTabs(id)`. Like `Chat`, it holds state and renders only — it never
speaks the network.

## Sessions

`NewSession(title)` adds a tab and returns its `Chat` (`""` auto-names
`"Chat <n>"`); the `+` affordance creates sessions through the same path, so
one `SubscribeNewSession` handler wires `Send` for every tab. The new tab
becomes active. `Session(i)` / `Active()` / `Count()` read the workspace;
`Select(i)` activates a tab; closing a tab drops its session.

`SetSessionTitle(c, title)` renames a session's tab (empty titles ignored —
tabs are never left untitled); `SessionTitle(c)` reports it (`""` for a chat
that is not one of this workspace's sessions). Hosts tracking server-side
sessions (e.g. one `Chat` ticket per tab) mirror the ticket title through
these after each thread reload.

## Bodies

A tab's body is the built-in bare `Chat` by default. `SetSessionFactory(fn)`
lets an application show a larger widget that contains the `Chat` instead:
`fn` is called with the new session's id and returns the body shown under
the error banner plus the `Chat` inside it that `Session`, `Active`,
`ShowError` and the other methods identify the tab by (a nil `chat` panics).
`SessionBody(c)` returns the tab body for `c`; `Sessions()` lists the chats
in tab order. A nil factory restores the built-in bare `Chat`.

## Keys

`SetSessionKey(c, key)` / `SessionKey(c)` store the consumer's identity for a
tab (a stored session's id; empty by default). `OpenSession(key, title)`
selects the tab whose key matches and returns its chat and true, otherwise it
creates a tab through `NewSession(title)`, sets its key, and returns its chat
and false. `CloseSession(c)` closes `c`'s tab through the same path as the
tab's own close button.

## Closing

`SetCloseConfirm(fn)` lets the host ask before a tab's own close button
closes it: `fn(c *Chat, proceed func())` receives that tab's chat and a
callback. While `fn` is set, clicking a tab's close button does not close the
tab — the host calls `proceed()` at once or later (e.g. from a dialog) to
close it through the same path as before, or never calls it to keep the tab.
`proceed` closes at most once and does nothing when that session is already
closed. `CloseSession(c)` never asks. `SetCloseConfirm(nil)` restores immediate
closing. `ChatTabs` shows no dialog of its own.

## Signals

`TitleLimit` is the most characters of a title that a tab shows, "…" included; zero, the default,
cuts none. `SessionTitle` always gives the whole title.

`SubscribeSessionClosed` publishes one `ChatTabsClosed` (chat, key, body) per
closed tab, after the tab is removed. `SubscribeActiveChanged` publishes the
new active chat (nil when no tab is left) when the selected tab changes.
`SubscribeRenameRequested` publishes a tab's chat when the person
double-clicks that tab's header. `SubscribeNewSession` still delivers every
new session's chat.

## History

`SetHistoryMenu(items)` installs the strip-end history menu (the `TabView`
strip menu with the history glyph and "Recent chats" tooltip); an empty list
hides it. `HistoryMenu()` returns its current items.

## Answers in the background

A tab that is not in front carries a dot on its corner: a quiet one while its
session answers (`Chat.Busy`), and one in the attention colour from the end of
the answer until the tab is in front. The host does nothing for it, and there is no
switch: nothing else says that a chat out of sight has answered.

## Errors

`ShowError(c, msg)` raises the tab's error banner for that session;
`ClearError(c)` (or the banner's own dismiss) drops it and the transcript
reclaims the space. Errors live on the tab, not in a global snackbar: a
failure in one session stays with that session until read. Both are no-ops
for unknown sessions.

**Use when:** several independent chat sessions share one workspace.

## Variants

- [Default](default.md) - composes Chat instances; no own look.

## Where the spacing lives

Each tab's body is `chatSession`, declared in `inputs/chat_session.glimmer.go`:
a vertical stack with a `Space(2)` gap holding the error banner (hidden until
`ShowError`) and the `Chat`. A hidden banner takes neither space nor gap. The
Chat's own gaps, composer included, are all in `chat.glimmer.go` (see
[../chat/index.md](../chat/index.md)).

`ChatTabs` is `core.Previewable`: `Preview` adds one session ("Chat 1") with a
short sample exchange, and is a no-op once any session exists.
