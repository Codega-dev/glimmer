package inputs

import (
	"image/color"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/gpu"
	"github.com/ricochet2200/glimmer/icons/material"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// badgeTestTheme is a minimal theme with the material provider — built
// directly (not via themes.Light) because an internal inputs test cannot
// import themes without an import cycle (themes imports inputs).
func badgeTestTheme() *theme.Theme {
	return &theme.Theme{
		Tokens: theme.Tokens{
			Primary:          color.RGBA{R: 0x67, G: 0x50, B: 0xa4, A: 0xff},
			Error:            color.RGBA{R: 0xb3, G: 0x26, B: 0x1e, A: 0xff},
			OnError:          color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			SurfaceDim:       color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff},
			OnSurfaceVariant: color.RGBA{R: 0x49, G: 0x45, B: 0x4f, A: 0xff},
			SpacingBase:      4,
		},
		Icons: material.Set,
	}
}

func newBadgeTestSurface(w, h int) *canvas.CPUSurface {
	return canvas.NewCPUSurface(w, h)
}

func countBadgeTestPixels(s *canvas.CPUSurface) (white, red int) {
	img := s.Image()
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A < 0x80 {
				continue
			}
			switch {
			case c.R > 0xf0 && c.G > 0xf0 && c.B > 0xf0:
				white++
			case c.R > 0x80 && c.G < 0x60 && c.B < 0x60:
				red++
			}
		}
	}
	return white, red
}

func TestBadge_DotHasNonZeroNaturalSize(t *testing.T) {
	b := NewBadge("b")
	sz := b.NaturalSize()
	if sz.W == 0 || sz.H == 0 {
		t.Fatalf("dot natural size should be non-zero, got %+v", sz)
	}
	if sz.W != sz.H {
		t.Errorf("dot should be square, got %+v", sz)
	}
}

func TestBadge_CountZeroIsHidden(t *testing.T) {
	b := NewBadge("b")
	b.SetCount(0)
	sz := b.NaturalSize()
	if sz.W != 0 || sz.H != 0 {
		t.Errorf("Count==0 must report zero natural size (hidden invariant), got %+v", sz)
	}
}

func TestBadge_CountPositiveHasNonZeroSize(t *testing.T) {
	b := NewBadge("b")
	b.SetCount(3)
	sz := b.NaturalSize()
	if sz.W == 0 || sz.H == 0 {
		t.Fatalf("Count>0 must produce non-zero size, got %+v", sz)
	}
}

func TestBadge_CountTextHonoursMaxCap(t *testing.T) {
	b := NewBadge("b")
	b.Max = 99
	b.SetCount(150)
	if got := b.countText(); got != "99+" {
		t.Errorf("Count past Max should render as 'Max+', got %q", got)
	}
	b.SetCount(99)
	if got := b.countText(); got != "99" {
		t.Errorf("Count at Max should render plain, got %q", got)
	}
	b.Max = 0
	b.SetCount(150)
	if got := b.countText(); got != "150" {
		t.Errorf("Max=0 means no cap, got %q", got)
	}
}

func TestBadge_SetVisibleHidesEvenWhenDot(t *testing.T) {
	b := NewBadge("b")
	b.SetVisible(false)
	if b.shouldDraw() {
		t.Error("invisible dot must not draw")
	}
	b.SetVisible(true)
	if !b.shouldDraw() {
		t.Error("visible dot must draw")
	}
}

func TestBadge_DrawNoOpsWhenHidden(t *testing.T) {
	b := NewBadge("b")
	b.SetCount(0) // hidden by invariant
	b.Layout(render.Rect{X: 0, Y: 0, W: 16, H: 16})
	defer func() {
		if r := recover(); r != nil {
			s, _ := r.(string)
			if e, ok := r.(error); ok {
				s = e.Error()
			}
			if !strings.Contains(s, "command queue is not available") &&
				!strings.Contains(s, "ReadPixels") {
				panic(r)
			}
		}
	}()
	img := ebiten.NewImage(32, 32)
	b.Draw(gpu.NewEbitenSurface(img)) // must not panic; nothing to render
}

func TestBadge_ColorOverrideRespected(t *testing.T) {
	b := NewBadge("b")
	red := color.RGBA{R: 0xff, A: 0xff}
	b.SetColor(red)
	got := b.resolveColor()
	if got != red {
		t.Errorf("expected color override %+v, got %+v", red, got)
	}
}

func TestBadge_IconModeHasSquareNaturalSize(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(badgeTestTheme())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := NewBadge("b")
	b.Icon = "warning"
	sz := b.NaturalSize()
	if sz.W == 0 || sz.H == 0 {
		t.Fatalf("icon natural size should be non-zero, got %+v", sz)
	}
	if sz.W != sz.H {
		t.Errorf("icon should be square, got %+v", sz)
	}
	want := theme.Active().Tokens.Space(theme.IconUnitSm)
	if sz.W != want {
		t.Errorf("icon size = %d, want dense-row default %d", sz.W, want)
	}
}

func TestBadge_IconModeIgnoresCountZeroHiding(t *testing.T) {
	b := NewBadge("b")
	b.SetCount(0) // hidden in count mode
	if b.shouldDraw() {
		t.Fatal("count 0 without icon must stay hidden")
	}
	b.Icon = "warning"
	if !b.shouldDraw() {
		t.Error("icon mode must draw even when Count == 0")
	}
	if sz := b.NaturalSize(); sz.W == 0 || sz.H == 0 {
		t.Errorf("icon with Count 0 must keep a size, got %+v", sz)
	}
	b.Icon = ""
	if b.shouldDraw() {
		t.Error("clearing the icon must return to count hiding")
	}
}

func TestBadge_IconHiddenWhenInvisible(t *testing.T) {
	b := NewBadge("b")
	b.Icon = "warning"
	b.SetVisible(false)
	if b.shouldDraw() {
		t.Error("invisible icon badge must not draw")
	}
}

func TestBadge_IconResolvesThroughProvider(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(badgeTestTheme())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := NewBadge("b")
	if b.resolveIcon() != nil {
		t.Error("empty icon must resolve nil")
	}
	b.Icon = "warning"
	if b.resolveIcon() == nil {
		t.Error("warning must resolve through the material provider")
	}
	b.Icon = "no-such-icon"
	got := b.resolveIcon()
	if got == nil {
		t.Fatal("unknown icon must resolve the missing-icon placeholder, got nil")
	}
	want := theme.Active().ResolveIcon(theme.IconMissing, b.iconPx())
	if want == nil {
		t.Fatal("missing-icon placeholder itself resolved nil")
	}
	if got.Bounds().Dx() != want.Bounds().Dx() || got.Bounds().Dy() != want.Bounds().Dy() {
		t.Fatalf("unknown icon size = %v, want placeholder size %v", got.Bounds(), want.Bounds())
	}
	for y := 0; y < want.Bounds().Dy(); y++ {
		for x := 0; x < want.Bounds().Dx(); x++ {
			gr, gg, gb, ga := got.At(x, y).RGBA()
			wr, wg, wb, wa := want.At(x, y).RGBA()
			if gr != wr || gg != wg || gb != wb || ga != wa {
				t.Fatalf("unknown icon pixel (%d,%d) differs from the placeholder", x, y)
			}
		}
	}
}

func TestBadge_IconFieldTakesConditions(t *testing.T) {
	spec, ok := catalog.FieldSpecFor("Badge", "Icon")
	if !ok {
		t.Fatal("Badge has no Icon field")
	}
	if !catalog.Conditionable(spec) {
		t.Error("Badge.Icon must be conditionable so states can swap shape")
	}
	s, ok := catalog.EncodeFieldValue(spec, "warning")
	if !ok || s != "warning" {
		t.Fatalf("encode warning = %q, %v", s, ok)
	}
	v, err := catalog.DecodeFieldValue(spec, s)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if v.(string) != "warning" {
		t.Errorf("round trip = %v, want warning", v)
	}
	fill, ok := catalog.FieldSpecFor("Badge", "Fill")
	if !ok || !catalog.Conditionable(fill) {
		t.Error("Badge.Fill must stay conditionable so states can swap tone")
	}
}

func TestBadge_IconDrawsTintedMask(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(badgeTestTheme())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := NewBadge("b")
	b.Icon = "warning"
	b.Fill = theme.TokenColor(theme.ColorError)
	b.Layout(render.Rect{X: 0, Y: 0, W: 32, H: 32})
	s := newBadgeTestSurface(32, 32)
	b.Draw(s)
	white, red := countBadgeTestPixels(s)
	if red == 0 {
		t.Errorf("icon painted no error-tinted pixels (white=%d)", white)
	}
	if white > 0 {
		t.Errorf("icon painted %d untinted mask pixels", white)
	}
}

func TestBadge_TextColorDefaultsToOnError(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(badgeTestTheme())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := NewBadge("b")
	b.SetCount(3)
	tk := theme.Active().Tokens
	if got := b.effTextColor().Resolve(tk); got != tk.OnError {
		t.Errorf("unset TextColor resolves %+v, want OnError %+v", got, tk.OnError)
	}
	b.TextColor = theme.TokenColor(theme.ColorError)
	if got := b.effTextColor().Resolve(tk); got != tk.Error {
		t.Errorf("TextColor resolves %+v, want Error %+v", got, tk.Error)
	}
}

func TestBadge_TextColorPaintsCountDigits(t *testing.T) {
	prev := theme.Active()
	theme.SetTheme(badgeTestTheme())
	t.Cleanup(func() { theme.SetTheme(prev) })

	b := NewBadge("b")
	b.SetCount(3)
	b.Fill = theme.TokenColor(theme.ColorPrimary)
	b.TextColor = theme.TokenColor(theme.ColorError)
	b.Layout(render.Rect{X: 0, Y: 0, W: 32, H: 32})
	s := newBadgeTestSurface(32, 32)
	b.Draw(s)
	white, red := countBadgeTestPixels(s)
	if red == 0 {
		t.Errorf("count painted no text-coloured pixels (white=%d)", white)
	}
	if white > 0 {
		t.Errorf("count painted %d untinted pixels", white)
	}
}

func TestBadge_TextColorTakesConditions(t *testing.T) {
	spec, ok := catalog.FieldSpecFor("Badge", "TextColor")
	if !ok {
		t.Fatal("Badge has no TextColor field")
	}
	if !catalog.Conditionable(spec) {
		t.Fatal("Badge.TextColor must be conditionable so states can swap digit tone")
	}
	v := theme.TokenColor(theme.ColorError)
	s, ok := catalog.EncodeFieldValue(spec, v)
	if !ok {
		t.Fatalf("Badge.TextColor refused to encode %+v", v)
	}
	got, err := catalog.DecodeFieldValue(spec, s)
	if err != nil {
		t.Fatalf("Badge.TextColor decode: %v", err)
	}
	if got != any(v) {
		t.Errorf("Badge.TextColor round trip = %v, want %v", got, v)
	}
}
