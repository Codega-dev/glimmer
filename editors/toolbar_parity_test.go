package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/theme"
)

// TestFlavorCommands_MockupParity pins the editor-docs-redesign toolbar
// coverage each flavor offers: icon toggles for the inline marks it models
// (Bold / Italic / Underline, Strike + Code where the source format keeps
// them) with IsActive hooks so the bar highlights the caret's marks.
//
// Deliberately absent (no dead controls): Zoom, Print, Spellcheck,
// Paint-format, text/highlight color wells, link/comment, align + spacing
// menus, indent buttons, clear-formatting, and the Header/Footer/break
// inserts — none has an editor-model op behind it yet. Adding the button
// first would render a control that cannot function.
func TestFlavorCommands_MockupParity(t *testing.T) {
	marks := map[string]Command{}
	for _, c := range (MarkdownFlavor{}).Commands() {
		marks[c.Label] = c
	}
	for _, label := range []string{"Bold", "Italic", "Underline", "Strike", "Code"} {
		c, ok := marks[label]
		if !ok {
			t.Errorf("markdown toolbar lacks %s", label)
			continue
		}
		if c.Icon == "" {
			t.Errorf("markdown %s has no icon (toolbar density needs one)", label)
		}
		if c.IsActive == nil {
			t.Errorf("markdown %s has no IsActive hook", label)
		}
	}
	if got := marks["Underline"].Icon; got != theme.IconFormatUnderlined {
		t.Errorf("markdown Underline icon = %q, want format_underlined", got)
	}

	rt := map[string]Command{}
	for _, c := range (RichTextFlavor{}).Commands() {
		rt[c.Label] = c
	}
	for _, label := range []string{"Bold", "Italic", "Underline"} {
		c, ok := rt[label]
		if !ok {
			t.Errorf("richtext toolbar lacks %s", label)
			continue
		}
		if c.Icon == "" {
			t.Errorf("richtext %s has no icon (single-letter labels garble at 32dp)", label)
		}
		if c.IsActive == nil {
			t.Errorf("richtext %s has no IsActive hook", label)
		}
	}
}
