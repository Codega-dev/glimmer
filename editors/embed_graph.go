package editors

import (
	"fmt"
	"strings"

	"github.com/ricochet2200/ariadne/layered"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/graphs"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/render"
)

// Graph fence embeds render a fenced code block as a live diagram instead of
// a code block. Either info string works — "graph" for the native form,
// "mermaid" for pasted mermaid source:
//
//	```mermaid
//	graph TD
//	    A[Start] --> B{Ready?}
//	    B -->|yes| C[Go]
//	```
//
// The body is the durable state (attrs "kind"/"info"/"body", so the document
// round-trips byte-for-byte where no builder is registered and the embed
// paints the standard placeholder there). The parser covers the mermaid
// subset worth embedding: direction headers (ignored), chained arrows
// (--> ---> ==> --- -> -.->), -- label --> and -->|label| edge labels,
// A[Box] / A(Paren) / A{Brace} node labels, %% comments, subgraph/end
// scoping lines (skipped — every node lands on one canvas).
//
// Nodes are label widgets laid out by Graph.AutoArrange; pan/zoom/selection
// keep working inside the embed because the widget is exposed through
// Editor.Children like every other interactive fence embed. Graph's own
// limits apply (node widgets don't take input events, zoom scales layout).
func init() {
	RegisterFenceEmbed("graph", buildGraphFenceEmbed)
	RegisterFenceEmbed("mermaid", buildGraphFenceEmbed)
}

// graphEmbedRenderer is the FenceEmbed for graph/mermaid fences. It owns a
// *graphs.Graph built from the fence body; Paint is a no-op because the
// graph draws itself once Editor.Children exposes it to the dispatcher.
// The fence wrapper supplies the content-width fill and the undo rebuild,
// so this renderer only reports its natural height.
type graphEmbedRenderer struct {
	info   string
	body   string
	graph  *graphs.Graph
	height int
}

func buildGraphFenceEmbed(info, body string, _ FenceEmbedHost) FenceEmbed {
	return newGraphEmbedRenderer(info, body)
}

func newGraphEmbedRenderer(info, body string) *graphEmbedRenderer {
	r := &graphEmbedRenderer{info: info, body: body, height: 200}
	r.graph = buildGraphFromBody(body)
	r.height = graphEmbedHeight(r.graph)
	return r
}

func (r *graphEmbedRenderer) Kind() string { return "graph" }
func (r *graphEmbedRenderer) Body() string { return r.body }

func (r *graphEmbedRenderer) Measure() render.Size {
	return render.Size{W: 400, H: r.height}
}

func (r *graphEmbedRenderer) Paint(canvas.Surface, render.Point) {}

func (r *graphEmbedRenderer) Widget() core.Widget { return r.graph }

// buildGraphFromBody parses the fence body into a laid-out Graph. Never
// returns nil and never fails: unparseable lines are skipped, an empty body
// yields an empty canvas at the fallback height.
func buildGraphFromBody(body string) *graphs.Graph {
	gid := "graph-" + nextNodeID()
	g := graphs.NewGraph(gid)
	labels, order, edges := parseGraphBody(body)
	for _, id := range order {
		text := labels[id]
		if text == "" {
			text = id
		}
		_ = g.AddNode(&graphs.GraphNode{
			NodeID: id,
			Widget: inputs.NewLabel(gid+"-"+id, text),
		})
	}
	for i, e := range edges {
		_ = g.AddEdge(&graphs.GraphEdge{
			EdgeID:       fmt.Sprintf("e%d", i),
			FromID:       e.FromID,
			ToID:         e.ToID,
			Label:        e.Label,
			TargetMarker: graphs.MarkerArrow,
		})
	}
	if len(order) > 0 {
		g.AutoArrange(layered.Options{})
	}
	return g
}

// graphEmbedHeight sizes the embed to its arranged content with room for one
// node row plus padding, clamped so a sketch stays readable and a large
// diagram pans internally instead of swallowing the document scroll.
func graphEmbedHeight(g *graphs.Graph) int {
	if len(g.Nodes()) == 0 {
		return 160
	}
	maxY := 0
	for _, p := range g.NodePositions() {
		if p.Y > maxY {
			maxY = p.Y
		}
	}
	h := maxY + 120
	if h < 200 {
		h = 200
	}
	if h > 480 {
		h = 480
	}
	return h
}

// graphEdgeSpec is one parsed directed edge with its optional label.
type graphEdgeSpec struct {
	FromID, ToID string
	Label        string
}

// parseGraphBody reads the mermaid subset described on init into node labels
// (in first-seen order) plus edges. Unknown lines are ignored rather than
// reported — a half-pasted diagram still shows what parsed.
func parseGraphBody(body string) (labels map[string]string, order []string, edges []graphEdgeSpec) {
	labels = map[string]string{}
	seen := map[string]bool{}
	addNode := func(id, label string) {
		if id == "" {
			return
		}
		if !seen[id] {
			seen[id] = true
			order = append(order, id)
		}
		if labels[id] == "" && label != "" {
			labels[id] = label
		}
	}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), ";"))
		if line == "" || strings.HasPrefix(line, "%%") {
			continue
		}
		lower := strings.ToLower(line)
		if lower == "graph" || strings.HasPrefix(lower, "graph ") ||
			strings.HasPrefix(lower, "flowchart") ||
			strings.HasPrefix(lower, "subgraph") || lower == "end" {
			continue
		}
		segs, segLabels := splitGraphLine(line)
		ids := make([]string, len(segs))
		for i, s := range segs {
			rest, bar := stripBarLabel(s)
			id, label := parseGraphNodeRef(rest)
			addNode(id, label)
			ids[i] = id
			// A |label| head on segment i labels the edge arriving
			// from segment i-1, not the edge leaving segment i.
			if bar != "" && i > 0 && segLabels[i-1] == "" {
				segLabels[i-1] = bar
			}
		}
		for i := 0; i+1 < len(ids); i++ {
			if ids[i] == "" || ids[i+1] == "" {
				continue
			}
			edges = append(edges, graphEdgeSpec{FromID: ids[i], ToID: ids[i+1], Label: segLabels[i]})
		}
	}
	return labels, order, edges
}

// splitGraphLine cuts a line on edge operators, returning the node segments
// plus the label of the edge leaving each segment ("" when unlabelled, and
// always "" for the final segment). Quote-aware so A["a-->b"] stays whole.
func splitGraphLine(line string) (segs []string, edgeLabels []string) {
	var cur strings.Builder
	inQuote := false
	flush := func(label string) {
		segs = append(segs, cur.String())
		edgeLabels = append(edgeLabels, label)
		cur.Reset()
	}
	i := 0
	for i < len(line) {
		c := line[i]
		if c == '"' {
			inQuote = !inQuote
			cur.WriteByte(c)
			i++
			continue
		}
		if !inQuote {
			if opLen := graphOpLen(line[i:]); opLen > 0 {
				flush("")
				i += opLen
				continue
			}
			if strings.HasPrefix(line[i:], "--") {
				if end := graphLabelCloser(line[i+2:]); end >= 0 {
					flush(strings.TrimSpace(line[i+2 : i+2+end]))
					i += 2 + end + 3
					continue
				}
				flush("")
				i += 2
				continue
			}
		}
		cur.WriteByte(c)
		i++
	}
	segs = append(segs, cur.String())
	edgeLabels = append(edgeLabels, "")
	return segs, edgeLabels
}

// graphOpLen reports the length of the edge operator at the head of s, or 0.
// Longest match first so ---> is not read as --> plus a stray dash.
func graphOpLen(s string) int {
	for _, op := range []string{"-.->", "--->", "-->", "==>", "---", "->"} {
		if strings.HasPrefix(s, op) {
			return len(op)
		}
	}
	return 0
}

// graphLabelCloser finds the closing --> or --- for a -- label --> opener,
// returning the label length (bytes before the closer) or -1.
func graphLabelCloser(s string) int {
	arrow := strings.Index(s, "-->")
	dashes := strings.Index(s, "---")
	switch {
	case arrow >= 0 && (dashes < 0 || arrow < dashes):
		return arrow
	case dashes >= 0:
		return dashes
	default:
		return -1
	}
}

// stripBarLabel removes a leading |label| edge label from a segment head,
// returning the remainder and the label.
func stripBarLabel(s string) (rest, label string) {
	s = strings.TrimSpace(s)
	if !strings.HasPrefix(s, "|") {
		return s, ""
	}
	end := strings.Index(s[1:], "|")
	if end < 0 {
		return s, ""
	}
	return strings.TrimSpace(s[1+end+1:]), s[1 : 1+end]
}

// parseGraphNodeRef reads a node token: a leading identifier plus an optional
// bracket/paren/brace label decoration. Anything past the decoration is
// ignored so only the segment head matters.
func parseGraphNodeRef(tok string) (id, label string) {
	tok = strings.TrimSpace(tok)
	i := 0
	for i < len(tok) && isGraphIDChar(tok[i]) {
		i++
	}
	id = tok[:i]
	rest := strings.TrimSpace(tok[i:])
	if rest == "" || rest[0] != '[' && rest[0] != '(' && rest[0] != '{' && rest[0] != '"' {
		return id, ""
	}
	label = strings.Trim(strings.TrimSpace(rest), "()[]{}")
	return id, strings.Trim(label, "\"'")
}

func isGraphIDChar(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-'
}
