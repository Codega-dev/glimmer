package theme

import (
	"fmt"
	"image/color"
	"testing"
)

// categoricalTestTokens are hand-built light and dark token sets: only the
// Surface page the palette derivation reads, with no Categorical slot
// authored (themes cannot be imported from package theme).
func categoricalTestTokens() []struct {
	name string
	tok  Tokens
	dark bool
} {
	return []struct {
		name string
		tok  Tokens
		dark bool
	}{
		{"light", Tokens{Surface: color.RGBA{R: 0xee, G: 0xe8, B: 0xf0, A: 0xff}}, false},
		{"dark", Tokens{Surface: color.RGBA{R: 0x24, G: 0x22, B: 0x28, A: 0xff}}, true},
	}
}

// TestCategoricalToneWraps pins the slot arithmetic: a slot is taken modulo
// CategoricalCount and a negative slot is made positive, on both the
// uncached Tokens form and a cached Theme.
func TestCategoricalToneWraps(t *testing.T) {
	for _, tc := range categoricalTestTokens() {
		t.Run(tc.name, func(t *testing.T) {
			tok := tc.tok
			th := &Theme{Tokens: tok}
			th.CacheCategoricalTones()
			for _, p := range []struct{ slot, want int }{{13, 3}, {-1, 1}, {10, 0}, {-13, 3}, {29, 9}} {
				want := tok.CategoricalTone(p.want)
				if got := tok.CategoricalTone(p.slot); got != want {
					t.Errorf("Tokens.CategoricalTone(%d) = %+v, want slot %d's %+v", p.slot, got, p.want, want)
				}
				if got := th.CategoricalTone(p.slot); got != want {
					t.Errorf("Theme.CategoricalTone(%d) = %+v, want slot %d's %+v", p.slot, got, p.want, want)
				}
			}
			if tok.CategoricalTone(3) == tok.CategoricalTone(4) {
				t.Error("slots 3 and 4 derive the same tone; the wrap test cannot tell slots apart")
			}
		})
	}
}

// TestZeroSlotTakesDefault requires a zero slot to derive exactly the tone
// its DefaultCategorical hue derives, while an authored slot beside it keeps
// its own hue.
func TestZeroSlotTakesDefault(t *testing.T) {
	for _, tc := range categoricalTestTokens() {
		t.Run(tc.name, func(t *testing.T) {
			zero := tc.tok
			authored := tc.tok
			authored.Categorical = DefaultCategorical(tc.dark)
			for i := 0; i < CategoricalCount; i++ {
				if got, want := zero.CategoricalTone(i), authored.CategoricalTone(i); got != want {
					t.Errorf("zero slot %d = %+v, want the default hue's %+v", i, got, want)
				}
			}
			mixed := tc.tok
			own := color.RGBA{R: 0x33, G: 0x99, B: 0x66, A: 0xff}
			mixed.Categorical[2] = own
			if got, want := mixed.CategoricalTone(2), deriveCategoricalTone(own, tc.tok.Surface, CategoricalToward(tc.tok)); got != want {
				t.Errorf("authored slot 2 = %+v, want its own hue's %+v", got, want)
			}
			if got, want := mixed.CategoricalTone(5), authored.CategoricalTone(5); got != want {
				t.Errorf("zero slot 5 beside an authored slot = %+v, want the default hue's %+v", got, want)
			}
		})
	}
}

// TestSeriesColorReadsPalette requires the chart API to read the palette:
// SeriesColor(i) is the active theme's CategoricalTone(i).Strong, wrapping
// at CategoricalCount, and SeriesRamp, SeriesRampFor and the registered
// "Chart Series" palette list the same ten Strong tones in slot order.
func TestSeriesColorReadsPalette(t *testing.T) {
	prev := Active()
	t.Cleanup(func() { SetTheme(prev) })
	for _, tc := range categoricalTestTokens() {
		for _, cached := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/cached=%v", tc.name, cached), func(t *testing.T) {
				th := &Theme{Tokens: tc.tok}
				if cached {
					th.CacheCategoricalTones()
				}
				SetTheme(th)
				for i := -3; i < 2*CategoricalCount+3; i++ {
					want := Active().CategoricalTone(i).Strong
					if got := SeriesColor(i); got != want {
						t.Errorf("SeriesColor(%d) = %#v, want CategoricalTone(%d).Strong %#v", i, got, i, want)
					}
				}
				if SeriesColor(CategoricalCount+4) != SeriesColor(4) {
					t.Error("SeriesColor does not wrap at CategoricalCount")
				}
				ramp, rampFor := SeriesRamp(), SeriesRampFor(tc.tok)
				pal := ChartSeriesPalette()
				if len(ramp) != CategoricalCount || len(rampFor) != CategoricalCount || len(pal.Swatches) != CategoricalCount {
					t.Fatalf("ramp lengths %d / %d / %d swatches, want %d", len(ramp), len(rampFor), len(pal.Swatches), CategoricalCount)
				}
				for i := 0; i < CategoricalCount; i++ {
					want := tc.tok.CategoricalTone(i).Strong
					if ramp[i] != want || rampFor[i] != want || pal.Swatches[i].Color != want {
						t.Errorf("slot %d: SeriesRamp %#v, SeriesRampFor %#v, swatch %#v, want Strong %#v",
							i, ramp[i], rampFor[i], pal.Swatches[i].Color, want)
					}
					if name := fmt.Sprintf("Series %d · %s", i+1, CategoricalNames[i]); pal.Swatches[i].Name != name {
						t.Errorf("swatch %d named %q, want %q", i, pal.Swatches[i].Name, name)
					}
				}
			})
		}
	}
}
