package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
)

// fakeClipboard is a ClipboardAPI that also implements the optional
// clipboard.ImageReader, so a test can put an image on the "OS" clipboard.
type fakeClipboard struct {
	text  string
	image []byte
	ext   string
}

func (f *fakeClipboard) Get() (string, error) { return f.text, nil }
func (f *fakeClipboard) Set(s string) error   { f.text = s; return nil }
func (f *fakeClipboard) GetImage() ([]byte, string, bool) {
	if len(f.image) == 0 {
		return nil, "", false
	}
	return f.image, f.ext, true
}

// textOnlyClipboard omits GetImage entirely — the shape of a wasm or
// stub adapter, which must still paste text.
type textOnlyClipboard struct{ text string }

func (t *textOnlyClipboard) Get() (string, error) { return t.text, nil }
func (t *textOnlyClipboard) Set(s string) error   { t.text = s; return nil }

func installClipboard(t *testing.T, c clipboard.ClipboardAPI) {
	t.Helper()
	clipboard.SetClipboardAPI(c)
	t.Cleanup(func() { clipboard.SetClipboardAPI(nil) })
}

func pasteInto(in *TextInput) {
	in.Base().OnKeyDown(&core.KeyEvent{Key: core.KeyV, Modifiers: core.ModCtrl})
}

// Copying a screenshot leaves both an image and a text rendering on the
// clipboard, so the image branch has to claim Ctrl+V before the text one
// runs — otherwise the user gets a wall of pasted text.
func TestChat_PasteImageStagesAttachmentAndInsertsNoText(t *testing.T) {
	installChatTheme(t)
	installClipboard(t, &fakeClipboard{text: "some text too", image: []byte("\x89PNG-bytes"), ext: "png"})
	c := NewChat("chat")

	pasteInto(c.input)

	atts := c.Attachments()
	if len(atts) != 1 {
		t.Fatalf("staged attachments = %d, want 1", len(atts))
	}
	if atts[0].Name != "pasted-image-1.png" {
		t.Errorf("attachment name = %q", atts[0].Name)
	}
	if atts[0].MIME != "image/png" {
		t.Errorf("attachment MIME = %q, want image/png", atts[0].MIME)
	}
	if string(atts[0].Data) != "\x89PNG-bytes" {
		t.Errorf("attachment data = %q; bytes must survive verbatim", atts[0].Data)
	}
	if got := c.input.Text(); got != "" {
		t.Errorf("image paste also inserted text %q", got)
	}
	if n := len(c.strip.chips); n != 1 {
		t.Errorf("composer chips = %d, want 1", n)
	}
}

// With no image on the clipboard the paste must fall through to text,
// including for an adapter that cannot read images at all.
func TestChat_PasteWithoutImageFallsBackToText(t *testing.T) {
	installChatTheme(t)
	for _, tc := range []struct {
		name string
		cb   clipboard.ClipboardAPI
	}{
		{"image-capable adapter, no image on clipboard", &fakeClipboard{text: "plain text"}},
		{"adapter with no image support at all", &textOnlyClipboard{text: "plain text"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			installClipboard(t, tc.cb)
			c := NewChat("chat")

			pasteInto(c.input)

			if n := len(c.Attachments()); n != 0 {
				t.Errorf("staged %d attachments with no image on the clipboard", n)
			}
			if got := c.input.Text(); got != "plain text" {
				t.Errorf("input = %q, want the pasted text", got)
			}
		})
	}
}

// Two pastes in one session must not collide on a filename.
func TestChat_PastedAttachmentNamesAreUnique(t *testing.T) {
	installChatTheme(t)
	installClipboard(t, &fakeClipboard{image: []byte("png"), ext: "png"})
	c := NewChat("chat")

	pasteInto(c.input)
	pasteInto(c.input)

	atts := c.Attachments()
	if len(atts) != 2 {
		t.Fatalf("staged attachments = %d, want 2", len(atts))
	}
	if atts[0].Name == atts[1].Name {
		t.Fatalf("both attachments named %q", atts[0].Name)
	}
}

// Sending delivers the staged attachments with the text and empties the
// composer strip, so the next message does not re-send them.
func TestChat_SendDeliversAttachmentsAndClearsStrip(t *testing.T) {
	installChatTheme(t)
	installClipboard(t, &fakeClipboard{image: []byte("png"), ext: "png"})
	c := NewChat("chat")

	var got []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { got = append(got, sub) })

	pasteInto(c.input)
	c.input.SetText("what is this?")
	pressEnter(t, c.input, 0)

	if len(got) != 1 {
		t.Fatalf("send events = %d, want 1", len(got))
	}
	if got[0].Text != "what is this?" || len(got[0].Attachments) != 1 {
		t.Fatalf("submission = %+v, want text plus one attachment", got[0])
	}
	if n := len(c.Attachments()); n != 0 {
		t.Errorf("composer still holds %d attachments after send", n)
	}
	if n := len(c.strip.chips); n != 0 {
		t.Errorf("composer still shows %d chips after send", n)
	}
}

// A pasted screenshot with no words is still a question, so attachments
// alone submit — while a truly empty composer stays silent.
func TestChat_AttachmentAloneSendsButEmptyComposerDoesNot(t *testing.T) {
	installChatTheme(t)
	installClipboard(t, &fakeClipboard{image: []byte("png"), ext: "png"})
	c := NewChat("chat")

	var got []ChatSubmission
	c.SubscribeSend(func(sub ChatSubmission) { got = append(got, sub) })

	// Nothing staged, nothing typed: no send.
	pressEnter(t, c.input, 0)
	if len(got) != 0 {
		t.Fatalf("empty composer fired send: %+v", got)
	}

	pasteInto(c.input)
	pressEnter(t, c.input, 0)

	if len(got) != 1 || got[0].Text != "" || len(got[0].Attachments) != 1 {
		t.Fatalf("attachment-only submission = %+v", got)
	}
}

// The composer chip's delete affordance drops that attachment.
func TestChat_RemovingStagedAttachmentDropsIt(t *testing.T) {
	installChatTheme(t)
	installClipboard(t, &fakeClipboard{image: []byte("png"), ext: "png"})
	c := NewChat("chat")

	pasteInto(c.input)
	pasteInto(c.input)
	first := c.Attachments()[0].Name

	// onRemove is what each chip's ✕ invokes; going through it exercises
	// the wiring rather than the chat method behind it.
	if c.strip.onRemove == nil {
		t.Fatal("composer chips have no remove handler wired")
	}
	c.strip.onRemove(0)

	if n := len(c.Attachments()); n != 1 {
		t.Fatalf("attachments after remove = %d, want 1", n)
	}
	if c.Attachments()[0].Name == first {
		t.Error("remove dropped the wrong attachment")
	}
	if n := len(c.strip.chips); n != 1 {
		t.Errorf("chips after remove = %d, want 1", n)
	}
}

// A sent message keeps its attachments as a record: chips render on the
// bubble, and they carry no delete affordance (no dead controls).
func TestChat_SentMessageShowsNonDeletableAttachmentChips(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	att := ChatAttachment{Name: "pasted-image-1.png", MIME: "image/png", Data: []byte("png")}
	c.AppendMessage(ChatRoleUser, "look at this", att)
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 600})

	row := msgCard(c, 0)
	chips := row.strip.chips
	if len(chips) != 1 {
		t.Fatalf("bubble chips = %d, want 1", len(chips))
	}
	if chips[0].Text != "pasted-image-1.png" {
		t.Errorf("chip label = %q", chips[0].Text)
	}
	if chips[0].Deletable {
		t.Error("a sent attachment must not offer a delete affordance")
	}
	if got := c.Messages()[0].Attachments; len(got) != 1 {
		t.Errorf("message lost its attachments: %+v", got)
	}
	// The chip must sit inside the bubble it belongs to.
	cb, bb := chips[0].Bounds(), row.bubble.Bounds()
	if cb.X < bb.X || cb.Y < bb.Y || cb.Right() > bb.Right() || cb.Bottom() > bb.Bottom() {
		t.Errorf("chip bounds %+v escape bubble %+v", cb, bb)
	}
}

// A message with no attachments must not gain height from the empty strip.
func TestChat_NoAttachmentsCostsNoBubbleHeight(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	c.AppendMessage(ChatRoleUser, "plain")
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 600})

	card := msgCard(c, 0)
	if h := card.strip.Measure(render.Constraints{MaxW: 200}).H; h != 0 {
		t.Fatalf("empty attachment strip claimed %d px", h)
	}
	if card.strip.IsVisible() {
		t.Fatal("empty attachment strip is visible, so it would still take a gap")
	}
	if n := len(card.strip.chips); n != 0 {
		t.Fatalf("empty message has %d chips", n)
	}
}
