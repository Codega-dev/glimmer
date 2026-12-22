package theme

import (
	"encoding/json"
	"image/color"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A theme JSON persisted before the legacy Accent/Border/Disabled aliases
// were removed still carries those keys. Go's json.Unmarshal silently
// ignores struct fields it can't find, so the file still loads and the
// fields it does recognize (Primary) are unaffected.
func TestTokens_UnmarshalIgnoresRemovedLegacyAliasKeys(t *testing.T) {
	data := []byte(`{
		"Primary": {"R": 10, "G": 20, "B": 30, "A": 255},
		"Accent": {"R": 1, "G": 2, "B": 3, "A": 255},
		"Border": {"R": 4, "G": 5, "B": 6, "A": 255},
		"Disabled": {"R": 7, "G": 8, "B": 9, "A": 255}
	}`)
	var tok Tokens
	if err := json.Unmarshal(data, &tok); err != nil {
		t.Fatalf("Unmarshal with legacy alias keys: %v", err)
	}
	want := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	if tok.Primary != want {
		t.Errorf("Primary = %+v, want %+v (unaffected by the stray legacy keys)", tok.Primary, want)
	}
}

func ptrRGBA(r, g, b uint8) *color.RGBA { c := color.RGBA{R: r, G: g, B: b, A: 0xff}; return &c }

func TestResolveStyle_NilNilReturnsNil(t *testing.T) {
	if got := ResolveStyle(nil, nil); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}

func TestResolveStyle_NilExplicitReturnsTheme(t *testing.T) {
	themed := &render.Style{TextColor: ptrRGBA(1, 2, 3)}
	if got := ResolveStyle(nil, themed); got != themed {
		t.Fatalf("expected theme returned as-is, got %+v", got)
	}
}

func TestResolveStyle_NilThemeReturnsExplicit(t *testing.T) {
	explicit := &render.Style{TextColor: ptrRGBA(1, 2, 3)}
	if got := ResolveStyle(explicit, nil); got != explicit {
		t.Fatalf("expected explicit returned as-is, got %+v", got)
	}
}

func TestResolveStyle_ExplicitFieldsWin(t *testing.T) {
	explicit := &render.Style{
		TextColor:    ptrRGBA(0xff, 0x00, 0x00),
		BorderWidth:  4,
		BorderRadius: 8,
	}
	themed := &render.Style{
		TextColor:    ptrRGBA(0x00, 0xff, 0x00),
		BorderWidth:  1,
		BorderRadius: 2,
	}
	got := ResolveStyle(explicit, themed)
	if got.TextColor.R != 0xff {
		t.Errorf("explicit TextColor should win, got %+v", *got.TextColor)
	}
	if got.BorderWidth != 4 {
		t.Errorf("explicit BorderWidth should win, got %d", got.BorderWidth)
	}
	if got.BorderRadius != 8 {
		t.Errorf("explicit BorderRadius should win, got %d", got.BorderRadius)
	}
}

func TestResolveStyle_NilFieldsFallThroughToTheme(t *testing.T) {
	// Explicit only sets TextColor; everything else should come from the
	// theme.
	explicit := &render.Style{TextColor: ptrRGBA(0xff, 0x00, 0x00)}
	themed := &render.Style{
		TextColor:       ptrRGBA(0x00, 0xff, 0x00),
		BackgroundColor: ptrRGBA(0x10, 0x10, 0x10),
		BorderColor:     ptrRGBA(0x20, 0x20, 0x20),
		Padding:         render.Box{Left: 4, Top: 4, Right: 4, Bottom: 4},
		BorderWidth:     2,
		BorderRadius:    6,
	}
	got := ResolveStyle(explicit, themed)
	if got.TextColor.R != 0xff {
		t.Errorf("explicit TextColor should win, got %+v", *got.TextColor)
	}
	if got.BackgroundColor == nil || got.BackgroundColor.R != 0x10 {
		t.Errorf("themed BackgroundColor should fall through, got %+v", got.BackgroundColor)
	}
	if got.BorderColor == nil || got.BorderColor.R != 0x20 {
		t.Errorf("themed BorderColor should fall through, got %+v", got.BorderColor)
	}
	if got.Padding != (render.Box{Left: 4, Top: 4, Right: 4, Bottom: 4}) {
		t.Errorf("themed Padding should fall through, got %+v", got.Padding)
	}
	if got.BorderWidth != 2 {
		t.Errorf("themed BorderWidth should fall through, got %d", got.BorderWidth)
	}
	if got.BorderRadius != 6 {
		t.Errorf("themed BorderRadius should fall through, got %d", got.BorderRadius)
	}
}

func TestResolveStyle_ExplicitNotMutated(t *testing.T) {
	explicit := &render.Style{TextColor: ptrRGBA(0xff, 0x00, 0x00)}
	themed := &render.Style{
		BackgroundColor: ptrRGBA(0x10, 0x10, 0x10),
		BorderWidth:     3,
	}
	merged := ResolveStyle(explicit, themed)
	if merged == explicit {
		t.Fatalf("ResolveStyle should return a clone, not the explicit pointer itself")
	}
	if explicit.BackgroundColor != nil {
		t.Errorf("explicit input should not be mutated")
	}
	if explicit.BorderWidth != 0 {
		t.Errorf("explicit input should not be mutated")
	}
}

func TestSetTheme_FiresHooks(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	defer func() { themeChangeHooks = saved }()

	calls := 0
	SubscribeThemeChange(func() { calls++ })
	SetTheme(&Theme{})
	if calls != 1 {
		t.Fatalf("expected 1 hook fire, got %d", calls)
	}
	SetTheme(&Theme{})
	if calls != 2 {
		t.Fatalf("expected 2 hook fires after second SetTheme, got %d", calls)
	}
}

func TestSubscribeThemeChange_CancelStopsFiring(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	defer func() { themeChangeHooks = saved }()

	calls := 0
	cancel := SubscribeThemeChange(func() { calls++ })
	cancel()
	SetTheme(&Theme{})
	if calls != 0 {
		t.Fatalf("hook fired %d times after cancel before any SetTheme, want 0", calls)
	}
}

func TestSubscribeThemeChange_CancelFirstLeavesSecondFiring(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	defer func() { themeChangeHooks = saved }()

	firstCalls, secondCalls := 0, 0
	cancelFirst := SubscribeThemeChange(func() { firstCalls++ })
	SubscribeThemeChange(func() { secondCalls++ })
	cancelFirst()

	SetTheme(&Theme{})
	if firstCalls != 0 {
		t.Fatalf("cancelled hook fired %d times, want 0", firstCalls)
	}
	if secondCalls != 1 {
		t.Fatalf("second hook fired %d times, want 1", secondCalls)
	}
}

func TestSetTheme_CompactsCancelledHooks(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	defer func() { themeChangeHooks = saved }()
	themeChangeHooks = nil

	cancelA := SubscribeThemeChange(func() {})
	SubscribeThemeChange(func() {})
	cancelA()

	SetTheme(&Theme{})
	for i, h := range themeChangeHooks {
		if h == nil || !h.active {
			t.Fatalf("themeChangeHooks[%d] is nil or cancelled after SetTheme; slice should be compacted", i)
		}
	}
	if len(themeChangeHooks) != 1 {
		t.Fatalf("themeChangeHooks has %d live entries after compaction, want 1", len(themeChangeHooks))
	}
}

func TestActive_LazilyInitializes(t *testing.T) {
	saved := activeTheme
	defer func() { activeTheme = saved }()
	activeTheme = nil
	if got := Active(); got == nil {
		t.Fatalf("Active() should never return nil")
	}
}

// A saved theme written when the editor had 14 roles (Inherit..Mark) carries a
// 14-element EditorTextStyles array. The roles after Code were deleted, so the
// fixed array is shorter; encoding/json drops the extra elements and the
// surviving roles (H1, Code) keep their saved values.
func TestTokens_UnmarshalOldEditorTextStylesArray(t *testing.T) {
	elems := make([]string, 14)
	for i := range elems {
		elems[i] = `{"Rem": 1}`
	}
	elems[EditorTextStyleH1] = `{"FontSize": 41, "Decoration": 0}`
	elems[EditorTextStyleCode] = `{"FontSize": 13, "Weight": 500}`
	elems[13] = `{"FontSize": 99, "Decoration": 4}`
	data := []byte(`{"EditorTextStyles": [` + strings.Join(elems, ",") + `]}`)

	var tk Tokens
	if err := json.Unmarshal(data, &tk); err != nil {
		t.Fatalf("decoding a 14-element EditorTextStyles array: %v", err)
	}
	if got := tk.EditorTextStyles[EditorTextStyleH1].FontSize; got != 41 {
		t.Errorf("H1 FontSize = %d, want 41", got)
	}
	if c := tk.EditorTextStyles[EditorTextStyleCode]; c.FontSize != 13 || c.Weight != 500 {
		t.Errorf("Code = %+v, want FontSize 13 Weight 500", c)
	}
}

// A cancelled hook releases its closure at once. The closure usually holds
// its subscriber (a garnish shell or page), so keeping it until the next
// SetTheme kept every torn-down shell reachable (garnish's
// TestShell_IsFreedWhenItsTestEnds failed after glimmer ebc4fcf3).
func TestSubscribeThemeChange_CancelReleasesClosure(t *testing.T) {
	saved := append([]*themeChangeHook(nil), themeChangeHooks...)
	defer func() { themeChangeHooks = saved }()
	themeChangeHooks = nil

	cancel := SubscribeThemeChange(func() {})
	cancel()
	if len(themeChangeHooks) != 1 {
		t.Fatalf("want 1 hook record before compaction, got %d", len(themeChangeHooks))
	}
	if themeChangeHooks[0].fn != nil {
		t.Fatal("cancelled hook still holds its closure; it must be released on cancel, not at the next SetTheme")
	}
}
