package tests

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/dock"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/uml"
)

// TestDnDMatrix verifies drag-and-drop invariants across all approved
// (source, target, expected-outcome) combinations confirmed 2026-05-27.
//
// Framework mechanics (cases 1-12) exercise DragController state transitions
// using local fake source/target widgets. Widget-specific cases (13-20) check
// MIME routing between glimmer's real drag/drop widget pairings.
func TestDnDMatrix(t *testing.T) {
	for _, tc := range dndCases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

// ── Helpers ───────────────────────────────────────────────────────────────────

// MIME constants matching the real widgets.
const (
	mimeFiles     = "application/x-glimmer-files"
	mimeDockPanel = dock.DockPanelMime
)

type dndFakeSource struct {
	*core.BaseWidget
	payload *dnd.Payload
	calls   int
}

func newDndSource(id string, bounds render.Rect, payload *dnd.Payload) *dndFakeSource {
	bw := core.NewBaseWidget(id)
	bw.SetBounds(bounds)
	return &dndFakeSource{BaseWidget: bw, payload: payload}
}

func (s *dndFakeSource) StartDrag(_ render.Point) *dnd.Payload {
	s.calls++
	return s.payload
}

type dndFakeTarget struct {
	*core.BaseWidget
	mimes      []string
	enters     int
	overs      int
	leaves     int
	drops      int
	autoAccept bool
}

func newDndTarget(id string, bounds render.Rect, mimes []string, autoAccept bool) *dndFakeTarget {
	bw := core.NewBaseWidget(id)
	bw.SetBounds(bounds)
	return &dndFakeTarget{BaseWidget: bw, mimes: mimes, autoAccept: autoAccept}
}

func (f *dndFakeTarget) AcceptedTypes() []string { return f.mimes }
func (f *dndFakeTarget) OnDragEnter(_ *core.DragEvent) {
	f.enters++
}
func (f *dndFakeTarget) OnDragOver(ev *core.DragEvent) {
	f.overs++
	if f.autoAccept {
		ev.Accept = true
	}
}
func (f *dndFakeTarget) OnDragLeave(_ *core.DragEvent) { f.leaves++ }
func (f *dndFakeTarget) OnDrop(_ *core.DropEvent) bool { f.drops++; return true }

// dndRoot builds a 1000×1000 root containing the given widgets with
// parent pointers set so HitTest and findAcceptingTarget work correctly.
func dndRoot(kids ...core.Widget) *core.BaseWidget {
	root := core.NewBaseWidget("root")
	root.SetBounds(render.Rect{W: 1000, H: 1000})
	for _, k := range kids {
		root.AddChild(k)
		k.SetParent(root)
	}
	return root
}

// startDrag drives the controller from idle → dragActive by pressing
// at src's interior and moving 15 px past the 8-px threshold.
func dndStartDrag(ctrl *dnd.DragController, root core.Widget, src core.Widget) {
	ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
	ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
}

// ── Test cases ────────────────────────────────────────────────────────────────

type dndCase struct {
	name string
	run  func(*testing.T)
}

var dndCases = []dndCase{
	// ── 1. Happy path: same MIME → accept, OnDrop called ─────────────────────
	{
		name: "happy_path_same_mime",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test", Data: "hello"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.drops != 1 {
				t.Errorf("happy path: OnDrop=%d, want 1", tgt.drops)
			}
			if ctrl.Active() {
				t.Errorf("happy path: controller still active after drop")
			}
		},
	},

	// ── 2. MIME mismatch → reject, no OnDrop ─────────────────────────────────
	{
		name: "mime_mismatch_rejects",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-a"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-b"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.enters != 0 {
				t.Errorf("MIME mismatch: OnDragEnter=%d, want 0", tgt.enters)
			}
			if tgt.drops != 0 {
				t.Errorf("MIME mismatch: OnDrop=%d, want 0", tgt.drops)
			}
		},
	},

	// ── 3. Drop in empty space (no target) → no OnDrop ───────────────────────
	{
		name: "drop_outside_any_target_no_drop",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 500, Y: 500}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 500, Y: 500}, time.Now())

			if tgt.drops != 0 {
				t.Errorf("drop outside target: OnDrop=%d, want 0", tgt.drops)
			}
			if ctrl.Active() {
				t.Errorf("drop outside target: controller still active after mouse-up")
			}
		},
	},

	// ── 4. Esc pressed mid-drag → cancel, no OnDrop ──────────────────────────
	{
		name: "esc_cancels_drag",
		run: func(t *testing.T) {
			prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
			t.Cleanup(func() { dispatch.SetActiveDispatcher(prev) })
			d := dispatch.ActiveDispatcher()

			ctrl := dnd.NewController()
			d.AttachDragLayer(ctrl)

			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())

			if !ctrl.Active() {
				t.Fatal("drag should be active before Esc")
			}

			d.SimulateKeyDown(root, core.KeyEscape, 0)

			if ctrl.Active() {
				t.Errorf("Esc: controller still active, want idle")
			}
			if tgt.drops != 0 {
				t.Errorf("Esc: OnDrop fired %d times, want 0", tgt.drops)
			}
		},
	},

	// ── 5. OnDragEnter fires when cursor enters target ────────────────────────
	{
		name: "drag_enter_fires_on_hover",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 60, Y: 10}, time.Now()) // empty gap
			if tgt.enters != 0 {
				t.Fatalf("before entering target: OnDragEnter=%d, want 0", tgt.enters)
			}
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now()) // inside tgt
			if tgt.enters != 1 {
				t.Errorf("after entering target: OnDragEnter=%d, want 1", tgt.enters)
			}
		},
	},

	// ── 6. OnDragLeave fires when cursor exits without dropping ───────────────
	{
		name: "drag_leave_fires_on_exit",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now()) // enter
			ctrl.OnMouseMove(root, render.Point{X: 60, Y: 10}, time.Now())  // exit
			if tgt.leaves != 1 {
				t.Errorf("after leaving: OnDragLeave=%d, want 1", tgt.leaves)
			}
		},
	},

	// ── 7. Accept=false in OnDragOver blocks OnDrop ───────────────────────────
	{
		name: "drag_over_accept_false_blocks_drop",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, false) // autoAccept=false
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.drops != 0 {
				t.Errorf("accept=false: OnDrop=%d, want 0", tgt.drops)
			}
			if tgt.leaves != 1 {
				t.Errorf("accept=false cancel: OnDragLeave=%d, want 1", tgt.leaves)
			}
		},
	},

	// ── 8. Two adjacent targets: only hovered one fires OnDragEnter ──────────
	{
		name: "only_hovered_target_gets_enter",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgtA := newDndTarget("a", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			tgtB := newDndTarget("b", render.Rect{X: 200, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgtA, tgtB)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now()) // over A

			if tgtA.enters != 1 {
				t.Errorf("hovering A: tgtA.enters=%d, want 1", tgtA.enters)
			}
			if tgtB.enters != 0 {
				t.Errorf("hovering A: tgtB.enters=%d, want 0", tgtB.enters)
			}
		},
	},

	// ── 9. Mouse moves <8 px → drag threshold not reached ────────────────────
	{
		name: "below_threshold_no_drag",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			root := dndRoot(src)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 14, Y: 10}, time.Now()) // 4 px < 8
			if src.calls != 0 {
				t.Errorf("below threshold: StartDrag called %d times, want 0", src.calls)
			}
			if ctrl.Active() {
				t.Errorf("below threshold: drag active, want idle")
			}
		},
	},

	// ── 10. StartDrag returns nil → drag does not start ───────────────────────
	{
		name: "start_drag_nil_cancels",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50}, nil)
			root := dndRoot(src)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())

			if ctrl.Active() {
				t.Errorf("nil payload: drag started, want idle")
			}
		},
	},

	// ── 11. State cleared after successful drop → second drag works ───────────
	{
		name: "state_cleared_after_drop",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())
			if tgt.drops != 1 {
				t.Fatalf("first drop: OnDrop=%d, want 1", tgt.drops)
			}

			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())
			if tgt.drops != 2 {
				t.Errorf("second drop after first: OnDrop=%d, want 2", tgt.drops)
			}
		},
	},

	// ── 12. State cleared after cancel → second drag works ───────────────────
	{
		name: "state_cleared_after_cancel",
		run: func(t *testing.T) {
			src := newDndSource("src", render.Rect{X: 0, Y: 0, W: 50, H: 50},
				&dnd.Payload{Type: "x-test"})
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-test"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			// First drag — release in empty space (cancel).
			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 500, Y: 500}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 500, Y: 500}, time.Now())
			if tgt.drops != 0 {
				t.Fatalf("after cancel: OnDrop=%d, want 0", tgt.drops)
			}

			// Second drag — drop on target.
			dndStartDrag(ctrl, root, src)
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())
			if tgt.drops != 1 {
				t.Errorf("second drag after cancel: OnDrop=%d, want 1", tgt.drops)
			}
		},
	},

	// ── 13. File MIME source → file-MIME-accepting target → accept ───────────
	// DraggableWidget with the FileExplorer payload MIME proxies a FileExplorer
	// row drag. File-move business logic is tested in files/.
	{
		name: "file_mime_to_accepting_target",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeFiles, nil)
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{mimeFiles}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.drops != 1 {
				t.Errorf("file MIME → accepting target: OnDrop=%d, want 1", tgt.drops)
			}
		},
	},

	// ── 14. File MIME → DropTargetWidget accepting file MIME → accept ─────────
	{
		name: "file_mime_to_drop_target_widget",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeFiles, nil)

			dropped := 0
			tgtBW := core.NewBaseWidget("tgt")
			tgtBW.SetBounds(render.Rect{X: 100, Y: 0, W: 50, H: 50})
			tgt := dnd.NewDropTarget(tgtBW, []string{mimeFiles}, func(_ *core.DropEvent) bool {
				dropped++
				return true
			})
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if dropped != 1 {
				t.Errorf("file MIME → DropTargetWidget: OnDrop=%d, want 1", dropped)
			}
		},
	},

	// ── 15. File MIME → wrong-MIME target → reject ───────────────────────────
	{
		name: "file_mime_to_wrong_mime_target_rejects",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeFiles, nil)
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{"x-other"}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.enters != 0 || tgt.drops != 0 {
				t.Errorf("file MIME → wrong target: enters=%d drops=%d, want 0 each",
					tgt.enters, tgt.drops)
			}
		},
	},

	// ── 16. File MIME → DockGroup → reject (DockGroup only accepts dock MIME) ─
	{
		name: "file_mime_to_dockgroup_rejects",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeFiles, nil)
			dg := dock.NewDockGroup("dg")
			dg.SetBounds(render.Rect{X: 100, Y: 0, W: 200, H: 100})
			root := dndRoot(src, dg)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 150, Y: 50}, time.Now())

			if ctrl.CurrentTarget() != nil {
				t.Errorf("file MIME over DockGroup: CurrentTarget=%v, want nil",
					ctrl.CurrentTarget().ID())
			}
		},
	},

	// ── 17. Dock-panel MIME → DockGroup → accept (DockGroup is valid target) ──
	{
		name: "dock_panel_mime_to_dockgroup_accepts",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeDockPanel, func() interface{} { return "panel-id" })
			dg := dock.NewDockGroup("dg")
			dg.SetBounds(render.Rect{X: 100, Y: 0, W: 200, H: 100})
			root := dndRoot(src, dg)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 150, Y: 50}, time.Now())

			if ctrl.CurrentTarget() != core.Widget(dg) {
				got := "<nil>"
				if ctrl.CurrentTarget() != nil {
					got = ctrl.CurrentTarget().ID()
				}
				t.Errorf("dock MIME over DockGroup: CurrentTarget=%v, want dg", got)
			}
		},
	},

	// ── 18. Dock-panel MIME → DropTargetWidget(dock MIME) → accept ───────────
	{
		name: "dock_panel_mime_to_drop_target_widget",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeDockPanel, nil)

			dropped := 0
			tgtBW := core.NewBaseWidget("tgt")
			tgtBW.SetBounds(render.Rect{X: 100, Y: 0, W: 50, H: 50})
			tgt := dnd.NewDropTarget(tgtBW, []string{mimeDockPanel},
				func(_ *core.DropEvent) bool { dropped++; return true })
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if dropped != 1 {
				t.Errorf("dock MIME → DropTargetWidget: OnDrop=%d, want 1", dropped)
			}
		},
	},

	// ── 19. Dock-panel MIME → file-MIME-only target → reject ─────────────────
	{
		name: "dock_panel_mime_to_file_mime_target_rejects",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, mimeDockPanel, nil)
			tgt := newDndTarget("tgt", render.Rect{X: 100, Y: 0, W: 50, H: 50},
				[]string{mimeFiles}, true)
			root := dndRoot(src, tgt)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 120, Y: 10}, time.Now())
			ctrl.OnMouseUp(render.Point{X: 120, Y: 10}, time.Now())

			if tgt.enters != 0 || tgt.drops != 0 {
				t.Errorf("dock MIME → file target: enters=%d drops=%d, want 0 each",
					tgt.enters, tgt.drops)
			}
		},
	},

	// ── 20. Unknown MIME → Diagram (no registered kinds) → reject ────────────
	{
		name: "unknown_mime_to_diagram_rejects",
		run: func(t *testing.T) {
			srcBW := core.NewBaseWidget("src")
			srcBW.SetBounds(render.Rect{X: 0, Y: 0, W: 50, H: 50})
			src := dnd.NewDraggable(srcBW, "x-test", nil)
			diag := uml.NewDiagram("diag") // no registered node kinds → AcceptedTypes == []
			diag.SetBounds(render.Rect{X: 100, Y: 0, W: 200, H: 100})
			root := dndRoot(src, diag)
			ctrl := dnd.NewController()

			ctrl.OnMouseDown(src, render.Point{X: 10, Y: 10})
			ctrl.OnMouseMove(root, render.Point{X: 25, Y: 10}, time.Now())
			ctrl.OnMouseMove(root, render.Point{X: 150, Y: 50}, time.Now())

			if ctrl.CurrentTarget() != nil {
				t.Errorf("unknown MIME over Diagram: CurrentTarget=%v, want nil",
					ctrl.CurrentTarget().ID())
			}
		},
	},
}
