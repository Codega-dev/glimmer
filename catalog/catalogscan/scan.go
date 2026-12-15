package catalogscan

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
)

// catalogPath is the import path of glimmer's catalog package.
const catalogPath = "github.com/ricochet2200/glimmer/catalog"

// maxDepth bounds how many helper calls and variables a list or widget
// expression is followed through.
const maxDepth = 16

// SetKind says how a FieldSpec's Set closure writes the widget.
type SetKind int

const (
	SetUnrecognized SetKind = iota // any other shape; Reason says why
	SetMethod                      // calls one exported method with the asserted value
	SetField                       // assigns one exported field the asserted value
)

// Field is one FieldSpec of a registered widget, as its source declares it.
type Field struct {
	Widget   string         // catalog.Widget.Name
	List     string         // "Fields", "Features", "Style", or "Child:<kind>" for ChildKind.Specs
	Name     string         // FieldSpec.Name
	Label    string         // FieldSpec.Label ("" when unset)
	Type     string         // the catalog.FieldType constant's name, e.g. "FieldString"
	Set      SetKind        // how the Set closure writes the widget
	Target   string         // method or field name when Set is SetMethod or SetField
	Value    string         // the Go type v is asserted to, as written ("string", "float64", "predicate.Node", ...)
	Receiver string         // the asserted widget type, e.g. "*inputs.RuleEditor"
	Reason   string         // why Set is SetUnrecognized; "" otherwise
	Pos      token.Position // the FieldSpec literal
}

// Widget is one catalog.Register call's entry.
type Widget struct {
	Name        string // catalog.Widget.Name
	Package     string // import path of the registering package
	Constructor string // catalog.Widget.Constructor
	Fields      []Field
}

// Load reads the catalog.Register calls in the packages matching patterns
// (go/packages syntax, resolved from dir) and returns one Widget per call,
// sorted by Name. It never runs glimmer code.
func Load(dir string, patterns ...string) ([]Widget, error) {
	cfg := &packages.Config{Mode: packages.NeedName | packages.NeedFiles, Dir: dir}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		return nil, err
	}
	var out []Widget
	for _, p := range pkgs {
		if len(p.Errors) > 0 {
			return nil, fmt.Errorf("catalogscan: loading %s: %v", p.PkgPath, p.Errors[0])
		}
		ps, err := parsePackage(p)
		if err != nil {
			return nil, err
		}
		out = append(out, ps.widgets()...)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Package < out[j].Package
	})
	return out, nil
}

// pkgScan holds one package's parsed files and its package-level
// declarations, which helper calls and variables resolve through.
type pkgScan struct {
	path, name string
	fset       *token.FileSet
	files      []*ast.File
	funcs      map[string]*ast.FuncDecl // package-level functions by name
	vars       map[string]ast.Expr      // package-level variable initializers by name
}

func parsePackage(p *packages.Package) (*pkgScan, error) {
	ps := &pkgScan{
		path:  p.PkgPath,
		name:  p.Name,
		fset:  token.NewFileSet(),
		funcs: map[string]*ast.FuncDecl{},
		vars:  map[string]ast.Expr{},
	}
	for _, name := range p.GoFiles {
		f, err := parser.ParseFile(ps.fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("catalogscan: %v", err)
		}
		ps.files = append(ps.files, f)
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					ps.funcs[d.Name.Name] = d
				}
			case *ast.GenDecl:
				if d.Tok != token.VAR {
					continue
				}
				for _, s := range d.Specs {
					vs := s.(*ast.ValueSpec)
					if len(vs.Values) != len(vs.Names) {
						continue
					}
					for i, n := range vs.Names {
						ps.vars[n.Name] = vs.Values[i]
					}
				}
			}
		}
	}
	return ps, nil
}

// catalogName returns the name file refers to the catalog package by: "" when
// the file is in the catalog package itself, "-" when it does not import it.
func (ps *pkgScan) catalogName(f *ast.File) string {
	if ps.path == catalogPath {
		return ""
	}
	for _, imp := range f.Imports {
		if p, _ := strconv.Unquote(imp.Path.Value); p == catalogPath {
			if imp.Name != nil {
				return imp.Name.Name
			}
			return "catalog"
		}
	}
	return "-"
}

// isRegister reports whether call is catalog.Register(x).
func isRegister(call *ast.CallExpr, qual string) bool {
	if len(call.Args) != 1 {
		return false
	}
	switch fn := call.Fun.(type) {
	case *ast.Ident:
		return qual == "" && fn.Name == "Register"
	case *ast.SelectorExpr:
		id, ok := fn.X.(*ast.Ident)
		return ok && qual != "" && id.Name == qual && fn.Sel.Name == "Register"
	}
	return false
}

// widgetSrc is one resolved catalog.Widget composite literal, with the
// function it sits in and the later assignments to its fields (w.Name = ...)
// made through the variables and helper parameters it passed through.
type widgetSrc struct {
	lit  *ast.CompositeLit
	env  *ast.FuncDecl
	over map[string]override
}

// override is one assignment v.Field = expr, made in env.
type override struct {
	expr ast.Expr
	env  *ast.FuncDecl
	v    string
}

func (ps *pkgScan) widgets() []Widget {
	var out []Widget
	for _, f := range ps.files {
		qual := ps.catalogName(f)
		if qual == "-" {
			continue
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !isRegister(call, qual) {
					return true
				}
				for _, src := range ps.resolveWidget(call.Args[0], fn, 0) {
					out = append(out, ps.widget(src))
				}
				return true
			})
		}
	}
	return out
}

// resolveWidget follows expr to the catalog.Widget literals it may hold.
func (ps *pkgScan) resolveWidget(expr ast.Expr, env *ast.FuncDecl, depth int) []widgetSrc {
	if depth > maxDepth {
		return nil
	}
	switch e := expr.(type) {
	case *ast.CompositeLit:
		return []widgetSrc{{lit: e, env: env, over: map[string]override{}}}
	case *ast.ParenExpr:
		return ps.resolveWidget(e.X, env, depth+1)
	case *ast.Ident:
		var out []widgetSrc
		if idx := paramIndex(env, e.Name); idx >= 0 {
			for _, c := range ps.callsTo(env.Name.Name) {
				if idx < len(c.call.Args) {
					out = append(out, ps.resolveWidget(c.call.Args[idx], c.env, depth+1)...)
				}
			}
		} else if v, venv := ps.lookupVar(e.Name, env); v != nil {
			out = ps.resolveWidget(v, venv, depth+1)
		}
		for _, src := range out {
			for field, o := range assignedFields(env, e.Name) {
				src.over[field] = o
			}
		}
		return out
	case *ast.CallExpr:
		if fn := ps.calledFunc(e); fn != nil {
			if r := singleReturn(fn); r != nil {
				return ps.resolveWidget(r, fn, depth+1)
			}
		}
	}
	return nil
}

// widget builds the Widget for one resolved literal.
func (ps *pkgScan) widget(src widgetSrc) Widget {
	kv := map[string]override{}
	for k, e := range keyed(src.lit) {
		kv[k] = override{expr: e, env: src.env}
	}
	for k, o := range src.over {
		kv[k] = o
	}
	w := Widget{Package: ps.path}
	w.Name = stringValue(kv["Name"].expr, "", "")
	if o, ok := kv["Constructor"]; ok {
		w.Constructor = stringValue(o.expr, o.v, w.Name)
	}
	for _, list := range []string{"Fields", "Features", "Style"} {
		if o, ok := kv[list]; ok {
			w.Fields = append(w.Fields, ps.listFields(w.Name, list, o.expr, o.env)...)
		}
	}
	if o, ok := kv["ChildKinds"]; ok {
		for _, el := range ps.resolveList(o.expr, o.env, 0) {
			lit, ok := el.expr.(*ast.CompositeLit)
			if !ok {
				continue
			}
			kkv := keyed(lit)
			if specs, ok := kkv["Specs"]; ok {
				list := "Child:" + stringValue(kkv["Name"], "", "")
				w.Fields = append(w.Fields, ps.listFields(w.Name, list, specs, el.env)...)
			}
		}
	}
	return w
}

// element is one entry of a resolved list, with the function it sits in. A
// nil expr marks a list part that could not be followed; pos says where.
type element struct {
	expr ast.Expr
	env  *ast.FuncDecl
	pos  token.Pos
}

// resolveList follows a []T expression to its elements.
func (ps *pkgScan) resolveList(expr ast.Expr, env *ast.FuncDecl, depth int) []element {
	if depth > maxDepth {
		return []element{{pos: expr.Pos()}}
	}
	switch e := expr.(type) {
	case *ast.CompositeLit:
		out := make([]element, 0, len(e.Elts))
		for _, el := range e.Elts {
			out = append(out, element{expr: el, env: env, pos: el.Pos()})
		}
		return out
	case *ast.ParenExpr:
		return ps.resolveList(e.X, env, depth+1)
	case *ast.Ident:
		if e.Name == "nil" {
			return nil
		}
		// x = append(x, ...) as x's first value is a list built in steps.
		if v, venv := ps.lookupVar(e.Name, env); v != nil && !mentions(v, e.Name) {
			return ps.resolveList(v, venv, depth+1)
		}
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && id.Name == "append" && len(e.Args) > 0 {
			out := ps.resolveList(e.Args[0], env, depth+1)
			rest := e.Args[1:]
			if e.Ellipsis.IsValid() && len(rest) > 0 {
				for _, el := range rest[:len(rest)-1] {
					out = append(out, element{expr: el, env: env, pos: el.Pos()})
				}
				return append(out, ps.resolveList(rest[len(rest)-1], env, depth+1)...)
			}
			for _, el := range rest {
				out = append(out, element{expr: el, env: env, pos: el.Pos()})
			}
			return out
		}
		if fn := ps.calledFunc(e); fn != nil {
			if r := singleReturn(fn); r != nil {
				return ps.resolveList(r, fn, depth+1)
			}
		}
	}
	return []element{{pos: expr.Pos()}}
}

// listFields reports every FieldSpec of one list.
func (ps *pkgScan) listFields(widget, list string, expr ast.Expr, env *ast.FuncDecl) []Field {
	var out []Field
	for _, el := range ps.resolveList(expr, env, 0) {
		f := Field{Widget: widget, List: list, Pos: ps.fset.Position(el.pos)}
		lit := ps.fieldSpecLit(el)
		switch {
		case el.expr == nil:
			f.Name = posName(f.Pos)
			f.Reason = "list not statically resolvable"
		case lit == nil:
			f.Name, f.Reason = ps.helperSpec(el.expr, f.Pos)
		default:
			f.Pos = ps.fset.Position(lit.Pos())
			ps.fillField(&f, lit)
		}
		out = append(out, f)
	}
	return out
}

// fieldSpecLit returns the FieldSpec composite literal el holds, following a
// variable; nil when el is built some other way.
func (ps *pkgScan) fieldSpecLit(el element) *ast.CompositeLit {
	expr, env := el.expr, el.env
	for i := 0; i < maxDepth && expr != nil; i++ {
		switch e := expr.(type) {
		case *ast.CompositeLit:
			return e
		case *ast.ParenExpr:
			expr = e.X
		case *ast.Ident:
			expr, env = ps.lookupVar(e.Name, env)
		case *ast.IndexExpr:
			// m["Key"] where m is a map literal.
			key, ok := evalString(e.Index, "", "")
			id, isID := e.X.(*ast.Ident)
			if !ok || !isID {
				return nil
			}
			m, menv := ps.lookupVar(id.Name, env)
			expr, env = nil, menv
			if ml, ok := m.(*ast.CompositeLit); ok {
				for _, el := range ml.Elts {
					if kv, ok := el.(*ast.KeyValueExpr); ok {
						if k, ok := evalString(kv.Key, "", ""); ok && k == key {
							expr = kv.Value
						}
					}
				}
			}
		default:
			return nil
		}
	}
	return nil
}

// helperSpec names a FieldSpec that is not a composite literal: after the
// helper's first literal string argument when there is one, else after pos.
func (ps *pkgScan) helperSpec(expr ast.Expr, pos token.Position) (name, reason string) {
	name = posName(pos)
	if ix, ok := expr.(*ast.IndexExpr); ok {
		if key, ok := evalString(ix.Index, "", ""); ok {
			name = key
		}
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return name, reasonNonLiteralSpec
	}
	for _, a := range call.Args {
		if s := stringValue(a, "", ""); s != "" && isStringLit(a) {
			name = s
			break
		}
	}
	return name, reasonNonLiteralSpec + ": built by helper " + types.ExprString(call.Fun)
}

// fillField reads a FieldSpec literal's metadata and classifies its Set.
func (ps *pkgScan) fillField(f *Field, lit *ast.CompositeLit) {
	if len(lit.Elts) > 0 {
		if _, ok := lit.Elts[0].(*ast.KeyValueExpr); !ok {
			f.Name = posName(f.Pos)
			f.Reason = "unkeyed FieldSpec literal"
			return
		}
	}
	kv := keyed(lit)
	f.Name = stringValue(kv["Name"], "", "")
	if f.Name == "" {
		f.Name = posName(f.Pos)
	}
	f.Label = stringValue(kv["Label"], "", "")
	f.Type = "FieldString"
	switch t := kv["Type"].(type) {
	case *ast.SelectorExpr:
		f.Type = t.Sel.Name
	case *ast.Ident:
		f.Type = t.Name
	case nil:
	default:
		f.Type = types.ExprString(t)
	}
	r := classifySet(kv["Set"], ps.name)
	f.Set, f.Target, f.Value, f.Receiver, f.Reason = r.kind, r.target, r.value, r.receiver, r.reason
}

// keyed maps a keyed composite literal's keys to their values.
func keyed(lit *ast.CompositeLit) map[string]ast.Expr {
	m := map[string]ast.Expr{}
	for _, el := range lit.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		if id, ok := kv.Key.(*ast.Ident); ok {
			m[id.Name] = kv.Value
		}
	}
	return m
}

// stringValue evaluates a string expression built from literals, +, and
// param.Name (which reads as name); any other expression reads as its source.
func stringValue(e ast.Expr, param, name string) string {
	s, ok := evalString(e, param, name)
	if ok {
		return s
	}
	if e == nil {
		return ""
	}
	return types.ExprString(e)
}

func evalString(e ast.Expr, param, name string) (string, bool) {
	switch e := e.(type) {
	case *ast.BasicLit:
		if e.Kind == token.STRING {
			s, err := strconv.Unquote(e.Value)
			return s, err == nil
		}
	case *ast.ParenExpr:
		return evalString(e.X, param, name)
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			a, ok1 := evalString(e.X, param, name)
			b, ok2 := evalString(e.Y, param, name)
			return a + b, ok1 && ok2
		}
	case *ast.SelectorExpr:
		if id, ok := e.X.(*ast.Ident); ok && param != "" && id.Name == param && e.Sel.Name == "Name" {
			return name, true
		}
	}
	return "", false
}

func isStringLit(e ast.Expr) bool {
	b, ok := e.(*ast.BasicLit)
	return ok && b.Kind == token.STRING
}

func posName(p token.Position) string {
	file := p.Filename
	if i := strings.LastIndexAny(file, `/\`); i >= 0 {
		file = file[i+1:]
	}
	return fmt.Sprintf("%s:%d", file, p.Line)
}

// paramIndex returns the index of fn's parameter called name, or -1.
func paramIndex(fn *ast.FuncDecl, name string) int {
	if fn == nil || fn.Type.Params == nil {
		return -1
	}
	i := 0
	for _, field := range fn.Type.Params.List {
		if len(field.Names) == 0 {
			i++
			continue
		}
		for _, n := range field.Names {
			if n.Name == name {
				return i
			}
			i++
		}
	}
	return -1
}

// callSite is one call to a package-level function, with the function it sits in.
type callSite struct {
	call *ast.CallExpr
	env  *ast.FuncDecl
}

// callsTo lists the package's calls to the package-level function name.
func (ps *pkgScan) callsTo(name string) []callSite {
	var out []callSite
	for _, f := range ps.files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok && id.Name == name {
						out = append(out, callSite{call: c, env: fn})
					}
				}
				return true
			})
		}
	}
	return out
}

// calledFunc returns the package-level function call calls, or nil.
func (ps *pkgScan) calledFunc(call *ast.CallExpr) *ast.FuncDecl {
	id, ok := call.Fun.(*ast.Ident)
	if !ok {
		return nil
	}
	return ps.funcs[id.Name]
}

// singleReturn returns the value of fn's only return statement (closures
// inside fn excluded), or nil when fn has none or several.
func singleReturn(fn *ast.FuncDecl) ast.Expr {
	if rs := returnResults(fn); len(rs) == 1 {
		return rs[0]
	}
	return nil
}

// returnResults returns the values of fn's only return statement (closures
// inside fn excluded), or nil when fn has none or several.
func returnResults(fn *ast.FuncDecl) []ast.Expr {
	if fn.Body == nil {
		return nil
	}
	var found []*ast.ReturnStmt
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			found = append(found, n)
		}
		return true
	})
	if len(found) != 1 {
		return nil
	}
	return found[0].Results
}

// lookupVar finds the value a name is first given in env's body, else at
// package level, and the function that value sits in.
func (ps *pkgScan) lookupVar(name string, env *ast.FuncDecl) (ast.Expr, *ast.FuncDecl) {
	if env != nil && env.Body != nil {
		var found ast.Expr
		var foundEnv *ast.FuncDecl
		declared := false
		ast.Inspect(env.Body, func(n ast.Node) bool {
			if found != nil || declared {
				return false
			}
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, l := range n.Lhs {
					id, ok := l.(*ast.Ident)
					if !ok || id.Name != name {
						continue
					}
					if len(n.Lhs) == len(n.Rhs) {
						found, foundEnv = n.Rhs[i], env
					} else if call, ok := n.Rhs[0].(*ast.CallExpr); ok && len(n.Rhs) == 1 {
						// a, b := helper(): the helper's one return statement
						// names each result.
						if fn := ps.calledFunc(call); fn != nil {
							if rs := returnResults(fn); len(rs) == len(n.Lhs) {
								found, foundEnv = rs[i], fn
							}
						}
					}
					return false
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					if id.Name != name {
						continue
					}
					if len(n.Values) == len(n.Names) {
						found, foundEnv = n.Values[i], env
					} else {
						// var x T: the value is built later, by statements
						// a static reader does not follow.
						declared = true
					}
					return false
				}
			}
			return true
		})
		if found != nil || declared {
			return found, foundEnv
		}
	}
	if v, ok := ps.vars[name]; ok {
		return v, nil
	}
	return nil, nil
}

// assignedFields returns the assignments fn makes to v's fields (v.F = e),
// the last one per field.
func assignedFields(fn *ast.FuncDecl, v string) map[string]override {
	out := map[string]override{}
	if fn == nil || fn.Body == nil {
		return out
	}
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || as.Tok != token.ASSIGN || len(as.Lhs) != 1 || len(as.Rhs) != 1 {
			return true
		}
		if sel, ok := as.Lhs[0].(*ast.SelectorExpr); ok && isIdent(sel.X, v) {
			out[sel.Sel.Name] = override{expr: as.Rhs[0], env: fn, v: v}
		}
		return true
	})
	return out
}
