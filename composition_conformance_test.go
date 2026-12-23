package glimmer_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// TestCompositionConformance enforces the composition convention: a widget
// type that assembles child widgets must declare its tree in a
// same-directory .glimmer.go Build() method, with behaviour in Go. The rule
// covers widgets that paint as well as widgets that do not: a Draw method no
// longer exempts a type, and children built in the New<Name> constructor, in
// methods, or in embedded widgets from other packages are all counted.
// Widget-ness is one fixpoint over all compositionPackages together, by base type
// name with the package qualifier dropped, resolved through generic
// instantiations and unexported shells (datetime's pickerShell[V] makes its
// four pickers widgets).
//
// Candidate rule (all must hold): the type is an exported struct in the widget
// set (BaseWidget, transitively, across all compositionPackages together), has an
// exported New<Name> constructor, has no func (...T) Build() in a
// .glimmer.go file of the same directory, and either has no Draw method while
// some method calls any New...( (other than New() (the old clause), or has at
// least one counted construction site (the new clause). A construction site is
// a New<X>( call where <X> is a widget, found in a method of T or in New<T>;
// data-driven sites are exempt by D1-D4. Satisfied when a .glimmer.go file in
// the same directory declares func (v *T) Build().
//
// Data-driven exemptions (checked on the AST):
//   - D1: the site lies in the body of a for or range statement.
//   - D2: its innermost enclosing function (FuncDecl or FuncLit) has a
//     parameter of type *TreeNode, *inputs.TreeNode, []*TreeNode, data.Row or
//     *data.Row.
//   - D3: the call is the only right-hand side of an assignment whose single
//     left-hand side x is the receiver of an x.Show...( call in the same
//     top-level function body.
//   - D4: the site lies in an exported method of T whose name starts with Add
//     or Insert.
//
// This is a textual scan, like TestDocConformance: failures emit
// "<pkg>/<Type>: composite widget without a .glimmer.go Build (constructs
// <NewX> at <file>:<line>); declare its children in Build or add to
// compositionBacklog with a reason". It lives in glimmer (not garnish
// conformance) because it needs no consumer concepts - only AST and the
// filesystem.
func TestCompositionConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	fset := token.NewFileSet()
	files := map[string]*ast.File{}
	for _, pkgRel := range compositionPackages {
		pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
		pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
			return !strings.HasSuffix(fi.Name(), "_test.go")
		}, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", pkgDir, err)
		}
		for _, pkg := range pkgs {
			if strings.HasSuffix(pkg.Name, "_test") {
				continue
			}
			for path, f := range pkg.Files {
				rel, err := filepath.Rel(repoRoot, path)
				if err != nil {
					rel = filepath.Base(path)
				}
				files[filepath.ToSlash(rel)] = f
			}
		}
	}
	sites := map[string]string{}
	found := map[string]int{}
	for _, finding := range compositionFindings(files, fset) {
		found[finding.Key]++
		sites[finding.Key] = finding.Site
	}
	unlisted, over, under, stale := compareBacklog(found, entriesAsCounts(compositionBacklog))
	for _, key := range unlisted {
		t.Errorf("%s: composite widget without a .glimmer.go Build (constructs %s); declare its children in Build or add to compositionBacklog with a reason", key, sites[key])
	}
	for _, key := range append(append(over, under...), stale...) {
		t.Errorf("compositionBacklog %s (%s)", key, compositionBacklog[strings.SplitN(key, ":", 2)[0]])
	}
}

// compositionPackages are the glimmer widget packages the composition rule
// covers: every package that defines a widget type, or an explicit exclusion
// with a reason in widget_scope_conformance_test.go. Editors is included: its
// document-model types filter themselves out (no BaseWidget embedding, no
// NewX constructor).
var compositionPackages = []string{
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
	"menus",
	"print/book",
	"uml",
}

// treeBindingsPackages are the packages TestTreeBindingsConformance scans; it
// keeps the original ten-package surface and does not widen with
// compositionPackages.
var treeBindingsPackages = []string{
	"charts",
	"datetime",
	"dialogs",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"menus",
	"uml",
}

// receiverAssignPackages are the packages TestGlimmerBuildReceiverAssignments
// scans; it keeps the original ten-package surface and does not widen with
// compositionPackages.
var receiverAssignPackages = []string{
	"charts",
	"datetime",
	"dialogs",
	"dock",
	"editors",
	"files",
	"graphs",
	"inputs",
	"menus",
	"uml",
}

// TestTreeBindingsConformance is the bindings half of the composition gate:
// every Tree a .glimmer.go Build declares must show a SetSource edge, so no
// list silently falls back to hand-built nodes. SetSource calls live in
// wire()/Go (a call result is not a catalog construction), so the gate
// correlates across the split: a Build-declared Tree (inputs.NewList/NewTree)
// matches a wire field by id suffix (d.ID()+".places" here,
// d.FindByID(d, id+".places") there), and the field must receive SetSource
// in package Go code. Self-loading trees (FileExplorer drives its own
// hierarchy via ReadDir/SetRoot) carry no SetSource edge and stay exempt.
//
// Like the composition gate this is shrink-only with staleness enforcement.
func TestTreeBindingsConformance(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	found := map[string]bool{}
	for _, pkgRel := range treeBindingsPackages {
		for _, suffix := range unboundTrees(t, repoRoot, pkgRel) {
			key := pkgRel + "/" + suffix
			found[key] = true
			if _, ok := bindingsBacklog[key]; !ok {
				t.Errorf("%s: Tree declared in .glimmer.go Build without a SetSource edge; bind it in wire()/Go or add to bindingsBacklog with a reason", key)
			}
		}
	}
	for entry, reason := range bindingsBacklog {
		if !found[entry] {
			t.Errorf("stale bindingsBacklog entry %q (%s): remove it", entry, reason)
		}
	}
}

// bindingsBacklog exempts declared Trees that legitimately carry no
// SetSource edge. Only inputs.NewList/NewTree declarations are tracked -
// self-loading widgets like FileExplorer (drives its hierarchy via
// ReadDir/SetRoot, declared via its own constructor) never enter the check,
// so they need no entry. Empty today: both dialog lists are bound.
var bindingsBacklog = map[string]string{}

// unboundTrees returns the id suffixes of Tree vars declared in pkgDir's
// .glimmer.go Build methods that no wire field SetSource call covers.
func unboundTrees(t *testing.T, repoRoot, pkgRel string) []string {
	t.Helper()
	pkgDir := filepath.Join(repoRoot, filepath.FromSlash(pkgRel))
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, pkgDir, func(fi fs.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", pkgDir, err)
	}
	declared := map[string]bool{} // id suffix -> Tree declared in Build
	fieldSuffix := map[string]string{}
	var methods []*ast.FuncDecl
	for _, pkg := range pkgs {
		if strings.HasSuffix(pkg.Name, "_test") {
			continue
		}
		for path, f := range pkg.Files {
			isGlimmer := strings.HasSuffix(path, ".glimmer.go")
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				if isGlimmer && fd.Recv != nil && fd.Name.Name == "Build" && fd.Body != nil {
					collectDeclaredTrees(fd.Body, declared)
					continue
				}
				if fd.Body != nil {
					methods = append(methods, fd)
				}
			}
		}
	}
	// Pass 1: field rebinding via FindByID, so SetSource edges resolve
	// regardless of method order. The RHS is usually asserted
	// (core.FindByID(...)  .(*inputs.Tree)), so unwrap assertions first.
	for _, fd := range methods {
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			as, ok := x.(*ast.AssignStmt)
			if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
				return true
			}
			sel, ok := as.Lhs[0].(*ast.SelectorExpr)
			if !ok {
				return true
			}
			// Any receiver name: the field is what correlates, and a gate
			// that only knew `d` passed every widget written as `n`, `w`…
			if _, ok := sel.X.(*ast.Ident); !ok {
				return true
			}
			rhs := as.Rhs[0]
			if ta, ok := rhs.(*ast.TypeAssertExpr); ok {
				rhs = ta.X
			}
			ce, ok := rhs.(*ast.CallExpr)
			if !ok {
				return true
			}
			s, ok := ce.Fun.(*ast.SelectorExpr)
			if !ok || s.Sel.Name != "FindByID" || len(ce.Args) != 2 {
				return true
			}
			if sfx, ok := compIDSuffix(ce.Args[1]); ok {
				fieldSuffix[sel.Sel.Name] = sfx
			}
			return true
		})
	}
	// Pass 2: SetSource edges on d.<field>.
	bound := map[string]bool{}
	for _, fd := range methods {
		ast.Inspect(fd.Body, func(x ast.Node) bool {
			ce, ok := x.(*ast.ExprStmt)
			if !ok {
				return true
			}
			call, ok := ce.X.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "SetSource" {
				return true
			}
			recv, ok := sel.X.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if _, ok := recv.X.(*ast.Ident); !ok {
				return true
			}
			if sfx, ok := fieldSuffix[recv.Sel.Name]; ok {
				bound[sfx] = true
			}
			return true
		})
	}
	var out []string
	for sfx := range declared {
		if !bound[sfx] {
			out = append(out, sfx)
		}
	}
	sort.Strings(out)
	return out
}

// collectDeclaredTrees records the id suffix of every inputs.NewList/NewTree
// construction in a Build body.
func collectDeclaredTrees(body *ast.BlockStmt, declared map[string]bool) {
	ast.Inspect(body, func(x ast.Node) bool {
		as, ok := x.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		ce, ok := as.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		name := compCallName(ce)
		if name != "NewList" && name != "NewTree" {
			return true
		}
		if len(ce.Args) == 0 {
			return true
		}
		if sfx, ok := compIDSuffix(ce.Args[0]); ok {
			declared[sfx] = true
		}
		return true
	})
}

// compCallName returns the bare constructor name of a call.
func compCallName(ce *ast.CallExpr) string {
	switch fn := ce.Fun.(type) {
	case *ast.Ident:
		return fn.Name
	case *ast.SelectorExpr:
		return fn.Sel.Name
	}
	return ""
}

// compIDSuffix extracts the static suffix of an id argument: a string
// literal suffix of d.ID()+"-suffix" (or a bare literal, used whole).
func compIDSuffix(e ast.Expr) (string, bool) {
	if lit, ok := e.(*ast.BasicLit); ok {
		return lit.Value, true
	}
	if be, ok := e.(*ast.BinaryExpr); ok {
		if lit, ok := be.Y.(*ast.BasicLit); ok {
			return lit.Value, true
		}
	}
	return "", false
}

// compositionBacklog is the pre-existing composition debt captured when the
// gate landed. It is shrink-only: burn entries down by migrating the widget
// (Build + wire split), never add. Entries marked "dynamic:" have no static
// tree to declare and stay exempt; entries marked "migrate:" are real
// backlog. An entry that stops firing fails the test (see above), so the
// list cannot outlive the work.
//
// The rule covers widgets that paint as well as widgets that do not: children
// are counted even in types with a Draw method, including children built in
// New<Name> constructors, children built in methods, and widgets embedded
// from other packages — embedded widget-ness resolves across all
// compositionPackages together by base type name, through generic
// instantiations.
// Data-driven sites are exempt exactly by D1-D4, and a Build counts only when
// declared in a same-directory .glimmer.go file.
var compositionBacklog = map[string]string{
	"charts/Chart":                      "migrate: NewEmptyState",
	"datetime/DatePicker":               "migrate: NewCalendar, NewDateField",
	"datetime/DateRangePicker":          "migrate: NewContainer, NewDateField",
	"datetime/DateTimePicker":           "migrate: NewDateTimeField",
	"datetime/DateTimeRangePicker":      "migrate: NewContainer",
	"datetime/DigitalClock":             "migrate: NewContainer",
	"datetime/DurationField":            "migrate: NewContainer",
	"datetime/DurationPicker":           "migrate: NewDurationField, NewContainer",
	"datetime/MultiSectionDigitalClock": "migrate: NewContainer",
	"datetime/TimePicker":               "migrate: NewTimeField",
	"datetime/TimeRangePicker":          "migrate: NewContainer",
	"dock/DockArea":                     "migrate: NewDockGroup, NewFloatingFrame, NewSplitter",
	"dock/DockGroup":                    "migrate: NewStackedWidget",
	"editors/Editor":                    "migrate: NewTextInput",
	"files/FileExplorer":                "migrate: NewTree, NewTextInput, NewDialog, NewButton, NewMenu, NewLabel",
	"inputs/Accordion":                  "migrate: NewLabel, NewContainer, NewButtonGroup",
	"inputs/BadgeOverlay":               "migrate: NewBadge",
	"inputs/Button":                     "migrate: NewLabel",
	"inputs/ButtonGroup":                "migrate: NewButton",
	"inputs/Card":                       "migrate: NewContainer, NewLabel",
	"inputs/Checkbox":                   "migrate: NewSelectableList",
	"inputs/Chip":                       "migrate: NewButton",
	"inputs/ComboBox":                   "migrate: NewTextInput",
	"inputs/Condition":                  "migrate: NewSegmentedRow, NewLabel",
	"inputs/FAB":                        "migrate: NewButton",
	"inputs/FontPicker":                 "migrate: NewComboBox",
	"inputs/Label":                      "migrate: NewLabel",
	"inputs/Link":                       "migrate: NewLabel",
	"inputs/Menu":                       "migrate: NewMenu",
	"inputs/Notice":                     "migrate: NewLabel, NewButton",
	"inputs/NumberInput":                "migrate: NewTextInput",
	"inputs/RadioButton":                "migrate: NewSelectableList",
	"inputs/RecordButton":               "migrate: NewButton",
	"inputs/RuleEditor":                 "migrate: NewLabel, NewTree, NewButtonGroup, NewCondition, NewTextInput, NewButton",
	"inputs/Stepper":                    "migrate: NewStackedWidget",
	"inputs/TabView":                    "migrate: NewButtonGroup, NewStackedWidget, NewStepper, NewButton",
	"inputs/TextInput":                  "migrate: NewLabel, NewButton",
	"inputs/Toolbar":                    "migrate: NewButton, NewIconDropdown",
	"inputs/Tree":                       "migrate: NewButton, NewLabel, NewButtonGroup, NewCheckbox, NewFilterBar",
	"uml/Diagram":                       "migrate: NewGraph, NewFAB",
	"uml/EditableLabel":                 "migrate: NewLabel, NewTextInput",
}

// compositionBacklogCeiling caps compositionBacklog at the number of entries
// captured when the gate landed. A change that removes entries lowers the
// constant to the new length, so the backlog can only shrink.
const compositionBacklogCeiling = 41

// TestCompositionBacklogCeiling fails when compositionBacklog grew past its
// ceiling; migrate the widget instead — the ceiling only goes down.
func TestCompositionBacklogCeiling(t *testing.T) {
	if len(compositionBacklog) > compositionBacklogCeiling {
		t.Errorf("compositionBacklog grew past its ceiling; migrate the widget instead — the ceiling only goes down")
	}
}

type compTypeInfo struct {
	embeds []string // unnamed embedded type base names
	draw   bool
	news   bool // some method contains a NewX( call
}

type compFinding struct {
	Key  string
	Site string
}

type typeRec struct {
	pkg, name  string
	embeds     []string
	draw       bool
	news       bool
	anyNewSite string
	sites      []string
}

// compositionFindings scans all files of all compositionPackages together and reports
// composite widget types missing a .glimmer.go Build. files is keyed by file
// name (or relative path); fset provides positions.
func compositionFindings(files map[string]*ast.File, fset *token.FileSet) []compFinding {
	compScanFset = fset
	// Pass 1: type declarations.
	recs := map[string]*typeRec{}
	ensure := func(key, pkg, name string) *typeRec {
		if r, ok := recs[key]; ok {
			return r
		}
		r := &typeRec{pkg: pkg, name: name}
		recs[key] = r
		return r
	}
	keys := sortedFileKeys(files)
	for _, key := range keys {
		f := files[key]
		if f == nil || f.Name == nil {
			continue
		}
		pkg := f.Name.Name
		for _, decl := range f.Decls {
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
				// Unexported types join the record so generic and
				// unexported shells (datetime's pickerShell) take part
				// in the widget fixpoint; only exported types become
				// candidates (see below).
				r := ensure(pkg+"/"+ts.Name.Name, pkg, ts.Name.Name)
				for _, fl := range st.Fields.List {
					if len(fl.Names) != 0 {
						continue
					}
					r.embeds = append(r.embeds, compBaseIdent(fl.Type))
				}
			}
		}
	}
	// Widget fixpoint across all packages, by base type name.
	widget := map[string]bool{}
	for {
		grew := false
		for _, r := range recs {
			if widget[r.name] {
				continue
			}
			for _, e := range r.embeds {
				if e == "BaseWidget" || widget[e] {
					widget[r.name] = true
					grew = true
					break
				}
			}
		}
		if !grew {
			break
		}
	}
	compScanWidgets = widget

	// Pass 2: functions and methods.
	ctors := map[string]map[string]bool{}
	builds := map[string]bool{}
	getCtors := func(pkg string) map[string]bool {
		if ctors[pkg] == nil {
			ctors[pkg] = map[string]bool{}
		}
		return ctors[pkg]
	}
	for _, key := range keys {
		f := files[key]
		if f == nil || f.Name == nil {
			continue
		}
		pkg := f.Name.Name
		isGlimmer := isGlimmerFile(key)
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if fd.Recv == nil || len(fd.Recv.List) == 0 {
				getCtors(pkg)[fd.Name.Name] = true
				if fd.Body != nil && strings.HasPrefix(fd.Name.Name, "New") && fd.Name.Name != "New" {
					typeName := fd.Name.Name[3:]
					r, ok := recs[pkg+"/"+typeName]
					if ok && widget[typeName] {
						ctx := scanCtx{
							pkg:        pkg,
							typeName:   typeName,
							methodName: fd.Name.Name,
							isMethod:   false,
							exported:   ast.IsExported(fd.Name.Name),
							funcParams: fd.Type.Params,
							topBody:    fd.Body,
							fset:       fset,
							fileKey:    key,
						}
						walkNode(fd.Body, ctx, r)
					}
				}
				continue
			}
			recvType := compBaseIdent(fd.Recv.List[0].Type)
			if fd.Name.Name == "Draw" {
				if r, ok := recs[pkg+"/"+recvType]; ok {
					r.draw = true
				}
			}
			if fd.Name.Name == "Build" && isGlimmer {
				builds[pkg+"/"+recvType] = true
			}
			r, ok := recs[pkg+"/"+recvType]
			if !ok || !widget[recvType] {
				continue
			}
			ctx := scanCtx{
				pkg:        pkg,
				typeName:   recvType,
				methodName: fd.Name.Name,
				isMethod:   true,
				exported:   ast.IsExported(fd.Name.Name),
				funcParams: fd.Type.Params,
				topBody:    fd.Body,
				fset:       fset,
				fileKey:    key,
			}
			if fd.Body != nil {
				walkNode(fd.Body, ctx, r)
			}
		}
	}

	// Evaluate candidates.
	var findings []compFinding
	recKeys := make([]string, 0, len(recs))
	for k := range recs {
		recKeys = append(recKeys, k)
	}
	sort.Strings(recKeys)
	for _, rkey := range recKeys {
		r := recs[rkey]
		if !widget[r.name] || !ast.IsExported(r.name) {
			continue
		}
		c := ctors[r.pkg]
		if c == nil || !c["New"+r.name] {
			continue
		}
		if builds[r.pkg+"/"+r.name] {
			continue
		}
		oldClause := !r.draw && r.news
		newClause := len(r.sites) > 0
		if !oldClause && !newClause {
			continue
		}
		site := ""
		if len(r.sites) > 0 {
			site = r.sites[0]
		} else {
			site = r.anyNewSite
		}
		findings = append(findings, compFinding{Key: r.pkg + "/" + r.name, Site: site})
	}
	return findings
}

var compScanWidgets map[string]bool
var compScanFset *token.FileSet

func sortedFileKeys(m map[string]*ast.File) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

type scanCtx struct {
	pkg        string
	typeName   string
	methodName string
	isMethod   bool
	exported   bool
	funcParams *ast.FieldList
	topBody    *ast.BlockStmt
	inFor      bool
	fset       *token.FileSet
	fileKey    string
}

func walkNode(node ast.Node, ctx scanCtx, rec *typeRec) {
	if node == nil {
		return
	}
	switch n := node.(type) {
	case *ast.BlockStmt:
		for _, s := range n.List {
			walkNode(s, ctx, rec)
		}
	case *ast.ExprStmt:
		walkExpr(n.X, ctx, rec, "", false)
	case *ast.AssignStmt:
		assignLHS := ""
		assignSole := false
		if len(n.Lhs) == 1 && len(n.Rhs) == 1 {
			if _, ok := n.Lhs[0].(*ast.Ident); ok {
				assignLHS = exprString(ctx.fset, n.Lhs[0])
				assignSole = true
			} else if _, ok := n.Lhs[0].(*ast.SelectorExpr); ok {
				assignLHS = exprString(ctx.fset, n.Lhs[0])
				assignSole = true
			}
		}
		if assignSole && len(n.Rhs) > 0 {
			if _, ok := n.Rhs[0].(*ast.CallExpr); !ok {
				assignSole = false
			}
		}
		for _, lhs := range n.Lhs {
			walkExpr(lhs, ctx, rec, "", false)
		}
		for i, rhs := range n.Rhs {
			sole := false
			lhs := ""
			if i == 0 && assignSole {
				sole = true
				lhs = assignLHS
			}
			walkExpr(rhs, ctx, rec, lhs, sole)
		}
	case *ast.IfStmt:
		if n.Init != nil {
			walkNode(n.Init, ctx, rec)
		}
		if n.Cond != nil {
			walkExpr(n.Cond, ctx, rec, "", false)
		}
		if n.Body != nil {
			walkNode(n.Body, ctx, rec)
		}
		if n.Else != nil {
			walkNode(n.Else, ctx, rec)
		}
	case *ast.ForStmt:
		if n.Init != nil {
			walkNode(n.Init, ctx, rec)
		}
		if n.Cond != nil {
			walkExpr(n.Cond, ctx, rec, "", false)
		}
		if n.Post != nil {
			walkNode(n.Post, ctx, rec)
		}
		if n.Body != nil {
			nctx := ctx
			nctx.inFor = true
			walkNode(n.Body, nctx, rec)
		}
	case *ast.RangeStmt:
		if n.Key != nil {
			walkExpr(n.Key, ctx, rec, "", false)
		}
		if n.Value != nil {
			walkExpr(n.Value, ctx, rec, "", false)
		}
		if n.X != nil {
			walkExpr(n.X, ctx, rec, "", false)
		}
		if n.Body != nil {
			nctx := ctx
			nctx.inFor = true
			walkNode(n.Body, nctx, rec)
		}
	case *ast.SwitchStmt:
		if n.Init != nil {
			walkNode(n.Init, ctx, rec)
		}
		if n.Tag != nil {
			walkExpr(n.Tag, ctx, rec, "", false)
		}
		if n.Body != nil {
			walkNode(n.Body, ctx, rec)
		}
	case *ast.TypeSwitchStmt:
		if n.Init != nil {
			walkNode(n.Init, ctx, rec)
		}
		if n.Assign != nil {
			walkNode(n.Assign, ctx, rec)
		}
		if n.Body != nil {
			walkNode(n.Body, ctx, rec)
		}
	case *ast.CaseClause:
		for _, e := range n.List {
			walkExpr(e, ctx, rec, "", false)
		}
		for _, s := range n.Body {
			walkNode(s, ctx, rec)
		}
	case *ast.CommClause:
		if n.Comm != nil {
			walkNode(n.Comm, ctx, rec)
		}
		for _, s := range n.Body {
			walkNode(s, ctx, rec)
		}
	case *ast.SelectStmt:
		if n.Body != nil {
			walkNode(n.Body, ctx, rec)
		}
	case *ast.GoStmt:
		walkExpr(n.Call, ctx, rec, "", false)
	case *ast.DeferStmt:
		walkExpr(n.Call, ctx, rec, "", false)
	case *ast.ReturnStmt:
		for _, e := range n.Results {
			walkExpr(e, ctx, rec, "", false)
		}
	case *ast.SendStmt:
		walkExpr(n.Chan, ctx, rec, "", false)
		walkExpr(n.Value, ctx, rec, "", false)
	case *ast.IncDecStmt:
		walkExpr(n.X, ctx, rec, "", false)
	case *ast.DeclStmt:
		walkNode(n.Decl, ctx, rec)
	case *ast.GenDecl:
		for _, s := range n.Specs {
			if vs, ok := s.(*ast.ValueSpec); ok {
				for _, v := range vs.Values {
					walkExpr(v, ctx, rec, "", false)
				}
			}
		}
	case *ast.FuncLit:
		nctx := ctx
		nctx.funcParams = n.Type.Params
		nctx.topBody = n.Body
		walkNode(n.Body, nctx, rec)
	case *ast.CallExpr:
		walkExpr(n, ctx, rec, "", false)
	default:
		ast.Inspect(node, func(x ast.Node) bool {
			if ce, ok := x.(*ast.CallExpr); ok {
				handleCall(ce, ctx, rec, "", false)
			}
			return true
		})
	}
}

func walkExpr(e ast.Expr, ctx scanCtx, rec *typeRec, assignLHS string, assignSole bool) {
	if e == nil {
		return
	}
	switch x := e.(type) {
	case *ast.CallExpr:
		handleCall(x, ctx, rec, assignLHS, assignSole)
		walkExpr(x.Fun, ctx, rec, "", false)
		for _, a := range x.Args {
			walkExpr(a, ctx, rec, "", false)
		}
	case *ast.FuncLit:
		nctx := ctx
		nctx.funcParams = x.Type.Params
		nctx.topBody = x.Body
		walkNode(x.Body, nctx, rec)
	case *ast.BinaryExpr:
		walkExpr(x.X, ctx, rec, "", false)
		walkExpr(x.Y, ctx, rec, "", false)
	case *ast.UnaryExpr:
		walkExpr(x.X, ctx, rec, "", false)
	case *ast.ParenExpr:
		walkExpr(x.X, ctx, rec, "", false)
	case *ast.SelectorExpr:
		walkExpr(x.X, ctx, rec, "", false)
	case *ast.IndexExpr:
		walkExpr(x.X, ctx, rec, "", false)
		walkExpr(x.Index, ctx, rec, "", false)
	case *ast.SliceExpr:
		walkExpr(x.X, ctx, rec, "", false)
		if x.Low != nil {
			walkExpr(x.Low, ctx, rec, "", false)
		}
		if x.High != nil {
			walkExpr(x.High, ctx, rec, "", false)
		}
		if x.Max != nil {
			walkExpr(x.Max, ctx, rec, "", false)
		}
	case *ast.CompositeLit:
		if x.Type != nil {
			walkExpr(x.Type, ctx, rec, "", false)
		}
		for _, elt := range x.Elts {
			walkExpr(elt, ctx, rec, "", false)
		}
	case *ast.KeyValueExpr:
		walkExpr(x.Key, ctx, rec, "", false)
		walkExpr(x.Value, ctx, rec, "", false)
	case *ast.ArrayType:
		if x.Len != nil {
			walkExpr(x.Len, ctx, rec, "", false)
		}
		walkExpr(x.Elt, ctx, rec, "", false)
	case *ast.MapType:
		walkExpr(x.Key, ctx, rec, "", false)
		walkExpr(x.Value, ctx, rec, "", false)
	case *ast.StarExpr:
		walkExpr(x.X, ctx, rec, "", false)
	case *ast.ChanType:
		if x.Value != nil {
			walkExpr(x.Value, ctx, rec, "", false)
		}
	case *ast.StructType:
		// no calls in type expressions
	default:
		ast.Inspect(e, func(x ast.Node) bool {
			if ce, ok := x.(*ast.CallExpr); ok {
				handleCall(ce, ctx, rec, "", false)
			}
			return true
		})
	}
}

func handleCall(ce *ast.CallExpr, ctx scanCtx, rec *typeRec, assignLHS string, assignSole bool) {
	name := compCallName(ce)
	if name == "" || !strings.HasPrefix(name, "New") || name == "New" {
		// Still record nothing; any New handled below only.
		if !strings.HasPrefix(name, "New") || name == "New" {
			return
		}
	}
	// A New... call in a method feeds the old clause (first occurrence);
	// calls inside the New<T> constructor body do not.
	if ctx.isMethod && strings.HasPrefix(name, "New") && name != "New" {
		if rec.anyNewSite == "" {
			rec.anyNewSite = fmt.Sprintf("%s at %s", name, positionString(ctx.fset, ce))
		}
		rec.news = true
	}
	x := ""
	if strings.HasPrefix(name, "New") && name != "New" {
		x = name[3:]
	}
	if x == "" || !compScanWidgets[x] {
		return
	}
	exempt := false
	if ctx.inFor {
		exempt = true
	}
	if funcHasDataParam(ctx.funcParams) {
		exempt = true
	}
	if ctx.isMethod && ctx.exported && (strings.HasPrefix(ctx.methodName, "Add") || strings.HasPrefix(ctx.methodName, "Insert")) {
		exempt = true
	}
	if assignSole && assignLHS != "" && hasShowCall(ctx.topBody, ctx.fset, assignLHS) {
		exempt = true
	}
	if exempt {
		return
	}
	rec.sites = append(rec.sites, fmt.Sprintf("%s at %s", name, positionString(ctx.fset, ce)))
}

func funcHasDataParam(fl *ast.FieldList) bool {
	if fl == nil {
		return false
	}
	for _, f := range fl.List {
		if paramTypeIsData(f.Type) {
			return true
		}
	}
	return false
}

func paramTypeIsData(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok && id.Name == "TreeNode" {
			return true
		}
		if sel, ok := t.X.(*ast.SelectorExpr); ok {
			if sel.Sel.Name == "TreeNode" {
				return true
			}
			if sel.Sel.Name == "Row" && identName(sel.X) == "data" {
				return true
			}
		}
	case *ast.ArrayType:
		if t.Len != nil {
			return false
		}
		if star, ok := t.Elt.(*ast.StarExpr); ok {
			if id, ok := star.X.(*ast.Ident); ok && id.Name == "TreeNode" {
				return true
			}
			if sel, ok := star.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "TreeNode" {
				return true
			}
		}
	case *ast.SelectorExpr:
		if t.Sel.Name == "Row" && identName(t.X) == "data" {
			return true
		}
	}
	return false
}

func identName(e ast.Expr) string {
	if id, ok := e.(*ast.Ident); ok {
		return id.Name
	}
	return ""
}

func hasShowCall(body *ast.BlockStmt, fset *token.FileSet, lhs string) bool {
	if body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(x ast.Node) bool {
		ce, ok := x.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := ce.Fun.(*ast.SelectorExpr)
		if !ok || !strings.HasPrefix(sel.Sel.Name, "Show") {
			return true
		}
		if exprString(fset, sel.X) == lhs {
			found = true
		}
		return true
	})
	return found
}

func positionString(fset *token.FileSet, n ast.Node) string {
	pos := fset.Position(n.Pos())
	return fmt.Sprintf("%s:%d", pos.Filename, pos.Line)
}

func exprString(fset *token.FileSet, e ast.Expr) string {
	var buf bytes.Buffer
	printer.Fprint(&buf, fset, e)
	return buf.String()
}

func isGlimmerFile(name string) bool {
	return strings.HasSuffix(name, ".glimmer.go")
}

func compBaseIdent(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return compBaseIdent(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return compBaseIdent(t.X)
	case *ast.IndexListExpr:
		return compBaseIdent(t.X)
	}
	return ""
}

// TestGlimmerBuildReceiverAssignments enforces the .glimmer.go form: Build
// declares children as locals with fixed ids, and behaviour finds them by id
// in wire(). So no assignment in a .glimmer.go Build has a left-hand side
// rooted at the receiver (r.f = ..., r.f.g = ...). Locals and fields of
// locals are fine, as are method calls on the receiver.
func TestGlimmerBuildReceiverAssignments(t *testing.T) {
	if testing.Short() {
		t.Skip("conformance test skipped under -short")
	}
	repoRoot, err := filepath.Abs(".")
	if err != nil {
		t.Fatalf("resolve repo root: %v", err)
	}
	for _, pkgRel := range receiverAssignPackages {
		for _, msg := range receiverRootedAssignments(t, filepath.Join(repoRoot, filepath.FromSlash(pkgRel))) {
			t.Errorf("%s/%s", pkgRel, msg)
		}
	}
}

// receiverRootedAssignments returns "<file>:<line>: <Type>.Build assigns to
// <lhs>" for every Build assignment in dir's .glimmer.go files whose
// left-hand side is rooted at the receiver.
func receiverRootedAssignments(t *testing.T, dir string) []string {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi fs.FileInfo) bool {
		return strings.HasSuffix(fi.Name(), ".glimmer.go")
	}, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}
	var out []string
	for _, pkg := range pkgs {
		for path, f := range pkg.Files {
			for _, d := range f.Decls {
				fd, ok := d.(*ast.FuncDecl)
				if !ok || fd.Recv == nil || fd.Name.Name != "Build" || fd.Body == nil {
					continue
				}
				if len(fd.Recv.List) == 0 || len(fd.Recv.List[0].Names) == 0 {
					continue
				}
				recv := fd.Recv.List[0].Names[0].Name
				ast.Inspect(fd.Body, func(x ast.Node) bool {
					switch s := x.(type) {
					case *ast.AssignStmt:
						for _, lhs := range s.Lhs {
							if compLHSRoot(lhs) == recv {
								pos := fset.Position(s.Pos())
								out = append(out, fmt.Sprintf("%s:%d: %s.Build assigns to a field of the receiver; declare a local with a fixed id and resolve it in wire()", filepath.Base(path), pos.Line, compBaseIdent(fd.Recv.List[0].Type)))
							}
						}
					case *ast.IncDecStmt:
						if compLHSRoot(s.X) == recv {
							pos := fset.Position(s.Pos())
							out = append(out, fmt.Sprintf("%s:%d: %s.Build mutates a field of the receiver", filepath.Base(path), pos.Line, compBaseIdent(fd.Recv.List[0].Type)))
						}
					}
					return true
				})
			}
		}
	}
	sort.Strings(out)
	return out
}

// compLHSRoot returns the identifier an assignment target is rooted at,
// walking through selectors, index expressions, derefs and parens.
func compLHSRoot(e ast.Expr) string {
	for {
		switch x := e.(type) {
		case *ast.Ident:
			return x.Name
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.ParenExpr:
			e = x.X
		default:
			return ""
		}
	}
}

// TestCompositionRuleFixtures feeds compositionFindings in-memory sources.
func TestCompositionRuleFixtures(t *testing.T) {
	type tc struct {
		name  string
		files map[string]string
		want  []string
	}
	aBase := `package a

type BaseWidget struct{}

type Label struct{ *BaseWidget }
func NewLabel(id string) *Label { return nil }

type Popover struct{ *BaseWidget }
func NewPopover(id string) *Popover { return nil }

type Container struct{ *BaseWidget }
func NewContainer() *Container { return nil }
`
	aTreeNode := `package a

type TreeNode struct{}
`
	cases := []tc{
		{
			name: "painter builds NewLabel in plain method",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) m() { NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: []string{"a/T"},
		},
		{
			name: "child built only in NewT",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func NewT() *T { t := &T{}; NewLabel("x"); return t }
`,
			},
			want: []string{"a/T"},
		},
		{
			name: "b.T embeds *a.Container and builds a child",
			files: map[string]string{
				"a/a.go": aBase,
				"b/t.go": `package b

type T struct{ *a.Container }
func (t *T) m() { NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: []string{"b/T"},
		},
		{
			name: "generic embed through an unexported shell",
			files: map[string]string{
				"a/a.go": aBase,
				"b/t.go": `package b

type Shell[V any] struct{ *a.BaseWidget }
type T struct{ *Shell[int] }
func (t *T) m() { a.NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: []string{"b/T"},
		},
		{
			name: "Build in t.go not glimmer",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Build() {}
func (t *T) m() { NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: []string{"a/T"},
		},
		{
			name: "Build in t.glimmer.go",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) m() { NewLabel("x") }
func NewT() *T { return nil }
`,
				"a/t.glimmer.go": `package a

func (t *T) Build() {}
`,
			},
			want: nil,
		},
		{
			name: "child built inside for range",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) m() {
	rows := []int{1, 2}
	for _, r := range rows {
		NewLabel("x")
		_ = r
	}
}
func NewT() *T { return nil }
`,
			},
			want: nil,
		},
		{
			name: "child built in cellFor TreeNode param",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) cellFor(n *TreeNode, col int) { NewLabel("x") }
func NewT() *T { return nil }
`,
				"a/treenode.go": aTreeNode,
			},
			want: nil,
		},
		{
			name: "child built in func(row data.Row) literal",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) m() {
	f := func(row data.Row) core.Widget { NewLabel("x"); return nil }
	_ = f
}
func NewT() *T { return nil }
`,
			},
			want: nil,
		},
		{
			name: "popover assigned then Show",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) m() {
	pop := NewPopover("x")
	pop.Show()
}
func NewT() *T { return nil }
`,
			},
			want: nil,
		},
		{
			name: "child built in exported AddItem",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) Draw() {}
func (t *T) AddItem() { NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: nil,
		},
		{
			name: "child built in unexported addItem",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) addItem() { NewLabel("x") }
func NewT() *T { return nil }
`,
			},
			want: []string{"a/T"},
		},
		{
			name: "no Draw only render.NewStyle",
			files: map[string]string{
				"a/t.go": aBase + `
type T struct{ *BaseWidget }
func (t *T) m() { render.NewStyle() }
func NewT() *T { return nil }
`,
			},
			want: []string{"a/T"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fset := token.NewFileSet()
			files := map[string]*ast.File{}
			for name, src := range c.files {
				f, err := parser.ParseFile(fset, name, src, 0)
				if err != nil {
					t.Fatalf("parse %s: %v", name, err)
				}
				files[name] = f
			}
			got := compositionFindings(files, fset)
			gotSet := map[string]bool{}
			for _, f := range got {
				gotSet[f.Key] = true
			}
			wantSet := map[string]bool{}
			for _, w := range c.want {
				wantSet[w] = true
			}
			if len(gotSet) != len(wantSet) {
				t.Fatalf("reported %v, want %v", keysOf(gotSet), keysOf(wantSet))
			}
			for k := range wantSet {
				if !gotSet[k] {
					t.Fatalf("missing %s; got %v", k, keysOf(gotSet))
				}
			}
			for k := range gotSet {
				if !wantSet[k] {
					t.Fatalf("unexpected %s; got %v", k, keysOf(gotSet))
				}
			}
		})
	}
}

func keysOf(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
