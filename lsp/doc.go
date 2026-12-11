// Package lsp implements a minimal Language Server Protocol client.
// It speaks JSON-RPC 2.0 with Content-Length-framed messages over any
// io.Reader / io.Writer pair, so callers (typically an application like
// the host) can spawn a language server such as gopls as a subprocess
// and hand the stdio pipes here.
//
// The package owns no process lifecycle: it never exec's anything, it
// never restarts a crashed server. Callers manage that. The client is
// purely the wire-protocol speaker plus a few typed helpers for the
// requests the editor actually uses (initialize, didOpen / didChange /
// didClose, completion, hover, definition, references, formatting,
// codeActions, publishDiagnostics).
//
// **invariant:** the package never starts, restarts or kills a server process; the
// caller owns the io.Reader / io.Writer pair for the Client's whole life.
package lsp
