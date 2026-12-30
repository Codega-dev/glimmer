package inputs

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/glimmer/clipboard"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// ChatAttachment is a file staged with a message — currently images
// pasted from the OS clipboard.
//
// Data holds the bytes still encoded. Chat never decodes or renders them,
// it only names them, so a consumer can hand the exact bytes it was given
// to an upload or an LLM request without a re-encode changing them.
type ChatAttachment struct {
	Name string // display name, e.g. "pasted-image-1.png"
	MIME string // e.g. "image/png"
	Data []byte // encoded bytes, as they came off the clipboard
}

// mimeForExt maps a clipboard image extension to its MIME type. Only the
// spellings that differ from "image/<ext>" need an entry.
var mimeForExt = map[string]string{"jpg": "image/jpeg", "jpeg": "image/jpeg", "svg": "image/svg+xml"}

// attachmentMIME returns the MIME type for an image extension.
func attachmentMIME(ext string) string {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	if m, ok := mimeForExt[ext]; ok {
		return m
	}
	return "image/" + ext
}

// Attach stages an attachment on the composer: it shows as a removable
// chip above the input and rides along with the next send.
func (c *Chat) Attach(a ChatAttachment) {
	c.pending = append(c.pending, a)
	c.refreshAttachments()
}

// Attachments returns the attachments currently staged on the composer.
func (c *Chat) Attachments() []ChatAttachment {
	return append([]ChatAttachment(nil), c.pending...)
}

// ClearAttachments drops every staged attachment without sending.
func (c *Chat) ClearAttachments() {
	if len(c.pending) == 0 {
		return
	}
	c.pending = nil
	c.refreshAttachments()
}

// removeAttachment drops the attachment at index — the composer chip's
// delete affordance.
func (c *Chat) removeAttachment(i int) {
	if i < 0 || i >= len(c.pending) {
		return
	}
	c.pending = append(c.pending[:i:i], c.pending[i+1:]...)
	c.refreshAttachments()
}

// pasteClipboardImage stages the OS clipboard's image as an attachment,
// reporting whether it claimed the paste. Returns false when the
// clipboard holds no image (or no adapter supports reading one), which
// is what lets the composer fall through to an ordinary text paste.
// Mirrors Editor.pasteClipboardImage.
func (c *Chat) pasteClipboardImage() bool {
	data, ext, ok := clipboard.GetClipboardImage()
	if !ok || len(data) == 0 {
		return false
	}
	if ext == "" {
		ext = "png" // an adapter that reports an image but no format gave us PNG
	}
	c.attachSeq++
	c.Attach(ChatAttachment{
		Name: fmt.Sprintf("pasted-image-%d.%s", c.attachSeq, ext),
		MIME: attachmentMIME(ext),
		Data: data,
	})
	return true
}

// chatAttachmentStrip is a wrapping row of attachment chips: left to right,
// Space(1) apart, wrapping to a new row Space(1) below (layout.WrapLayout).
// The owner chose the wrapping row on 2026-11-17, replacing one chip per
// line, so short names share a line in the composer and in a sent bubble.
// A chip keeps its whole label as its minimum width, which a measure
// constraint cannot shrink, so the strip's owner (Chat.Layout for the
// composer, chatBubbleRow for a sent message) caps every chip at the strip's
// width through fitChips before measuring: a name longer than the strip is
// held to that width (the label clips) and takes a row of its own, and no
// chip is ever wider than the strip.
//
// **invariant:** the strip holds exactly one chip per attachment passed
// to setAttachments, in the same order, so a chip's index addresses the
// attachment it names.
type chatAttachmentStrip struct {
	*core.BaseWidget
	chips []*Chip
	// maxW is the width fitChips last capped the chips at; zero is no cap.
	maxW int
	// onRemove, when set, makes every chip deletable and reports the
	// index dismissed. Left nil for a sent message, whose attachments are
	// a record and can no longer be taken back (no dead controls).
	onRemove func(index int)
}

func newChatAttachmentStrip(id string) *chatAttachmentStrip {
	s := &chatAttachmentStrip{BaseWidget: core.NewBaseWidget(id)}
	s.SetSelf(s)
	s.SetStretch(1, 0)
	sp := theme.Active().Tokens.Space(theme.GapUnitTight)
	s.SetLayout(layout.NewWrapLayout(sp, sp))
	return s
}

// setAttachments rebuilds the chip row to match atts.
func (s *chatAttachmentStrip) setAttachments(atts []ChatAttachment) {
	for _, c := range s.chips {
		s.RemoveChild(c)
	}
	s.chips = nil
	for i, a := range atts {
		chip := NewChip(fmt.Sprintf("%s.%d", s.ID(), i), a.Name)
		chip.ChipSize = ChipSizeSmall
		chip.Icon = theme.IconImage
		if s.onRemove != nil {
			chip.Deletable = true
			idx := i // captured per chip: the handler outlives the loop
			chip.SubscribeDeleted(func() { s.onRemove(idx) })
		}
		chip.Hints.Max.W = s.maxW
		s.chips = append(s.chips, chip)
		s.AddChild(chip)
	}
	s.Repaint()
}

// fitChips caps every chip at w, the width the strip will be laid out at
// (zero or less lifts the cap), so WrapLayout never places a chip wider than
// the strip. setAttachments applies the same cap to chips it builds later.
func (s *chatAttachmentStrip) fitChips(w int) {
	s.maxW = max(0, w)
	for _, c := range s.chips {
		c.SetMaxSize(s.maxW, c.Hints.Max.H)
	}
}
