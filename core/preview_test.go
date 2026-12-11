package core

import "testing"

// previewLeaf is a minimal Previewable widget that records whether Preview ran.
type previewLeaf struct {
	BaseWidget
	previewed int
}

func (p *previewLeaf) Preview() { p.previewed++ }

func newPreviewLeaf(id string) *previewLeaf {
	p := &previewLeaf{}
	p.id = id
	p.visible = true
	p.enabled = true
	return p
}

func TestPreviewTree_CallsEveryPreviewable(t *testing.T) {
	root := NewBaseWidget("root")
	child := newPreviewLeaf("child")
	grand := newPreviewLeaf("grand")
	child.AddChild(grand)
	root.AddChild(child)

	PreviewTree(root)

	if child.previewed != 1 {
		t.Errorf("child.Preview called %d times, want 1", child.previewed)
	}
	if grand.previewed != 1 {
		t.Errorf("grand.Preview called %d times, want 1 (walker must recurse)", grand.previewed)
	}
}

func TestPreviewTree_NilSafeAndNonPreviewable(t *testing.T) {
	PreviewTree(nil) // must not panic

	// A tree with no Previewable node is passed through untouched.
	root := NewBaseWidget("root")
	root.AddChild(NewBaseWidget("plain"))
	PreviewTree(root) // must not panic
}
