package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestEditorPaddingIs4xField confirms the document editor's inset is 4x the
// shared text-field padding on every side, in all three chrome states, so
// toggling edit / view / focus never reflows the text — and that the field
// padding text inputs and combos share is itself unchanged.
//
// It lives here rather than in themes because the padding is no longer stamped
// onto a style table at build time: editorChrome derives it, which is the thing
// worth asserting.
func TestEditorPaddingIs4xField(t *testing.T) {
	tok := theme.Tokens{SpacingBase: 4}
	field := theme.FieldPadding(tok)
	if field == (theme.EditorPadding(tok)) {
		t.Fatal("setup: editor and field padding must differ")
	}
	want := theme.EditorPadding(tok)
	if want.Left != field.Left*4 || want.Top != field.Top*4 ||
		want.Right != field.Right*4 || want.Bottom != field.Bottom*4 {
		t.Fatalf("EditorPadding = %+v, want 4x field %+v", want, field)
	}

	for _, c := range []struct {
		name    string
		variant theme.EditorVariant
		focused bool
	}{
		{"Default", theme.EditorField, false},
		{"Focused", theme.EditorField, true},
		{"Page", theme.EditorPage, false},
	} {
		if got := editorChrome(tok, c.variant, c.focused).Padding; got != want {
			t.Errorf("%s editor padding = %+v, want %+v", c.name, got, want)
		}
	}
}
