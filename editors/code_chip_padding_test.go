package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// installFixedSpace stages SpacingBase 4 so the chip inset is a known 4px.
func installFixedSpace(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// The chip's fill extends one inset past its glyphs on both sides, so every
// boundary rune — space or punctuation — is widened to hold the margin.
// `"hi"` keeps its quotes clear of the chip fill.
func TestReserveInlineCodeChipPaddingWrapsPunctuation(t *testing.T) {
	installFixedSpace(t)
	runes := []rune(`say "hi" ok`)
	widths := make([]int, len(runes))
	for i := range widths {
		widths[i] = 10
	}
	// Leaves: `say "` | `hi` (code) | `" ok`.
	reserveInlineCodeChipPadding(runes, widths, []int{0, 5, 7}, []bool{false, true, false})

	if widths[4] != 14 {
		t.Errorf("entering boundary width = %d, want 10+4 so the chip clears the quote", widths[4])
	}
	if widths[7] != 14 {
		t.Errorf("leaving boundary width = %d, want 10+4 so the chip clears the quote", widths[7])
	}
	for i, w := range widths {
		if i == 4 || i == 7 {
			continue
		}
		if w != 10 {
			t.Errorf("widths[%d] = %d, want untouched 10", i, w)
		}
	}
}

// Space boundaries keep working: the widened space holds both the visible
// gap and the chip margin.
func TestReserveInlineCodeChipPaddingKeepsSpaces(t *testing.T) {
	installFixedSpace(t)
	runes := []rune(`a bc d`)
	widths := make([]int, len(runes))
	for i := range widths {
		widths[i] = 10
	}
	// Leaves: `a ` | `bc` (code) | ` d`.
	reserveInlineCodeChipPadding(runes, widths, []int{0, 2, 4}, []bool{false, true, false})

	if widths[1] != 14 {
		t.Errorf("entering space width = %d, want 10+4", widths[1])
	}
	if widths[4] != 14 {
		t.Errorf("leaving space width = %d, want 10+4", widths[4])
	}
}

// A chip at a line edge has no neighbour to widen and keeps butting into
// the padding, where there is nothing to overlap.
func TestReserveInlineCodeChipPaddingIgnoresEdges(t *testing.T) {
	installFixedSpace(t)
	runes := []rune(`hi x`)
	widths := make([]int, len(runes))
	for i := range widths {
		widths[i] = 10
	}
	// Leaves: `hi` (code) | ` x`.
	reserveInlineCodeChipPadding(runes, widths, []int{0, 2}, []bool{true, false})

	if widths[2] != 14 {
		t.Errorf("leaving space width = %d, want 10+4", widths[2])
	}
	for _, i := range []int{0, 1, 3} {
		if widths[i] != 10 {
			t.Errorf("widths[%d] = %d, want untouched 10", i, widths[i])
		}
	}
}
