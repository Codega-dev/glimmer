package inputs

import (
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A .glimmer.go file, garnish's writer and the catalog's generated setters
// assign a Notice's Title, Body and Meta directly. The composed labels must
// follow those fields, or a generated notice reserves room for its text and
// paints nothing (Alert painted straight from its fields, so this is the
// contract the retirement inherited).
func TestNotice_DirectFieldWritesPaint(t *testing.T) {
	n := NewNotice("n", "")
	n.Title = "Select a widget"
	n.Body = "Its fields appear here."
	n.Meta = "now"
	n.Layout(render.Rect{W: 400, H: 80})

	if n.titleLabel.Text != "Select a widget" {
		t.Errorf("title label = %q, want the Title field", n.titleLabel.Text)
	}
	if n.bodyLabel.Text != "Its fields appear here." {
		t.Errorf("body label = %q, want the Body field", n.bodyLabel.Text)
	}
	if n.metaLabel.Text != "now" {
		t.Errorf("meta label = %q, want the Meta field", n.metaLabel.Text)
	}
	if got := n.BodyText(); got != "Its fields appear here." {
		t.Errorf("BodyText = %q, want the Body field", got)
	}

	// A later direct write is picked up without a setter call.
	n.Body = "Changed."
	if got := n.BodyText(); got != "Changed." {
		t.Errorf("BodyText after a direct write = %q, want %q", got, "Changed.")
	}
}

// With nothing posted, a list's single-message read is its first authored
// Notice: the form a .glimmer.go file declares a list's designed copy in.
func TestNotificationList_BodyTextReadsAnAuthoredNotice(t *testing.T) {
	l := NewNotificationList("l")
	if got := l.BodyText(); got != "" {
		t.Fatalf("empty list BodyText = %q, want \"\"", got)
	}
	l.AddNotice(NewNotice("l-notice", "Designed copy."))
	if got := l.BodyText(); got != "Designed copy." {
		t.Errorf("BodyText = %q, want the authored notice's body", got)
	}
	// A posted message is what the list shows first, so it wins.
	l.SetBody("Posted.")
	if got := l.BodyText(); got != "Posted." {
		t.Errorf("BodyText with a posted item = %q, want %q", got, "Posted.")
	}
}
