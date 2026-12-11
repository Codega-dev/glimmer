package golang

import (
	"github.com/ricochet2200/glimmer/editors"
	"go/ast"
	"go/parser"
	"go/token"
)

// LocalDefinition resolves the identifier at pos to its declaration within
// the same document. It re-serializes the doc, parses it with go/parser
// (whose best-effort scope resolution populates Ident.Obj for package-level
// declarations and function-local scopes), finds the identifier under the
// cursor, and maps its object's declaration position back to an editor
// Position.
//
// ok is false when there's no identifier at pos, or its declaration can't
// be resolved here — notably imported-package members and anything needing
// real type information, which is the LSP/gopls path's job, not this one's.
func (GoFlavor) LocalDefinition(root editors.Node, pos editors.Position) (editors.Position, bool) {
	if root == nil || pos.IsZero() {
		return editors.Position{}, false
	}
	src := GoFlavor{}.Serialize(root)
	if src == "" {
		return editors.Position{}, false
	}
	byteOff, ok := goByteOffsetOf(root, pos)
	if !ok || byteOff < 0 || byteOff > len(src) {
		return editors.Position{}, false
	}

	fset := token.NewFileSet()
	// Object resolution is on by default (no parser.SkipObjectResolution),
	// which is what populates Ident.Obj. Parse errors are tolerated — we use
	// whatever partial AST comes back.
	file, _ := parser.ParseFile(fset, "editor.go", src, parser.ParseComments)
	if file == nil {
		return editors.Position{}, false
	}
	var tf *token.File
	fset.Iterate(func(f *token.File) bool { tf = f; return false })
	if tf == nil || byteOff > tf.Size() {
		return editors.Position{}, false
	}
	target := tf.Pos(byteOff)

	var hit *ast.Ident
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			if id.Pos() <= target && target < id.End() {
				hit = id
			}
		}
		return true
	})
	if hit == nil || hit.Obj == nil {
		return editors.Position{}, false
	}
	declPos := hit.Obj.Pos()
	if !declPos.IsValid() {
		return editors.Position{}, false
	}
	if declPos == hit.Pos() {
		// Already sitting on the declaring identifier — nothing to jump to.
		return editors.Position{}, false
	}
	return goPositionFromTokenPos(root, fset.Position(declPos)), true
}

// goByteOffsetOf returns the byte offset of pos within the document's
// serialized Go source — the same string GoFlavor.Serialize produces:
// each block's leaves concatenated, blocks joined by '\n'. ok is false
// when pos's leaf isn't found in root.
func goByteOffsetOf(root editors.Node, pos editors.Position) (int, bool) {
	off := 0
	for _, block := range root.Children() {
		for _, leaf := range editors.LeavesInOrder(block) {
			if leaf.NodeID() == pos.NodeID {
				rs := []rune(leaf.Text())
				o := pos.Offset
				if o < 0 {
					o = 0
				}
				if o > len(rs) {
					o = len(rs)
				}
				return off + len(string(rs[:o])), true
			}
			off += len(leaf.Text())
		}
		off++ // '\n' joining this block to the next
	}
	return 0, false
}
