# Undo

Every state change a user can make, the user can unmake. glimmer puts the
timeline in one place — `undo.History`, a single linear undo/redo stack a
consumer binds to whatever state it owns — and gives each kind of state a
small contract to implement. Widgets opt in; they don't reimplement the
stack.

This page covers the framework: the `Op` contract, the single-author
`History`, the per-author `EditorHistory` for collaborative editing, and
how widget-local histories compose with page-level ones. App-level
timelines built on top of this — designer document snapshots, a theme
editor's token stack — live in the consumer and are documented there; a host
designer's canvas policy is written up separately in the host's own docs.

## The Op contract

A consumer describes each mutation as an `Op` with three methods:
`Apply` performs it, `Inverse` captures what would reverse it, and
`Label` names it for status and menu display. The load-bearing rule is
ordering: **`Inverse` is always captured before `Apply` runs**, so the
inverse sees the pre-mutation state. `History.Apply`, `History.Undo`,
and `History.Redo` all capture-then-apply without exception — an `Op`
whose `Inverse` reads post-state will silently corrupt the timeline.

## The single-author History

`History` is bound to one state value at construction (`undo.New(state)`,
whatever the consumer's ops expect) and caps both stacks at 200 entries,
evicting the oldest. Three behaviors callers rely on:

- **A fresh edit clears redo.** `Apply` outside a `Redo` drops the redo
  stack — once the user branches, prior redos are unreachable. `Redo`
  sets its guard only while the replayed op's own `Apply` runs, so a push
  that op makes itself keeps the stack, but a fresh edit made by a change
  subscriber after the replay still clears it.
- **Redo is inverse-of-inverse.** `Undo` applies the popped inverse and
  pushes its own inverse onto the redo stack, so redo replays the
  original op rather than storing it. Ops only ever need to describe one
  direction correctly.
- **Nil-safe.** Every method tolerates a nil receiver (`Apply` no-ops,
  `Can*` and `Undo`/`Redo` report false), so widgets not yet enrolled in
  a timeline still execute mutations safely.

Two entry points cover two retrofit shapes: `Apply` for mutations routed
through the history, `Push` for recording the inverse of a mutation some
other primitive already performed. `SubscribeChanged` lets hosts refresh
menu enable/disable state; `Clear` empties both stacks when the underlying
state is swapped out (a file open into the same widget); `ReplaceTop`
lets coalescers (a typing run) fold a keystroke into the prior entry
rather than pushing per key; `PeekUndo` exposes the pending step's label
without popping.

## The per-author EditorHistory

Snapshot history doesn't compose under collaboration — restoring a whole
document would clobber a peer's concurrent edits. The `editors` package
therefore keeps its own `EditorHistory`: per-author stacks of inverse
*groups*, where one group is one Ctrl+Z unit (a keystroke, or a whole
paste via `PushGroup`). Typing-run coalescing stops at boundaries
(`PushBreak`), redo clears per author on a fresh edit, and undo emits the
inverse through the `OpLog` so peers replay it. Depth is per author so a
high-volume typist can't evict a quiet collaborator's history.

### Undo beside other people

With a `MergeOpLog` as the document's log, others keep writing between an edit
and its undo. Each inverse remembers what had been seen when it was captured,
and is put in terms of the document as it stands when it is used:

- **Undo takes back your own characters, wherever they are now.** What others
  typed ahead of them, among them or behind them stays.
- **A node that comes back is the same node.** Linking or marking a word replaces
  its run, and undoing that brings the first run back under its own id, with what
  others typed in it meanwhile. It can be edited and removed again.
- **A removal by somebody else holds.** Undoing yours does not bring a node back
  that a peer has removed as well without knowing.
- **An undo that would lose or double text does nothing.** That is so when a peer
  has written in what the undo would take out, or has moved it. The step is
  dropped, `Editor.SubscribeUndoRefused` tells the host, which should tell the
  person, and the next Ctrl+Z goes on to the one before.
- **A save is nothing to undo.** Steps made before it work as they did.
- **Alone, a shared document undoes like any other**, step for step.
- **The caret stays with its text** while peers write ahead of it.

Replicas agree because each works out the document from the same ops in the same
order, `(LTS, Author)`, whatever order they came in; `MergeOpLog` describes how.
All of them must run the same version of glimmer: the wire format says what was
done, not what comes of it. `editors.EngineVersion` is the number to put in the name
of the channel, so that others never meet.

### Carrying the ops

What a host's transport has to do, and what the log does for it:

- **Order and gaps.** Ops may come in any order and twice. One whose sender had seen
  something that is missing here waits (`Pending`), so ask for what is missing:
  send `VersionVector()`, and answer another's with `Missing(vv)`.
- **Many at once** go in with one `Converge(ops)`, which works the document out once.
- **Joining.** Someone who opens a document others have edited has another
  `Origin()`, and ops do not pass between the two. They take `DocSnapshot()` of
  one who is there with `AdoptSnapshot`: the document as it was opened and all ops
  since. What they had written themselves the host brings in with `ApplyIncoming`;
  `SourceAt(vv)` is the text both had, to merge from.
- **One writer, one author.** Two windows of one person are two writers: give each an
  id of its own with `MergeOpLog.SetReplica`, and the editor's `Author` stays the
  person. A window that takes over another document needs a new id for it.
- **Saves** change nothing here. `BeginNewEpoch` only counts them. The log
  keeps every op until the document is closed.
- **Ops that make no sense** do nothing, on every replica alike.

### What beats what

Two people at the same place: their texts stand side by side, the earlier stamp first. A
deletion takes what others type into the deleted text at the same time, not what they
type beside it. A paragraph that somebody joins to one that somebody else removes
stays. Marks do not touch the text: a run is split and gets an attribute, so typing
in it goes on.

One case can still put words in another order than they were made in, the same on
all replicas, or in rare cases lose or double some: several people convert the same
paragraphs to a list, a quote or code at the same moment that others split or join them.

### Metadata ops

A document's front matter (the YAML block at the top of a markdown file) is
edited by two ops addressed at the document root: `OpSetMeta` changes one
top-level key, and `OpSetMetaBlock` replaces or removes the whole block (a YAML
view edit, "add settings", "remove settings"). Each carries the exact text to
install, so every replica writes the same bytes, and each captures the prior
segment or block text as its inverse, so Ctrl+Z restores the bytes exactly,
including a removed key (back at its old position) and a removed block.

- **Per-key grouping.** A run of edits to the same key by one author folds into
  one undo step, like a typing run. A removal, an edit to another key, or any
  body edit starts a new step.
- **Collaboration.** Same-key edits are last-writer-wins by `(LTS, Author)`;
  edits to different keys both survive; a block op outranks key ops with a lower
  stamp and is outranked by those with a higher one. Undo is an ordinary op, so
  peers replay it.
- **Unknown ops** fail to decode with `ErrUnknownOpType`, so a transport sees the
  loss instead of silently dropping the edit.
- **Events.** `Editor.SubscribeMetaChanged` fires once per change (local,
  remote, undo, redo) and on `Reload` and `SetSource`.

### Grouped edits

A gesture made of several ops is one undo entry. `Editor.RemoveLinks` is an
example: it sets `linkURL` and `linkTitle` to empty on every matching run, and
rewrites each affected table's grid, under one group, so one Ctrl+Z restores
every link.

## Widget-local histories and bubbling

Small interactive widgets keep their own `History` over the same
framework: a text field pushes per edit with typing coalescing, a slider
or color wheel pushes one entry per drag bracket. Programmatic setters
(`SetText`, `SetValue`, `SetColor`) deliberately bypass the stack — only
user gestures are undoable. When a local stack is empty, the widget's
key binding declines and the key bubbles up the focus chain, so Ctrl+Z
falls through to the page timeline; `BaseWidget.SetHistory` propagates a
page's history down the subtree so descendants find it.

## See also

- [Events and dispatch](events-and-dispatch.md) — how undo/redo chords
  route: the focused widget's keymap first, then the root fallback.
- [The editor](widgets/editors/index.md) — `OpLog`, per-author undo, and
  the toolbar's `CanUndo`-gated buttons.
- [Testing and conformance](testing-and-conformance.md) — the invariant
  gate that keeps every `History` and op honest.
