package inputs

import "testing"

// The colour picker's glimmer files name ColorPreview and SwatchPicker, which
// have no catalog entries. The generated preview table is how the designer
// builds the real widgets for those calls. Literal-only calls ignore the
// receiver-id parameter.
func TestGlimmerFileBuilders_ColorPickerPrimitives(t *testing.T) {
	table := GlimmerFileBuilders()
	if w, ok := table[`NewColorPreview("colorpicker-preview")`]; !ok {
		t.Error("no preview builder for NewColorPreview")
	} else if _, ok := w("").(*ColorPreview); !ok {
		t.Errorf("NewColorPreview builder returned %T, want *ColorPreview", w(""))
	}
	if w, ok := table[`NewSwatchPicker("colorpicker-swatches")`]; !ok {
		t.Error("no preview builder for NewSwatchPicker")
	} else if _, ok := w("").(*SwatchPicker); !ok {
		t.Errorf("NewSwatchPicker builder returned %T, want *SwatchPicker", w(""))
	}
}

// Receiver-id calls (chat and message card) become parameterised builders:
// the key keeps the receiver spelling, the built widget's id equals the
// passed receiver id plus the suffix.
func TestGlimmerFileBuilders_ReceiverID(t *testing.T) {
	table := GlimmerFileBuilders()
	for _, tc := range []struct {
		key    string
		recvID string
		wantID string
	}{
		{`newChatAttachmentStrip(chat.ID() + ".composer.attachments")`, "chat", "chat.composer.attachments"},
		{`NewCircularProgress(chat.ID() + ".composer.busy")`, "chat", "chat.composer.busy"},
		{`newChatBubbleRow(chatMessageCard.ID() + ".row")`, "chatMessageCard", "chatMessageCard.row"},
		{`newChatAttachmentStrip(chatMessageCard.ID() + ".bubble.attachments")`, "chatMessageCard", "chatMessageCard.bubble.attachments"},
		{`newChatMessageView(chatMessageCard.ID()+".view", "")`, "chatMessageCard", "chatMessageCard.view"},
	} {
		build, ok := table[tc.key]
		if !ok {
			t.Errorf("no preview builder for %s", tc.key)
			continue
		}
		w := build(tc.recvID)
		if w == nil {
			t.Errorf("builder for %s returned nil", tc.key)
			continue
		}
		if w.ID() != tc.wantID {
			t.Errorf("builder for %s: id = %q, want %q", tc.key, w.ID(), tc.wantID)
		}
	}
	if w := table[`newChatAttachmentStrip(chat.ID() + ".composer.attachments")`]("chat"); w == nil {
		t.Error("attachment strip builder returned nil")
	} else if _, ok := w.(*chatAttachmentStrip); !ok {
		t.Errorf("attachment strip builder returned %T, want *chatAttachmentStrip", w)
	}
	if w := table[`NewCircularProgress(chat.ID() + ".composer.busy")`]("chat"); w == nil {
		t.Error("spinner builder returned nil")
	} else if _, ok := w.(*ProgressBar); !ok {
		t.Errorf("spinner builder returned %T, want *ProgressBar", w)
	}
}
