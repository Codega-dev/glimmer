package command

import "sync"

// CommandResolver maps a command id to the closure that runs it. Apps
// (typically the host) inject one at startup via SetCommandResolver so
// that callback fields encoded in serialized layouts — written as
// command.Cmd("file.open") in source — can dispatch to app-side
// command registries without glimmer importing app code.
//
// Returning nil for an unknown id is the contract; the wrapper closure
// returned by Cmd swallows that and no-ops, keeping the click safe.
type CommandResolver func(id string) func()

var (
	commandResolverMu sync.RWMutex
	commandResolver   CommandResolver
)

// SetCommandResolver installs the global resolver. Pass nil to clear it
// (mainly useful in tests). Subsequent Cmd(id) closures dispatch
// through the new resolver.
func SetCommandResolver(r CommandResolver) {
	commandResolverMu.Lock()
	commandResolver = r
	commandResolverMu.Unlock()
}

// Cmd returns a closure that, when invoked, looks up id against the
// active CommandResolver and runs the resulting closure. Suitable as an
// OnPressed / MenuItem.OnClick value when the layout is serialized to
// source: gowrite emits `command.Cmd("file.open")` and goread parses
// it back to the same form. If no resolver is set, or the id is unknown,
// the returned closure is a no-op rather than a panic — broken links in
// a saved layout shouldn't crash the app.
//
// A host usually sets the resolver to run through its action.Registry,
// so a saved command id dispatches to the scoped action of the same id.
//
// Named Cmd (not Command) because Command is already taken by the editor
// flavor command type.
func Cmd(id string) func() {
	return func() {
		commandResolverMu.RLock()
		r := commandResolver
		commandResolverMu.RUnlock()
		if r == nil {
			return
		}
		if run := r(id); run != nil {
			run()
		}
	}
}
