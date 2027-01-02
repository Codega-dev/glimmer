package slidescript

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/ricochet2200/glimmer/catalogsnapshot"
)

// The snapshot generator maps a widget to its source file by finding
// `type <Name>` anywhere outside cmd, docs and web, so an exported type here
// that shares a widget's name would blank that widget's SourceFile.
func TestNoCatalogNameCollision(t *testing.T) {
	widgets := map[string]bool{}
	for _, e := range catalogsnapshot.Entries {
		widgets[e.Name] = true
	}
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, ".", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range pkgs {
		for fname, f := range p.Files {
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}
				for _, s := range gd.Specs {
					if n := s.(*ast.TypeSpec).Name.Name; ast.IsExported(n) && widgets[n] {
						t.Errorf("%s: type %s collides with the catalog widget of that name", fname, n)
					}
				}
			}
		}
	}
}
