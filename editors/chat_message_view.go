package editors

import (
	"context"

	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// quietMarkdown renders exactly like MarkdownFlavor but never validates:
// a chat transcript is read-only, so lint diagnostics (trailing-whitespace
// and unmatched-emphasis squiggles, plus their hover popups) would be
// noise painted over other people's text — and a model reply containing
// JSON, URLs, or code fences trips the emphasis heuristic constantly.
// Editors used for authoring keep validating; chat message bodies do not.
type quietMarkdown struct {
	MarkdownFlavor
}

// Validate implements Flavor by reporting nothing.
func (quietMarkdown) Validate(ctx context.Context, root Node) []Diagnostic {
	return nil
}

// Editor satisfies inputs.ChatMessageView via SetSource, so the chat
// widget can render message bodies with the markdown editor.
var _ inputs.ChatMessageView = (*Editor)(nil)

// init upgrades inputs.Chat message bodies from the plain-text fallback to
// read-only markdown editors. Registration lives here (not in inputs)
// because editors already imports inputs — the reverse import would cycle.
// Any program that imports editors gets markdown chat transcripts
// automatically; one that doesn't keeps the plain fallback.
func init() {
	inputs.RegisterChatMessageView(func(id, markdown string) inputs.ChatMessageView {
		e := NewEditorFromSource(id, markdown, quietMarkdown{})
		e.SetEditable(false)
		// Page, not Field: the Chat bubble already frames the message, so a
		// field box around the body would be a second frame inside the first.
		e.SetVariant(theme.EditorPage)
		// The Page style carries a full-page reading margin (the text-field pad,
		// 16/12) so a page editor can toggle edit/read without reflowing. A chat
		// message body already sits inside the bubble + row spacing the Chat
		// widget provides, so that margin double-pads and reads as a huge
		// surround. Tighten it to one grid unit; the bubble owns the rest.
		// ResolveStyle keeps Page's colours (only a non-zero Padding wins).
		tk := theme.Active().Tokens
		e.SetStyle(&render.Style{Padding: render.Box{
			Left: tk.Space(1), Top: tk.Space(1), Right: tk.Space(1), Bottom: tk.Space(1),
		}})
		return e
	})
}
