package dialogs

import "testing"

// A full-screen dialog with no title and no padding is all content: the body
// starts at the window's edge. With padding it keeps the usual space above.
func TestDialog_FullScreenBodyReachesTheEdges(t *testing.T) {
	d := NewDialog("d")
	d.SetVariant(DialogFullScreen)
	if d.bodyTopPad() == 0 {
		t.Error("a padded full-screen dialog has no space above its body")
	}
	d.Padding = 0
	if got := d.bodyTopPad(); got != 0 {
		t.Errorf("%d px above the body of an unpadded full-screen dialog", got)
	}
	d.SetVariant(DialogCentered)
	if d.bodyTopPad() == 0 {
		t.Error("an unpadded dialog box lost the space above its body")
	}
}
