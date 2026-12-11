package dispatch

// GlobalDispatcher returns the package-level singleton for external tests.
func GlobalDispatcher() *Dispatcher { return globalDispatcher }
