package editors

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

var hostFlavor = MarkdownFlavor{FrontMatter: true}

// hostEditor builds an editor whose host checker is the fake fetch.
func hostEditor(src string, fetch HostFetch, opts HostValidatorOptions) *Editor {
	e := NewEditorFromSource("e", src, hostFlavor)
	opts.Flavor = hostFlavor
	if opts.Delay == 0 {
		opts.Delay = -1
	}
	e.AddValidator(HostValidator(fetch, opts))
	return e
}

func fixed(ds ...HostDiagnostic) HostFetch {
	return func(context.Context, HostRequest) ([]HostDiagnostic, error) { return ds, nil }
}

// rangeText returns the characters a body diagnostic covers within one leaf.
func rangeText(t *testing.T, e *Editor, d Diagnostic) string {
	t.Helper()
	a, f := d.Range.Anchor, d.Range.Focus
	n := FindNode(e.Doc, a.NodeID)
	if n == nil {
		t.Fatalf("anchor node %q not found", a.NodeID)
	}
	if a.NodeID != f.NodeID {
		return "<spans nodes>"
	}
	return string([]rune(n.Text())[a.Offset:f.Offset])
}

func TestHostValidator_ThirdIdenticalLinkGetsOccurrenceTwo(t *testing.T) {
	e := hostEditor("[one](/same) [two](/same) [three](/same)",
		fixed(HostDiagnostic{Severity: SeverityError, Message: "broken",
			Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/same", Occurrence: 2}}), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	if len(e.Diagnostics) != 1 {
		t.Fatalf("diagnostics %+v", e.Diagnostics)
	}
	d := e.Diagnostics[0]
	if !d.InBody() || rangeText(t, e, d) != "three" || d.Source != HostSource || d.Severity != SeverityError {
		t.Fatalf("diagnostic %+v covers %q", d, rangeText(t, e, d))
	}
}

func TestHostValidator_ImageOccurrenceCountsApartFromLinks(t *testing.T) {
	e := hostEditor("[a](/x) ![one](/x) text ![two](/x)\n",
		fixed(HostDiagnostic{Severity: SeverityError, Message: "missing",
			Anchor: HostAnchor{Kind: HostAnchorImage, Target: "/x", Occurrence: 1}}), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	if len(e.Diagnostics) != 1 || !e.Diagnostics[0].InBody() {
		t.Fatalf("diagnostics %+v", e.Diagnostics)
	}
	eb, _ := FindNode(e.Doc, e.Diagnostics[0].Range.Anchor.NodeID).(*EmbedNode)
	if eb == nil || eb.Attr("alt") != "two" {
		t.Fatalf("anchored on %v, want the second image", FindNode(e.Doc, e.Diagnostics[0].Range.Anchor.NodeID))
	}
}

func TestHostValidator_LongAddressCutShort(t *testing.T) {
	e := hostEditor("![one](data:image/png;base64,AAAA) ![other](data:image/gif;base64,AAAA) ![two](data:image/png;base64,AABB)\n",
		fixed(
			HostDiagnostic{Message: "in the text", Anchor: HostAnchor{Kind: HostAnchorImage, Target: "data:image/png;base64,AA…", Occurrence: 1}},
			HostDiagnostic{Message: "no such", Anchor: HostAnchor{Kind: HostAnchorImage, Target: "data:image/png;base64,AA"}},
		), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	if len(e.Diagnostics) != 2 {
		t.Fatalf("diagnostics %+v", e.Diagnostics)
	}
	for _, d := range e.Diagnostics {
		if d.Message == "no such" {
			if !d.WholeFile {
				t.Errorf("an address that is not in the page is anchored: %+v", d)
			}
			continue
		}
		if eb, _ := FindNode(e.Doc, d.Range.Anchor.NodeID).(*EmbedNode); eb == nil || eb.Attr("alt") != "two" {
			t.Errorf("anchored on %v, want the second PNG", eb)
		}
	}
}

func TestHostValidator_TableCellLinksCountAndAnchorOnTheTable(t *testing.T) {
	src := "[a](/x)\n\n| H |\n| --- |\n| [b](/x) |\n"
	e := hostEditor(src, fixed(HostDiagnostic{Message: "m",
		Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/x", Occurrence: 1},
		Fixes:  []HostFix{{Label: "Use /y", Replace: "/y"}}}), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	d := e.Diagnostics[0]
	if _, ok := FindNode(e.Doc, d.Range.Anchor.NodeID).(*EmbedNode); !ok || len(d.Fixes) != 1 {
		t.Fatalf("diagnostic %+v, want one on the table with a fix", d)
	}
	d.Fixes[0].Apply(e)
	got := e.Source()
	if !strings.Contains(got, "[b](/y)") || !strings.Contains(got, "[a](/x)") {
		t.Fatalf("source %q", got)
	}
}

func TestHostValidator_FrontMatterKey(t *testing.T) {
	e := hostEditor("---\ntitle: T\nowner: x\n---\nBody\n",
		fixed(HostDiagnostic{Severity: SeverityWarning, Message: "owner unknown",
			Anchor: HostAnchor{Kind: HostAnchorKey, Key: "owner"}}), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	d := e.Diagnostics[0]
	if d.MetaKey != "owner" || d.WholeFile || d.InBody() || d.Severity != SeverityWarning {
		t.Fatalf("diagnostic %+v", d)
	}
}

func TestHostValidator_WholeFile(t *testing.T) {
	e := hostEditor("Body\n", fixed(HostDiagnostic{Severity: SeverityError, Message: "no title"}), HostValidatorOptions{Source: "x.rules"})
	defer e.Close()
	e.ValidateNow()
	d := e.Diagnostics[0]
	if !d.WholeFile || d.MetaKey != "" || d.Source != "x.rules" {
		t.Fatalf("diagnostic %+v", d)
	}
}

func TestHostValidator_MissingAnchorFallsBackToWholeFileWithoutFixes(t *testing.T) {
	e := hostEditor("[a](/x)\n", fixed(
		HostDiagnostic{Message: "gone link", Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/nope"},
			Fixes: []HostFix{{Label: "f", Replace: "/y"}}},
		HostDiagnostic{Message: "too far", Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/x", Occurrence: 1}},
		HostDiagnostic{Message: "no image", Anchor: HostAnchor{Kind: HostAnchorImage, Target: "/x"}},
		HostDiagnostic{Message: "empty key", Anchor: HostAnchor{Kind: HostAnchorKey}},
	), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	if len(e.Diagnostics) != 4 {
		t.Fatalf("diagnostics %+v", e.Diagnostics)
	}
	for _, d := range e.Diagnostics {
		if !d.WholeFile || len(d.Fixes) != 0 {
			t.Errorf("%q: %+v, want whole-file without fixes", d.Message, d)
		}
	}
}

func TestHostValidator_LinkFixRewritesOnlyThatLinkAndUndoes(t *testing.T) {
	e := hostEditor("[one](/same) and [**two**](/same) and [three](/same)\n",
		fixed(HostDiagnostic{Severity: SeverityError, Message: "broken",
			Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/same", Occurrence: 1},
			Fixes:  []HostFix{{Label: "Change to /fixed", Replace: "/fixed"}}}), HostValidatorOptions{})
	defer e.Close()
	before := e.Source()
	e.ValidateNow()
	fixes := e.Diagnostics[0].Fixes
	if len(fixes) != 1 || fixes[0].Label != "Change to /fixed" {
		t.Fatalf("fixes %+v", fixes)
	}
	fixes[0].Apply(e)
	want := "[one](/same) and [**two**](/fixed) and [three](/same)"
	if got := e.Source(); got != want {
		t.Fatalf("after fix %q, want %q", got, want)
	}
	if !e.Undo() || e.Source() != before {
		t.Fatalf("one Undo should restore %q, got %q", before, e.Source())
	}
}

func TestHostValidator_ImageFixIsUndoable(t *testing.T) {
	e := hostEditor("![a](/img/a.png) ![b](/img/a.png)\n",
		fixed(HostDiagnostic{Message: "missing",
			Anchor: HostAnchor{Kind: HostAnchorImage, Target: "/img/a.png", Occurrence: 1},
			Fixes:  []HostFix{{Label: "Use b.png", Replace: "/img/b.png"}}}), HostValidatorOptions{})
	defer e.Close()
	before := e.Source()
	e.ValidateNow()
	e.Diagnostics[0].Fixes[0].Apply(e)
	if got := e.Source(); got != "![a](/img/a.png) ![b](/img/b.png)" {
		t.Fatalf("after fix %q", got)
	}
	if !e.Undo() || e.Source() != before {
		t.Fatalf("Undo gave %q, want %q", e.Source(), before)
	}
}

func TestHostValidator_FixDoesNothingWhenTheLinkIsGone(t *testing.T) {
	e := hostEditor("[a](/x)\n",
		fixed(HostDiagnostic{Message: "m", Anchor: HostAnchor{Kind: HostAnchorLink, Target: "/x"},
			Fixes: []HostFix{{Label: "f", Replace: "/y"}}}), HostValidatorOptions{})
	defer e.Close()
	e.ValidateNow()
	fix := e.Diagnostics[0].Fixes[0]
	e.RemoveLinks(func(string) bool { return true })
	before := e.Source()
	fix.Apply(e)
	if e.Source() != before {
		t.Fatalf("fix changed %q to %q", before, e.Source())
	}
}

func TestHostValidator_SendsTheUnsavedSourceAndPath(t *testing.T) {
	var got HostRequest
	e := hostEditor("hello\n", func(_ context.Context, r HostRequest) ([]HostDiagnostic, error) {
		got = r
		return nil, nil
	}, HostValidatorOptions{Path: func() string { return "guides/a.md" }})
	defer e.Close()
	typeAtEnd(e, " world")
	e.ValidateNow()
	if got.Source != e.Source() || !strings.Contains(got.Source, "hello world") || got.Path != "guides/a.md" {
		t.Fatalf("request %+v", got)
	}
}

func TestHostValidator_FetchErrorIsOneWholeFileInfo(t *testing.T) {
	var seen error
	boom := errors.New("connection refused")
	e := hostEditor("hello\n", func(context.Context, HostRequest) ([]HostDiagnostic, error) {
		return nil, boom
	}, HostValidatorOptions{OnError: func(err error) { seen = err }})
	defer e.Close()
	e.ValidateNow()
	if len(e.Diagnostics) != 1 {
		t.Fatalf("diagnostics %+v", e.Diagnostics)
	}
	d := e.Diagnostics[0]
	if d.Severity != SeverityInfo || !d.WholeFile || !strings.Contains(d.Message, "connection refused") || seen != boom {
		t.Fatalf("diagnostic %+v, seen %v", d, seen)
	}
}

func TestHostValidator_CancelledFetchReportsNothing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var called atomic.Int32
	v := HostValidator(func(ctx context.Context, _ HostRequest) ([]HostDiagnostic, error) {
		called.Add(1)
		cancel()
		return nil, ctx.Err()
	}, HostValidatorOptions{Flavor: hostFlavor, Delay: -1})
	e := NewEditorFromSource("e", "x\n", hostFlavor)
	defer e.Close()
	if got := v(ctx, e.Doc); got != nil {
		t.Fatalf("cancelled run returned %+v", got)
	}
	// The delay also yields to cancellation without calling the host.
	called.Store(0)
	ctx2, cancel2 := context.WithCancel(context.Background())
	cancel2()
	v = HostValidator(func(context.Context, HostRequest) ([]HostDiagnostic, error) {
		called.Add(1)
		return nil, nil
	}, HostValidatorOptions{Flavor: hostFlavor, Delay: time.Hour})
	if got := v(ctx2, e.Doc); got != nil || called.Load() != 0 {
		t.Fatalf("cancelled during the delay: %+v, %d calls", got, called.Load())
	}
}

// An edit that lands while the host is still answering drops that answer: only
// the answer for the newer text reaches the editor.
func TestHostValidator_EditDuringRequestDropsTheStaleResult(t *testing.T) {
	release := make(chan struct{})
	var started, calls atomic.Int32
	e := hostEditor("[a](/x)\n", func(ctx context.Context, r HostRequest) ([]HostDiagnostic, error) {
		n := calls.Add(1)
		started.Add(1)
		if n == 1 {
			select {
			case <-release:
			case <-ctx.Done():
			}
			return []HostDiagnostic{{Severity: SeverityError, Message: "stale"}}, nil
		}
		return []HostDiagnostic{{Severity: SeverityError, Message: "fresh"}}, nil
	}, HostValidatorOptions{})
	defer e.Close()

	typeAtEnd(e, "1")
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool { return started.Load() == 1 })
	typeAtEnd(e, "2") // the first request is still in flight
	close(release)
	for i := 0; i < 50; i++ {
		e.Update()
		time.Sleep(time.Millisecond)
	}
	for _, d := range e.Diagnostics {
		if d.Message == "stale" {
			t.Fatalf("a stale result landed: %+v", e.Diagnostics)
		}
	}
	for i := 0; i < debounceFrames+1; i++ {
		e.Update()
	}
	pump(t, e, func() bool { return len(e.Diagnostics) == 1 && e.Diagnostics[0].Message == "fresh" })
}

func TestHostDiagnostic_JSONShape(t *testing.T) {
	in := `[{"severity":"warning","message":"m","anchor":{"kind":"link","target":"/a","occurrence":2},
	 "fixes":[{"label":"Use /b","replace":"/b"}]},{"severity":"error","message":"n"}]`
	var got []HostDiagnostic
	if err := json.Unmarshal([]byte(in), &got); err != nil {
		t.Fatal(err)
	}
	if got[0].Severity != SeverityWarning || got[0].Anchor.Kind != HostAnchorLink ||
		got[0].Anchor.Occurrence != 2 || got[0].Fixes[0].Replace != "/b" || got[1].Anchor.Kind != HostAnchorFile {
		t.Fatalf("decoded %+v", got)
	}
	if err := json.Unmarshal([]byte(`[{"severity":"loud"}]`), &got); err == nil {
		t.Fatal("an unknown severity was accepted")
	}
}
