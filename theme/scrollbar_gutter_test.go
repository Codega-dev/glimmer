package theme

import "testing"

// TestScrollbarGutter pins the scrollbar reservation: a bar of thickness barW
// claims barW plus one tight gap (Space(GapUnitTight)) out of the content
// beside it, so content never touches the bar. The gap scales with SpacingBase
// like every other role; the bar thickness is the caller's.
func TestScrollbarGutter(t *testing.T) {
	tk := Tokens{SpacingBase: 4}
	if got, want := tk.ScrollbarGutter(8), 12; got != want {
		t.Errorf("ScrollbarGutter(8) at base 4 = %d, want %d (8 + Space(GapUnitTight))", got, want)
	}
	if got, want := tk.ScrollbarGutter(4), 8; got != want {
		t.Errorf("ScrollbarGutter(4) at base 4 = %d, want %d", got, want)
	}
	// The gap is a role multiple: it retunes with SpacingBase.
	big := Tokens{SpacingBase: 5}
	if got, want := big.ScrollbarGutter(10), 15; got != want {
		t.Errorf("ScrollbarGutter(10) at base 5 = %d, want %d (10 + 5)", got, want)
	}
	// A zero token set still resolves the grid's default base of 4.
	if got, want := (Tokens{}).ScrollbarGutter(8), 12; got != want {
		t.Errorf("ScrollbarGutter(8) on Tokens{} = %d, want %d", got, want)
	}
}
