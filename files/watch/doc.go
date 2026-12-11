// Package watch provides the fsnotify-backed DirWatcher for files:
// live host-disk refresh for FileExplorer and OpenFileDialog.
//
// It is a leaf package: importing it (blank import) registers the real
// watcher with the base files package via files.RegisterWatcherFactory, so
// the base package itself stays free of github.com/fsnotify/fsnotify.
// Consumers that want no fsnotify in their binary (wasm, TinyGo, minimal
// CLIs) simply do not import it: the base package degrades to the no-op
// watcher (loads and manual refresh keep working; only live refresh is
// inert).
//
// Explicit wiring is also supported: call watch.New and pass it to
// files.RegisterWatcherFactory (or files.SetWatcher) instead of the blank
// import.
//
// **invariant:** Stop closes the stop channel before clearing the watcher,
// and the loop goroutine selects on the stop channel first, so a loop
// iteration can never read a nilled-out watcher.
package watch
