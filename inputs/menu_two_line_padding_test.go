package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/menus"
	"github.com/ricochet2200/glimmer/render"
)

// TestMenuTwoLineRowPaddingMatchesOneLine: a two-line menu row has the
// same top and bottom padding as a one-line row of the same Size. The
// one-line row is one text line plus rowPadPx; the two-line row is its
// own content height plus the same rowPadPx, so the top/bottom padding
// around its first and last lines equals the one-line row's padding.
func TestMenuTwoLineRowPaddingMatchesOneLine(t *testing.T) {
	m := openTwoLineMenu(t, []menus.MenuItem{
		{Label: "Plain", OnClick: func() {}},
		{Label: "Ada Lovelace", Detail: "ada@example.com", Initials: "AL", OnClick: func() {}},
	})
	l := m.content.list
	oneH := l.rowHOf(0)
	if want := l.textLineH() + l.rowPadPx(); oneH != want {
		t.Fatalf("one-line row height = %d, want text line + row pad = %d", oneH, want)
	}
	twoH := l.rowHOf(1)
	if twoH <= oneH {
		t.Fatalf("two-line row %d not taller than one-line row %d", twoH, oneH)
	}
	// The two-line row's content measured at its column width, plus the
	// same total pad the one-line row carries, is its height.
	node := l.VisibleNodes()[1]
	cell := l.cellFor(node, 0)
	widths := l.columnWidths()
	pad := l.cellPad()
	innerW := widths[0] - 2*pad
	contentH := cell.Measure(render.Constraints{MaxW: innerW, MaxH: 4096}).H
	if got := twoH - contentH; got != l.rowPadPx() {
		t.Fatalf("two-line row padding = %d, want same as one-line row pad %d (height %d, content %d)", got, l.rowPadPx(), twoH, contentH)
	}
}
