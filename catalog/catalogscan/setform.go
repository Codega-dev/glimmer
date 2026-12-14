package catalogscan

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Reasons a Field is SetUnrecognized. A Reason starts with one of these;
// some append the name involved.
const (
	reasonNoSet          = "no Set"
	reasonNotLiteral     = "Set is not a function literal"
	reasonHelperClosure  = "closure built by a helper function"
	reasonUnexported     = "unexported target"
	reasonComputed       = "conversion or computation on v"
	reasonSeveral        = "several statements"
	reasonShape          = "unrecognized statement shape"
	reasonReceiver       = "receiver is not w asserted to a type"
	reasonValue          = "value is not v asserted to a type"
	reasonNonLiteralSpec = "non-literal FieldSpec"
)

// setResult is classifySet's verdict.
type setResult struct {
	kind                            SetKind
	target, value, receiver, reason string
}

func unrecognized(reason string) setResult { return setResult{reason: reason} }

// classifySet decides which recognized form, if any, a Set expression has.
// pkgName qualifies an unqualified asserted widget type.
//
// Recognized, with an exported target X:
//
//	func(w core.Widget, v any) { w.(*T).SetX(v.(U)) }
//	func(w core.Widget, v any) { w.(*T).X = v.(U) }
//	func(w core.Widget, v any) { if u, ok := v.(U); ok { w.(*T).SetX(u) } }
//	func(w core.Widget, v any) { if u, ok := v.(U); ok { w.(*T).X = u } }
//
// In each, the widget may first be bound once (r := w.(*T)) and written
// through r, and the write may be followed by calls of unexported methods on
// r with no arguments (r.refresh()): bookkeeping the widget does after the
// write, not a second write.
func classifySet(expr ast.Expr, pkgName string) setResult {
	switch e := expr.(type) {
	case nil:
		return unrecognized(reasonNoSet)
	case *ast.CallExpr:
		return unrecognized(reasonHelperClosure + " " + types.ExprString(e.Fun))
	case *ast.FuncLit:
		return classifyFuncLit(e, pkgName)
	}
	return unrecognized(reasonNotLiteral)
}

func classifyFuncLit(fl *ast.FuncLit, pkgName string) setResult {
	var names []string
	for _, f := range fl.Type.Params.List {
		for _, n := range f.Names {
			names = append(names, n.Name)
		}
	}
	if len(names) != 2 || names[0] == "_" || names[1] == "_" {
		return unrecognized(reasonShape + ": parameters are not (w, v)")
	}
	c := &setCtx{w: names[0], v: names[1], pkg: pkgName}
	stmts := fl.Body.List
	if len(stmts) == 1 {
		if ifs, ok := stmts[0].(*ast.IfStmt); ok {
			return c.guarded(ifs)
		}
	}
	return c.writes(stmts, func(e ast.Expr) (string, bool) {
		ta, ok := e.(*ast.TypeAssertExpr)
		if !ok || ta.Type == nil || !isIdent(ta.X, c.v) {
			return "", false
		}
		return types.ExprString(ta.Type), true
	}, c.v)
}

// setCtx carries a Set closure's parameter names.
type setCtx struct {
	w, v, pkg string
}

// guarded handles if u, ok := v.(U); ok { <write of u> }.
func (c *setCtx) guarded(ifs *ast.IfStmt) setResult {
	init, ok := ifs.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 || ifs.Else != nil {
		return unrecognized(reasonShape + ": if is not a type-assertion guard")
	}
	u, ok1 := init.Lhs[0].(*ast.Ident)
	okID, ok2 := init.Lhs[1].(*ast.Ident)
	ta, ok3 := init.Rhs[0].(*ast.TypeAssertExpr)
	if !ok1 || !ok2 || !ok3 || ta.Type == nil || !isIdent(ta.X, c.v) || !isIdent(ifs.Cond, okID.Name) || u.Name == "_" {
		return unrecognized(reasonShape + ": if is not a type-assertion guard")
	}
	value := types.ExprString(ta.Type)
	return c.writes(ifs.Body.List, func(e ast.Expr) (string, bool) {
		if isIdent(e, u.Name) {
			return value, true
		}
		return "", false
	}, u.Name)
}

// writes classifies a statement list holding one write. match reports the
// value type when an argument is the asserted value as such; raw is the
// identifier the value comes from, so a computation on it is told apart.
func (c *setCtx) writes(stmts []ast.Stmt, match func(ast.Expr) (string, bool), raw string) setResult {
	alias, aliasType := "", ""
	if len(stmts) > 1 {
		if as, ok := stmts[0].(*ast.AssignStmt); ok && as.Tok == token.DEFINE && len(as.Lhs) == 1 && len(as.Rhs) == 1 {
			if id, ok := as.Lhs[0].(*ast.Ident); ok {
				if t, ok := c.receiver(as.Rhs[0], "", ""); ok {
					alias, aliasType = id.Name, t
					stmts = stmts[1:]
				}
			}
		}
	}
	if len(stmts) == 0 {
		return unrecognized(reasonShape + ": no write")
	}
	for _, s := range stmts[1:] {
		if !isBookkeeping(s, alias) {
			return unrecognized(reasonSeveral)
		}
	}
	var (
		recv   ast.Expr
		target string
		arg    ast.Expr
		kind   SetKind
	)
	switch s := stmts[0].(type) {
	case *ast.ExprStmt:
		call, ok := s.X.(*ast.CallExpr)
		if !ok {
			return unrecognized(reasonShape)
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return unrecognized(reasonShape + ": call is not a method call")
		}
		if len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return unrecognized(reasonShape + ": method call does not take one argument")
		}
		recv, target, arg, kind = sel.X, sel.Sel.Name, call.Args[0], SetMethod
	case *ast.AssignStmt:
		if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
			return unrecognized(reasonShape + ": assignment is not one plain =")
		}
		sel, ok := s.Lhs[0].(*ast.SelectorExpr)
		if !ok {
			return unrecognized(reasonShape + ": assignment is not to a field")
		}
		recv, target, arg, kind = sel.X, sel.Sel.Name, s.Rhs[0], SetField
	default:
		return unrecognized(reasonShape)
	}
	receiver, ok := c.receiver(recv, alias, aliasType)
	if !ok {
		return unrecognized(reasonReceiver)
	}
	if !token.IsExported(target) {
		return unrecognized(reasonUnexported + " " + target)
	}
	value, ok := match(arg)
	if !ok {
		if mentions(arg, raw) {
			return unrecognized(reasonComputed)
		}
		return unrecognized(reasonValue)
	}
	return setResult{kind: kind, target: target, value: value, receiver: receiver}
}

// receiver reports the widget type recv is: w.(T), or the alias bound to it.
func (c *setCtx) receiver(recv ast.Expr, alias, aliasType string) (string, bool) {
	if p, ok := recv.(*ast.ParenExpr); ok {
		recv = p.X
	}
	if alias != "" && isIdent(recv, alias) {
		return aliasType, true
	}
	ta, ok := recv.(*ast.TypeAssertExpr)
	if !ok || ta.Type == nil || !isIdent(ta.X, c.w) {
		return "", false
	}
	return qualify(ta.Type, c.pkg), true
}

// qualify writes a type as seen from another package: an unqualified named
// type gains pkg's name.
func qualify(t ast.Expr, pkg string) string {
	switch t := t.(type) {
	case *ast.StarExpr:
		return "*" + qualify(t.X, pkg)
	case *ast.Ident:
		if token.IsExported(t.Name) {
			return pkg + "." + t.Name
		}
	}
	return types.ExprString(t)
}

// isBookkeeping reports whether s is alias.m() with m unexported.
func isBookkeeping(s ast.Stmt, alias string) bool {
	es, ok := s.(*ast.ExprStmt)
	if !ok || alias == "" {
		return false
	}
	call, ok := es.X.(*ast.CallExpr)
	if !ok || len(call.Args) != 0 {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return ok && isIdent(sel.X, alias) && !token.IsExported(sel.Sel.Name)
}

func isIdent(e ast.Expr, name string) bool {
	id, ok := e.(*ast.Ident)
	return ok && id.Name == name
}

// mentions reports whether name appears as an identifier in e.
func mentions(e ast.Expr, name string) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && id.Name == name {
			found = true
		}
		return !found
	})
	return found
}
