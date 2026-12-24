# Rule editor

Part of `inputs` — package overview: [../index.md](../index.md).

One widget for every predicate surface: the column funnel, the filter chip
bar, workflow guards, outcome routing, and conditional formatting.
`NewRuleEditor(id, schema, init, density)`.

A rule is a **chip sentence**: `[field] [operator] [value]` as clickable
segments in one shell, nested under group rails with an **All / Any /
None** combinator (`None` is `not(any of)` — `not` never appears as a
word; single negation rides the operator: *is not*, *is none of*,
*is not set*). Drag reparents; typing is the primary path.

## One Tree, not boxes

The editor renders groups as a single hierarchical `Tree`: group headers
carry the combinator, leaf rows carry the chip sentences, hierarchy
mirrors `Args` nesting. The Tree owns uniform row height, hover and
selection washes, keyboard navigation, and the drop-gap preview; the
editor owns the predicate model the rows mirror. Narrow hosts scroll
horizontally rather than wrapping — rows never change height.

Row geometry is owned by the editor, in `Space` multiples. Groups never
collapse, so the tree sets `SuppressCaret`: rows keep the nesting indent
but reserve no caret slot. The indent step is `IndentMult` (default 3 —
12 px per level, tunable as a Style field); a combinator header sits at
its group's depth and the rows under it sit one step in. The add actions
(Add condition, plus Add group at Full density) sit above the rows,
right-aligned as a Small Text `ButtonGroup` with a leading plus — the same
pattern as the Tree's own Add row band. Each row stretches to the column
width, floored at the `Condition` alone — the sentence stays legible while
the message field (label "Log message", placeholder "message if blocked")
hugs its text (it never claims the leftover) and shrinks, then ellipsizes,
when the row is short — and the pitch is the
chip plus one editor gap (`GapMult`, default `theme.GapUnitTight`): a valid leaf's row is its 28 px
shell + 4 px, with the validation caption adding its line only while it
is visible. `GapMult` is also the tree's cell inset, so the drag grip sits
as far from a row's content as one line sits from the next.

## Densities, not widgets
`RuleDensity` — Collapsed / Inline / Panel / Full — set via variants and
`FieldOverrides`, never by forking the type:

- **Collapsed** — one `Summarize` line plus chevron (inspector rows, chips).
- **Inline** — single leaf, no rail, no combinator (funnel, wizard rows).
  Same footprint as the flat editor it replaces.
- **Panel** — rail and combinator appear once there are ≥2 conditions
  (funnel popover).
- **Full** — grips, message fields, group adders (guards, actions).

The message field exists only where the host declares denial is a
concept (`SetAllowMsg`).

## The ref provider answers everything

`predicate.Schema` lists what can be compared here, of what kind, with
which values: `Field{Ref, Label, Kind, Options, Group}`. The `Kind`
(text / number / choice / date / flag) decides which operators the picker
offers and which value editor opens. The schema is **scoped by where the
field lives**: a cell field sees row columns, a widget field sees page
context and sibling outputs. Anything the provider does not list cannot
be typed — validation and the picker share `ValidRef`, so they can never
disagree. A nil schema means any ref is acceptable.

`predicate.OpsFor(kind)` is the single operator vocabulary; the column
`FilterOpsFor` delegates to it.

Catalog binding: the `PredicateText` field reads and writes the rule as canonical predicate text, the `SchemaName` field points the editor at a registered schema by name (`predicate.RegisterSchema`), and the `Changed` signal publishes every user edit.

## Two voices, one tree

- `VoiceRequirement` ("must equal") — guards, where the wording explains
  a denial. `Describe` keeps this output so server messages do not change.
- `VoiceStatement` ("is") — chips, collapsed rows, why-it-fired readouts
  (`DescribeAs`, `Summarize`).

## `otherwise` is last and pinned

Condition lists read top-down exactly as they evaluate, ending in an
undeletable *otherwise* base value. Adding a condition seeds from the
current value; removing the last promotes *otherwise* back — lossless
both directions. In variants, `otherwise` lives in `FieldOverrides`
while conditions live in `FieldConditionals`.

## Evaluation: programs, not strings

`predicate.Program` compiles a tree once (needles lowered, numbers
parsed, regexes compiled) and `Match`es with no allocation — conditional
formatting evaluates per cell per frame, so the hot path never parses.
`Evaluate` stays for the guard path, where the message matters. State
refs (`state.selected`, `state.hovered`, `state.disabled`) resolve live
per row.

Column rules that do not lower to one flat filter (`ColumnFilters()` is
emitted-code ABI and never changes shape) filter in memory, and the
column funnel captions it ("filtered after loading", `PushdownStatus`) — no
silent performance cliff. The chip filter bar shows no caption; a host that
wants to surface the cost there reads `PushdownStatus` itself.

## Guards deny, routes choose

One editor, two slots, separated by *when they run*: a **guard** runs
before the handler (may this move happen at all?), **routing** runs
after (where does it land?). A guard denies with a message; a route
chooses a destination — first match wins, the fallback always lands
somewhere. The field picker enforces the split (a guard cannot name
`result.*`, which does not exist yet when it runs).

## When is pure

`predicate` stays pure so paint and the server can both evaluate it. glimmer
registers no actions: what a rule does when its condition holds is the
host's business.

## Typed expression bar

`ParseExpr` / `FormatExpr` / `CompleteAt` make chips and text two views
of one model: `field:value` (is), `field!:value` (is not), `field>n`,
`field:~text` (contains), `field:a,b` (any of), `field:*` (is set),
`AND` / `OR` / parentheses. A right side whose first character is an
unquoted `@` names a field (`field:@other`, `field!:@other`,
`field>@other`, `field>=@other`, `field<@other`, `field<=@other`,
`field:~@other`, `field:^@other`); a right side starting with `"` is a
literal, so `field:"@other"` compares against the text `@other`. A ref
value — the value being another field — writes as `@ref`
(`owner:@actor.id`); a quoted `"@ref"` is a literal text value that
happens to start with `@`. Completion shares the schema, and a tail
that does not parse stays visible with a nearest-field suggestion —
never silently dropped.

## Drag and drop

Leaves drag through the Tree's native reorder: a per-editor parameterized
MIME keeps predicates from leaking between surfaces sharing a panel, the
native insertion gap paints the landing slot, and dropping onto a leaf
means after it (leaves cannot parent). Same-spot drops accept with no
change event, emptied groups replant a blank leaf, and group headers
never drag. Cross-tree moves between editors are rejected by MIME
mismatch; stale rows (reseed mid-gesture) fail pointer validation.
