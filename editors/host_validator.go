package editors

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// Remote validation. Some rules need knowledge an editor does not have: whether
// a link's target exists, whether an image is in the repository. The host owns
// that knowledge and answers it over whatever transport it likes. HostValidator
// is the adapter between that answer and the editor: it runs the host's checker
// through the Validator seam, so it shares the debounce, the cancellation and
// the stale-result guard of every other validator, and it places each finding on
// the link, the image, the front-matter key or the whole file it is about.
//
// The editor knows nothing about the host, its transport or its rules.

// HostSource is the Diagnostic.Source of findings from a HostValidator when
// HostValidatorOptions.Source is empty.
const HostSource = "host"

// HostAnchorKind says what a HostDiagnostic is about.
type HostAnchorKind int

const (
	// HostAnchorFile: the document as a whole. The zero value, so a finding
	// that names nothing lands here.
	HostAnchorFile HostAnchorKind = iota
	// HostAnchorKey: one front-matter key (HostAnchor.Key).
	HostAnchorKey
	// HostAnchorLink: the Nth link whose destination is HostAnchor.Target.
	HostAnchorLink
	// HostAnchorImage: the Nth image whose address is HostAnchor.Target.
	HostAnchorImage
)

// HostAnchor says where a finding belongs.
type HostAnchor struct {
	Kind HostAnchorKind `json:"kind"`
	// Key is the front-matter key for HostAnchorKey, as the schema spells it.
	Key string `json:"key,omitempty"`
	// Target is the destination or address exactly as the document holds it
	// (a reference link counts as its resolved destination). One that ends in
	// "…" is the start of the address, so a checker need not send back the
	// megabytes of a data: address; it then stands for every address that starts so.
	Target string `json:"target,omitempty"`
	// Occurrence is the 0-based index among the links (or among the images)
	// that share Target, in document order. Links and images count apart.
	Occurrence int `json:"occurrence,omitempty"`
}

// HostFix is one suggested replacement for the target of the link or image a
// finding is anchored to. Anchors of any other kind ignore it.
type HostFix struct {
	Label   string `json:"label"`
	Replace string `json:"replace"`
}

// HostDiagnostic is one finding from the host's checker. It is the shape a
// host returns, in JSON as in Go; see docs/kb/widgets/editors/host-validation.md.
type HostDiagnostic struct {
	Severity Severity   `json:"severity"`
	Message  string     `json:"message"`
	Anchor   HostAnchor `json:"anchor"`
	Fixes    []HostFix  `json:"fixes,omitempty"`
}

// HostRequest is what the checker is asked about.
type HostRequest struct {
	// Source is the document as the flavor serializes it now, unsaved edits
	// and front matter included.
	Source string
	// Path is HostValidatorOptions.Path's answer, "" when unset.
	Path string
}

// HostFetch asks the host's checker about one document. It runs on a worker
// goroutine and must stop when ctx is cancelled, which happens when a newer
// edit arrives.
type HostFetch func(ctx context.Context, req HostRequest) ([]HostDiagnostic, error)

// HostValidatorOptions configures HostValidator.
type HostValidatorOptions struct {
	// Flavor serializes the document for the checker. Required.
	Flavor Flavor
	// Delay is the extra quiet time after the editor's own debounce before the
	// checker is called, so a remote call is not made per pause in typing.
	// Zero means 700 ms; negative means none.
	Delay time.Duration
	// Path names the document to the checker. Called on the worker goroutine
	// for each request, so it must be safe to call from there. Optional.
	Path func() string
	// Source is the Diagnostic.Source of the findings. Empty means HostSource.
	Source string
	// OnError is called with the checker's error before the info finding is
	// returned. It runs on the worker goroutine. Optional.
	OnError func(error)
}

const defaultHostDelay = 700 * time.Millisecond

// HostValidator returns a Validator that sends the document to fetch and
// places each finding in the live document. Install it with AddValidator.
//
// **Requires:** opts.Flavor is non-nil; fetch is non-nil.
// **Ensures:**
//   - fetch is called only after the document has been quiet for the editor's
//     debounce plus opts.Delay; a newer edit cancels ctx first, and a
//     cancelled run returns nothing, so a stale answer never lands.
//   - a link or image anchor lands on the Nth link or image with that target
//     (the runs of a link, the whole image), and a table cell's link or image
//     on its table; a MetaKey anchor on that key; a file anchor on the whole
//     file.
//   - a HostFix on a link or image anchor rewrites that one target through the
//     OpLog as one undo step. It looks the Nth occurrence up again when
//     applied, so it does nothing if that link or image is gone.
//
// **On an anchor whose target no longer exists:** the finding becomes a
// whole-file one, without fixes.
// **On a fetch error (not a cancellation):** one whole-file info finding says
// the host could not be asked, and opts.OnError sees the error.
func HostValidator(fetch HostFetch, opts HostValidatorOptions) Validator {
	delay := opts.Delay
	if delay == 0 {
		delay = defaultHostDelay
	}
	source := opts.Source
	if source == "" {
		source = HostSource
	}
	return func(ctx context.Context, root Node) []Diagnostic {
		if fetch == nil || opts.Flavor == nil {
			return nil
		}
		if delay > 0 {
			t := time.NewTimer(delay)
			defer t.Stop()
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
			}
		}
		req := HostRequest{Source: opts.Flavor.Serialize(root)}
		if opts.Path != nil {
			req.Path = opts.Path()
		}
		found, err := fetch(ctx, req)
		if ctx.Err() != nil {
			return nil
		}
		if err != nil {
			if opts.OnError != nil {
				opts.OnError(err)
			}
			return []Diagnostic{{
				Severity:  SeverityInfo,
				Source:    source,
				WholeFile: true,
				Message:   "The host could not be asked to check this page: " + err.Error(),
			}}
		}
		sites := collectHostSites(root)
		out := make([]Diagnostic, 0, len(found))
		for _, h := range found {
			out = append(out, placeHostDiagnostic(h, sites, source))
		}
		return out
	}
}

// placeHostDiagnostic turns one finding into a Diagnostic anchored in sites.
func placeHostDiagnostic(h HostDiagnostic, sites hostSites, source string) Diagnostic {
	d := Diagnostic{Severity: h.Severity, Message: h.Message, Source: source}
	switch h.Anchor.Kind {
	case HostAnchorKey:
		if h.Anchor.Key != "" {
			d.MetaKey = h.Anchor.Key
			return d
		}
	case HostAnchorLink, HostAnchorImage:
		list := sites.links
		if h.Anchor.Kind == HostAnchorImage {
			list = sites.images
		}
		if s, ok := nthSite(list, h.Anchor.Target, h.Anchor.Occurrence); ok {
			d.Range = s.rng
			for _, f := range h.Fixes {
				d.Fixes = append(d.Fixes, hostFix(h.Anchor, f))
			}
			return d
		}
	}
	d.WholeFile = true
	return d
}

// hostFix builds the quick fix that rewrites an anchor's target.
func hostFix(a HostAnchor, f HostFix) Fix {
	return Fix{
		Label: f.Label,
		Apply: func(e *Editor) {
			if !e.effectiveEditable() || e.Doc == nil {
				return
			}
			sites := collectHostSites(e.Doc)
			list := sites.links
			if a.Kind == HostAnchorImage {
				list = sites.images
			}
			if s, ok := nthSite(list, a.Target, a.Occurrence); ok {
				s.rewrite(e, f.Replace)
			}
		},
	}
}

// hostSite is one link or image found in the document.
type hostSite struct {
	target  string
	rng     Range
	rewrite func(e *Editor, to string)
}

type hostSites struct{ links, images []hostSite }

// cutTarget ends an anchor's target that is only the start of the address.
const cutTarget = "…"

// matches reports whether the site has the address an anchor names, in full or
// cut short.
func (s hostSite) matches(target string) bool {
	if start, cut := strings.CutSuffix(target, cutTarget); cut && start != "" && strings.HasPrefix(s.target, start) {
		return true
	}
	return s.target == target
}

// nthSite returns the occurrence-th site that matches target.
func nthSite(list []hostSite, target string, occurrence int) (hostSite, bool) {
	if occurrence < 0 {
		return hostSite{}, false
	}
	n := 0
	for _, s := range list {
		if !s.matches(target) {
			continue
		}
		if n == occurrence {
			return s, true
		}
		n++
	}
	return hostSite{}, false
}

// collectHostSites lists the links and images of root in document order, the
// order in which a checker reading the serialized source meets them. Links in
// code never appear: code spans and blocks hold no link attribute.
func collectHostSites(root Node) hostSites {
	var out hostSites
	var visit func(n Node)
	visit = func(n Node) {
		if eb, ok := n.(*EmbedNode); ok {
			switch eb.Kind() {
			case "image":
				out.images = append(out.images, imageSite(eb))
			case "table":
				if grid, _ := eb.Attr(tableGridAttr).(map[string]any); grid != nil {
					tableSites(eb, grid, &out)
				}
			}
			return
		}
		kids := n.Children()
		for i := 0; i < len(kids); {
			if k, isEmbed := kids[i].(*EmbedNode); isEmbed {
				visit(k)
				i++
				continue
			}
			if !kids[i].IsLeaf() {
				visit(kids[i])
				i++
				continue
			}
			end := linkGroupEnd(kids, i)
			if end == i {
				i++
				continue
			}
			out.links = append(out.links, linkSite(kids[i:end]))
			i = end
		}
	}
	visit(root)
	return out
}

// linkSite describes one link made of consecutive runs.
func linkSite(group []Node) hostSite {
	url, _ := group[0].Attr("linkURL").(string)
	last := group[len(group)-1]
	for i := len(group) - 1; i >= 0; i-- {
		if group[i].Text() != "" {
			last = group[i]
			break
		}
	}
	ids := make([]string, len(group))
	for i, l := range group {
		ids[i] = l.NodeID()
	}
	return hostSite{
		target: url,
		rng: Range{
			Anchor: Position{NodeID: group[0].NodeID(), Offset: 0},
			Focus:  Position{NodeID: last.NodeID(), Offset: len([]rune(last.Text()))},
		},
		rewrite: func(e *Editor, to string) {
			e.beginUndoGroup()
			defer e.endUndoGroup()
			for _, id := range ids {
				if FindNode(e.Doc, id) == nil {
					continue
				}
				_ = e.applyOp(&OpSetAttr{NodeID: id, Key: "linkURL", Value: to, AuthorID: e.Author, Stamp: nextLamportTS()})
			}
		},
	}
}

// imageSite describes one image embed.
func imageSite(eb *EmbedNode) hostSite {
	url, _ := eb.Attr("url").(string)
	id := eb.NodeID()
	return hostSite{
		target: url,
		rng:    Range{Anchor: Position{NodeID: id, Offset: 0}, Focus: Position{NodeID: id, Offset: 1}},
		rewrite: func(e *Editor, to string) {
			old, _ := FindNode(e.Doc, id).(*EmbedNode)
			if old == nil {
				return
			}
			// A new embed, not an attr edit: the renderer caches the address,
			// and a swap makes one Undo bring the old embed back whole.
			r := &imageEmbedRenderer{url: to}
			alt, _ := old.Attr("alt").(string)
			r.alt = alt
			if prev, ok := old.Renderer.(*imageEmbedRenderer); ok {
				r.loader = prev.loader
			}
			next := NewEmbedNode(r)
			for k, v := range old.Attrs() {
				next.SetAttr(k, v)
			}
			next.SetAttr("url", to)
			replaceLeaf(e, id, next)
		},
	}
}

// tableSites lists the inline links, autolinks and images in a table's cells,
// row by row, each anchored on the table. Their fix rewrites the address in
// the cell's source.
func tableSites(eb *EmbedNode, grid map[string]any, out *hostSites) {
	id := eb.NodeID()
	rng := Range{Anchor: Position{NodeID: id, Offset: 0}, Focus: Position{NodeID: id, Offset: 1}}
	g := decodeGrid(grid)
	add := func(cell func(*gridSnapshot) *gridCell) {
		c := cell(&g)
		for _, s := range cellSites(c.md) {
			s := s
			site := hostSite{
				target: s.dest,
				rng:    rng,
				rewrite: func(e *Editor, to string) {
					cur, _ := FindNode(e.Doc, id).(*EmbedNode)
					if cur == nil {
						return
					}
					grid, _ := cur.Attr(tableGridAttr).(map[string]any)
					if grid == nil {
						return
					}
					next := decodeGrid(grid)
					cc := cell(&next)
					if cc == nil || s.to > len(cc.md) || cc.md[s.from:s.to] != s.raw {
						return
					}
					*cc = normalizeCell(gridCell{md: cc.md[:s.from] + to + cc.md[s.to:]})
					_ = e.SetEmbedAttr(id, tableGridAttr, encodeGrid(next))
				},
			}
			if s.image {
				out.images = append(out.images, site)
			} else {
				out.links = append(out.links, site)
			}
		}
	}
	for i := range g.headers {
		i := i
		add(func(g *gridSnapshot) *gridCell {
			if i >= len(g.headers) {
				return &gridCell{}
			}
			return &g.headers[i]
		})
	}
	for r := range g.rows {
		for i := range g.rows[r] {
			r, i := r, i
			add(func(g *gridSnapshot) *gridCell {
				if r >= len(g.rows) || i >= len(g.rows[r]) {
					return &gridCell{}
				}
				return &g.rows[r][i]
			})
		}
	}
}

// cellSite is one link or image in a table cell's markdown source: dest is
// its address, src[from:to] == raw the bytes a rewrite replaces.
type cellSite struct {
	dest     string
	raw      string
	from, to int
	image    bool
}

// cellSites finds the inline links, autolinks and images in one cell's source
// in order, skipping code spans.
func cellSites(src string) []cellSite {
	if !strings.ContainsAny(src, "[<") {
		return nil
	}
	masked := maskCodeSpans(src)
	var out []cellSite
	for _, m := range cellInlineLink.FindAllStringSubmatchIndex(masked, -1) {
		from, to := m[6], m[7]
		if to > from && src[from] == '<' && src[to-1] == '>' {
			from, to = from+1, to-1
		}
		out = append(out, cellSite{dest: src[from:to], raw: src[from:to], from: from, to: to, image: m[3] > m[2]})
	}
	for _, m := range cellAutoLink.FindAllStringSubmatchIndex(masked, -1) {
		href := src[m[2]:m[3]]
		if !strings.Contains(href, ":") {
			href = "mailto:" + href
		}
		out = append(out, cellSite{dest: href, raw: src[m[2]:m[3]], from: m[2], to: m[3]})
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].from < out[j-1].from; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

var severityNames = [...]string{"error", "warning", "info", "hint"}

// MarshalText writes the severity as "error", "warning", "info" or "hint", the
// spelling a host's JSON answer uses.
func (s Severity) MarshalText() ([]byte, error) {
	if s < 0 || int(s) >= len(severityNames) {
		return nil, fmt.Errorf("editors: unknown severity %d", int(s))
	}
	return []byte(severityNames[s]), nil
}

// UnmarshalText reads "error", "warning", "info" or "hint".
func (s *Severity) UnmarshalText(b []byte) error {
	for i, n := range severityNames {
		if string(b) == n {
			*s = Severity(i)
			return nil
		}
	}
	return fmt.Errorf("editors: unknown severity %q", b)
}

var anchorKindNames = [...]string{"file", "key", "link", "image"}

// MarshalText writes the kind as "file", "key", "link" or "image".
func (k HostAnchorKind) MarshalText() ([]byte, error) {
	if k < 0 || int(k) >= len(anchorKindNames) {
		return nil, fmt.Errorf("editors: unknown anchor kind %d", int(k))
	}
	return []byte(anchorKindNames[k]), nil
}

// UnmarshalText reads "file", "key", "link" or "image"; "" means "file".
func (k *HostAnchorKind) UnmarshalText(b []byte) error {
	if len(b) == 0 {
		*k = HostAnchorFile
		return nil
	}
	for i, n := range anchorKindNames {
		if string(b) == n {
			*k = HostAnchorKind(i)
			return nil
		}
	}
	return fmt.Errorf("editors: unknown anchor kind %q", b)
}
