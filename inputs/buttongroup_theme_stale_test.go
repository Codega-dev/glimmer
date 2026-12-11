package inputs

import (
	"image/color"
	"reflect"
	"strconv"
	"testing"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// staleTestThemes returns a light and a dark hand-built theme that differ in
// every token the button chrome reads, so a restyle is observable.
func staleTestThemes() (light, dark *theme.Theme) {
	mk := func(base, on, accent, accentOn uint8) *theme.Theme {
		c := func(v uint8) color.RGBA { return color.RGBA{R: v, G: v, B: v, A: 0xff} }
		return &theme.Theme{Tokens: theme.Tokens{
			SpacingBase:      4,
			BaseFontSize:     14,
			Primary:          color.RGBA{R: accent, G: 0x40, B: 0x90, A: 0xff},
			OnPrimary:        c(accentOn),
			Surface:          c(base),
			SurfaceDim:       c(base),
			SurfaceHigh:      c(base),
			SurfaceHighest:   c(base),
			SurfaceVariant:   c(base),
			OnSurface:        c(on),
			OnSurfaceVariant: c(on),
			Outline:          c(on),
			OutlineVariant:   c(on),
		}}
	}
	return mk(0xf3, 0x1c, 0x30, 0xff), mk(0x21, 0xe6, 0xd0, 0x10)
}

// useStaleTestTheme installs t and restores the previously active theme.
func useStaleTestTheme(t *testing.T, th *theme.Theme) {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(th)
}

func filledStaleGroup(id string) *ButtonGroup {
	bg := NewButtonGroup(id, theme.ButtonFilled)
	for i := 0; i < 3; i++ {
		bg.AddButton(id+"-"+strconv.Itoa(i), "Option "+strconv.Itoa(i))
	}
	return bg
}

func segmentedStaleGroup(id string) *ButtonGroup {
	return NewSegmentedGroup(id, "One", "Two", "Three")
}

func TestButtonGroup_ThemeChangeDefersRestyle(t *testing.T) {
	light, dark := staleTestThemes()
	useStaleTestTheme(t, light)
	bg := filledStaleGroup("defer")
	if bg.stylesStale {
		t.Fatal("fresh group is stale")
	}
	before := bg.buttons[0].rNormal

	theme.SetTheme(dark)
	if !bg.stylesStale {
		t.Fatal("theme change did not mark the group stale")
	}
	if bg.buttons[0].rNormal != before {
		t.Fatal("theme change restyled a member at switch time")
	}

	theme.SetTheme(light)
	if !bg.stylesStale || bg.buttons[0].rNormal != before {
		t.Fatal("a second theme change must leave the group stale and untouched")
	}
}

func TestButtonGroup_StaleStylesFlushOnUse(t *testing.T) {
	light, dark := staleTestThemes()
	builders := map[string]func(string) *ButtonGroup{
		"filled":    filledStaleGroup,
		"segmented": segmentedStaleGroup,
	}
	uses := map[string]func(bg *ButtonGroup){
		"Measure": func(bg *ButtonGroup) { bg.Measure(render.Constraints{MaxW: 400, MaxH: 100}) },
		"Layout":  func(bg *ButtonGroup) { bg.Layout(render.Rect{W: 400, H: 40}) },
		"Draw":    func(bg *ButtonGroup) { bg.Draw(canvas.NewCPUSurface(400, 40)) },
		"Button":  func(bg *ButtonGroup) { _ = bg.Button(0) },
	}
	for use, call := range uses {
		for kind, build := range builders {
			t.Run(use+"/"+kind, func(t *testing.T) {
				useStaleTestTheme(t, light)
				bg := build("stale")
				theme.SetTheme(dark)
				if !bg.stylesStale {
					t.Fatal("group not stale after theme change")
				}
				call(bg)
				if bg.stylesStale {
					t.Fatalf("%s did not flush the stale styles", use)
				}
				fresh := build("fresh")
				for i := range bg.buttons {
					got, want := bg.buttons[i].rNormal, fresh.buttons[i].rNormal
					if got == nil || want == nil {
						t.Fatalf("member %d: missing resolved style (got %v, want %v)", i, got, want)
					}
					if !reflect.DeepEqual(*got, *want) {
						t.Errorf("member %d: flushed style differs from a group built under the new theme", i)
					}
				}
			})
		}
	}
}

func TestButtonGroup_ThemeSwitchCostIndependentOfDetachedGroups(t *testing.T) {
	light, dark := staleTestThemes()
	useStaleTestTheme(t, light)
	const groups, members = 200, 4
	var all []*ButtonGroup
	var before []*render.Style
	for g := 0; g < groups; g++ {
		bg := NewButtonGroup("detached"+strconv.Itoa(g), theme.ButtonFilled)
		for i := 0; i < members; i++ {
			bg.AddButton("b"+strconv.Itoa(i), "x")
		}
		all = append(all, bg)
		for _, b := range bg.buttons {
			before = append(before, b.rNormal)
		}
	}
	theme.SetTheme(dark)
	k := 0
	for g, bg := range all {
		if !bg.stylesStale {
			t.Fatalf("group %d not stale after the switch", g)
		}
		for i, b := range bg.buttons {
			if b.rNormal != before[k] {
				t.Fatalf("group %d member %d restyled at switch time", g, i)
			}
			k++
		}
	}
	if k != groups*members {
		t.Fatalf("checked %d members, want %d", k, groups*members)
	}
}
