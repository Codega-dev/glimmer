package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func TestList_NodeLeadingIcon(t *testing.T) {
	l := NewList("l")
	lSrc := &SliceSource[Row]{Items: []Row{Row{Key: "Save", Icon: "save", Label: "Save"}, Row{Key: "Plain", Label: "Plain"}}, Key: func(r Row) RowKey {
		return r.Key
	}, Row: func(r Row) Row {
		return r
	}}
	l.SetSource(lSrc)

	l.Layout(render.Rect{X: 0, Y: 0, W: 200, H: 100})

	byKey := map[RowKey]*TreeNode{}
	for _, n := range l.VisibleNodes() {
		byKey[l.RowKeyOf(n)] = n
	}
	if byKey["Save"] == nil || byKey["Plain"] == nil {
		t.Fatalf("source rows did not materialise: %v", l.VisibleNodes())
	}

	iconCell := l.cellFor(byKey["Save"], 0)
	lbl, ok := iconCell.(*Label)
	if !ok {
		t.Fatalf("default cell should be a *Label, got %T", iconCell)
	}
	if lbl.IconName != "save" {
		t.Errorf("leading icon: want IconName=%q, got %q", "save", lbl.IconName)
	}

	if !lbl.IconTint {
		t.Error("node leading icon left IconTint=false; it paints white instead of the text colour")
	}

	if want := theme.Active().Tokens.Space(theme.IconUnitSm); lbl.IconSize != want {
		t.Errorf("node leading icon size: want %d (caption-glyph scale), got %d", want, lbl.IconSize)
	}

	plainCell := l.cellFor(byKey["Plain"], 0)
	if pl, ok := plainCell.(*Label); ok && pl.IconName != "" {
		t.Errorf("node without an icon should have no leading IconName, got %q", pl.IconName)
	}
}
