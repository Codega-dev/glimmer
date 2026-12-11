// Package action declares named actions a host can fire from many surfaces —
// a menu, a keyboard shortcut, a command palette, a chat "/command" — and
// the scoped registries that resolve and run them.
//
// glimmer owns the mechanism and never a verb: no action id, label or
// handler is defined here. An application declares its actions once,
// binds handlers at widget scopes (or application-wide), and runs them
// through Resolve/Run. Resolution walks from the focused widget up its
// parents so the nearest handler wins without registration ordering.
//
// **invariant:** a Registry is used on the UI goroutine only; Run is
// called there and must not block — a handler that starts slow work
// returns at once.
// **invariant:** declaration order never changes behaviour; resolution
// order is the widget parent chain, then application-wide handlers.
package action
