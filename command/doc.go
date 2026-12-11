// Package command provides CommandResolver and the Cmd helper for late-bound
// action dispatch. Applications install a resolver at startup; serialized
// layouts reference commands by id and Cmd resolves them at call time. A
// host usually sets the resolver to run through its action.Registry, so a
// saved layout's command id dispatches to the scoped action of the same id.
//
// **invariant:** none — see individual exported symbols.
package command
