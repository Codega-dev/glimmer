package lsp

import "encoding/json"

// Position is an LSP {line, character} cursor position. Both are
// zero-based. Character is in UTF-16 code units per the LSP spec —
// callers that work in runes or bytes must convert. For the editor
// integration we only round-trip Positions through gopls so the
// translation lives at the editor / flavor boundary.
type Position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

// Range is an LSP [start, end) span. End is exclusive.
type Range struct {
	Start Position `json:"start"`
	End   Position `json:"end"`
}

// Location identifies a point or span inside a particular document URI.
type Location struct {
	URI   string `json:"uri"`
	Range Range  `json:"range"`
}

// DiagnosticSeverity matches the LSP enum (1 = Error, 2 = Warning,
// 3 = Information, 4 = Hint).
type DiagnosticSeverity int

const (
	SeverityError       DiagnosticSeverity = 1
	SeverityWarning     DiagnosticSeverity = 2
	SeverityInformation DiagnosticSeverity = 3
	SeverityHint        DiagnosticSeverity = 4
)

// Diagnostic is an LSP diagnostic record. Only the fields we actually
// surface are decoded; the rest are dropped on the floor.
type Diagnostic struct {
	Range    Range              `json:"range"`
	Severity DiagnosticSeverity `json:"severity,omitempty"`
	Code     json.RawMessage    `json:"code,omitempty"`
	Source   string             `json:"source,omitempty"`
	Message  string             `json:"message"`
}

// TextEdit replaces the text in Range with NewText.
type TextEdit struct {
	Range   Range  `json:"range"`
	NewText string `json:"newText"`
}

// WorkspaceEdit is a multi-file edit set. Changes maps URIs to the
// edits that should be applied to that document.
type WorkspaceEdit struct {
	Changes map[string][]TextEdit `json:"changes,omitempty"`
}

// CompletionItemKind matches the LSP enum (subset we care about).
type CompletionItemKind int

const (
	CompletionKindText        CompletionItemKind = 1
	CompletionKindMethod      CompletionItemKind = 2
	CompletionKindFunction    CompletionItemKind = 3
	CompletionKindConstructor CompletionItemKind = 4
	CompletionKindField       CompletionItemKind = 5
	CompletionKindVariable    CompletionItemKind = 6
	CompletionKindClass       CompletionItemKind = 7
	CompletionKindInterface   CompletionItemKind = 8
	CompletionKindModule      CompletionItemKind = 9
	CompletionKindProperty    CompletionItemKind = 10
	CompletionKindKeyword     CompletionItemKind = 14
	CompletionKindSnippet     CompletionItemKind = 15
	CompletionKindStruct      CompletionItemKind = 22
)

// CompletionItem is a single LSP completion suggestion.
type CompletionItem struct {
	Label         string             `json:"label"`
	Kind          CompletionItemKind `json:"kind,omitempty"`
	Detail        string             `json:"detail,omitempty"`
	Documentation string             `json:"documentation,omitempty"`
	InsertText    string             `json:"insertText,omitempty"`
	TextEdit      *TextEdit          `json:"textEdit,omitempty"`
	SortText      string             `json:"sortText,omitempty"`
}

// MarkupContent is the standard hover-and-doc payload.
type MarkupContent struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

// Hover is the result of textDocument/hover. Contents is left as raw
// JSON because the spec allows three shapes (string, array, or
// MarkupContent); we normalize to plain text via HoverText.
type Hover struct {
	Contents json.RawMessage `json:"contents"`
	Range    *Range          `json:"range,omitempty"`
}

// HoverText extracts the hover's display text from any of the three
// allowed JSON shapes. Returns "" when none decode cleanly.
func (h *Hover) HoverText() string {
	if h == nil || len(h.Contents) == 0 {
		return ""
	}
	var mc MarkupContent
	if err := json.Unmarshal(h.Contents, &mc); err == nil && mc.Value != "" {
		return mc.Value
	}
	var s string
	if err := json.Unmarshal(h.Contents, &s); err == nil && s != "" {
		return s
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(h.Contents, &arr); err == nil {
		var out string
		for _, e := range arr {
			var s string
			if err := json.Unmarshal(e, &s); err == nil && s != "" {
				if out != "" {
					out += "\n\n"
				}
				out += s
				continue
			}
			var m MarkupContent
			if err := json.Unmarshal(e, &m); err == nil && m.Value != "" {
				if out != "" {
					out += "\n\n"
				}
				out += m.Value
			}
		}
		return out
	}
	return ""
}

// SignatureHelp is the result of textDocument/signatureHelp.
type SignatureHelp struct {
	Signatures      []SignatureInformation `json:"signatures"`
	ActiveSignature int                    `json:"activeSignature,omitempty"`
	ActiveParameter int                    `json:"activeParameter,omitempty"`
}

// SignatureInformation describes one overload.
type SignatureInformation struct {
	Label         string                 `json:"label"`
	Documentation string                 `json:"documentation,omitempty"`
	Parameters    []ParameterInformation `json:"parameters,omitempty"`
}

// ParameterInformation describes one argument inside a signature.
type ParameterInformation struct {
	Label string `json:"label"`
}

// CodeAction is a quick-fix or refactor offered by the server.
type CodeAction struct {
	Title       string         `json:"title"`
	Kind        string         `json:"kind,omitempty"`
	Diagnostics []Diagnostic   `json:"diagnostics,omitempty"`
	Edit        *WorkspaceEdit `json:"edit,omitempty"`
}

// InitializeParams is the body of the initial `initialize` request.
// Most fields are LSP-required boilerplate; we send the bare minimum
// gopls accepts.
type InitializeParams struct {
	ProcessID    int                `json:"processId"`
	RootURI      string             `json:"rootUri,omitempty"`
	Capabilities ClientCapabilities `json:"capabilities"`
}

// ClientCapabilities advertises which LSP features the client supports.
// Empty struct is enough for gopls; we leave fields zero-valued.
type ClientCapabilities struct{}

// InitializeResult is what the server returns from `initialize`. We
// ignore most of it.
type InitializeResult struct {
	Capabilities json.RawMessage `json:"capabilities"`
}

// TextDocumentItem is the payload for didOpen.
type TextDocumentItem struct {
	URI        string `json:"uri"`
	LanguageID string `json:"languageId"`
	Version    int    `json:"version"`
	Text       string `json:"text"`
}

// VersionedTextDocumentIdentifier is the document identifier for didChange.
type VersionedTextDocumentIdentifier struct {
	URI     string `json:"uri"`
	Version int    `json:"version"`
}

// TextDocumentIdentifier is the document identifier for didClose and
// requests like hover, completion, definition.
type TextDocumentIdentifier struct {
	URI string `json:"uri"`
}

// TextDocumentContentChangeEvent is one change in a didChange. We use
// full-sync (no Range), so Text replaces the entire document.
type TextDocumentContentChangeEvent struct {
	Text string `json:"text"`
}

// DidOpenTextDocumentParams is the body of textDocument/didOpen.
type DidOpenTextDocumentParams struct {
	TextDocument TextDocumentItem `json:"textDocument"`
}

// DidChangeTextDocumentParams is the body of textDocument/didChange.
type DidChangeTextDocumentParams struct {
	TextDocument   VersionedTextDocumentIdentifier  `json:"textDocument"`
	ContentChanges []TextDocumentContentChangeEvent `json:"contentChanges"`
}

// DidCloseTextDocumentParams is the body of textDocument/didClose.
type DidCloseTextDocumentParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
}

// TextDocumentPositionParams is the standard cursor-anchored request body.
type TextDocumentPositionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Position     Position               `json:"position"`
}

// ReferenceParams is the body of textDocument/references.
//
// **invariant:** the embedded TextDocumentPositionParams is flattened into the
// same JSON object, as the LSP spec's ReferenceParams extends it.
type ReferenceParams struct {
	TextDocumentPositionParams
	Context ReferenceContext `json:"context"`
}

// ReferenceContext narrows what `references` should return.
type ReferenceContext struct {
	IncludeDeclaration bool `json:"includeDeclaration"`
}

// CompletionList is one shape gopls returns from completion. The other
// shape is a bare []CompletionItem; the client decodes both.
type CompletionList struct {
	IsIncomplete bool             `json:"isIncomplete"`
	Items        []CompletionItem `json:"items"`
}

// PublishDiagnosticsParams is the body of textDocument/publishDiagnostics
// (server → client notification).
type PublishDiagnosticsParams struct {
	URI         string       `json:"uri"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// CodeActionParams is the body of textDocument/codeAction.
type CodeActionParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Range        Range                  `json:"range"`
	Context      CodeActionContext      `json:"context"`
}

// CodeActionContext bounds the actions the server should suggest.
type CodeActionContext struct {
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`
	Only        []string     `json:"only,omitempty"`
}

// DocumentFormattingParams is the body of textDocument/formatting.
type DocumentFormattingParams struct {
	TextDocument TextDocumentIdentifier `json:"textDocument"`
	Options      FormattingOptions      `json:"options"`
}

// FormattingOptions holds formatter knobs (tab size, spaces vs tabs).
type FormattingOptions struct {
	TabSize      int  `json:"tabSize"`
	InsertSpaces bool `json:"insertSpaces"`
}
