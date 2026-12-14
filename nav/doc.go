// Package nav gives every widget a URL and owns resolving it: parsing
// and formatting page-and-widget URLs, the Router that navigates a page
// host between them, and the Reveal walk that shows a widget through its
// ancestors. A host app registers its shell with SetDefault(New(shell))
// and calls Restore after the first layout; widgets navigate with Go and
// Open. The router mirrors navigation into browser history when one is
// installed (the wasm build) and otherwise runs off its own Back/Forward
// stack.
//
// **invariant:** a URL names a page and a widget id, never an ancestry;
// Go either reaches the target or changes nothing.
package nav
