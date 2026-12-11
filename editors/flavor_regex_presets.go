package editors

import (
	"strings"

	"github.com/ricochet2200/glimmer/theme"
)

// serializeRegex is a Serialize equivalent that doesn't depend on the
// flavor receiver, so the validator can be a free function.
func serializeRegex(root Node) string {
	if root == nil {
		return ""
	}
	var b strings.Builder
	for i, ch := range root.Children() {
		if i > 0 {
			b.WriteByte('\n')
		}
		for _, leaf := range LeavesInOrder(ch) {
			b.WriteString(leaf.Text())
		}
	}
	return b.String()
}

// SyntaxColor maps a kind name (lowercase) to the matching color slot in
// the active EditorStyles theme. Returns (zero, false) for unknown kinds
// or when the theme has no Editor styles set. Used by the paint path
// for regex / Go-flavor highlighting.
func SyntaxColor(kind string) (col [4]uint8, ok bool) {
	es := theme.Active().Editor
	var c struct{ R, G, B, A uint8 }
	switch strings.ToLower(kind) {
	case "keyword":
		c.R, c.G, c.B, c.A = es.Keyword.R, es.Keyword.G, es.Keyword.B, es.Keyword.A
	case "string":
		c.R, c.G, c.B, c.A = es.String.R, es.String.G, es.String.B, es.String.A
	case "number":
		c.R, c.G, c.B, c.A = es.Number.R, es.Number.G, es.Number.B, es.Number.A
	case "comment":
		c.R, c.G, c.B, c.A = es.Comment.R, es.Comment.G, es.Comment.B, es.Comment.A
	case "typename", "type":
		c.R, c.G, c.B, c.A = es.TypeName.R, es.TypeName.G, es.TypeName.B, es.TypeName.A
	case "function":
		c.R, c.G, c.B, c.A = es.Function.R, es.Function.G, es.Function.B, es.Function.A
	case "operator":
		c.R, c.G, c.B, c.A = es.Operator.R, es.Operator.G, es.Operator.B, es.Operator.A
	case "punctuation":
		c.R, c.G, c.B, c.A = es.Punctuation.R, es.Punctuation.G, es.Punctuation.B, es.Punctuation.A
	default:
		return [4]uint8{}, false
	}
	if c.A == 0 {
		return [4]uint8{}, false
	}
	return [4]uint8{c.R, c.G, c.B, c.A}, true
}
