package inputs

import "github.com/ricochet2200/glimmer/core"

// framedByAncestor reports whether w's nearest painted surface draws a frame.
func framedByAncestor(w core.Widget) bool {
	for p := w.Parent(); p != nil; p = p.Parent() {
		if fd, ok := p.(frameDrawer); ok {
			if fd.drawsFrame() {
				return true
			}
			if st, ok := p.(surfaceToner); ok {
				if _, opaque := st.surfaceTone(); opaque {
					return false
				}
			}
		}
	}
	return false
}

// frameless reports whether the Tree drops its own fill and border. A Tree
// whose nearest painted surface already draws a frame draws no frame of its own;
// Frameless forces the frame off and flatSurface keeps dropdown/menu surfaces
// unframed.
func (tt *Tree) frameless() bool {
	return tt.flatSurface || tt.Frameless || framedByAncestor(tt)
}
