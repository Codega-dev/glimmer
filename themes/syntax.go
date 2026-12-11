package themes

import (
	"image/color"

	"github.com/ricochet2200/glimmer/render"
)

// Syntax-color palettes for the editor's Go / regex highlighters. Two
// fixed palettes — VS Code Dark+ for dark surfaces, VS Code Light+ for
// light surfaces — picked by background luminance. Hardcoded rather than
// tokenized so the affordance ("strings are rust", "comments are green")
// is stable across themes; only the contrast direction flips.

// VS Code Dark+ palette — paints on a dark Surface.
var (
	syntaxDarkKeyword     = color.RGBA{R: 0x56, G: 0x9c, B: 0xd6, A: 0xff} // blue
	syntaxDarkString      = color.RGBA{R: 0xce, G: 0x91, B: 0x78, A: 0xff} // rust
	syntaxDarkNumber      = color.RGBA{R: 0xb5, G: 0xce, B: 0xa8, A: 0xff} // pale green
	syntaxDarkComment     = color.RGBA{R: 0x6a, G: 0x99, B: 0x55, A: 0xff} // green
	syntaxDarkTypeName    = color.RGBA{R: 0x4e, G: 0xc9, B: 0xb0, A: 0xff} // teal
	syntaxDarkFunction    = color.RGBA{R: 0xdc, G: 0xdc, B: 0xaa, A: 0xff} // pale yellow
	syntaxDarkOperator    = color.RGBA{R: 0xd4, G: 0xd4, B: 0xd4, A: 0xff} // light grey
	syntaxDarkPunctuation = color.RGBA{R: 0xd4, G: 0xd4, B: 0xd4, A: 0xff} // light grey
)

// Light-mode palette — paints on a light Surface. Tuned to read clearly
// against #fef7ff (Material 3 light Surface): operators / punctuation go
// near-black so curly braces and asterisks stay visible, the keyword
// color is GoLand-style indigo (not VSCode's pure #0000ff, which clashes
// with Material 3's purple-tinted background), and strings stay rust-red so the
// "strings are red" affordance carries from Dark+.
var (
	syntaxLightKeyword     = color.RGBA{R: 0x00, G: 0x33, B: 0xb3, A: 0xff} // indigo
	syntaxLightString      = color.RGBA{R: 0xa3, G: 0x15, B: 0x15, A: 0xff} // dark red
	syntaxLightNumber      = color.RGBA{R: 0x09, G: 0x86, B: 0x58, A: 0xff} // dark green
	syntaxLightComment     = color.RGBA{R: 0x6a, G: 0x99, B: 0x55, A: 0xff} // green
	syntaxLightTypeName    = color.RGBA{R: 0x26, G: 0x7f, B: 0x99, A: 0xff} // teal
	syntaxLightFunction    = color.RGBA{R: 0x79, G: 0x5e, B: 0x26, A: 0xff} // brown
	syntaxLightOperator    = color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff} // near-black
	syntaxLightPunctuation = color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff} // near-black
)

func syntaxKeyword(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightKeyword
	}
	return syntaxDarkKeyword
}

func syntaxString(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightString
	}
	return syntaxDarkString
}

func syntaxNumber(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightNumber
	}
	return syntaxDarkNumber
}

func syntaxComment(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightComment
	}
	return syntaxDarkComment
}

func syntaxTypeName(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightTypeName
	}
	return syntaxDarkTypeName
}

func syntaxFunction(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightFunction
	}
	return syntaxDarkFunction
}

func syntaxOperator(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightOperator
	}
	return syntaxDarkOperator
}

func syntaxPunctuation(bg color.RGBA) color.RGBA {
	if render.Luma(bg) > 0.5 {
		return syntaxLightPunctuation
	}
	return syntaxDarkPunctuation
}
