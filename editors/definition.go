package editors

import (
	"context"
)

// LocalDefiner is the optional Flavor extension for "go to definition"
// navigation that stays inside the current document — e.g. GoFlavor's
// offline AST resolution of a function / variable to its declaration.
// Flavors opt in via a type assertion (like Completer); flavors that don't
// implement it just don't get in-document jump.
//
// For cross-file definitions a flavor instead exposes
// Definition(ctx, root, pos) []Location (as the LSP-backed flavor in
// editors/lsp does) and the
// editor routes the result through Editor.OnGoToDefinition so the host
// application can open the target file.
//
// **invariant:** LocalDefinition must not mutate root; it is called
// from the main goroutine and may return ok=false without error when
// the symbol's declaration cannot be resolved locally.
type LocalDefiner interface {
	// LocalDefinition returns the position of the declaration of the symbol
	// at pos, within root. ok is false when there's no symbol at pos or its
	// declaration can't be resolved here (lives in another file, needs type
	// info, etc.).
	LocalDefinition(root Node, pos Position) (Position, bool)
}

// gotoDefinitionAt resolves the symbol at pos to its declaration and
// navigates there. It tries, in order:
//
//  1. a same-document resolver (LocalDefiner) — moves the caret to the
//     declaration when found;
//  2. an external resolver (a flavor exposing
//     Definition(ctx, root, pos) []Location, e.g. the LSP-backed flavor in
//     editors/lsp) — hands
//     the first location to Editor.OnGoToDefinition, leaving file-opening
//     to the host application.
//
// Returns true when something was navigated (or handed off). Safe to call
// with a zero pos or a flavor that supports neither — returns false.
func (e *Editor) gotoDefinitionAt(pos Position) bool {
	if pos.IsZero() || e.Flavor == nil {
		return false
	}
	if d, ok := e.Flavor.(LocalDefiner); ok {
		if target, found := d.LocalDefinition(e.Doc, pos); found && !target.IsZero() {
			e.moveAndCollapse(target)
			return true
		}
	}
	if d, ok := e.Flavor.(interface {
		Definition(context.Context, Node, Position) []Location
	}); ok && e.OnGoToDefinition != nil {
		// Surface where the user clicked before handing off — if the target
		// is another file the host opens it; if it's this file the caret is
		// already on the symbol.
		e.moveAndCollapse(pos)
		if locs := d.Definition(context.Background(), e.Doc, pos); len(locs) > 0 {
			e.OnGoToDefinition(locs[0])
			return true
		}
	}
	return false
}
