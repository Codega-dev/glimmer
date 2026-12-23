package glimmer_test

import (
	"go/ast"
	"sort"
	"strings"
	"testing"
)

// TestPillCandidateConformance flags L1 duplicate-chrome candidates from the
// widget grammar (docs/kb/widget-grammar.md): an exported widget whose Draw
// both measures UI text and fills a rounded rect re-implements the
// pill := fill & label shape that Button/Chip/Badge/Avatar/Notice share.
// Candidates migrate toward composition (child Label + container fill) or
// gain a documented reason in pillBacklog. Shrink-only with staleness
// enforcement, like the composition gate.
func TestPillCandidateConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	found := pillCandidates(t, "inputs")
	for _, key := range found {
		if _, ok := pillBacklog[key]; !ok {
			t.Errorf("%s: Draw measures UI text and fills a rounded rect (pill candidate); compose it or add to pillBacklog with a reason", key)
		}
	}
	for entry, reason := range pillBacklog {
		known := false
		for _, key := range found {
			if key == entry {
				known = true
				break
			}
		}
		if !known {
			t.Errorf("stale pillBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// pillBacklog is the pre-existing pill debt captured when the probe landed.
// Shrink-only: burn entries down by composing the widget, never add.
var pillBacklog = map[string]string{
	"inputs/Avatar": "migrate: fill+initials/icon compose to fill & label core",
	"inputs/Badge":  "migrate: pill fill+count compose to fill & label core",
}

// pillCandidates returns "inputs/<Type>" for exported widget types
// whose Draw body references both a UI-text measure and a rounded fill.
func pillCandidates(t *testing.T, pkgRel string) []string {
	t.Helper()
	// Collect Draw bodies per receiver base name.
	drawBodies := map[string][]*ast.BlockStmt{}
	for _, tf := range trackedPackageFiles(trackedGoFiles(t), pkgRel) {
		f := tf.AST
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || len(fd.Recv.List) == 0 {
				continue
			}
			if fd.Name.Name != "Draw" || fd.Body == nil {
				continue
			}
			recv := pillBaseIdent(fd.Recv.List[0].Type)
			if !ast.IsExported(recv) {
				continue
			}
			drawBodies[recv] = append(drawBodies[recv], fd.Body)
		}
	}
	var out []string
	for recv, bodies := range drawBodies {
		measures, fills := false, false
		for _, body := range bodies {
			ast.Inspect(body, func(x ast.Node) bool {
				ce, ok := x.(*ast.CallExpr)
				if !ok {
					return true
				}
				name := pillCallName(ce)
				if strings.HasPrefix(name, "MeasureUIText") {
					measures = true
				}
				if name == "DrawRoundedFilled" || name == "DrawRoundedFilledCornersAA" {
					fills = true
				}
				return true
			})
		}
		if measures && fills {
			out = append(out, pkgRel+"/"+recv)
		}
	}
	sort.Strings(out)
	return out
}

func pillBaseIdent(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return pillBaseIdent(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

func pillCallName(ce *ast.CallExpr) string {
	switch fn := ce.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}
