package editors

import "context"

// CompletionKind classifies a completion entry. Used by the popup to
// pick an icon / sort order.
type CompletionKind int

const (
	CompletionUnknown CompletionKind = iota
	CompletionFunc
	CompletionVar
	CompletionType
	CompletionConst
	CompletionPkg
	CompletionField
	CompletionMethod
	CompletionKeyword
)

// String returns a short label for a completion kind. Used by the
// popup as a one-character icon when no theme glyph is available.
func (k CompletionKind) String() string {
	switch k {
	case CompletionFunc:
		return "fn"
	case CompletionVar:
		return "var"
	case CompletionType:
		return "type"
	case CompletionConst:
		return "const"
	case CompletionPkg:
		return "pkg"
	case CompletionField:
		return "field"
	case CompletionMethod:
		return "method"
	case CompletionKeyword:
		return "kw"
	}
	return ""
}

// CompletionItem is a single entry in the completion popup.
//
// InsertText is the rune sequence that replaces the active prefix when
// the user accepts the entry. When empty, the popup uses Label as the
// insert text. SortPriority orders entries within a popup; lower wins.
type CompletionItem struct {
	Label        string
	Detail       string
	InsertText   string
	Kind         CompletionKind
	SortPriority int
}

// Completer is the optional Flavor extension that produces completion
// candidates at a position. Flavors may opt in to completion separately
// from the core Flavor interface; the editor checks for it via a type
// assertion. Returning nil/empty disables the popup.
//
// ctx is cancelled when the user keeps typing past the request — slow
// completers (network-backed, gopls, etc.) should honor it.
//
// **invariant:** Complete must not mutate the document tree; it is called
// concurrently on a worker goroutine while the editor continues to process
// input on the main goroutine.
type Completer interface {
	Complete(ctx context.Context, root Node, pos Position) []CompletionItem
}
