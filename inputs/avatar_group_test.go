package inputs_test

// AvatarGroup tests for Plan 702: the overflow count and its tooltip, the
// overlap geometry and the size hint, the ring that separates overlapping
// circles, the ringless Avatar rendering unchanged, and a Table column
// binding a list row field through a cell template. Every pixel test runs
// in Light and Dark on a CPU surface pre-filled with the theme's Surface.

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

// avatarGroupThemes runs fn once per built-in theme, restoring Light after.
func avatarGroupThemes(t *testing.T, fn func(t *testing.T, tok theme.Tokens)) {
	t.Helper()
	for _, tc := range []struct {
		name string
		th   *theme.Theme
	}{
		{"light", themes.Light()},
		{"dark", themes.Dark()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prev := theme.Active()
			theme.SetTheme(tc.th)
			t.Cleanup(func() { theme.SetTheme(prev) })
			fn(t, theme.Active().Tokens)
		})
	}
}

// surfaceCanvas is a w x h CPU surface filled with the theme's Surface, the
// ground a table row paints.
func surfaceCanvas(tok theme.Tokens, w, h int) *canvas.CPUSurface {
	s := canvas.NewCPUSurface(w, h)
	s.FillRect(image.Rect(0, 0, w, h), tok.Surface)
	return s
}

// groupAvatars returns the group's Avatar children, shown or not, in order.
func groupAvatars(t *testing.T, g *inputs.AvatarGroup) []*inputs.Avatar {
	t.Helper()
	var out []*inputs.Avatar
	for _, ch := range g.Children() {
		av, ok := ch.(*inputs.Avatar)
		if !ok {
			t.Fatalf("group child %q is %T, want only *inputs.Avatar", ch.ID(), ch)
		}
		out = append(out, av)
	}
	return out
}

// shownAvatars returns the visible Avatar children, in paint order.
func shownAvatars(t *testing.T, g *inputs.AvatarGroup) []*inputs.Avatar {
	t.Helper()
	var out []*inputs.Avatar
	for _, av := range groupAvatars(t, g) {
		if av.IsVisible() {
			out = append(out, av)
		}
	}
	return out
}

// avatarTip returns the text of the tooltip attached to av.
func avatarTip(t *testing.T, av *inputs.Avatar) string {
	t.Helper()
	for _, ch := range av.Children() {
		if tt, ok := ch.(*inputs.ToolTip); ok {
			return tt.Text
		}
	}
	t.Fatalf("avatar %q has no tooltip", av.ID())
	return ""
}

// TestAvatarGroupOverflowCount pins Max: seven names at Max 4 show three
// name avatars and a "+4" circle whose tooltip names the four hidden
// people; four names at Max 4 show all four and hide the overflow circle;
// Max 1 reads as 2.
func TestAvatarGroupOverflowCount(t *testing.T) {
	seven := "Ada Byron, Cy Dee, Ed Fu, Gil Ho, Ida Jo, Kai Lu, Mo Ng"

	g := inputs.NewAvatarGroup("g")
	g.SetMax(4)
	g.SetNames(seven)
	all := groupAvatars(t, g)
	if len(all) != 4 {
		t.Fatalf("7 names, Max 4: %d children, want 3 name avatars + the overflow avatar", len(all))
	}
	shown := shownAvatars(t, g)
	if len(shown) != 4 {
		t.Fatalf("7 names, Max 4: %d visible circles, want 4 (3 names + overflow)", len(shown))
	}
	for i, want := range []struct{ label, tip string }{
		{"AB", "Ada Byron"}, {"CD", "Cy Dee"}, {"EF", "Ed Fu"},
	} {
		if shown[i].Label != want.label {
			t.Errorf("circle %d label = %q, want %q", i, shown[i].Label, want.label)
		}
		if got := avatarTip(t, shown[i]); got != want.tip {
			t.Errorf("circle %d tooltip = %q, want the full name %q", i, got, want.tip)
		}
	}
	more := shown[3]
	if more.ID() != "g-more" {
		t.Errorf("last circle id = %q, want the overflow avatar g-more", more.ID())
	}
	if more.Label != "+4" {
		t.Errorf("overflow label = %q, want +4", more.Label)
	}
	if got, want := avatarTip(t, more), "Gil Ho, Ida Jo, Kai Lu, Mo Ng"; got != want {
		t.Errorf("overflow tooltip = %q, want the hidden names %q", got, want)
	}
	if more.Fill != theme.TokenColor(theme.ColorSurfaceHigh) || more.TextColor != theme.TokenColor(theme.ColorOnSurfaceVariant) {
		t.Errorf("overflow tones = %v on %v, want OnSurfaceVariant on SurfaceHigh", more.TextColor, more.Fill)
	}

	g.SetNames("Ada Byron, Cy Dee, Ed Fu, Gil Ho")
	shown = shownAvatars(t, g)
	if len(shown) != 4 {
		t.Fatalf("4 names, Max 4: %d visible circles, want all 4 names", len(shown))
	}
	for i, want := range []string{"AB", "CD", "EF", "GH"} {
		if shown[i].Label != want {
			t.Errorf("4 names: circle %d label = %q, want %q", i, shown[i].Label, want)
		}
	}
	if all := groupAvatars(t, g); len(all) != 5 || all[4].ID() != "g-more" || all[4].IsVisible() {
		t.Errorf("4 names, Max 4: want 4 name avatars then a hidden g-more, got %d children", len(all))
	}

	g.SetMax(1)
	g.SetNames(" Ada Byron ,, Cy Dee, Ed Fu ")
	shown = shownAvatars(t, g)
	if len(shown) != 2 || shown[0].Label != "AB" || shown[1].Label != "+2" {
		var labels []string
		for _, av := range shown {
			labels = append(labels, av.Label)
		}
		t.Fatalf("Max 1 with 3 names: circles %q, want [AB +2] (Max reads as 2)", labels)
	}
	if got := avatarTip(t, shown[1]); got != "Cy Dee, Ed Fu" {
		t.Errorf("Max 1 overflow tooltip = %q, want %q", got, "Cy Dee, Ed Fu")
	}
}

// TestAvatarGroupOverlapGeometry pins the stack geometry: circle i lays out
// at x + i*(Space(7)-Space(2)), the measured width is
// n*Space(7) - (n-1)*Space(2), Hints.Min.W equals it, and an empty group
// measures zero wide and one circle tall.
func TestAvatarGroupOverlapGeometry(t *testing.T) {
	avatarGroupThemes(t, func(t *testing.T, tok theme.Tokens) {
		size, overlap := tok.Space(7), tok.Space(2)
		for _, tc := range []struct {
			names string
			n     int
		}{
			{"Ada Byron, Cy Dee, Ed Fu, Gil Ho", 4},
			{"Ada Byron, Cy Dee, Ed Fu, Gil Ho, Ida Jo, Kai Lu, Mo Ng", 4},
			{"Ada Byron, Cy Dee", 2},
			{"Ada Byron", 1},
		} {
			g := inputs.NewAvatarGroup("g")
			g.SizeUnits, g.OverlapUnits = 7, 2
			g.SetNames(tc.names)
			wantW := tc.n*size - (tc.n-1)*overlap
			got := g.Measure(render.Constraints{MaxW: 400, MaxH: 100})
			if got.W != wantW || got.H != size {
				t.Errorf("%q: Measure = %v, want %dx%d", tc.names, got, wantW, size)
			}
			if g.Hints.Min.W != wantW {
				t.Errorf("%q: Hints.Min.W = %d, want %d", tc.names, g.Hints.Min.W, wantW)
			}
			x, y := 10, 4
			g.Layout(render.Rect{X: x, Y: y, W: 400, H: size + 8})
			shown := shownAvatars(t, g)
			if len(shown) != tc.n {
				t.Fatalf("%q: %d circles, want %d", tc.names, len(shown), tc.n)
			}
			for i, av := range shown {
				want := render.Rect{X: x + i*(size-overlap), Y: y + 4, W: size, H: size}
				if b := av.Bounds(); b != want {
					t.Errorf("%q: circle %d bounds = %v, want %v", tc.names, i, b, want)
				}
				if av.Size != size {
					t.Errorf("%q: circle %d Size = %d, want Space(7) = %d", tc.names, i, av.Size, size)
				}
			}
			// A squeezed parent cannot clip the stack: the hint floors it.
			if got := g.Measure(render.Constraints{MaxW: wantW / 2, MaxH: 100}); got.W != wantW {
				t.Errorf("%q: Measure under MaxW %d = %d wide, want the floor %d", tc.names, wantW/2, got.W, wantW)
			}
		}

		empty := inputs.NewAvatarGroup("empty")
		if got := empty.Measure(render.Constraints{MaxW: 400, MaxH: 100}); got.W != 0 || got.H != size {
			t.Errorf("empty group: Measure = %v, want 0x%d", got, size)
		}
	})
}

// TestAvatarGroupPreviewShowsSampleNames pins Preview: a name-less group
// draws the sample names, stays data-empty, and a second Preview changes
// nothing.
func TestAvatarGroupPreviewShowsSampleNames(t *testing.T) {
	g := inputs.NewAvatarGroup("g")
	g.Preview()
	got := g.Measure(render.Constraints{})
	if got.W <= 0 {
		t.Fatalf("preview group: Measure = %v, want wider than zero", got)
	}
	if g.Names != "" {
		t.Errorf("preview group: Names = %q, want empty (Preview must not change Names)", g.Names)
	}
	n := len(g.Children())
	g.Preview()
	again := g.Measure(render.Constraints{})
	if again != got {
		t.Errorf("second Preview: Measure = %v, want %v (idempotent)", again, got)
	}
	if len(g.Children()) != n {
		t.Errorf("second Preview: %d children, want %d (idempotent)", len(g.Children()), n)
	}
}

// TestAvatarGroupPreviewYieldsToRealNames pins that a group with names
// ignores Preview.
func TestAvatarGroupPreviewYieldsToRealNames(t *testing.T) {
	g := inputs.NewAvatarGroup("g")
	g.SetNames("Ed Fu")
	g.Preview()
	if got := len(shownAvatars(t, g)); got != 1 {
		t.Fatalf("named group after Preview: %d visible circles, want 1", got)
	}
}

// TestAvatarGroupWithoutPreviewStaysEmpty pins that a name-less group with
// no Preview measures zero wide.
func TestAvatarGroupWithoutPreviewStaysEmpty(t *testing.T) {
	g := inputs.NewAvatarGroup("g")
	if got := g.Measure(render.Constraints{}); got.W != 0 {
		t.Errorf("empty group: Measure = %v, want zero wide", got)
	}
}

// nearColor reports whether a and b differ by at most tol per channel.
func nearColor(a, b color.RGBA, tol int) bool {
	d := func(x, y uint8) bool {
		v := int(x) - int(y)
		return v >= -tol && v <= tol
	}
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B)
}

// TestAvatarGroupRingSeparates renders a two-name group and reads the seam:
// the pixel just inside circle 1's leading edge, on the row through the
// centres, lies over circle 0 but inside circle 1's ring, so it must be the
// Surface ring colour, not either circle's fill.
func TestAvatarGroupRingSeparates(t *testing.T) {
	avatarGroupThemes(t, func(t *testing.T, tok theme.Tokens) {
		g := inputs.NewAvatarGroup("g")
		g.SetNames("Ada Byron, Cy Dee")
		size := tok.Space(7)
		w, h := size*3, size+8
		g.Measure(render.Constraints{MaxW: w, MaxH: h})
		g.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		s := surfaceCanvas(tok, w, h)
		g.Draw(s)

		shown := shownAvatars(t, g)
		if len(shown) != 2 {
			t.Fatalf("%d circles, want 2", len(shown))
		}
		b1 := shown[1].Bounds()
		cy := b1.Y + b1.H/2
		seam := b1.X + tok.Space(0.5)/2
		if got := s.Image().RGBAAt(seam, cy); !nearColor(got, tok.Surface, 2) {
			t.Errorf("seam pixel (%d,%d) = %v, want the Surface ring %v", seam, cy, got, tok.Surface)
		}
		// Control: the same spot without a ring is circle 1's fill.
		g.RingUnits = 0
		g.Measure(render.Constraints{MaxW: w, MaxH: h})
		g.Layout(render.Rect{X: 0, Y: 0, W: w, H: h})
		bare := surfaceCanvas(tok, w, h)
		g.Draw(bare)
		if got := bare.Image().RGBAAt(seam, cy); nearColor(got, tok.Surface, 2) {
			t.Errorf("ringless seam pixel (%d,%d) = %v, still Surface: the probe does not sit on the overlap", seam, cy, got)
		}
	})
}

// TestAvatarRingZeroUnchanged pins the zero ring: an Avatar with a Ring
// colour but RingUnits 0 paints exactly the pixels of the same Avatar with
// neither, at the default size and at a table-row size, in both themes.
func TestAvatarRingZeroUnchanged(t *testing.T) {
	avatarGroupThemes(t, func(t *testing.T, tok theme.Tokens) {
		for _, size := range []int{40, tok.Space(7)} {
			for _, label := range []string{"AB", "RS", ""} {
				plain := inputs.NewAvatar("plain", label)
				plain.SetSize(size)
				ringed := inputs.NewAvatar("ringed", label)
				ringed.SetSize(size)
				ringed.Ring = theme.TokenColor(theme.ColorError)
				ringed.RingUnits = 0

				a := surfaceCanvas(tok, size, size)
				plain.Layout(render.Rect{W: size, H: size})
				plain.Draw(a)
				b := surfaceCanvas(tok, size, size)
				ringed.Layout(render.Rect{W: size, H: size})
				ringed.Draw(b)
				if string(a.Image().Pix) != string(b.Image().Pix) {
					t.Errorf("size %d label %q: RingUnits 0 with a Ring colour changed the pixels", size, label)
				}
			}
		}
	})
}

// TestAvatarGroupBindsListField pins the table seam: a column whose
// CellTemplate is an AvatarGroup bound to "assignees" builds, for a record
// holding []any{"Ada Byron", "Cy Dee"}, a group of two avatars labelled AB
// and CD.
func TestAvatarGroupBindsListField(t *testing.T) {
	avatarGroupThemes(t, func(t *testing.T, _ theme.Tokens) {
		tt := inputs.NewTable("issues")
		tt.SetColumns([]inputs.TreeColumn{
			{Title: "Issue", Field: "issue", Sizing: inputs.ColumnFixed, Width: 200},
			{Title: "Assignees", Field: "assignees", Sizing: inputs.ColumnFixed, Width: 160,
				CellTemplate: &inputs.CellTemplate{Widget: "AvatarGroup", Props: map[string]string{"Names": "assignees"}}},
		})
		rows := []inputs.Row{{
			Key:    "ISS-1",
			Label:  "Checkout times out",
			Record: map[string]any{"issue": "Checkout times out", "assignees": []any{"Ada Byron", "Cy Dee"}},
		}}
		tt.SetSource(&inputs.SliceSource[inputs.Row]{
			Items: rows,
			Key:   func(r inputs.Row) inputs.RowKey { return r.Key },
			Row:   func(r inputs.Row) inputs.Row { return r },
		})
		tt.Refresh()
		tt.Measure(render.Constraints{MaxW: 400, MaxH: 200})
		tt.Layout(render.Rect{W: 400, H: 200})

		var groups []*inputs.AvatarGroup
		var walk func(w core.Widget)
		walk = func(w core.Widget) {
			if g, ok := w.(*inputs.AvatarGroup); ok {
				groups = append(groups, g)
				return
			}
			for _, ch := range w.Children() {
				walk(ch)
			}
		}
		walk(tt)
		if len(groups) != 1 {
			t.Fatalf("found %d AvatarGroup cells, want 1", len(groups))
		}
		g := groups[0]
		if g.Names != "Ada Byron, Cy Dee" {
			t.Errorf("bound Names = %q, want the list joined with \", \"", g.Names)
		}
		var labels []string
		for _, av := range shownAvatars(t, g) {
			labels = append(labels, av.Label)
		}
		if got := strings.Join(labels, " "); got != "AB CD" {
			t.Errorf("group circles = %q, want %q", got, "AB CD")
		}
	})
}
