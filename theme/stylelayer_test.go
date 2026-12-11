package theme

import (
	"image/color"
	"testing"
)

// sampleTokens returns a small Tokens populated with recognisable values so
// tests can assert the right field was picked.
func sampleTokens() Tokens {
	var tk Tokens
	tk.Primary = color.RGBA{R: 10, G: 20, B: 30, A: 255}
	tk.OnSurface = color.RGBA{R: 40, G: 50, B: 60, A: 255}
	tk.SpacingBase = 16
	return tk
}

// ── ColorToken ──────────────────────────────────────────────────────────────

func TestColorToken_Resolve_Known(t *testing.T) {
	tk := sampleTokens()
	got, ok := ColorPrimary.Resolve(tk)
	if !ok {
		t.Fatal("want ok=true for ColorPrimary")
	}
	if got != tk.Primary {
		t.Fatalf("want %v got %v", tk.Primary, got)
	}
}

func TestColorToken_Resolve_Unknown(t *testing.T) {
	var tk Tokens
	_, ok := ColorToken("NoSuchColor").Resolve(tk)
	if ok {
		t.Fatal("want ok=false for unknown token")
	}
}

// ── DimToken ────────────────────────────────────────────────────────────────

func TestDimToken_Resolve_Known(t *testing.T) {
	tk := sampleTokens()
	got, ok := DimSpacingBase.Resolve(tk)
	if !ok {
		t.Fatal("want ok=true for DimSpacingBase")
	}
	if got != 16 {
		t.Fatalf("want 16 got %d", got)
	}
}

func TestDimToken_Resolve_Unknown(t *testing.T) {
	var tk Tokens
	_, ok := DimToken("NoSuchDim").Resolve(tk)
	if ok {
		t.Fatal("want ok=false for unknown token")
	}
}

// ── AllColorTokens / AllDimTokens ────────────────────────────────────────────

func TestAllColorTokens_NonEmpty(t *testing.T) {
	if len(AllColorTokens()) == 0 {
		t.Fatal("AllColorTokens returned empty slice")
	}
}

func TestAllDimTokens_NonEmpty(t *testing.T) {
	if len(AllDimTokens()) == 0 {
		t.Fatal("AllDimTokens returned empty slice")
	}
}

// ── ColorValue.Resolve ───────────────────────────────────────────────────────

func TestColorValue_Token(t *testing.T) {
	tk := sampleTokens()
	v := ColorValue{Token: ColorPrimary}
	got := v.Resolve(tk)
	if got != tk.Primary {
		t.Fatalf("want %v got %v", tk.Primary, got)
	}
}

func TestColorValue_Literal(t *testing.T) {
	lit := color.RGBA{R: 1, G: 2, B: 3, A: 4}
	v := ColorValue{Literal: lit}
	got := v.Resolve(Tokens{})
	if got != lit {
		t.Fatalf("want %v got %v", lit, got)
	}
}

func TestColorValue_ExplicitZero(t *testing.T) {
	// Token=="" and Literal=={} → explicit transparent; should differ from
	// a base that carries a non-zero color.
	v := ColorValue{}
	got := v.Resolve(Tokens{})
	want := color.RGBA{}
	if got != want {
		t.Fatalf("want %v got %v", want, got)
	}
}

// ── DimValue.Resolve ─────────────────────────────────────────────────────────

func TestDimValue_Token(t *testing.T) {
	tk := sampleTokens()
	v := DimValue{Token: DimSpacingBase}
	got := v.Resolve(tk)
	if got != 16 {
		t.Fatalf("want 16 got %d", got)
	}
}

func TestDimValue_Literal(t *testing.T) {
	v := DimValue{Literal: 42}
	if got := v.Resolve(Tokens{}); got != 42 {
		t.Fatalf("want 42 got %d", got)
	}
}

func TestDimValue_ExplicitZero(t *testing.T) {
	// Literal zero with Token="" is an explicit zero, not inheritance.
	v := DimValue{}
	if got := v.Resolve(Tokens{}); got != 0 {
		t.Fatalf("want 0 got %d", got)
	}
}

// ── BoxValue.Resolve ─────────────────────────────────────────────────────────

func TestBoxValue_Resolve(t *testing.T) {
	tk := sampleTokens() // SpacingBase=16
	b := BoxValue{
		Left:  DimValue{Token: DimSpacingBase},
		Right: DimValue{Token: DimSpacingBase},
		Top:   DimValue{Literal: 4},
	}
	out := b.Resolve(tk)
	if out.Left != 16 || out.Right != 16 {
		t.Fatalf("sides with DimSpacingBase want 16/16, got %d/%d", out.Left, out.Right)
	}
	if out.Top != 4 {
		t.Fatalf("literal Top want 4, got %d", out.Top)
	}
	if out.Bottom != 0 {
		t.Fatalf("zero Bottom want 0, got %d", out.Bottom)
	}
}
