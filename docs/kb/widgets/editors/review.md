# Saved review state

Comments on text and suggested edits (track changes) are not part of a
document's markdown. `editors.Review` holds both in a form a host stores beside
the text, and puts them back on the tree parsed from that text later, whether or
not the text has changed since.

[Editors](index.md) · [GLFM](../../glfm.md)

## Using it

```go
// Save.
p := ed.SavePoint()                  // p.Source, p.Review
send(p.Source, p.Review, func() { ed.MarkSavedAt(p) })

// Load.
ed.Reload(source)
held := ed.LoadReview(review)        // what found no place, to show the user
```

A host where several people work on one document also needs these:

```go
// Store what changed here, and take the answer into the open editor.
change, any := editors.DiffReview(held, ed.SavePoint().Review, false)
want, lost := editors.RebaseReview(sent, ed.SavePoint().Review, answer)
ed.SyncReview(want)
```

Under those, on plain document trees:

- `ExtractReview(doc, comments, held)` reads the state off a live tree.
- `ApplyReview(doc, review)` puts it on a freshly parsed one. It returns the
  comment store and what it held back.
- `MergeReview(a, b)` folds two copies together.
- `StripReview(doc)` is a copy of the tree with every pending suggestion
  declined, which is what `MarkdownFlavor` writes.
- `EqualContent(a, b)` tells whether two trees save the same markdown once
  suggestions are set aside, so a host can tell a save that only comments or
  suggests from one that edits.

The code uses only the data methods of `Node`; a test keeps it free of the UI.

## The form

```json
{"v":1,
 "comments":[{"id":"c_01","anchor":{"block":"b12+9:…","before":"keep the ","quote":"sample cold","after":" until"},
   "author":"user-id","at":1766650000,"text":"How cold?","open":true,
   "replies":[{"id":"r_01","author":"user-id","at":1766650100,"text":"2 to 8 C"}],"updated":1766650100}],
 "suggestions":[
  {"id":"s_01","kind":"ins","anchor":{"block":"b12+27:…","before":"until ","after":"testing"},"text":"the day of ","by":"user-id","at":1766650200,"updated":1766650200},
  {"id":"s_02","kind":"del","anchor":{"block":"b14+6:…","before":"Store ","quote":"upright and ","after":"sealed"},"by":"user-id","at":1766650300,"updated":1766650300}],
 "removed":{"c_00":1766649000}}
```

A version above 1 is refused, because writing it back would drop what was not
understood. These fields appear only when needed:

| Field | On | Meaning |
| --- | --- | --- |
| `runs` | insertion | the text cut into formatted runs: `text`, `marks` (`bold`, `linkURL`, …), `break` for a hard line break. `text` always holds the whole plain text |
| `order` | insertion | place among the insertions at one point, lowest first |
| `new` | insertion | the insertion brings its own paragraph; see below |
| `anchor.in` | thread | the thread is on text inside this pending insertion, and the quotes are of that text |

`anchor.block` is `doc` for a thread on the whole document, and otherwise an
opaque hint. An anchor written by something else may leave it empty and rely on
its quotes. A thread with a hint and no quotes is on the whole block.

Times are the host's to stamp. `SavePoint` writes what the document has, and a
server that knows better replaces `at` and `updated`, and lists in `removed` the
ids that are gone since the copy it holds.

## Anchors

An anchor is quotes of the **stripped text**: the document as saved, pending
insertions absent and pending deletions present. So every anchor is measured
against text that does not depend on the other suggestions, and `ApplyReview`
finds every place before it changes anything; the order of the items does not
matter. White space at the edge of a line is not in that text, since markdown
drops it on reload. An insertion next to such space takes it along: after a
typed "end " a pending "of it" is saved as " of it".

Node ids do not survive a reload, so the block hint names a block by content: a
hash of its text, a hash of everything above it and one of everything below it,
the offset inside it, and what was unique in the document at the time.

An anchor is placed by the first of these that answers, and each needs exactly
one candidate:

1. The block whose text is unchanged. Among repeats of one text, the one with the
   same text all above it or all below it. The offset is checked against the
   quotes, so an unchanged document always gives back exactly what was saved,
   repeated text included.
2. The only block of the document that changed, when the rest is as it was: one
   match of the quotes in it, or of one side's context with the quote.
3. One match of before, quote and after in the whole document: as written, then
   with any run of white space matching any other.
4. One match of the quote with the context on one side, when that is at least 16
   characters long.

Rules 2 to 4 also need the text they match to have been unique when it was saved.
A phrase that stood twice in the document proves nothing by standing there once:
the copy left may be the wrong one.

An anchor that finds no place this way is tried again on the text as its source
spells it, `low\-tide` for `low-tide`: that is what the text was before the editor
showed escapes and character references as what they stand for, so it is what older
anchors quote and count in.

Anything else is an **orphan**. It is never placed by guess and never dropped:
`ApplyReview` returns it, a thread is in the store unattached with its quotes, and
the next save writes it back unchanged.

## What a suggestion can hold

- Text, with the formatting and links of its runs, inserted at a point or deleted
  over a range of one block. One gesture over several blocks is one suggestion
  per block.
- Insertions inside a deleted range, several at one point, and a replacement,
  which is a deletion and an insertion.
- Overlapping deletions by different people, which only a merge can bring
  together. The run is marked for all of them.
- A paragraph that only pending text fills. It is not in the saved markdown, and
  `new` says where it goes: beside which block, how many levels up, and the
  nodes to make, such as a list item. Items made together name the same node by
  its `key`, so three new items make one list. Any of them stands alone if the
  others are declined.

Everything else is edited directly, even with `Suggesting` on, and so is in the
saved text at once: where a paragraph is split or joined, headings, lists and
quotes, hard breaks, tables, and the text of code blocks. A formatting change of
existing text is a suggestion: a deletion of the plain text and an insertion of a
formatted copy, so declining it gives back exactly what was there.

- An image or a hard break inside a deleted range stays, unmarked.
- Deleting your own pending insertion takes it back. Deleting across someone
  else's leaves it for its own decision.
- Turning a paragraph into a code block keeps all its text, pending or not, as
  code.
- An empty list item that a suggestion fills is not saved without it.
- Marks an image or a code block has from a Word file are not suggestions here:
  the content is saved.
- The mark that ties a suggestion to a merge clash is not saved; settle clashes
  before saving (`UnresolvedClashes`).

## Working with suggestions

`SetSuggesting` switches between editing and suggesting, and
`SuggestModeCommand` is the toolbar button for it. A pending insertion is painted
underlined and a deletion struck through, each on a wash of its colour, so they
tell apart without colour too.

![Pending suggestions under the toolbar](../../../shots/editor-suggestions.png)

`Suggestions()` lists them in document order as a person sees them: a deletion
with the insertion beside it by the same person is one entry, a replacement.
`AcceptSuggestion` and `RejectSuggestion` settle entries by their ids in one undo
step, `SuggestionAt` finds the one at the caret, and `NextSuggestion` and
`GoToSuggestion` move to them. An entry with `Lost` set has no place in the text
any more; it can only be rejected. A paragraph or item that only a rejected
suggestion filled goes with it.

`SuggestingNote` says in one sentence what cannot be suggested, for a host to show
while the mode is on.

## Suggesting another version of a text

A host that has worked out a better version of some text (a spelling service, a model,
a search and replace) shows it as suggestions:

```go
from, to := ed.Track(sel.Start(ed.Doc)), ed.Track(sel.End(ed.Doc)) // keep the place
src := ed.SourceIn(sel)
// ... later, on the UI goroutine, with at the range from and to are at now
done := ed.SuggestReplacement(at, better)
```

`SourceIn` is the markdown of a range, and `SuggestReplacement` suggests what turns that
into another version: each stretch of words that differs is a suggestion of its own, and
a new paragraph or list item is one too. It works in Editing mode as well, is one step to
undo, and leaves everything outside the range as it is. What a suggestion cannot hold is
left out and counted in `Skipped`.

`Track` keeps a position with the text around it while the document changes. When only
the place of coming text has to show, `MarkInsertion` draws it, and its `Insert` types
the text there.

## Changes by others while the document is open

`SyncReview` brings an open editor in line with a whole review: marks the review
does not have go, as if declined, marks it has come in, and the threads become the
review's. It is not an edit: `Source()`, the saved baseline, the caret and the undo
steps stay. Undoing a step made before leaves the marks alone.
A place is looked for in the text as it stands and, when typing has changed the
words around it, by way of the saved text.

- `DiffReview(base, mine, anchors)` is what changed between two copies, for
  sending. Leave `anchors` off unless the text goes with it: places are measured in
  the text, so typing changes them.
- `RebaseReview(base, mine, theirs)` does the change from `base` to `mine` again
  on `theirs`. It also returns replies typed to a thread that `theirs` removed.
  A suggestion that undo brought back while its removal was being sent stays, under
  a new id, because a store keeps a removed id removed.
- `ReviewApart` on an editor says the host stores the review by itself. `IsDirty`
  is then about the text alone.
- `ReattachComments` finds threads again after an edit beside their text. A margin
  calls it before it shows a thread as having lost its place.

**invariant:** two editors that hold the same tree hold the same tree after the
same `SyncReview`, node ids included. The nodes a suggestion cuts get ids worked out
from the ids that were there.

## Ids

Every mark carries an id from the moment the edit is made, as an attribute of the
run, so it follows the text through splits, undo, copies of the tree and
collaboration ops. Ids are unique across processes. Typing on in a pending
insertion, and deleting next to your own pending deletion, extend it. A run with no
id, as Word files have, gets one worked out from its content. When one suggestion
ends up in two places, the second is saved under a derived id (`s_01.2`).

A suggestion that was accepted, saved as removed and then brought back by undo is
saved under a derived id as well, because a removed id never comes back.

## Merging

`MergeReview` is commutative, associative and idempotent. An item on one side only
is kept. An id in either `removed` beats any live copy, replies included. An item on
both sides comes from the side with the later `updated`, a thread's `open` flag
with it; a tie goes to the one whose JSON sorts last, which is arbitrary but the
same everywhere. Replies merge by their own ids, and `removed` is the union.

## Peers of another version

Editors of different versions may give the same text other node ids, and then what
one sends means something else to the other. `UnmarshalOp` and `AdoptSnapshot`
refuse bytes of another version with `ErrOtherVersion` and change nothing. The host
stops sharing that document and asks for the older side to be reloaded. It must not
go on as if it had the other's text: taking a save of theirs for the saved baseline
(`MarkSavedAs`) without having their ops would let the next save here undo it.

## Shared editing

`LoadReview` before anything was edited sends peers nothing. Every peer loads the
same text and the same review before going live, and gets the same tree, ids included.

In a shared document (`MergeOpLog`) `SyncReview` writes what it changes as ops, by an
author of its own (the person's id with `~review` behind it) and outside their undo
history. A host still calls it on every peer, for the threads. Who comes later finds
the marks there, and when several do it at once from the same text it counts once.
Text that somebody types in a suggestion while a review words it anew stays.

A peer who opens the document while others are writing cannot follow their ops:
runs a suggestion has cut have ids no file gives. It takes the document of one of them
with its ops instead (`DocSnapshot`, `AdoptSnapshot`), provided both started from the
same saved text (`SavedSource`).
