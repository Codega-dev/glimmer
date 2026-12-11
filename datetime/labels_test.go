package datetime

import (
	"fmt"
	"testing"
)

func TestSmallIntMatchesItoa(t *testing.T) {
	for _, n := range []int{-1, 0, 7, 31, 99, 100, 2026} {

		if got := smallInt(n); got != fmt.Sprint(n) {
			t.Errorf("smallInt(%d) = %q", n, got)
		}
	}
}
