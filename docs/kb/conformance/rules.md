# glimmer conformance rules

Each rule is a gate test in the repository root plus its helper tests: the fixture, ceiling, backlog-is-live and scan-flags tests. This page is the rule index that mci reads to keep one Conformance ticket per rule. The registry is `gateRules` in `rules_index_test.go`, and `TestGateRulesIndex` keeps this page and the registry in step.

The columns are: Scope is the Go package pattern from the workspace root; Check is `<dir>:<Function>`, the gate test, where `.` is the repository root; Backlog is `listed` when the gate's shrink-only backlog maps hold any entry, `empty` otherwise, never a count; and Page is the section of testing-and-conformance.md that explains the gate. Every glimmer rule is Blocking: each gate fails with `t.Errorf`.

The framework's scan engine — the package that walks the tree, parses each file once and hands it to rules — is documented in [engine.md](engine.md); no rule runs through it yet.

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
| `drawable-glyph` | Blocking | `glimmer/...` | `.:TestGlyphConformance` | listed | [testing-and-conformance.md](../testing-and-conformance.md#glyph-gate) |
| `icon-name-resolves` | Blocking | `glimmer/...` | `.:TestIconNameConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `catalog-icon-resolves` | Blocking | `glimmer/...` | `.:TestCatalogIconValuesResolve` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `icon-seam` | Blocking | `glimmer/...` | `.:TestIconsResolveThroughTheSeam` | empty | [testing-and-conformance.md](../testing-and-conformance.md#icon-gates) |
| `gpu-texture-owner` | Blocking | `glimmer/...` | `.:TestGPUTextureConformance` | empty | [testing-and-conformance.md](../testing-and-conformance.md#gpu-texture-gate) |
| `text-reads-role` | Blocking | `glimmer/...` | `.:TestUITextReadsARole` | empty | [testing-and-conformance.md](../testing-and-conformance.md#text-role-gate) |
| `widget-reads-clock` | Blocking | `glimmer/...` | `.:TestWidgetCodeReadsTheClock` | empty | [testing-and-conformance.md](../testing-and-conformance.md#clock-gate) |
| `widget-reports-painted-text` | Blocking | `glimmer/...` | `.:TestTextPaintersReportTheirText` | listed | [testing-and-conformance.md](../testing-and-conformance.md#painted-text-gate) |
| `editors-browser-build` | Blocking | `glimmer/editors/golang` | `.:TestEditorsGolangBuildsForBrowser` | empty | [testing-and-conformance.md](../testing-and-conformance.md#running-the-tests) |
| `claude-md-pointer` | Blocking | `glimmer` | `.:TestClaudeMdIsAPointer` | empty | [testing-and-conformance.md](../testing-and-conformance.md#claudemd-gate) |
| `documentation-links-resolve` | Blocking | `glimmer` | `.:TestDocsLinksResolve` | listed | [testing-and-conformance.md](../testing-and-conformance.md#documentation-link-gate) |
| `documentation-names-real-identifiers` | Blocking | `glimmer` | `.:TestDocsNameRealIdentifiers` | empty | [testing-and-conformance.md](../testing-and-conformance.md#documentation-identifier-gate) |
| `catalog-widget-has-page` | Blocking | `glimmer` | `.:TestEveryCatalogWidgetHasAPage` | empty | [testing-and-conformance.md](../testing-and-conformance.md#documentation-page-gate) |

The `documentation-links-resolve` gate holds `docs/notes` at an exact docs/notes backlog: 83 broken links across six files (historical notes whose targets were deleted or live in a sibling checkout); the map fails when a file gains links, drops below its recorded count, or is unlisted.

## Adding a rule

1. Add the gate test in a root `*_conformance_test.go` file.
2. Add a `gateRules` entry in `rules_index_test.go`, gate test first in `Tests`.
3. Add a row to the table above.
4. Name the rule in backticks on the `Rules:` line of the gate's section in [testing-and-conformance.md](../testing-and-conformance.md).

`TestGateRulesIndex` and `TestEveryGateTestIsRegistered` fail until all four are done.