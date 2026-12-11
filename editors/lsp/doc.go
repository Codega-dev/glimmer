// Package lsp provides the LSP-backed editor flavor: a plaintext
// document whose definitions resolve through a Language Server Protocol
// client (lsp, typically gopls over stdio).
//
// It is a leaf package: importing it does not register any catalog
// entry or flavor kind — LSP flavors are custom behaviors hosts wire
// via SetFlavor with their own client. Importing it keeps the base
// editors package free of the language-server client: the editor routes
// cross-file definitions through editors.Location, and this flavor
// converts at the boundary.
//
// **invariant:** the flavor never starts, restarts, or kills a server
// process; the caller owns the client's io.Reader/io.Writer pair for
// the flavor's whole life (see lsp). Positions crossing the
// boundary convert between document (node ID + rune offset) and LSP
// (zero-based line + UTF-16 character) coordinates.
package lsp
