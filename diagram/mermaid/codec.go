package mermaid

import (
	"sort"
	"strings"

	"github.com/ricochet2200/glimmer/diagram"
)

// kindReader fills the payload of d from the frame and returns the
// statements it read, in source order. A statement it could not read has kind
// "raw"; Parse collects those into Doc.Raw.
type kindReader func(f *frame, d *diagram.Doc) []core

var readers = map[diagram.Kind]kindReader{}

// registerReader installs a kind's reader. Each kind registers from its own
// file's init, so adding a kind edits no shared file.
func registerReader(k diagram.Kind, r kindReader) { readers[k] = r }

// codec is the Mermaid codec.
//
// **invariant:** the codec holds no state; every method is safe for concurrent use.
type codec struct{}

func init() { diagram.Register(codec{}) }

func (codec) Name() string { return "mermaid" }

// Sniff is true when a Mermaid detector accepts the text as a diagram (the
// detectors for an error page and for a stray `---` do not count).
func (codec) Sniff(src string) bool {
	id, _, _ := detectID(newFrame(src).pre)
	return id != "" && id != "error" && id != "---"
}

func (codec) Capabilities() diagram.Capabilities {
	var kinds []diagram.Kind
	for k := range readers {
		kinds = append(kinds, k)
	}
	sort.Slice(kinds, func(i, j int) bool { return kinds[i] < kinds[j] })
	return diagram.Capabilities{Kinds: kinds, Positions: diagram.PositionsComment}
}

// Write returns the text a parsed document came from. Until the writer lands
// an edited document is not re-emitted: only the untouched case is lossless.
func (codec) Write(d *diagram.Doc) string {
	if d != nil && d.Source != nil && d.Source.Codec == "mermaid" {
		return d.Source.Text
	}
	return ""
}

// Parse reads src. It never fails: a header it cannot place, or a kind with
// no reader yet, gives KindUnsupported with the whole body as one raw
// statement, and a statement it cannot read inside a diagram becomes a raw
// statement with its span.
func (codec) Parse(src string) *diagram.Doc { return Parse(src) }

// Parse is the codec's Parse.
func Parse(src string) *diagram.Doc {
	f := newFrame(src)
	kind, kw := detectText(f.pre)
	d := &diagram.Doc{Kind: diagram.KindUnsupported}
	d.Extras = d.Extras.Set("mermaid", "keyword", kw)

	var cores []core
	if r, ok := readers[kind]; ok {
		d.Kind = kind
		cores = r(f, d)
	} else {
		if body := f.bodyCore(); body != nil {
			cores = []core{*body}
		}
	}
	if f.title != "" {
		d.Title = f.title
	}
	if f.hasFrontmatter {
		d.Extras = d.Extras.Set("mermaid", "frontmatter", f.frontmatter)
	}
	if len(f.inits) > 0 {
		d.Extras = d.Extras.Set("mermaid", "init", strings.Join(f.inits, "\n"))
	}

	stmts := f.partition(cores)
	readMeta(d, src, stmts)
	for _, st := range stmts {
		if st.Kind == kindRaw {
			d.Raw = append(d.Raw, diagram.RawStatement{Text: src[st.Start:st.End], Line: 1 + strings.Count(src[:st.Start], "\n")})
		}
	}
	orig := d.Clone()
	d.Source = &diagram.Source{Codec: "mermaid", Text: src, Stmts: stmts, Orig: orig}
	return d
}

// bodyCore is one raw statement from the first byte of the diagram's text to
// the end of the source, or nil when there is no text.
func (f *frame) bodyCore() *core {
	if len(f.text.b) <= 1 {
		return nil
	}
	start := f.text.o[0]
	if start >= len(f.src) {
		return nil
	}
	return &core{start: start, end: len(f.src), kind: kindRaw}
}
