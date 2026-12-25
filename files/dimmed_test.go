// An external test package: themes imports files.
package files_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/files"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// dimFS lists one dimmed and one plain file at the root.
type dimFS struct{ *files.MemFS }

func (dimFS) ReadDir(p string, _ files.Ref, done func([]files.FileEntry, error)) {
	if p != "/" {
		done(nil, nil)
		return
	}
	done([]files.FileEntry{
		{Path: "/dim.md", Name: "dim.md", Label: "Faint", Dimmed: true},
		{Path: "/plain.md", Name: "plain.md"},
	}, nil)
}

// labelInk is the text colour of the Label under w that reads text.
func labelInk(w core.Widget, text string) (color.RGBA, bool) {
	if l, ok := w.(*inputs.Label); ok && l.Text == text {
		if st := l.Style(); st != nil && st.TextColor != nil && st.TextColor.A != 0 {
			return *st.TextColor, true
		}
		return theme.Active().Tokens.OnSurface, true
	}
	for _, c := range w.Children() {
		if col, ok := labelInk(c, text); ok {
			return col, true
		}
	}
	return color.RGBA{}, false
}

func TestDimmedRowsUseMutedTextInLightAndDark(t *testing.T) {
	prev := theme.Active()
	defer theme.SetTheme(prev)

	fsys := dimFS{files.NewMemFS()}
	fe := files.NewFileExplorer("fe-dim")
	t.Cleanup(fe.Close)
	fe.SetFS(fsys)
	fe.SetRoot("/")
	// A blank icon keeps the label's ink the only ink in the row.
	fe.IconFor = func(files.FileEntry, bool) image.Image { return nil }
	fe.Layout(render.Rect{W: 200, H: 200})

	src := files.NewFSTreeSource(fsys)
	t.Cleanup(src.Close)
	tree := inputs.NewTree("dim-tree")
	tree.SetSource(src)
	tree.Layout(render.Rect{W: 200, H: 200})

	// Light again last: cached cells outlive a theme change.
	for i, th := range []*theme.Theme{themes.Light(), themes.Dark(), themes.Light()} {
		theme.SetTheme(th)
		tk := th.Tokens

		var row core.Widget
		for _, n := range fe.VisibleNodes() {
			if n.Label == "Faint" {
				row = fe.CellFor(n, 0)
			}
		}
		rowH := fe.RowHeightPx()
		row.Layout(render.Rect{W: 200, H: rowH})
		got := canvas.NewCPUSurface(200, rowH)
		row.Draw(got)
		ref := canvas.NewCPUSurface(200, rowH)
		x := tk.Space(theme.IconUnitSm) + tk.Space(1)
		render.DrawUIText(ref, "Faint", x, (rowH-render.UITextHeight)/2+render.UITextBaseline, tk.OnSurfaceVariant)
		if !slices.Equal(got.Image().Pix, ref.Image().Pix) {
			t.Errorf("theme %d: dimmed explorer row is not drawn in OnSurfaceVariant", i)
		}

		tree.Draw(canvas.NewCPUSurface(200, 200))
		if col, ok := labelInk(tree, "Faint"); !ok || col != tk.OnSurfaceVariant {
			t.Errorf("theme %d: dimmed tree label = %v (found %v), want OnSurfaceVariant %v", i, col, ok, tk.OnSurfaceVariant)
		}
		if col, ok := labelInk(tree, "plain.md"); !ok || col != tk.OnSurface {
			t.Errorf("theme %d: plain tree label = %v (found %v), want OnSurface %v", i, col, ok, tk.OnSurface)
		}
	}
}
