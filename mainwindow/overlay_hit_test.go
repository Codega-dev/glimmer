package mainwindow

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/overlay"
	"github.com/ricochet2200/glimmer/render"
)

type hitOverlay struct {
	*core.BaseWidget
	btn *core.BaseWidget
}

func (o *hitOverlay) DrawOverlay(canvas.Surface) {}

func (o *hitOverlay) HitTestOverlay(p render.ScreenPoint) core.Widget {
	if o.btn != nil && o.btn.Bounds().ContainsPoint(render.Point(p)) {
		return o.btn
	}
	return nil
}

type paintOnlyOverlay struct {
	*core.BaseWidget
}

func (p *paintOnlyOverlay) DrawOverlay(canvas.Surface) {}

func setupOverlayEnv(t *testing.T) (*dispatch.Dispatcher, *core.BaseWidget, func()) {
	prev := dispatch.ActiveDispatcher()
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	m := NewMainWindow(root)
	cleanup := func() {
		m.Close()
		dispatch.SetActiveDispatcher(prev)
	}
	return m.Dispatcher(), root, cleanup
}

func TestOverlayHit_InsideOverlayButton(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	pageBtn := core.NewBaseWidget("pageBtn")
	pageBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	pageClicks := 0
	pageBtn.OnClick = func(*core.MouseEvent) { pageClicks++ }
	root.AddChild(pageBtn)

	overlayBtn := core.NewBaseWidget("overlayBtn")
	overlayBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	overlayClicks := 0
	overlayBtn.OnClick = func(*core.MouseEvent) { overlayClicks++ }

	ov := &hitOverlay{BaseWidget: core.NewBaseWidget("overlay"), btn: overlayBtn}
	ov.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	ov.AddChild(overlayBtn)
	overlay.PushOverlay(ov)
	defer overlay.PopOverlay(ov)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if overlayClicks != 1 {
		t.Errorf("overlay button clicks = %d, want 1", overlayClicks)
	}
	if pageClicks != 0 {
		t.Errorf("page button clicks = %d, want 0", pageClicks)
	}
}

func TestOverlayHit_BesideOverlayContent(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	pageBtn := core.NewBaseWidget("pageBtn")
	pageBtn.SetBounds(render.Rect{X: 100, Y: 100, W: 40, H: 20})
	pageClicks := 0
	pageBtn.OnClick = func(*core.MouseEvent) { pageClicks++ }
	root.AddChild(pageBtn)

	overlayBtn := core.NewBaseWidget("overlayBtn")
	overlayBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	ov := &hitOverlay{BaseWidget: core.NewBaseWidget("overlay"), btn: overlayBtn}
	ov.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	ov.AddChild(overlayBtn)
	overlay.PushOverlay(ov)
	defer overlay.PopOverlay(ov)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 110, Y: 110}, 0, time.Now())
	if pageClicks != 1 {
		t.Errorf("page button clicks = %d, want 1", pageClicks)
	}
	// overlay stays registered
	if !overlayRegistered(core.Widget(ov)) {
		t.Errorf("overlay not registered after click")
	}
}

func overlayRegistered(o core.Widget) bool {
	for _, w := range overlay.Widgets() {
		if w == core.Widget(o) {
			return true
		}
	}
	return false
}

func TestOverlayHit_PaintOnlyTakesNoEvents(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	pageBtn := core.NewBaseWidget("pageBtn")
	pageBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	pageClicks := 0
	pageBtn.OnClick = func(*core.MouseEvent) { pageClicks++ }
	root.AddChild(pageBtn)

	ov := &paintOnlyOverlay{BaseWidget: core.NewBaseWidget("overlay")}
	ov.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	overlay.PushOverlay(ov)
	defer overlay.PopOverlay(ov)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if pageClicks != 1 {
		t.Errorf("page button clicks = %d, want 1", pageClicks)
	}
}

func TestOverlayHit_DialogPushOrder(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	makeOverlayBtn := func(name string, x, y int) (*hitOverlay, *core.BaseWidget) {
		btn := core.NewBaseWidget(name + "Btn")
		btn.SetBounds(render.Rect{X: x, Y: y, W: 40, H: 20})
		clicks := 0
		btn.OnClick = func(*core.MouseEvent) { clicks++ }
		_ = clicks
		ov := &hitOverlay{BaseWidget: core.NewBaseWidget(name), btn: btn}
		ov.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
		ov.AddChild(btn)
		return ov, btn
	}

	ovBefore, btnBefore := makeOverlayBtn("before", 10, 10)
	beforeClicks := 0
	btnBefore.OnClick = func(*core.MouseEvent) { beforeClicks++ }
	overlay.PushOverlay(ovBefore)
	defer overlay.PopOverlay(ovBefore)

	// capturer: registered overlay that holds capture (like a Dialog)
	capturer := &paintOnlyOverlay{BaseWidget: core.NewBaseWidget("capturer")}
	capturer.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	overlay.PushOverlay(capturer)
	defer overlay.PopOverlay(capturer)
	d.CaptureMouse(capturer)

	ovAfter, btnAfter := makeOverlayBtn("after", 60, 60)
	afterClicks := 0
	btnAfter.OnClick = func(*core.MouseEvent) { afterClicks++ }
	overlay.PushOverlay(ovAfter)
	defer overlay.PopOverlay(ovAfter)

	// click on before button -> before gets none
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if beforeClicks != 0 {
		t.Errorf("before overlay clicks = %d, want 0", beforeClicks)
	}

	// click on after button -> after gets click
	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 70, Y: 70}, 0, time.Now())
	if afterClicks != 1 {
		t.Errorf("after overlay clicks = %d, want 1", afterClicks)
	}
}

func TestOverlayHit_NonOverlayCapture(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	capturer := core.NewBaseWidget("capturer")
	capturer.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	capturerClicks := 0
	capturer.OnClick = func(*core.MouseEvent) { capturerClicks++ }
	root.AddChild(capturer)
	d.CaptureMouse(capturer)

	overlayBtn := core.NewBaseWidget("overlayBtn")
	overlayBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	overlayClicks := 0
	overlayBtn.OnClick = func(*core.MouseEvent) { overlayClicks++ }

	ov := &hitOverlay{BaseWidget: core.NewBaseWidget("overlay"), btn: overlayBtn}
	ov.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	ov.AddChild(overlayBtn)
	overlay.PushOverlay(ov)
	defer overlay.PopOverlay(ov)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if overlayClicks != 0 {
		t.Errorf("overlay clicks = %d, want 0", overlayClicks)
	}
	if capturerClicks != 1 {
		t.Errorf("capturer clicks = %d, want 1", capturerClicks)
	}
}

func TestOverlayHit_NoBubbleToParent(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	parent := core.NewBaseWidget("parent")
	parent.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	parentClicks := 0
	parent.OnClick = func(*core.MouseEvent) { parentClicks++ }
	parentWheels := 0
	parent.OnWheel = func(*core.WheelEvent) { parentWheels++ }
	root.AddChild(parent)

	ov := &parentedOverlay{BaseWidget: core.NewBaseWidget("overlay")}
	ov.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	ovClicks := 0
	ov.OnClick = func(*core.MouseEvent) { ovClicks++ }
	ovWheels := 0
	ov.OnWheel = func(*core.WheelEvent) { ovWheels++ }
	parent.AddChild(ov) // parent chain
	overlay.PushOverlay(ov)
	defer overlay.PopOverlay(ov)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if ovClicks != 1 {
		t.Errorf("overlay clicks = %d, want 1", ovClicks)
	}
	if parentClicks != 0 {
		t.Errorf("parent clicks = %d, want 0", parentClicks)
	}

	// wheel
	si := dispatch.NewScriptInput()
	si.MoveTo(20, 20)
	si.SetWheel(0, -1)
	prev := dispatch.SetInputSource(si)
	defer dispatch.SetInputSource(prev)
	d.DispatchFrame(root)
	if ovWheels != 1 {
		t.Errorf("overlay wheels = %d, want 1", ovWheels)
	}
	if parentWheels != 0 {
		t.Errorf("parent wheels = %d, want 0", parentWheels)
	}
}

type parentedOverlay struct {
	*core.BaseWidget
}

func (o *parentedOverlay) DrawOverlay(canvas.Surface) {}

func (o *parentedOverlay) HitTestOverlay(p render.ScreenPoint) core.Widget {
	if o.Bounds().ContainsPoint(render.Point(p)) {
		return o
	}
	return nil
}

func newWheelInput() *dispatch.ScriptInput {
	si := dispatch.NewScriptInput()
	si.SetWheel(0, -1)
	return si
}


func TestOverlayHit_ShownDialogPushOrder(t *testing.T) {
	d, root, cleanup := setupOverlayEnv(t)
	defer cleanup()

	beforeBtn := core.NewBaseWidget("beforeBtn")
	beforeBtn.SetBounds(render.Rect{X: 10, Y: 10, W: 40, H: 20})
	beforeClicks := 0
	beforeBtn.OnClick = func(*core.MouseEvent) { beforeClicks++ }
	ovBefore := &hitOverlay{BaseWidget: core.NewBaseWidget("before"), btn: beforeBtn}
	ovBefore.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	ovBefore.AddChild(beforeBtn)
	overlay.PushOverlay(ovBefore)
	defer overlay.PopOverlay(ovBefore)

	dlg := dialogs.NewDialog("dlg")
	dlg.DismissOnBackdropClick = false
	dlg.Show(200, 200)
	defer dlg.Close()

	afterBtn := core.NewBaseWidget("afterBtn")
	afterBtn.SetBounds(render.Rect{X: 150, Y: 150, W: 40, H: 20})
	afterClicks := 0
	afterBtn.OnClick = func(*core.MouseEvent) { afterClicks++ }
	ovAfter := &hitOverlay{BaseWidget: core.NewBaseWidget("after"), btn: afterBtn}
	ovAfter.SetBounds(render.Rect{X: 0, Y: 0, W: 200, H: 200})
	ovAfter.AddChild(afterBtn)
	overlay.PushOverlay(ovAfter)
	defer overlay.PopOverlay(ovAfter)

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 20, Y: 20}, 0, time.Now())
	if beforeClicks != 0 {
		t.Errorf("before overlay clicks = %d, want 0", beforeClicks)
	}

	d.SimulateClick(root, core.MouseButtonLeft, render.ScreenPoint{X: 160, Y: 160}, 0, time.Now())
	if afterClicks != 1 {
		t.Errorf("after overlay clicks = %d, want 1", afterClicks)
	}
}
