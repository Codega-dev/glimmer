package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file enforces Build() hygiene for designed `.glimmer.go` files: the
// structural rules that make `open_file_dialog.glimmer.go` reviewable again
// after its designer-regenerated drift. All three gates are deterministic
// AST scans in the style of TestCompositionConformance (same package, so the
// compCallName / compBaseIdent helpers there are reused, not redefined).
// Failures emit "<file>:<line>: <reason>" for jump-to navigation, and every
// backlog is shrink-only with staleness enforcement.
//
// Deliberately NOT gated here: the `wire()` sizing/adornment split
// (SetMinSize / SetPreferredSize / SetLeadingIcon living in wire() rather
// than Build()). The designer has no per-instance min/max/preferred
// overrides — sizing is Fixed or Stretch, intrinsics belong to the widget
// (see design-bundle conventions and sourcetrip's hints model, which only
// carries fixedW/fixedH/stretchH/stretchV). The generator dropping those
// setters on save is correct behaviour, not fidelity loss, so the only
// action was fixing the stale `wire()` comment that called it a drop.

// hygienePackages are the glimmer widget packages the Build() hygiene gates
// scan. Every package that defines a widget type is listed here or excluded
// with a reason in widget_scope_conformance_test.go; only packages carrying
// `.glimmer.go` files produce findings today.
var hygienePackages = []string{
	"charts",
	"datetime",
	"diagram/view",
	"dialogs",
	"dnd",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"layout",
	"print/book",
	"uml",
}

// TestBuildNoRuntimeStateWrites flags two Build() smells that made the
// dialog's `.glimmer.go` fork its runtime behaviour:
//
//   - writes to runtime-owned fields (`Enabled`, which must go through
//     SetEnabled so applyVisualState runs; `IconName`, which wire()
//     owns via styleToolbarButton). Plain config fields without setters
//     (Columns, Ratio, RowPadV, SortOptions) are intentionally NOT flagged.
//   - re-assigning constructor-provided values (Checkbox Options passed to
//     NewCheckbox then overwritten with the same literal).
func TestBuildNoRuntimeStateWrites(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	found := map[string]bool{}
	for _, pkgRel := range hygienePackages {
		for _, f := range buildStateFindings(t, repoRoot, pkgRel) {
			found[f.key] = true
			if _, ok := stateWriteBacklog[f.key]; !ok {
				t.Errorf("%s: %s", f.key, f.reason)
			}
		}
	}
	for entry, reason := range stateWriteBacklog {
		if !found[entry] {
			t.Errorf("stale stateWriteBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// runtimeOwnedFields maps a directly-assigned Build() field to the fix.
var runtimeOwnedFields = map[string]string{
	"Enabled":  "use SetEnabled so applyVisualState runs; a direct write skips it",
	"IconName": "icons are runtime chrome owned by wire(); declaring one in Build forks it on the next designer save",
}

// stateWriteBacklog is shrink-only and currently empty. Its former entry
// (files/open_file_dialog.glimmer.go re-assigning the hidden checkbox's
// Options after the NewCheckbox argument) was a conflict with the garnish designer: garnish's
// writer (app/sourcetrip, the field-line pass) emitted a Checkbox's Options
// both as the NewCheckbox argument and as a field line. The writer now skips
// constructor-argument properties the way it skips a Notice's Body, so the
// line and its entry are gone. Do not re-add without a reason.
var stateWriteBacklog = map[string]string{}

// TestBuildLayoutGapsAreTokens requires layout gaps in Build() to resolve
// through tk.Space multiples — a bare numeric literal is the magic number
// the custom-spacing gate would flag anywhere else, and `.glimmer.go` files
// are currently skipped by that rule. Backlogged pre-existing debt only;
// new files must be clean.
func TestBuildLayoutGapsAreTokens(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	found := map[string]bool{}
	for _, pkgRel := range hygienePackages {
		for _, f := range buildLayoutGapFindings(t, repoRoot, pkgRel) {
			found[f.key] = true
			if _, ok := layoutGapBacklog[f.key]; !ok {
				t.Errorf("%s: %s", f.key, f.reason)
			}
		}
	}
	for entry, reason := range layoutGapBacklog {
		if !found[entry] {
			t.Errorf("stale layoutGapBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// layoutGapBacklog is the pre-existing raw-gap debt. Shrink-only: convert to
// Space(n) entry by entry, never add.
var layoutGapBacklog = map[string]string{}

// TestBuildDialogConventions pins the two dialog-shape rules that are
// cheap to detect and need a human to fix:
//
//   - id prefix: a dialog embedding *dialogs.Dialog and constructed as
//     NewX(id) supports stacked multi-instance use only when every child id
//     derives from the receiver's ID(). Fixed string ids collapse coexisting
//     instances. Dialogs that deliberately hold (not embed) their *Dialog —
//     e.g. ColorPickerDialog, a shared build-once instance — keep fixed ids
//     and are exempt by construction: the detector only sees embeds.
//   - action-row order: a button row must read spacer-first
//     (spacer, cancel, open), never spacer-between (cancel, spacer, open).
//     Reordering changes the visual, so the gate reports rather than fixes.
func TestBuildDialogConventions(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	foundID := map[string]bool{}
	foundRow := map[string]bool{}
	for _, pkgRel := range hygienePackages {
		dialogs := hygieneDialogTypes(t, repoRoot, pkgRel)
		for _, f := range buildDialogIDFindings(t, repoRoot, pkgRel, dialogs) {
			foundID[f.key] = true
			if _, ok := dialogIDBacklog[f.key]; !ok {
				t.Errorf("%s: %s", f.key, f.reason)
			}
		}
		for _, f := range buildActionRowFindings(t, repoRoot, pkgRel, dialogs) {
			foundRow[f.key] = true
			if _, ok := actionRowBacklog[f.key]; !ok {
				t.Errorf("%s: %s", f.key, f.reason)
			}
		}
	}
	for entry, reason := range dialogIDBacklog {
		if !foundID[entry] {
			t.Errorf("stale dialogIDBacklog entry %q (%s): remove it", entry, reason)
		}
	}
	for entry, reason := range actionRowBacklog {
		if !foundRow[entry] {
			t.Errorf("stale actionRowBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// dialogIDBacklog is empty: the only fixed-id dialog (ColorPickerDialog)
// holds rather than embeds its *Dialog, so the detector skips it by
// construction. A future dialog that embeds *Dialog with fixed child ids
// fails here; add a shrink-only entry only with a reason.
var dialogIDBacklog = map[string]string{}

// actionRowBacklog exempts rows whose reorder needs visual sign-off.
var actionRowBacklog = map[string]string{
	"files/open_file_dialog.glimmer.go": "btnRow orders cancel, spacer, open; spacer-first needs visual sign-off",
}

// hygieneFinding is one Build() violation. Key is the repo-relative slash
// path (stable under line shifts); the reason carries file:line for jump-to.
type hygieneFinding struct {
	key    string
	reason string
}

// hygieneGlimmerFiles parses pkgDir and returns its `.glimmer.go` files with
// their repo-relative slash-path keys, sorted for stable output.
func hygieneGlimmerFiles(t *testing.T, repoRoot, pkgRel string) (*token.FileSet, []string, map[string]*ast.File) {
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
			if strings.HasSuffix(path, ".glimmer.go") {
				rel, err := filepath.Rel(repoRoot, path)
				if err != nil {
					t.Fatalf("relativize %s: %v", path, err)
				}
				files[filepath.ToSlash(rel)] = f
			}
		}
	}
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return fset, keys, files
}

// hygieneBuildBodies returns every Build method body in f with its receiver
// base type name, in source order.
func hygieneBuildBodies(f *ast.File) []struct {
	recv string
	body *ast.BlockStmt
} {
	var out []struct {
		recv string
		body *ast.BlockStmt
	}
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Recv == nil || len(fd.Recv.List) == 0 {
			continue
		}
		if fd.Name.Name != "Build" || fd.Body == nil {
			continue
		}
		out = append(out, struct {
			recv string
			body *ast.BlockStmt
		}{recv: compBaseIdent(fd.Recv.List[0].Type), body: fd.Body})
	}
	return out
}

// buildStateFindings implements TestBuildNoRuntimeStateWrites.
func buildStateFindings(t *testing.T, repoRoot, pkgRel string) []hygieneFinding {
	t.Helper()
	fset, keys, files := hygieneGlimmerFiles(t, repoRoot, pkgRel)
	var out []hygieneFinding
	for _, key := range keys {
		f := files[key]
		for _, b := range hygieneBuildBodies(f) {
			checkboxLocals := map[string]bool{}
			ast.Inspect(b.body, func(x ast.Node) bool {
				as, ok := x.(*ast.AssignStmt)
				if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
					return true
				}
				lhs, ok := as.Lhs[0].(*ast.Ident)
				if !ok {
					return true
				}
				if ce, ok := as.Rhs[0].(*ast.CallExpr); ok && compCallName(ce) == "NewCheckbox" {
					checkboxLocals[lhs.Name] = true
				}
				return true
			})
			ast.Inspect(b.body, func(x ast.Node) bool {
				as, ok := x.(*ast.AssignStmt)
				if !ok {
					return true
				}
				for _, lhs := range as.Lhs {
					sel, ok := lhs.(*ast.SelectorExpr)
					if !ok {
						continue
					}
					base, ok := sel.X.(*ast.Ident)
					if !ok {
						continue
					}
					pos := fset.Position(as.Pos())
					if msg, bad := runtimeOwnedFields[sel.Sel.Name]; bad {
						out = append(out, hygieneFinding{
							key:    key + ": " + base.Name + "." + sel.Sel.Name,
							reason: key + ":" + itoa(pos.Line) + ": Build writes " + base.Name + "." + sel.Sel.Name + " — " + msg,
						})
					}
					if sel.Sel.Name == "Options" && checkboxLocals[base.Name] {
						out = append(out, hygieneFinding{
							key:    key + ": " + base.Name + ".Options",
							reason: key + ":" + itoa(pos.Line) + ": " + base.Name + ".Options re-assigns the NewCheckbox constructor value — pass it once via the constructor",
						})
					}
				}
				return true
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

// buildLayoutGapFindings implements TestBuildLayoutGapsAreTokens: flags
// NewVerticalLayout / NewHorizontalLayout calls whose gap is a bare numeric
// literal instead of a Space() expression. NewWrapLayout (both spacing
// arguments) and NewGridLayout (the two gap arguments after the column
// count) are the same rule: a bare literal there is a magic number the
// custom-spacing gate would flag anywhere else. The 0 ("no gap") and 1
// (hairline sentinel) literals are allowed, matching garnish's
// custom-spacing rule.
func buildLayoutGapFindings(t *testing.T, repoRoot, pkgRel string) []hygieneFinding {
	t.Helper()
	fset, keys, files := hygieneGlimmerFiles(t, repoRoot, pkgRel)
	var out []hygieneFinding
	for _, key := range keys {
		f := files[key]
		for _, b := range hygieneBuildBodies(f) {
			out = append(out, buildLayoutGapFindingsInBody(fset, key, b.body)...)
		}
	}
	return out
}

// layoutGapArgIndexes returns the argument positions holding layout gaps
// for a layout constructor name, or false when the call is not a layout
// gap site. NewGridLayout's first argument is the column count, so only
// the two trailing gap arguments are reported.
func layoutGapArgIndexes(name string) ([]int, bool) {
	switch name {
	case "NewVerticalLayout", "NewHorizontalLayout":
		return []int{0}, true
	case "NewWrapLayout":
		return []int{0, 1}, true
	case "NewGridLayout":
		return []int{1, 2}, true
	case "NewAutoGridLayout":
		return []int{0, 1, 2}, true
	}
	return nil, false
}

// isGapSentinelValue reports whether lit is the allowed 0 ("no gap") or 1
// (hairline sentinel) literal, matching garnish's custom-spacing rule.
func isGapSentinelValue(lit *ast.BasicLit) bool {
	if lit.Kind != token.INT && lit.Kind != token.FLOAT {
		return false
	}
	v, err := strconv.ParseFloat(lit.Value, 64)
	return err == nil && (v == 0 || v == 1)
}

// buildLayoutGapFindingsInBody scans one Build body for bare-literal layout
// gaps. Extracted from buildLayoutGapFindings so the sentinel table test
// can run the same classification over synthetic Build bodies.
func buildLayoutGapFindingsInBody(fset *token.FileSet, key string, body *ast.BlockStmt) []hygieneFinding {
	var out []hygieneFinding
	ast.Inspect(body, func(x ast.Node) bool {
		ce, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := compCallName(ce)
		gapArgs, ok := layoutGapArgIndexes(name)
		if !ok {
			return true
		}
		for _, gi := range gapArgs {
			if gi >= len(ce.Args) {
				continue
			}
			if lit, ok := ce.Args[gi].(*ast.BasicLit); ok && !isGapSentinelValue(lit) {
				pos := fset.Position(ce.Pos())
				out = append(out, hygieneFinding{
					key:    key,
					reason: key + ":" + itoa(pos.Line) + ": " + name + "(" + lit.Value + ") is a raw gap — use tk.Space(n) so the grid unit stays single-sourced",
				})
			}
		}
		return true
	})
	return out
}

// TestBuildLayoutGapSentinels pins the literal classification over synthetic
// Build bodies: 0 and 1 pass (the no-gap and hairline sentinels garnish's
// custom-spacing allows), any other literal fails, and the multi-argument
// constructors check each gap position independently.
func TestBuildLayoutGapSentinels(t *testing.T) {
	cases := []struct {
		name string
		call string
		want int
	}{
		{"vertical zero passes", "NewVerticalLayout(0)", 0},
		{"vertical one passes", "NewVerticalLayout(1)", 0},
		{"vertical eight fails", "NewVerticalLayout(8)", 1},
		{"horizontal one passes", "NewHorizontalLayout(1)", 0},
		{"horizontal eight fails", "NewHorizontalLayout(8)", 1},
		{"wrap mixed fails once", "NewWrapLayout(4, 0)", 1},
		{"wrap zeroes pass", "NewWrapLayout(0, 1)", 0},
		{"grid gaps fail independently", "NewGridLayout(2, 8, 1)", 1},
		{"grid zeroes pass", "NewGridLayout(2, 0, 0)", 0},
		{"auto grid literals fail", "NewAutoGridLayout(220, 16, 16)", 3},
		{"auto grid tokens pass", "NewAutoGridLayout(tk.Space(55), 0, 0)", 0},
		{"space expression passes", "NewVerticalLayout(tk.Space(2))", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			src := "package synth\nfunc (w *Widget) Build() {\n\t_ = " + tc.call + "\n}\n"
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, "synth.go", src, 0)
			if err != nil {
				t.Fatalf("parse synthetic Build: %v", err)
			}
			var body *ast.BlockStmt
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == "Build" && fd.Body != nil {
					body = fd.Body
				}
			}
			if body == nil {
				t.Fatal("synthetic source has no Build body")
			}
			got := buildLayoutGapFindingsInBody(fset, "synth.go", body)
			if len(got) != tc.want {
				t.Errorf("%s: got %d findings, want %d", tc.call, len(got), tc.want)
			}
		})
	}
}

// hygieneDialogTypes returns the names of exported structs in pkgDir (outside
// `.glimmer.go` files) that embed a type whose base name is Dialog.
func hygieneDialogTypes(t *testing.T, repoRoot, pkgRel string) map[string]bool {
	t.Helper()
	pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", pkgDir, err)
	}
	out := map[string]bool{}
	for _, pkg := range pkgs {
		if strings.HasSuffix(pkg.Name, "_test") {
			continue
		}
		for path, f := range pkg.Files {
			if strings.HasSuffix(path, ".glimmer.go") {
				continue
			}
			for _, d := range f.Decls {
				gd, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range gd.Specs {
					ts, ok := s.(*ast.TypeSpec)
					if !ok || !ast.IsExported(ts.Name.Name) {
						continue
					}
					st, ok := ts.Type.(*ast.StructType)
					if !ok {
						continue
					}
					for _, fl := range st.Fields.List {
						if len(fl.Names) != 0 {
							continue
						}
						if compBaseIdent(fl.Type) == "Dialog" {
							out[ts.Name.Name] = true
						}
					}
				}
			}
		}
	}
	return out
}

// buildDialogIDFindings flags constructor id arguments given as bare string
// literals inside dialog Build() methods; multi-instance dialogs must derive
// every child id from the receiver's ID().
func buildDialogIDFindings(t *testing.T, repoRoot, pkgRel string, dialogs map[string]bool) []hygieneFinding {
	t.Helper()
	fset, keys, files := hygieneGlimmerFiles(t, repoRoot, pkgRel)
	var out []hygieneFinding
	for _, key := range keys {
		f := files[key]
		for _, b := range hygieneBuildBodies(f) {
			if !dialogs[b.recv] {
				continue
			}
			ast.Inspect(b.body, func(x ast.Node) bool {
				as, ok := x.(*ast.AssignStmt)
				if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
					return true
				}
				ce, ok := as.Rhs[0].(*ast.CallExpr)
				if !ok || len(ce.Args) == 0 {
					return true
				}
				name := compCallName(ce)
				if !strings.HasPrefix(name, "New") || name == "New" {
					return true
				}
				if lit, ok := ce.Args[0].(*ast.BasicLit); ok && lit.Kind == token.STRING {
					pos := fset.Position(ce.Pos())
					out = append(out, hygieneFinding{
						key:    key,
						reason: key + ":" + itoa(pos.Line) + ": " + name + " takes a fixed id " + lit.Value + " — derive it from the receiver ID() so stacked instances coexist",
					})
				}
				return true
			})
		}
	}
	return out
}

// buildActionRowFindings flags a parent whose AddChild order is
// button, spacer, button (spacer-between); the convention is spacer-first.
func buildActionRowFindings(t *testing.T, repoRoot, pkgRel string, dialogs map[string]bool) []hygieneFinding {
	t.Helper()
	fset, keys, files := hygieneGlimmerFiles(t, repoRoot, pkgRel)
	var out []hygieneFinding
	for _, key := range keys {
		f := files[key]
		for _, b := range hygieneBuildBodies(f) {
			if !dialogs[b.recv] {
				continue
			}
			ctors := map[string]string{} // local -> constructor base name
			type edge struct {
				parent, child string
				line          int
			}
			var edges []edge
			ast.Inspect(b.body, func(x ast.Node) bool {
				switch n := x.(type) {
				case *ast.AssignStmt:
					if len(n.Lhs) != 1 || len(n.Rhs) != 1 {
						return true
					}
					lhs, ok := n.Lhs[0].(*ast.Ident)
					if !ok {
						return true
					}
					if ce, ok := n.Rhs[0].(*ast.CallExpr); ok {
						ctors[lhs.Name] = compCallName(ce)
					}
				case *ast.ExprStmt:
					ce, ok := n.X.(*ast.CallExpr)
					if !ok {
						return true
					}
					sel, ok := ce.Fun.(*ast.SelectorExpr)
					if !ok || sel.Sel.Name != "AddChild" || len(ce.Args) != 1 {
						return true
					}
					parent, ok := sel.X.(*ast.Ident)
					if !ok {
						return true
					}
					child, ok := ce.Args[0].(*ast.Ident)
					if !ok {
						return true
					}
					edges = append(edges, edge{parent: parent.Name, child: child.Name, line: fset.Position(ce.Pos()).Line})
				}
				return true
			})
			byParent := map[string][]edge{}
			var parents []string
			for _, e := range edges {
				if _, ok := byParent[e.parent]; !ok {
					parents = append(parents, e.parent)
				}
				byParent[e.parent] = append(byParent[e.parent], e)
			}
			sort.Strings(parents)
			for _, p := range parents {
				seq := byParent[p]
				kind := func(local string) string {
					switch ctors[local] {
					case "NewButton":
						return "button"
					case "NewSpacer":
						return "spacer"
					default:
						return "other"
					}
				}
				for i := 0; i < len(seq); i++ {
					for j := i + 1; j < len(seq); j++ {
						for k := j + 1; k < len(seq); k++ {
							if kind(seq[i].child) == "button" && kind(seq[j].child) == "spacer" && kind(seq[k].child) == "button" {
								out = append(out, hygieneFinding{
									key:    key,
									reason: key + ":" + itoa(seq[j].line) + ": " + p + " orders button, spacer, button — use spacer-first (spacer, cancel, open)",
								})
								i, j = len(seq), len(seq)
								break
							}
						}
					}
				}
			}
		}
	}
	return out
}

// itoa formats a line number without importing strconv for a single call.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
