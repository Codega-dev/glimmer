package editors

import "testing"

// FuzzMetaBlockRoundTrip asserts the promise every host relies on: for any
// input that has a block, the block and body put back together are the input,
// and edits through the model never panic or break that.
func FuzzMetaBlockRoundTrip(f *testing.F) {
	for _, s := range []string{
		"---\ntitle: A\n---\nbody",
		"\xef\xbb\xbf---\r\ntitle: A\r\n---\r\n\r\nbody\r\n",
		"---\n# c\nk: |\n  a\n\n  b\nl:\n- 1\n- x: {y: [1]}\n---",
		"---\na: &x [1]\nb: *x\n---\n",
		"---\n\"q\": 'x'\n? complex\n: key\n---\n",
		"---\n- seq\n---\n",
		"+++\nk = 1\n+++\nbody",
		"---\r\n---\r",
		"---\na: 1\na: 2\n---\n",
		"---\nk: \"bad\n---\n",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, src string) {
		m, body := ParseFrontMatter(src)
		if m == nil {
			if body != src {
				t.Fatalf("no block must return src: %q -> %q", src, body)
			}
			return
		}
		if got := m.Block() + body; got != src {
			t.Fatalf("round trip changed bytes\n src: %q\n got: %q", src, got)
		}
		if p, ok := splitFrontMatter(src); !ok || p.bom+p.block+p.gap+p.body != src {
			t.Fatalf("split disagrees with ParseFrontMatter: %q", src)
		}
		if !m.Valid() {
			if m.Syntax() == MetaYAML && m.Err() == "" {
				t.Fatalf("invalid YAML without a message: %q", src)
			}
			return
		}
		// Edits stay local: the block still re-reads as a valid mapping holding
		// the key just written, and removing that key restores the text exactly.
		if _, had := m.Get("fuzz_key"); had {
			return
		}
		c := m.Clone()
		if !c.Set("fuzz_key", MetaValue{Kind: MetaString, Str: "v\n\"x\""}) {
			t.Fatalf("set refused on a valid block: %q", src)
		}
		re, _ := ParseFrontMatter(c.Block() + "\nx")
		if re == nil || !re.Valid() {
			t.Fatalf("edited block no longer valid: %q -> %q", src, c.Block())
		}
		if v, ok := re.Get("fuzz_key"); !ok || v.Str != "v\n\"x\"" {
			t.Fatalf("edit lost: %q", c.Block())
		}
		c.Remove("fuzz_key")
		if c.Text() != m.Text() {
			t.Fatalf("set then remove changed unrelated text: %q vs %q", c.Text(), m.Text())
		}
	})
}
