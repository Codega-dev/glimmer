// Package nav gives every widget a URL and owns resolving it: parsing
// and formatting page-and-widget URLs, the Router that navigates a page
// host between them, and the Reveal walk that shows a widget through its
// ancestors. A host app registers its shell with SetDefault(New(shell))
// and calls Restore after the first layout; widgets navigate with Go and
// Open. The router mirrors navigation into browser history when one is
// installed (the wasm build) and otherwise runs off its own Back/Forward
// stack. An app registers a route with Router.HandleRoute for a place that
// is not a widget (`#/tickets/<id>`); the route resolves the rest of the
// path itself and wins over a page with the same id.
//
// **invariant:** a URL names a page and a widget id, or a route and the
// rest of its path, never an ancestry; Go either reaches the target or
// changes nothing.
package nav
