package print_test

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/print"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/testutil"
)

// expandLog records expansion order across a tree of doubles.
type expandLog struct {
	events []string
}

type expandFake struct {
	core.Widget
	name     string
	expanded bool
	log      *expandLog
}

func (f *expandFake) ExpandForPrint() func() {
	f.expanded = true
	f.log.events = append(f.log.events, "expand:"+f.name)
	return func() {
		f.expanded = false
		f.log.events = append(f.log.events, "restore:"+f.name)
	}
}

func TestExpandForPrintNilSafe(t *testing.T) {
	restore := print.ExpandForPrint(nil)
	if restore == nil {
		t.Fatal("nil root must still yield a restore func")
	}
	restore() // must not panic
}

func TestExpandForPrintNoExpanders(t *testing.T) {
	root := testutil.NewFakeContainer("root", testutil.NewFakeLeaf("a", 10, 10))
	restore := print.ExpandForPrint(root)
	if restore == nil {
		t.Fatal("must yield a restore func")
	}
	restore()
}

func TestExpandForPrintOrderAndIdempotentRestore(t *testing.T) {
	log := &expandLog{}
	inner := &expandFake{Widget: testutil.NewFakeLeaf("inner", 10, 10), name: "inner", log: log}
	outer := &expandFake{Widget: testutil.NewFakeContainer("outer", inner), name: "outer", log: log}
	plain := testutil.NewFakeLeaf("plain", 10, 10)
	root := testutil.NewFakeContainer("root", outer, plain)

	restore := print.ExpandForPrint(root)
	if !outer.expanded || !inner.expanded {
		t.Fatal("walk did not expand nested expanders")
	}
	restore()
	restore() // idempotent
	want := []string{"expand:outer", "expand:inner", "restore:inner", "restore:outer"}
	if len(log.events) != len(want) {
		t.Fatalf("events = %v, want %v", log.events, want)
	}
	for i := range want {
		if log.events[i] != want[i] {
			t.Fatalf("events = %v, want %v", log.events, want)
		}
	}
	if outer.expanded || inner.expanded {
		t.Error("restore did not clear expanded flags")
	}
}

// expandingLeaf reports a viewport height on screen and its full height
// once expanded — the protocol RenderPages relies on, without an inputs
// dependency in this package's tests.
type expandingLeaf struct {
	*core.BaseWidget
	viewportH, fullH int
	expanded         bool
}

func (l *expandingLeaf) Measure(c render.Constraints) render.Size {
	h := l.viewportH
	if l.expanded {
		h = l.fullH
	}
	w := c.MaxW
	if w <= 0 {
		w = 100
	}
	return render.Size{W: w, H: h}
}

func (l *expandingLeaf) Layout(r render.Rect) { l.SetBounds(r) }

func (l *expandingLeaf) ExpandForPrint() func() {
	l.expanded = true
	return func() { l.expanded = false }
}

func TestRenderPagesExpandsBeforePaginating(t *testing.T) {
	leaf1 := &expandingLeaf{BaseWidget: core.NewBaseWidget("leaf1"), viewportH: 100, fullH: 150}
	leaf2 := &expandingLeaf{BaseWidget: core.NewBaseWidget("leaf2"), viewportH: 100, fullH: 150}
	root := testutil.NewFakeContainer("root", leaf1, leaf2)
	spec := print.PageSpec{PageW: 200, PageH: 200, DPI: 96}
	res := print.RenderPages(root, spec, nil)
	// 150+150px of content on 200px sheets = 2 pages; a viewport-height
	// pagination (100+100) would have yielded 1 page and dropped 100px silently.
	if len(res.Images) != 2 {
		t.Fatalf("pages = %d, want 2 (expanded full height)", len(res.Images))
	}
	if len(res.Overflow) != 0 {
		t.Errorf("overflow = %+v, want none", res.Overflow)
	}
	if leaf1.expanded || leaf2.expanded {
		t.Error("leaves left expanded after RenderPages; screen form must be restored")
	}
}
