package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// TestChat_TranscriptTextIsSelectable is the regression for a transcript the
// user could read but not copy: every row that renders text renders it
// selectable. The system notice is the one that bit — a configuration error
// ("set llmEndpoint in <path>") is exactly the line a user needs verbatim.
func TestChat_TranscriptTextIsSelectable(t *testing.T) {
	installChatTheme(t)

	c := NewChat("chat")
	c.AppendMessage(ChatRoleSystem, "No LLM endpoint configured — set llmEndpoint in settings.json")

	notice := noticeCardAt(c, 0).notice
	if notice == nil {
		t.Fatal("system row has no notice label")
	}
	if !notice.Selectable {
		t.Error("system notice text is not selectable")
	}

	// The registered ChatMessageView (editors' read-only editor) is
	// selectable by construction; the plain fallback must match it rather than
	// silently dropping selection for programs that don't import editors.
	if !newPlainMessageView("m", "assistant body").Selectable {
		t.Error("plain message body view is not selectable")
	}
}

// TestChat_SystemNoticeCopiesItsText walks the whole user path on the row from
// the report: lay the transcript out, select all of the notice, copy, and
// check the clipboard holds the message.
func TestChat_SystemNoticeCopiesItsText(t *testing.T) {
	installChatTheme(t)

	stub := clipboard.NewStubClipboard()
	clipboard.SetClipboardAPI(stub)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })

	const msg = "No LLM endpoint configured — set llmEndpoint (and llmModel) in settings.json"
	c := NewChat("chat")
	c.AppendMessage(ChatRoleSystem, msg)
	c.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 300})

	notice := noticeCardAt(c, 0).notice
	notice.OnKeyDown(&core.KeyEvent{Key: core.KeyA, Modifiers: core.ModCtrl})
	notice.OnKeyDown(&core.KeyEvent{Key: core.KeyC, Modifiers: core.ModCtrl})

	got, err := stub.Get()
	if err != nil {
		t.Fatalf("clipboard.Get error: %v", err)
	}
	if got != msg {
		t.Errorf("copied %q, want %q", got, msg)
	}
}
