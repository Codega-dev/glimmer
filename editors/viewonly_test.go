package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// viewOnlyTheme returns a plain theme. The editor derives its own chrome from
// the tokens now, so there is no table to install: the border widths this test
// asserts on — 1 at rest, 2 focused, none for Page — come from editorChrome
// itself, which is what makes the assertion meaningful rather than a readback
// of whatever the test just injected.
func viewOnlyTheme() *theme.Theme {
	return &theme.Theme{}
}

// TestThemedStyle_PageVariantDropsBorder verifies that the EditorPage variant
// renders with the borderless RichText.View style — no resting border, no focus
// ring — so the document reads like a web page.
func TestThemedStyle_PageVariantDropsBorder(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(viewOnlyTheme())

	e := NewEditor("e", MarkdownFlavor{})

	// Field (default) + focused → focus ring (2px).
	e.focused = true
	if got := e.themedStyle().BorderWidth; got != 2 {
		t.Fatalf("field+focused: BorderWidth = %d, want 2 (focus ring)", got)
	}

	// Page → borderless, even while focused (selection-to-copy keeps focus,
	// but the chrome must not reappear).
	e.SetVariant(theme.EditorPage)
	if got := e.themedStyle().BorderWidth; got != 0 {
		t.Fatalf("page: BorderWidth = %d, want 0 (borderless web-page look)", got)
	}

	// Back to Field, unfocused → resting border (1px).
	e.focused = false
	e.SetVariant(theme.EditorField)
	if got := e.themedStyle().BorderWidth; got != 1 {
		t.Fatalf("field+unfocused: BorderWidth = %d, want 1 (resting border)", got)
	}
}

// TestThemedStyle_ReadOnlyFieldKeepsBox is the regression this variant split
// exists for: a read-only Editor sitting in a form is still a FIELD, so it must
// keep its box. Before the split, SetEditable(false) silently swapped in the
// borderless page style and an empty read-only editor vanished into the
// surface behind it — invisible in the designer and in the running app.
func TestThemedStyle_ReadOnlyFieldKeepsBox(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(viewOnlyTheme())

	e := NewEditor("e", MarkdownFlavor{})
	e.SetEditable(false)
	if e.Variant() != theme.EditorField {
		t.Fatalf("SetEditable(false) changed Variant to %v; chrome is SetVariant's job", e.Variant())
	}
	if got := e.themedStyle().BorderWidth; got != 1 {
		t.Fatalf("read-only field: BorderWidth = %d, want 1 (a read-only field is still a field)", got)
	}
}

// TestThemedStyle_EditablePageStaysBorderless is the other half of the
// independence: Variant alone decides the chrome, so a Page the user can type
// into does not sprout a field box.
func TestThemedStyle_EditablePageStaysBorderless(t *testing.T) {
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	theme.SetTheme(viewOnlyTheme())

	e := NewEditor("e", MarkdownFlavor{})
	e.SetVariant(theme.EditorPage)
	if !e.Editable() {
		t.Fatal("new editor should start editable")
	}
	if got := e.themedStyle().BorderWidth; got != 0 {
		t.Fatalf("editable page: BorderWidth = %d, want 0 (the page is not a field)", got)
	}
}

// TestSetEditable_ClearsEmbedSelection verifies entering read-only mode drops
// the edit-only embed selection so it never paints the resize ring.
func TestSetEditable_ClearsEmbedSelection(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	e.selectedEmbedID = "img1"
	e.SetEditable(false)
	if e.selectedEmbedID != "" {
		t.Fatalf("selectedEmbedID = %q after SetEditable(false), want cleared", e.selectedEmbedID)
	}
}

// TestSetEditable_NoOpWhenUnchanged guards against a needless relayout when
// the mode doesn't actually change.
func TestSetEditable_NoOpWhenUnchanged(t *testing.T) {
	e := NewEditor("e", MarkdownFlavor{})
	if !e.Editable() {
		t.Fatal("new editor should start editable")
	}
	e.selectedEmbedID = "keep"
	e.SetEditable(true) // already editable → no state change
	if e.selectedEmbedID != "keep" {
		t.Fatalf("SetEditable(true) when already editable cleared state: %q", e.selectedEmbedID)
	}
}
