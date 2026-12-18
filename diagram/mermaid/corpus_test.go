package mermaid

import (
	"crypto/sha256"
	"encoding/hex"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/diagram"
)

func corpusFiles(t *testing.T, dir string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", "corpus", dir, "*.mmd"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no corpus files in %s: %v", dir, err)
	}
	sort.Strings(files)
	return files
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// Every corpus file reads into a document whose source map has no gap, whose
// Write is its text, and which validates, in its own form and with every line
// ending turned to CRLF and the final newline cut.
func TestCorpus_SpansCover(t *testing.T) {
	n := 0
	for _, dir := range []string{"wiki", "mermaid-12.4.1/flowchart", "mermaid-12.4.1/state", "mermaid-12.4.1/er", "mermaid-12.4.1/sequence", "mermaid-12.4.1/c4", "c4-quirks"} {
		for _, f := range corpusFiles(t, dir) {
			src := readFile(t, f)
			for name, text := range map[string]string{
				"as is":         src,
				"CRLF":          strings.ReplaceAll(src, "\n", "\r\n"),
				"no final EOL":  strings.TrimRight(src, "\r\n"),
				"lone CR":       strings.ReplaceAll(src, "\n", "\r"),
				"leading blank": "\n  \n" + src,
			} {
				d := Parse(text)
				if err := d.Source.Check(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if got := (codec{}).Write(d); got != text {
					t.Errorf("%s (%s): Write differs from the input", f, name)
				}
				if err := d.Validate(); err != nil {
					t.Errorf("%s (%s): %v", f, name, err)
				}
				if name == "CRLF" {
					// Same reading as the LF text, line ending aside.
					lf := Parse(src)
					if len(d.Raw) != len(lf.Raw) || d.Kind != lf.Kind {
						t.Errorf("%s: CRLF reads differently: raw %d vs %d", f, len(d.Raw), len(lf.Raw))
					}
				}
			}
			n++
		}
	}
	if n < 500 {
		t.Errorf("only %d corpus files", n)
	}
}

// Mermaid 12.4.1 itself rejects these inputs of its parser specs; the reader
// makes the statement it cannot read raw and no other.
var mermaidRejects = map[string]string{
	"187.mmd": "shape data on the line after the node id",
	"202.mmd": "no such shape",
	"203.mmd": "shape names are lowercase and take no underscore",
	"248.mmd": "`#bbb;` after a space is an entity code, not a colour",
	"249.mmd": "`#fff;` is an entity code and swallows the separator",
	"254.mmd": "`#bbb;` after a space is an entity code, not a colour",
	"256.mmd": "linkStyle index past the last edge",
	"293.mmd": "open link with text (skipped upstream: it.skip)",
	"312.mmd": "unterminated ellipse text",
}

func TestMermaidCorpus_Raw(t *testing.T) {
	files := corpusFiles(t, "mermaid-12.4.1/flowchart")
	if len(files) != 349 {
		t.Errorf("%d flowchart corpus files, want 349", len(files))
	}
	rejected := 0
	for _, f := range files {
		d := mustParse(t, readFile(t, f))
		if d.Kind != diagram.KindFlowchart {
			t.Errorf("%s: kind %s", f, d.Kind)
		}
		base := filepath.Base(f)
		if _, bad := mermaidRejects[base]; bad {
			rejected++
			if len(d.Raw) != 1 {
				t.Errorf("%s: raw %q, want exactly the statement Mermaid rejects", base, rawTexts(d))
			}
		} else if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", base, rawTexts(d))
		}
	}
	if rejected != len(mermaidRejects) {
		t.Errorf("rejected %d of %d listed", rejected, len(mermaidRejects))
	}
}

// The wiki corpus is anonymised: no name of a company, customer, product,
// vendor, host or internal system of the diagrams it came from. A diagram is
// content a reader could trace, and glimmer is a public repository, so the
// check is a test and not a promise.
//
// The deny-list is lowercase substrings stored as (length, SHA-256) pairs, so
// the list names nobody: the test slides a window of each length over the
// lowercased text and compares hashes. To add a name, hash its lowercase
// spelling: `printf %s name | shasum -a 256`.
var denied = []struct {
	n   int
	sum string
}{
	{8, "e2e3e43c9e751d6a22ca3ad2d57bff4e90d9916e6fe5038bd5896e8eb5da369a"},
	{9, "79df97eeb425b55414ec6eb79d73707512a56b2b9e9cb73056ffd42e74639908"},
	{7, "9d2e4a7187d511c1fb4100521647efc3a8faa19f6d55d1ee799386eedd8e9a22"},
	{7, "907af70244d0b80a1ac5c82b05b5214d76d095a2e13d741d7d2c187f88df9dbd"},
	{8, "d3c4bcce460783101c9fcaca7d26a8d77e2858eb38f9014ecf49f1d4879fb3c1"},
	{5, "cbbf241eebedba6fd5e657b3c560fc9dd63c0d3e0de6f816be60e86157ec872c"},
	{4, "1e32847769dc4a1588004a1dfdf10041407a3494ae910bc76783917fffea7789"},
	{5, "36fc624bc905f438e3608b57eb9020d28aebb3524ec21984243f56f4e374e178"},
	{9, "5f1d59bf8edd25daa3763fd0557dd41b711755bc9f9f0621abd6459d71755188"},
	{4, "363fadd8ad63f71a158f25d55e12178c68592bf620052786fc7bc80d28a32742"},
	{8, "b4128df29f3726b470dcc4b138fec23a39a7a2b8483bca2a2fa4b0c38931f9eb"},
	{6, "26d9a768e5947229fdffa8b8797990681f8e96fccea32487680a202589047f53"},
}

func deniedIn(text string) (int, bool) {
	text = strings.ToLower(text)
	lens := map[int]map[string]bool{}
	for _, d := range denied {
		if lens[d.n] == nil {
			lens[d.n] = map[string]bool{}
		}
		lens[d.n][d.sum] = true
	}
	for n, sums := range lens {
		for i := 0; i+n <= len(text); i++ {
			h := sha256.Sum256([]byte(text[i : i+n]))
			if sums[hex.EncodeToString(h[:])] {
				return i, true
			}
		}
	}
	return 0, false
}

func TestWikiCorpus_Anonymised(t *testing.T) {
	files := corpusFiles(t, "wiki")
	if len(files) != 32 {
		t.Errorf("%d wiki files, want the census's 32 distinct diagrams", len(files))
	}
	for i, f := range files {
		if want := filepath.Join("testdata", "corpus", "wiki", "wiki-"+twoDigits(i+1)+".mmd"); f != want {
			t.Errorf("file %q, want a neutral name like %q", f, want)
		}
		src := readFile(t, f)
		if at, bad := deniedIn(src); bad {
			t.Errorf("%s holds a denied name at byte %d", f, at)
		}
		if strings.Contains(src, "http") && !strings.Contains(src, "example.invalid") {
			t.Errorf("%s: a URL that is not example.invalid", f)
		}
		for _, host := range []string{".com", ".io", ".net", ".org"} {
			if strings.Contains(strings.ToLower(src), host) {
				t.Errorf("%s: mentions a host (%s)", f, host)
			}
		}
	}
	// The check itself works: it finds a name it was given.
	probe := "x" + string([]byte{'k', 'a', 'f', 'k', 'a'}) + "y"
	if _, bad := deniedIn(probe); !bad {
		t.Error("the deny-list does not match a name it holds")
	}
}

func twoDigits(n int) string { return string(rune('0'+n/10)) + string(rune('0'+n%10)) }

// What each wiki diagram holds, counted by Mermaid 12.4.1 itself on these
// files (nodes exclude a subgraph's own id). The ones that are not
// flowcharts are read as unsupported until their kinds land.
var wikiCensus = []struct {
	nodes, edges, groups int
	kind                 diagram.Kind
}{
	{3, 2, 0, "flowchart"}, {17, 20, 0, "flowchart"}, {16, 20, 0, "flowchart"}, {4, 5, 0, "flowchart"},
	{10, 13, 0, "flowchart"}, {7, 12, 0, "flowchart"}, {23, 19, 3, "flowchart"}, {5, 5, 1, "flowchart"},
	{7, 8, 1, "flowchart"}, {2, 1, 1, "flowchart"}, {4, 3, 1, "flowchart"}, {3, 2, 1, "flowchart"},
	{1, 0, 1, "flowchart"}, {0, 0, 0, diagram.KindState}, {13, 15, 2, "flowchart"}, {8, 7, 3, "flowchart"},
	{11, 11, 2, "flowchart"}, {11, 10, 8, "flowchart"}, {15, 13, 2, "flowchart"}, {10, 8, 3, "flowchart"},
	{8, 6, 4, "flowchart"}, {15, 14, 4, "flowchart"}, {11, 10, 7, "flowchart"}, {17, 20, 3, "flowchart"},
	{13, 13, 4, "flowchart"}, {0, 0, 0, diagram.KindClass}, {11, 12, 0, "flowchart"}, {14, 18, 0, "flowchart"},
	{14, 13, 0, "flowchart"}, {4, 3, 0, "flowchart"}, {9, 10, 0, "flowchart"}, {0, 0, 0, diagram.KindSequence},
}

func TestWikiCorpus_Census(t *testing.T) {
	files := corpusFiles(t, "wiki")
	if len(files) != len(wikiCensus) {
		t.Fatalf("%d files, %d expectations", len(files), len(wikiCensus))
	}
	for i, f := range files {
		want := wikiCensus[i]
		src := readFile(t, f)
		detected, _ := Detect(src)
		if detected != want.kind {
			t.Errorf("%s: detected %s, want %s", f, detected, want.kind)
		}
		d := mustParse(t, src)
		if want.kind == diagram.KindClass {
			// The one class diagram: 6 classes and 9 relations, all read.
			if d.Kind != diagram.KindClass || len(d.Raw) != 0 || len(d.Graph.Nodes) != 6 || len(d.Graph.Edges) != 9 {
				t.Errorf("%s: kind %s raw %d nodes %d edges %d", f, d.Kind, len(d.Raw), len(d.Graph.Nodes), len(d.Graph.Edges))
			}
			continue
		}
		if want.kind == diagram.KindState {
			// The one state diagram: 2 composites, 12 nodes with the start, 15 transitions.
			if d.Kind != diagram.KindState || len(d.Raw) != 0 || len(d.Graph.Groups) != 2 || len(d.Graph.Nodes) != 11 || len(d.Graph.Edges) != 15 {
				t.Errorf("%s: kind %s raw %d groups %d nodes %d edges %d", f, d.Kind, len(d.Raw), len(d.Graph.Groups), len(d.Graph.Nodes), len(d.Graph.Edges))
			}
			continue
		}
		if want.kind == diagram.KindSequence {
			// The one sequence diagram: five actors, three loops of notes and a `->` message each.
			if d.Kind != diagram.KindSequence || len(d.Raw) != 0 || len(d.Sequence.Participants) != 5 || d.Sequence.MessageCount() != 4 {
				t.Errorf("%s: kind %s raw %d participants %d messages %d", f, d.Kind, len(d.Raw), len(d.Sequence.Participants), d.Sequence.MessageCount())
			}
			continue
		}
		if want.kind != diagram.KindFlowchart {
			if d.Kind != diagram.KindUnsupported || len(d.Raw) != 1 {
				t.Errorf("%s: kind %s raw %d, want one raw body", f, d.Kind, len(d.Raw))
			}
			continue
		}
		if len(d.Raw) != 0 {
			t.Errorf("%s: raw statements %q", f, rawTexts(d))
		}
		if got := len(d.Graph.Nodes); got != want.nodes {
			t.Errorf("%s: %d nodes, want %d", f, got, want.nodes)
		}
		if got := len(d.Graph.Edges); got != want.edges {
			t.Errorf("%s: %d edges, want %d", f, got, want.edges)
		}
		if got := len(d.Graph.Groups); got != want.groups {
			t.Errorf("%s: %d groups, want %d", f, got, want.groups)
		}
	}
}

// A document with a hole punched anywhere still reads: the reader never
// panics and its source map never loses a byte, whatever the damage.
func TestParse_TotalOnMutations(t *testing.T) {
	var files []string
	for _, dir := range []string{"wiki", "mermaid-12.4.1/flowchart", "mermaid-12.4.1/state", "mermaid-12.4.1/er", "mermaid-12.4.1/sequence"} {
		files = append(files, corpusFiles(t, dir)...)
	}
	r := rand.New(rand.NewSource(1))
	const alphabet = "[]{}()|\"-=>.%;:@\n\r#& \t`xo<"
	for _, f := range files {
		base := readFile(t, f)
		for k := 0; k < 12; k++ {
			s := []byte(base)
			for m := 0; m < 1+r.Intn(3) && len(s) > 0; m++ {
				i := r.Intn(len(s))
				switch r.Intn(4) {
				case 0:
					s = append(s[:i], s[min(len(s), i+1+r.Intn(8)):]...)
				case 1:
					j := min(len(s), i+r.Intn(20))
					s = append(append(append([]byte{}, s[:j]...), s[i:j]...), s[j:]...)
				case 2:
					s[i] = alphabet[r.Intn(len(alphabet))]
				default:
					s = s[:i]
				}
			}
			func() {
				defer func() {
					if e := recover(); e != nil {
						t.Fatalf("%s: panic %v on %q", f, e, s)
					}
				}()
				mustParse(t, string(s))
			}()
		}
	}
}
