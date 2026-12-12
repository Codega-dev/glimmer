package clock

import (
	"sync"
	"testing"
	"time"
)

func TestNowDefaultsToWallClock(t *testing.T) {
	before := time.Now()
	n := Now()
	after := time.Now()
	if n.Before(before) || n.After(after) {
		t.Fatalf("Now() = %v, want within [%v, %v]", n, before, after)
	}
}

func TestSetPinsAndRestores(t *testing.T) {
	t0 := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	restore := Set(Fixed(t0))
	if got := Now(); !got.Equal(t0) {
		t.Fatalf("Now() with pinned clock = %v, want %v", got, t0)
	}
	restore()
	if got := Now(); got.Sub(time.Now()) > time.Second || time.Now().Sub(got) > time.Second {
		t.Fatalf("Now() after restore = %v, want within a second of time.Now()", got)
	}
}

func TestNestedSetRestoresInOrder(t *testing.T) {
	t0 := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	t1 := time.Date(2026, time.June, 1, 9, 0, 0, 0, time.UTC)
	restoreOuter := Set(Fixed(t0))
	restoreInner := Set(Fixed(t1))
	if got := Now(); !got.Equal(t1) {
		t.Fatalf("Now() with inner clock = %v, want %v", got, t1)
	}
	restoreInner()
	if got := Now(); !got.Equal(t0) {
		t.Fatalf("Now() after inner restore = %v, want %v", got, t0)
	}
	restoreOuter()
	before := time.Now().Add(-time.Second)
	if got := Now(); got.Before(before) {
		t.Fatalf("Now() after outer restore = %v, want wall clock", got)
	}
}

func TestSetNilMeansWallClock(t *testing.T) {
	t0 := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	restore := Set(Fixed(t0))
	restoreNil := Set(nil)
	before := time.Now()
	n := Now()
	after := time.Now()
	if n.Before(before) || n.After(after) {
		t.Fatalf("Now() with nil clock = %v, want within [%v, %v]", n, before, after)
	}
	restoreNil()
	if got := Now(); !got.Equal(t0) {
		t.Fatalf("Now() after nil-clock restore = %v, want %v", got, t0)
	}
	restore()
}

func TestNowConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				_ = Now()
			}
		}()
	}
	t0 := time.Date(2026, time.May, 28, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 100; i++ {
		restore := Set(Fixed(t0))
		_ = Now()
		restore()
	}
	wg.Wait()
}
