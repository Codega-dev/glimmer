package mainwindow

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
)

func newToastMainWindow(t *testing.T, w, h int) (*MainWindow, *core.BaseWidget, *inputs.NotificationList, *int) {
	t.Helper()
	prev := dispatch.ActiveDispatcher()
	root := core.NewBaseWidget("root")
	page := core.NewBaseWidget("page")
	page.SetBounds(render.Rect{W: w, H: h})
	pageClicks := 0
	page.OnClick = func(*core.MouseEvent) { pageClicks++ }
	root.AddChild(page)

	nl := inputs.NewNotificationList("toasts")
	nl.AutoHideDuration = 10
	nl.SetLayout(inputs.NotificationListLayoutToasts)
	root.AddChild(nl)

	root.SetBounds(render.Rect{W: w, H: h})
	m := NewMainWindow(root)
	t.Cleanup(func() {
		m.Close()
		dispatch.SetActiveDispatcher(prev)
	})
	return m, root, nl, &pageClicks
}

func toastHost(t *testing.T, nl *inputs.NotificationList) *inputs.Container {
	t.Helper()
	host, _ := core.FindByID(nl, nl.ID()+".stack").(*inputs.Container)
	if host == nil {
		t.Fatal("toast stack host not found")
	}
	return host
}

func toastNoticesOf(t *testing.T, nl *inputs.NotificationList) []*inputs.Notice {
	t.Helper()
	var out []*inputs.Notice
	for _, ch := range toastHost(t, nl).Children() {
		if n, ok := ch.(*inputs.Notice); ok {
			out = append(out, n)
		}
	}
	return out
}

func walkToastButtons(w core.Widget, out *[]*inputs.Button) {
	if b, ok := w.(*inputs.Button); ok {
		*out = append(*out, b)
	}
	for _, ch := range w.Children() {
		walkToastButtons(ch, out)
	}
}

func toastButtonByText(t *testing.T, nl *inputs.NotificationList, text string) *inputs.Button {
	t.Helper()
	var all []*inputs.Button
	walkToastButtons(toastHost(t, nl), &all)
	for _, b := range all {
		if b.Text == text {
			return b
		}
	}
	t.Fatalf("no toast button labelled %q", text)
	return nil
}

func toastButtonByID(t *testing.T, w core.Widget, suffix string) *inputs.Button {
	t.Helper()
	var all []*inputs.Button
	walkToastButtons(w, &all)
	for _, b := range all {
		if strings.HasSuffix(b.ID(), suffix) {
			return b
		}
	}
	t.Fatalf("no button with id suffix %q under %s", suffix, w.ID())
	return nil
}

func drawToastOverlay(nl *inputs.NotificationList, w, h int) {
	nl.DrawOverlay(canvas.NewCPUSurface(w, h))
}

func clickScreenPoint(t *testing.T, m *MainWindow, root core.Widget, r render.Rect) {
	t.Helper()
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	pt := render.ScreenPoint{X: cx, Y: cy}
	m.Dispatcher().SimulateClick(root, core.MouseButtonLeft, pt, 0, time.Now())
}

func TestToastInput_CloseButtonTakesClickAndPageUnderneathDoesNot(t *testing.T) {
	m, root, nl, pageClicks := newToastMainWindow(t, 400, 300)
	var closed int
	nl.SubscribeClosed(func() { closed++ })
	nl.ShowError("boom")
	drawToastOverlay(nl, 400, 300)

	notices := toastNoticesOf(t, nl)
	if len(notices) != 1 {
		t.Fatalf("shown toasts = %d, want 1", len(notices))
	}
	closeBtn := toastButtonByID(t, notices[0], ".close")
	clickScreenPoint(t, m, root, closeBtn.Bounds())

	if got := len(toastNoticesOf(t, nl)); got != 0 {
		t.Errorf("toasts after clicking close = %d, want 0", got)
	}
	if closed != 1 {
		t.Errorf("Closed after close click = %d, want 1", closed)
	}
	if *pageClicks != 0 {
		t.Errorf("page button underneath got %d clicks, want 0", *pageClicks)
	}
}

func TestToastInput_FooterMoreShowLessCloseAll(t *testing.T) {
	m, root, nl, _ := newToastMainWindow(t, 400, 360)
	nl.MaxVisible = 3
	var closed int
	nl.SubscribeClosed(func() { closed++ })
	for i := 1; i <= 5; i++ {
		nl.Put(fmt.Sprintf("p%d", i), inputs.NoticeData{
			Body:       fmt.Sprintf("message %d", i),
			Persistent: true,
		})
	}
	drawToastOverlay(nl, 400, 360)
	more := toastButtonByText(t, nl, "+2 more")
	clickScreenPoint(t, m, root, more.Bounds())

	if !nl.Expanded {
		t.Fatal("clicking '+2 more' did not expand")
	}
	drawToastOverlay(nl, 400, 360)
	if got := len(toastNoticesOf(t, nl)); got != 5 {
		t.Fatalf("expanded toasts = %d, want 5", got)
	}
	showLess := toastButtonByText(t, nl, "Show less")
	clickScreenPoint(t, m, root, showLess.Bounds())
	if nl.Expanded {
		t.Fatal("clicking 'Show less' did not collapse")
	}
	drawToastOverlay(nl, 400, 360)
	if got := len(toastNoticesOf(t, nl)); got != 3 {
		t.Fatalf("collapsed toasts = %d, want 3", got)
	}
	more = toastButtonByText(t, nl, "+2 more")
	clickScreenPoint(t, m, root, more.Bounds())
	drawToastOverlay(nl, 400, 360)
	closeAll := toastButtonByText(t, nl, "Close all")
	clickScreenPoint(t, m, root, closeAll.Bounds())

	if got := len(toastNoticesOf(t, nl)); got != 0 {
		t.Errorf("toasts after Close all = %d, want 0", got)
	}
	if closed != 5 {
		t.Errorf("Closed after Close all = %d, want 5", closed)
	}
}

func TestToastInput_TimedToastExpiresOnExactUpdateRootCountAndHoverPauses(t *testing.T) {
	m, _, nl, _ := newToastMainWindow(t, 400, 300)
	si := dispatch.NewScriptInput()
	si.MoveTo(-100, -100)
	prevInput := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevInput) })

	nl.AutoHideDuration = 3
	nl.Post(inputs.NoticeData{Body: "timed", Dismissible: true})
	drawToastOverlay(nl, 400, 300)
	if got := len(toastNoticesOf(t, nl)); got != 1 {
		t.Fatalf("toast after Post = %d, want 1", got)
	}
	for i := 0; i < nl.AutoHideDuration-1; i++ {
		m.UpdateRoot()
	}
	if got := len(toastNoticesOf(t, nl)); got != 1 {
		t.Fatalf("toast gone before AutoHideDuration UpdateRoot calls: %d", got)
	}
	m.UpdateRoot()
	if got := len(toastNoticesOf(t, nl)); got != 0 {
		t.Fatalf("toast still shown after %d UpdateRoot calls", nl.AutoHideDuration)
	}

	// Hovering the toast through the dispatcher pauses the countdown.
	nl.Post(inputs.NoticeData{Body: "hover-me", Dismissible: true})
	drawToastOverlay(nl, 400, 300)
	notices := toastNoticesOf(t, nl)
	if len(notices) != 1 {
		t.Fatalf("hover toast = %d, want 1", len(notices))
	}
	r := notices[0].Bounds()
	si.MoveTo(r.X+r.W/2, r.Y+r.H/2)
	for i := 0; i < 5; i++ {
		m.UpdateRoot()
	}
	if got := len(toastNoticesOf(t, nl)); got != 1 {
		t.Fatalf("hovered toast expired after %d UpdateRoot calls", 5)
	}
	si.MoveTo(-100, -100)
	for i := 0; i < nl.AutoHideDuration-1; i++ {
		m.UpdateRoot()
	}
	if got := len(toastNoticesOf(t, nl)); got != 1 {
		t.Fatalf("toast expired before AutoHideDuration unpaused UpdateRoot calls: %d", got)
	}
	m.UpdateRoot()
	if got := len(toastNoticesOf(t, nl)); got != 0 {
		t.Fatalf("toast still shown after hover ended and %d UpdateRoot calls", nl.AutoHideDuration)
	}
}

func TestToastInput_HiddenPutPaintsNothingTakesNoClickAndShowRevealsIt(t *testing.T) {
	m, root, nl, pageClicks := newToastMainWindow(t, 400, 300)
	nl.Hide()
	nl.Put("k", inputs.NoticeData{Body: "hidden", Dismissible: true})

	// Learn the toast's screen rect, then hide it again.
	nl.Show()
	drawToastOverlay(nl, 400, 300)
	notices := toastNoticesOf(t, nl)
	if len(notices) != 1 {
		t.Fatalf("toast after Show = %d, want 1", len(notices))
	}
	toastRect := notices[0].Bounds()
	nl.Hide()

	page := color.RGBA{R: 0x40, G: 0x50, B: 0x60, A: 0xff}
	s := canvas.NewCPUSurface(400, 300)
	s.FillRect(image.Rect(0, 0, 400, 300), page)
	m.DrawSurface(s)
	img := s.Image()
	ib := img.Bounds()
	for y := ib.Min.Y; y < ib.Max.Y; y++ {
		for x := ib.Min.X; x < ib.Max.X; x++ {
			if c := img.RGBAAt(x, y); c != page {
				t.Fatalf("hidden toast painted pixel (%d,%d) = %v, want page %v", x, y, c, page)
			}
		}
	}

	cx, cy := toastRect.X+toastRect.W/2, toastRect.Y+toastRect.H/2
	m.Dispatcher().SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: cx, Y: cy}, 0, time.Now())
	if *pageClicks != 1 {
		t.Fatalf("hidden toast click reached page %d times, want 1", *pageClicks)
	}

	nl.Show()
	found := false
	for _, w := range overlay.Widgets() {
		if w == core.Widget(nl) {
			found = true
		}
	}
	if !found {
		t.Error("Show() did not register the toast overlay")
	}
	drawToastOverlay(nl, 400, 300)
	if got := len(toastNoticesOf(t, nl)); got != 1 {
		t.Fatalf("toasts after Show = %d, want 1", got)
	}
	if footer := toastHost(t, nl).Children(); len(footer) == 0 {
		t.Error("Show() left the held toast out of the host")
	}
	s2 := canvas.NewCPUSurface(400, 300)
	s2.FillRect(image.Rect(0, 0, 400, 300), page)
	m.DrawSurface(s2)
	changed := false
	img2 := s2.Image()
	for y := ib.Min.Y; y < ib.Max.Y && !changed; y++ {
		for x := ib.Min.X; x < ib.Max.X; x++ {
			if c := img2.RGBAAt(x, y); c != page {
				changed = true
				break
			}
		}
	}
	if !changed {
		t.Error("Show() painted nothing")
	}
}

func TestToastInput_ExpandedWheelScrollsToastsWithFooterInsideWindow(t *testing.T) {
	m, root, nl, _ := newToastMainWindow(t, 400, 260)
	si := dispatch.NewScriptInput()
	si.MoveTo(-100, -100)
	prevInput := dispatch.SetInputSource(si)
	t.Cleanup(func() { dispatch.SetInputSource(prevInput) })

	nl.MaxVisible = 3
	for i := 1; i <= 8; i++ {
		nl.Put(fmt.Sprintf("w%d", i), inputs.NoticeData{
			Body:       fmt.Sprintf("row %d with enough wrapping text to make the expanded column taller than the window", i),
			Persistent: true,
		})
	}
	drawToastOverlay(nl, 400, 260)
	more := toastButtonByText(t, nl, "+5 more")
	clickScreenPoint(t, m, root, more.Bounds())
	drawToastOverlay(nl, 400, 260)
	notices := toastNoticesOf(t, nl)
	if len(notices) != 8 {
		t.Fatalf("expanded toasts = %d, want 8", len(notices))
	}
	hostChildren := toastHost(t, nl).Children()
	footer := hostChildren[len(hostChildren)-1]
	fb := footer.Bounds()
	if fb.Y < 0 || fb.Y+fb.H > 260 {
		t.Fatalf("footer bounds %+v not inside the 260px window", fb)
	}
	beforeY := notices[0].Bounds().Y
	r := notices[0].Bounds()
	si.MoveTo(r.X+r.W/2, r.Y+r.H/2)
	si.SetWheel(0, -1)
	m.UpdateRoot()
	drawToastOverlay(nl, 400, 260)
	if toastNoticesOf(t, nl)[0].Bounds().Y >= beforeY {
		t.Errorf("wheel did not scroll the expanded toasts: y=%d, want < %d", toastNoticesOf(t, nl)[0].Bounds().Y, beforeY)
	}
	hostChildren = toastHost(t, nl).Children()
	fb = hostChildren[len(hostChildren)-1].Bounds()
	if fb.Y < 0 || fb.Y+fb.H > 260 {
		t.Errorf("footer moved outside the window after wheel: %+v", fb)
	}
}

func TestToastInput_ArrivalWhileDialogShownMovesToTopAndCloses(t *testing.T) {
	m, root, nl, _ := newToastMainWindow(t, 400, 300)
	var closed int
	nl.SubscribeClosed(func() { closed++ })
	nl.Post(inputs.NoticeData{Body: "before", Persistent: true})

	dlg := dialogs.NewDialog("dlg")
	dlg.DismissOnBackdropClick = false
	dlg.Show(400, 300)
	defer dlg.Close()

	// The dialog was pushed after the list; this arrival must move the list
	// to the top of the overlays so it is readable and clickable.
	nl.Post(inputs.NoticeData{Body: "after", Dismissible: true})
	drawToastOverlay(nl, 400, 300)

	ws := overlay.Widgets()
	if len(ws) == 0 || ws[len(ws)-1] != core.Widget(nl) {
		t.Fatalf("toast list is not the top overlay after arrival: %v", ws)
	}
	notices := toastNoticesOf(t, nl)
	if len(notices) != 2 || notices[0].Body != "after" {
		t.Fatalf("toasts after arrival = %v, want newest 'after' first", notices)
	}
	closeBtn := toastButtonByID(t, notices[0], ".close")
	clickScreenPoint(t, m, root, closeBtn.Bounds())

	if closed != 1 {
		t.Fatalf("Closed after clicking the toast's close button = %d, want 1", closed)
	}
	notices = toastNoticesOf(t, nl)
	if len(notices) != 1 || notices[0].Body != "before" {
		t.Fatalf("remaining toasts = %v, want only persistent 'before'", notices)
	}
}
