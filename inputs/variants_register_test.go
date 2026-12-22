package inputs

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/catalog"
)

// wantVariants is the recorded result of the built-in variant registrations:
// every base that carries built-ins, with the names catalog.Variants returns
// for it. Tree's list carries the names the Tree registrations hand out twice
// over ("Table", "Compact", "Actions" appear again inside "Table Compact
// Actions"), so the table records exactly what the registrations produce. The
// test below asserts the registry still matches it, so a base whose variants
// went missing, or a stray new one, fails here.
var wantVariants = map[string][]string{
	"Accordion":    {"Bare", "Rounded", "Square"},
	"Badge":        {"Count", "Dot"},
	"Button":       {"Close", "Elevated", "Filled", "Icon", "Nav", "Outlined", "Tab", "Text"},
	"ButtonGroup":  {"DialogActions", "Elevated", "Filled", "Navigation", "Outlined", "Segmented", "SegmentedMulti", "Split", "SplitOutlined", "StackedActions", "Switch", "Text", "ToolbarFloating"},
	"Card":         {"Elevated", "Filled", "Outlined"},
	"Checkbox":     {"Checkbox", "CheckboxTask"},
	"Chip":         {"Filled", "Filter", "Label", "Outlined", "Soft"},
	"ComboBox":     {"Bare", "Filled", "Outlined"},
	"Container":    {"Filled", "Outlined", "Plain"},
	"Drawer":       {"Permanent", "Persistent", "Temporary"},
	"Label":        {"Simple"},
	"NumberInput":  {"Bare", "Filled", "Outlined"},
	"RadioButton":  {"Card", "Ring"},
	"Stepper":      {"AlternativeLabel", "Horizontal", "NonLinear", "Vertical"},
	"TabView":      {"FullWidth", "Standard", "Stepper"},
	"TextInput":    {"Bare", "Filled", "Outlined", "Password"},
	"Tree":         {"Embedded", "Gantt", "GanttCompact", "GanttFigure", "GanttPortfolio", "List", "Paginated", "Table", "Table Compact Actions", "Tree"},
	"ChipInput":    {"Bare", "Filled", "Outlined"},
	"ColorField":   {"Bare", "Filled", "Outlined"},
	"ColorWheel":   {"Default"},
	"PropertyGrid": {"Compact", "Standard"},
	"SpaceField":   {"Bare", "Filled", "Outlined"},
}

// TestVariantsRegisterWithTheirWidget asserts the registered built-in variants
// match the recorded table, and that no init in the package registers a
// variant for a base another file registers.
func TestVariantsRegisterWithTheirWidget(t *testing.T) {
	// The check takes a directory; point it at this package's own directory,
	// which is the test binary's working directory.
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	if st, err := os.Stat(filepath.Join(dir, "variants_register_test.go")); err != nil || st.IsDir() {
		t.Fatalf("cannot locate this package's directory (%s): %v", dir, err)
	}
	for base, want := range wantVariants {
		got := catalog.Variants(base)
		if len(got) == 0 {
			t.Errorf("Variants(%q) is empty; the base or its variants are not registered", base)
			continue
		}
		if !equalVariantNames(got, want) {
			t.Errorf("Variants(%q) = %v, want %v", base, got, want)
		}
	}
	if err := checkVariantsRegisterWithTheirWidget(dir); err != nil {
		t.Error(err)
	}
}

// checkVariantsRegisterWithTheirWidget parses every non-test Go file of dir and
// fails when an init registers a variant for a base whose registration sits in
// another file of the same package. It takes a directory, so the same check is
// the seed of the repository-wide conformance rule.
//
// A base is registered by catalog.Register(catalog.Widget{Name: ...}) in a
// file's init, or by the package's own register(<name>Spec()) helper. A variant
// is registered for a base by catalog.RegisterBuiltinVariant(catalog.Variant{
// Base: ...}) or catalog.RegisterEnumVariants("<base>", ...) inside an init, or
// inside a helper that init calls. The helper's bases are read from its body,
// so a variant may be shipped from a file of its own as long as the base's
// init is the caller.
func checkVariantsRegisterWithTheirWidget(dir string) error {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return err
	}
	for _, pkg := range pkgs {
		fileOfBase := map[string]string{}   // base -> file whose init registers it
		callerOf := map[string]string{}     // helper -> file whose init calls it
		variantsOf := map[string][]string{} // base -> files registering variants for it
		helpersOf := map[string][]string{}  // variant helper -> bases it serves
		baseRegHelper := map[string]bool{}
		filesOf := map[string]*ast.File{}

		for _, f := range pkg.Files {
			filesOf[filepath.Base(fset.Position(f.Pos()).Filename)] = f
		}
		for _, f := range filesOf {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil {
					continue
				}
				// A function that registers bases is a base-registration helper
				// (register(), and the spec helpers): never followed as a
				// variant helper.
				if callsCatalog(fd.Body, "Register") || callsCatalog(fd.Body, "RegisterVariant") {
					baseRegHelper[fd.Name.Name] = true
				}
			}
		}
		for _, f := range filesOf {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil || fd.Name.Name == "init" || baseRegHelper[fd.Name.Name] {
					continue
				}
				if b := registeredBasesIn(fd.Body); len(b) > 0 {
					helpersOf[fd.Name.Name] = b
				}
			}
		}
		for name, f := range filesOf {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Body == nil || fd.Name.Name != "init" {
					continue
				}
				for _, base := range basesInInit(fd) {
					if _, seen := fileOfBase[base]; !seen {
						fileOfBase[base] = name
					}
				}
				for _, base := range variantsIn(fd.Body) {
					variantsOf[base] = append(variantsOf[base], name)
				}
				for _, helper := range helpersCalled(fd.Body) {
					if baseRegHelper[helper] {
						continue
					}
					callerOf[helper] = name
					for _, base := range helpersOf[helper] {
						variantsOf[base] = append(variantsOf[base], name)
					}
				}
			}
		}
		for base, files := range variantsOf {
			reg, ok := fileOfBase[base]
			if !ok {
				// The base is registered by another package's init (a widget
				// package that imports it and registers on that base): import
				// order, not file-name order, decides it, so nothing to check.
				continue
			}
			for _, vf := range files {
				if vf != reg {
					return fmt.Errorf("variants of %q are registered in %s but its base is registered in %s: register base and variants from the same init, in one file", base, vf, reg)
				}
			}
		}
	}
	return nil
}

// callsCatalog reports whether body calls catalog.<name>.
func callsCatalog(body *ast.BlockStmt, name string) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		if id, ok := sel.X.(*ast.Ident); ok && id.Name == "catalog" && sel.Sel.Name == name {
			found = true
		}
		return true
	})
	return found
}

// basesInInit lists the widgets an init registers a base for: the Name of each
// catalog.Widget literal it passes to catalog.Register, and each name the
// package's register(<name>Spec()) helper stamps.
func basesInInit(fd *ast.FuncDecl) []string {
	var out []string
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := ce.Fun.(*ast.Ident); ok && id.Name == "register" && len(ce.Args) == 1 {
			if inner, ok := ce.Args[0].(*ast.CallExpr); ok {
				if id2, ok := inner.Fun.(*ast.Ident); ok {
					if name, ok := baseNameFromSpec(id2.Name); ok {
						out = append(out, name)
					}
				}
			}
		}
		if sel, ok := ce.Fun.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok && id.Name == "catalog" && (sel.Sel.Name == "Register" || sel.Sel.Name == "RegisterVariant") {
				for _, a := range ce.Args {
					if cl, ok := a.(*ast.CompositeLit); ok {
						if nm, ok := literalString(cl, "Name"); ok && nm != "" {
							out = append(out, nm)
						}
					}
				}
			}
		}
		return true
	})
	return out
}

// variantsIn lists the bases a function registers variants for, through
// catalog.RegisterBuiltinVariant and catalog.RegisterEnumVariants.
func variantsIn(body *ast.BlockStmt) []string {
	var out []string
	ast.Inspect(body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		id, ok := sel.X.(*ast.Ident)
		if !ok || id.Name != "catalog" {
			return true
		}
		switch sel.Sel.Name {
		case "RegisterBuiltinVariant":
			if len(ce.Args) == 1 {
				if cl, ok := ce.Args[0].(*ast.CompositeLit); ok {
					if b, ok := literalString(cl, "Base"); ok && b != "" {
						out = append(out, b)
					}
				}
			}
		case "RegisterEnumVariants":
			if len(ce.Args) >= 1 {
				if bl, ok := ce.Args[0].(*ast.BasicLit); ok && bl.Kind == token.STRING {
					if b, err := strconv.Unquote(bl.Value); err == nil && b != "" {
						out = append(out, b)
					}
				}
			}
		}
		return true
	})
	return out
}

// helpersCalled lists the functions an init calls directly.
func helpersCalled(body *ast.BlockStmt) []string {
	var out []string
	ast.Inspect(body, func(n ast.Node) bool {
		ce, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := ce.Fun.(*ast.Ident); ok && id.Name != "init" {
			out = append(out, id.Name)
		}
		return true
	})
	return out
}

// registeredBasesIn is the base list of a variant helper's body: the bases it
// registers variants for are the bases it serves.
func registeredBasesIn(body *ast.BlockStmt) []string { return variantsIn(body) }

// baseNameFromSpec maps a spec constructor's name to the widget name it
// registers: the convention is <widget>Spec, so treeSpec registers "Tree".
func baseNameFromSpec(fn string) (string, bool) {
	if !strings.HasSuffix(fn, "Spec") {
		return "", false
	}
	name := strings.TrimSuffix(fn, "Spec")
	if name == "" || !strings.HasPrefix(name, name[:1]) {
		return "", false
	}
	return name, true
}

func literalString(cl *ast.CompositeLit, key string) (string, bool) {
	for _, e := range cl.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok && id.Name == key {
			if bl, ok := kv.Value.(*ast.BasicLit); ok && bl.Kind == token.STRING {
				s, err := strconv.Unquote(bl.Value)
				return s, err == nil
			}
		}
	}
	return "", false
}

// equalVariantNames compares two ordered variant-name lists.
func equalVariantNames(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
