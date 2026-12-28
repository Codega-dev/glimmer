package files

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A folder that lists nothing has no caret, until it lists something: when its
// own listing says so, or the listing it is in.
func TestEmptyFolderHasNoCaret(t *testing.T) {
	fe, dir := newExplorerOnTempTree(t)
	sub := dir + "/figures"
	empty, inside := true, []FileEntry(nil)
	fe.ReadDir = func(p string) ([]FileEntry, error) {
		if p == dir {
			return []FileEntry{{Path: sub, Name: "figures", IsDir: true, Empty: empty}}, nil
		}
		return inside, nil
	}
	caret := func() bool {
		fe.Layout(fe.Bounds())
		for i, n := range fe.VisibleNodes() {
			if n.Label != "figures" {
				continue
			}
			r := fe.CellRect(i, 0)
			for x := range r.Right() {
				if fe.CaretAt(render.Point{X: x, Y: r.Y + r.H/2}) == n {
					return true
				}
			}
			return false
		}
		t.Fatal("no row for the folder")
		return false
	}
	fe.RefreshDir(dir)
	if caret() {
		t.Error("the empty folder has a caret")
	}
	inside = []FileEntry{{Path: sub + "/a.png", Name: "a.png"}}
	fe.RefreshDir(sub)
	if !caret() {
		t.Error("the folder with its first entry has no caret")
	}
	fe.RefreshDir(dir)
	if caret() {
		t.Error("the folder that is empty again has a caret")
	}
	empty = false
	fe.RefreshDir(dir)
	if !caret() {
		t.Error("the folder whose listing says that it has entries has no caret")
	}
}
