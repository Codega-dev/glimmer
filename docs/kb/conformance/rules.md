# glimmer conformance rules

Each rule is a gate test in the repository root plus its helper tests: the fixture, ceiling, backlog-is-live and scan-flags tests. This page is the rule index that mci reads to keep one Conformance ticket per rule. The registry is `gateRules` in `rules_index_test.go`, and `TestGateRulesIndex` keeps this page and the registry in step.

The columns are: Scope is the Go package pattern from the workspace root; Check is `<dir>:<Function>`, the gate test, where `.` is the repository root; Backlog is `listed` when the gate's shrink-only backlog maps hold any entry, `empty` otherwise, never a count; and Page is the section of testing-and-conformance.md that explains the gate. Every glimmer rule is Blocking: each gate fails with `t.Errorf`.

## Rule index

| Rule | Severity | Scope | Check | Backlog | Page |
|---|---|---|---|---|---|
| `package-doc` | Blocking | `glimmer/...` | `.:TestDocConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#the-conformance-test) |
| `composite-declares-build` | Blocking | `glimmer/...` | `.:TestCompositionConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `tree-has-source` | Blocking | `glimmer/...` | `.:TestTreeBindingsConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `build-no-receiver-assign` | Blocking | `glimmer/...` | `.:TestGlimmerBuildReceiverAssignments` | empty | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `build-no-runtime-state` | Blocking | `glimmer/...` | `.:TestBuildNoRuntimeStateWrites` | empty | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `build-dialog-conventions` | Blocking | `glimmer/...` | `.:TestBuildDialogConventions` | listed | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `pill-candidate` | Blocking | `glimmer/...` | `.:TestPillCandidateConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#composition-and-bindings-gates) |
| `build-gap-token` | Blocking | `glimmer/...` | `.:TestBuildLayoutGapsAreTokens` | empty | [testing-and-conformance.md](../testing-and-conformance.md#spacing-gates) |
| `named-spacing-role` | Blocking | `glimmer/...` | `.:TestNamedSpacingRoles` | listed | [testing-and-conformance.md](../testing-and-conformance.md#spacing-gates) |
| `themed-spacing-constant` | Blocking | `glimmer/...` | `.:TestSpacingConstantsAreThemed` | empty | [testing-and-conformance.md](../testing-and-conformance.md#spacing-gates) |
| `variant-complete` | Blocking | `glimmer/...` | `.:TestVariantConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#variant-gate) |
| `catalog-signals-resolve` | Blocking | `glimmer/...` | `.:TestCatalogSignalsConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#catalog-signal-gate) |
| `value-input-output` | Blocking | `glimmer/...` | `.:TestValueInputsDeclareOutputs` | listed | [testing-and-conformance.md](../testing-and-conformance.md#catalog-signal-gate) |
| `catalog-save-access` | Blocking | `glimmer/...` | `.:TestCatalogSaveAccess` | listed | [testing-and-conformance.md](../testing-and-conformance.md#catalog-save-access-gate) |
| `access-honoured` | Blocking | `glimmer/...` | `.:TestAccessConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#access-gate) |
| `data-state-distinguishable` | Blocking | `glimmer/...` | `.:TestDataStateConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#data-state-gate) |
| `drawable-glyph` | Blocking | `glimmer/...` | `.:TestGlyphConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#glyph-gate) |
| `icon-name-resolves` | Blocking | `glimmer/...` | `.:TestIconNameConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `catalog-icon-resolves` | Blocking | `glimmer/...` | `.:TestCatalogIconValuesResolve` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `icon-seam` | Blocking | `glimmer/...` | `.:TestIconsResolveThroughTheSeam` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `generated icon names are current` | Blocking | `glimmer/...` | `.:TestMaterialIconNamesAreCurrent` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `doc screenshots match the catalog` | Blocking | `glimmer` | `.:TestDocScreenshotsMatchCatalog` | empty | [testing-and-conformance.md](../testing-and-conformance.md#doc-screenshot-drift-check) |
| `gpu-texture-owner` | Blocking | `glimmer/...` | `.:TestGPUTextureConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#gpu-texture-gate) |
| `text-reads-role` | Blocking | `glimmer/...` | `.:TestUITextReadsARole` | empty | [testing-and-conformance.md](../testing-and-conformance.md#text-role-gate) |
| `widget-reads-clock` | Blocking | `glimmer/...` | `.:TestWidgetCodeReadsTheClock` | empty | [testing-and-conformance.md](../testing-and-conformance.md#clock-gate) |
| `widget-reports-painted-text` | Blocking | `glimmer/...` | `.:TestTextPaintersReportTheirText` | listed | [testing-and-conformance.md](../testing-and-conformance.md#painted-text-gate) |
| `editors-browser-build` | Blocking | `glimmer/editors/golang` | `.:TestEditorsGolangBuildsForBrowser` | empty | [testing-and-conformance.md](../testing-and-conformance.md#running-the-tests) |
| `int32-build` | Blocking | `glimmer/...` | `.:TestGlimmerBuildsFor32BitInt` | empty | [testing-and-conformance.md](../testing-and-conformance.md#running-the-tests) |
| `claude-md-pointer` | Blocking | `glimmer` | `.:TestClaudeMdIsAPointer` | empty | [testing-and-conformance.md](../testing-and-conformance.md#claudemd-gate) |
| `documentation-links-resolve` | Blocking | `glimmer` | `.:TestDocsLinksResolve` | listed | [testing-and-conformance.md](../testing-and-conformance.md#documentation-link-gate) |
| `documentation-names-real-identifiers` | Blocking | `glimmer` | `.:TestDocsNameRealIdentifiers` | empty | [testing-and-conformance.md](../testing-and-conformance.md#documentation-identifier-gate) |
| `catalog-widget-has-page` | Blocking | `glimmer` | `.:TestEveryCatalogWidgetHasAPage` | empty | [testing-and-conformance.md](../testing-and-conformance.md#documentation-page-gate) |
| `formatted with gofmt` | Blocking | `glimmer/...` | `.:TestGofmtClean` | empty | [testing-and-conformance.md](../testing-and-conformance.md#source-hygiene-gates) |
| `constructors are New` | Blocking | `glimmer/...` | `.:TestNoMakeConstructors` | empty | [testing-and-conformance.md](../testing-and-conformance.md#source-hygiene-gates) |
| `no reflection in the framework` | Blocking | `glimmer/...` | `.:TestNoReflectInFramework` | empty | [testing-and-conformance.md](../testing-and-conformance.md#source-hygiene-gates) |
| `no raw colours in widgets` | Blocking | `glimmer/...` | `.:TestNoRawColourLiterals` | listed | [rules.md](rules.md#no-raw-colours-in-widgets) |
| `signals are subscriptions, not callback fields` | Blocking | `glimmer/...` | `.:TestNoNewCallbackFields` | listed | [rules.md](rules.md#signals-are-subscriptions-not-callback-fields) |
| `init order does not depend on file names` | Blocking | `glimmer/...` | `.:TestInitOrderIndependentOfFileNames` | listed | [rules.md](rules.md#init-order-does-not-depend-on-file-names) |
| `every package states an invariant` | Blocking | `glimmer/...` | `.:TestPackageInvariantsDeclared` | listed | [rules.md](rules.md#every-package-states-an-invariant) |
| `widget gates cover every widget package` | Blocking | `glimmer/...` | `.:TestWidgetGateScopeCoversEveryWidgetPackage` | empty | [rules.md](rules.md#widget-gates-cover-every-widget-package) |
| `backlogs are exact` | Blocking | `glimmer/...` | `.:TestEveryBacklogIsExact` | listed | [rules.md](rules.md#backlogs-are-exact) |
| `ignore directives name a rule and a reason` | Blocking | `glimmer/...` | `.:TestIgnoreDirectivesHaveReasonAndBudget` | empty | [rules.md](rules.md#ignore-directives-name-a-rule-and-a-reason) |
| `ci-fetches-siblings-and-gates` | Blocking | `glimmer` | `.:TestCIClonesSiblingsFromGoMod`, `.:TestCIBuildsWithTinyGo` | empty | [testing-and-conformance.md](../testing-and-conformance.md#continuous-integration) |

The `documentation-links-resolve` gate holds `docs/notes` at an exact docs/notes backlog: 83 broken links across six files (historical notes whose targets were deleted or live in a sibling checkout); the map fails when a file gains links, drops below its recorded count, or is unlisted.

## No raw colours in widgets

Rule: `no raw colours in widgets`. Gate: `TestNoRawColourLiterals` in
`colour_conformance_test.go`.

A widget never builds a colour out of numbers
([Contributing](../contributing.md#styling-rules-for-widget-code)): every colour
is a theme token, a derivation of one, or a `theme.ColorValue` the variant or
instance overrides. The gate scans the non-test Go files of every package that
defines a widget (a type embedding `core.BaseWidget`, directly or through
another widget) and reports:

- a composite literal of `color.RGBA`, `color.NRGBA`, `color.Gray`,
  `color.RGBA64`, `color.NRGBA64` or `color.Gray16` whose channels are all
  constants (keyed or positional, hex or decimal). The zero value and the fully
  transparent sentinel are allowed: `color.RGBA{}` is "no fill", not a colour;
- a call of a colour constructor in `render` or `theme` whose arguments are all
  numeric literals.

Packages whose job is to define colours are exempt by an explicit list with a
reason each: `theme` (the token vocabulary), `themes` (the palette values),
`render` (the drawing layer and its colour maths), `canvas` (the raster
surface), `icons` (artwork colour data), plus the harness directories `cmd`,
`scenes`, `tests`, `testutil` and `imagediff`. Inside `inputs`, the colour
picker's own model files are exempt one by one (`rawColourExemptFiles`), because
a swatch cursor and spectrum wheel must read on any underlying colour.

The backlog `rawColourBacklog` maps each offending file to the exact number of
findings it held when the gate landed (2 findings in 1 file, all in
`print/book/brand.go`). It only shrinks: a finding in an unlisted file, a count
above the listed one, and a listed entry with fewer findings (or none) all fail
the gate with a message saying to lower or remove the entry. `TestRawColourBacklogCompare`
unit-tests the comparison, `TestRawColourFindingsFlags` the scan, and
`TestRawColourExemptions` the exemption tables. All run under `-short`.

## Signals are subscriptions, not callback fields

Rule: `signals are subscriptions, not callback fields`. Gate:
`TestNoNewCallbackFields` in `callback_fields_conformance_test.go`.

A widget exposes an event as a `Subscribe<Name>` method over a private
`core.Publisher[T]`, never as a stored callback field
([Signals & pub/sub](../signals-and-pubsub.md#why-pubsub-over-a-stored-callback-field)):
a field holds exactly one listener, so a second one silently clobbers the first.
The gate reports every exported struct field named `On<Upper>...` whose type is
a func, on a type that embeds a widget base, in a non-test file outside package
`core`. `core.BaseWidget`'s own input hooks (`OnClick`, `OnKeyDown`, ...) are the
framework's input seam and are not findings.

The backlog `callbackFieldBacklog` lists the 15 `<Type>.<Field>` entries present
when the gate landed (`Editor` 5, `FileExplorer` 6, `OpenFileDialog` 3,
`Graph` 1), each to be replaced by a `Subscribe` method. It only shrinks: an
unlisted finding and a listed entry that no longer fires both fail the gate.
`TestNoNewCallbackFieldsFlags` unit-tests the scan over in-memory sources and
`TestCallbackFieldBacklogCompare` the backlog comparison.

## Init order does not depend on file names

Rule: `init order does not depend on file names`. Gate:
`TestInitOrderIndependentOfFileNames` in `init_order_conformance_test.go`.

A package's init order never depends on file-name order
([Contributing](../contributing.md#variants-composition-and-widgets)): an
`init` may not register a variant for a base whose registration sits in
another file's `init` of the same package. The gate runs the shared init-order
source check over every non-test package of the module (fixtures under
`testdata/` are skipped), grouping by directory and package clause. A variant
registered from a package that imports the base's package is correct — import
order, not file-name order, decides it — and is not a finding. Pre-existing
debt sits in `initOrderBacklog`, keyed by package directory with a reason; it
only shrinks and a stale entry fails the gate.
`TestInitOrderFixtures` unit-tests the check on in-memory sources.

## Every package states an invariant

Rule: `every package states an invariant`. Gate:
`TestPackageInvariantsDeclared` in `package_invariants_conformance_test.go`.

Every non-`main` package in the conformance walk has a `doc.go` whose package
comment carries an `**invariant:**` statement other than "none"
(case-insensitive, with or without punctuation). A package that states real
invariants and also has a “none” line for part of its surface
(`inputs`) passes; a finding is a package with no real invariant at all or no
`doc.go`. Pre-existing debt sits in `packageInvariantBacklog`, keyed by package
directory with a reason: it only shrinks, and a stale entry fails the gate.
`TestPackageInvariantsFixtures` unit-tests the source check and backlog
comparison.

## Widget gates cover every widget package

Rule: `widget gates cover every widget package`. Gate:
`TestWidgetGateScopeCoversEveryWidgetPackage` in
`widget_scope_conformance_test.go`.

The three widget gates — the Build hygiene gates (`build_hygiene_conformance_test.go`),
the composition gates (`composition_conformance_test.go`) and the spacing
gates (`spacing_conformance_test.go`) — each scan every package that defines
a widget type (a struct embedding `core.BaseWidget`, directly or through
another widget), or name it in that gate's explicit exclusion map with a
written reason (harness/main programs and packages that are not shipped
widget code). The gate fails if a widget package is missing from a list and
its exclusions, if a list or exclusion names a package that defines no widget
type, or if an exclusion carries no reason. The clock, painted-text,
tree-bindings and build-receiver gates keep their own fixed package lists and
do not widen with `compositionPackages`. `TestWidgetGateScopeFixtures` parses
in-memory widget sources and exercises the scope check.

## Backlogs are exact

Rule: `backlogs are exact`. Gate: `TestEveryBacklogIsExact` in
`backlog_conformance_test.go`.

A backlog is a list that only shrinks, and it is exact in both directions: a
finding not in the backlog fails the gate, a backlog entry with no matching
finding fails as stale, and where the backlog records a count, a count above
or below the listed number fails. All gates share one comparison,
`compareBacklog` in `backlog_conformance_test.go`, which returns the
unlisted findings, the counts over and under the listed ones, and the stale
entries; `TestCompareBacklog` unit-tests it.

Every backlog is registered in the `backlogs` slice with a ceiling constant
next to it, and `TestEveryBacklogIsExact` fails when a backlog is larger than
its ceiling (`fix the finding instead of adding an entry`) and reports when it
is smaller (`lower the ceiling`). `TestBacklogVarsAreRegistered` fails any
backlog-shaped variable in the root test files that is not registered, so a
new backlog cannot escape its ceiling. The current sizes:

| Backlog | Size (the ceiling) |
|---|---|
| `stateWriteBacklog` | 0 |
| `layoutGapBacklog` | 0 |
| `dialogIDBacklog` | 0 |
| `actionRowBacklog` | 1 |
| `pillBacklog` | 2 |
| `bindingsBacklog` | 0 |
| `compositionBacklog` | 41 |
| `callbackFieldBacklog` | 15 |
| `iconSeamBacklog` | 0 |
| `variantBacklog` | 1 |
| `initOrderBacklog` | 1 |
| `catalogIconBacklog` | 0 |
| `rawColourBacklog` | 1 |
| `textPainterBacklog` | 13 |
| `typeBacklog` | 0 |
| `glyphBacklog` | 1 |
| `iconBacklog` | 0 |
| `namedSpacingBacklog` | 13 |
| `packageInvariantBacklog` | 11 |
| `catalogSaveAccessBacklog` | 22 |
| `dsBaselineBacklog` | 46 |

Two backlogs keep their own ceiling constant, `compositionBacklogCeiling` and
`textPainterBacklogCeiling`, with their own ceiling tests.

## Ignore directives name a rule and a reason

Rule: `ignore directives name a rule and a reason`. Gate:
`TestIgnoreDirectivesHaveReasonAndBudget` in `ignore_conformance_test.go`.

The one deliberate-exception mark is

    // conformance:ignore <rule-name> -- <reason>

The rule name is the first word after `conformance:ignore` and must be a rule
in this index, or one of garnish's rules (`custom-spacing`, `magic-geometry`)
which garnish's own conformance scan matches by name in glimmer's widget
packages. The reason after `--` must be non-empty. The directive applies to
the line it is on, or to the declaration it immediately precedes (the line
above), and it suppresses only the rule it names. Every gate parses it with
one function, `parseIgnoreDirective` in `backlog_conformance_test.go`; a
directive without a rule name, without a reason or without the `--` does not
suppress anything and the type gate reports it as an `ignore-directive`
finding.

Each rule's directive budget is recorded beside it in `ignoreBudget` and only
goes down: a count above the budget fails (fix the finding), and a count below
reports that the budget should be lowered. The current budgets:

| Rule | Directives (the budget) |
|---|---|
| `custom-spacing` | 30 |
| `magic-geometry` | 2 |

## Generated icon names are current

Rule: `generated icon names are current`. Gate:
`TestMaterialIconNamesAreCurrent` in `icon_names_conformance_test.go`.

`icons/material/names_gen.go` is generated by `cmd/fetch-icons` from its
`curatedNames` list, which lives in `cmd/fetch-icons/iconnames` so the test can
run the same generator logic without the network. The gate regenerates the
constants table in memory and compares it with the committed `names_gen.go`,
then checks `curatedNames` against `icons/material/assets/` one-for-one. An
asset added or removed without updating the list and regenerating, or a list
changed without regenerating, fails the gate with the command
`go run ./cmd/fetch-icons`.

## Doc screenshots match the catalog

Rule: `doc screenshots match the catalog`. Gate:
`TestDocScreenshotsMatchCatalog` in `variant_shots_conformance_test.go`.

`docs/kb/widgets/shots.manifest` maps every widget screenshot path to a hash of
its catalog inputs (widget name, variant, combo identity and value, theme, and
`cmd/variant-shots`'s render-settings version). The gate runs the same check as
`go run ./cmd/variant-shots -check`: recomputing the hashes from the catalog
fails when a screenshot is missing from the manifest or disk, orphaned (its
widget, variant or combination is no longer in the catalog), or its catalog
inputs changed. The check is source-only — it does not render — so it does not
detect a change in a widget's drawing code; regenerate the shots after visual
work and bump the render-settings version for tool-side setting changes.

## Access honoured

Rule: `access-honoured`. Gate: `TestAccessConformance` in
`access_conformance_test.go`.

Every widget sorted from its catalog registration into the own-value or
fed-rows group honours access. The sort is by `DataShape` first:

- **Fed rows** (`DataShapeRows`, `DataShapeBoard`): a widget that can write
  to its source (through a row mutator or a move source) must not let an
  insert, update, delete or move reach the source at `AccessRead`. A
  fed-rows widget where nothing reaches a recorder at write is a non-writer
  and is logged; the test fails if no fed-rows widget is a writer. Selection
  and activation stay at read: a Tree and a Kanban still change their
  selection output on a click.
- **Own value** (`DataShapeNone`, `DataShapeOptions`, `DataShapeValue` with
  a `ReadOnly` feature or a `BindOutput`, excluding navigation hosts whose
  output names the active child and action-only widgets whose
  Editable/Enabled features are affordances): gestures (click, typing,
  Enter, Space, drag) must change a bind output or fire a change event at
  `AccessWrite` and must change neither at `AccessRead`. A widget whose
  gestures change nothing at write fails as not covered, by name.
- **Everything else** — every widget whose `DataShape` is series, diagram,
  schema or notifications, whatever outputs and features it registers — gets
  only the hidden rule: `AccessHidden` gives it no layout space, no hit at
  the space it occupied when visible, and no place in the tab order. The
  hidden rule is checked for every registered widget.

Widgets a person can edit that this check does not reach are covered by
their own tests: `uml.Diagram` (`uml/access_test.go`,
`TestAccess_DragAtReadMovesNothing` and `TestAccess_FABAndDrop`),
`graphs.Graph` (`graphs/access_test.go`, `TestAccess_DragAtReadMovesNothing`
and `TestAccess_SelectionAndFocus`), `inputs.Condition`
(`inputs/access_collections_test.go`, `TestAccessRead_ConditionChip` and
`TestAccessRead_ConditionStaleSegmentInput`), and `inputs.ExpressionBar`
(`inputs/expressionbar_access_test.go`, `TestAccessRead_ExpressionBar`).
`inputs.NotificationList` and `charts.Chart` are not data editors: notice and
series selection, activation and zoom are navigation and stay at read. The
inputs inside a stamped Container are own-value widgets covered through the
read cascade by the own-value step.

## Adding a rule

1. Add the gate test in a root `*_conformance_test.go` file.
2. Add a `gateRules` entry in `rules_index_test.go`, gate test first in `Tests`.
3. Add a row to the table above.
4. Name the rule in backticks on the `Rules:` line of the gate's section in [testing-and-conformance.md](../testing-and-conformance.md).

`TestGateRulesIndex` and `TestEveryGateTestIsRegistered` fail until all four are done.