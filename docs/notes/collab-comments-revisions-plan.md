# Plan — Comments, suggested edits, and concurrent writes

## Context

`glimmer/editors` is a document-tree editor whose mutations already travel as
replicable `Op`s (`op.go`): every op carries `Author()` and a Lamport `LTS()`,
applies through an `OpLog` interface, and inverts for per-author undo
(`EditorHistory`: one undo stack per author, group-structured, depth-capped).
Presence exists in-process (`Awareness`/`AwarenessLog` with a shared registry,
remote cursors painted by `paintRemoteAwareness`, `NewSharedEditor` demo), and
`Op.NodeFactory` plus `OnRemote` are reserved seams for what this plan builds.
NodeIDs are process-prefixed and unique without coordination; the markdown and
DOCX work landed opaque carry-through (`raw` embeds), atomic-block edit rules,
and a pinned DOCX subset (revisions currently *accepted blindly* — insertions
kept, deletions dropped, authorship discarded; comments/footnotes dropped).

What does not exist yet: comment threads, a suggestion/revision model,
operation serialization, any convergence rule, or any transport. This plan
designs all three layers and phases them so each lands testable without the
next.

## Part 1 — Requirements (decisions to lock before code)

**R1. Comment anchor semantics.** Anchors are context quotes, not offsets:
`{blockHint NodeID, before, after string}`. `before`/`after` are up to ~40
chars of leading/lagging text, cut at word boundaries, whitespace-collapsed,
case-sensitive. Resolution is lazy (re-resolve on demand — no per-keystroke
migration hook):
1. If the hint block exists, search the quotes within it; unique match →
   attach.
2. Else search the whole document in order; exactly one match → attach.
3. Zero or multiple matches → *orphaned*: retained, and the quotes themselves
   are the display, so a human (or a later fuzzy matcher) sees where the
   thread belongs and can reattach. Matching is exact on normalized text in
   v1 — predictable over clever; drift-tolerant matching is an explicit
   follow-up, and orphaning must stay prominent, not silent.
Special cases: empty quotes + block hint = whole-block attach; non-text
targets (images, tables, embeds) attach by node identity + tombstones, since
quotes are meaningless there. The same quote mechanism locates suggested
edits (R3): a suggestion carries its quotes, resolves to a position, applies
as a local op — one anchoring system for comments and suggestions.

**R2. Comment storage shape.** Doc-level thread store, NOT inline nodes.
Inline comment nodes would serialize into markdown/DOCX body text, pollute
word count and find, and break the tree-is-the-document invariant every
flavor relies on. Threads live beside the doc (`map[threadID]Thread`), each
with a quote anchor (R1), open/resolved state, and replies
`{author, text, ts}`.
Glimmer owns storage + anchor resolution + range-highlight/hit-test seams;
thread UI (margin, reply boxes, resolve buttons) is garnish-side — consumer
concepts stay out of the framework.

**R3. One revision model, two surfaces.** Suggestions (propose-then-accept)
and track-changes (every keystroke recorded) are the same underlying thing:
*ops with provenance*. Proposal: every op already carries author + stamp; add
an optional revision tag `{state: suggested | accepted}` Brand-new typing in
"suggesting mode" applies as *suggested* ops (rendered marked, inert for
export); accept flips the tag (undoable group); reject applies the inverse.
Track-changes is the same tag with a different default (all ops start
suggested). This avoids two parallel systems and makes DOCX `w:ins`/`w:del`
a serialization of the tag, not a separate model.

**R4. Consistency model.** Locked: **operation-based CRDT on stable NodeIDs**
(not text-OT, not state-merge). Rationale, unchanged: NodeIDs are already
globally unique without coordination; operations address nodes, so
disjoint-node ops commute untouched and only same-leaf text needs an order
rule; op-based reuses `Apply`/`Inverse`/`History` instead of replacing them.
What locking CRDT sharpens:
- Stamps must be hybrid logical `(lamport, authorID)` pairs. Finding: today's
  `nextLamportTS` is a *process-local* atomic counter — two peers mint
  identical LTS values constantly. Cross-peer ordering on bare LTS is broken
  by construction; `processAuthorID` (already minted for NodeIDs) is the
  process half.
- Tombstone retention (decided — was the Phase 4 sub-decision): a tombstone
  can be GC'd only once every replica has observed the removal. Exact
  vv-min pruning needs full membership the dumb relay deliberately lacks,
  so v1 never GCs within an epoch and bounds growth by **epoch-on-save
  compaction** (lands with Phase 5): the file save is already the
  durability story, so a save bumps a doc epoch, clears tombs + remap
  tables + history, and receivers refuse old-epoch ops; a file-join starts
  tomb-free at the current epoch, channel catch-up replays same-epoch ops
  only (hello carries `(epoch, vv)`). Each tomb carries its removing op's
  `(hlc, author)` stamp (landed) for the policy to reason over. vv-min
  pruning within an epoch is an explicit non-goal until profiling shows
  session-long growth hurting. Tombstones serve convergence *and* R1
  orphaning/identity-attach. **Superseded (engine version 3):** clearing at a
  save broke undo and lost what was on its way, so a save clears nothing. The log
  keeps every op until the document is closed (about 1 KB each); see
  [Undo beside other people](../kb/undo.md).
- Same-leaf concurrent inserts order deterministically by
  `(hlc, authorID)` — the single ordering rule, applied identically on all
  replicas, which is what the Phase 4 permutation fuzzer asserts.
- Parse IDs are deterministic (new sub-decision, landed): every flavor
  Parse ends with `RenumberDeterministic` (pre-order `p-NNNNN`), so
  identical content parses to identical IDs on every replica — file-based
  collab opens the same snapshot without exchanging state. Edit-time
  minting keeps the process-unique shape (no namespace collision). The
  docx reader remaps its recorded comment-range leaves onto the final
  tree; comment anchors themselves are pure quotes and need no mapping.
- Open transport question (for you — see Q5): if op delivery runs through a
  central relay with sequence numbers, arrival order is total and convergence
  is trivial; the op design must *also* converge under reordered delivery
  (that property is what makes it a CRDT rather than central-OT), but the
  transport work in Phase 5 differs substantially between the two.

**R5. Undo interplay (locked by existing design, restated).** Undo stays
per-author and emits inverses through the `OpLog`, so a peer replays an undo
as ordinary ops — no special-casing. Accept/reject are undo groups like
paste. Undo of a *peer's* op is disallowed (stacks are per-author); undo of
your own op that a peer later edited inverts against live state via the
normal op-error path (op fails cleanly if its target drifted, surfaces as a
no-op, never corrupts).

**R6. DOCX interop per feature.** Comments: read `comments.xml` +
`commentRangeStart/End` into threads (anchors → the enclosed runs); write
them back on save; unresolved-or-orphaned threads serialize as range comments
at their last live position, never dropped silently. Tracked
changes: stop accepting blindly — read `w:ins`/`w:del` (+ author/date) into
tagged ops, write the tag back out. This is also what forces DOCX part
carry-through (untouched `comments.xml` parts must survive a save that only
edited body text) — currently out of scope, promoted to Phase 2 dependency.

**R7. Presence scope.** Same-document cursors + selections ship first (the
render path exists; only the network source is missing). Viewport-following
and user lists are garnish-side follow-ups, explicitly out of scope.

## Part 2 — Design (recommended shape)

**Threads.**
```go
type CommentAnchor struct {
    BlockHint NodeID // cheap exact path; advisory, never the truth
    Before, After string // context quotes (R1); both empty = whole-block attach
}
type CommentReply struct{ Author, Text string; At int64 /* unix */ }
type CommentThread struct {
    ID string // processAuthorID-prefixed, like NodeIDs
    Anchor CommentAnchor
    Open bool
    Replies []CommentReply
}
type CommentStore struct{ ... } // map + lazy anchor resolution (R1)
```
Resolution runs on demand (open margin, hover, export) — no hook in
`applyOp`, no per-keystroke cost. The hint fast-path covers the untouched
case; the quote search covers edits; orphaning covers the rest.

**Revisions.** `Op` gains no new methods; a parallel `RevisionTag{OpLTS,
Author, State}` log keys off `(authorID, LTS)` — which is exactly why R4's
hybrid stamps are prerequisite. Suggested ops apply to the tree immediately
(single tree, no shadow copy) but render marked (strike-through + author
tint, reusing the remote-highlight paint path) and export gated (markdown
dump skips suggested runs; DOCX writes `w:ins`/`w:del`). Accept/reject are
`OpSetAttr`-style tag flips in one undo group.

**Codec (glimmer-side, transport-agnostic).** New `OpCodec`:
`Marshal(op) ([]byte, error)` / `Unmarshal + NodeFactory` reconstruct.
Every op type gets a versioned envelope `{v, type, author, hlc, payload}`;
`NodeFactory` must be populated per flavor (today nil-by-default — the
replay path cannot rebuild embeds/tables without it). The no-leaky line:
glimmer defines op bytes + convergence; the consumer (omni plugin/garnish)
ships them over whatever socket exists. No sockets, no presence servers,
no user accounts in this package — ever.

**Convergence engine.** `MergeOpLog`: applies local ops immediately,
buffers remote ops, orders by `(hlc, authorID)`, transforms only the
same-leaf text case (offset shift by prior inserts/deletes in that leaf —
the single OT-shaped corner that survives stable addressing), applies
structural ops by NodeID with tombstone checks. Deterministic given the
same op set regardless of arrival order — which is precisely what the
interleaving fuzzer (Phase 4) asserts: random permutations of an op log
must converge to identical trees.

## Part 3 — Phases (each lands testable without the next)

- **Phase 0 — this doc.** R1 (context quotes) and R4 (op-based CRDT) locked;
  Q2–Q5 answered (whole-file threads, op-group suggestions, one model, dumb
  relay); tombstone retention decided (epoch-on-save compaction, §R4).
- **Phase 1 — comments.** Thread store + lazy quote resolution + orphaning
  (+ prominent orphan display carrying the quotes) + range-highlight/hit-test
  seams + DOCX `comments.xml` read (range → enclosing runs yield quotes
  directly). Garnish margin UI rides the seams. Tests: resolution unit tests
  per shape (hint hit, quote search, multi-match orphan, whole-block,
  embed attach), DOCX comment fixtures, tombstone-vs-never-existed
  distinction.
  - *Status: glimmer side landed* (`comments.go`: store, quotes, resolve,
    `MarkHighlight` seam; `comments.xml` read into `DocxFlavor.Comments`).
    Remaining: garnish margin UI (thread list, reply boxes, resolve
    buttons, orphan affordance), tombstone distinction test (needs Phase 4).
- **Phase 2 — suggestions/track-changes.** Revision tags, suggesting-mode
  capture, accept/reject groups, marked rendering, export gating, DOCX
  `ins`/`del` read + write-back, part carry-through for `comments.xml`.
  Tests: accept/reject round-trips, tag survival across undo, DOCX
  fixed-point with tracked changes present.
- **Phase 3 — op codec.** HLC stamps on every op, envelope marshal/unmarshal
  per op type, per-flavor `NodeFactory` population. Tests: codec round-trip
  per op type, cross-process reconstruction (two `LocalOpLog`s
  cross-applying serialized ops — full convergence testing with zero
  networking).
- **Phase 4 — convergence.** `MergeOpLog` + tombstones (+ retention policy
  from R4) + the interleave fuzzer (random op permutations converge;
  concurrent same-leaf edits order by `(hlc, authorID)`). This is the phase
  the earlier fuzz harness pattern transfers to directly.
  - *Status: core landed* (`merge.go`: total-order transform, causal
    buffering, `Converge` fixpoint; `merge_transform.go`: split/join remap
    tables gated on sender version vectors via `seenEntry`, collapsed
    `ReplaceRange` routed as insert, `ReplaceRange` accounted in shifts).
    Fuzz: 1.2M execs clean, regression seeds in corpus
    (`4f13a1d7cab2828a`: collapsed-replace insert lost as empty delete).
    Retention: tombs stamped with removing op's `(hlc, author)`
    (`mergeTomb`, `tombStamps`); epoch-on-save compaction decided (§R4),
    landed with Phase 5.
  - *Status: transforms replaced by replay* (`merge_state.go`, `merge_strip.go`,
    `merge_undo.go`; `merge_transform.go` and its remap tables are gone). The
    document is the fold of the ops in `(LTS, Author)` order; a late op goes
    back to a checkpoint. Strips keep every character and child there ever was,
    so an offset is looked up as its sender saw it, and a removed node can come
    back with what was written in it. `merge_coedit_test.go` plays random
    sessions with undo and redo through the editor's own calls;
    `GLIMMER_COEDIT_SEEDS` says how many.
- **Phase 5 — transport.** Dumb relay, no omni changes: garnish publishes
each applied op via the existing `publish` mutation on channel `doc.<id>`
and subscribes `events(types: ["doc.<id>"])` (the chat plugin's exact
pattern, minus the plugin — the `events` subscription already exposes
server-stamped `actorUserID`, so receivers verify op author against it
instead of trusting payload bytes, with no relay code involved). Remote
ops enter through `OnRemote` into the `OpLog`; presence rides the same
channel as `Awareness` payloads. Catch-up stays dumb too: a joining (or
drop-reconnected — the Hub drops subscribers past 32 buffered events)
client publishes a hello with its version vector and live peers reply
with missing ops over the same channel. Caveat, stated plainly: with no
peer holding an op and no durable log, it is gone — the file save path
is the durability story, the op channel is the live-sync story. A future
append-only op Blob store would upgrade this without teaching omni op
semantics. Single-instance delivery order is arrival order; multi-instance
is fuzzier — which the permutation-convergent op design absorbs by
construction.
  - *Status: landed.* `app/collab`: `GQLRelay` (publish mutation +
    `events(types:)` via the shared `gqlsource.WatchPayload` pump),
    `Session` per open path (sender loop, UI-thread dispatch through
    `Editor.PostRemote`, echo/duplicate suppression, author-vs-actor
    verification, hello catch-up with resend, epoch announce/adopt,
    presence tracking (session-side `Peers()`, not yet `AwarenessLog`
    -bound). `pages.Files` attaches a `MergeOpLog` + session
    per open editor when a relay is configured (server backend;
    `UseCollab` seam for tests), tears down on tab close, and compacts
    into a new epoch in `afterWrite`. Op codec carries `epoch`
    (refused cross-epoch in `Receive`/`Converge`); `Editor.Update`
    drains remote work and refreshes once. Limits: no `-race` on this
    box (no gcc — all shared mutation is UI-thread or mutex-guarded by
    design, but CI should run it); an external file change under an open
    collab session diverges until reopen (Reload re-parses fresh IDs
    while peers still address the old tree); pre-existing failures
    untouched (`pages`: 4 designer/pairbuild/detail tests with zero
    contact to editors/collab; repo-root `untitled.go` scratch build).
  - *Smoke (two instances, one server).* 1. Start omni with a user +
    API token; point both garnish instances at it (project
    `configs/server.json` binding wins, else global ServerURL). 2. Open
    the same file in A and B; type in A — B converges within a frame
    tick (dirty dot + text match). 3. Save in A, keep typing in both —
    later edits still converge (stale pre-save ops refuse silently).
    4. Partition B >2 min (or close it): B stands down to local-only
    and keeps editing; on return B hellos, adopts, and converges with
    no duplicated text. 5. Forged author: `publish` (curl, omni
    subscriptions-and-events doc) an op envelope with author != token
    identity — receivers drop it and log the drop line.

Non-goals per phase: no UI in glimmer (seams only), no sockets in glimmer,
no comment resolution workflows (assign/mention), no per-character
authorship coloring beyond the suggestion tint, no offline-queue durability
in Phase 4 (in-memory convergence first; persistence is a consumer call).
## Resolved questions

1. **R4** — locked to op-based CRDT (this doc).
2. **Comment scope** — whole-file threads included in Phase 1 (same store,
   empty-quotes + doc-level anchor).
3. **Suggestion granularity** — op-group level (falls out of undo groups).
4. **R3 alternative** — rejected; one revision model for both surfaces.
5. **Sequencer / dumb omni** — answered: omni stays dumb. Transport rides the
   existing `publish` mutation + `events(types: ["doc.<id>"])` subscription
   (the chat plugin's pattern, minus the plugin — server-stamped
   `actorUserID` is already exposed to subscribers, so authorship verifies
   with no relay code). Catch-up is peer hello + missed-op replies over the
   same channel; the Hub drops slow subscribers past 32 buffered events, so
   drop-reconnect-resync is a required path, not an edge. The file save path
   remains the durability story. Remaining: tombstone retention policy
   (Phase 4).
