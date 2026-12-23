package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path"
	"strings"
)

// parseSource parses one in-memory Go source, for the fixture tests of the
// root source gates.
func parseSource(fset *token.FileSet, name, src string) (*ast.File, error) {
	return parser.ParseFile(fset, name, src, parser.ParseComments)
}

// widgetTypeRec is one struct type declared in the tracked tree, for the
// widget-ness fixpoint the source gates share: its directory, its package name,
// its type name, whether it is exported, and the base names of its embedded
// fields.
type widgetTypeRec struct {
	Dir      string // repo-relative slash directory
	File     string // repo-relative slash path of the declaration
	Pkg      string // package clause
	Name     string
	Exported bool
	Embeds   []string // base names of unnamed embedded types
	Fields   []widgetFieldRec
}

// widgetFieldRec is one named field of a widgetTypeRec struct.
type widgetFieldRec struct {
	Name     string
	Exported bool
	IsFunc   bool
	Line     int
}

// widgetTypes loads the tracked tree into records and resolves widget-ness:
// a type is a widget when it embeds core.BaseWidget directly or, transitively,
// another widget. Base names drop the package qualifier, the way the
// composition gate resolves embeds across packages. testdata directories are
// skipped: fixture packages are not widget code.
func widgetTypes(files []trackedGoFile) []widgetTypeRec {
	var recs []widgetTypeRec
	for _, tf := range files {
		if tf.IsTest || strings.Contains(tf.Path, "testdata/") {
			continue
		}
		dir := path.Dir(tf.Path)
		pkg := ""
		if tf.AST.Name != nil {
			pkg = tf.AST.Name.Name
		}
		for _, decl := range tf.AST.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				rec := widgetTypeRec{Dir: dir, File: tf.Path, Pkg: pkg, Name: ts.Name.Name, Exported: ast.IsExported(ts.Name.Name)}
				for _, fl := range st.Fields.List {
					if len(fl.Names) == 0 {
						rec.Embeds = append(rec.Embeds, widgetBaseName(fl.Type))
						continue
					}
					_, isFunc := fl.Type.(*ast.FuncType)
					for _, n := range fl.Names {
						rec.Fields = append(rec.Fields, widgetFieldRec{
							Name:     n.Name,
							Exported: ast.IsExported(n.Name),
							IsFunc:   isFunc,
							Line:     tf.Fset.Position(n.Pos()).Line,
						})
					}
				}
				recs = append(recs, rec)
			}
		}
	}
	// Fixpoint over base type names: BaseWidget is the root, and an embedded
	// widget name makes the embedder one too.
	widget := map[string]bool{"BaseWidget": true}
	for {
		grew := false
		for _, r := range recs {
			if widget[r.Name] {
				continue
			}
			for _, e := range r.Embeds {
				if widget[e] {
					widget[r.Name] = true
					grew = true
					break
				}
			}
		}
		if !grew {
			break
		}
	}
	var out []widgetTypeRec
	for _, r := range recs {
		if widget[r.Name] {
			out = append(out, r)
		}
	}
	return out
}

// widgetBaseName returns the base name of an embedded type expression, walking
// pointers, selectors, generic instantiations and parens.
func widgetBaseName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return widgetBaseName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return widgetBaseName(t.X)
	case *ast.IndexListExpr:
		return widgetBaseName(t.X)
	case *ast.ParenExpr:
		return widgetBaseName(t.X)
	}
	return ""
}

// widgetPackageDirs returns the directories that declare at least one widget
// type, keyed for set lookups.
func widgetPackageDirs(files []trackedGoFile) map[string]bool {
	dirs := map[string]bool{}
	for _, r := range widgetTypes(files) {
		dirs[r.Dir] = true
	}
	return dirs
}

// dirOf returns the repo-relative slash directory of a tracked file path.
func dirOf(p string) string { return path.Dir(p) }
