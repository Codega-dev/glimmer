package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/print"
)

func TestSpecs(t *testing.T) {
	a4 := print.A4()
	if a4.PageW != 794 || a4.PageH != 1123 {
		t.Errorf("A4 = %dx%d, want 794x1123", a4.PageW, a4.PageH)
	}
	if a4.DPI != 96 {
		t.Errorf("A4 DPI = %d, want 96", a4.DPI)
	}
	if a4.ContentW() != 794-96 || a4.ContentH() != 1123-96 {
		t.Errorf("A4 content = %dx%d, want 698x1027", a4.ContentW(), a4.ContentH())
	}
	lt := print.Letter()
	if lt.PageW != 816 || lt.PageH != 1056 {
		t.Errorf("Letter = %dx%d, want 816x1056", lt.PageW, lt.PageH)
	}
	zero := print.PageSpec{}
	if zero.ContentW() != 0 || zero.ContentH() != 0 {
		t.Errorf("zero spec content = %dx%d, want 0x0 (clamped)", zero.ContentW(), zero.ContentH())
	}
}
