package theme

import (
	"runtime"
	"testing"
	"time"
	"weak"
)

func TestThemeHookCancelAfterCompaction(t *testing.T) {
	saved := themeChangeHooks
	t.Cleanup(func() { themeChangeHooks = saved })
	themeChangeHooks = nil

	var a, b, c int
	cancelA := SubscribeThemeChange(func() { a++ })
	cancelB := SubscribeThemeChange(func() { b++ })
	cancelC := SubscribeThemeChange(func() { c++ })

	cancelA()
	SetTheme(&Theme{})
	cancelC()
	SetTheme(&Theme{})

	if a != 0 {
		t.Fatalf("cancelled hook A ran %d times, want 0", a)
	}
	if b != 2 {
		t.Fatalf("hook B ran %d times, want 2", b)
	}
	if c != 1 {
		t.Fatalf("hook C ran %d times, want 1", c)
	}

	cancelB()
	SetTheme(&Theme{})
	if a != 0 || b != 2 || c != 1 {
		t.Fatalf("after cancelling B hooks ran %d/%d/%d times, want 0/2/1", a, b, c)
	}
	if got := LiveThemeChangeHooks(); got != 0 {
		t.Fatalf("LiveThemeChangeHooks() = %d after cancelling every hook, want 0", got)
	}

	t.Run("calling one cancel twice leaves a newer subscription alive", func(t *testing.T) {
		var first, newer int
		cancelFirst := SubscribeThemeChange(func() { first++ })
		cancelFirst()
		cancelNewer := SubscribeThemeChange(func() { newer++ })

		SetTheme(&Theme{})
		cancelFirst()
		SetTheme(&Theme{})

		if first != 0 {
			t.Fatalf("first hook ran %d times, want 0", first)
		}
		if newer != 2 {
			t.Fatalf("newer hook ran %d times, want 2", newer)
		}

		cancelNewer()
		SetTheme(&Theme{})
		if newer != 2 {
			t.Fatalf("newer hook ran %d times after cancel, want 2", newer)
		}
		if got := LiveThemeChangeHooks(); got != 0 {
			t.Fatalf("LiveThemeChangeHooks() = %d after cancelling every hook, want 0", got)
		}
	})
}

type themeHookPayload struct {
	buf [1024]byte
}

// subscribeThemeChangeCapturingPayload subscribes a callback that captures a
// heap object and returns a weak pointer to that object. Only the callback
// holds the object once this helper returns.
//
//go:noinline
func subscribeThemeChangeCapturingPayload() (weak.Pointer[themeHookPayload], func()) {
	obj := &themeHookPayload{}
	wp := weak.Make(obj)
	cancel := SubscribeThemeChange(func() { runtime.KeepAlive(obj) })
	return wp, cancel
}

func TestThemeHookCancelReleasesCallback(t *testing.T) {
	saved := themeChangeHooks
	t.Cleanup(func() { themeChangeHooks = saved })

	wp, cancel := subscribeThemeChangeCapturingPayload()
	cancel()

	deadline := time.Now().Add(2 * time.Second)
	for wp.Value() != nil && time.Now().Before(deadline) {
		runtime.GC()
		time.Sleep(10 * time.Millisecond)
	}
	if wp.Value() != nil {
		t.Fatal("object captured by a cancelled theme-change callback was not collected; cancel did not release the callback")
	}
}
