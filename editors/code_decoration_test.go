package editors

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// TestCodeBlockChrome_InsetReservesHeader locks the chrome's geometry contract:
// a bare fence reserves only the inner padding, while a language fence reserves
// an extra header band on top. CodeBlockNode.Measure and the editor's code-block
// caret math both depend on Inset() matching codeBlockHeaderH, so this guards
// against the two drifting.
func TestCodeBlockChrome_InsetReservesHeader(t *testing.T) {
	pad, _ := themedCodeBlockGeom()

	bare := codeBlockChrome{lang: ""}
	if got := bare.headerH(); got != 0 {
		t.Fatalf("bare fence headerH: got %d want 0", got)
	}
	bi := bare.Inset()
	if bi.Left != pad || bi.Right != pad || bi.Top != pad || bi.Bottom != pad {
		t.Fatalf("bare fence Inset: got %+v want all %d", bi, pad)
	}

	withLang := codeBlockChrome{lang: "go"}
	wantHeader := codeBlockHeaderHeight("go")
	if wantHeader <= 0 {
		t.Fatalf("language fence headerH should be > 0, got %d", wantHeader)
	}
	if got := withLang.headerH(); got != wantHeader {
		t.Fatalf("language fence headerH: got %d want %d", got, wantHeader)
	}
	li := withLang.Inset()
	if li.Top != pad+wantHeader {
		t.Fatalf("language fence Inset.Top: got %d want %d (pad+header)", li.Top, pad+wantHeader)
	}
	if li.Left != pad || li.Right != pad || li.Bottom != pad {
		t.Fatalf("language fence Inset sides/bottom: got %+v want %d", li, pad)
	}

	// The chrome's header height must equal codeBlockHeaderH for the node it
	// decorates — the invariant the caret math relies on.
	n := NewCodeBlockNode("x", "go")
	if n.chrome().headerH() != codeBlockHeaderH(n) {
		t.Fatalf("chrome headerH %d != codeBlockHeaderH %d", n.chrome().headerH(), codeBlockHeaderH(n))
	}
	_ = theme.Active()
}

// TestCodeBlockLangLabelOnTextEdge checks that the fenced-code-block
// language label starts at the code's left text edge (flush with the code
// below) and that the invisible SurfaceHighest chip fill is gone: no
// SurfaceHighest rect is painted in the header band.
func TestCodeBlockLangLabelOnTextEdge(t *testing.T) {
	prev := theme.Active()
	th := &theme.Theme{Tokens: theme.Tokens{
		SpacingBase:    4,
		OnSurface:      color.RGBA{R: 0, G: 0, B: 0, A: 255},
		SurfaceDim:     color.RGBA{R: 255, G: 255, B: 255, A: 255},
		SurfaceHighest: color.RGBA{R: 200, G: 200, B: 200, A: 255},
	}}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleParagraph] = theme.TextStyle{FontSize: 16}
	th.Tokens.EditorTextStyles[theme.EditorTextStyleCode] = theme.TextStyle{FontSize: 14, Family: render.FamilyMono}
	th.Editor.CodeBackground = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	th.Editor.CodeBorder = color.RGBA{R: 0, G: 0, B: 0, A: 255}
	th.Editor.CodeBlockLangLabel = color.RGBA{R: 255, G: 0, B: 0, A: 255}
	theme.SetTheme(th)
	t.Cleanup(func() { theme.SetTheme(prev) })

	e := NewEditorFromSource("e", "```go\nfmt.Println(x)\n```", MarkdownFlavor{})
	defer e.Close()
	e.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})
	var cb *CodeBlockNode
	for _, ch := range e.Doc.Children() {
		if c, ok := ch.(*CodeBlockNode); ok {
			cb = c
		}
	}
	if cb == nil {
		t.Fatal("no code block parsed")
	}
	lo := e.layoutCache[cb.NodeID()]
	pad, _ := themedCodeBlockGeom()
	h := codeBlockHeaderHeight("go")
	if h <= 0 {
		t.Fatalf("header height %d, want > 0", h)
	}

	e.Repaint()
	surf := canvas.NewCPUSurface(400, 300)
	surf.FillRect(surf.Bounds(), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	e.Draw(surf)
	img := surf.Image()
	isGrey := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R == 200 && c.G == 200 && c.B == 200
	}
	isRed := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R > 200 && c.G < 80 && c.B < 80
	}
	isBlack := func(x, y int) bool {
		c := img.RGBAAt(x, y)
		return c.R < 50 && c.G < 50 && c.B < 50
	}
	grey := 0
	redMinX := 10000
	for y := lo.Origin.Y; y < lo.Origin.Y+h-1; y++ {
		for x := lo.Origin.X; x < lo.Origin.X+lo.Size.W; x++ {
			if isGrey(x, y) {
				grey++
			}
			if isRed(x, y) && x < redMinX {
				redMinX = x
			}
		}
	}
	if grey != 0 {
		t.Errorf("header band holds %d SurfaceHighest pixels, want none (chip fill gone)", grey)
	}
	if redMinX == 10000 {
		t.Fatal("no language label ink found in header band")
	}
	wantX := lo.Origin.X + pad
	if d := redMinX - wantX; d < -1 || d > 1 {
		t.Errorf("language label left x = %d, want code text edge %d within 1px", redMinX, wantX)
	}
	// Code text left edge: first black ink on the first code line.
	codeMinX := 10000
	yCode := lo.Origin.Y + pad + h
	for y := yCode; y < yCode+20 && y < 300; y++ {
		for x := lo.Origin.X; x < lo.Origin.X+lo.Size.W; x++ {
			if isBlack(x, y) && x < codeMinX {
				codeMinX = x
			}
		}
	}
	if codeMinX == 10000 {
		t.Fatal("no code text ink found")
	}
	if d := codeMinX - wantX; d < -1 || d > 1 {
		t.Errorf("code text left x = %d, want %d within 1px", codeMinX, wantX)
	}
	if d := redMinX - codeMinX; d < -1 || d > 1 {
		t.Errorf("label x %d != code x %d, want flush within 1px", redMinX, codeMinX)
	}
}
