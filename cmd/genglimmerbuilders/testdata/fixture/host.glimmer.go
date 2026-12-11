package fixture

import (
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
)

func (host *Host) Build() {
	host.SetLayout(layout.NewVerticalLayout(spacing()))
	a := newBox("a", 8, defaultTag)
	host.AddChild(a)
	b := NewOpenBox("b")
	host.AddChild(b)
	c := NewListed("c")
	host.AddChild(c)
	d := newBox("d", 1, a.ID())
	host.AddChild(d)
	e := newBox("e", int(core.AlignStart), "x")
	host.AddChild(e)
}
