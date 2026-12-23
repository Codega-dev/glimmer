package gatecheck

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
)

// CheckVariantsRegisterWithTheirWidget parses every non-test Go file of dir
// and fails when an init registers a variant for a base whose registration
// sits in another file of the same package. It takes a directory, so both the
// repository-wide conformance gate and a package's own test can call it.
//
// A base is registered by catalog.Register(catalog.Widget{Name: ...}) in a
// file's init, or by the package's own register(<name>Spec()) helper. A variant
// is registered for a base by catalog.RegisterBuiltinVariant(catalog.Variant{
// Base: ...}) or catalog.RegisterEnumVariants("<base>", ...) inside an init, or
// inside a helper that init calls. The helper's bases are read from its body,
// so a variant may be shipped from a file of its own as long as the base's
// init is the caller. A variant registered from a package that imports the
// base's package is not a finding: no init in this package registers the base,
// so import order, not file-name order, decides it.
func CheckVariantsRegisterWithTheirWidget(dir string) error {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(pkgs))
	for name := range pkgs {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		pkg := pkgs[name]
		files := map[string]*ast.File{}
		for path, f := range pkg.Files {
			files[filepath.Base(path)] = f
		}
		if err := checkPackageFiles(files); err != nil {
			return err
		}
	}
	return nil
}

// CheckVariantRegistrations checks one package's Go sources (keyed by file
// name) for an init that registers a variant for a base another file's init
// registers. It parses each source, so it is the in-memory form used by the
// repository-wide gate and its fixture self-test.
func CheckVariantRegistrations(sources map[string]string) error {
	names := make([]string, 0, len(sources))
	for name := range sources {
		names = append(names, name)
	}
	sort.Strings(names)
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, name := range names {
		f, err := parser.ParseFile(fset, name, sources[name], 0)
		if err != nil {
			return err
		}
		files[name] = f
	}
	return checkPackageFiles(files)
}

// checkPackageFiles runs the init-order check over one package's files.
func checkPackageFiles(filesOf map[string]*ast.File) error {
	fileOfBase := map[string]string{}   // base -> file whose init registers it
	variantsOf := map[string][]string{} // base -> files registering variants for it
	helpersOf := map[string][]string{}  // variant helper -> bases it serves
	baseRegHelper := map[string]bool{}

	names := make([]string, 0, len(filesOf))
	for name := range filesOf {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		f := filesOf[name]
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
	for _, name := range names {
		f := filesOf[name]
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
	for _, name := range names {
		f := filesOf[name]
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
				for _, base := range helpersOf[helper] {
					variantsOf[base] = append(variantsOf[base], name)
				}
			}
		}
	}
	bases := make([]string, 0, len(variantsOf))
	for base := range variantsOf {
		bases = append(bases, base)
	}
	sort.Strings(bases)
	for _, base := range bases {
		reg, ok := fileOfBase[base]
		if !ok {
			// The base is registered by another package's init (a widget
			// package that imports it and registers on that base): import
			// order, not file-name order, decides it, so nothing to check.
			continue
		}
		for _, vf := range variantsOf[base] {
			if vf != reg {
				return fmt.Errorf("variants of %q are registered in %s but its base is registered in %s: register base and variants from the same init, in one file", base, vf, reg)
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
