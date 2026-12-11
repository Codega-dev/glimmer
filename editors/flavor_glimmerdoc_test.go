package editors

import "testing"

func TestGlimmerDocFlavor_BadgeRoundtrip(t *testing.T) {
	f := NewGlimmerDocFlavor()
	cases := []string{
		"{{badge:hello}}",
		"hello {{badge:world}} after",
		"{{badge:a}}{{badge:b}}",
	}
	for _, src := range cases {
		got := f.Serialize(f.Parse(src))
		if got != src {
			t.Errorf("badge roundtrip: got %q want %q", got, src)
		}
	}
}

func TestGlimmerDocFlavor_DividerRoundtrip(t *testing.T) {
	f := NewGlimmerDocFlavor()
	src := "before\n\n{{divider:}}\n\nafter"
	got := f.Serialize(f.Parse(src))
	if got != src {
		t.Errorf("divider roundtrip: got %q want %q", got, src)
	}
}

func TestGlimmerDocFlavor_BadgeProducesEmbedWithKindAndID(t *testing.T) {
	f := NewGlimmerDocFlavor()
	doc := f.Parse("{{badge:greet}}")
	leaves := LeavesInOrder(doc)
	if len(leaves) != 1 {
		t.Fatalf("expected one leaf (the embed), got %d", len(leaves))
	}
	embed, ok := leaves[0].(*EmbedNode)
	if !ok {
		t.Fatalf("expected *EmbedNode, got %T", leaves[0])
	}
	if embed.Kind() != "badge" {
		t.Fatalf("EmbedNode.Kind: got %q want badge", embed.Kind())
	}
	if got, _ := embed.Attr("id").(string); got != "greet" {
		t.Errorf("id attr: got %q want greet", got)
	}
}

func TestGlimmerDocFlavor_UnknownKindRoundtripsAsLiteral(t *testing.T) {
	f := NewGlimmerDocFlavor()
	// "Chart" isn't registered; the sentinel should pass through as
	// literal text without becoming an EmbedNode.
	src := "see {{Chart:revenue}} for details"
	got := f.Serialize(f.Parse(src))
	if got != src {
		t.Errorf("unknown sentinel roundtrip: got %q want %q", got, src)
	}
	for _, leaf := range LeavesInOrder(f.Parse(src)) {
		if _, isEmbed := leaf.(*EmbedNode); isEmbed {
			t.Fatal("unknown kind should NOT produce an EmbedNode")
		}
	}
}

func TestGlimmerDocFlavor_InheritsMarkdown(t *testing.T) {
	// Headings, blockquotes, images all keep working through the flavor.
	f := NewGlimmerDocFlavor()
	src := "# title\n\n> quote with ![](pic.png)\n\nbody {{badge:tag}} end"
	got := f.Serialize(f.Parse(src))
	if got != src {
		t.Errorf("markdown features through GlimmerDocFlavor: got %q want %q", got, src)
	}
}

func TestGlimmerDocFlavor_HostCanRegisterKind(t *testing.T) {
	f := NewGlimmerDocFlavor()
	called := 0
	f.EmbedRegistry["counter"] = func(id string, _ map[string]any) EmbedRenderer {
		called++
		return badgeEmbed{label: "C:" + id}
	}
	doc := f.Parse("{{counter:1}}")
	if called == 0 {
		t.Fatal("registered factory should be invoked for matching sentinel")
	}
	leaves := LeavesInOrder(doc)
	if len(leaves) != 1 {
		t.Fatalf("expected one leaf, got %d", len(leaves))
	}
	embed, ok := leaves[0].(*EmbedNode)
	if !ok {
		t.Fatalf("expected *EmbedNode, got %T", leaves[0])
	}
	if embed.Kind() != "counter" {
		t.Fatalf("kind: got %q want counter", embed.Kind())
	}
	// Roundtrip still works because attrs hold kind+id.
	if got := f.Serialize(doc); got != "{{counter:1}}" {
		t.Errorf("custom-kind roundtrip: got %q want %q", got, "{{counter:1}}")
	}
}

func TestGlimmerDocFlavor_UserLinkRendersAsMentionChip(t *testing.T) {
	f := NewGlimmerDocFlavor()
	doc := f.Parse("thanks [@Alex Chen](user:7f0c1d2e) and [docs](https://x.test)")
	var mention *EmbedNode
	for _, l := range LeavesInOrder(doc) {
		if e, ok := l.(*EmbedNode); ok {
			mention = e
		}
	}
	if mention == nil || mention.Kind() != "mention" {
		t.Fatalf("user: link did not become a mention chip: %v", mention)
	}
	if mention.Attr("id") != "7f0c1d2e" || mention.Attr("name") != "Alex Chen" {
		t.Errorf("attrs id=%v name=%v", mention.Attr("id"), mention.Attr("name"))
	}
	n := 0
	for _, l := range LeavesInOrder(doc) {
		if _, ok := l.(*EmbedNode); ok {
			n++
		}
	}
	if n != 1 {
		t.Errorf("ordinary https link must stay a link; embeds = %d", n)
	}
}
