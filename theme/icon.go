package theme

import "image"

// IconMissing is the glyph ResolveIcon returns for a name the provider cannot resolve.
//
// **invariant:** IconMissing names a glyph the bundled provider embeds, so ResolveIcon
// of an unknown name still yields a drawn image while the provider carries it.
const IconMissing = "indeterminate_question_box"

// ResolveIcon returns name rasterised at sizePx from t.Icons.
//
// **invariant:** ResolveIcon never returns nil for a non-empty name while the provider
// has IconMissing: "" returns nil; a nil theme or nil provider returns nil; a name the
// provider resolves returns its glyph at sizePx; any other non-empty name returns the
// provider's IconMissing glyph at sizePx (nil only when the provider lacks IconMissing
// too). Widgets call ResolveIcon to draw; they never call IconProvider.Get directly.
func (t *Theme) ResolveIcon(name string, sizePx int) image.Image {
	if t == nil || name == "" {
		return nil
	}
	p := t.Icons
	if p == nil {
		return nil
	}
	if img := p.Get(name, sizePx); img != nil {
		return img
	}
	return p.Get(IconMissing, sizePx)
}

// KnownIcon reports whether t.Icons resolves name itself (not the placeholder).
//
// **invariant:** KnownIcon(name) is true exactly when t.Icons.Get(name, …) != nil.
// "" is always false, as is a nil theme or nil provider.
func (t *Theme) KnownIcon(name string) bool {
	if t == nil || name == "" {
		return false
	}
	p := t.Icons
	if p == nil {
		return false
	}
	return p.Get(name, 24) != nil
}
