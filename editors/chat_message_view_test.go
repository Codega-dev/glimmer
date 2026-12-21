package editors

import (
	"context"
	"image/color"
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

func installChatThemeForTest(t *testing.T) {
	t.Helper()
	prev := theme.Active()
	on := color.RGBA{R: 0xe6, G: 0xe0, B: 0xe9, A: 0xff}
	theme.SetTheme(&theme.Theme{
		Tokens: theme.Tokens{
			Primary:               color.RGBA{R: 0xd0, G: 0xbc, B: 0xff, A: 0xff},
			OnPrimary:             on,
			OnSurface:             on,
			OnSurfaceVariant:      on,
			Surface:               color.RGBA{R: 0x21, G: 0x1f, B: 0x26, A: 0xff},
			SurfaceDim:            color.RGBA{R: 0x14, G: 0x12, B: 0x18, A: 0xff},
			SurfaceHighest:        color.RGBA{R: 0x36, G: 0x34, B: 0x3b, A: 0xff},
			ChatBubbleMaxWidthPct: 80,
			ChatInputMaxRows:      4,
		},
	})
	t.Cleanup(func() { theme.SetTheme(prev) })
}

// Chat message bodies render markdown without linting it: model output
// and tool JSON routinely contain underscores, asterisks, and trailing
// whitespace that would otherwise paint squiggles (and hover popups) over
// a read-only transcript.
func TestQuietMarkdownSkipsValidation(t *testing.T) {
	src := "HANDLER_ERROR *oops trailing "
	e := NewEditorFromSource("q", src, quietMarkdown{})

	if diags := (quietMarkdown{}).Validate(context.Background(), e.Doc); len(diags) != 0 {
		t.Errorf("quiet flavor diagnostics = %+v, want none", diags)
	}
	if diags := (MarkdownFlavor{}).Validate(context.Background(), e.Doc); len(diags) == 0 {
		t.Error("setup: MarkdownFlavor should flag markers and trailing space in this doc")
	}
}

func findEditorInWidget(w core.Widget) *Editor {
	if e, ok := w.(*Editor); ok {
		return e
	}
	for _, c := range w.Children() {
		if e := findEditorInWidget(c); e != nil {
			return e
		}
	}
	return nil
}

func TestChatMessageEditorSatisfiesChatLinkView(t *testing.T) {
	var _ inputs.ChatLinkView = (*Editor)(nil)

	installChatThemeForTest(t)

	c := inputs.NewChat("chat")
	c.AppendMessage(inputs.ChatRoleAssistant, "[x](https://example.test/)")

	ed := findEditorInWidget(c)
	if ed == nil {
		t.Fatal("no editor view found in chat")
	}

	msgID := c.Messages()[0].ID

	var gotID string
	var got core.LinkTarget
	n := 0
	unsub := c.SubscribeLinkActivated(func(id string, tg core.LinkTarget) {
		gotID = id
		got = tg
		n++
	})
	defer unsub()

	ed.activateLink("https://example.test/")

	if n != 1 {
		t.Fatalf("subscriber fired %d times, want 1", n)
	}
	if gotID != msgID {
		t.Errorf("messageID = %q, want %q", gotID, msgID)
	}
	if got.Href != "https://example.test/" {
		t.Errorf("href = %q, want https://example.test/", got.Href)
	}
	if got.Kind != core.LinkExternal {
		t.Errorf("kind = %v, want %v", got.Kind, core.LinkExternal)
	}
}
