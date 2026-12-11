package theme

import (
	"image"
	"testing"

	"github.com/ricochet2200/glimmer/icons/material"
)

// iconTestStub is a minimal IconProvider. Without an IconMissing entry it
// proves ResolveIcon returns nil when the provider lacks the placeholder.
type iconTestStub struct {
	names map[string]image.Image
}

func (s iconTestStub) Get(name string, sizePx int) image.Image { return s.names[name] }
func (s iconTestStub) Names() []string {
	out := make([]string, 0, len(s.names))
	for n := range s.names {
		out = append(out, n)
	}
	return out
}

// imagesEqual reports whether a and b have equal bounds and pixels.
func imagesEqual(a, b image.Image) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	if a.Bounds() != b.Bounds() {
		return false
	}
	bb := b.Bounds()
	for y := bb.Min.Y; y < bb.Max.Y; y++ {
		for x := bb.Min.X; x < bb.Max.X; x++ {
			ar, ag, ab, aa := a.At(x, y).RGBA()
			br, bg, bb2, ba := b.At(x, y).RGBA()
			if ar != br || ag != bg || ab != bb2 || aa != ba {
				return false
			}
		}
	}
	return true
}

func TestResolveIconReturnsPlaceholderForUnknown(t *testing.T) {
	th := &Theme{Icons: material.Set}

	got := th.ResolveIcon("no_such_icon_xyz", 24)
	want := th.Icons.Get(IconMissing, 24)
	if got == nil {
		t.Fatal("ResolveIcon(unknown) = nil, want the missing-icon glyph")
	}
	if !imagesEqual(got, want) {
		t.Error("ResolveIcon(unknown) differs in bounds or pixels from Icons.Get(IconMissing, 24)")
	}

	if got := th.ResolveIcon("", 24); got != nil {
		t.Error("ResolveIcon(\"\") != nil, want nil")
	}

	known := th.ResolveIcon("inbox", 24)
	if !imagesEqual(known, th.Icons.Get("inbox", 24)) {
		t.Error("ResolveIcon(inbox) differs in bounds or pixels from Icons.Get(inbox, 24)")
	}

	bare := &Theme{}
	if got := bare.ResolveIcon("inbox", 24); got != nil {
		t.Error("ResolveIcon with nil Icons != nil, want nil")
	}
	if got := bare.ResolveIcon("no_such_icon_xyz", 24); got != nil {
		t.Error("ResolveIcon(unknown) with nil Icons != nil, want nil")
	}

	stub := &Theme{Icons: iconTestStub{names: map[string]image.Image{}}}
	if got := stub.ResolveIcon("no_such_icon_xyz", 24); got != nil {
		t.Error("ResolveIcon(unknown) with a provider lacking IconMissing != nil, want nil")
	}
}

func TestKnownIcon(t *testing.T) {
	th := &Theme{Icons: material.Set}
	if !th.KnownIcon("inbox") {
		t.Error("KnownIcon(inbox) = false, want true")
	}
	if th.KnownIcon("no_such_icon_xyz") {
		t.Error("KnownIcon(no_such_icon_xyz) = true, want false")
	}
	if th.KnownIcon("") {
		t.Error("KnownIcon(\"\") = true, want false")
	}
	bare := &Theme{}
	if bare.KnownIcon("inbox") {
		t.Error("KnownIcon with nil Icons = true, want false")
	}
}
