package fixture

func (recHost *RecHost) Build() {
	a := newBox(recHost.ID()+".a", 8, defaultTag)
	recHost.AddChild(a)
	b := newBox("lit", 8, defaultTag)
	recHost.AddChild(b)
	c := newBox("c", 8, recHost.Title)
	recHost.AddChild(c)
}
