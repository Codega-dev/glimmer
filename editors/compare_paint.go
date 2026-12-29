package editors

import (
	"image/color"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// changeColor is the tone of an insertion or a deletion.
func changeColor(kind string) color.RGBA {
	if kind == suggestDel {
		return theme.Active().Tokens.Error
	}
	return theme.Active().Tokens.Success
}

// paintChangeWash puts the tone of a change behind what is drawn over it.
func paintChangeWash(layer canvas.Surface, r render.Rect, kind string) {
	fillRect(layer, float64(r.X), float64(r.Y), float64(r.W), float64(r.H),
		render.WithOpacity(changeColor(kind), render.SelectionWashOpacity))
}

// paintChangedEmbed marks an embed in a line of text: a frame around an
// inserted one, and a line through a deleted one too.
func paintChangedEmbed(layer canvas.Surface, r render.Rect, kind string) {
	stroke := theme.Active().Tokens.Space(0.25)
	render.DrawRoundedOutline(layer, r, 0, stroke, changeColor(kind))
	if kind == suggestDel {
		fillRect(layer, float64(r.X), float64(r.Y+(r.H-stroke)/2), float64(r.W), float64(stroke), changeColor(kind))
	}
}

// changeChrome is around a block that one version of a comparison has alone and
// that has no text to mark: a bar in the tone of the change, and its sign.
type changeChrome struct{ kind string }

func (c changeChrome) Kind() string { return "change-" + c.kind }

func (changeChrome) Inset() render.Box {
	sp := theme.Active().Tokens.Space
	return render.Box{Left: sp(6), Right: sp(1), Top: sp(1), Bottom: sp(1)}
}

func (c changeChrome) Paint(layer canvas.Surface, r render.Rect) {
	sp := theme.Active().Tokens.Space
	paintChangeWash(layer, r, c.kind)
	fillRect(layer, float64(r.X), float64(r.Y), float64(sp(0.75)), float64(r.H), changeColor(c.kind))
	// The sign is drawn, not written: a font's minus is as short as a hyphen.
	size, stroke := sp(2), sp(0.5)
	x, y := r.X+sp(2), r.Y+sp(2)
	fillRect(layer, float64(x), float64(y+(size-stroke)/2), float64(size), float64(stroke), changeColor(c.kind))
	if c.kind == suggestIns {
		fillRect(layer, float64(x+(size-stroke)/2), float64(y), float64(stroke), float64(size), changeColor(c.kind))
	}
}

// gapChrome stands for blocks a comparison leaves out: three dots on a band.
type gapChrome struct{}

func (gapChrome) Kind() string { return "gap" }

func (gapChrome) Inset() render.Box { return render.Box{} }

func (gapChrome) Paint(layer canvas.Surface, r render.Rect) {
	t := theme.Active().Tokens
	render.DrawRoundedFilled(layer, r, t.Space(1), t.SurfaceVariant)
	dot := t.Space(0.75)
	for i := -1; i <= 1; i++ {
		at := render.Rect{X: r.X + (r.W-dot)/2 + 3*dot*i, Y: r.Y + (r.H-dot)/2, W: dot, H: dot}
		render.DrawRoundedFilled(layer, at, dot/2, t.OnSurfaceVariant)
	}
}
