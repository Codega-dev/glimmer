package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file locks the spacing-scale migration in: role-named Space multiples
// for layout gaps and container insets, and themed (or deliberately-fixed)
// spacing constants. Both gates are deterministic AST scans in the style of
// the Build hygiene gates (same package), full tier: they skip under -short
// and run in the full `go test ./...` pass.
//
// The vocabulary comes from the owner-approved scale in theme/theme.go:
// GapUnitTight (1), GapUnitDefault (2), GapUnitLoose (3) name gap jobs;
// InsetUnitSm (2), InsetUnitMd (3), InsetUnitLg (4), InsetUnitXL (6) name
// inset jobs. A plain unit count is only for geometry private to the widget
// (a size, an offset that belongs to one drawing).

// spacingPackages are the glimmer widget packages the spacing gates scan:
// every package that defines a widget type, or an explicit exclusion with a
// reason in widget_scope_conformance_test.go (diagram/view is pending its
// pre-existing raw spacing constants).
var spacingPackages = []string{
	"charts",
	"datetime",
	"dialogs",
	"dnd",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"layout",
	"menus",
	"print/book",
	"uml",
}

// spacingPkgFiles parses every non-test `.go` file (including `.glimmer.go`)
// in pkgDir and returns the file set, the repo-relative slash-path keys in
// sorted order, the parsed files, and the raw source lines per key (for the
// `conformance:ignore` directive check).
func spacingPkgFiles(t *testing.T, repoRoot, pkgRel string) (*token.FileSet, []string, map[string]*ast.File, map[string][]string) {
	t.Helper()
	pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", pkgDir, err)
	}
	files := map[string]*ast.File{}
	for _, pkg := range pkgs {
		if strings.HasSuffix(pkg.Name, "_test") {
			continue
		}
		for path, f := range pkg.Files {
			rel, err := filepath.Rel(repoRoot, path)
			if err != nil {
				t.Fatalf("relativize %s: %v", path, err)
			}
			files[filepath.ToSlash(rel)] = f
		}
	}
	keys := make([]string, 0, len(files))
	lines := map[string][]string{}
	for k := range files {
		keys = append(keys, k)
		raw, err := os.ReadFile(filepath.Join(repoRoot, filepath.FromSlash(k)))
		if err != nil {
			t.Fatalf("read %s: %v", k, err)
		}
		lines[k] = strings.Split(string(raw), "\n")
	}
	sort.Strings(keys)
	return fset, keys, files, lines
}

// spacingRoleFinding is one Space(<literal>) call that names a gap or inset
// job by number instead of by role name. Key is the repo-relative slash path
// (stable under line shifts); advice carries file:line plus the role to use.
type spacingRoleFinding struct {
	file   string
	advice string
	pos    token.Pos
}

// isSpaceCall reports whether e is a Space(...) call — a bare Space or any
// receiver ending in .Space (tok.Space, tk.Space, theme.Active().Tokens.Space)
// — and returns its arguments.
func isSpaceCall(e ast.Expr) ([]ast.Expr, bool) {
	ce, ok := e.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	switch fn := ce.Fun.(type) {
	case *ast.Ident:
		if fn.Name != "Space" {
			return nil, false
		}
	case *ast.SelectorExpr:
		if fn.Sel.Name != "Space" {
			return nil, false
		}
	default:
		return nil, false
	}
	return ce.Args, true
}

// spaceLiteralUnits returns the numeric value of a Space(<int or float
// literal>) single argument, or false for any other argument shape.
func spaceLiteralUnits(args []ast.Expr) (float64, bool) {
	if len(args) != 1 {
		return 0, false
	}
	lit, ok := args[0].(*ast.BasicLit)
	if !ok || (lit.Kind != token.INT && lit.Kind != token.FLOAT) {
		return 0, false
	}
	v, err := strconv.ParseFloat(lit.Value, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// gapRoleName names the gap role for units 1, 2 and 3, or "" when the value
// is not a gap role (a private size, a fractional offset).
func gapRoleName(u float64) string {
	switch u {
	case 1:
		return "theme.GapUnitTight"
	case 2:
		return "theme.GapUnitDefault"
	case 3:
		return "theme.GapUnitLoose"
	}
	return ""
}

// insetRoleName names the inset role for units 2, 3, 4 and 6, or "" when the
// value is not an inset role (a 4px inset has no role and stays Space(1)).
func insetRoleName(u float64) string {
	switch u {
	case 2:
		return "theme.InsetUnitSm"
	case 3:
		return "theme.InsetUnitMd"
	case 4:
		return "theme.InsetUnitLg"
	case 6:
		return "theme.InsetUnitXL"
	}
	return ""
}

// spacingRoleFindings implements TestNamedSpacingRoles: every Space(<int or
// float literal>) with gap-role units (1, 2, 3) in a layout-gap argument or
// on the right of an assignment to a Gap/*Gap field, and every such call
// with inset-role units (2, 3, 4, 6) in a render.Box literal or on the right
// of an assignment to a Padding/*Padding field. Each finding names the role
// to resolve through instead. Results dedupe by call position: a Box that is
// itself the right side of a Padding assignment reports once.
func spacingRoleFindings(t *testing.T, repoRoot, pkgRel string) []spacingRoleFinding {
	t.Helper()
	fset, keys, files, _ := spacingPkgFiles(t, repoRoot, pkgRel)
	seen := map[token.Pos]bool{}
	var out []spacingRoleFinding
	add := func(key string, call *ast.CallExpr, advice string) {
		if seen[call.Pos()] {
			return
		}
		seen[call.Pos()] = true
		pos := fset.Position(call.Pos())
		out = append(out, spacingRoleFinding{
			file:   key,
			pos:    call.Pos(),
			advice: key + ":" + itoa(pos.Line) + ": " + advice,
		})
	}
	for _, key := range keys {
		f := files[key]
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.CallExpr:
				gapArgs, ok := layoutGapArgIndexes(compCallName(x))
				if !ok {
					return true
				}
				for _, gi := range gapArgs {
					if gi >= len(x.Args) {
						continue
					}
					args, ok := isSpaceCall(x.Args[gi])
					if !ok {
						continue
					}
					u, ok := spaceLiteralUnits(args)
					if !ok {
						continue
					}
					if role := gapRoleName(u); role != "" {
						ce := x.Args[gi].(*ast.CallExpr)
						add(key, ce, "Space("+litText(args[0])+") as layout gap — use "+role+" so the job reads the same everywhere")
					}
				}
				return true
			case *ast.AssignStmt:
				for i, lhs := range x.Lhs {
					var field string
					switch l := lhs.(type) {
					case *ast.SelectorExpr:
						field = l.Sel.Name
					case *ast.Ident:
						if x.Tok == token.DEFINE {
							continue
						}
						field = l.Name
					default:
						continue
					}
					var rhs ast.Expr
					if len(x.Rhs) == 1 {
						rhs = x.Rhs[0]
					} else if x.Tok == token.ASSIGN && i < len(x.Rhs) {
						rhs = x.Rhs[i]
					} else {
						continue
					}
					isGap := field == "Gap" || strings.HasSuffix(field, "Gap")
					isPad := field == "Padding" || strings.HasSuffix(field, "Padding")
					if !isGap && !isPad {
						continue
					}
					ast.Inspect(rhs, func(m ast.Node) bool {
						ce, ok := m.(*ast.CallExpr)
						if !ok {
							return true
						}
						args, ok := isSpaceCall(ce)
						if !ok {
							return true
						}
						u, ok := spaceLiteralUnits(args)
						if !ok {
							return true
						}
						if isGap {
							if role := gapRoleName(u); role != "" {
								add(key, ce, "Space("+litText(args[0])+") assigned to "+field+" — use "+role)
							}
						}
						if isPad {
							if role := insetRoleName(u); role != "" {
								add(key, ce, "Space("+litText(args[0])+") assigned to "+field+" — use "+role)
							}
						}
						return true
					})
				}
				return true
			case *ast.CompositeLit:
				base := ""
				switch typ := x.Type.(type) {
				case *ast.Ident:
					base = typ.Name
				case *ast.SelectorExpr:
					base = typ.Sel.Name
				}
				if base != "Box" {
					return true
				}
				var calls []*ast.CallExpr
				ast.Inspect(x, func(m ast.Node) bool {
					if ce, ok := m.(*ast.CallExpr); ok {
						if args, ok := isSpaceCall(ce); ok {
							if u, ok := spaceLiteralUnits(args); ok && insetRoleName(u) != "" {
								calls = append(calls, ce)
							}
						}
					}
					return true
				})
				for _, ce := range calls {
					args, _ := isSpaceCall(ce)
					u, _ := spaceLiteralUnits(args)
					add(key, ce, "Space("+litText(args[0])+") in render.Box — use "+insetRoleName(u))
				}
				return false
			}
			return true
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].file != out[j].file {
			return out[i].file < out[j].file
		}
		return out[i].pos < out[j].pos
	})
	return out
}

// litText renders the literal argument for advice lines.
func litText(e ast.Expr) string {
	if lit, ok := e.(*ast.BasicLit); ok {
		return lit.Value
	}
	return "?"
}

// namedSpacingBacklog holds the per-file Space(<literal>) counts left after
// the migration. Shrink-only: convert a file's sites to role names and drop
// its entry, never add. A count that rises, or an entry higher than the
// findings (or whose file is clean), fails the gate.
//
// Seeded from the HEAD scan (41 findings): layout gaps still written as
// Space(1) / Space(2), Gap assignments, and render.Box sides in files owned
// by other spacing plans — convert entry by entry in those plans.
var namedSpacingBacklog = map[string]int{
	"datetime/date_time_picker.go": 1,
	"datetime/duration.go":         2,
	"editors/flavor_markdown.go":   1,
	"files/file_explorer_edit.go":  2,
	"inputs/button.go":             1,
	"inputs/buttonstyles.go":       14,
	"inputs/colorfield.go":         1,
	"inputs/condition.go":          1,
	"inputs/filter_editor.go":      1,
	"inputs/menu_avatar_cell.go":   1,
	"inputs/notificationlist.go":   1,
	"inputs/ruleeditor_tree.go":    1,
	"inputs/tree_layout.go":        1,
	"uml/card.go":                  5,
}

// compareSpacingBacklog diffs the backlog's expected per-file counts against
// the observed ones. Missing lists observed files with no entry (new debt),
// over lists files whose count rose past the entry, and stale lists entries
// higher than the findings — including entries whose file is now clean. All
// three are sorted for stable output. Pure: unit-tested with synthetic
// inputs by TestNamedSpacingBacklogCompare.
func compareSpacingBacklog(backlog, found map[string]int) (missing, over, stale []string) {
	for f, n := range found {
		if n <= 0 {
			continue
		}
		entry, ok := backlog[f]
		if !ok {
			missing = append(missing, f)
		} else if n > entry {
			over = append(over, f)
		}
	}
	for f, entry := range backlog {
		if found[f] < entry {
			stale = append(stale, f)
		}
	}
	sort.Strings(missing)
	sort.Strings(over)
	sort.Strings(stale)
	return missing, over, stale
}

// TestNamedSpacingRoles requires layout gaps and container insets written as
// Space(<literal>) to name the gap or inset role for their units instead.
// Backlogged per-file counts only shrink: a new file, a risen count, or a
// stale entry fails the gate; converting a file's sites drops its entry.
func TestNamedSpacingRoles(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	found := map[string]int{}
	byFile := map[string][]string{}
	for _, pkgRel := range spacingPackages {
		for _, f := range spacingRoleFindings(t, repoRoot, pkgRel) {
			found[f.file]++
			byFile[f.file] = append(byFile[f.file], f.advice)
		}
	}
	missing, over, stale := compareSpacingBacklog(namedSpacingBacklog, found)
	for _, f := range missing {
		t.Errorf("spacing roles: %s has %d finding(s) with no backlog entry — convert to role names or add a backlog entry:\n  %s", f, found[f], strings.Join(byFile[f], "\n  "))
	}
	for _, f := range over {
		t.Errorf("spacing roles: %s rose to %d findings (entry %d) — convert the new sites or raise the entry:\n  %s", f, found[f], namedSpacingBacklog[f], strings.Join(byFile[f], "\n  "))
	}
	for _, f := range stale {
		t.Errorf("stale namedSpacingBacklog entry %q (entry %d, now %d findings): lower it or drop it", f, namedSpacingBacklog[f], found[f])
	}
}

// TestNamedSpacingBacklogCompare unit-tests the backlog comparison over
// synthetic inputs: an exact match passes silent, a file without an entry
// reports missing, a risen count reports over, and a high entry or a clean
// file reports stale.
func TestNamedSpacingBacklogCompare(t *testing.T) {
	t.Run("exact match passes", func(t *testing.T) {
		backlog := map[string]int{"a.go": 2, "b.go": 1}
		found := map[string]int{"a.go": 2, "b.go": 1}
		missing, over, stale := compareSpacingBacklog(backlog, found)
		if len(missing) != 0 || len(over) != 0 || len(stale) != 0 {
			t.Errorf("exact match reported missing=%v over=%v stale=%v, want all empty", missing, over, stale)
		}
	})
	t.Run("missing over stale", func(t *testing.T) {
		backlog := map[string]int{"exact.go": 2, "over.go": 1, "stale.go": 3, "gone.go": 1}
		found := map[string]int{"exact.go": 2, "over.go": 4, "stale.go": 1, "new.go": 2}
		missing, over, stale := compareSpacingBacklog(backlog, found)
		if len(missing) != 1 || missing[0] != "new.go" {
			t.Errorf("missing=%v, want [new.go]", missing)
		}
		if len(over) != 1 || over[0] != "over.go" {
			t.Errorf("over=%v, want [over.go]", over)
		}
		if len(stale) != 2 || stale[0] != "gone.go" || stale[1] != "stale.go" {
			t.Errorf("stale=%v, want [gone.go stale.go]", stale)
		}
	})
	t.Run("zero findings are clean", func(t *testing.T) {
		missing, over, stale := compareSpacingBacklog(map[string]int{}, map[string]int{"a.go": 0})
		if len(missing) != 0 || len(over) != 0 || len(stale) != 0 {
			t.Errorf("zero findings reported missing=%v over=%v stale=%v, want all empty", missing, over, stale)
		}
	})
}

// spacingConstFinding is one raw-pixel spacing declaration. Key is the
// repo-relative slash path; reason carries file:line for jump-to.
type spacingConstFinding struct {
	key    string
	reason string
}

// hasSpacingName reports whether a declared name is a spacing constant: it
// contains pad, gap, inset, margin, gutter or spacing in any case.
func hasSpacingName(name string) bool {
	lower := strings.ToLower(name)
	for _, k := range []string{"pad", "gap", "inset", "margin", "gutter", "spacing"} {
		if strings.Contains(lower, k) {
			return true
		}
	}
	return false
}

// hasUnitsSuffix reports whether a declared name is already a themed
// multiple: it ends in Mult, Multiple or Units.
func hasUnitsSuffix(name string) bool {
	lower := strings.ToLower(name)
	for _, s := range []string{"mult", "multiple", "units"} {
		if strings.HasSuffix(lower, s) {
			return true
		}
	}
	return false
}

// intLitValue returns the value of a non-zero integer literal, or false for
// any other expression shape (including zero, floats and unary negatives,
// which are sentinels and offsets rather than spacing constants).
func intLitValue(e ast.Expr) (int64, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	v, err := strconv.ParseInt(lit.Value, 0, 64)
	if err != nil || v == 0 {
		return 0, false
	}
	return v, true
}

// hasSpacingIgnore reports whether the finding at 1-based line carries a
// `conformance:ignore custom-spacing -- <reason>` directive on its own line
// or the line above — the deliberate-exception mark for values that must not
// scale with the theme. It is the shared directive parser, so a directive
// without a rule name or a reason does not suppress anything.
func hasSpacingIgnore(lines []string, line int) bool {
	directives := map[int][]ignoreDirective{}
	for i, text := range lines {
		d, ok, err := parseIgnoreDirective(text)
		if ok && err == nil {
			directives[i+1] = append(directives[i+1], d)
		}
	}
	return ignoresOnLine(directives, "custom-spacing", line)
}

// compositeBaseIsExported reports whether a composite literal constructs an
// exported type — widget-API construction whose per-instance defaults live
// under the catalog (GridSpacing) rather than hidden spacing constants. Only
// literals of unexported (private geometry table) types report.
func compositeBaseIsExported(cl *ast.CompositeLit) bool {
	switch typ := cl.Type.(type) {
	case *ast.Ident:
		return ast.IsExported(typ.Name)
	case *ast.SelectorExpr:
		return ast.IsExported(typ.Sel.Name)
	}
	return false
}

// spacingConstFindings implements TestSpacingConstantsAreThemed: an int
// constant, variable, `:=` local or keyed composite field whose name is a
// spacing name and whose value is a non-zero integer literal — unless the
// name is already a themed multiple (Mult/Multiple/Units suffix) or the
// line (or the line above) carries the custom-spacing ignore directive. The
// single-name declaration forms only: multi-name specs pair names to values
// positionally and stay out of the check.
func spacingConstFindings(t *testing.T, repoRoot, pkgRel string) []spacingConstFinding {
	t.Helper()
	fset, keys, files, lines := spacingPkgFiles(t, repoRoot, pkgRel)
	var out []spacingConstFinding
	report := func(key string, pos token.Pos, kind, name string, v int64) {
		if hasSpacingIgnore(lines[key], fset.Position(pos).Line) {
			return
		}
		p := fset.Position(pos)
		out = append(out, spacingConstFinding{
			key:    key,
			reason: key + ":" + itoa(p.Line) + ": " + kind + " " + name + " = " + strconv.FormatInt(v, 10) + " is a raw spacing constant — resolve through Space (a role name or a ...Units multiple), or mark deliberately-fixed with // conformance:ignore custom-spacing <reason>",
		})
	}
	for _, key := range keys {
		f := files[key]
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.GenDecl:
				if x.Tok != token.CONST && x.Tok != token.VAR {
					return true
				}
				for _, s := range x.Specs {
					vs, ok := s.(*ast.ValueSpec)
					if !ok || len(vs.Names) != 1 || len(vs.Values) != 1 {
						continue
					}
					name := vs.Names[0].Name
					if !hasSpacingName(name) || hasUnitsSuffix(name) {
						continue
					}
					if v, ok := intLitValue(vs.Values[0]); ok {
						kind := "const"
						if x.Tok == token.VAR {
							kind = "var"
						}
						report(key, vs.Pos(), kind, name, v)
					}
				}
				return true
			case *ast.AssignStmt:
				if len(x.Lhs) != len(x.Rhs) {
					return true
				}
				for i, lhs := range x.Lhs {
					id, ok := lhs.(*ast.Ident)
					if !ok {
						continue
					}
					if x.Tok != token.DEFINE && x.Tok != token.ASSIGN {
						continue
					}
					if x.Tok == token.ASSIGN && len(x.Lhs) != 1 {
						continue
					}
					if !hasSpacingName(id.Name) || hasUnitsSuffix(id.Name) {
						continue
					}
					if v, ok := intLitValue(x.Rhs[i]); ok {
						kind := "assign"
						if x.Tok == token.DEFINE {
							kind = "local"
						}
						report(key, x.Pos(), kind, id.Name, v)
					}
				}
				return true
			case *ast.CompositeLit:
				if compositeBaseIsExported(x) {
					return true
				}
				for _, el := range x.Elts {
					kv, ok := el.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					id, ok := kv.Key.(*ast.Ident)
					if !ok {
						continue
					}
					if !hasSpacingName(id.Name) || hasUnitsSuffix(id.Name) {
						continue
					}
					if v, ok := intLitValue(kv.Value); ok {
						report(key, el.Pos(), "field", id.Name, v)
					}
				}
				return true
			}
			return true
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

// TestSpacingConstantsAreThemed requires every spacing-named constant,
// variable, `:=` local and keyed struct field in the widget packages to
// resolve through the Space grid — a role name or a ...Units multiple
// passed to Space — unless the line marks it deliberately fixed with
// `conformance:ignore custom-spacing <reason>` (hairline and divider
// offsets, hit slop, drag thresholds, world-unit routing geometry, glyph
// sizes and other values that must not scale with the theme). No backlog:
// a finding is fixed or marked, never listed.
func TestSpacingConstantsAreThemed(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	for _, pkgRel := range spacingPackages {
		for _, f := range spacingConstFindings(t, repoRoot, pkgRel) {
			t.Errorf("%s", f.reason)
		}
	}
}
