package predicate

import "sync"

// schemaRegistry is the name → fresh-Schema factory table RegisterSchema
// fills from init: a glimmer file names a schema by text, the value itself
// stays code. Guarded by schemaRegistryMu so an init-time registration
// never races a lookup.
var (
	schemaRegistryMu sync.RWMutex
	schemaRegistry   = map[string]func() Schema{}
)

// RegisterSchema names a schema so a glimmer file can refer to it by text (a
// RuleEditor's Schema field). fn is called on every lookup and returns a
// fresh Schema, so no caller shares registry state. Call it from an init;
// registering a name twice panics.
//
// **invariant:** a name maps to one function for the life of the process;
// lookups never return the registry's own value.
func RegisterSchema(name string, fn func() Schema) {
	schemaRegistryMu.Lock()
	defer schemaRegistryMu.Unlock()
	if _, dup := schemaRegistry[name]; dup {
		panic("predicate: RegisterSchema: name already registered: " + name)
	}
	schemaRegistry[name] = fn
}

// LookupSchema returns a fresh copy of the named schema; false for an unknown
// or empty name.
func LookupSchema(name string) (Schema, bool) {
	if name == "" {
		return nil, false
	}
	schemaRegistryMu.RLock()
	fn := schemaRegistry[name]
	schemaRegistryMu.RUnlock()
	if fn == nil {
		return nil, false
	}
	return fn(), true
}
