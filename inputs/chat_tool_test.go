package inputs

import (
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/render"
)

// A tool row carrying Detail renders one compact accordion whose head is
// the tool line: no separate chip, no "Detail" caption. It starts
// collapsed so a tool-heavy transcript stays scannable, expands on head
// click into its collapsible body, and collapses again on the next click.
// Folding reflows the transcript so rows below move with it.
func TestChat_ToolRowWithDetailExpandsAndCollapses(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleTool, "ran tests")
	c.SetMessage(idx, ChatMessage{
		Role:   ChatRoleTool,
		Text:   "ran tests",
		Detail: "output log line 1\noutput log line 2",
		Meta:   map[string]string{"status": "done"},
	})
	c.Layout(render.Rect{X: 0, Y: 0, W: 480, H: 2000})

	row := toolCardAt(c, idx)
	if row.chip.IsVisible() {
		t.Fatal("detailed tool row keeps a separate chip — the head is the tool line")
	}
	if !row.detail.IsVisible() {
		t.Fatal("tool row with Detail has no collapsible section")
	}
	if row.detail.Expanded {
		t.Fatal("tool detail should start collapsed so a tool-heavy transcript stays scannable")
	}
	if got := row.detail.Title; got != "ran tests (done)" {
		t.Fatalf("section head = %q, want status suffix %q", got, "ran tests (done)")
	}
	if !row.detail.Compact {
		t.Error("tool section is not compact — the head dwarfs the old chip row")
	}
	collapsedH := transcriptContentH(c)

	row.detail.Toggle()
	if !row.detail.Expanded {
		t.Fatal("head click did not expand the tool detail section")
	}
	if transcriptContentH(c) <= collapsedH {
		t.Fatalf("expanding tool detail left contentH at %d (was %d); transcript did not reflow", transcriptContentH(c), collapsedH)
	}

	row.detail.Toggle()
	if row.detail.Expanded {
		t.Fatal("second head click did not collapse the tool detail section")
	}
	if transcriptContentH(c) != collapsedH {
		t.Fatalf("collapsing tool detail left contentH at %d, want %d", transcriptContentH(c), collapsedH)
	}
}

// A tool row without Detail is the compact chip only: no section, no
// click affordance.
func TestChat_ToolRowWithoutDetailHasNoSection(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleTool, "ran tests")

	row := toolCardAt(c, idx)
	if row.detail.IsVisible() {
		t.Error("tool row without Detail should not build a detail section")
	}
	if !row.chip.IsVisible() {
		t.Fatal("tool row without Detail should keep its chip")
	}
	if row.chip.Clickable {
		t.Error("tool chip without Detail should not be clickable (no dead controls)")
	}
}

// SetMessage replaces text, detail and meta together: the head label, the
// detail body and the status suffix all follow; adding a detail swaps the
// chip for the section, and removing it swaps back.
func TestChat_SetMessageUpdatesDetailAndMeta(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleTool, "ran tests")

	c.SetMessage(idx, ChatMessage{
		Role:   ChatRoleTool,
		Text:   "ran tests",
		Detail: "first output",
		Meta:   map[string]string{"status": "running"},
	})
	msgs := c.Messages()
	if msgs[idx].Detail != "first output" {
		t.Errorf("detail = %q, want %q", msgs[idx].Detail, "first output")
	}
	if msgs[idx].Meta["status"] != "running" {
		t.Errorf("meta = %#v, want status=running", msgs[idx].Meta)
	}
	row := toolCardAt(c, idx)
	if !row.detail.IsVisible() {
		t.Fatal("SetMessage with Detail did not build the detail section")
	}
	if row.chip.IsVisible() {
		t.Fatal("detailed tool row keeps a chip beside its headed section")
	}
	if got := row.detail.Title; got != "ran tests (running)" {
		t.Errorf("section head = %q, want status suffix", got)
	}

	c.SetMessage(idx, ChatMessage{Role: ChatRoleTool, Text: "ran tests updated"})
	msgs = c.Messages()
	if msgs[idx].Text != "ran tests updated" {
		t.Errorf("text = %q, want replacement", msgs[idx].Text)
	}
	if msgs[idx].Detail != "" || len(msgs[idx].Meta) != 0 {
		t.Errorf("detail/meta not cleared: %+v", msgs[idx])
	}
	row = toolCardAt(c, idx)
	if row.detail.IsVisible() {
		t.Error("SetMessage clearing Detail should remove the detail section")
	}
	if !row.chip.IsVisible() {
		t.Fatal("cleared tool row did not rebuild its chip")
	}
	if got := row.chip.Text; got != "ran tests updated" {
		t.Errorf("chip text = %q, want plain first line without suffix", got)
	}

	// Out-of-range indices are ignored, not panics.
	c.SetMessage(-1, ChatMessage{Text: "x"})
	c.SetMessage(len(c.Messages()), ChatMessage{Text: "x"})
}

// The tool call lives in the head and stays there: the head shows only
// the tool line (name + status, never the Detail body), and the body shows
// only the output — across status updates and re-pages.
func TestChat_ToolCallStaysInHeadBodyHoldsOutput(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleTool, "mci_status")
	c.SetMessage(idx, ChatMessage{
		Role:   ChatRoleTool,
		Text:   "mci_status",
		Detail: "output line 1\noutput line 2",
		Meta:   map[string]string{"status": "running"},
	})
	row := toolCardAt(c, idx)
	if got := row.detail.Title; got != "mci_status (running)" {
		t.Fatalf("head = %q, want the tool call line", got)
	}
	if strings.Contains(row.detail.Title, "output") {
		t.Fatalf("head = %q, want the call only — results live in the body", row.detail.Title)
	}
	if src, ok := row.detailView.(interface{ Source() string }); ok {
		got := src.Source()
		if !strings.Contains(got, "output line 1") || !strings.Contains(got, "output line 2") {
			t.Fatalf("body = %q, want only the output", got)
		}
		if strings.Contains(got, "mci_status") {
			t.Fatalf("body = %q, want the output without the tool call", got)
		}
	} else if row.detailView == nil {
		t.Fatal("detailed tool row has no body view")
	}

	// A status flip rewrites the head suffix in place; the body is untouched
	// and the section keeps whatever open state the reader chose.
	row.detail.SetExpanded(true)
	c.SetMessage(idx, ChatMessage{
		Role:   ChatRoleTool,
		Text:   "mci_status",
		Detail: "output line 1\noutput line 2",
		Meta:   map[string]string{"status": "done"},
	})
	if got := row.detail.Title; got != "mci_status (done)" {
		t.Fatalf("head = %q, want the call with the new status", got)
	}
	if src, ok := row.detailView.(interface{ Source() string }); ok {
		if got := src.Source(); !strings.Contains(got, "output line 1") || !strings.Contains(got, "output line 2") {
			t.Fatalf("body = %q, want the output unchanged", got)
		}
	}
	if !row.detail.Expanded {
		t.Fatal("status update collapsed the open section; stream updates must not move the reader")
	}
}

// SetMessageText keeps its contract: it replaces the text and preserves the
// detail, meta and status suffix a SetMessage installed.
func TestChat_SetMessageTextPreservesDetailAndMeta(t *testing.T) {
	installChatTheme(t)
	c := NewChat("chat")
	idx := c.AppendMessage(ChatRoleTool, "ran tests")
	c.SetMessage(idx, ChatMessage{
		Role:   ChatRoleTool,
		Text:   "ran tests",
		Detail: "output body",
		Meta:   map[string]string{"status": "done"},
	})

	c.SetMessageText(idx, "ran tests streaming")
	msgs := c.Messages()
	if msgs[idx].Text != "ran tests streaming" {
		t.Fatalf("text = %q, want streamed replacement", msgs[idx].Text)
	}
	if msgs[idx].Detail != "output body" || msgs[idx].Meta["status"] != "done" {
		t.Fatalf("SetMessageText dropped detail/meta: %+v", msgs[idx])
	}
	if got := toolCardAt(c, idx).detail.Title; got != "ran tests streaming (done)" {
		t.Errorf("section head = %q, want refreshed text with kept suffix", got)
	}
}
