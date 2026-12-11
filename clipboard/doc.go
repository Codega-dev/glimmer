// Package clipboard provides ClipboardAPI and the package-level Get/Set
// helpers. Applications wire a platform adapter (OS, WASM JS bridge) at
// startup via SetClipboardAPI; the stub adapter satisfies tests without
// a real clipboard.
//
// **invariant:** none — see individual exported symbols.
package clipboard
