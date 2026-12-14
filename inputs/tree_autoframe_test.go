package inputs

import (
	"image"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

func setAutoFrameTheme(t *testing.T) theme.Tokens {
	t.Helper()
	prev := theme.Active()
	tok := theme.Tokens{
		Surface:     color.RGBA{R: 0xff, G: 0xfb, B: 0xfe, A: 0xff},
		SurfaceDim:  color.RGBA{R: 0xde, G: 0xd8, B: 0xe1, A: 0xff},
		Outline:     color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
		OnSurface:   color.RGBA{R: 0x1c, G: 0x1b, B: 0x1f, A: 0xff},
		SpacingBase: 4,
	}
	theme.SetTheme(&theme.Theme{Tokens: tok})
	t.Cleanup(func() { theme.SetTheme(prev) })
	return tok
}

func autoFrameTree() *Tree {
	tt := NewTree("af")
	tt.SetColumns([]TreeColumn{{Title: "A"}, {Title: "B"}})
	tt.SuppressHierarchy = true
	tt.HideRoot = true
	tt.RowSeparator = RowNone
	tt.SetSource(&SliceSource[Row]{
		Items: []Row{{Key: "r0", Label: "r0", Texts: []string{"r0", "1"}}},
		Key:   func(r Row) RowKey { return r.Key },
		Row:   func(r Row) Row { return r },
	})
	tt.Layout(render.Rect{X: 10, Y: 10, W: 300, H: 120})
	return tt
}

func drawTreeImage(t *testing.T, tt *Tree, bg color.RGBA) *image.RGBA {
	t.Helper()
	s := canvas.NewCPUSurface(360, 180)
	s.FillRect(image.Rect(0, 0, 360, 180), bg)
	tt.Draw(s)
	return s.Image()
}

func topEdgePixel(tt *Tree, img *image.RGBA) color.RGBA {
	b := tt.Bounds()
	return img.RGBAAt(b.X+b.W/2, b.Y)
}

func isOutline(px, outline color.RGBA) bool { return px == outline }

func TestTreeDropsFrameInOutlinedCard(t *testing.T) {
	tok := setAutoFrameTheme(t)
	card := NewCard("c")
	card.CardVariant = CardOutlined
	tt := autoFrameTree()
	card.Body().SetContent(tt)
	card.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	if isOutline(topEdgePixel(tt, img), tok.Outline) {
		t.Errorf("tree in outlined card drew its own border")
	}
	if tt.Frameless {
		t.Error("Frameless was set")
	}
}

func TestTreeDropsFrameInOutlinedContainer(t *testing.T) {
	tok := setAutoFrameTheme(t)
	c := NewContainer("c")
	c.SetVariant(theme.ContainerOutlined)
	tt := autoFrameTree()
	c.SetContent(tt)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	if isOutline(topEdgePixel(tt, img), tok.Outline) {
		t.Errorf("tree in outlined container drew its own border")
	}
	if tt.Frameless {
		t.Error("Frameless was set")
	}
}

func TestTreeDropsFrameInFilledContainer(t *testing.T) {
	tok := setAutoFrameTheme(t)
	c := NewContainer("c")
	c.SetVariant(theme.ContainerFilled)
	tt := autoFrameTree()
	c.SetContent(tt)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	if isOutline(topEdgePixel(tt, img), tok.Outline) {
		t.Errorf("tree in filled container drew its own border")
	}
	if tt.Frameless {
		t.Error("Frameless was set")
	}
}

func TestTreeDropsFrameThroughPlainInCard(t *testing.T) {
	tok := setAutoFrameTheme(t)
	card := NewCard("c")
	card.CardVariant = CardOutlined
	plain := NewContainer("p")
	plain.SetVariant(theme.ContainerPlain)
	tt := autoFrameTree()
	plain.SetContent(tt)
	card.Body().SetContent(plain)
	card.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	if isOutline(topEdgePixel(tt, img), tok.Outline) {
		t.Errorf("tree through plain in card drew its own border")
	}
}

func TestTreeKeepsFrameInPlainOnly(t *testing.T) {
	tok := setAutoFrameTheme(t)
	c := NewContainer("c")
	c.SetVariant(theme.ContainerPlain)
	tt := autoFrameTree()
	c.SetContent(tt)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	px := topEdgePixel(tt, img)
	if !isOutline(px, tok.Outline) {
		t.Errorf("tree in plain-only container top edge = %#v, want border %v", px, tok.Outline)
	}
}

func TestTreeKeepsFrameOrphan(t *testing.T) {
	tok := setAutoFrameTheme(t)
	tt := autoFrameTree()
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	px := topEdgePixel(tt, img)
	if !isOutline(px, tok.Outline) {
		t.Errorf("orphan tree top edge = %#v, want border %v", px, tok.Outline)
	}
}

func TestTreeKeepsFrameOnUnframedSurface(t *testing.T) {
	tok := setAutoFrameTheme(t)
	c := NewContainer("c")
	c.SetVariant(theme.ContainerFilled)
	// Make this filled container's fill equal to the surface behind it (ground),
	// so it is an unframed opaque surface.
	c.Fill = theme.ColorValue{Literal: tok.SurfaceDim}
	tt := autoFrameTree()
	c.SetContent(tt)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	px := topEdgePixel(tt, img)
	if !isOutline(px, tok.Outline) {
		t.Errorf("tree on unframed surface top edge = %#v, want border %v", px, tok.Outline)
	}
}

func TestTreeReframesAfterParentTurnsPlain(t *testing.T) {
	tok := setAutoFrameTheme(t)
	c := NewContainer("c")
	c.SetVariant(theme.ContainerOutlined)
	tt := autoFrameTree()
	c.SetContent(tt)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	_ = drawTreeImage(t, tt, tok.SurfaceDim)
	if isOutline(topEdgePixel(tt, drawTreeImage(t, tt, tok.SurfaceDim)), tok.Outline) {
		t.Fatalf("expected no border while in outlined container")
	}
	c.SetVariant(theme.ContainerPlain)
	c.Layout(render.Rect{X: 0, Y: 0, W: 340, H: 160})
	img := drawTreeImage(t, tt, tok.SurfaceDim)
	px := topEdgePixel(tt, img)
	if !isOutline(px, tok.Outline) {
		t.Errorf("after parent turned plain top edge = %#v, want border %v", px, tok.Outline)
	}
}

func TestTreeAutoFrameKeepsLayout(t *testing.T) {
	_ = setAutoFrameTheme(t)
	rect := render.Rect{X: 10, Y: 10, W: 300, H: 120}
	a := autoFrameTree()
	card := NewCard("c")
	card.CardVariant = CardOutlined
	card.Body().SetContent(a)
	a.Layout(rect)
	b := autoFrameTree()
	b.Layout(rect)
	va := a.VisibleNodes()
	vb := b.VisibleNodes()
	if len(va) != len(vb) {
		t.Fatalf("visible count %d vs %d", len(va), len(vb))
	}
	for i := range va {
		ra := a.columnRectInRow(0, i)
		rb := b.columnRectInRow(0, i)
		da := image.Pt(ra.X-a.Bounds().X, ra.Y-a.Bounds().Y)
		db := image.Pt(rb.X-b.Bounds().X, rb.Y-b.Bounds().Y)
		if da != db || ra.W != rb.W || ra.H != rb.H {
			t.Errorf("row %d rect delta/size mismatch: %v %dx%d vs %v %dx%d", i, da, ra.W, ra.H, db, rb.W, rb.H)
		}
	}
}

func TestContainerDrawsFrame(t *testing.T) {
	tok := setAutoFrameTheme(t)
	ground := tok.SurfaceDim

	tests := []struct {
		name string
		make func() *Container
		want bool
	}{
		{"outlined", func() *Container { c := NewContainer("c"); c.SetVariant(theme.ContainerOutlined); return c }, true},
		{"plain", func() *Container { c := NewContainer("c"); c.SetVariant(theme.ContainerPlain); return c }, false},
		{"filled on ground", func() *Container { c := NewContainer("c"); c.SetVariant(theme.ContainerFilled); return c }, true},
		{"filled same as behind", func() *Container {
			c := NewContainer("c")
			c.SetVariant(theme.ContainerFilled)
			c.Fill = theme.ColorValue{Literal: ground}
			return c
		}, false},
		{"filled same as behind but elevated", func() *Container {
			c := NewContainer("c")
			c.SetVariant(theme.ContainerFilled)
			c.Fill = theme.ColorValue{Literal: ground}
			c.Elevation = theme.DimValue{Literal: 1}
			return c
		}, true},
	}
	for _, tc := range tests {
		c := tc.make()
		c.Layout(render.Rect{X: 0, Y: 0, W: 100, H: 40})
		if got := c.drawsFrame(); got != tc.want {
			t.Errorf("%s: drawsFrame=%v want %v", tc.name, got, tc.want)
		}
	}
}
