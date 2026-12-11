package graphs

import (
	"testing"

	"github.com/ricochet2200/ariadne/layered"
	"github.com/ricochet2200/glimmer/render"
)

// This file is the strategy A/B corpus: one arranged graph per fixture per
// strategy, scored with LayoutScore. Fixtures cover both product use cases —
// small directed workflows (cycles, back-edges, labeled edges) and dense
// ER-style diagrams (wide cards, many parents, mutual FKs). The assertions
// are budgets and comparative inequalities, never exact coordinates, so a
// better future strategy passes everything here by scoring lower.

type corpusNode struct {
	id   string
	w, h int
}
type corpusEdge struct {
	from, to, label string
}
type fixture struct {
	name  string
	nodes []corpusNode
	edges []corpusEdge
	opts  layered.Options
	// spine and clusters are profile inputs, passed through to Arrange.
	spine    []string
	clusters [][]string
	// pinned fixes node top-left positions and skips AutoArrange, so
	// the test measures routing given geometry instead of placement.
	// Use it for router-only defects (e.g. the center-seeking jog,
	// which the placer would hide by centering the cards). Every
	// node id must have an entry.
	pinned map[string][2]int
}

// workflowCycle mirrors a ticket workflow with a rework loop: linear flow
// plus a cycle (propose → changes → propose) and skip edges to a terminal.
func workflowCycle() fixture {
	return fixture{
		name: "workflow-cycle",
		nodes: []corpusNode{
			{"detected", 120, 60}, {"confirmed", 120, 60},
			{"fix_proposed", 120, 60}, {"changes_requested", 120, 60},
			{"implemented", 120, 60}, {"dismissed", 120, 60},
		},
		edges: []corpusEdge{
			{"detected", "confirmed", "Confirm ○"},
			{"confirmed", "fix_proposed", "Propose ●"},
			{"fix_proposed", "implemented", "Apply · [guard]"},
			{"fix_proposed", "changes_requested", "Request changes ○"},
			{"changes_requested", "fix_proposed", "Propose revised fix ·"},
			{"confirmed", "dismissed", "Auto-resolve ·"},
			{"detected", "dismissed", "Withdraw ○"},
		},
	}
}

// chainShortcut is the layered best case: a chain plus one long edge.
func chainShortcut() fixture {
	return fixture{
		name: "chain-shortcut",
		nodes: []corpusNode{
			{"A", 80, 40}, {"B", 80, 40}, {"C", 80, 40}, {"D", 80, 40},
		},
		edges: []corpusEdge{
			{"A", "B", "ab"}, {"B", "C", "bc"}, {"C", "D", "cd"}, {"A", "D", "ad"},
		},
	}
}

// diamond is the classic convergence: two paths that split and rejoin.
func diamond() fixture {
	return fixture{
		name:  "diamond",
		nodes: []corpusNode{{"A", 80, 40}, {"B", 80, 40}, {"C", 80, 40}, {"D", 80, 40}},
		edges: []corpusEdge{
			{"A", "B", "ab"}, {"A", "C", "ac"}, {"B", "D", "bd"}, {"C", "D", "cd"},
		},
	}
}

// denseER is an ER-style miniature: wide cards, shared base tables, many
// parents per dependent, and one mutual FK cycle.
func denseER() fixture {
	return fixture{
		name: "dense-er",
		nodes: []corpusNode{
			{"users", 200, 120}, {"groups", 200, 120},
			{"roles", 200, 120}, {"perms", 200, 120},
			{"memberships", 200, 120}, {"assignments", 200, 120},
			{"audit", 200, 120}, {"sessions", 200, 120},
		},
		edges: []corpusEdge{
			{"memberships", "users", ""}, {"memberships", "groups", ""},
			{"memberships", "roles", ""}, {"assignments", "users", ""},
			{"assignments", "roles", ""}, {"assignments", "perms", ""},
			{"roles", "perms", ""}, {"roles", "groups", ""},
			{"sessions", "users", ""}, {"sessions", "audit", ""},
			{"audit", "users", ""}, {"audit", "sessions", ""},
			{"perms", "groups", ""}, {"assignments", "memberships", ""},
		},
		opts: layered.Options{ReverseEdges: true},
	}
}

// disconnected holds two independent chains that must not overlap.
func disconnected() fixture {
	return fixture{
		name:  "disconnected",
		nodes: []corpusNode{{"A", 80, 40}, {"B", 80, 40}, {"X", 80, 40}, {"Y", 80, 40}},
		edges: []corpusEdge{{"A", "B", "ab"}, {"X", "Y", "xy"}},
	}
}

// bugsFull mirrors the live bugs workflow from the screenshot report:
// a six-deep spine (detected→confirmed→fix_proposed→fix_approved→
// applied→implemented) with four terminal sinks and the backward
// rework returns. The long skip edges (detected→withdrawn,
// confirmed→dismissed, applied→auto_resolved) are the ones that
// crossed other edges (red) or entered their destination on the
// side instead of the top/bottom (yellow) in the report.
func bugsFull() fixture {
	return fixture{
		name: "bugs-full",
		nodes: []corpusNode{
			{"detected", 120, 60}, {"confirmed", 120, 60},
			{"fix_proposed", 120, 60}, {"fix_approved", 120, 60},
			{"applied", 120, 60}, {"implemented", 120, 60},
			{"dismissed", 120, 60}, {"auto_resolved", 120, 60},
			{"changes_requested", 120, 60}, {"withdrawn", 120, 60},
		},
		edges: []corpusEdge{
			{"detected", "confirmed", "Confirm [guard]"},
			{"confirmed", "fix_proposed", "Propose fix"},
			{"fix_proposed", "fix_approved", "Approve fix [guard]"},
			{"fix_approved", "applied", "Apply fix"},
			{"applied", "implemented", "Verify"},
			{"fix_proposed", "changes_requested", "Request changes"},
			{"changes_requested", "fix_proposed", "Propose revised fix"},
			{"confirmed", "dismissed", "Dismiss"},
			{"applied", "dismissed", "Dismiss"},
			{"applied", "auto_resolved", "Auto-resolve"},
			{"detected", "withdrawn", "Withdraw"},
			{"confirmed", "withdrawn", "WithdrawConfirm [guard]"},
			{"fix_proposed", "confirmed", "Reject fix"},
		},
		spine: []string{"detected", "confirmed", "fix_proposed", "fix_approved", "applied", "implemented"},
	}
}

// fanShort is the red-mark minimal: a hub with an incoming edge and
// two outgoing, one a short drop to the card directly below. The
// short edge should fall straight (0–1 bends); endpoint fan-out can
// push its exit off-centre and force a jog around nothing.
func fanShort() fixture {
	return fixture{
		name:  "fan-short",
		nodes: []corpusNode{{"X", 120, 60}, {"H", 120, 60}, {"T", 120, 60}, {"R", 120, 60}},
		edges: []corpusEdge{
			{"X", "H", "in"},
			{"H", "T", "short"},
			{"H", "R", "side"},
		},
		spine: []string{"X", "H", "T"},
	}
}

// reworkPair is the lower red-mark minimal: an antiparallel rework
// pair (changes ⇄ propose) beside the short spine drop into
// approval. The pair should route as two straight parallel lanes;
// the report shows them bending around each other instead.
func reworkPair() fixture {
	return fixture{
		name:  "rework-pair",
		nodes: []corpusNode{{"CR", 120, 60}, {"FP", 120, 60}, {"FA", 120, 60}},
		edges: []corpusEdge{
			{"CR", "FP", "Propose revised fix"},
			{"FP", "CR", "Request changes"},
			{"FP", "FA", "Approve [guard]"},
		},
		spine: []string{"FP", "FA"},
	}
}

// midBundle is the green/yellow-mark minimal: the screenshot's
// middle column reduced to five cards — two long drops sharing one
// channel (Propose fix, Apply fix) beside a short drop (Verify)
// and a terminal skip (Dismiss). The long lanes should hold their
// own channels: no crossing each other (green) and no sustained
// run closer than laneSep (yellow).
func midBundle() fixture {
	return fixture{
		name: "mid-bundle",
		nodes: []corpusNode{
			{"applied", 120, 60}, {"auto_resolved", 120, 60},
			{"implemented", 120, 60}, {"fix_proposed", 120, 60},
			{"dismissed", 120, 60},
		},
		edges: []corpusEdge{
			{"applied", "implemented", "Verify"},
			{"auto_resolved", "fix_proposed", "Propose fix"},
			{"implemented", "fix_proposed", "Apply fix"},
			{"applied", "dismissed", "Dismiss"},
		},
		spine: []string{"applied", "implemented", "fix_proposed"},
	}
}

// jogOffset is the red-mark minimal: two cards with a slight
// horizontal offset and one drop between them. Exiting off-center
// and falling straight (0 bends, entering slightly off-center) fits
// easily — but center-seeking endpoints force an S-jog to the side
// middle instead. Pinned, not arranged: the placer would center the
// cards and hide the router defect this pins.
func jogOffset() fixture {
	return fixture{
		name:  "jog-offset",
		nodes: []corpusNode{{"S", 120, 60}, {"T", 120, 60}},
		edges: []corpusEdge{
			{"S", "T", "drop"},
		},
		pinned: map[string][2]int{"S": {0, 0}, "T": {30, 200}},
	}
}

// allCorpusFixtures lists every fixture the summary runner scores.
// Adding a use case means appending its fixture here plus its
// budget in corpusBudgets — the pass count below is the number
// to optimize when retweaking the router/placer.
func allCorpusFixtures() []fixture {
	return []fixture{
		workflowCycle(), chainShortcut(), diamond(), denseER(),
		disconnected(), spineFlow(), twoClusters(), bugsFull(),
		fanShort(), reworkPair(), midBundle(), jogOffset(),
	}
}

// arrangeFixtureGraph builds a graph from f, arranges it with strat (plus
// the fixture's own spine/clusters profile inputs), lays it out, and
// returns it for scoring.
func arrangeFixtureGraph(t *testing.T, f fixture, strat ArrangeStrategy) *Graph {
	t.Helper()
	g := NewGraph("corpus")
	g.Strategy = strat
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 2000, H: 2000})
	for _, n := range f.nodes {
		if err := g.AddNode(&GraphNode{NodeID: n.id, X: 0, Y: 0, W: n.w, H: n.h}); err != nil {
			t.Fatalf("%s: add node %q: %v", f.name, n.id, err)
		}
	}
	for i, e := range f.edges {
		if err := g.AddEdge(&GraphEdge{
			EdgeID: string(rune('a'+i)) + e.from + e.to,
			FromID: e.from, ToID: e.to,
			Style: EdgeOrthogonal, TargetMarker: MarkerArrow, Label: e.label,
		}); err != nil {
			t.Fatalf("%s: add edge %v: %v", f.name, e, err)
		}
	}
	if f.pinned != nil {
		for _, n := range f.nodes {
			p, ok := f.pinned[n.id]
			if !ok {
				t.Fatalf("%s: pinned fixture missing position for node %q", f.name, n.id)
			}
			g.SetNodePosition(n.id, p[0], p[1])
		}
		g.Layout(g.Bounds())
		return g
	}
	opts := f.opts
	opts.Spine = f.spine
	opts.Clusters = f.clusters
	g.AutoArrange(opts)
	g.Layout(g.Bounds())
	return g
}

// arrangeFixture builds a graph from f, arranges it with strat, lays it out
// at a fixed viewport, and returns its score.
func arrangeFixture(t *testing.T, f fixture, strat ArrangeStrategy) LayoutScore {
	t.Helper()
	return arrangeFixtureGraph(t, f, strat).LayoutScore()
}

// scoreBoth arranges f under both strategies, logs the table, and returns it.
func scoreBoth(t *testing.T, f fixture) (hola, lay LayoutScore) {
	t.Helper()
	hola = arrangeFixture(t, f, ArrangeHola)
	lay = arrangeFixture(t, f, ArrangeDagre)
	t.Logf("%s hola : %+v", f.name, hola)
	t.Logf("%s layered: %+v", f.name, lay)
	return hola, lay
}

func TestStrategy_DefaultIsDagre(t *testing.T) {
	if g := NewGraph("g"); g.Strategy != ArrangeDagre {
		t.Fatalf("zero-value Strategy = %v, want ArrangeDagre", g.Strategy)
	}
	var zero Graph
	if zero.Strategy != ArrangeDagre {
		t.Fatalf("Graph{} Strategy = %v, want ArrangeDagre", zero.Strategy)
	}
}

func TestCorpus_ChainShortcut(t *testing.T) {
	_, lay := scoreBoth(t, chainShortcut())
	if lay.Crossings != 0 {
		t.Errorf("layered crossings = %d, want 0 (layered best case)", lay.Crossings)
	}
	if lay.DownstreamPct != 100 {
		t.Errorf("layered downstream = %.0f%%, want 100", lay.DownstreamPct)
	}
	if lay.NodeHits != 0 {
		t.Errorf("layered node hits = %d, want 0", lay.NodeHits)
	}
}

func TestCorpus_Diamond(t *testing.T) {
	hola, lay := scoreBoth(t, diamond())
	if lay.Crossings != 0 {
		t.Errorf("layered crossings = %d, want 0", lay.Crossings)
	}
	if lay.Crossings > hola.Crossings {
		t.Errorf("layered crossings = %d > hola %d", lay.Crossings, hola.Crossings)
	}
}

func TestCorpus_WorkflowCycle(t *testing.T) {
	hola, lay := scoreBoth(t, workflowCycle())
	if lay.Crossings > hola.Crossings {
		t.Errorf("layered crossings = %d > hola %d — layered must not lose on directed flow", lay.Crossings, hola.Crossings)
	}
	if lay.DownstreamPct < hola.DownstreamPct {
		t.Errorf("layered downstream = %.0f%% < hola %.0f%%", lay.DownstreamPct, hola.DownstreamPct)
	}
	if lay.NodeHits != 0 {
		t.Errorf("layered node hits = %d, want 0 (router must dodge cards)", lay.NodeHits)
	}
}

func TestCorpus_DenseER(t *testing.T) {
	hola, lay := scoreBoth(t, denseER())
	// The product contract for ER under ReverseEdges: referenced base
	// tables surface above their dependents. Positional, not flow-based —
	// the arrows intentionally point upward at the base tables.
	y := layeredPositions(t, denseER())
	for _, base := range []string{"users", "groups"} {
		for _, dep := range []string{"memberships", "assignments"} {
			if y[base] >= y[dep] {
				t.Errorf("base %q Y=%d should be above dependent %q Y=%d",
					base, y[base], dep, y[dep])
			}
		}
	}
	if lay.Crossings > 2 {
		t.Errorf("layered crossings = %d, want <= 2 (M2 optimizer fuel)", lay.Crossings)
	}
	// Crossings must be read next to ink spread: hola buys zero crossings
	// with ~4x the bounding-box area, which ZoomToFit then shrinks.
	if lay.Area*2 > hola.Area {
		t.Errorf("layered area = %d, hola area = %d — layered must use far less ink", lay.Area, hola.Area)
	}
}

// layeredPositions arranges f with the layered strategy and returns node Y by ID.
func layeredPositions(t *testing.T, f fixture) map[string]int {
	t.Helper()
	g := NewGraph("corpus")
	g.Strategy = ArrangeDagre
	g.SetBounds(render.Rect{X: 0, Y: 0, W: 2000, H: 2000})
	for _, n := range f.nodes {
		if err := g.AddNode(&GraphNode{NodeID: n.id, W: n.w, H: n.h}); err != nil {
			t.Fatalf("%s: add node: %v", f.name, err)
		}
	}
	for i, e := range f.edges {
		_ = g.AddEdge(&GraphEdge{
			EdgeID: string(rune('a'+i)) + e.from + e.to,
			FromID: e.from, ToID: e.to, Style: EdgeOrthogonal,
		})
	}
	g.AutoArrange(f.opts)
	out := map[string]int{}
	for _, n := range g.Nodes() {
		out[n.NodeID] = n.Y
	}
	return out
}

func TestCorpus_Disconnected(t *testing.T) {
	for _, strat := range []ArrangeStrategy{ArrangeHola, ArrangeDagre} {
		s := arrangeFixture(t, disconnected(), strat)
		if s.Nodes != 4 || s.Edges != 2 {
			t.Errorf("strat %v: scored %+v, want 4 nodes 2 edges", strat, s)
		}
	}
}

// spineFlow is a branchy workflow: spine A→B→C→D with side states X (off
// B, rejoining at D) and Y (dead end off C). The flow profile must draw
// the spine as one straight line with X and Y as appendages.
func spineFlow() fixture {
	return fixture{
		name:  "spine-flow",
		nodes: []corpusNode{{"A", 80, 40}, {"B", 80, 40}, {"C", 80, 40}, {"D", 80, 40}, {"X", 80, 40}, {"Y", 80, 40}},
		edges: []corpusEdge{
			{"A", "B", "ab"}, {"B", "C", "bc"}, {"C", "D", "cd"},
			{"B", "X", "bx"}, {"X", "D", "xd"}, {"C", "Y", "cy"},
		},
		spine: []string{"A", "B", "C", "D"},
	}
}

// twoClusters is two dense pairs sharing one rank each, joined by a
// bridge: cluster 1 (A,B above C) beside cluster 2 (X,Y above Z), with
// B→Z crossing between them. The schema profile must seat A beside B and
// X beside Y — every grouped node nearer a groupmate than any outsider.
func twoClusters() fixture {
	return fixture{
		name: "two-clusters",
		nodes: []corpusNode{
			{"A", 120, 60}, {"B", 120, 60}, {"X", 120, 60}, {"Y", 120, 60},
			{"C", 120, 60}, {"Z", 120, 60},
		},
		edges: []corpusEdge{
			{"A", "C", ""}, {"B", "C", ""},
			{"X", "Z", ""}, {"Y", "Z", ""},
			{"B", "Z", ""},
		},
		clusters: [][]string{{"A", "B", "C"}, {"X", "Y", "Z"}},
	}
}

func TestCorpus_SpineFlow(t *testing.T) {
	f := spineFlow()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	if dev := g.SpineDeviation(f.spine); dev != 0 {
		t.Errorf("spine deviation = %.0f, want 0 (one straight line)", dev)
	}
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	if s.Crossings != 0 {
		t.Errorf("crossings = %d, want 0", s.Crossings)
	}
}

func TestCorpus_TwoClusters(t *testing.T) {
	f := twoClusters()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	tight, loose := g.ClusterCohesion(f.clusters)
	t.Logf("%s layered: tight=%.0f loose=%.0f score=%+v", f.name, tight, loose, g.LayoutScore())
	if tight == 0 || loose == 0 {
		t.Fatalf("cohesion halves must both be non-zero, got tight=%.0f loose=%.0f", tight, loose)
	}
	if tight >= loose {
		t.Errorf("tight=%.0f >= loose=%.0f — every grouped node needs a groupmate nearer than any outsider", tight, loose)
	}
}

// TestCorpus_DagreArrangesWithoutOverlap pins the structural floor for the
// layered path: no two nodes overlap after any fixture arranges.
func TestCorpus_DagreArrangesWithoutOverlap(t *testing.T) {
	for _, f := range allCorpusFixtures() {
		g := NewGraph("corpus")
		g.Strategy = ArrangeDagre
		g.SetBounds(render.Rect{X: 0, Y: 0, W: 2000, H: 2000})
		for _, n := range f.nodes {
			_ = g.AddNode(&GraphNode{NodeID: n.id, W: n.w, H: n.h})
		}
		for i, e := range f.edges {
			_ = g.AddEdge(&GraphEdge{
				EdgeID: string(rune('a'+i)) + e.from + e.to,
				FromID: e.from, ToID: e.to, Style: EdgeOrthogonal,
			})
		}
		g.AutoArrange(f.opts)
		nodes := g.Nodes()
		for i := 0; i < len(nodes); i++ {
			for j := i + 1; j < len(nodes); j++ {
				a, b := nodes[i], nodes[j]
				aw, ah := nodeSize(a)
				bw, bh := nodeSize(b)
				if a.X < b.X+bw && a.X+aw > b.X && a.Y < b.Y+bh && a.Y+ah > b.Y {
					t.Errorf("%s: overlap %q vs %q", f.name, a.NodeID, b.NodeID)
				}
			}
		}
	}
}

// TestCorpus_BugsFull pins the screenshot report: the full bugs
// workflow must route without edges passing through cards, and
// long skip edges must not cross each other when a lane exists.
// Budgets are deliberately loose (record-and-ratchet): the summary
// runner below is the retuning dial, this test only stops
// regressions from slipping back in silently.
func TestCorpus_BugsFull(t *testing.T) {
	f := bugsFull()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	if dev := g.SpineDeviation(f.spine); dev != 0 {
		t.Errorf("spine deviation = %.0f, want 0 (spine reads as one line)", dev)
	}
	if s.NodeHits != 0 {
		t.Errorf("node hits = %d, want 0 (no edge through a card)", s.NodeHits)
	}
	if s.Crossings > 4 {
		t.Errorf("crossings = %d, want <= 4 (current budget; lower it as the router improves)", s.Crossings)
	}
}

// TestCorpus_BugsFullSideEntry pins the yellow marks: an edge whose
// endpoints are vertically aligned (centres overlap horizontally)
// must enter the destination on the top/bottom, not the side —
// side entry on a stacked pair forces the wrapping detour the
// report shows. Counts violations over the routed polylines.
func TestCorpus_BugsFullSideEntry(t *testing.T) {
	f := bugsFull()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	violations := countSideEntryViolations(g)
	t.Logf("bugs-full side-entry violations = %d", violations)
	if violations > 2 {
		t.Errorf("side-entry violations = %d, want <= 2 (current budget; lower as the picker improves)", violations)
	}
}

// countSideEntryViolations counts edges whose endpoints are
// vertically stacked (centres aligned, rects separated) but whose
// routed polyline enters the destination from the side — the
// yellow mark: side entry on a stacked pair forces the wrapping
// detour.
func countSideEntryViolations(g *Graph) int {
	routes := g.avoidEdgeRoutes()
	rectOf := map[string]render.Rect{}
	for _, n := range g.Nodes() {
		nw, nh := nodeSize(n)
		rectOf[n.NodeID] = render.Rect{X: n.X, Y: n.Y, W: nw, H: nh}
	}
	violations := 0
	for _, e := range g.Edges() {
		pts, ok := routes[e.EdgeID]
		if !ok || len(pts) < 2 {
			continue
		}
		src, dst := rectOf[e.FromID], rectOf[e.ToID]
		scx := float64(src.X + src.W/2)
		dcx := float64(dst.X + dst.W/2)
		// Vertically stacked: horizontal centres within a quarter
		// card width, destination strictly below/above the source.
		aligned := scdotAbs(int(scx-dcx)) < minInt(src.W, dst.W)/4
		separated := dst.Y >= src.Y+src.H || src.Y >= dst.Y+dst.H
		if !(aligned && separated) {
			continue
		}
		// Entry side = direction of the last segment.
		last := pts[len(pts)-1]
		prev := pts[len(pts)-2]
		dx, dy := last.X-prev.X, last.Y-prev.Y
		if absFloat(dy) < absFloat(dx) {
			violations++
		}
	}
	return violations
}

// TestCorpus_FanShort pins the hub fan-out under the workflow port rule:
// the backbone link (H→T) reserves the exact center slot on both ends and
// falls straight with zero bends even as fan-out grows around the hub; the
// branch exits off-center instead. The side edge (H→R) legitimately needs
// 2 bends (side-to-side with Δy≠0), so the assertion scopes to the short
// edge only — maxEdgeBends would blame the wrong edge.
func TestCorpus_FanShort(t *testing.T) {
	f := fanShort()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	logRoutes(t, g)
	bends := edgeBendsOf(g)
	for _, e := range g.Edges() {
		if e.FromID == "H" && e.ToID == "T" {
			if bends[e.EdgeID] != 0 {
				t.Errorf("short drop H→T bends = %d, want 0 (backbone reserves center)", bends[e.EdgeID])
			}
		}
	}
}

// TestCorpus_ReworkPair pins the antiparallel pair under the workflow port
// rule: the forward drop stays bottom/top while the rework backlink runs the
// side channel, so the U-turn needs 2 bends by construction. Current budget
// is 2 bends per edge with no crossings; want fewer bends only if the side
// channel ever routes tighter.
func TestCorpus_ReworkPair(t *testing.T) {
	f := reworkPair()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	logRoutes(t, g)
	if s.Crossings != 0 {
		t.Errorf("crossings = %d, want 0 (pair should hold two parallel lanes)", s.Crossings)
	}
	if b := maxEdgeBends(g); b > 2 {
		t.Errorf("max per-edge bends = %d, want <= 2 (side-channel U-turn)", b)
	}
}

// TestCorpus_MidBundle pins the bundled long drops under the workflow port
// rule: forward lanes stay bottom/top with symmetric fan-out ports. Current
// budget is 1 crossing — the symmetric merge ports jog the implemented lane
// into the auto_resolved lane's channel. Want 0; tighten when lane ordering
// learns to hold the channels apart.
func TestCorpus_MidBundle(t *testing.T) {
	f := midBundle()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	logRoutes(t, g)
	if s.Crossings > 1 {
		t.Errorf("crossings = %d, want <= 1 (lanes should hold their channels)", s.Crossings)
	}
	// Current budget is 1: the auto_resolved→fix_proposed lane runs
	// 9px from the applied→dismissed lane (the yellow mark). Want 0;
	// tighten when the router spreads bundled lanes apart.
	if s.CloseLanes > 1 {
		t.Errorf("close lanes = %d, want <= 1 (parallel runs need >= %d separation)", s.CloseLanes, laneSep)
	}
}

// edgeBendsOf returns per-edge bend counts (polyline vertices minus
// endpoints) keyed by EdgeID for the graph's current routes.
func edgeBendsOf(g *Graph) map[string]int {
	routes := g.avoidEdgeRoutes()
	out := map[string]int{}
	for _, e := range g.Edges() {
		pts, ok := routes[e.EdgeID]
		if !ok || len(pts) < 2 {
			continue
		}
		out[e.EdgeID] = len(pts) - 2
	}
	return out
}

// maxEdgeBends returns the largest per-edge bend count across the
// graph's current routes.
func maxEdgeBends(g *Graph) int {
	best := 0
	for _, b := range edgeBendsOf(g) {
		if b > best {
			best = b
		}
	}
	return best
}

// logRoutes dumps every routed polyline: node frames plus each
// edge's vertices, so a bend/cross/lane failure shows where the
// router went.
func logRoutes(t *testing.T, g *Graph) {
	t.Helper()
	for _, n := range g.Nodes() {
		nw, nh := nodeSize(n)
		t.Logf("node %-14s x=%d y=%d w=%d h=%d", n.NodeID, n.X, n.Y, nw, nh)
	}
	routes := g.avoidEdgeRoutes()
	for _, e := range g.Edges() {
		pts, ok := routes[e.EdgeID]
		if !ok {
			t.Logf("edge %-14s→%-14s <unrouted>", e.FromID, e.ToID)
			continue
		}
		t.Logf("edge %-14s→%-14s bends=%d mismatch=%v finalstub=%.0f pts=%v",
			e.FromID, e.ToID, len(pts)-2, entryMismatch(pts), finalStubLen(pts), pts)
	}
}

// TestCorpus_JogOffset pins the red mark: a slightly offset drop
// should exit off-center and fall straight (0 bends, entering
// slightly off-center) instead of jogging to the side middle.
// Current budget is the recorded 2-bend S-jog; want 0 — tighten
// when the endpoint picker learns off-center straight lanes.
func TestCorpus_JogOffset(t *testing.T) {
	f := jogOffset()
	g := arrangeFixtureGraph(t, f, ArrangeDagre)
	s := g.LayoutScore()
	t.Logf("%s layered: %+v", f.name, s)
	logRoutes(t, g)
	if b := maxEdgeBends(g); b > 2 {
		t.Errorf("max per-edge bends = %d, want <= 2 (recorded S-jog; want 0)", b)
	}
}

func scdotAbs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// corpusBudget is the pass threshold for one fixture under ArrangeDagre:
// the summary counts a fixture as passing when every field is
// within budget. Keep budgets next to the corpus so adding a use
// case is one row here plus one fixture above.
type corpusBudget struct {
	maxCrossings int
	maxNodeHits  int
	maxLabelHits int
	// maxMismatch caps LayoutScore.EntryMismatch net-axis vs
	// entry-axis disagreements; -1 skips the check for fixtures
	// where side entry is legitimate (e.g. dense ER fans into
	// row anchors).
	maxMismatch int
	// maxCloseLanes caps LayoutScore.CloseLanes sustained
	// parallel runs closer than laneSep; -1 skips it.
	maxCloseLanes int
	// maxBends caps the worst per-edge bend count; -1 skips it.
	maxBends int
}

func corpusBudgets() map[string]corpusBudget {
	return map[string]corpusBudget{
		"workflow-cycle": {maxCrossings: 2, maxNodeHits: 0, maxLabelHits: 6, maxMismatch: -1, maxCloseLanes: -1, maxBends: -1},
		"chain-shortcut": {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 2, maxMismatch: -1, maxCloseLanes: 0, maxBends: -1},
		"diamond":        {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 2, maxMismatch: -1, maxCloseLanes: 0, maxBends: -1},
		"dense-er":       {maxCrossings: 2, maxNodeHits: 0, maxLabelHits: 8, maxMismatch: -1, maxCloseLanes: -1, maxBends: -1},
		"disconnected":   {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 2, maxMismatch: -1, maxCloseLanes: 0, maxBends: -1},
		"spine-flow":     {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 4, maxMismatch: 0, maxCloseLanes: 0, maxBends: -1},
		"two-clusters":   {maxCrossings: 2, maxNodeHits: 0, maxLabelHits: 4, maxMismatch: -1, maxCloseLanes: -1, maxBends: -1},
		"bugs-full":      {maxCrossings: 4, maxNodeHits: 0, maxLabelHits: 10, maxMismatch: -1, maxCloseLanes: -1, maxBends: -1},
		"fan-short":      {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 2, maxMismatch: 0, maxCloseLanes: 0, maxBends: 2},
		"rework-pair":    {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 4, maxMismatch: 0, maxCloseLanes: 0, maxBends: 1},
		"mid-bundle":     {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 4, maxMismatch: 1, maxCloseLanes: 1, maxBends: 2},
		"jog-offset":     {maxCrossings: 0, maxNodeHits: 0, maxLabelHits: 1, maxMismatch: 0, maxCloseLanes: 0, maxBends: 2},
	}
}

// TestCorpus_Summary is the retuning dial: it scores every fixture
// under ArrangeDagre, checks it against corpusBudgets, and logs one
// PASS/FAIL row per fixture plus the total pass count. Run it with
// `go test ./graphs -run 'TestCorpus' -v` and watch the
// "corpus pass" line while tweaking the placer, the endpoint
// picker (chooseEdgeEndpoints), or the avoid router options —
// a change that raises the pass count without growing Area is a
// win. Tighten a budget once its fixture passes with headroom;
// append a fixture (plus budget row) for every new report.
func TestCorpus_Summary(t *testing.T) {
	budgets := corpusBudgets()
	passed, total := 0, 0
	for _, f := range allCorpusFixtures() {
		total++
		g := arrangeFixtureGraph(t, f, ArrangeDagre)
		s := g.LayoutScore()
		b, ok := budgets[f.name]
		if !ok {
			t.Errorf("%s: no budget row — add one to corpusBudgets", f.name)
			continue
		}
		failures := []string{}
		if s.Crossings > b.maxCrossings {
			failures = append(failures, "crossings")
		}
		if s.NodeHits > b.maxNodeHits {
			failures = append(failures, "nodehits")
		}
		if s.LabelHits > b.maxLabelHits {
			failures = append(failures, "labelhits")
		}
		if b.maxMismatch >= 0 && s.EntryMismatch > b.maxMismatch {
			failures = append(failures, "mismatch")
		}
		if b.maxCloseLanes >= 0 && s.CloseLanes > b.maxCloseLanes {
			failures = append(failures, "closelanes")
		}
		maxBends := -1
		if b.maxBends >= 0 {
			maxBends = maxEdgeBends(g)
			if maxBends > b.maxBends {
				failures = append(failures, "bends")
			}
		}
		status := "PASS"
		if len(failures) > 0 {
			status = "FAIL(" + stringJoin(failures, ",") + ")"
		} else {
			passed++
		}
		t.Logf("corpus %-15s %s crossings=%d/%d nodehits=%d/%d labelhits=%d/%d mismatch=%d closelanes=%d maxbends=%d area=%d downstream=%.0f%%",
			f.name, status, s.Crossings, b.maxCrossings, s.NodeHits, b.maxNodeHits,
			s.LabelHits, b.maxLabelHits, s.EntryMismatch, s.CloseLanes, maxBends, s.Area, s.DownstreamPct)
	}
	t.Logf("corpus pass %d/%d", passed, total)
}

func stringJoin(ss []string, sep string) string {
	out := ""
	for i, s := range ss {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
