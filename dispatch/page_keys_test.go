package dispatch

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
)

func TestPageKeysRepeatable(t *testing.T) {
	for _, k := range []core.Key{core.KeyPageUp, core.KeyPageDown} {
		found := false
		for _, rk := range repeatableKeys {
			if rk == k {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("%v missing from repeatableKeys", k)
		}
	}
}

func TestHeldPageDownRepeats(t *testing.T) {
	d, root, in, log := newBrowserKeyHarness(t)
	in.SetKey(core.KeyPageDown, true)
	for i := 0; i < 40; i++ {
		runInputFrame(d, in, root)
	}
	downs := log.downsFor(core.KeyPageDown)
	if len(downs) == 0 {
		t.Fatal("held KeyPageDown delivered no key-down events")
	}
	if downs[0].repeat {
		t.Error("first KeyPageDown key-down should not be marked Repeat")
	}
	if got := countRepeats(downs); got == 0 {
		t.Fatal("KeyPageDown held 40 frames should deliver at least one Repeat key-down")
	}
}
