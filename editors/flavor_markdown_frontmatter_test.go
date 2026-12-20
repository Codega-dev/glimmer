package editors

import "testing"

func fmFlavor() MarkdownFlavor { return MarkdownFlavor{FrontMatter: true} }

func fmRoundTrip(f MarkdownFlavor, src string) string { return f.Serialize(f.Parse(src)) }

func TestFrontMatter_RoundTripByteForByte(t *testing.T) {
	srcs := []string{
		"---\ntitle: Garden notes\n# keep me\nweight: 3\ntags: [a, b]\n---\n\nHello world.\n\n- one\n- two",
		"---\ntitle: x\n---\nbody",
		"---\ntitle: x\n---\n\n\n\nbody",
		"\xef\xbb\xbf---\r\ntitle: x\r\n---\r\n\r\nbody",
		"---\ntitle: x\n---\n",
		"+++\ntitle = \"x\"\n+++\n\nbody",
		"---\ntitle: [unclosed\n---\n\nbody",
	}
	for _, src := range srcs {
		f := fmFlavor()
		got := fmRoundTrip(f, src)
		meta := MetaOf(f.Parse(src))
		if meta == nil {
			t.Fatalf("no meta for %q", src)
		}
		if got != meta.Block()+got[len(meta.Block()):] || got[:len(meta.Block())] != meta.Block() {
			t.Errorf("block not leading: %q", got)
		}
		// Untouched documents whose body is already canonical are identical.
		if src == srcs[0] || src == srcs[1] || src == srcs[2] || src == srcs[3] || src == srcs[5] || src == srcs[6] {
			if got != src {
				t.Errorf("round trip changed\n  src: %q\n  got: %q", src, got)
			}
		}
		if again := fmRoundTrip(f, got); again != got {
			t.Errorf("not stable: %q -> %q", got, again)
		}
	}
}

func TestFrontMatter_BlockAlone(t *testing.T) {
	f := fmFlavor()
	src := "---\ntitle: x\n---\n"
	doc := f.Parse(src)
	if MetaOf(doc) == nil {
		t.Fatal("expected meta")
	}
	if got := f.Serialize(doc); got != src {
		t.Errorf("got %q want %q", got, src)
	}
}

func TestFrontMatter_NoClosingStaysMarkdown(t *testing.T) {
	f := fmFlavor()
	doc := f.Parse("---\ntitle: x\n\nbody")
	if MetaOf(doc) != nil {
		t.Fatal("unclosed block must not be front matter")
	}
}

func TestFrontMatter_NoMetaWritesNone(t *testing.T) {
	f := fmFlavor()
	if got := fmRoundTrip(f, "Just text."); got != "Just text." {
		t.Errorf("got %q", got)
	}
}

func TestFrontMatter_SetextHeadingBecomesMeta(t *testing.T) {
	src := "---\ntitle: x\n---\n\nbody"
	off := (MarkdownFlavor{}).Parse(src)
	on := fmFlavor().Parse(src)
	if MetaOf(off) != nil {
		t.Fatal("off must not read meta")
	}
	if MetaOf(on) == nil {
		t.Fatal("on must read meta")
	}
	if len(on.Children()) != 1 {
		t.Errorf("body should be one paragraph, got %d blocks", len(on.Children()))
	}
	if got := (MarkdownFlavor{}).Serialize(on); got != "body" {
		t.Errorf("body should be plain text, got %q", got)
	}
}

func TestFrontMatter_LeadingThematicBreakIsStar(t *testing.T) {
	f := fmFlavor()
	got := fmRoundTrip(f, "---\n\ntext")
	if got != "***\n\ntext" {
		t.Fatalf("got %q", got)
	}
	if MetaOf(f.Parse(got)) != nil {
		t.Error("*** must not be read as front matter")
	}
	if again := fmRoundTrip(f, got); again != got {
		t.Errorf("unstable: %q", again)
	}
	if got := fmRoundTrip(f, "***"); got != "***" {
		t.Errorf("lone break: %q", got)
	}
	// After front matter a leading break is body text and keeps ---.
	if got := fmRoundTrip(f, "---\ntitle: x\n---\n\n***\n\ntext"); got != "---\ntitle: x\n---\n\n---\n\ntext" {
		t.Errorf("break after meta: %q", got)
	}
}

func TestFrontMatter_OffUnchanged(t *testing.T) {
	for _, src := range []string{
		"---\ntitle: x\n---\n\nbody",
		"---\n\ntext",
		"intro\n\n---\n\nmore",
	} {
		off := MarkdownFlavor{}
		doc := off.Parse(src)
		if MetaOf(doc) != nil {
			t.Fatalf("meta read with switch off: %q", src)
		}
		if got, want := off.Serialize(doc), serializeGLFM(doc); got != want {
			t.Errorf("off output differs: %q vs %q", got, want)
		}
	}
	if got := fmRoundTrip(MarkdownFlavor{}, "---\n\ntext"); got != "---\n\ntext" {
		t.Errorf("off must keep ---: %q", got)
	}
}

func TestFrontMatter_BodyEditLeavesBlock(t *testing.T) {
	src := "---\ntitle: x\n# note\n---\n\nHello world."
	e := NewEditorFromSource("e", src, fmFlavor())
	if got := e.Source(); got != src {
		t.Fatalf("untouched: %q", got)
	}
	e.SetSource("---\ntitle: x\n# note\n---\n\nHello there.")
	e.Doc.Clone() // clone must not panic and keeps meta
	if m := MetaOf(e.Doc.Clone()); m == nil || m.Text() != MetaOf(e.Doc).Text() {
		t.Error("clone lost meta")
	}
	if got := e.Source(); got != "---\ntitle: x\n# note\n---\n\nHello there." {
		t.Errorf("got %q", got)
	}
}

func TestFrontMatter_CloneKeepsMetaDeep(t *testing.T) {
	f := fmFlavor()
	doc := f.Parse("---\ntitle: x\n---\n\nbody").(*DocNode)
	cp := doc.Clone().(*DocNode)
	cp.Meta().Set("title", MetaValue{Kind: MetaString, Str: "y"})
	if v, _ := doc.Meta().Get("title"); v.Str != "x" {
		t.Error("clone shares meta with original")
	}
	fresh := doc.CloneFresh().(*DocNode)
	if fresh.Meta() == nil || fresh.Meta() == doc.Meta() {
		t.Error("CloneFresh must deep copy meta")
	}
}

func TestFrontMatter_GlimmerDocInherits(t *testing.T) {
	f := &GlimmerDocFlavor{MarkdownFlavor: MarkdownFlavor{FrontMatter: true}}
	src := "---\ntitle: x\n---\n\nbody"
	doc := f.Parse(src)
	if MetaOf(doc) == nil {
		t.Fatal("GlimmerDocFlavor lost meta")
	}
	if got := f.Serialize(doc); got != src {
		t.Errorf("got %q", got)
	}
}

// The chat path never reads front matter: a leading --- block is ordinary text.
func TestFrontMatter_ChatPathUnchanged(t *testing.T) {
	src := "---\ntitle: x\n---\n\nreply"
	chat := NewEditorFromSource("c", src, quietMarkdown{})
	plain := NewEditorFromSource("p", src, MarkdownFlavor{})
	if MetaOf(chat.Doc) != nil {
		t.Fatal("chat flavor must not read front matter")
	}
	if chat.Source() != plain.Source() {
		t.Errorf("chat %q differs from default markdown %q", chat.Source(), plain.Source())
	}
	if (quietMarkdown{}).FrontMatter {
		t.Error("quietMarkdown must default the switch off")
	}
	// Same tree shape as the zero-value flavor: thematic break first.
	if _, ok := chat.Doc.Children()[0].(*ThematicBreakNode); !ok {
		t.Errorf("leading --- should stay a thematic break, got %T", chat.Doc.Children()[0])
	}
}
