package inputs

import (
	"fmt"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// openCost times what a user waits between pressing the trigger and seeing the
// dropdown: building the option rows plus the layout pass that sizes them.
func openCost(n int, withDetail bool) time.Duration {
	opts := make([]string, n)
	for i := range opts {
		opts[i] = fmt.Sprintf("handlerNumber%d(string)", i)
	}
	c := NewComboBox("c", opts)
	c.SetComboVariant(ComboAutocomplete)
	c.GroupBy = func(i int, _ string) string {
		return fmt.Sprintf("Functions — file%d.go", i/12)
	}
	if withDetail {
		// A distinct sentence per row, as a real picker has: identical strings
		// would let one memo entry answer for the whole list and flatter the
		// measurement.
		c.OptionDetail = func(_ int, v string) string {
			return v + " re-runs the active query against the configured server, reconciles the result with any unsaved local edits, and repaints the table without disturbing the scroll position."
		}
	}
	c.Layout(render.Rect{X: 0, Y: 0, W: 420, H: 36})

	start := time.Now()
	c.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: render.Point{X: 5, Y: 5}})
	if !c.Expanded() {
		panic("dropdown did not open")
	}
	// The popup lays out at its own size; that pass is what sizes every row.
	c.content.Layout(render.Rect{X: 0, Y: 36, W: 420, H: 520})
	return time.Since(start)
}

// Opening a dropdown whose rows carry supporting text must stay interactive.
//
// This is the regression for "clicking on the dropdown makes the program hang":
// each row's supporting line wraps, wrapping asked the face for the width of one
// more prefix per rune, and every one of those was a fresh shaping pass — so
// opening a 300-option picker took twenty seconds.
//
// The assertion is a RATIO against the same list without supporting text, not a
// wall-clock budget. Both halves are measured back to back in one process, so a
// loaded machine slows them together and cancels out; an absolute budget instead
// fails whenever the rest of the suite happens to be running beside it. The
// quadratic version measured 300-1000x here, the fixed one around 10x, so the
// threshold sits far from both.
func TestComboBox_OpenWithDetailsStaysInteractive(t *testing.T) {
	const (
		options  = 300
		maxRatio = 40.0
	)
	plain := openCost(options, false)
	detail := openCost(options, true)
	if plain <= 0 {
		t.Skip("timer resolution too coarse to form a ratio")
	}
	if ratio := float64(detail) / float64(plain); ratio > maxRatio {
		t.Errorf("supporting text made opening %.0fx slower (%v vs %v for the same list "+
			"without it), ceiling %.0fx — suspect per-prefix text measurement has come back",
			ratio, detail, plain, maxRatio)
	}
}

func BenchmarkComboBoxOpenWithDetails(b *testing.B) {
	for i := 0; i < b.N; i++ {
		openCost(100, true)
	}
}
