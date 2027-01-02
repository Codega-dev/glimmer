# Testing and conformance

glimmer's correctness story is layered. Test cases check chosen examples of
what a function or a component does. An **invariant** states what is true of
every instance in a scope, and its proof is a conformance check that covers the
whole scope (the terms are defined in
[Context files and requirements](context-files.md#user-stories-requirements-and-invariants)).
A single **conformance gate** also enforces, mechanically, that invariants are
actually written down. If you are *using* glimmer, this page
explains the guarantees you're relying on. If you are *contributing*, the gate
is the bar your change has to clear — see [Contributing](contributing.md) for
the rules behind it.

## The layered approach

### Unit tests

The base layer is what you'd expect: `foo_test.go` exercises the function or
type in `foo.go` directly. Nothing special — direct, per-function coverage.

### Invariant tests

A glimmer type's doc comment states its **invariants**: properties that are
true for every instance (for example, "after `Layout(r)` returns, every child's
bounds are contained within `r`"). An invariant is proved by a check that
covers its whole scope: the sweeps below run over every catalog widget and
every scene, and the source gates read every file. An *invariant test* asserts
the property on representative trees somebody chose. It shows the invariant
held for those trees; it is a test case and not yet the proof. The gate does
not check that each `**invariant:**` line has a whole-scope check.

Cross-cutting invariants — ones that any implementation of a behavior must
satisfy — live in `testutil` and are called from individual package
tests. The package holds no production code; it's imported only from `_test.go`
files. Its helpers:

- **`NewFakeLeaf(id, w, h)`** — a minimal `core.Widget` with a fixed natural
  size, for building layout-able trees without pulling in concrete widgets and
  their dependencies. (`FakeLeaf` is the type; `NewFakeLeaf` constructs one.)
- **`NewFakeContainer(id, children...)`** — a minimal container with the given
  children already attached, using `BaseWidget`'s default layout.
- **`AssertBoundsContainment(t, root)`** — walks the tree and flags any child
  whose bounds escape its parent's bounds. Apply it to trees built from
  non-translating layouts (vertical, horizontal, grid); it is *not* universally
  true — a `ScrollArea` legitimately positions content outside its own bounds
  when scrolled, and a layout laid out shorter than its content lets its
  children run past the area's main-axis end (a layout never crushes a
  non-stretch widget; only stretch children give up space, down to their
  `Min`, and the overflow is the host's to clip or scroll), so don't assert it
  on scrolled content or on a tree that overflows.
- **`AssertHitTestProperty(t, root, points, hitTest)`** — verifies the property
  any hit-test must satisfy: when the result is non-nil, every widget on the
  chain from the result up to the root contains the point. The `hitTest`
  function is passed in, so the helper validates any implementation without
  importing the system package.

These exist because per-function unit tests don't catch *package-spanning*
behavior. A child whose bounds extended past its parent let scrolled-out
content steal a tab strip's clicks; a layout ignoring a wrapper's stretch
weight crushed a widget. (A layout never crushes a non-stretch widget now:
only stretch children give up space, and `Min` is the floor of a stretch
widget.) Those are the bugs invariant tests and containment
assertions are built to catch.

### Interaction tests

Return values and side effects don't cover a click, a drag, a key or the
wheel, and that is the behaviour that has regressed most often. The dispatch
package therefore exposes a **scripted input source** — cursor position,
buttons, keys, wheel and typed characters, one frame at a time — that a test
installs in place of the window's real input. The contract it carries: **the
dispatcher does exactly what it would do with a real frame.** A test that
scripts a press, a move and a release against a scene observes the same
selection, focus, scroll and drag outcome a user would, headless, with no
window and no GPU.

Two habits keep these tests honest. Assert the structural properties above —
containment, the hit-test property — after *every* frame, not only at the end,
because a drag is a sequence of states and the bug is usually in the middle
one. And record what the interaction *did* rather than predicting it: the
observed selection, the child order after a drop, the published events. An
assertion written from an observation is right by construction; one written
from a guess is an argument with the code.

The same seam is what the project's generated gesture tests drive — a script
the generator emits, run frame by frame through this source, and kept only if
it fails against deliberately broken handlers. See the mci plugin's Testing
page in the knowledge base for that side.

### Scene registry and scene sweeps

`scenes` is a registry of named widget **scenes** — a widget built in
the configured state its name describes (`textinput-label-required`, a Tree
with columns and a filter bar), plus the canvas size it renders at. The
`widget-shots` command renders one PNG per scene, designer bug review resolves
the scene name a visual finding carries back to the widget, and the sweeps in
`tests/scene_sweep_test.go` assert framework properties (layout
settles, measure has no side effects, every scene paints) over every scene.

The registry is filled by **per-package `init` registration**, not by
imports. `scenes` defines a few scenes itself and imports nothing under
`cmd/`. Each `cmd/widget-shots/<x>shots` package calls `scenes.Register` from
its own `init`, so a binary or test package sees exactly the scenes of the
shot packages it links. **A consumer that wants every scene blank-imports
`scenes/all`**:

```go
import _ "github.com/ricochet2200/glimmer/scenes/all"
```

`tests` does this in `scenes_linked_test.go`, the `scenes` package's
own tests do it, and so does a host's bug review. If you leave the import
out, nothing fails to compile: `All` and `Lookup` return only the scenes
`scenes` defines itself, and the sweeps quietly shrink to that set. A new shot
package goes into `scenes/all` in the same change that adds it.

`tests/idle_sweep_test.go` holds every catalog widget and every scene to the
[frame-skipping rule](core-widget-model.md#repaint-and-frame-skipping): hosted
in a small tree at write and at read access, with no input, it must reach a run
of frames that invalidates nothing. A failure names the widgets that kept
marking and the calls that marked them. A widget that animates while shown goes
in `animatesByDesign` with its reason; one that stops animating fails there.

`tests/parent_chain_sweep_test.go` holds every catalog widget and every scene to
the [parent-link rule](core-widget-model.md#a-part-returned-from-children-has-its-parent-set):
hosted and laid out at write and at read access, everything reachable through
`Children()` (and `core.AllChildrenOwner` / `core.LayoutChildrenOwner`) must have
a `Parent()` chain that arrives at the root it was reached from; an open popup or
overlay on its layer counts as its own root. A failure names the entry or scene,
the widget's id and Go type, and the widget where the chain ends. A name in
`parentChainExceptions` (empty) that passes fails; `TestParentChainSweep_Bites`
shows the checking function reports an unparented child. The real-input side is
`testutil/gesture_parent_links_test.go`.

### Screenshot gate

Every PNG committed under `docs/shots` must have a scene that draws it,
match that scene's render pixel for pixel, and keep its subject inside the
canvas. Every scene has a committed light and a dark shot. The gate is
`cmd/widget-shots/gate_test.go` (package `main`, beside the shot harness,
reading `../../docs/shots`):

- **`TestEveryCommittedShotHasAProducer`** — every `*.png` is a scene name,
  or a scene name plus `-dark`. A file with no producer fails by name: delete
  it, or restore the factory that drew it.
- **`TestNoSceneNameCollidesWithItsDarkRender`** — no scene `S` coexists
  with a scene `S-dark`, since the `-dark` flag's output for `S` would
  overwrite it.
- **`TestRenderIsDeterministic`** — twelve scenes across widget kinds render
  byte-identical `Pix` twice in a row.
- **`TestEveryProducerHasACommittedShot`** — every scene has its PNG, so a
  new scene cannot land unshot.
- **`TestEveryProducerHasACommittedDarkShot`** — every scene has its
  `-dark` PNG, so a new scene cannot land unshot in either theme.
- **`TestCommittedShotsAreCurrent`** — every scene renders under the light
  theme and matches its committed PNG exactly; a dimension mismatch is its
  own failure line. Collects every failing name, then fails once with the
  count, the first 40 names, and the regenerate sentence.
- **`TestCommittedDarkShotsAreCurrent`** — the same, for every committed
  `X-dark.png` rendered under the dark theme.
- **`TestNoTwoShotsRenderIdentically`** — renders all scenes under light and
  fails for any group sharing a `Pix` hash, unless the pair is in
  `identicalBacklog`.
- **`TestSubjectsStayOffTheCanvasEdge`** — renders all scenes under light
  and fails for any whose subject reaches the canvas edge (`TouchedEdges`),
  unless the scene is in `edgeBacklog`.

The first three run under `-short`; the rest need the committed PNG set and
skip under `-short`. The comparisons are exact and sequential: theme state is
global, so the gate never renders in parallel.

The exactness is earned, not assumed. The shots draw on the CPU backend
(`canvas.NewCPUSurface`) — no GPU, and the binary builds with
`CGO_ENABLED=0`. The render is deterministic: two consecutive runs of all
scenes on Windows were byte-identical, and the same code cross-compiled for
Linux and run under WSL produced byte-identical PNGs (fonts are embedded,
the rasteriser is pure Go). A full run takes about 8 seconds.

The committed set is glimmer on TARGET (`v2.0.0-20261223125316-4224c42db4ac`,
go-text v0.3.5), re-recorded on 2026-12-24 for Cause 1's wider text;
[Ebiten upgrade](ebiten-upgrade.md#the-move-was-made) names the pictures
compared beside the old ones.

Scenes render under a pinned clock and time zone (`scenes.Render` and
`scenes.Place` pin `clock` to 2026-05-28 12:00 UTC and `time.Local` to
UTC-4), so no scene is exempt from the exact comparison.

The committed pixels are those of a `GOAMD64=v3` build. v3 fuses
multiply-adds, so a `v1` build of the same code rounds a few edge pixels
differently and fails some 300 shots and the icon mask hash
(`icons/svg/material_masks_test.go`). Red Hat's Go defaults to v3; Go's own
downloads default to v1, so CI sets `GOAMD64: v3` and a machine using such a
download must too.

`identicalBacklog` (`"a|b"` keys, names sorted) and `edgeBacklog` (scene
name to reason) follow the same shrink-only idiom as the conformance
backlogs: an entry whose scenes no longer render identically — or whose
subject stays off the edge — fails as stale, so the lists can only burn
down. Never add; a changed widget means fixing the widget or the factory,
not the backlog.

Two `docs/shots` goldens draw today's date and drift at midnight:
`docs/shots/daterange-static-1cal.png` and
`docs/shots/daterange-static-2cals.png`. When they show up as changed, restore
them with `git checkout -- <file>` and never commit them. The widget docs
screenshots (`docs/kb/widgets`, `go run ./cmd/variant-shots`) render under the
pinned clock 2026-02-15 12:00 UTC (see [Doc screenshot drift check](#doc-screenshot-drift-check)),
so they no longer drift at midnight. Before a refactor, regenerate
(`go run ./cmd/widget-shots`, `go run ./cmd/variant-shots`) and confirm that
there is no diff. If the shots are stale, re-baseline them in a commit of
their own first.

To regenerate after changing a widget, from the repository root:

```sh
go run ./cmd/widget-shots        # light set, into docs/shots
go run ./cmd/widget-shots -dark  # dark set, files gain a -dark suffix
```

Light and dark never go into one directory without checking for name
collisions first (that is what the collision test guards). **A changed
widget means regenerate and commit `docs/shots` in the same change** — a
stale committed shot fails the full run by name, so run both and commit
both sets.

### Doc screenshot drift check

Rule: `doc screenshots match the catalog`. Gate:
`TestDocScreenshotsMatchCatalog` (`variant_shots_conformance_test.go`), which
runs the check `go run ./cmd/variant-shots -check` runs.

`cmd/variant-shots` writes the widget reference pages and their screenshots
under `docs/kb/widgets`, plus `docs/kb/widgets/shots.manifest`, mapping each
screenshot path to a hash of its catalog inputs (widget name, variant, combo
identity and value, theme, and the tool's render-settings version). The
picture content comes from the catalog entry: the tool applies the entry's
`Starter`, then the variant, then the entry's `Example` (see
[Files & catalog](glimmer-files-and-catalog.md) — "What an entry carries"),
and the tool holds no per-widget content of its own. The check
recomputes those hashes from the catalog without rendering and fails listing
screenshots that are:

- **missing** — expected from the catalog but absent from the manifest or disk;
- **orphaned** — a manifest or `.assets` screenshot whose widget, variant or
  combination is no longer in the catalog;
- **changed inputs** — the catalog-derived hash differs from the manifest.

It does not detect a change in a widget's drawing code: that still needs a
regeneration (`go run ./cmd/variant-shots`) and visual review. A deliberate
change to the tool's render settings bumps `RenderSettingsVersion` in
`cmd/variant-shots/shots/environment.go` so every affected screenshot reports
changed inputs until regenerated. The gate is source-only and runs under
`-short`.

### ShotOpener and the blank check

Widgets that draw only while open — Dialog, Menu, ToolTip, Drawer,
Backdrop, OpenFileDialog, ImageDialog and LinkDialog — implement
`catalog.ShotOpener` (`OpenForShot(screenW, screenH int)`), beside
`catalog.ShotStater`. `ShotStater` must never open anything (its invariant
says so), so opening gets its own seam: the widget opens itself through the
same call its live code uses (`Dialog.Show`, `Menu.Show`, `ToolTip.Open`,
the `Open` field) and returns at its resting open frame, with no opening
animation in progress. `cmd/variant-shots` calls `OpenForShot` after the
field combo and the interaction state, before Measure, and lays a
`ShotOpener` out in the whole shot box; the `Open` field is left out of
the boolean sweep, since the base picture already shows the widget open
and open-false is a blank picture.

The blank check is the backstop: `shots.Check` reads every committed
`base.png` and reports a Problem of kind `blank` when the picture is one
flat colour and its path is not in `shots.BlankByDesign`. The only two
exceptions are `display/spacer/default.assets/base.png` (a Spacer draws
no chrome) and `display/backdrop/invisible.assets/base.png` (the
Invisible Backdrop paints transparent by design). `TestBasePicturesAreNotBlank`
applies the same rule to freshly rendered base pictures. A blank export
means the widget was created wrong — fix the widget's Example or
`OpenForShot`, never copy another screenshot over it. To regenerate after
fixing one, bump `RenderSettingsVersion`, run `go run ./cmd/variant-shots`,
and commit the pages, pictures and manifest together.

Rendering pins glimmer's clock to 2026-02-15 12:00 UTC, sets `time.Local` to
UTC, fixes the en-US locale and the Light theme, and settles Calendar
view-switch animations. The date is mid-month so a February 2026 month view
(February 1 is Sunday, February 28 is Saturday under the en-US locale) shows a
full first and last week. The manifest makes a regeneration cheap to verify:
`go run ./cmd/variant-shots` rewrites the pages, prunes screenshots the catalog
no longer produces, writes the manifest, and after a drawing change only the
visually changed images differ. Before the pinned clock every calendar, date
field and clock screenshot drifted whenever the tool ran on a new day.

### Widget drag gate

The scene sweeps above prove gestures in one package; the drag gate proves
them across every widget that drags or drops. `tests/dnd_widgets_test.go`
(`TestDnDWidgets`) iterates the live catalog registry: for every registered
widget that is a `DragSource` or `DropTarget` it drives a real gesture through
`testutil.RunGesture` with a `dnd.DragController` attached, asserting the
cue is visible on every active frame and exactly one `OnDrop` lands on the
accepting target. `dock/dock_dnd_test.go` does the same for a tab
drag between dock groups. The gesture scripts and the visibility assertion
are the shared helpers in `testutil` (`DragGesture`, `ClickGesture`,
`AssertDragVisible`), so designer suites drive the identical harness.

Like the conformance backlogs below, a widget that cannot stage yet is a
shrink-only `dndWidgetBacklog` entry with a reason and a stale check — a
missing case, or a stale entry, fails the gate; a silent skip is not an
option.

### The conformance test

Rules: `package-doc`.

The top layer is `conformance_test.go` (at the repository root) — a single gate that enforces
the *doc convention itself* across **every package in the repository**.
`conformancePackages` walks the tree (any depth) and takes each directory that
holds non-test Go files; there is no allowlist to maintain, so a new package is
gated from its first commit. The skip list is `conformanceSkip`: `cmd`
(main programs), `docs` and `web` (no Go packages), `tests` (test-only, nothing
to document), `testdata` (fixtures) and `.github`; hidden directories are skipped too. The root `glimmer`
package, which only hosts the tree-wide tests, is gated like any other. The gate is a
textual scan over each package's AST, and it checks two things:

1. **Every package has a `doc.go`** whose package comment
   contains a `**invariant:**` line — or the literal escape phrase
   `**invariant:** none — see individual exported symbols.` when there genuinely
   is no package-wide invariant.
2. **Every exported stateful type has a `**invariant:**` line.** "Stateful"
   means an exported interface (interfaces always need one) or a struct with at
   least one unexported field. Pure-data structs — all fields exported scalars
   or slices — don't need one.

Functions, methods, and constructors are deliberately *not* checked: the
convention applies to packages and stateful types, where the cross-component
assumptions live, not to every signature.

A new package must conform at once, and adding a new stateful type to any
package without an invariant block fails the gate — which means it fails CI.

### Composition and bindings gates

Rules: `composite-declares-build`, `tree-has-source`, `build-no-receiver-assign`, `build-no-runtime-state`, `build-dialog-conventions`, `pill-candidate`.

Three sibling gates in the same package enforce how composite widgets are
authored — all are textual AST scans over the widget packages, needing no
consumer concepts:

- **`TestCompositionConformance`** — any exported widget (widget-ness
  resolved across all ten widget packages) with a `New<Name>` that constructs
  a child widget in a method or in `New<Name>` must declare it in a
  same-directory `.glimmer.go` `Build()`, whether or not it paints. The rule
  is what caught `OpenFileDialog` late: pure assembly hiding in Go while
  `ColorPickerDialog` had its declaration all along. Candidate rule: exported
  struct, embeds a widget (transitively rooted at `*core.BaseWidget`),
  has an exported `New<Name>` constructor, and constructs at least one child
  widget (a `Draw` method no longer exempts a type). Four data-driven
  exemptions apply: a construction site inside a `for`/`range` body; one in a
  function taking a `*TreeNode` or `data.Row`; a popup built and shown with
  `Show…` in the same function; and an exported `Add…`/`Insert…` method.
  **`TestCompositionBacklogCeiling`** (next to it) keeps the backlog
  shrink-only: `compositionBacklog` only shrinks and its ceiling only goes
  down.
- **`TestTreeBindingsConformance`** — every `Tree` a `.glimmer.go` `Build`
  declares must show a `SetSource` edge in the package's Go code (matched by
  id suffix between the declaration and the `FindByID` rebind), so no list
  silently falls back to hand-built nodes. Self-loading widgets
  (`FileExplorer`, which drives its hierarchy via `ReadDir`/`SetRoot`) never
  enter the check.
- **`TestGlimmerBuildReceiverAssignments`** — in a `.glimmer.go` `Build()`, no
  assignment's left-hand side is rooted at the receiver (`w.f = ...`,
  `w.f.g = ...`): children are locals with fixed ids that `wire()` resolves by
  id. Locals, fields of locals and method calls on the receiver are fine.
- **`TestBuildNoRuntimeStateWrites`** (`build_hygiene_conformance_test.go`): a `.glimmer.go`
  `Build()` must not write runtime-owned fields. These are `Enabled`, which goes
  through `SetEnabled` so `applyVisualState` runs, and `IconName`, which `wire()`
  owns. Nor may it re-assign a value the constructor already took (for example
  Checkbox `Options` passed to `NewCheckbox` and then overwritten). Plain config
  fields without setters (`Columns`, `Ratio`, `RowPadV`, `SortOptions`) are not
  flagged. Backlog: `stateWriteBacklog`, shrink-only.
- **`TestBuildDialogConventions`** (`build_hygiene_conformance_test.go`): a dialog
  that embeds `*dialogs.Dialog` and is built as `NewX(id)` derives every child
  id from the receiver's `ID()`, so stacked instances do not collide. A dialog
  that holds its `*Dialog` instead of embedding it is exempt. A button action row
  reads spacer-first (spacer, cancel, open), never spacer-between. The gate
  reports and does not fix, because reordering changes the visual. Backlogs:
  `dialogIDBacklog` and `actionRowBacklog`, shrink-only.
- **`TestPillCandidateConformance`** (`pill_conformance_test.go`): an exported
  widget whose `Draw` both measures UI text and fills a rounded rect
  re-implements the pill (fill & label) shape that Button, Chip, Badge, Avatar
  and Notice share. It is a duplicate-chrome candidate: compose it (a child
  Label plus a container fill) or list it with a reason in `pillBacklog`, which
  is shrink-only and checked for stale entries.

The composition and bindings gates are shrink-only where they grandfather debt: `compositionBacklog`
and `bindingsBacklog` map entries to reasons (`dynamic:` builders with no
static tree stay exempt; `migrate:` entries are real backlog), and a stale
entry — one that no longer fires — fails the test so the lists cannot outlive
the work. Never add; burn down. `compositionBacklog` was seeded on
2026-12-08 with the 41 widgets the widened rule reported.

### Spacing gates

Rules: `build-gap-token`, `named-spacing-role`, `themed-spacing-constant`.

Three glimmer gates lock the [spacing scale](theme-and-tokens.md#spacing-scale)
in — all AST scans over the widget packages, all on the shared parsed tree,
all running under `-short`:

- **`TestNamedSpacingRoles`** (`spacing_conformance_test.go`) — a
  `Space(<literal>)` layout gap (units 1, 2, 3) or container inset (units
  2, 3, 4, 6) must carry the role name from the scale —
  `GapUnitTight`/`GapUnitDefault`/`GapUnitLoose` for gaps, `InsetUnitSm`/
  `InsetUnitMd`/`InsetUnitLg`/`InsetUnitXL` for insets — rather than a bare
  count. This is glimmer's mirror of garnish's advisory, ratcheted
  `named-spacing` rule: a per-file `namedSpacingBacklog` of finding counts is
  shrink-only — a new file, a risen count, or a stale entry fails, and
  converting a file's sites to role names drops its entry.
- **`TestSpacingConstantsAreThemed`** (`spacing_conformance_test.go`) —
  every spacing-named const, var, `:=` local or keyed struct field in the
  widget packages must resolve through the `Space` grid (a role name or a
  `...Units` multiple), unless the line marks it deliberately fixed with
  `// conformance:ignore custom-spacing <reason>` — the glimmer side of
  garnish's widened `custom-spacing` rule. No backlog: a finding is fixed or
  marked, never listed.
- **`TestBuildLayoutGapsAreTokens`**
  (`build_hygiene_conformance_test.go`) — a layout gap in a `.glimmer.go`
  `Build()` — `NewVerticalLayout` / `NewHorizontalLayout`, and, widened,
  `NewWrapLayout` and `NewGridLayout`'s gap arguments — must resolve through
  `Space`; a bare numeric literal (0 and 1 stay allowed as the no-gap and
  hairline sentinels) is the same magic number `custom-spacing` flags
  anywhere else, and `.glimmer.go` files are skipped by that rule.
  `layoutGapBacklog` grandfathers the pre-existing debt, shrink-only.

### Variant gate

Rules: `variant-complete`.

A fourth sibling gate, **`TestVariantConformance`**
(`variant_conformance_test.go`), reads the live catalog registry rather
than source: every designer-facing widget needs at least one built-in variant,
every variant's `InspectorFields` must resolve to specs its base registers, no
override may pin a `Fields` member, and every `Style` spec must be surfaced by
some variant (or by a variant with empty `InspectorFields`, meaning "show
all"). Its `variantBacklog` follows the same shrink-only rule as the two above:
a failing widget that is not listed fails, and a listed widget that now
conforms (or no longer exists) fails as stale, so the sweep that fixes a widget
deletes its line. The rules are the pure function `variantProblems`,
unit-tested with synthetic variants, so a variant naming an unknown inspector
field is rejected without touching the registry. The rule itself is stated in
[Variants & styles](variants-and-styles.md).

### Catalog signal gate

Rules: `catalog-signals-resolve`, `value-input-output`.

A sibling gate, **TestCatalogSignalsConformance**
(catalog_signals_conformance_test.go), reads the live catalog registry
rather than source: every `Signals` entry must name a `Subscribe<Name>`
method that exists on the widget its `New` factory builds, every `Outputs`
`Subscribe`/`Accessor` name must be a real method, and every `Methods` entry
must exist with a matching parameter count. A designer wire emits
`Subscribe<Name>` into generated Go, so a phantom name is a compile error in
generated code. It has no backlog: a new mismatch must be fixed, not listed.

- **`TestValueInputsDeclareOutputs`** (`catalog_outputs_conformance_test.go`): every
  registered `inputs` or `datetime` widget that declares Inputs declares at
  least one Output, unless it is in `valueInputExemptions` with a reason.
  `TestValueInputsExemptionsAreLive` fails an exemption whose widget is gone or
  now declares Outputs.

### Catalog save-access gate

Rules: `catalog-save-access`.

**TestCatalogSaveAccess** (`catalog_saveaccess_conformance_test.go`) checks
that every catalog field is saved under its `Name`, against the live registry
(the blank imports fill it), so a field list built by a helper or shared by
several widgets is checked on each widget that registers it. For every
registered widget with a `New`, and every `FieldSpec` in its `Fields`,
`Features`, `Style`, each `ChildKinds[].Specs` and `catalog.CommonFields()`
(`FieldFunc` fields excepted), it requires:

1. a save access on the type `New` returns: an exported method `Set<Name>`
   with one non-variadic parameter that `Default`'s Go type is assignable to,
   else an exported field `<Name>` (possibly promoted) of such a type. An
   untyped nil `Default` is a finding;
2. that writing one sample value through `Set` on a fresh widget and through
   the save access on another leaves `Get` deeply equal on both. A panic on
   either path is a finding.

The sample is the other bool, another `Options` entry for a `FieldEnum`, else
a non-zero value built from the type's shape; an interface, func or
channel type is a finding. Inside a struct sample an exported func field is
left nil and does not count toward the struct being set; a func type reached
as the whole value — at the top level, or through a slice, pointer or array
element — remains a finding. A map sample holds one sampled entry. The test
logs how many fields it checked (over 500) and fails for every finding not in
the shrink-only
`catalogSaveAccessBacklog` (`catalog_saveaccess_backlog_test.go`, key
`<Widget>.<Name>`, value the finding).
`TestCatalogSaveAccessBacklogIsLive` fails a backlog key that names no
registered field or no longer fails, and `TestCatalogSaveAccessFires` proves
the rule bites on a synthetic widget under `-short`. The rule itself is
explained in [glimmer-files-and-catalog.md](glimmer-files-and-catalog.md#how-a-catalog-field-is-saved).


### Access gate

Rules: `access-honoured`.

**TestAccessConformance** (`access_conformance_test.go`) walks every
registered catalog widget and sorts it by its registration alone, `DataShape`
first. Fed-rows widgets (`DataShapeRows`, `DataShapeBoard`) are fed an
in-memory slice source and a recorder on every write path they offer; a
writer must let no insert, update, delete or move reach its source under
`AccessRead`. Own-value widgets (`DataShapeNone`, `DataShapeOptions`,
`DataShapeValue` with a `ReadOnly` feature or a `BindOutput`, excluding
navigation and action-only widgets by a registration rule) are driven with a
click, typing, Enter, Space and a drag: at `AccessWrite` a bind output or
change event must change, and under `AccessRead` neither may. Every
registered widget is also checked with `AccessHidden`: no layout space, no
hit at its would-be centre and no tab stop through the dispatcher. There is
no backlog and no exemption by name. The rule itself and the list of widgets
covered by their own tests are in
[rules.md](conformance/rules.md#access-honoured).

### Data-state gate

Rules: `data-state-distinguishable`.

**TestDataStateConformance** (`data_state_conformance_test.go`, at the
repository root) covers every `catalog.All()` widget that accepts a data
source — detected by a non-string `SetSource` method on the built instance,
whether declared directly or promoted from an embedded widget (Card through
Container, Checkbox through SelectableList, and the other promoted-source
widgets included). Each is built four times at the same size, theme and
fixed clock: a source that never answers, one that answers with no rows, one
that answers with an error, and one that answers with rows. Waiting, empty
and failed must paint three different pictures, and the waiting picture must
be substantial and high-contrast against empty on the area that actually
differs from the empty picture: at least 20,000 differing pixels and a 3:1
WCAG contrast ratio on that differing area (today's single Tree skeleton bar
fails both). A reload with a source that does not answer yet must keep the
rows painted — at least 90% of the rows picture's inked pixels must survive.
A source-accepting widget with no feeder in the check is a failure, not a
skip. Every covered widget passes: there is no baseline. Every source-bound widget reports its state through
`data.StateReporter` / `data.FetchState` (see
[Core widget model](core-widget-model.md#source-bound-widgets-report-their-data-state)).

### Glyph gate

Rules: `drawable-glyph`.

A sixth sibling gate, **`TestGlyphConformance`**
(`glyph_conformance_test.go`), checks that no string literal in shipped Go
source holds a character the bundled UI font (Geist Sans) cannot draw.
The fallback font ([rendering.md](rendering.md#text-and-fonts)) is there for
what people write, in Greek and common signs; any other rune the face has no
glyph for is drawn as the missing-glyph box ("tofu"), and the interface's own
text keeps to its own typeface. The box has already shipped three times (a `"✉"`
avatar, a `"▾"` menu button, `+`/`-` text where an icon exists), and
layout-comparing tests cannot catch it. The scan parses every non-test `.go`
file (including `.glimmer.go`) outside `cmd`, `docs`, `testdata`, `testutil` and
`editors/docx`, and requires `font.Face.NominalGlyph` to report a glyph for
every rune above U+007F. Fix a
flagged literal with an icon (`Button.SetIconName` / `Avatar.Icon`) or with
words. Like the gates above it is shrink-only: `glyphBacklog` maps `path:rune`
entries to reasons, a stale entry fails the test, and entries burn down —
never add.

### Icon gates

Rules: `icon-name-resolves`, `catalog-icon-resolves`, `icon-seam`,
`generated icon names are current`.

Three sibling gates lock the bundled icon set and its one resolve seam in.
Like the gates above they scan glimmer's own source (the catalog one reads
the registry), and all run under `-short`:

- **`TestIconNameConformance`** (`icon_conformance_test.go`) — every icon
  name named in shipped Go source must resolve in the bundled Material
  Symbols set: the semantic `theme.Icon*` constants and every non-empty
  string literal at an icon site (an `IconName`-style field, a
  composite-literal icon key, or a string argument to an icon setter). Its
  `iconBacklog` is shrink-only, keyed `path:name` with a reason and a
  staleness check — burn entries down by authoring the glyph or picking an
  existing one, never add.
- **`TestCatalogIconValuesResolve`** (`catalog_icon_conformance_test.go`) —
  the same rule over catalog registration data, which the literal scan
  cannot see: every `FieldIcon` default and every variant or descendant
  override on an icon field must name a glyph in the bundled set. Its
  `catalogIconBacklog` follows the same shrink-only idiom.
- **`TestIconsResolveThroughTheSeam`** (`icon_seam_conformance_test.go`) —
  one resolve seam: every icon resolution outside `theme/`, `themes/`,
  `icons/` and `cmd/` goes through `theme.Active().ResolveIcon` or
  `KnownIcon`, never `IconProvider.Get` to draw. Its `iconSeamBacklog` is
  keyed by file path, shrink-only until each listed file adopts the seam.

The rule `generated icon names are current` is the fourth gate:
`TestMaterialIconNamesAreCurrent` (`icon_names_conformance_test.go`) runs
`cmd/fetch-icons`'s generator logic in memory from the curated list (the list
and the pure generator live in `cmd/fetch-icons/iconnames`, so no network is
needed), compares the result with the committed
`icons/material/names_gen.go`, and checks the list against the SVG files in
`icons/material/assets/` one-for-one. A missing or extra asset, or a list
change without regenerating, fails with `go run ./cmd/fetch-icons` as the fix.

An unknown name is not a gap: every widget draws the missing-icon glyph
(`theme.IconMissing`) in the same slot, so the gates fail a miss rather than
letting it ship silently. The rule is stated in [Icons](icons.md).

### GPU texture gate

Rules: `gpu-texture-owner`.

A seventh sibling gate, **`TestGPUTextureConformance`**
(`gpu_texture_conformance_test.go`), enforces the GPU texture rule: every
glimmer render target is an unmanaged ebiten image, and `gpu/texture.go` is
the only file that creates one. The scan parses every non-test `.go` file
outside `cmd`, `docs`, `web`, `testdata` and `.github`, resolves each file's
own import of `github.com/hajimehoshi/ebiten/v2` (it may be renamed), and
fails any call to `NewImage`, `NewImageWithOptions`, `NewImageFromImage` or
`NewImageFromImageWithOptions` unless the file is `gpu/texture.go` — a
managed image created elsewhere shares an atlas page that can grow to 1 GB.
It also fails a `NewRenderTarget` whose body is not an unmanaged
`NewImageOptions` composite literal. It has no backlog: nothing is
grandfathered. Its scan function is unit-tested on two small sources — one
calling `ebiten.NewImage` under a renamed import (flagged), one calling
`gpu.NewRenderTarget` (clean).

The `texture budget` scenario in `cmd/gpu-parity` builds the measured garnish
layer mix onto a 1920 x 1009 layer and fails when `ebiten.ReadDebugInfo`
reports more than 4 x pow2(w) x pow2(h) per layer plus 128 MiB for the
stencil buffer and the source page; like the rest of the harness, it needs a
display and runs via `GLIMMER_GPU_PARITY=1 go test ./tests -run TestGPUParity`.

The `large rounded` scene in `cmd/gpu-parity` paints a half-transparent fill, a two-rounded-corners fill and width-1 and width-2 frame rings at split size on a 640 x 400 target and holds the GPU split render to the CPU single-path render within the harness's arc tolerance, with the frame rings asserted exact.

#### Dumping the GPU's pictures: `-dump` and `ebiten-compare`

The parity assertions compare the GPU against the CPU on one installed
Ebiten. To see what a *different* Ebiten does, `cmd/gpu-parity -dump DIR`
records instead of judging: it draws its own scenes and every registered
widget scene on the GPU backend and on the CPU backend, reads the pixels
back, and writes `DIR/gpu/<scene>.png`, `DIR/cpu/<scene>.png` and
`DIR/metrics.json`. Scenes are staged exactly as the scene sweep stages them
(`scenes.Place` for the one measure-and-place path, the page fill, and the
overlay pass), under the sweep's pinned clock, so two runs of one version
give the same bytes. `metrics.json` holds the Ebiten version from
`debug.ReadBuildInfo`, the graphics library, for each theme text style the
advance of a fixed set of strings (Latin, an accent, CJK, an emoji, a tab)
plus its line height and ascent, and the texture memory from
`ebiten.ReadDebugInfo` after the sweep. It is not a gate: no difference
fails it, a scene that panics is reported and the rest still run.

`cmd/ebiten-compare` takes two or more module versions as `path@version`:

```
go run ./cmd/ebiten-compare github.com/hajimehoshi/ebiten/v2@v2.9.9 github.com/hajimehoshi/ebiten/v2@v2.11.0-alpha
```

The first version is the baseline. For each version it copies glimmer's
`go.mod` and `go.sum` into a temporary directory, makes relative replace
paths absolute, sets the Ebiten replace there (with `go 1.26.0` and no
toolchain line), builds `cmd/gpu-parity` from the checkout with `-modfile`
and `-mod=mod`, and runs it with `-dump`. The checkout's own module files are
never written. Then it compares each version's pictures and metrics with the
first one's and writes `report.md` under `-out` (default: a fresh directory
under the system temp dir): per scene, GPU and CPU, the number of differing
pixels, the total and the worst channel delta, and for every scene that
differs a side-by-side PNG `<backend>-<scene>.png` holding the baseline, the
candidate and the magenta difference image. Metrics differences are listed
field by field (`textStyles[Body].advance.latin: 94 -> 97`). Giving the same
version twice must produce an empty report: `no scene differs`, `metrics.json:
identical`. It needs a display (the dump opens a window) and runs one window
at a time; on WSL `DISPLAY=:0` works.

The replace's left side is always the path glimmer's `go.mod` requires
(`github.com/hajimehoshi/ebiten/v2`), whatever path the version is read from,
so the fork (`github.com/ricochet2200/ebiten/v2@<pseudo-version>`) can be
compared too: a replace of a path that is not a dependency is ignored without
a word, which would compare the checkout with itself. The tool reports each
later version against the first only; to see two later versions against each
other, give the earlier one first. [Ebiten upgrade](ebiten-upgrade.md) has the
comparison of the three versions glimmer cares about.

#### Expected values that depend on the typesetting release

The Ebiten glimmer is built with decides which `go-text/typesetting` it links
(Ebiten 2.9.9 brings v0.3.0, newer Ebiten brings v0.3.5; glimmer and garnish
now build on TARGET and link v0.3.5), and the two shape the same font to
different advances. A test that pins a text width, a rune offset, a wrapped
line count, a picture or its hash therefore has one exact expected value per
release, chosen with `internal/typesetting`:

```go
want := typesetting.Pick(map[string]int{"v0.3.0": 46, "v0.3.5": 47})
```

`Pick` panics for a release it has no value for, so a new release is a decision,
not a silent pass; never widen a tolerance to cover both. Goldens that differ by
release keep the BASE file as it was and add a `_ts035` file beside it. The
probe reads the release from a measurement (a test binary carries no module
list), so a package that is itself under `canvas` cannot use it. The label
natural-width gate settles its release edge by measuring lost ink: it sums
coverage in the columns a natural width clips and fails only above
`clippedInkLimit = 0.5` fully inked pixels (a rounded advance's 6% edge pixel is
0.063 and passes; a clipped letter stem fails).

### Text-role gate

Rules: `text-reads-role`.

An eighth sibling gate, **`TestUITextReadsARole`**
(`type_conformance_test.go`), enforces that every piece of UI text reads a
theme text role ([Contributing](contributing.md#styling-rules-for-widget-code),
[Text units](text-units.md)). It parses every non-test `.go` file under the
repository root and reports `path:line: rule: message` for four rules:

- `scaled-text` — a call to `render.DrawUITextScaled`,
  `DrawUITextBoldScaled`, `MeasureUITextScaled`, `UICaretOffsets`,
  `UILineHeightAtScale`, `UIBaselineAtScale`, `MainLineHeightAtScale`,
  `MainBaselineAtScale`, `MeasureTextWidthScaled` or `BaseEm`. A size
  constant such as `flowCountScale` is caught here, at its use.
- `raw-font-size` — a `render.TextAttr` composite literal whose `FontSize`
  or `EmPx` is not a selector ending in `.FontSize` (a `theme.TextStyle`'s
  size): a literal, a constant, arithmetic or `render.BasicTextHeight` fails.
- `size-constant` — a `const` with a Font / Text / Title / Label word whose
  name ends in `Size` or `Scale`, with a numeric initialiser
  (`clockHaloRingScale` is geometry and passes).
- `mono-reference-text` — a call to `render.DrawBasicText` or
  `render.MeasureTextWidth` (the monospace reference face).

Excluded are the type system itself (`render/`, `canvas/`, `gpu/`, `theme/`,
`themes/`), tools and harnesses (`cmd/`, `scenes/`, `tests/`, `testutil/`,
`headless-render/`, `imagediff/`, `examples/`) and `editors/` except its
chrome files (`chrome_type.go`, `completion_popup.go`, `find.go`,
`hover_popup.go`): the rest of `editors/` is the document scale, 1.25 × the
Body em, which reaches the scaled API by design. A line carrying
`// conformance:ignore <rule> <reason>` (same line or the line above) is
skipped for that rule; a directive with no reason is not honoured. Like the
gates above it is shrink-only: `typeBacklog` maps `path:rule` keys to
reasons, a listed finding passes, an entry with no finding fails as stale
("remove it"), and entries burn down — never add one to pass a new widget.
`TestUITextReadsARoleFlags` runs the checker over in-memory fixtures for
every flagged and not-flagged case.

#### A note on scope

glimmer's own conformance test checks only the **structural doc/invariant**
convention above. The *widget-styling* gates — `raw-color` (Blocking),
`magic-geometry` (Blocking), `custom-spacing` (a literal where
`Space(mult)` belongs, now widened to the spacing scale: it also flags a
spacing-named constant that bypasses the `Space` grid without a
deliberately-fixed mark; Blocking), `named-spacing` (a `Space(<literal>)`
layout gap or container inset that should carry the role name for its
units; Advisory, ratcheted per-file so it only burns down),
`state-layer-opacity` (a bare number where
a `render` constant belongs; Blocking), `single-active-signal` (a checked or
selected state painting a fill plus an outline or ring on the same rect;
Blocking), `hand-drawing` (direct painting in a host widget or page:
`render.Draw*`, `vector.*` and ebiten paint methods; Blocking) and
`child-host-contract` (a container overriding some but not all of
`AddChild` / `InsertChild` / `RemoveChild`; Blocking), `single-primary` (more
than one Filled button in a container; Advisory), `action-run` (three or more
labelled, contained buttons side by side; Advisory), `icon-first-action` (a
labelled button whose verb the host's vocabulary maps to an icon, in dense
chrome; Advisory), `icon-needs-label` (an icon-only button whose glyph the
vocabulary does not know; Advisory), `icon-button-tooltip` (an icon-only
button with no `Tooltip`; Advisory) and `button-area-budget` (Filled buttons
covering too much of a page; Advisory) — are **not** in this file. They
live downstream in a host conformance package, because glimmer must never
import a consumer and those shared checks are hosted where they can scan both
framework and host source. So when contributing to glimmer, expect the
styling rules to be enforced from a host's CI rather than from
`conformance_test.go`. The rules themselves are stated in
[Contributing](contributing.md).
The six button rules walk a laid-out page rather than scan source.
The complete list, with what each rule misses, is garnish's
`docs/kb/conformance/rules.md`.

### Clock gate

Rules: `widget-reads-clock`.

A sibling gate, **`TestWidgetCodeReadsTheClock`**
(`clock_conformance_test.go`, package `glimmer_test`, at the repository
root), enforces that widget code never reads the wall clock directly:
every non-test `.go` file under the ten widget packages (`charts`,
`datetime`, `dialogs`, `dock`, `editors`, `files`, `graphs`, `inputs`,
`menus`, `uml`), recursively and skipping `testdata`, reads `clock.Now()`
(`github.com/ricochet2200/glimmer/clock`) instead. Any selector
`time.Now`, `time.Since` or `time.Until` — called or not, and through a
renamed `time` import — fails one line per finding. `dispatch`, `dnd` and
`data` are out of scope: input event stamps and cache ages, not widget
code. The gate has no backlog and no ignore directive; there is nothing
to grandfather. `TestWallClockReadsFlags` unit-tests the scan
(`wallClockReads`) on in-memory sources for every flagged and
not-flagged case.

### Painted-text gate

Rules: `widget-reports-painted-text`.

A sibling gate, **`TestTextPaintersReportTheirText`**
(`text_painter_conformance_test.go`, package `glimmer_test`, at the
repository root, running under `-short`), requires every widget that paints
text itself to implement `core.TextPainter` (see
[core-widget-model.md](core-widget-model.md#text-a-widget-paints-itself)),
so a host's page checks can judge that text without drawing. Over the ten
widget packages together, a widget type (exported or not; widget-ness is
the composition gate's cross-package fixpoint) is a text painter when one of
its methods calls a `render.Draw…Text…` function (`DrawUIText`,
`DrawUITextBold`, `DrawRichStyledText`, …) directly, or calls a package-level
function of the same package whose body does (one level). A generic receiver
(`pickerShell[V]`) matches by its base type name. A text painter must declare
`PaintedText()` itself or embed a type that does (Chip and RecordButton
inherit Button's, Link inherits Label's). A finding reads
`<pkg>/<Type>: paints text (<file>:<line> render.<Fn>) but has no
PaintedText`.

Pre-existing painters sit in `textPainterBacklog`, shrink-only: an entry
that stops firing fails as stale, and `TestTextPainterBacklogCeiling` fails
when the backlog grows past `textPainterBacklogCeiling` (the ceiling only
goes down). `TestTextPainterRuleFixtures` unit-tests the scan
(`textPainterFindings`) on in-memory sources: flagged direct and one-level
painters, and unflagged reporters, embedders of a reporter, and non-widget
structs.

### Row-alignment check

`layoutcheck.MisalignedRows(root core.Widget) []Finding` finds a row whose
items do not line up. In a horizontal row, a single line of text, an icon or
a button beside another single item must have its vertical centre within 2px
of that item's. Each item is measured by its alignment box:

- text by its own painted line (`core.TextPainter.PaintedText`, `NaturalH`),
  not by its widget's bounds;
- a field by its bounds less its `core.AlignBoxer` insets — measuring a
  ComboBox by its chevron, or a field by its full height, gives false alarms;
- a button by its frame;
- an avatar by its frame;
- anything else by its bounds.

Skipped: text of more than one line, stacked text, items taller than 64px,
invisible widgets, and widgets on a diagram or graph canvas.

`TestLayoutcheck_AllScenes` in `tests/` runs it over every registered scene,
laid out at its own size. Exceptions are listed in `knownMisaligned` with a
bug id as the reason; a listed scene that no longer fails fails the test, as
the other backlogs in this repository do. A true finding is fixed in the
widget; the tolerance is not widened.

### CLAUDE.md gate

Rules: `claude-md-pointer`.

A sibling gate, **`TestClaudeMdIsAPointer`**
(`claudemd_conformance_test.go`, package `glimmer_test`, at the repository
root), keeps `CLAUDE.md` a pointer to the knowledge base. It runs under
`-short` and fails when `CLAUDE.md` has more than 15 non-blank lines, does
not contain `docs/kb/index.md`, names a backticked path (a token containing
`/` or ending in `.md`, apart from `./...`) that does not exist, has a list
item, or has more than one `# ` or more than one `## ` heading. The reason: a
model reads CLAUDE.md first, so a rule written there forks the kb. Every rule
lives in `docs/kb`, and CLAUDE.md only points at `docs/kb/index.md`.

### Documentation link gate

Rules: `documentation-links-resolve`.

A sibling gate, **`TestDocsLinksResolve`**
(`docs_links_conformance_test.go`, package `glimmer_test`, at the repository
root), checks every relative markdown link, image link and reference-style
definition in `docs/**/*.md`, `README.md` and `CLAUDE.md`: the target must be
an existing file inside the repository, and any `#anchor` must match a heading
in the target (GitHub slug rules). Absolute URLs, `mailto:` and links inside
fenced or inline code are skipped. Everything under `docs/kb`, plus `README.md`
and `CLAUDE.md`, must be clean; `docs/notes` is historical working notes held
to an exact shrink-only backlog (`docsNotesBrokenLinks`, currently 83 broken
links across six files) that fails when a file gains links, drops below its
recorded count, or is unlisted. **`TestDocsLinksResolveDetectsBroken`** is its
in-memory self-test showing a broken file link and a broken anchor are both
reported.

### Documentation identifier gate

Rules: `documentation-names-real-identifiers`.

A sibling gate, **`TestDocsNameRealIdentifiers`**
(`docs_identifiers_conformance_test.go`, package `glimmer_test`, at the
repository root), checks the knowledge base's own identifiers and paths. Every
inline-code span under `docs/kb` of the form `pkg.Name`, where `pkg` is a
glimmer package name, must name an exported identifier of that package; and
every repository-relative `.go` or `.md` path in inline code must exist. Bare
identifiers without a package qualifier are not checked, filename-like spans
and fenced code blocks are skipped, and there is no `docs/kb` backlog: pages
are fixed rather than grandfathered. It runs under `-short`.
**`TestDocsNameRealIdentifiersDetectsBroken`** is its in-memory self-test
showing that `pkg.Missing` and a missing file path are both reported.

### Documentation page gate

Rules: `catalog-widget-has-page`.

A sibling gate, **`TestEveryCatalogWidgetHasAPage`**
(`docs_pages_conformance_test.go`, package `glimmer_test`, at the repository
root), checks that the widget reference covers what ships: every widget in
`catalog.All()` with a catalog category has a page directory under
`docs/kb/widgets/`, matched by the kebab-case naming convention the existing
pages follow (`BadgeOverlay` → `badge-overlay`; `widgetPageNames` holds only
the exceptions the convention cannot derive), and no index page there is a
stub — fewer than three sentences of prose and no field or variant table. It
runs under `-short` (it reads the checked-in docs, nothing else).
**`TestWidgetPageKebab`** pins the naming convention and
**`TestWidgetPageStubRule`** is the in-memory self-test showing a seeded
one-liner is a stub while three sentences of prose or a field table is not.

### Source hygiene gates

Rules: `formatted with gofmt`, `constructors are New`, `no reflection in the framework`.

The root source gates share `trackedGoFiles` in
`tracked_go_files_test.go`, which walks the repository tree once per test
binary and parses every tracked `.go` file with comments. They run under
`-short`, as do the composition, spacing, variant, catalog, glyph, icon, GPU
texture, text-role, clock, painted-text and doc-conformance gates.

- **`formatted with gofmt`** — `TestGofmtClean` requires every tracked Go
  file, tests and generated output included, to equal `go/format.Source` of
  itself. `TestGofmtCleanFixtures` runs the check over clean and dirty
  in-memory sources. A failure lists the files and says to run `gofmt -w`.
- **`constructors are New`** — `TestNoMakeConstructors` flags an exported
  top-level `func Make[A-Z]...` in a non-test file outside the review-mutant
  location (`inputs/<widget>_mut_<op>.go`). `TestNoMakeConstructorsFixtures`
  feeds clean constructors, tests, methods, review mutants and a violating
  `Make*` function.
- **`no reflection in the framework`** — `TestNoReflectInFramework` forbids
  non-test files from importing `reflect`, except the allow-list:
  `cmd/genfieldcodec` (a build-time generator) and
  `icons/svg/internal/oksvg` (vendored upstream SVG reader). The generator
  entry is exact: it fails until removed if its directory no longer imports
  `reflect`. The vendored entry stays listed because a vendor refresh can
  change its imports. `TestNoReflectInFrameworkFixtures` covers framework
  imports, test files, allow-listed generators, string mentions and stale
  entries.

### Headless renders need a theme

With no theme installed every token is zero, so a render succeeds and returns
a blank image. A headless render test calls `theme.SetTheme(themes.Light())`
first and asserts ink — pixels that differ from the image's most common
colour. A render test without an ink assertion is a fake gate.

### The CPU rasterizer is test truth

Every test and every shot tool draws on `canvas.NewCPUSurface`, never on the
GPU. GPU and CPU agreement is tested by `cmd/gpu-parity` and by the env-gated
`TestGPUParity` in `tests/gpu_parity_test.go`, which runs only with
`GLIMMER_GPU_PARITY=1`. For a paint bug that may depend on the backend,
extend the parity scene instead of eyeballing the app.

### Rule names

Every gate is a named rule listed in [the rule index](conformance/rules.md);
mci files one Conformance ticket per rule from it. The registry is
`gateRules` in `rules_index_test.go`, and `TestGateRulesIndex` keeps the
registry, the index and the `Rules:` lines above in step.

### Checks only get stronger

When a check raises false alarms, make it more exact: judge what the built
widget carries, and compare with what the file declares. Then fix what the
sharper check finds. Never delete or relax a check.

### Backlogs and ignore directives

Rules: `backlogs are exact`, `ignore directives name a rule and a reason`.

A backlog is a shrink-only list of known findings, and it is exact in both
directions: an unlisted finding, a count above or below the listed one, and an
entry whose finding is gone all fail the gate. Every backlog is registered in
the `backlogs` slice in `backlog_conformance_test.go` with a ceiling constant
next to it, and `TestEveryBacklogIsExact` fails when one grows past its
ceiling and asks you to lower the ceiling when one shrinks. See
[rules.md](conformance/rules.md#backlogs-are-exact).

The one deliberate-exception mark is
`// conformance:ignore <rule-name> -- <reason>`: the rule name must be a rule
in the index (or one of garnish's rules, `custom-spacing` and
`magic-geometry`), the reason must be non-empty, and the directive reaches the
line it is on or the declaration it precedes. `TestIgnoreDirectivesHaveReasonAndBudget`
fails a malformed directive and a per-rule count above its budget in
`ignoreBudget`. See
[rules.md](conformance/rules.md#ignore-directives-name-a-rule-and-a-reason).

## The clipped-content gate

`scenes/all` `TestNoSceneClipsContent` (runs under `-short`) places every
registered scene with `scenes.Place` — the same measure-and-place path
`scenes.Render` draws — and runs `testutil.ClippedContent` over it. That walk
reports every visible child that extends past a visible parent on an axis the
parent does not scroll (a parent reports scrolling through `ScrollsX` /
`ScrollsY`). The test fails on any finding except scenes in its
`clipsOnPurpose` allowlist: scenes that demonstrate overflow (the layout
shrink shots), badges that hang off their anchor's corner, and Tree scenes
whose rows the Tree scrolls itself. Each entry carries a one-line reason; fix a
new finding at its cause (a larger canvas, `OverflowY` Auto on the tall page, a
stretch Label) rather than adding to the list.

## Running the tests

Rules: `editors-browser-build`.

The full suite:

```sh
go test ./...
```

The fast inner-loop run:

```sh
go test -short ./...
```

`-short` runs every source-only conformance gate in the root package: they
all read the shared parsed tree (`trackedGoFiles`, parsed once per test
binary), so enabling them adds AST scans, not extra tree walks or parses.

Measured on the development machine on 2026-12-22 with `-count=1`:
`go test -short -count=1 .` took about 6.81 s for the test binary (9.24 s
wall) before this change, and about 5.36 s (8.93 s wall) after every
source-only root gate moved onto the shared parsed tree and stopped skipping
under `-short`. That is below the 60-second target; sharing one parse meant
enabling the gates also removed the duplicate tree walks older backlog
checks were doing under `-short`.

A further check, `TestEditorsGolangBuildsForBrowser` in
`browser_build_conformance_test.go`, vet-checks `./editors/golang/` for
`GOOS=js GOARCH=wasm` so the Go editor stays compilable in the browser
build. It runs only in a full `go test ./...` because it shells out to the
Go toolchain.

### Gates that still skip under `-short`

Only these tests skip under `-short`; each needs something a source scan
does not:

- **`TestEditorsGolangBuildsForBrowser`** (root package,
  `browser_build_conformance_test.go`) — runs the external `go vet` toolchain
  for `js/wasm`; there is no `go` command in the browser build itself.
- **`TestGlimmerBuildsFor32BitInt`** (root package,
  `int32_build_conformance_test.go`) — rule `int32-build`. — runs `go build ./...` with
  `GOOS=windows GOARCH=386 CGO_ENABLED=0`, a target with a 32-bit int, so
  TinyGo's 32-bit wasm int cannot silently overflow (the constant
  3600000000000 in `inputs/gantt_timescale.go`). Runs only in a full
  `go test ./...` because a cold build takes over a minute.
- **`TestGlimmerBuildsWithTinyGo`** (`tests/tinygo`): compiles every package an
  app can import with TinyGo, which takes minutes. It also skips where `tinygo`
  is not installed.
- **`cmd/widget-shots` screenshot gates**
  (`TestEveryProducerHasACommittedShot`, `TestEveryProducerHasACommittedDarkShot`,
  `TestCommittedShotsAreCurrent`, `TestCommittedDarkShotsAreCurrent`,
  `TestNoTwoShotsRenderIdentically`, `TestSubjectsStayOffTheCanvasEdge`) —
  need the committed PNG set and render every scene through the CPU
  rasteriser.
- **`TestTokensGenDrift`** in `theme` — runs the external generator `go run
  ./cmd/gentokens`.
- **`tests.TestGPUParity`** — the windowed GPU parity harness, also gated on
  `GLIMMER_GPU_PARITY=1`; needs the GPU.
- **`TestTree_CellFitAcrossWidthsAndTextShapes`** in `inputs` — the exhaustive
  cell-fit layout sweep over a few thousand trees on the CPU; its `-short`
  stand-in `TestTree_WrappedCellFitsTheRowItWasMeasuredFor` asserts the same
  invariant over the reported shapes.

Other `testing.Short()` uses shrink sweep sizes rather than skipping: the
`diagram/view` and `diagram/mermaid` sweeps, the merge3 fuzz sweeps, and the
input layout sweeps still run under `-short` with fewer seeds or cases.

The editors sweeps shrink the same way, through the `shortCount(full, short)`
helper in `editors/short_sweeps_test.go` (the `coSeeds` exception keeps its own
branch because it also reads `GLIMMER_COEDIT_SEEDS`). `TestApplyIncoming_TakesAnyChange`
runs `incomingTakesAnyShort` (100) seeds instead of 3000, `TestSaveKeepsWhatTheReaderSees`
runs 400 seeds instead of 3000, `TestApplyIncoming_PlainTextBlankLines` runs
`incomingPlainTextShort` (60) cases instead of 1000, and `TestMergeReview_Laws` runs
`mergeReviewLawsShort` (500) iterations instead of 20000 (the same `rand.NewSource(1)`
stream, so the short run is the first 500 cases). `TestTableBreaksNoWord` uses widths
`{1100, 320}` instead of `{1100, 700, 560, 420, 320}`, and `TestWidePictureFitsTheText`
uses widths `{480, 360}` at both scales instead of `{480, 360, 480}`. The co-edit loops
use named short sizes (`coEditActionsShort` 15, `coEditConvergeActionsShort` 15,
`coEditConcurrentShort` 10, `coEditSavesLoseNothingShort` 8, `coEditAloneStepsShort`
30, `coEditAlonePhaseShort` 10, `coEditAloneRedoShort` 20, `coEditKeepsOrderLongShort`
6). `TestDiscussionCommentBodyNeverShorterThanItsText` steps the width by
`DiscussionStepShort` (8) instead of 1, and the caret sweeps use
`caretFullLineStepShort` (4) and `caretTabStepShort` (8); each stepped sweep still
checks its upper endpoint (900, 239 and 259) under `-short`, and without `-short`
the discussion sweep covers every width 320..900 and both caret sweeps every width
in their full ranges. `coSeeds` plays seeds 0..3 plus the 9 found regression seeds
under `-short` (0..149 plus the 9 found seeds in a full run) — the found seeds always
run. The picture fixtures (`sharedTestPicture` through `picturePages` in
`picture_fit_test.go`) and the parsed co-edit sources (`parsedSource` in
`merge_coedit_test.go`, cloned per peer, never mutated) are built once per test binary
and shared; editors, widgets, UI scale, the clock and dispatchers are still built
fresh in each test. `TestEditorsShortSweepsRunASubset` pins every named short size at
its literal reduced value and above zero (and every short width slice non-empty and
positive). These editors tests stay serial because they set the UI scale, the clock
and the dispatcher.

The 1294.1 Step 11 cuts reduced the merge3 sweeps (`shortCount(4000, 400)`,
`shortCount(1500, 400)`, `shortCount(600, 100)`), the review fuzz sweeps
(`shortCount(2000, 200)`, `shortCount(1500, 150)`), the suggest_sync sweeps
(`shortCount(600, 100)`, `shortCount(1500, 150)`), and the table_cell widths and
steps (`TestTableCellPictureFits` `{900, 300}`, `TestBlankCellIsACell` `{500, 1}`,
`TestCaretAtAFullLine` step 2, `TestCaretAfterATab` step 4). The 1294.2 reductions
added here lower the named counts above, drop the middle table width
(`TestTableBreaksNoWord` `{1100, 320}`) and the repeated scale-2 picture width
(`TestWidePictureFitsTheText` `{480, 360}` at both scales), widen the discussion and
caret steps while keeping both endpoints, share the test pictures and parsed co-edit
sources once per test binary, and reuse each `person` frame surface at the same size.

### Continuous integration

Rules: `ci-fetches-siblings-and-gates`.

GitHub Actions (`.github/workflows/ci.yml`) checks glimmer out into `glimmer/`
with Git LFS off, then runs `.github/clone-siblings.sh` in every job that runs
Go. The script reads `go mod edit -json` for `replace ... => ../<name>`
entries and shallow-clones each public sibling from
`https://github.com/${{ github.repository_owner }}/<name>` at its main branch,
repeating for the siblings' own go.mod files. The sibling list therefore comes
from go.mod, not from a committed list in the workflow, and a sibling change
that breaks glimmer turns CI red on purpose.

CI restores `glimmer/.git/lfs` with `actions/cache` keyed by a hash of
`git lfs ls-files -l` before `git lfs pull`, and fails if a tracked `*.png`
under a `testdata` directory is still an LFS pointer. On Linux it installs
Ebiten's X11/OpenGL/ALSA build packages and runs under `xvfb-run -a`: `go
build ./...`, `go vet ./...`, the full `go test ./...`, the race detector on
`catalog`, `core`, `data`, `files/watch`, `undo`, `theme` and `lsp`, and a
`GOOS=js GOARCH=wasm` build of the browser packages. A Windows job runs the
sibling script, `go build ./...` and `go vet ./...`. The mutation job
(`workflow_dispatch` only) runs a pinned gremlins with per-package efficacy and
mutator-coverage thresholds. Failing conformance fails CI; that is the
enforcement gate.

The `tinygo` job installs the TinyGo version `docs/kb/tinygo.md` names, checked
against a SHA-256 written in the workflow, and runs
`TestGlimmerBuildsWithTinyGo`. `TestCIBuildsWithTinyGo` in
`ci_conformance_test.go` keeps the job there. See
[TinyGo builds](tinygo.md#what-is-checked) for what the test does and does not
prove.

The `diagram/view` random sweeps (`TestBlockView_RulesOnRandomGrids`,
`TestArchitectureView_RulesOnRandomDiagrams`, `TestC4View_RulesOnRandomRows` and
`TestLayeredView_RulesOnRandomDiagrams`) share the `sweepSeeds` helper: under
`-short` with `ROUTE_SEEDS` unset they run every 16th seed (a range of fewer than 16
seeds runs whole), while without `-short`, or when `ROUTE_SEEDS` is set, the sweeps run
the full range. `TestBlockView_RandomDiagrams` runs 40 trials under `-short`, and only
the first of them at both widths in both themes: every later trial is built,
measured, drawn and audited at one width in one theme. `TestShortSweepsRunASubset`
pins the seed behaviour.

Some corpus passes there are also cheaper. Under `-short`, `TestGantt_Corpora`
and `TestC4View_Corpus` run their layout checks at one width in one theme, and
`TestSeqView_Corpora` checks the half width in one theme. `shortWidths` keeps only the
first width under `-short` and **ignores `ROUTE_SEEDS`**: it has eight callers
(`architecture_test.go`, `block_test.go`, `c4_test.go`, `chart_test.go`,
`gantt_test.go`, `layered_rules_test.go`, `mindmap_test.go`, `sankey_test.go`), a
`-short` run with `ROUTE_SEEDS` set depends on exactly what they run, and it must not
gain callers or change. A new reduction goes through `sweepSeeds`, `sweepCorpus`,
`corpusLeastOf` or `corpusFloor`.

`sweepCorpus` (in `helpers_test.go`) is the file list of a corpus pass. Without
`-short`, or with `ROUTE_SEEDS` set, it returns the files it is given. Under `-short`
with `ROUTE_SEEDS` unset a directory of 40 files or more (`corpusSmall`) gives every
8th file (`corpusStride`), starting with the first; a smaller one (pie, sankey) is read
whole. It answers two values: the files it keeps, and whether it stepped over any of
them. The corpus loaders of the architecture, block, C4, chart, class, ER, flowchart,
Gantt, mindmap, sequence and state passes read their globs through it, so every test
that reads one of those loaders reads the same subset; `TestMindLayout_Corpus` globs
the mindmap corpus directories itself rather than through `mindCorpus`, and so still
reads all of their files under `-short`. The large
directories are numbered in
the order of the documents they were taken from or generated in, and neighbours differ
in a word or an option, not in the constructs they use, so the files kept cover what
the ones stepped over do. `corpusLeastOf(least, stepped)` is the matching floor for the
checks that the corpus was found at all: `least` as it stands, and two thirds of what
`sweepCorpus` keeps of it — never less than one — only where `stepped` says that glob
lost files. A directory read whole keeps its floor untouched, so a pass over a small
corpus (sankey: its two directories hold 14 and 32 files, both below `corpusSmall`)
asserts the same number it asserts without `-short`. The floors a `drawn` count reads
(`TestArchitectureView_Corpora`, `TestBlockView_Corpora`, `TestMindmap_Corpora`) count
drawings, not files found, so they go through `corpusFloor(full, short, reduced)`
instead: the full floors (800, 400 and 200) without `-short`, today's `-short` floors
(249, 277 and 145) under `-short` with `ROUTE_SEEDS` set, and the reduced floors
(32, 36 and 20) only under `-short` with `ROUTE_SEEDS` empty, where the pass runs
over the subset `sweepCorpus` kept. No floor is lowered with a raw `testing.Short()`
branch. `TestShortCorpusPassesRunASubset`
pins all of this under `-short`: the reduced set, element by element, with
`ROUTE_SEEDS` set to `""`, and the full input with `ROUTE_SEEDS` non-empty, the floor
with a glob stepped over and with one read whole, the floor of a `least` too small
to shrink, and `corpusFloor`'s `-short` and reduced values in both `ROUTE_SEEDS`
modes (the full floor is only reachable without `-short`).

In every mode, `TestLabels_ClearOfLinesAndLabels` and
`TestRoutes_NeverThroughAGroupTitle` read one shared audit (`graphAudits`), and the
wiki flowcharts are built once for three tests. That second fixture is
`wikiFlowcharts` (in `flowchart_test.go`): for each wiki flowchart, built under the
light theme and settled at width 800, it keeps the document, the counts of the graph's
nodes and edges, the node positions as built, the size, whether it drew anything,
whether its summary is the document's and its route audit: numbers, not the figure,
which is unmounted when the first test to ask ends. `TestFlowchartView_WikiCorpus`
checks the counts, size and summary from it (and without `-short` builds each
flowchart again in the dark theme), `TestFlowchartView_Deterministic` compares its
positions with one fresh build, and `graphAudits` takes the audit of every `wiki/`
diagram from it. `TestWikiFlowchartsAreBuiltOnce` pins that the fixture is built once
however often it is asked for. `TestArchitectureView_Corpora` and
`TestBlockView_Corpora` build each figure once per theme and settle it at both
widths. The pure layout tests `TestMindLayout_Shapes`, `TestArchPlace_RandomDiagrams`,
`TestSeqLayout_Random`, `TestSeqLayout_Corpus` and the route tests
`TestRoute_EveryPairOfSides`, `TestRoute_OnALattice`,
`TestRoute_FacingSidesAreStraight`, `TestRoute_SidesSideBySide`,
`TestRoute_BesideABox`, `TestRoute_ThroughASmallBox`,
`TestRoute_AHeadingMakesWay` and `TestRoute_ThroughTheMiddleOfABox` run in
parallel. The route tests take their separations from `routeTokens`, the light
theme's tokens built once, so they neither read nor set the active theme;
`TestRouteTokensAreBuiltOnce` pins that it is built once. A test there that
builds a widget or touches the theme or the clock stays serial.

## What this buys you

As a user, the layering is why glimmer's invariants are trustworthy: a property
written in a doc comment isn't aspirational prose — the gate guarantees it's
*present*, and the invariant tests guarantee representative cases *hold*. As a
contributor, keeping the gate green is non-negotiable: a change that adds a
stateful type without documenting its invariant, or drops a package's `doc.go`
invariant line, will not merge.

## See also

- [Core widget model](core-widget-model.md) — the widget contract the
  `testutil` fakes implement and the invariants assert over.
- [Contributing](contributing.md) — the full set of conventions the gate (and
  a host's downstream gate) enforces.
- [Architecture](architecture.md) — the package graph the gate walks.
