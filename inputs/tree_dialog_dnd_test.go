package inputs_test

import (
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/dialogs"
	"github.com/ricochet2200/glimmer/dispatch"
	"github.com/ricochet2200/glimmer/dnd"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

func TestTreeRowDrag_BetweenTreesInsideShownDialog(t *testing.T) {
	prev := dispatch.SetActiveDispatcher(dispatch.NewDispatcher())
	defer dispatch.SetActiveDispatcher(prev)

	const mime = "application/x-test-field"

	avail := inputs.NewTree("avail")
	avail.SuppressHeader = true
	avail.HideRoot = true
	avail.RowDragAlways = true
	avail.RowReorder = inputs.RowReorderFlat
	avail.RowPayload = func(nodes []*inputs.TreeNode) *dnd.Payload {
		return &dnd.Payload{Type: mime, Data: nodes[0].Label}
	}
	availSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{inputs.Row{Key: "Show", Label: "Show"}, inputs.Row{Key: "Field", Label: "Field"}, inputs.Row{Key: "Value", Label: "Value"}}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}}
	avail.SetSource(availSrc)

	cols := inputs.NewTree("cols")
	cols.SuppressHeader = true
	cols.HideRoot = true
	cols.RowReorder = inputs.RowReorderFlat
	cols.AcceptedRowTypes = []string{mime}
	var dropped *inputs.RowDropEvent
	cols.SubscribeRowDrop(func(ev *inputs.RowDropEvent) { dropped = ev; ev.Accepted = true })
	colsSrc := &inputs.SliceSource[inputs.Row]{Items: []inputs.Row{}, Key: func(r inputs.Row) inputs.RowKey {
		return r.Key
	}, Row: func(r inputs.Row) inputs.Row {
		return r
	}}
	cols.SetSource(colsSrc)

	host := core.NewBaseWidget("host")
	for _, w := range []core.Widget{avail, cols} {
		host.AddChild(w)
		w.SetParent(host)
	}

	d := dialogs.NewDialog("wizard")
	d.SetVariant(dialogs.DialogFullScreen)
	d.SetContent(host)
	d.Show(800, 600)
	defer d.Close()

	hb := host.Bounds()
	avail.Layout(render.Rect{X: hb.X + 8, Y: hb.Y + 8, W: 220, H: 240})
	cols.Layout(render.Rect{X: hb.X + 280, Y: hb.Y + 8, W: 220, H: 240})

	press := render.Point{X: avail.Bounds().X + 40, Y: avail.Bounds().Y + 20}
	over := render.Point{X: cols.Bounds().X + 40, Y: cols.Bounds().Y + 20}

	target := dispatch.HitTest(d, press)
	if target == nil {
		t.Fatal("press hit-test through the shown dialog found nothing")
	}

	avail.OnMouseDown(&core.MouseEvent{Button: core.MouseButtonLeft, Pos: press})

	c := dnd.NewController()
	c.OnMouseDown(target, press)
	c.OnMouseMove(core.NewBaseWidget("approot"), over, time.Now())
	if !c.Active() {
		t.Fatal("drag did not activate from a RowDragAlways body press inside the dialog")
	}
	if c.Source() != core.Widget(avail) {
		t.Fatalf("drag source = %v, want the avail tree (nearest DragSource above the cell)", c.Source())
	}
	if c.CurrentTarget() != core.Widget(cols) {
		t.Fatalf("drop target = %v, want the cols tree inside the captured dialog", c.CurrentTarget())
	}
	if !c.OnMouseUp(over, time.Now()) {
		t.Fatal("release should consume the active drag")
	}
	if dropped == nil {
		t.Fatal("OnRowDrop never fired — the drop was lost")
	}
	if got, _ := dropped.Payload.(string); got != "Show" {
		t.Fatalf("dropped payload = %q, want the dragged field %q", got, "Show")
	}
	if dropped.Target != nil {
		t.Fatalf("drop on an empty tree should report Target=nil (append), got %v", dropped.Target)
	}
}
