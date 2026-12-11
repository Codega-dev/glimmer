package charts

// Sankey frame contract: a MarkSankey layer reads two bound frames, the
// shape a funnel source returns. The stages frame (name "funnel")
// carries one row per workflow state in workflow order — "stage" (name),
// "count" (current inventory), "medianSecs" (median dwell, optional,
// "avgSecs" accepted as a legacy fallback), "p90Secs" (optional),
// "stateId" (the join key, optional), and one terminal signal, "kind"
// == "terminal" or "category" == "done". The links frame (name
// "funnel-links") carries one row per in-window move — "from" and "to"
// (state ids) plus "count" and optional "medianSecs". A links frame may
// be absent: the stages still draw, with no ribbons between them. Links
// naming a stage that is not drawn are dropped — a flow needs both ends.
// Without the terminal signal every stage stays in the chain and every
// link is a chain move; statistics and uncertainty do not apply to this
// mark.
const (
	sankeyStagesFrame = "funnel"
	sankeyLinksFrame  = "funnel-links"
)

// FlowBranches selects which exits a flow layer draws. All gives every
// exit its own pillar; MainPath collapses exits into one wedge per step
// (the funnel); Top3Other pools minor exits into one grey pillar.
type FlowBranches int

const (
	BranchAll FlowBranches = iota
	BranchMain
	BranchTop3Other
)

// FlowShape selects pillars-and-bands (ShapeFlow) or the horizontal
// bar-and-wedge funnel (ShapeFunnel).
type FlowShape int

const (
	ShapeFlow FlowShape = iota
	ShapeFunnel
)

// DwellStat selects the time-in-stage statistic. Dwell is long-tailed,
// so the mean is never offered — only median, optionally with p90.
type DwellStat int

const (
	DwellMedian DwellStat = iota
	DwellMedianP90
)

// FlowOutcome is the three-word outcome vocabulary. Band colour encodes
// only this: advanced (Primary), reopened (Warning), exited (Error).
type FlowOutcome int

const (
	OutcomeAdvanced FlowOutcome = iota
	OutcomeReopened
	OutcomeExited
	OutcomeOther
)

// Flow geometry follows the design: one linear scale for the whole
// diagram, so pillar height (stock now) and band thickness (moves) share
// it and the bands entering a pillar sum to its height. Pillar width and
// gutters are Space multiples the widget owns; a 2px floor keeps one move
// visible and an empty stage silent.
const (
	sankeyNodeWFrac    = 0.55 // node width share of its column
	sankeyNodeWMinMult = 3    // narrower pillars read as ticks, not pillars
	sankeyNodeWMaxMult = 8    // wider pillars eat the ribbon gutters
	sankeyHairline     = 2.0  // zero inventory reads as a gate, not nothing
	sankeyStackGapMult = 1    // stacked nodes share one column, so gutters keep them distinct
	sankeyCurveSteps   = 16   // bezier tessellation per forward ribbon
	// sankeyDimOpacity is the resting strength of everything a hover does
	// not touch: the touched band/pillar stays lit, the rest drops here.
	sankeyDimOpacity = 0.12
	// sankeyLabelMinW is the narrowest gutter still worth labelling;
	// below it the name would truncate to the ellipsis alone.
	sankeyLabelMinW = 12
	// sankeyInsideOverMult is the band thickness in Space multiples above which the
	// percentage and count sit inside the band; thinner bands move their
	// numbers to the target state's caption.
	sankeyInsideOverMult = 10
)

// sankeyNode is one drawn box: a chain stage at its home column, or a
// terminal exit repeated at the layer it left from (plus unsettled
// stock, if any, in a final column). value is always inventory —
// countNow for chain stages and for terminal states — so every node
// shares one height scale and every label reads a count.
type sankeyNode struct {
	id       string
	name     string
	value    float64 // inventory; NaN reads as unmeasured, never zero
	size     float64 // layout height: max of stock, inflow, outflow
	dwell    float64 // median seconds, chain only; NaN when unmeasured or an exit
	p90      float64 // p90 seconds, chain only; NaN when unbound
	terminal bool
	home     bool // chain stage at its home column; instances stack below it
	linked   bool // a kept flow touches this node
	col      int
}

// needsOutsideLabel reports whether a hairline node earns its overflow
// caption: stock on hand, or flow through it. A zero-stock flowless
// stage is a positional tick, not a labeled fact — naming every one of
// them is what turns a quiet window into alphabet soup.
func (nd sankeyNode) needsOutsideLabel() bool {
	return nd.linked || sval(nd.value) > 0
}

// sankeyLink is one in-window flow between drawn nodes. outcome is the
// three-word vocabulary the band colour encodes; backward marks a move
// to an earlier stage, which leaves by the return lane rather than
// looping back across the diagram.
type sankeyLink struct {
	from, to int
	value    float64
	outcome  FlowOutcome
	backward bool
	dropout  bool
	median   float64 // median seconds on the move; NaN when unbound
}
