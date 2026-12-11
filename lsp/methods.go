package lsp

import (
	"context"
	"encoding/json"
)

// Initialize performs the LSP `initialize` handshake. The server returns
// its capabilities; the caller must follow up with Initialized() before
// sending any other requests, per the LSP spec.
func (c *Client) Initialize(ctx context.Context, params InitializeParams) (InitializeResult, error) {
	var out InitializeResult
	err := c.Call(ctx, "initialize", params, &out)
	return out, err
}

// Initialized notifies the server that the client has received the
// initialize response and is ready to begin normal request flow. Sent
// once per session.
func (c *Client) Initialized(ctx context.Context) error {
	return c.Notify(ctx, "initialized", struct{}{})
}

// Shutdown asks the server to prepare for exit. After Shutdown the
// caller should send Exit and close the streams.
func (c *Client) Shutdown(ctx context.Context) error {
	return c.Call(ctx, "shutdown", nil, nil)
}

// Exit notifies the server to terminate.
func (c *Client) Exit(ctx context.Context) error {
	return c.Notify(ctx, "exit", nil)
}

// DidOpen tells the server a document is now being edited. The full
// text is sent so the server's view starts in sync with the editor's.
func (c *Client) DidOpen(ctx context.Context, uri, languageID, text string, version int) error {
	return c.Notify(ctx, "textDocument/didOpen", DidOpenTextDocumentParams{
		TextDocument: TextDocumentItem{
			URI:        uri,
			LanguageID: languageID,
			Version:    version,
			Text:       text,
		},
	})
}

// DidChange ships a full-document update. We don't use incremental
// sync — for an editor like glimmer's, where the doc tree is the
// source of truth and we have no per-edit byte diffs, full-sync is
// simpler and gopls accepts it.
func (c *Client) DidChange(ctx context.Context, uri string, version int, text string) error {
	return c.Notify(ctx, "textDocument/didChange", DidChangeTextDocumentParams{
		TextDocument: VersionedTextDocumentIdentifier{URI: uri, Version: version},
		ContentChanges: []TextDocumentContentChangeEvent{
			{Text: text},
		},
	})
}

// DidClose tells the server the editor stopped tracking the document.
// The server discards its in-memory copy and reverts to disk.
func (c *Client) DidClose(ctx context.Context, uri string) error {
	return c.Notify(ctx, "textDocument/didClose", DidCloseTextDocumentParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
	})
}

// Completion requests completion items at the given position. gopls
// sometimes returns a CompletionList, sometimes a bare item array;
// this helper normalizes both shapes.
func (c *Client) Completion(ctx context.Context, uri string, pos Position) ([]CompletionItem, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     pos,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/completion", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	// CompletionList?
	var list CompletionList
	if err := json.Unmarshal(raw, &list); err == nil && list.Items != nil {
		return list.Items, nil
	}
	// Bare array?
	var items []CompletionItem
	if err := json.Unmarshal(raw, &items); err == nil {
		return items, nil
	}
	return nil, nil
}

// Hover requests hover documentation at the given position.
func (c *Client) Hover(ctx context.Context, uri string, pos Position) (*Hover, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     pos,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/hover", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var h Hover
	if err := json.Unmarshal(raw, &h); err != nil {
		return nil, err
	}
	return &h, nil
}

// Definition resolves the goto-definition target(s) for the given
// position. Returns zero, one, or multiple Locations.
func (c *Client) Definition(ctx context.Context, uri string, pos Position) ([]Location, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     pos,
	}
	return locationOrLocationList(ctx, c, "textDocument/definition", params)
}

// References resolves references to the symbol at pos. includeDecl
// controls whether the declaration itself is included in the results.
func (c *Client) References(ctx context.Context, uri string, pos Position, includeDecl bool) ([]Location, error) {
	params := ReferenceParams{
		TextDocumentPositionParams: TextDocumentPositionParams{
			TextDocument: TextDocumentIdentifier{URI: uri},
			Position:     pos,
		},
		Context: ReferenceContext{IncludeDeclaration: includeDecl},
	}
	return locationOrLocationList(ctx, c, "textDocument/references", params)
}

// SignatureHelp requests parameter info for the function call enclosing pos.
func (c *Client) SignatureHelp(ctx context.Context, uri string, pos Position) (*SignatureHelp, error) {
	params := TextDocumentPositionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     pos,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/signatureHelp", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var sh SignatureHelp
	if err := json.Unmarshal(raw, &sh); err != nil {
		return nil, err
	}
	return &sh, nil
}

// Formatting asks the server to format the entire document. Returns
// the edit set the editor should apply.
func (c *Client) Formatting(ctx context.Context, uri string, opts FormattingOptions) ([]TextEdit, error) {
	params := DocumentFormattingParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Options:      opts,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/formatting", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var edits []TextEdit
	if err := json.Unmarshal(raw, &edits); err != nil {
		return nil, err
	}
	return edits, nil
}

// CodeActions requests quick-fixes / refactors that apply to the given
// range. ctx_ narrows the request (e.g. only quick-fixes for these
// diagnostics).
func (c *Client) CodeActions(ctx context.Context, uri string, r Range, actx CodeActionContext) ([]CodeAction, error) {
	params := CodeActionParams{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Range:        r,
		Context:      actx,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/codeAction", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var actions []CodeAction
	if err := json.Unmarshal(raw, &actions); err != nil {
		return nil, err
	}
	return actions, nil
}

// Rename asks the server for the workspace edits needed to rename the
// symbol at pos to newName. Returns nil when the position isn't
// renamable.
func (c *Client) Rename(ctx context.Context, uri string, pos Position, newName string) (*WorkspaceEdit, error) {
	params := struct {
		TextDocument TextDocumentIdentifier `json:"textDocument"`
		Position     Position               `json:"position"`
		NewName      string                 `json:"newName"`
	}{
		TextDocument: TextDocumentIdentifier{URI: uri},
		Position:     pos,
		NewName:      newName,
	}
	var raw json.RawMessage
	if err := c.Call(ctx, "textDocument/rename", params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var edit WorkspaceEdit
	if err := json.Unmarshal(raw, &edit); err != nil {
		return nil, err
	}
	return &edit, nil
}

// locationOrLocationList decodes a result that LSP allows in three
// shapes: null, a single Location, or an array of Locations. Used by
// Definition / References / Implementation.
func locationOrLocationList(ctx context.Context, c *Client, method string, params interface{}) ([]Location, error) {
	var raw json.RawMessage
	if err := c.Call(ctx, method, params, &raw); err != nil {
		return nil, err
	}
	if len(raw) == 0 || string(raw) == "null" {
		return nil, nil
	}
	var arr []Location
	if err := json.Unmarshal(raw, &arr); err == nil {
		return arr, nil
	}
	var single Location
	if err := json.Unmarshal(raw, &single); err == nil {
		return []Location{single}, nil
	}
	return nil, nil
}
