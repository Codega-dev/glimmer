package lsp

import (
	"context"
	"unicode/utf16"

	"github.com/ricochet2200/glimmer/editors"
	protocol "github.com/ricochet2200/glimmer/lsp"
)

// Flavor serves a plaintext document with definitions resolved through
// a Language Server Protocol client. Parse and Serialize are the plain
// line model; Validate stays quiet (diagnostics arrive via the client's
// publishDiagnostics callback, which the host owns); Definition maps the
// caret through the server and back.
//
// URI names the document for the server; LanguageID selects the server's
// language (e.g. "go"). The zero Flavor has no client: Definition reports
// no locations rather than failing, so a host-instantiated editor
// stays editable before the host wires the server in.
//
// Flavor implements editors.LifecycleFlavor: SetFlavor opens the
// document on the server and closing the editor (or swapping flavors)
// closes it again.
//
// **invariant:** the flavor never starts, restarts, or kills a server
// process; the caller owns the client's transport for the flavor's
// whole life.
type Flavor struct {
	editors.PlainTextFlavor

	// Client speaks LSP to the server. Nil (the default) disables
	// Definition: the flavor behaves as plain text.
	Client *protocol.Client
	// URI names this document for the server (e.g. file:///main.go).
	URI string
	// LanguageID selects the server language (e.g. "go").
	LanguageID string
}

// Name reports "lsp" so FlavorKindFromFlavor maps it to plain: the kind
// picker covers built-ins only, and this code-wired flavor keeps working
// through SetFlavor regardless of what the picker shows.
func (Flavor) Name() string { return "lsp" }

// Definition resolves the symbol at pos through the language server and
// maps every returned location back onto editors.Location. Nil client,
// nil doc, or server error yields no locations — never an error, so F12
// on an unwired editor is a silent no-op.
func (f Flavor) Definition(ctx context.Context, root editors.Node, pos editors.Position) []editors.Location {
	if f.Client == nil || root == nil || pos.IsZero() {
		return nil
	}
	line, char := docToLSP(root, pos)
	locs, err := f.Client.Definition(ctx, f.URI, protocol.Position{Line: line, Character: char})
	if err != nil {
		return nil
	}
	out := make([]editors.Location, 0, len(locs))
	for _, l := range locs {
		out = append(out, editors.Location{
			URI:            l.URI,
			StartLine:      l.Range.Start.Line,
			StartCharacter: l.Range.Start.Character,
			EndLine:        l.Range.End.Line,
			EndCharacter:   l.Range.End.Character,
		})
	}
	return out
}

// Open announces the editor's current document to the server. Failures
// are swallowed: the editor keeps working with a server that never saw
// the open, and the next keystroke's diagnostics simply do not arrive.
func (f Flavor) Open(ctx context.Context, e *editors.Editor) error {
	if f.Client == nil || e == nil {
		return nil
	}
	_ = f.Client.DidOpen(ctx, f.URI, f.LanguageID, e.Source(), 1)
	return nil
}

// Close releases the server's view of the document. Safe to call more
// than once and without a prior Open.
func (f Flavor) Close(ctx context.Context) error {
	if f.Client == nil {
		return nil
	}
	_ = f.Client.DidClose(ctx, f.URI)
	return nil
}

// docToLSP maps a document position to zero-based LSP (line, UTF-16
// character). Lines are the document's top-level blocks; the character
// counts the position's rune offset within its block in UTF-16 code
// units. Out-of-range positions clamp to the document end.
func docToLSP(root editors.Node, pos editors.Position) (line, char int) {
	blocks := root.Children()
	if len(blocks) == 0 {
		return 0, 0
	}
	for i, block := range blocks {
		blockRunes := []rune(blockText(block))
		base := 0
		for _, leaf := range editors.LeavesInOrder(block) {
			runes := []rune(leaf.Text())
			if leaf.NodeID() == pos.NodeID {
				off := pos.Offset
				if off < 0 {
					off = 0
				}
				if off > len(runes) {
					off = len(runes)
				}
				at := base + off
				if at > len(blockRunes) {
					at = len(blockRunes)
				}
				return i, utf16Len(blockRunes[:at])
			}
			base += len(runes)
		}
	}
	last := blocks[len(blocks)-1]
	return len(blocks) - 1, utf16Len([]rune(blockText(last)))
}

// blockText concatenates a block's leaf texts in order.
func blockText(block editors.Node) string {
	var out []rune
	for _, leaf := range editors.LeavesInOrder(block) {
		out = append(out, []rune(leaf.Text())...)
	}
	return string(out)
}

// utf16Len counts UTF-16 code units in runes, per the LSP spec.
func utf16Len(runes []rune) int {
	return len(utf16.Encode(runes))
}
