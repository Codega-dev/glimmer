package command_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/command"
)

// withResolver installs r for the duration of the test and clears the
// package-level resolver afterwards, so one test's resolver cannot dispatch
// into the next.
func withResolver(t *testing.T, r command.CommandResolver) {
	t.Helper()
	command.SetCommandResolver(r)
	t.Cleanup(func() { command.SetCommandResolver(nil) })
}

func TestCmd_DispatchesThroughTheInstalledResolver(t *testing.T) {
	ran := map[string]int{}
	withResolver(t, func(id string) func() {
		switch id {
		case "file.open":
			return func() { ran["file.open"]++ }
		case "edit.paste":
			return func() { ran["edit.paste"]++ }
		}
		return nil // the documented contract: nil for an unknown id
	})

	// The closure returned by Cmd looks the id up when it is invoked, not when
	// it is built, so a resolver installed after the closure was created is
	// the one that runs.
	open := command.Cmd("file.open")
	paste := command.Cmd("edit.paste")

	open()
	paste()
	open()

	if ran["file.open"] != 2 || ran["edit.paste"] != 1 {
		t.Errorf("resolver runs: file.open=%d edit.paste=%d, want 2 and 1", ran["file.open"], ran["edit.paste"])
	}
}

func TestCmd_UnknownIdIsANoOp(t *testing.T) {
	ran := 0
	withResolver(t, func(id string) func() {
		if id != "file.open" {
			return nil
		}
		return func() { ran++ }
	})

	// A saved layout can reference a command the host does not have. The
	// wrapper swallows the resolver's nil and does nothing rather than
	// panicking, so a broken link in a saved layout cannot crash the app.
	command.Cmd("file.deleted")()
	command.Cmd("")()
	if ran != 0 {
		t.Errorf("an unknown id ran %d closure(s), want 0", ran)
	}
}

func TestCmd_NilResolverIsANoOp(t *testing.T) {
	// No resolver installed at all — the state an app is in before startup,
	// or after a test clears it. Every id is a no-op, not a panic.
	withResolver(t, nil)
	command.Cmd("file.open")()
	command.Cmd("anything")()
	// Clearing the resolver with nil is the documented way to undo one.
	command.SetCommandResolver(nil)
	command.Cmd("file.open")()
}

func TestCmd_SwappedResolverTakesEffect(t *testing.T) {
	first, second := 0, 0
	withResolver(t, func(id string) func() {
		return func() { first++ }
	})

	run := command.Cmd("file.open")
	run()
	if first != 1 {
		t.Fatalf("first resolver ran %d times, want 1", first)
	}

	// "Subsequent Cmd(id) closures dispatch through the new resolver" — the
	// closure built before the swap follows the swap, because the lookup
	// happens when the closure runs.
	withResolver(t, func(id string) func() {
		return func() { second++ }
	})
	run()
	run()
	if first != 1 {
		t.Errorf("the old resolver ran %d times after the swap, want it to stay at 1", first)
	}
	if second != 2 {
		t.Errorf("the new resolver ran %d times, want 2", second)
	}
}

func TestCmd_ClosureIsSafeToCallRepeatedly(t *testing.T) {
	// One closure, many calls: each call re-resolves, so a resolver that
	// starts answering later begins running through the same closure.
	ran := 0
	withResolver(t, func(id string) func() { return nil })
	run := command.Cmd("file.open")
	run()
	run()
	if ran != 0 {
		t.Errorf("a nil-returning resolver ran %d closure(s), want 0", ran)
	}

	withResolver(t, func(id string) func() { return func() { ran++ } })
	run()
	run()
	if ran != 2 {
		t.Errorf("after the swap: ran %d times, want 2", ran)
	}
}
