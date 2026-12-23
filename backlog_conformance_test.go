package glimmer_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// backlogEntry is one registered backlog: its name, its current size, and the
// ceiling that size may never exceed.
type backlogEntry struct {
	// Name is the Go name of the backlog variable, for messages.
	Name string
	// Size reports the backlog's current number of entries.
	Size func() int
	// Ceiling is the largest Size may be. It only goes down.
	Ceiling int
}

// backlogs is the registry every gate with a shrink-only backlog appends its
// backlog to, with its ceiling. TestEveryBacklogIsExact reads it, and a source
// check fails any backlog-shaped variable in the root test files that is not
// registered here.
//
// The ceiling constants live next to their backlogs: compositionBacklog and
// textPainterBacklog keep their own (TestCompositionBacklogCeiling,
// TestTextPainterBacklogCeiling), and every other backlog's ceiling is its
// field below.
var backlogs = []backlogEntry{
	{Name: "stateWriteBacklog", Size: func() int { return len(stateWriteBacklog) }, Ceiling: 0},
	{Name: "layoutGapBacklog", Size: func() int { return len(layoutGapBacklog) }, Ceiling: 0},
	{Name: "dialogIDBacklog", Size: func() int { return len(dialogIDBacklog) }, Ceiling: 0},
	{Name: "actionRowBacklog", Size: func() int { return len(actionRowBacklog) }, Ceiling: 1},
	{Name: "pillBacklog", Size: func() int { return len(pillBacklog) }, Ceiling: 2},
	{Name: "bindingsBacklog", Size: func() int { return len(bindingsBacklog) }, Ceiling: 0},
	{Name: "compositionBacklog", Size: func() int { return len(compositionBacklog) }, Ceiling: compositionBacklogCeiling},
	{Name: "callbackFieldBacklog", Size: func() int { return len(callbackFieldBacklog) }, Ceiling: 15},
	{Name: "iconSeamBacklog", Size: func() int { return len(iconSeamBacklog) }, Ceiling: 0},
	{Name: "variantBacklog", Size: func() int { return len(variantBacklog) }, Ceiling: 1},
	{Name: "initOrderBacklog", Size: func() int { return len(initOrderBacklog) }, Ceiling: 1},
	{Name: "catalogIconBacklog", Size: func() int { return len(catalogIconBacklog) }, Ceiling: 0},
	{Name: "rawColourBacklog", Size: func() int { return len(rawColourBacklog) }, Ceiling: 1},
	{Name: "textPainterBacklog", Size: func() int { return len(textPainterBacklog) }, Ceiling: textPainterBacklogCeiling},
	{Name: "typeBacklog", Size: func() int { return len(typeBacklog) }, Ceiling: 0},
	{Name: "glyphBacklog", Size: func() int { return len(glyphBacklog) }, Ceiling: 1},
	{Name: "iconBacklog", Size: func() int { return len(iconBacklog) }, Ceiling: 0},
	{Name: "namedSpacingBacklog", Size: func() int { return len(namedSpacingBacklog) }, Ceiling: 14},
	{Name: "packageInvariantBacklog", Size: func() int { return len(packageInvariantBacklog) }, Ceiling: 11},
	{Name: "catalogSaveAccessBacklog", Size: func() int { return len(catalogSaveAccessBacklog) }, Ceiling: 22},
}

// compareBacklog is the one backlog comparison every gate shares. found holds
// each finding's key with the number of times it was seen (1 for a plain set);
// listed holds each backlog entry's key with the count it lists (1 when the
// backlog records no count). It returns:
//
//   - unlisted: findings whose key is not in the backlog;
//   - over: findings whose count is above the listed count;
//   - under: findings whose count is below the listed count;
//   - stale: backlog entries with no matching finding at all.
//
// Every one of them fails the gate: a backlog is exact in both directions, and
// it overstates the debt when it keeps an entry whose finding is fixed.
func compareBacklog(found, listed map[string]int) (unlisted, over, under, stale []string) {
	for key, n := range found {
		if n <= 0 {
			continue
		}
		want, ok := listed[key]
		switch {
		case !ok:
			unlisted = append(unlisted, key)
		case n > want:
			over = append(over, fmt.Sprintf("%s: %d findings, backlog lists %d", key, n, want))
		case n < want:
			under = append(under, fmt.Sprintf("%s: %d findings, backlog lists %d", key, n, want))
		}
	}
	for key, want := range listed {
		if _, ok := found[key]; !ok && want > 0 {
			stale = append(stale, key)
		}
	}
	sort.Strings(unlisted)
	sort.Strings(over)
	sort.Strings(under)
	sort.Strings(stale)
	return unlisted, over, under, stale
}

// entriesAsCounts converts a key set to a count map with 1 for each key.
func entriesAsCounts[V any](m map[string]V) map[string]int {
	out := make(map[string]int, len(m))
	for k := range m {
		out[k] = 1
	}
	return out
}

// listAsCounts converts a key list to a count map, counting repeats.
func listAsCounts(keys []string) map[string]int {
	out := map[string]int{}
	for _, k := range keys {
		out[k]++
	}
	return out
}

// TestEveryBacklogIsExact checks the backlog registry: every backlog is at
// most its ceiling (a larger one fails), and a backlog below its ceiling is
// reported so the reader lowers the ceiling. A backlog is only ever allowed to
// shrink.
func TestEveryBacklogIsExact(t *testing.T) {
	if len(backlogs) == 0 {
		t.Fatal("the backlog registry is empty")
	}
	seen := map[string]bool{}
	for _, b := range backlogs {
		if seen[b.Name] {
			t.Errorf("backlog %q registered twice", b.Name)
		}
		seen[b.Name] = true
		n := b.Size()
		if n > b.Ceiling {
			t.Errorf("%s has %d entries, ceiling is %d: fix the finding instead of adding an entry", b.Name, n, b.Ceiling)
		}
		if n < b.Ceiling {
			t.Errorf("%s has %d entries, ceiling is %d: lower the ceiling to %d", b.Name, n, b.Ceiling, n)
		}
	}
}

// TestBacklogVarsAreRegistered fails when a root test file declares a
// backlog-shaped variable (a top-level var whose name ends in Backlog and
// whose type is a map or a slice) that the backlogs registry does not list, so
// no backlog can escape the ceiling.
func TestBacklogVarsAreRegistered(t *testing.T) {
	registered := map[string]bool{}
	for _, b := range backlogs {
		registered[b.Name] = true
	}
	var unregistered []string
	for name := range backlogVarsInRootTests(t) {
		if !registered[name] {
			unregistered = append(unregistered, name)
		}
	}
	sort.Strings(unregistered)
	for _, name := range unregistered {
		t.Errorf("%s is a backlog with no ceiling: add it to the backlogs registry in conformance_backlog_test.go", name)
	}
}

// TestCompareBacklog is the self-test of compareBacklog: it must report a
// stale entry, an unlisted finding, and a count above or below the listed one,
// and nothing for an exact match.
func TestCompareBacklog(t *testing.T) {
	found := map[string]int{"exact.go": 2, "over.go": 3, "new.go": 1}
	listed := map[string]int{"exact.go": 2, "over.go": 1, "stale.go": 1}
	unlisted, over, under, stale := compareBacklog(found, listed)
	if len(unlisted) != 1 || unlisted[0] != "new.go" {
		t.Errorf("unlisted = %v, want [new.go]", unlisted)
	}
	if len(over) != 1 || !strings.HasPrefix(over[0], "over.go: ") {
		t.Errorf("over = %v, want [over.go: ...]", over)
	}
	if len(under) != 0 {
		t.Errorf("under = %v, want none", under)
	}
	if len(stale) != 1 || stale[0] != "stale.go" {
		t.Errorf("stale = %v, want [stale.go]", stale)
	}
	if _, _, _, stale := compareBacklog(map[string]int{"exact.go": 2}, map[string]int{"exact.go": 2}); len(stale) != 0 {
		t.Errorf("exact match reported stale %v", stale)
	}
	if _, _, under, _ := compareBacklog(map[string]int{"gone.go": 1}, map[string]int{"gone.go": 4}); len(under) != 1 || !strings.HasPrefix(under[0], "gone.go: ") {
		t.Errorf("under = %v, want [gone.go: ...]", under)
	}
}

// backlogVarsInRootTests returns every top-level var in the root package's test
// files whose name ends in Backlog and whose type is a map or a slice.
func backlogVarsInRootTests(t *testing.T) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	paths, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("glob root test files: %v", err)
	}
	out := map[string]bool{}
	for _, path := range paths {
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				if !isMapOrSlice(vs.Type) {
					continue
				}
				for _, name := range vs.Names {
					if strings.HasSuffix(name.Name, "Backlog") {
						out[name.Name] = true
					}
				}
			}
		}
	}
	return out
}

// isMapOrSlice reports whether e is a map or slice type expression.
func isMapOrSlice(e ast.Expr) bool {
	switch typ := e.(type) {
	case *ast.MapType, *ast.ArrayType:
		return true
	case *ast.Ident:
		return typ.Name == "any"
	}
	return false
}

// TestRulesPageShowsBacklogSizesAndBudgets keeps docs/kb/conformance/rules.md
// in step with the code: the backlog table lists every registered backlog with
// its ceiling, and the directive table lists every budgeted rule with its
// budget.
func TestRulesPageShowsBacklogSizesAndBudgets(t *testing.T) {
	data, err := os.ReadFile("docs/kb/conformance/rules.md")
	if err != nil {
		t.Fatalf("reading docs/kb/conformance/rules.md: %v", err)
	}
	doc := string(data)
	for _, b := range backlogs {
		want := "| `" + b.Name + "` | " + strconv.Itoa(b.Ceiling) + " |"
		if !strings.Contains(doc, want) {
			t.Errorf("rules.md is missing the backlog row %q", want)
		}
	}
	for rule, budget := range ignoreBudget {
		want := "| `" + rule + "` | " + strconv.Itoa(budget) + " |"
		if !strings.Contains(doc, want) {
			t.Errorf("rules.md is missing the directive budget row %q", want)
		}
	}
}
