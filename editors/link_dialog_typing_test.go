package editors

import (
	"slices"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// linkDialogAtCaret opens the link dialog on a live dispatcher with the caret at
// offset 1 of src's first text, so in a link that starts it, and Link to focused.
func linkDialogAtCaret(t *testing.T, src string) (*dispatch.Dispatcher, core.Widget, *Editor, *LinkDialog) {
	t.Helper()
	d, root, _, e := toolbarOverEditor(t, src)
	p := Position{NodeID: LeavesInOrder(e.Doc)[0].NodeID(), Offset: 1}
	e.Selection = Range{Anchor: p, Focus: p}
	return d, root, e, openLinkDialog(t, e)
}

// clickButton presses b where it is laid out.
func clickButton(d *dispatch.Dispatcher, root core.Widget, b *inputs.Button) {
	r := b.Bounds()
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0, time.Now())
}

// The open suggestion list leaves the buttons in reach: it used to cover them, so
// an address that matches a suggestion could not be applied without one more click.
func TestLinkDialogListLeavesTheButtonsFree(t *testing.T) {
	d, _, _, dlg := linkDialogAtCaret(t, "xy")
	typeFocused(d, "/")
	if !dlg.target.Expanded() {
		t.Fatal("setup: the list should be open")
	}
	list := dlg.target.Popup().Base().Bounds()
	if apply := dlg.apply.Bounds(); apply.IsEmpty() || list.Bottom() > apply.Y {
		t.Errorf("the list at %v reaches the buttons at %v", list, apply)
	}
}

// An address that is no suggestion is applied by typing it and pressing Apply.
// Apply used to wait for Enter or for an open list to be dismissed, and an
// address nothing suggests has no list.
func TestLinkDialogAppliesATypedAddress(t *testing.T) {
	for _, tc := range []struct{ name, src, typed, want string }{
		{"no suggestion matches", "xy", "https://example.com", "x<https://example.com>y"},
		{"the list is open", "xy", "/a", "x[/a](/a)y"},
		{"spaces around it", "xy", " /c ", "x[/c](/c)y"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d, root, e, dlg := linkDialogAtCaret(t, tc.src)
			typeFocused(d, tc.typed)
			if !dlg.apply.Enabled {
				t.Fatal("Apply is disabled with an address typed")
			}
			clickButton(d, root, dlg.apply)
			if got := e.Source(); got != tc.want {
				t.Errorf("Source = %q, want %q", got, tc.want)
			}
			if dlg.IsOpen() {
				t.Error("the dialog is still open")
			}
		})
	}
}

// Apply follows the text back: spaces are no address, and Escape on the open
// list takes the typed text away.
func TestLinkDialogApplyNeedsAnAddress(t *testing.T) {
	d, root, _, dlg := linkDialogAtCaret(t, "xy")
	typeFocused(d, "  ")
	if dlg.apply.Enabled {
		t.Error("Apply is enabled with only spaces typed")
	}
	dlg.target.Trigger().SetText("")
	typeFocused(d, "/a")
	if !dlg.apply.Enabled || !dlg.target.Expanded() {
		t.Fatalf("setup: Apply enabled %v, list open %v", dlg.apply.Enabled, dlg.target.Expanded())
	}
	d.SimulateKeyDown(root, core.KeyEscape, 0)
	if got := dlg.target.Trigger().Text(); got != "" || dlg.apply.Enabled || !dlg.IsOpen() {
		t.Errorf("after Escape on the list: text %q, Apply enabled %v, dialog open %v", got, dlg.apply.Enabled, dlg.IsOpen())
	}
}

// Emptying the field of an existing link and applying removes the link.
func TestLinkDialogEmptiedAddressRemovesTheLink(t *testing.T) {
	d, root, e, dlg := linkDialogAtCaret(t, "[ab](u)")
	dlg.target.Trigger().SetText("")
	if !dlg.apply.Enabled {
		t.Fatal("Apply is disabled for an emptied link")
	}
	clickButton(d, root, dlg.apply)
	if got := e.Source(); got != "ab" || dlg.IsOpen() {
		t.Errorf("Source = %q, dialog open %v; want the link gone and the dialog closed", got, dlg.IsOpen())
	}
}

// A suggestion picked with the keys is applied; the first Down goes to the first.
func TestLinkDialogAppliesAPick(t *testing.T) {
	d, root, e, dlg := linkDialogAtCaret(t, "xy")
	typeFocused(d, "/")
	d.SimulateKeyDown(root, core.KeyArrowDown, 0)
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if got := dlg.target.Trigger().Text(); got != "/a/" || !dlg.IsOpen() {
		t.Fatalf("Link to = %q, dialog open %v; want the first suggestion and the dialog open", got, dlg.IsOpen())
	}
	clickButton(d, root, dlg.apply)
	if got, want := e.Source(), "x[/a/](/a/)y"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

// askedLinks is a link source that records the targets it is asked to check.
type askedLinks struct {
	fakeLinks
	asked []string
}

func (a *askedLinks) CheckLink(target string) string {
	a.asked = append(a.asked, target)
	return "No page at " + target
}

// The notice speaks of the address as typed, asked about once a key, and a
// dialog that was cancelled asks no more.
func TestLinkDialogNoticeFollowsTyping(t *testing.T) {
	d, root, _, e := toolbarOverEditor(t, "[ab](u)")
	links := &askedLinks{}
	e.Flavor = MarkdownFlavor{Links: links}
	caretInLink(t, e)
	dlg := openLinkDialog(t, e)
	typeFocused(d, "/x")
	if want := []string{"u", "/", "/x"}; !slices.Equal(links.asked, want) {
		t.Errorf("asked about %q, want %q", links.asked, want)
	}
	if got := dlg.notice.BodyText(); !dlg.notice.IsVisible() || got != "No page at /x" {
		t.Errorf("notice = %q, visible %v", got, dlg.notice.IsVisible())
	}
	d.SimulateKeyDown(root, core.KeyEscape, 0)
	if dlg.IsOpen() || len(links.asked) != 3 {
		t.Errorf("after Escape: dialog open %v, asked about %q", dlg.IsOpen(), links.asked)
	}
}

// Enter in the address applies what was typed, also under an open list whose
// first match the combo highlights: it used to take that match instead.
func TestLinkDialogEnterAppliesTheTypedAddress(t *testing.T) {
	for _, tc := range []struct{ typed, want string }{
		{"https://example.com", "x<https://example.com>y"},
		{"/a", "x[/a](/a)y"},
	} {
		d, root, e, dlg := linkDialogAtCaret(t, "xy")
		typeFocused(d, tc.typed)
		d.SimulateKeyDown(root, core.KeyEnter, 0)
		if got := e.Source(); got != tc.want || dlg.IsOpen() {
			t.Errorf("%s: Source = %q, dialog open %v; want %q and closed", tc.typed, got, dlg.IsOpen(), tc.want)
		}
		if dlg.target.Expanded() {
			t.Errorf("%s: the list outlived the dialog", tc.typed)
		}
	}
}

// Enter picks the suggestion the arrow keys went to, then applies it; typing
// after the arrows is typing again.
func TestLinkDialogEnterAfterTheArrows(t *testing.T) {
	d, root, e, dlg := linkDialogAtCaret(t, "xy")
	typeFocused(d, "/")
	d.SimulateKeyDown(root, core.KeyArrowDown, 0)
	d.SimulateKeyDown(root, core.KeyArrowDown, 0)
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if got := dlg.address(); got != "/b/" || !dlg.IsOpen() {
		t.Fatalf("Link to = %q, dialog open %v; want the second suggestion and the dialog open", got, dlg.IsOpen())
	}
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if got, want := e.Source(), "x[/b/](/b/)y"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}

	d, root, e, _ = linkDialogAtCaret(t, "xy")
	typeFocused(d, "/")
	d.SimulateKeyDown(root, core.KeyArrowDown, 0)
	typeFocused(d, "b")
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if got, want := e.Source(), "x[/b](/b)y"; got != want {
		t.Errorf("typed after the arrows: Source = %q, want %q", got, want)
	}
}

// Enter does nothing while Apply is disabled, and applies from Text as well.
func TestLinkDialogEnterIsApply(t *testing.T) {
	d, root, e, dlg := linkDialogAtCaret(t, "xy")
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if !dlg.IsOpen() || dlg.address() != "" {
		t.Errorf("Enter without an address: dialog open %v, Link to %q", dlg.IsOpen(), dlg.address())
	}
	typeFocused(d, "/c")
	d.SetFocus(dlg.text)
	typeFocused(d, "C")
	d.SimulateKeyDown(root, core.KeyEnter, 0)
	if got, want := e.Source(), "x[C](/c)y"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}
