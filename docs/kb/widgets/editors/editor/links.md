# Editor — Links

Link editing on the editor document model. The link dialog, toolbar command and
typed-link suggestions all call what this page describes.

## The link model

A link is a stretch of leaves carrying the string attrs `linkURL` and
`linkTitle`. Only text runs and inline raw-HTML leaves (`EmbedNode` with
`Kind() == "raw"`) can belong to a link. The span rule, shared by the writer's
`linkStretch` and by `LinkSpanAt`, is the maximal stretch of consecutive
linkable leaves with the same non-empty `linkURL` and the same `linkTitle`;
empty text runs inside the stretch do not split it, and the stretch starts and
ends on a leaf that actually carries the `linkURL`. Every reader treats
`linkURL == ""` as no link.

`linkURL` is the destination as the source spells it, and so is `Target` below.
What a click, a card, a cell's menu or paper opens, and what
`SubscribeLinkActivated` hears, is the address that spelling names: escapes and
character references read, so `a\_b?c=1&amp;d=2` opens `a_b?c=1&d=2`. In an
autolink (`<https://…/x\_y>`) a backslash is a backslash.

`LinkSpanAt(p)` returns the `LinkSpan` around `p`'s leaf — its target, title,
plain text (text runs plus each raw leaf's payload) and leaf range — or false
when that leaf has no non-empty `linkURL`.

`CanLink(r)` is true exactly when the editor is editable, `r.Anchor` and
`r.Focus` name leaves with the same parent, every leaf from the earlier to the
later of the two in that parent's child order is a text run or a raw-HTML leaf,
and none of them has the bool mark `code` true (for a collapsed range, the
caret leaf). A selected table, image, checkbox or fence embed, a range across
two blocks, a range holding an image, a caret in inline code and any range in a
read-only editor are all refused.

`SetLink(r, text, target)` returns false and changes nothing when `CanLink(r)`
is false. Otherwise it trims `target` and percent-encodes each space as `%20`,
`(` as `%28`, `)` as `%29`, `<` as `%3C` and `>` as `%3E`, because the
canonical writer writes the destination bare. Then exactly one case applies:

- **Empty target:** when `LinkSpanAt(r.Focus)` finds a span, it behaves as
  `Unlink(r.Focus)`; otherwise it returns false.
- **Collapsed caret inside a span (edit):** the working range is the span, the
  old text is the span's text and the title kept is the span's title. Autolink
  rule: when `text` equals the old text and that is the address `span.Target`
  names, with or without its `mailto:`, the new text becomes the new target
  with a leading `mailto:` removed, so `<https://a.test>` retargeted to
  `https://b.test` stays `<https://b.test>` and `<x@a.test>` retargeted to
  `mailto:y@b.test` becomes `<y@b.test>`.
- **Collapsed caret outside any span (insert):** insert a new `TextRunNode` at
  the caret, splitting the text caret leaf when the caret is inside it. Its
  text is `text`, or the target with a leading `mailto:` removed when `text` is
  empty. Its attrs are the caret leaf's `bold`, `italic`, `strike` and
  `underline` when true, plus `linkURL`.
- **Non-collapsed range:** the working range is `r` in document order, the old
  text is its plain text (selected runes of text runs plus raw leaves' data),
  and the title kept is the leaves' shared `linkTitle` when every leaf in the
  range has the same non-empty `linkURL` and the same non-empty `linkTitle`,
  else empty.

For an edit or a non-collapsed range, empty `text` means the old text, so a
link never ends up with no text. The leaves are split at the two range ends the
way `ApplyMark` splits, keeping every attr. When the new text equals the old
text, `linkURL` is set to the target and `linkTitle` to the kept title on every
leaf of the working range with `OpSetAttr`. When the text differs, the working
range's leaves are removed and one `TextRunNode` is inserted carrying the first
text run's true `bold`/`italic`/`strike`/`underline` attrs, `linkURL`, and
`linkTitle` when the kept title is non-empty. Leaves outside the range keep
their old link, so selecting part of an existing link retargets only that
part. The selection ends collapsed after the linked text, and `SetLink`
returns true.

`Unlink(p)` returns false on a read-only editor or when `LinkSpanAt(p)` finds
nothing. Otherwise it sets `linkURL` and `linkTitle` to `""` with `OpSetAttr`
on every leaf of the span, keeping text and marks, and returns true.

Each of `SetLink` and `Unlink` runs inside one `beginUndoGroup`/`endUndoGroup`,
so one `Undo` reverses the whole gesture as a single step.

## Suggestions while typing

When the caret sits at the end of a typed markdown link prefix `[text](query`
in a plain text run — no `code` mark and no existing `linkURL` — and the
flavor's `Links` is non-nil, `MarkdownFlavor` asks that `LinkSource` for
suggestions as the user types. An empty query right after `](` is a valid
trigger: the popup opens immediately, with no two-rune minimum and no
identifier completion on markdown text (`hello wor` suggests nothing). The
editor passes the destination typed so far and a limit of 20;
`SuggestLinks` returns at most that many entries, in show order, as
`LinkSuggestion{Target, Title}` — `Target` is the popup label and insert
text, `Title` its detail. The source runs on the UI goroutine and answers
synchronously from memory the host already holds.

Accepting an entry replaces the typed query with the target and then turns
the literal `[text](target` into a linked run `text` with `linkURL` set to the
target, so the writer emits `[text](target)`. The deletion, insertion and
`SetLink` happen in one `beginUndoGroup`/`endUndoGroup`, so a single `Undo`
returns to the literal `[text](` prefix. Table cells get no suggestions
because a cell is edited in the grid's own cell editor, which has no
completion; inline code and text already inside a link get none either.

## Link dialog

`Editor.OpenLinkDialog()` opens the link dialog on the current selection and
returns true; it returns false and opens nothing when `CanLink(Selection)`
refuses the range (a table, image or checkbox embed selected, a range across
blocks, a caret in inline code, a read-only editor) or the editor has no
laid-out size yet. The dialog is a screen-level modal (`LinkDialog`, built on
`dialogs.Dialog`), kept on the editor's unexported `linkDialog` field until it
closes. It always edits exactly the range it was opened for: later caret
movement in the editor beneath it does not retarget it.

Its fields are `Text` (`TextInput`) and `Link to` (a free-solo `ComboBox`),
above a hidden `Notice` and beside the buttons `Remove`, `Open`, `Cancel` and
`Apply`. `Link to` has focus when it opens. What it opens with depends on the
selection:

- **Caret inside a link** (`LinkSpanAt` finds a span): the fields hold the
  span's text and target, the title is *Edit link*, and Remove and Open show.
- **Caret outside any link**: both fields are empty, the title is *Insert
  link*, Remove and Open hide, and Apply stays disabled until `Link to` holds
  more than spaces (an empty target there would be a no-op insert).
- **Non-collapsed range**: the text field holds the range's plain text and the
  target holds the shared `linkURL` when every leaf in the range has the same
  one, else "". The title is *Edit link* when that target is non-empty, else
  *Insert link*; Remove and Open show only with a non-empty target.

The target is the text `Link to` shows, without spaces around it, whether it was
typed or picked: an address that is no suggestion needs no Enter first. Enter in
either field is Apply, except on a suggestion the arrow keys went to, which it
picks. Apply calls `SetLink(range, text, target)` and closes; in an *Edit link*
an empty target therefore applies as Remove, because that is `SetLink`'s rule.
Remove calls `Unlink(range.Focus)` and closes. Open closes the dialog and
follows the target the link had when the dialog opened, not the field's text.
Cancel, Escape and a click on the scrim close it with no change.

When the flavor's link source also implements `LinkChecker`, the notice shows
`CheckLink(target)` on open and after every change of the text in `Link to`, a
key included, and hides when it returns "". A source that has to ask elsewhere
waits for a pause itself. A broken target is a warning only: it never disables
Apply, since a host may deliberately save a link whose page does not exist yet
and flag it later.

The target field's suggestions come from the same `LinkSource` the typing
completion uses: each typed query asks `SuggestLinks(filter, n)` with n the
dropdown's page size capped at 50. The list opens above the field, so the
buttons stay in reach while it shows. The adapter's `Changes` publisher never
fires because the host answers from memory.

## Opening the dialog

Two entries open the dialog, both bound to `OpenLinkDialog` on the current
selection: the **Ctrl+K** chord (`MarkdownFlavor`'s Keymap, Ctrl only — Cmd+K
follows when the Mac-keys Epic lands its Ctrl-or-Cmd modifier) and the
markdown toolbar's **Link** button, an insert-group action sitting between
Image and Table. Ctrl+K is always consumed — the event's `Handled` is set
even when the dialog refuses — so K never types a character into the
document.

The toolbar button greys out exactly when `CanLink(Selection)` refuses the
range: a table, image, checkbox or fence embed selected, a range across two
blocks, a range holding an image, a caret in inline code, or a read-only
editor. Ctrl+K on such a range does nothing but consume the key.

Ctrl+click on an existing link while editing still follows it; opening the
dialog and Ctrl+click are independent gestures.
