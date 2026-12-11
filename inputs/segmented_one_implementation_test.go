package inputs

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// retiredSegmentIdents are the symbols of the deleted segmented controls:
// the ToggleButtonGroup facade, RadioButton's Segmented variant, the
// ButtonFill painter with its entry point and the Large density only it
// read.
var retiredSegmentIdents = map[string]bool{
	"ToggleButtonGroup":             true,
	"NewToggleButtonGroup":          true,
	"RadioSegmented":                true,
	"SelectableIndicatorButtonFill": true,
	"drawButtonFill":                true,
	"SelectableSizeLarge":           true,
}

// glimmerGoFiles returns every non-test .go file in the glimmer module,
// rooted at the module directory above this package.
func glimmerGoFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != ".." {
				base := filepath.Base(path)
				if strings.HasPrefix(base, ".") || base == "testdata" {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir: %v", err)
	}
	if len(files) == 0 {
		t.Fatal("no non-test .go files found; module root resolution is wrong")
	}
	return files
}

// TestOnlyButtonGroupDrawsSegments is the regression for the selection
// duplicates: exactly one implementation may draw a segmented strip. It
// parses every non-test .go file in the glimmer module and fails on any use
// of the retired symbols, or on an ApplyVariant pinning the deleted
// RadioButton / SelectableList Segmented looks.
func TestOnlyButtonGroupDrawsSegments(t *testing.T) {
	fset := token.NewFileSet()
	for _, f := range glimmerGoFiles(t) {
		src, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", f, err)
		}
		ast.Inspect(src, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				if retiredSegmentIdents[n.Name] {
					t.Errorf("%s references retired %s", f, n.Name)
				}
			case *ast.CallExpr:
				sel, ok := n.Fun.(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "ApplyVariant" || len(n.Args) != 3 {
					return true
				}
				base, ok1 := stringLit(n.Args[1])
				name, ok2 := stringLit(n.Args[2])
				if !ok1 || !ok2 {
					return true
				}
				if (base == "RadioButton" || base == "SelectableList") && name == "Segmented" {
					t.Errorf("%s pins the deleted %s %q variant", f, base, name)
				}
			}
			return true
		})
	}
}

// stringLit reports the value of a string literal expression.
func stringLit(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s := lit.Value
	if len(s) >= 2 && s[0] == '"' {
		return strings.Trim(s, `"`), true
	}
	return "", false
}

// TestCatalogHasOneSegmentedControl pins the catalog surface: the deleted
// RadioButton and SelectableList Segmented variants are gone,
// ToggleButtonGroup is no longer a registered widget, and ButtonGroup
// carries Segmented, SegmentedMulti and Switch.
func TestCatalogHasOneSegmentedControl(t *testing.T) {
	if _, ok := catalog.LookupVariant("RadioButton", "Segmented"); ok {
		t.Error(`catalog still lists a RadioButton "Segmented" variant`)
	}
	if _, ok := catalog.LookupVariant("SelectableList", "Segmented"); ok {
		t.Error(`catalog still lists a SelectableList "Segmented" variant`)
	}
	if _, ok := catalog.Get("ToggleButtonGroup"); ok {
		t.Error("catalog still registers ToggleButtonGroup")
	}
	got := map[string]bool{}
	for _, n := range catalog.Variants("ButtonGroup") {
		got[n] = true
	}
	for _, want := range []string{"Segmented", "SegmentedMulti", "Switch"} {
		if !got[want] {
			t.Errorf("ButtonGroup variant %q not registered", want)
		}
	}
}

// TestSelectableIndicatorValuesStable pins the stored enum values: Card
// stays 3 (2 was the retired ButtonFill value and stays unused so saved
// designs keep their meaning), and the Radio / Size enums keep theirs.
func TestSelectableIndicatorValuesStable(t *testing.T) {
	if SelectableIndicatorBox != 0 {
		t.Errorf("SelectableIndicatorBox = %d, want 0", SelectableIndicatorBox)
	}
	if SelectableIndicatorRing != 1 {
		t.Errorf("SelectableIndicatorRing = %d, want 1", SelectableIndicatorRing)
	}
	if SelectableIndicatorCard != 3 {
		t.Errorf("SelectableIndicatorCard = %d, want 3", SelectableIndicatorCard)
	}
	if RadioRing != 0 {
		t.Errorf("RadioRing = %d, want 0", RadioRing)
	}
	if RadioCard != 1 {
		t.Errorf("RadioCard = %d, want 1", RadioCard)
	}
	if SelectableSizeMedium != 0 {
		t.Errorf("SelectableSizeMedium = %d, want 0", SelectableSizeMedium)
	}
	if SelectableSizeSmall != 1 {
		t.Errorf("SelectableSizeSmall = %d, want 1", SelectableSizeSmall)
	}
}
