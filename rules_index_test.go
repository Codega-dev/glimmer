package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gateRule is one named conformance rule: the gate test and its helper
// tests, where it applies, and how many old violations its backlog lists
// (the index shows only whether that number is above zero).
type gateRule struct {
	Name     string
	Severity string   // always "Blocking" today
	Scope    []string // Go package patterns from the workspace root
	Tests    []string // every Test function that belongs to the rule; Tests[0] is the gate
	Page     string   // link target as written in the index
	Backlog  func() int
}

// gateRules is the registry. Add a rule here and a row to
// docs/kb/conformance/rules.md together; TestGateRulesIndex and
// TestEveryGateTestIsRegistered fail otherwise.
var gateRules = []gateRule{
	{
		Name:     "package-doc",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestDocConformance"},
		Page:     "../testing-and-conformance.md#the-conformance-test",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "composite-declares-build",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestCompositionConformance", "TestCompositionBacklogCeiling", "TestCompositionRuleFixtures"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return len(compositionBacklog) },
	},
	{
		Name:     "tree-has-source",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestTreeBindingsConformance"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return len(bindingsBacklog) },
	},
	{
		Name:     "build-no-receiver-assign",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestGlimmerBuildReceiverAssignments"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "build-no-runtime-state",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestBuildNoRuntimeStateWrites"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return len(stateWriteBacklog) },
	},
	{
		Name:     "build-dialog-conventions",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestBuildDialogConventions"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return len(dialogIDBacklog) + len(actionRowBacklog) },
	},
	{
		Name:     "pill-candidate",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestPillCandidateConformance"},
		Page:     "../testing-and-conformance.md#composition-and-bindings-gates",
		Backlog:  func() int { return len(pillBacklog) },
	},
	{
		Name:     "build-gap-token",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestBuildLayoutGapsAreTokens", "TestBuildLayoutGapSentinels"},
		Page:     "../testing-and-conformance.md#spacing-gates",
		Backlog:  func() int { return len(layoutGapBacklog) },
	},
	{
		Name:     "named-spacing-role",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestNamedSpacingRoles", "TestNamedSpacingBacklogCompare"},
		Page:     "../testing-and-conformance.md#spacing-gates",
		Backlog:  func() int { return len(namedSpacingBacklog) },
	},
	{
		Name:     "themed-spacing-constant",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestSpacingConstantsAreThemed"},
		Page:     "../testing-and-conformance.md#spacing-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "variant-complete",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestVariantConformance", "TestVariantProblemsRules", "TestRegistryRefusesUnknownInspectorField", "TestBacklogViolations", "TestVariantBacklogNamesRealWidgets"},
		Page:     "../testing-and-conformance.md#variant-gate",
		Backlog:  func() int { return len(variantBacklog) },
	},
	{
		Name:     "catalog-signals-resolve",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestCatalogSignalsConformance", "TestCatalogSignalProblemsFires"},
		Page:     "../testing-and-conformance.md#catalog-signal-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "value-input-output",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestValueInputsDeclareOutputs", "TestValueInputsExemptionsAreLive"},
		Page:     "../testing-and-conformance.md#catalog-signal-gate",
		Backlog:  func() int { return len(valueInputExemptions) },
	},
	{
		Name:     "drawable-glyph",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestGlyphConformance", "TestGlyphBacklogEntriesAreLive"},
		Page:     "../testing-and-conformance.md#glyph-gate",
		Backlog:  func() int { return len(glyphBacklog) },
	},
	{
		Name:     "icon-name-resolves",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestIconNameConformance", "TestIconNameScanFlagsUnknownNames"},
		Page:     "../testing-and-conformance.md#icon-gates",
		Backlog:  func() int { return len(iconBacklog) },
	},
	{
		Name:     "catalog-icon-resolves",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestCatalogIconValuesResolve", "TestCatalogIconBacklogEntriesAreLive", "TestCatalogIconScanFlagsUnknown"},
		Page:     "../testing-and-conformance.md#icon-gates",
		Backlog:  func() int { return len(catalogIconBacklog) },
	},
	{
		Name:     "icon-seam",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestIconsResolveThroughTheSeam", "TestIconSeamScanFlagsProviderGet", "TestIconSeamBacklogEntriesAreLive"},
		Page:     "../testing-and-conformance.md#icon-gates",
		Backlog:  func() int { return len(iconSeamBacklog) },
	},
	{
		Name:     "gpu-texture-owner",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestGPUTextureConformance", "TestGPUTextureScan"},
		Page:     "../testing-and-conformance.md#gpu-texture-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "text-reads-role",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestUITextReadsARole", "TestUITextReadsARoleFlags", "TestTypeBacklogShape"},
		Page:     "../testing-and-conformance.md#text-role-gate",
		Backlog:  func() int { return len(typeBacklog) },
	},
	{
		Name:     "editors-browser-build",
		Severity: "Blocking",
		Scope:    []string{"glimmer/editors/golang"},
		Tests:    []string{"TestEditorsGolangBuildsForBrowser"},
		Page:     "../testing-and-conformance.md#running-the-tests",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "claude-md-pointer",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestClaudeMdIsAPointer"},
		Page:     "../testing-and-conformance.md#claudemd-gate",
		Backlog:  func() int { return 0 },
	},
}
