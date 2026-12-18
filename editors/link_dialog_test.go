package editors

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// newLinkDialogEditor builds a markdown editor laid out at 600x400, and
// closes any dialog it opens afterwards. It sets a theme because headless
// layout and paint read tokens: an empty Theme leaves the spacing grid at
// zero, so the dialog would collapse. editors cannot import themes (themes
// imports editors), so the light reference isn't reachable from here; this
// reuses the active theme when one is already set and otherwise installs a
// minimal one with a non-zero spacing grid.
func newLinkDialogEditor(t *testing.T, src string, links LinkSource) *Editor {
	t.Helper()
	prev := theme.Active()
	t.Cleanup(func() { theme.SetTheme(prev) })
	if prev.Tokens.SpacingBase == 0 {
		theme.SetTheme(&theme.Theme{Tokens: theme.Tokens{SpacingBase: 4}})
	}
	flavor := MarkdownFlavor{}
	if links != nil {
		flavor.Links = links
	}
	e := NewEditorFromSource("e", src, flavor)
	t.Cleanup(e.Close)
	e.SetEditable(true)
	e.Layout(render.Rect{X: 0, Y: 0, W: 600, H: 400})
	t.Cleanup(func() {
		if e.linkDialog != nil {
			e.linkDialog.Close()
			e.linkDialog = nil
		}
	})
	return e
}

// caretInLink parks a collapsed caret at offset 1 of the first linked leaf.
func caretInLink(t *testing.T, e *Editor) {
	t.Helper()
	for _, l := range LeavesInOrder(e.Doc) {
		if u, _ := l.Attr("linkURL").(string); u != "" {
			p := Position{NodeID: l.NodeID(), Offset: 1}
			e.Selection = Range{Anchor: p, Focus: p}
			return
		}
	}
	t.Fatal("no linked leaf")
}

// openLinkDialog opens the dialog and returns it, failing when it refused.
func openLinkDialog(t *testing.T, e *Editor) *LinkDialog {
	t.Helper()
	if !e.OpenLinkDialog() {
		t.Fatal("OpenLinkDialog returned false")
	}
	if e.linkDialog == nil {
		t.Fatal("OpenLinkDialog left linkDialog nil")
	}
	return e.linkDialog
}

// dialogField returns the dialog child widget with the id suffix.
func dialogField(t *testing.T, d *LinkDialog, suffix string) core.Widget {
	t.Helper()
	w := FindWidget(d, d.ID()+suffix)
	if w == nil {
		t.Fatalf("dialog has no child %q", d.ID()+suffix)
	}
	return w
}

// typeTarget types target into the combo's trigger and commits it, the way a
// user does: SetValue is documented not to fire SubscribeChanged, so a test
// that needs the dialog to react must go through the trigger.
func typeTarget(t *testing.T, c *inputs.ComboBox, target string) {
	t.Helper()
	c.Trigger().SetText(target)
	c.CommitPendingText()
	if got := c.Value(); got != target {
		t.Fatalf("target value = %q after typing %q", got, target)
	}
}

// fakeLinks is a host link source that also checks targets.
type fakeLinks struct {
	targets []LinkSuggestion
	broken  string
}

func (f fakeLinks) SuggestLinks(query string, limit int) []LinkSuggestion {
	var out []LinkSuggestion
	for _, s := range f.targets {
		if len(out) >= limit {
			break
		}
		out = append(out, s)
	}
	return out
}

func (f fakeLinks) CheckLink(target string) string {
	if target == f.broken {
		return "No page at " + target
	}
	return ""
}

func TestLinkDialogOpensOnLink(t *testing.T) {
	e := newLinkDialogEditor(t, "[a](u)", nil)
	caretInLink(t, e)
	d := openLinkDialog(t, e)
	if got, want := d.text.Text(), "a"; got != want {
		t.Errorf("text field = %q, want %q", got, want)
	}
	if got, want := d.target.Value(), "u"; got != want {
		t.Errorf("target field = %q, want %q", got, want)
	}
	if !d.remove.Enabled {
		t.Error("Remove is disabled in an existing link")
	}
	if !d.open.Enabled {
		t.Error("Open is disabled in an existing link")
	}
}

func TestLinkDialogApplyEditsLink(t *testing.T) {
	e := newLinkDialogEditor(t, "[a](u)", nil)
	caretInLink(t, e)
	d := openLinkDialog(t, e)
	typeTarget(t, d.target, "/v/")
	d.apply.TriggerClick()
	if got, want := e.Source(), "[a](/v/)"; got != want {
		t.Fatalf("after Apply Source = %q, want %q", got, want)
	}
	if !e.Undo() {
		t.Fatal("Undo returned false")
	}
	if got, want := e.Source(), "[a](u)"; got != want {
		t.Errorf("after one Undo Source = %q, want %q", got, want)
	}
}

func TestLinkDialogInsertsAtCaret(t *testing.T) {
	// The caret sits after "see " mid-document: a trailing space at the end of
	// the source would parse as a soft break and vanish from the leaf.
	e := newLinkDialogEditor(t, "see here", nil)
	leaf := LeavesInOrder(e.Doc)[0]
	p := Position{NodeID: leaf.NodeID(), Offset: 3}
	e.Selection = Range{Anchor: p, Focus: p}
	d := openLinkDialog(t, e)
	if d.apply.Enabled {
		t.Error("Apply is enabled with an empty target while inserting")
	}
	d.text.SetText("A")
	typeTarget(t, d.target, "/a/")
	if !d.apply.Enabled {
		t.Fatal("Apply is disabled with a target while inserting")
	}
	d.apply.TriggerClick()
	if got, want := e.Source(), "see[A](/a/) here"; got != want {
		t.Errorf("Source = %q, want %q", got, want)
	}
}

func TestLinkDialogRemove(t *testing.T) {
	e := newLinkDialogEditor(t, "[a](u)", nil)
	caretInLink(t, e)
	d := openLinkDialog(t, e)
	d.remove.TriggerClick()
	if got, want := e.Source(), "a"; got != want {
		t.Errorf("after Remove Source = %q, want %q", got, want)
	}
}

func TestLinkDialogOpenFollowsOldTarget(t *testing.T) {
	e := newLinkDialogEditor(t, "[a](u)", nil)
	var got []core.LinkTarget
	unsub := e.SubscribeLinkActivated(func(t core.LinkTarget) { got = append(got, t) })
	defer unsub()
	caretInLink(t, e)
	d := openLinkDialog(t, e)
	typeTarget(t, d.target, "/other/")
	d.open.TriggerClick()
	if len(got) != 1 {
		t.Fatalf("subscriber got %d activations, want 1", len(got))
	}
	if got[0].Href != "u" {
		t.Errorf("activated Href = %q, want %q (the target at open time)", got[0].Href, "u")
	}
	if d.Dialog.IsOpen() {
		t.Error("dialog still open after Open")
	}
	if src, want := e.Source(), "[a](u)"; src != want {
		t.Errorf("Open changed the document: %q, want %q", src, want)
	}
}

func TestLinkDialogShowsCheckLinkNotice(t *testing.T) {
	links := fakeLinks{broken: "/guides/setup/"}
	e := newLinkDialogEditor(t, "[a](/guides/setup/)", links)
	caretInLink(t, e)
	d := openLinkDialog(t, e)
	if !d.notice.IsVisible() {
		t.Fatal("notice hidden for a broken target")
	}
	if got, want := d.notice.BodyText(), "No page at /guides/setup/"; got != want {
		t.Errorf("notice body = %q, want %q", got, want)
	}
	typeTarget(t, d.target, "/elsewhere/")
	if d.notice.IsVisible() {
		t.Error("notice still shown for a target the checker accepts")
	}
}

func TestLinkDialogSuggestsFromSource(t *testing.T) {
	links := fakeLinks{targets: []LinkSuggestion{
		{Target: "/guides/setup/", Title: "Setup"},
		{Target: "/guides/deploy/", Title: "Deploy"},
	}}
	e := newLinkDialogEditor(t, "see ", links)
	leaf := LeavesInOrder(e.Doc)[0]
	p := Position{NodeID: leaf.NodeID(), Offset: leaf.RuneCount()}
	e.Selection = Range{Anchor: p, Focus: p}
	d := openLinkDialog(t, e)
	src, ok := dialogField(t, d, ".target").(*inputs.ComboBox)
	if !ok {
		t.Fatalf("%s.target is not a ComboBox", d.ID())
	}
	// The source answers whatever the combo asks; the adapter must forward the
	// host's targets through Query.
	sug := &linkSuggestionSource{src: links}
	var page []string
	sug.Query("", 0, 10, func(p data.Page[string], err error) {
		if err != nil {
			t.Fatalf("Query error: %v", err)
		}
		page = p.Items
	})
	if len(page) != 2 || page[0] != "/guides/setup/" || page[1] != "/guides/deploy/" {
		t.Errorf("Query returned %v, want the host's two targets", page)
	}
	if src == nil {
		t.Fatal("target combo is nil")
	}
	// A change to the target text re-queries the bound source and replaces the
	// dropdown's options with the host's targets.
	src.Trigger().SetText("/guides")
	if opts := src.Options(); len(opts) != 2 || opts[0] != "/guides/setup/" {
		t.Errorf("combo options = %v, want the source's targets", opts)
	}
}

func TestOpenLinkDialogRefusesTable(t *testing.T) {
	e := newLinkDialogEditor(t, "| h |\n| --- |\n| c |", nil)
	eb := firstEmbedLeaf(t, e)
	e.Selection = collapseAt(eb, 0)
	if e.OpenLinkDialog() {
		t.Error("OpenLinkDialog returned true with a table embed selected")
	}
	if e.linkDialog != nil {
		t.Error("OpenLinkDialog left a dialog behind on refusal")
	}
}
