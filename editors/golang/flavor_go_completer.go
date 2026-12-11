package golang

import (
	"context"
	"github.com/ricochet2200/glimmer/editors"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strings"
)

// Complete satisfies the Completer interface. Pure-AST: parses the
// editor's serialized source, then collects identifiers visible at pos
// — locals in the enclosing function, package-level decls, predeclared
// names, and imported package selectors after a `pkg.` trigger.
//
// No type information is consulted; cross-package symbol resolution is
// the job of an LSP-backed flavor (v2). A best-effort prefix match against the
// runes immediately before pos filters the result list.
func (f GoFlavor) Complete(ctx context.Context, root editors.Node, pos editors.Position) []editors.CompletionItem {
	if root == nil {
		return nil
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil
		}
	}
	src := f.Serialize(root)
	// Compute the byte offset of pos and the prefix immediately
	// preceding it. Two trigger flavors:
	//  1. dot-completion: `pkg.` → list selectors of `pkg`
	//  2. prefix match:   identifier-prefix → all visible names
	byteOff := byteOffsetOfPosition(root, pos)
	prefix, dotPkg := splitCompletionTrigger(src, byteOff)

	fset := token.NewFileSet()
	file, _ := parser.ParseFile(fset, "editor.go", src, parser.ParseComments|parser.AllErrors)
	if file == nil {
		// Degraded mode: builtins-only, no AST.
		return filterAndSort(goBuiltinCompletions(), prefix)
	}

	// Dot-completion: only emit selectors known to belong to this package
	// import (offline mode can't introspect the imported package's API,
	// so we surface nothing — better than a misleading list).
	if dotPkg != "" {
		_ = importPathForName(file, dotPkg)
		// v1.1 offline: no cross-package members. Future: wire gopls.
		return nil
	}

	var items []editors.CompletionItem
	items = append(items, goBuiltinCompletions()...)
	items = append(items, packageDeclCompletions(file)...)
	items = append(items, importPackageCompletions(file)...)
	items = append(items, localCompletions(file, fset, byteOff)...)

	return filterAndSort(items, prefix)
}

// splitCompletionTrigger inspects src at byteOff and returns the
// completion prefix the user is typing, plus an optional package name
// when the user just typed `pkg.`. When both are empty, the cursor
// isn't at a location worth completing.
func splitCompletionTrigger(src string, byteOff int) (prefix, dotPkg string) {
	if byteOff < 0 || byteOff > len(src) {
		return "", ""
	}
	// Walk left collecting identifier runes.
	end := byteOff
	start := end
	for start > 0 && isIdentByte(src[start-1]) {
		start--
	}
	prefix = src[start:end]
	// Look one byte back for `.` and capture the identifier preceding
	// the dot.
	if start > 0 && src[start-1] == '.' {
		i := start - 1
		j := i
		for j > 0 && isIdentByte(src[j-1]) {
			j--
		}
		dotPkg = src[j:i]
	}
	return prefix, dotPkg
}

func isIdentByte(b byte) bool {
	return b == '_' ||
		(b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9')
}

// byteOffsetOfPosition resolves an editor.Position to a byte offset
// into the serialized source. Walks the doc in document order summing
// line byte lengths — the byteOffset attr written by Parse is stale
// after edits (a new leaf created mid-session has no attr; existing
// leaves don't have it updated when earlier lines change).
func byteOffsetOfPosition(root editors.Node, pos editors.Position) int {
	if root == nil {
		return 0
	}
	cursor := 0
	for _, para := range root.Children() {
		for _, leaf := range para.Children() {
			text := leaf.Text()
			if leaf.NodeID() == pos.NodeID {
				runes := []rune(text)
				off := pos.Offset
				if off < 0 {
					off = 0
				}
				if off > len(runes) {
					off = len(runes)
				}
				return cursor + len(string(runes[:off]))
			}
			cursor += len(text)
		}
		cursor++ // newline between paragraphs, mirroring Serialize
	}
	return cursor
}

// goBuiltinCompletions returns the predeclared identifiers shown for any
// non-dot completion. SortPriority pushes them below user / package
// decls so locals win when a name collides.
func goBuiltinCompletions() []editors.CompletionItem {
	out := make([]editors.CompletionItem, 0, len(goPredeclared))
	for name, kind := range goPredeclared {
		c := editors.CompletionItem{
			Label:        name,
			InsertText:   name,
			SortPriority: 100,
		}
		switch kind {
		case "type":
			c.Kind = editors.CompletionType
			c.Detail = "builtin type"
		case "function":
			c.Kind = editors.CompletionFunc
			c.Detail = "builtin"
		case "keyword":
			c.Kind = editors.CompletionKeyword
			c.Detail = "predeclared"
		}
		out = append(out, c)
	}
	return out
}

// packageDeclCompletions returns top-level function / type / var /
// const declarations from the file. SortPriority 10 keeps them above
// builtins (priority 100) but below locals (priority 0).
func packageDeclCompletions(file *ast.File) []editors.CompletionItem {
	var out []editors.CompletionItem
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name == nil {
				continue
			}
			out = append(out, editors.CompletionItem{
				Label:        d.Name.Name,
				Detail:       formatFuncSignature(d),
				InsertText:   d.Name.Name,
				Kind:         editors.CompletionFunc,
				SortPriority: 10,
			})
		case *ast.GenDecl:
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					out = append(out, editors.CompletionItem{
						Label:        s.Name.Name,
						Detail:       "type",
						InsertText:   s.Name.Name,
						Kind:         editors.CompletionType,
						SortPriority: 10,
					})
				case *ast.ValueSpec:
					for _, n := range s.Names {
						kind := editors.CompletionVar
						label := "var"
						if d.Tok == token.CONST {
							kind = editors.CompletionConst
							label = "const"
						}
						out = append(out, editors.CompletionItem{
							Label:        n.Name,
							Detail:       label,
							InsertText:   n.Name,
							Kind:         kind,
							SortPriority: 10,
						})
					}
				}
			}
		}
	}
	return out
}

// importPackageCompletions returns one CompletionItem per imported
// package, labeled by its short name (or alias). Used so typing the
// imported name gives the user a hint that it exists; selecting one
// just inserts the name (the actual `pkg.` member completion is the
// dot-trigger path, which v1.1 leaves to v2).
func importPackageCompletions(file *ast.File) []editors.CompletionItem {
	var out []editors.CompletionItem
	for _, imp := range file.Imports {
		if imp.Path == nil {
			continue
		}
		pathLit := strings.Trim(imp.Path.Value, `"`)
		name := importShortName(pathLit)
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name == "" || name == "_" || name == "." {
			continue
		}
		out = append(out, editors.CompletionItem{
			Label:        name,
			Detail:       pathLit,
			InsertText:   name,
			Kind:         editors.CompletionPkg,
			SortPriority: 5,
		})
	}
	return out
}

// localCompletions walks every FuncDecl in the file and, when offset is
// inside the function body, harvests parameters, named returns, and
// :=-assigned locals visible at offset.
func localCompletions(file *ast.File, fset *token.FileSet, offset int) []editors.CompletionItem {
	var out []editors.CompletionItem
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		bodyStart := fset.Position(fn.Body.Lbrace).Offset
		bodyEnd := fset.Position(fn.Body.Rbrace).Offset
		if offset < bodyStart || offset > bodyEnd {
			continue
		}
		// Function parameters.
		if fn.Type != nil && fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				for _, n := range field.Names {
					out = append(out, editors.CompletionItem{
						Label:        n.Name,
						Detail:       "parameter",
						InsertText:   n.Name,
						Kind:         editors.CompletionVar,
						SortPriority: 0,
					})
				}
			}
		}
		// Named returns.
		if fn.Type != nil && fn.Type.Results != nil {
			for _, field := range fn.Type.Results.List {
				for _, n := range field.Names {
					out = append(out, editors.CompletionItem{
						Label:        n.Name,
						Detail:       "result",
						InsertText:   n.Name,
						Kind:         editors.CompletionVar,
						SortPriority: 0,
					})
				}
			}
		}
		// Locals declared by :=, var, or for-init that lexically precede
		// offset.
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if n == nil {
				return false
			}
			if fset.Position(n.Pos()).Offset >= offset {
				return false
			}
			switch s := n.(type) {
			case *ast.AssignStmt:
				if s.Tok != token.DEFINE {
					return true
				}
				for _, lhs := range s.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Name != "_" {
						out = append(out, editors.CompletionItem{
							Label:        id.Name,
							Detail:       "local",
							InsertText:   id.Name,
							Kind:         editors.CompletionVar,
							SortPriority: 0,
						})
					}
				}
			case *ast.DeclStmt:
				if gd, ok := s.Decl.(*ast.GenDecl); ok {
					for _, spec := range gd.Specs {
						vs, ok := spec.(*ast.ValueSpec)
						if !ok {
							continue
						}
						kind := editors.CompletionVar
						if gd.Tok == token.CONST {
							kind = editors.CompletionConst
						}
						for _, id := range vs.Names {
							out = append(out, editors.CompletionItem{
								Label:        id.Name,
								Detail:       "local",
								InsertText:   id.Name,
								Kind:         kind,
								SortPriority: 0,
							})
						}
					}
				}
			}
			return true
		})
	}
	return out
}

// formatFuncSignature renders a function declaration's signature as a
// concise one-liner for the Detail column. Receivers, results, and
// parameter types are kept; bodies are dropped.
func formatFuncSignature(fn *ast.FuncDecl) string {
	var b strings.Builder
	b.WriteString("func ")
	if fn.Recv != nil && len(fn.Recv.List) > 0 {
		b.WriteString("(")
		writeFieldList(&b, fn.Recv.List)
		b.WriteString(") ")
	}
	b.WriteString(fn.Name.Name)
	b.WriteString("(")
	if fn.Type != nil && fn.Type.Params != nil {
		writeFieldList(&b, fn.Type.Params.List)
	}
	b.WriteString(")")
	if fn.Type != nil && fn.Type.Results != nil && len(fn.Type.Results.List) > 0 {
		b.WriteString(" ")
		if len(fn.Type.Results.List) == 1 && len(fn.Type.Results.List[0].Names) == 0 {
			b.WriteString(formatExpr(fn.Type.Results.List[0].Type))
		} else {
			b.WriteString("(")
			writeFieldList(&b, fn.Type.Results.List)
			b.WriteString(")")
		}
	}
	return b.String()
}

func writeFieldList(b *strings.Builder, fields []*ast.Field) {
	for i, f := range fields {
		if i > 0 {
			b.WriteString(", ")
		}
		for j, n := range f.Names {
			if j > 0 {
				b.WriteString(", ")
			}
			b.WriteString(n.Name)
		}
		if len(f.Names) > 0 {
			b.WriteString(" ")
		}
		b.WriteString(formatExpr(f.Type))
	}
}

func formatExpr(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + formatExpr(x.X)
	case *ast.SelectorExpr:
		return formatExpr(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + formatExpr(x.Elt)
	case *ast.MapType:
		return "map[" + formatExpr(x.Key) + "]" + formatExpr(x.Value)
	case *ast.Ellipsis:
		return "..." + formatExpr(x.Elt)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.FuncType:
		return "func(...)"
	}
	return "?"
}

// importShortName returns the last segment of a Go import path, which
// is what callers use as the package selector by convention.
func importShortName(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// importPathForName returns the import path declared (or aliased) to
// the given local name in file. Returns "" when no match is found.
func importPathForName(file *ast.File, name string) string {
	for _, imp := range file.Imports {
		if imp.Path == nil {
			continue
		}
		pathLit := strings.Trim(imp.Path.Value, `"`)
		short := importShortName(pathLit)
		if imp.Name != nil {
			short = imp.Name.Name
		}
		if short == name {
			return pathLit
		}
	}
	return ""
}

// filterAndSort drops items that don't share the prefix and orders the
// remainder by SortPriority then Label. Empty prefix passes everything
// through (subject to a safety cap).
func filterAndSort(items []editors.CompletionItem, prefix string) []editors.CompletionItem {
	var out []editors.CompletionItem
	if prefix == "" {
		out = append(out, items...)
	} else {
		lower := strings.ToLower(prefix)
		for _, c := range items {
			if strings.HasPrefix(strings.ToLower(c.Label), lower) {
				out = append(out, c)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SortPriority != out[j].SortPriority {
			return out[i].SortPriority < out[j].SortPriority
		}
		return out[i].Label < out[j].Label
	})
	// Cap to a reasonable popup height; ten visible entries matches the
	// plan's "up to ~10 entries" guidance.
	if len(out) > 32 {
		out = out[:32]
	}
	return out
}
