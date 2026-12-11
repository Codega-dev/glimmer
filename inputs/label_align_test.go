package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// --- centred-group alignment -------------------------------------------------
//
// A label with a text style (TextAttr / Typography) used to ignore Align and
// Truncate entirely; and a centred label with a leading icon centred only the
// text in the space right of the icon while both icons stayed pinned to the
// edges. These tests pin the new behaviour: styled labels honour Align and
// Truncate, and TextAlignCenter centres the leading icon, the text and the
// trailing icon as one group.

// styledFace returns the TextAttr shape every styled test below uses — the
// same shape the matrix's "attr" mode uses. matrixTheme has no UITextStyles,
// so Typography would resolve to nil there; an explicit TextAttr always takes
// the styled path.
func styledFace() *render.TextAttr {
	return &render.TextAttr{FontSize: 14, Proportional: true}
}

// within1 reports whether a and b differ by at most one pixel (rounding and
// anti-aliased edge coverage).
func within1(a, b int) bool {
	if a > b {
		return a-b <= 1
	}
	return b-a <= 1
}

// TestLabel_StyledTextHonoursCentre: a TextAttr label, text only, painted
// 240x40 with Align = TextAlignCenter has its ink's horizontal centre within
// 1px of 120. The same label left-aligned starts its ink at Padding.Left.
func TestLabel_StyledTextHonoursCentre(t *testing.T) {
	matrixTheme(t)
	centred := NewLabel("c", "Hello")
	centred.SetTextColor(labelInk)
	centred.TextAttr = styledFace()
	centred.Align = TextAlignCenter
	img := paint(centred, 240, 40)
	ink := allInk(img)
	if ink.IsEmpty() {
		t.Fatal("centred styled label painted nothing")
	}
	if got, want := ink.X+ink.W/2, 120; !within1(got, want) {
		t.Errorf("centred styled ink centre x = %d, want within 1px of %d (ink %+v)", got, want, ink)
	}

	left := NewLabel("l", "Hello")
	left.SetTextColor(labelInk)
	left.TextAttr = styledFace()
	left.Align = TextAlignLeft
	limg := paint(left, 240, 40)
	link := allInk(limg)
	if link.IsEmpty() {
		t.Fatal("left-aligned styled label painted nothing")
	}
	padLeft := left.themedStyle().Padding.Left
	if !within1(link.X, padLeft) {
		t.Errorf("left-aligned styled ink starts at x = %d, want Padding.Left %d", link.X, padLeft)
	}
}

// TestLabel_CentreGroupWithLeadingIcon: icon + text, 240x40, Centre — the
// union of the icon rect and the ink of the text is centred within 1px, and
// the text starts at IconRect().Right() + iconGap().
func TestLabel_CentreGroupWithLeadingIcon(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("c", "Hello")
	l.SetTextColor(labelInk)
	l.TextAttr = styledFace()
	l.IconName = "home"
	l.Align = TextAlignCenter
	img := paint(l, 240, 40)
	icon := l.IconRect()
	if icon.IsEmpty() {
		t.Fatal("leading icon resolved to no rect")
	}
	// The icon glyph paints inside its rect; everything right of it is text.
	textInk := inkBox(img, icon.Right(), 240)
	if textInk.IsEmpty() {
		t.Fatal("no text ink right of the leading icon")
	}
	if got, want := textInk.X, icon.Right()+l.iconGap(); !within1(got, want) {
		t.Errorf("text ink starts at x = %d, want IconRect.Right()+iconGap() = %d", got, want)
	}
	groupL, groupR := icon.X, max(icon.Right(), textInk.Right())
	if got, want := (groupL+groupR)/2, 120; !within1(got, want) {
		t.Errorf("icon+text group centre = %d, want within 1px of %d [%d,%d)", got, want, groupL, groupR)
	}
}

// TestLabel_CentreGroupWithBothIcons: icon + text + trailing icon, 280x40,
// Centre — the leading icon, the text ink and EndIconRect form one contiguous
// group (the text→end-icon gap equals endIconGap() within 1px) centred in the
// bounds within 1px; TextRect() lies between the two icon rects.
func TestLabel_CentreGroupWithBothIcons(t *testing.T) {
	matrixTheme(t)
	l := NewLabel("c", "Hello")
	l.SetTextColor(labelInk)
	l.TextAttr = styledFace()
	l.IconName = "home"
	l.EndIconName = "arrow_forward"
	l.Align = TextAlignCenter
	img := paint(l, 280, 40)
	lead, end := l.IconRect(), l.EndIconRect()
	if lead.IsEmpty() || end.IsEmpty() {
		t.Fatalf("icon rects did not resolve: leading %+v, trailing %+v", lead, end)
	}
	textInk := inkBox(img, lead.Right(), end.X)
	if textInk.IsEmpty() {
		t.Fatal("no text ink between the two icons")
	}
	if got, want := end.X-textInk.Right(), l.endIconGap(); !within1(got, want) {
		t.Errorf("text→end-icon gap = %d, want endIconGap() = %d", got, want)
	}
	if got, want := (lead.X+end.Right())/2, 140; !within1(got, want) {
		t.Errorf("icon+text+icon group centre = %d, want within 1px of %d", got, want)
	}
	tr := l.TextRect()
	if tr.X < lead.Right() || tr.Right() > end.X {
		t.Errorf("TextRect %+v is not between the icon rects (leading %+v, trailing %+v)", tr, lead, end)
	}
}

// TestLabel_CentreFullGroupKeepsEndIconAtEdge: the same label at its natural
// width (and at a width too narrow for the text) has centreShift 0, so the
// end icon sits at the right padding edge exactly as before.
func TestLabel_CentreFullGroupKeepsEndIconAtEdge(t *testing.T) {
	matrixTheme(t)
	build := func() *Label {
		l := NewLabel("c", "Hello")
		l.SetTextColor(labelInk)
		l.TextAttr = styledFace()
		l.IconName = "home"
		l.EndIconName = "arrow_forward"
		l.Align = TextAlignCenter
		return l
	}
	nat := build().Measure(render.Constraints{})
	for _, w := range []int{nat.W, nat.W / 2} {
		l := build()
		l.Layout(render.Rect{W: w, H: nat.H})
		if got := l.centreShift(l.themedStyle()); got != 0 {
			t.Errorf("width %d: centreShift = %d, want 0 (group does not fit)", w, got)
		}
		end := l.EndIconRect()
		wantX := w - l.themedStyle().Padding.Right - end.W
		if end.X != wantX {
			t.Errorf("width %d: end icon x = %d, want right-edge %d", w, end.X, wantX)
		}
	}
}

// TestLabel_StyledEllipsisFitsAndShowsTooltip: a TextAttr label with
// TruncateEllipsis and long text in 80px drops with an ellipsis, shows the
// full string on hover, and paints nothing past the right padding edge. A
// short text in 240px drops nothing and creates no tip.
func TestLabel_StyledEllipsisFitsAndShowsTooltip(t *testing.T) {
	matrixTheme(t)
	const full = "a styled caption long enough to overflow eighty pixels"
	l := NewLabel("l", full)
	l.SetTextColor(labelInk)
	l.TextAttr = styledFace()
	l.Truncate = TruncateEllipsis
	img := paint(l, 80, 30)
	if !l.overflow.droppedNow() {
		t.Fatal("narrow styled ellipsis label dropped nothing; want dropped text")
	}
	if tip := l.overflow.tip; tip == nil || tip.Text != full {
		t.Fatalf("tooltip = %v, want one carrying the full string", l.overflow.tip)
	}
	padRight := l.themedStyle().Padding.Right
	if intruder := inkBox(img, 80-padRight, 80); !intruder.IsEmpty() {
		t.Errorf("styled text painted %+v past the right padding edge", intruder)
	}

	short := NewLabel("s", "Hi")
	short.SetTextColor(labelInk)
	short.TextAttr = styledFace()
	short.Truncate = TruncateEllipsis
	paint(short, 240, 30)
	if short.overflow.droppedNow() {
		t.Errorf("fitting styled label reports dropped text")
	}
	if short.overflow.tip != nil {
		t.Errorf("fitting styled label created a tooltip; want none")
	}
}
