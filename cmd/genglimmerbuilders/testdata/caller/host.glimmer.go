package caller

func (host *Host) Build() {
	a := newBox("a")
	host.AddChild(a)
}
