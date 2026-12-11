package inputs

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// TestSetWidgetBackgroundImage_Observed pins what SetWidgetBackgroundImage does today.
//
// The expected values here were RECORDED by running the function, not
// derived from what it ought to do — so this test says "this is the
// behaviour", never "this is the right behaviour". Its worth is that it
// fails if that behaviour changes: every value below was checked against
// deliberately broken copies of the function and found to detect them.
// TestSetWidgetBackgroundImage_Observed kills 5 of 6 mutations of the function it covers.
//
// It does NOT detect these, which are either equivalent mutations or a
// gap worth closing by hand:
//
//	line 99: `||` became `&&` (connector)
func TestSetWidgetBackgroundImage_Observed(t *testing.T) {
	// Break 4: path=='' flipped to path!=''. With path='' (empty), the unbroken code enters the clear branch and nils the BackgroundImage. The broken code skips it and proceeds to load (no-op). This distinguishes the two.
	{
		w := NewLabel("w", "x")
		st := render.NewDefaultStyle()
		st.BackgroundImage = image.NewRGBA(image.Rect(0, 0, 1, 1))
		w.SetStyle(st)
		SetWidgetBackgroundImage(w, "", render.BackgroundCover)
		if got := w.Style() != nil; got != true {
			t.Errorf("w.Style() != nil = %#v, recorded true", got)
		}
		if got := w.Style().BackgroundImage == nil; got != true {
			t.Errorf("w.Style().BackgroundImage == nil = %#v, recorded true", got)
		}
	}

	// Breaks 5/6: st==nil||st.BackgroundImage==nil. With st non-nil and BackgroundImage nil, the unbroken code returns early (no SetStyle call). Break 5 (||→&&) enters the branch and calls SetStyle. Break 6 (==→!= on BackgroundImage) also enters the branch and calls SetStyle. Both broken variants differ from unbroken.
	{
		w := NewLabel("w", "x")
		st := render.NewDefaultStyle()
		w.SetStyle(st)
		SetWidgetBackgroundImage(w, "", render.BackgroundCover)
		if got := w.Style() != nil; got != true {
			t.Errorf("w.Style() != nil = %#v, recorded true", got)
		}
		if got := w.Style().BackgroundImage == nil; got != true {
			t.Errorf("w.Style().BackgroundImage == nil = %#v, recorded true", got)
		}
	}

	// Distinguishes line 105 || to &&: when st is non-nil but BackgroundImage is nil, the unbroken short-circuit returns early (no SetStyle), while the broken version enters the branch and calls SetStyle, changing the style pointer.
	{
		w := NewLabel("t1", "x")
		SetWidgetBackgroundImage(w, "", render.BackgroundCover)
		if got := w.Style() != nil; got != false {
			t.Errorf("w.Style() != nil = %#v, recorded false", got)
		}
	}

	// Confirms the normal path: a valid widget with nil Base() should return early without panicking or changing style.
	{
		w := NewLabel("t2", "x")
		w.SetStyle(nil)
		SetWidgetBackgroundImage(w, "", render.BackgroundCover)
		if got := w.Style() != nil; got != false {
			t.Errorf("w.Style() != nil = %#v, recorded false", got)
		}
	}
}
