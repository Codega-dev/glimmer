package inputs

import (
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// tabCloseLightTokens mirrors the tokens themes.Light() authors (see
// themes/light.go) that a TabView render reads. This in-package test cannot
// import the themes package itself: themes blank-imports inputs for catalog
// registration, so the import here would be a cycle.
func tabCloseLightTokens() theme.Tokens {
	return theme.Tokens{
		Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
		OnPrimary:        color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SurfaceDim:       color.RGBA{R: 0xde, G: 0xd8, B: 0xe0, A: 0xff},
		OnSurface:        color.RGBA{R: 0x1d, G: 0x1b, B: 0x20, A: 0xff},
		SurfaceVariant:   color.RGBA{R: 0xd6, G: 0xd0, B: 0xd8, A: 0xff},
		OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
		SurfaceLow:       color.RGBA{R: 0xe6, G: 0xe0, B: 0xe8, A: 0xff},
		Surface:          color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff},
		SurfaceHigh:      color.RGBA{R: 0xf6, G: 0xf0, B: 0xf8, A: 0xff},
		SurfaceHighest:   color.RGBA{R: 0xfe, G: 0xf8, B: 0xff, A: 0xff},
		Outline:          color.RGBA{R: 0x79, G: 0x74, B: 0x7e, A: 0xff},
		OutlineVariant:   color.RGBA{R: 0xca, G: 0xc4, B: 0xd0, A: 0xff},
		Error:            color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
		OnError:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
		SpacingBase:      4,
	}
}

// useTabCloseLightTheme installs the mirrored light theme with the Material
// icon set (so the close glyph rasterises) and restores the previous theme.
func useTabCloseLightTheme(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	theme.SetTheme(&theme.Theme{Tokens: tabCloseLightTokens(), Icons: material.Set})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// TestTabCloseVisibleOnEveryTabWithoutHover pins the touch rule: a pointer
// that cannot hover (a finger) has no hover to reveal an inactive tab's ×
// with, so every closable tab shows it, while with hover available the
// inactive tab keeps its × hidden at rest. The render half asserts the ×
// actually paints ink in its reserved slot, not just that the predicate
// says so.
func TestTabCloseVisibleOnEveryTabWithoutHover(t *testing.T) {
	useTabCloseLightTheme(t)

	newClosable := func() *TabView {
		tv := NewTabView("tv")
		tv.Closable = true
		tv.AddTab("One", core.NewBaseWidget("one"))
		tv.AddTab("Two", core.NewBaseWidget("two"))
		tv.Layout(render.Rect{X: 0, Y: 0, W: 320, H: 200})
		return tv
	}

	t.Run("hover available", func(t *testing.T) {
		// core.HoverReporter is whatever package dispatch installed: no touch
		// has arrived, so hover is available.
		if !core.HoverAvailable() {
			t.Fatal("precondition: hover should be available with no touch")
		}
		tv := newClosable()
		if tv.shouldPaintCloseAt(1) {
			t.Error("an inactive closable tab at rest must hide its × while hover is available")
		}
	})

	t.Run("hover unavailable", func(t *testing.T) {
		prev := core.HoverReporter
		core.HoverReporter = func() bool { return false }
		t.Cleanup(func() { core.HoverReporter = prev })

		tv := newClosable()
		if !tv.shouldPaintCloseAt(1) {
			t.Fatal("without hover every closable tab must paint its ×, even inactive at rest")
		}

		const w, h = 320, 200
		s := canvas.NewCPUSurface(w, h)
		tv.Draw(s)

		cb := tv.closeButtons[1]
		if cb == nil {
			t.Fatal("tab 1 has no close button")
		}
		b := cb.Bounds()
		ground := theme.Active().Tokens.SurfaceLow // the strip fill under the button
		ink := 0
		for y := b.Y; y < b.Bottom(); y++ {
			for x := b.X; x < b.Right(); x++ {
				if s.Image().RGBAAt(x, y) != ground {
					ink++
				}
			}
		}
		if ink == 0 {
			t.Fatalf("inactive tab 1's × drew no ink in its slot %+v", b)
		}
	})
}
