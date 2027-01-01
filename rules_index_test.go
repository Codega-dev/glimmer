package glimmer_test

import (
	"go/ast"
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
		Name:     "catalog-save-access",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestCatalogSaveAccess", "TestCatalogSaveAccessBacklogIsLive", "TestCatalogSaveAccessFires"},
		Page:     "../testing-and-conformance.md#catalog-save-access-gate",
		Backlog:  func() int { return len(catalogSaveAccessBacklog) },
	},
	{
		Name:     "access-honoured",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestAccessConformance"},
		Page:     "../testing-and-conformance.md#access-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "data-state-distinguishable",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestDataStateConformance", "TestDataStateUnknownSourceFails", "TestDataStatePermanentExceptions"},
		Page:     "../testing-and-conformance.md#data-state-gate",
		Backlog:  func() int { return len(dsBaselineBacklog) },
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
		Name:     "generated icon names are current",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestMaterialIconNamesAreCurrent"},
		Page:     "../testing-and-conformance.md#icon-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "doc screenshots match the catalog",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestDocScreenshotsMatchCatalog"},
		Page:     "../testing-and-conformance.md#doc-screenshot-drift-check",
		Backlog:  func() int { return 0 },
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
		Name:     "widget-reads-clock",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestWidgetCodeReadsTheClock", "TestWallClockReadsFlags"},
		Page:     "../testing-and-conformance.md#clock-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "widget-reports-painted-text",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestTextPaintersReportTheirText", "TestTextPainterBacklogCeiling", "TestTextPainterRuleFixtures"},
		Page:     "../testing-and-conformance.md#painted-text-gate",
		Backlog:  func() int { return len(textPainterBacklog) },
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
		Name:     "int32-build",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestGlimmerBuildsFor32BitInt"},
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
	{
		Name:     "documentation-links-resolve",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestDocsLinksResolve", "TestDocsLinksResolveDetectsBroken"},
		Page:     "../testing-and-conformance.md#documentation-link-gate",
		Backlog:  func() int { return docsNotesBrokenTotal },
	},
	{
		Name:     "documentation-names-real-identifiers",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestDocsNameRealIdentifiers", "TestDocsNameRealIdentifiersDetectsBroken"},
		Page:     "../testing-and-conformance.md#documentation-identifier-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "catalog-widget-has-page",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestEveryCatalogWidgetHasAPage", "TestWidgetPageKebab", "TestWidgetPageStubRule"},
		Page:     "../testing-and-conformance.md#documentation-page-gate",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "formatted with gofmt",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestGofmtClean", "TestGofmtCleanFixtures"},
		Page:     "../testing-and-conformance.md#source-hygiene-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "constructors are New",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestNoMakeConstructors", "TestNoMakeConstructorsFixtures"},
		Page:     "../testing-and-conformance.md#source-hygiene-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "no reflection in the framework",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestNoReflectInFramework", "TestNoReflectInFrameworkFixtures"},
		Page:     "../testing-and-conformance.md#source-hygiene-gates",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "no raw colours in widgets",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestNoRawColourLiterals", "TestRawColourBacklogCompare", "TestRawColourFindingsFlags", "TestRawColourExemptions"},
		Page:     "rules.md#no-raw-colours-in-widgets",
		Backlog:  func() int { return len(rawColourBacklog) },
	},
	{
		Name:     "signals are subscriptions, not callback fields",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestNoNewCallbackFields", "TestNoNewCallbackFieldsFlags", "TestCallbackFieldBacklogCompare"},
		Page:     "rules.md#signals-are-subscriptions-not-callback-fields",
		Backlog:  func() int { return len(callbackFieldBacklog) },
	},
	{
		Name:     "init order does not depend on file names",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestInitOrderIndependentOfFileNames", "TestInitOrderFixtures"},
		Page:     "rules.md#init-order-does-not-depend-on-file-names",
		Backlog:  func() int { return len(initOrderBacklog) },
	},
	{
		Name:     "every package states an invariant",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestPackageInvariantsDeclared", "TestPackageInvariantsFixtures"},
		Page:     "rules.md#every-package-states-an-invariant",
		Backlog:  func() int { return len(packageInvariantBacklog) },
	},
	{
		Name:     "widget gates cover every widget package",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestWidgetGateScopeCoversEveryWidgetPackage", "TestWidgetGateScopeFixtures"},
		Page:     "rules.md#widget-gates-cover-every-widget-package",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "backlogs are exact",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestEveryBacklogIsExact", "TestBacklogVarsAreRegistered", "TestCompareBacklog", "TestRulesPageShowsBacklogSizesAndBudgets"},
		Page:     "rules.md#backlogs-are-exact",
		Backlog:  func() int { return len(backlogs) },
	},
	{
		Name:     "ignore directives name a rule and a reason",
		Severity: "Blocking",
		Scope:    []string{"glimmer/..."},
		Tests:    []string{"TestIgnoreDirectivesHaveReasonAndBudget", "TestIgnoreDirectiveParsing", "TestIgnoreBudgetFailsAboveAndBelow"},
		Page:     "rules.md#ignore-directives-name-a-rule-and-a-reason",
		Backlog:  func() int { return 0 },
	},
	{
		Name:     "ci-fetches-siblings-and-gates",
		Severity: "Blocking",
		Scope:    []string{"glimmer"},
		Tests:    []string{"TestCIClonesSiblingsFromGoMod", "TestCIBuildsWithTinyGo"},
		Page:     "../testing-and-conformance.md#continuous-integration",
		Backlog:  func() int { return 0 },
	},
}

func TestGateRulesIndex(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range gateRules {
		if seen[r.Name] {
			t.Errorf("rule %q registered twice", r.Name)
		}
		seen[r.Name] = true
	}

	data, err := os.ReadFile("docs/kb/conformance/rules.md")
	if err != nil {
		t.Fatalf("reading docs/kb/conformance/rules.md: %v", err)
	}
	lines := strings.Split(string(data), "\n")

	section := -1
	for i, l := range lines {
		if strings.TrimSpace(l) == "## Rule index" {
			section = i
			break
		}
	}
	if section < 0 {
		t.Fatalf("docs/kb/conformance/rules.md has no ## Rule index line")
	}

	i := section + 1
	for i < len(lines) && !strings.HasPrefix(lines[i], "|") {
		i++
	}
	if i >= len(lines) {
		t.Fatalf("docs/kb/conformance/rules.md has no table after ## Rule index")
	}
	col := map[string]int{}
	for c, name := range tableCells(lines[i]) {
		col[name] = c
	}
	for _, want := range []string{"Rule", "Severity", "Scope", "Check", "Backlog", "Page"} {
		if _, ok := col[want]; !ok {
			t.Fatalf("the rules.md table is missing the %s column", want)
		}
	}
	i += 2
	var rows [][]string
	for i < len(lines) && strings.HasPrefix(lines[i], "|") {
		rows = append(rows, tableCells(lines[i]))
		i++
	}

	backticked := regexp.MustCompile("`([^`]+)`")
	linkTarget := regexp.MustCompile(`\]\(([^)]+)\)`)

	rowOf := map[string][]string{}
	rowCount := map[string]int{}
	for _, row := range rows {
		name := ""
		if m := backticked.FindStringSubmatch(row[col["Rule"]]); m != nil {
			name = m[1]
		}
		if !seen[name] {
			t.Errorf("rules.md row %q names no gateRules entry", name)
			continue
		}
		rowCount[name]++
		rowOf[name] = row
	}
	for name, n := range rowCount {
		if n > 1 {
			t.Errorf("rule %q has %d rows in docs/kb/conformance/rules.md", name, n)
		}
	}

	for _, r := range gateRules {
		row, ok := rowOf[r.Name]
		if !ok {
			t.Errorf("rule %q has no row in docs/kb/conformance/rules.md", r.Name)
			continue
		}
		if got := strings.TrimSpace(row[col["Severity"]]); got != r.Severity {
			t.Errorf("rule %q: Severity is %q in rules.md, want %q", r.Name, got, r.Severity)
		}
		var scopes []string
		for _, m := range backticked.FindAllStringSubmatch(row[col["Scope"]], -1) {
			scopes = append(scopes, m[1])
		}
		if got := strings.Join(scopes, ","); got != strings.Join(r.Scope, ",") {
			t.Errorf("rule %q: Scope is %q in rules.md, want %q", r.Name, got, strings.Join(r.Scope, ","))
		}
		checkWant := ".:" + r.Tests[0]
		checkGot := ""
		if m := backticked.FindStringSubmatch(row[col["Check"]]); m != nil {
			checkGot = m[1]
		}
		if checkGot != checkWant {
			t.Errorf("rule %q: Check is %q in rules.md, want %q", r.Name, checkGot, checkWant)
		}
		backlogWant := "empty"
		if r.Backlog() > 0 {
			backlogWant = "listed"
		}
		if got := strings.TrimSpace(row[col["Backlog"]]); got != backlogWant {
			t.Errorf("rule %q: Backlog is %q in rules.md, want %q", r.Name, got, backlogWant)
		}
		pageGot := ""
		if m := linkTarget.FindStringSubmatch(row[col["Page"]]); m != nil {
			pageGot = m[1]
		}
		if pageGot != r.Page {
			t.Errorf("rule %q: Page is %q in rules.md, want %q", r.Name, pageGot, r.Page)
		}
	}

	for _, r := range gateRules {
		path := r.Page
		if h := strings.Index(path, "#"); h >= 0 {
			path = path[:h]
		}
		path = filepath.Join("docs/kb/conformance", path)
		page, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("rule %q: page file %s cannot be read: %v", r.Name, path, err)
			continue
		}
		if !strings.Contains(string(page), "`"+r.Name+"`") {
			t.Errorf("rule %q: %s does not name it in backticks", r.Name, path)
		}
	}
}

func tableCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := strings.Split(line, "|")
	for i, c := range cells {
		cells[i] = strings.TrimSpace(c)
	}
	return cells
}

func TestEveryGateTestIsRegistered(t *testing.T) {
	declared := map[string]string{}
	for _, tf := range trackedGoFiles(t) {
		if !tf.IsTest || dirOf(tf.Path) != "." {
			continue
		}
		if tf.Path != "conformance_test.go" && !strings.HasSuffix(tf.Path, "_conformance_test.go") {
			continue
		}
		name := tf.Path
		f := tf.AST
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
				continue
			}
			if fn.Type.Params == nil || len(fn.Type.Params.List) != 1 {
				continue
			}
			star, ok := fn.Type.Params.List[0].Type.(*ast.StarExpr)
			if !ok {
				continue
			}
			sel, ok := star.X.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			pkg, ok := sel.X.(*ast.Ident)
			if !ok || pkg.Name != "testing" || sel.Sel.Name != "T" {
				continue
			}
			declared[fn.Name.Name] = name
		}
	}

	rulesOf := map[string][]string{}
	registered := map[string]bool{}
	for _, r := range gateRules {
		for _, test := range r.Tests {
			rulesOf[test] = append(rulesOf[test], r.Name)
			registered[test] = true
		}
	}

	for name, file := range declared {
		n := len(rulesOf[name])
		if n == 0 {
			t.Errorf("%s (%s) is in no gateRules entry", name, file)
		} else if n > 1 {
			t.Errorf("%s (%s) is in %d gateRules entries: %s", name, file, n, strings.Join(rulesOf[name], ", "))
		}
	}
	for _, r := range gateRules {
		for _, test := range r.Tests {
			if _, ok := declared[test]; !ok {
				t.Errorf("rule %q lists %s, which no root gate file declares", r.Name, test)
			}
		}
	}
	if len(declared) != len(registered) {
		t.Errorf("root gate files declare %d tests, gateRules registers %d distinct tests", len(declared), len(registered))
	}
}
