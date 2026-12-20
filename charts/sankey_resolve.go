package charts

import (
	"math"
	"sort"
	"strconv"

	"github.com/ricochet2200/glimmer/data"
)

// sankeyFlow is the resolved diagram: nodes in column-major order (each
// column's chain stage first, then its exits largest-first) plus the
// joined links.
type sankeyFlow struct {
	nodes []sankeyNode
	links []sankeyLink
	// general marks a flow read by resolveGeneralSankey: laid out by
	// sankeyGeneralLayout and painted by paintSankeyGeneral, not by the
	// workflow funnel's pipeline.
	general bool
	// cache is the general layout last computed and the inputs it was
	// computed for.
	cache    *sankeyPlaced
	cacheKey sankeyGenKey
}

// resolveSankey binds a Sankey layer against the stages and links frames
// into one series. The series' xs/ys/cats carry the nodes (column index,
// inventory, name) so the generic scales, legend and identity machinery
// keep working; the diagram itself rides the sankey payload, which paints
// from the plot rect.

func resolveSankey(frames []data.Frame, l Layer) []series {
	if l.FlowMode == FlowGeneral {
		return resolveGeneralSankey(frames, l)
	}
	var stages, links *data.Frame
	for i := range frames {
		switch frames[i].Name {
		case sankeyStagesFrame:
			if stages == nil {
				stages = &frames[i]
			}
		case sankeyLinksFrame:
			if links == nil {
				links = &frames[i]
			}
		}
	}
	if stages == nil || stages.Len() == 0 {
		return nil
	}
	st := resolveSankeyStagesFrame(stages, l)
	if st == nil {
		return nil
	}
	if links != nil {
		st.resolveSankeyLinksFrame(links, l)
	}
	st.settleTerminalStock()
	if l.Branches == BranchTop3Other {
		st.poolTop3OtherExits()
	}
	return st.finishSankeyFlow(l)
}

// sankeyStages carries the chain and terminal state resolveSankey derives
// from the stages frame for the links and pooling passes.
type sankeyStages struct {
	stages    *data.Frame
	nodes     []sankeyNode
	links     []sankeyLink
	byKey     map[string]int
	instAt    map[string]int
	hasExit   map[string]bool
	termCount map[string]float64
	termName  map[string]string
	termID    map[string]string
}

// reg records id/name keys for a node index.
func (st *sankeyStages) reg(id, name string, idx int) {
	if id != "" {
		st.byKey["i\x00"+id] = idx
	}
	if name != "" {
		st.byKey["n\x00"+name] = idx
	}
}

// lookup resolves a link endpoint by id, then by name.
func (st *sankeyStages) lookup(s string) (int, bool) {
	if i, ok := st.byKey["i\x00"+s]; ok {
		return i, true
	}
	i, ok := st.byKey["n\x00"+s]
	return i, ok
}

// resolveSankeyStagesFrame binds the stages frame columns and builds the
// home chain plus the terminal stock.
func resolveSankeyStagesFrame(stages *data.Frame, l Layer) *sankeyStages {
	nameF, ok := sankeyStringCol(*stages, l.X, "stage")
	if !ok {
		return nil
	}
	countF, ok := sankeyNumericCol(*stages, l.Y, "count")
	if !ok {
		return nil
	}
	st := &sankeyStages{
		stages:    stages,
		byKey:     map[string]int{},
		instAt:    map[string]int{},
		hasExit:   map[string]bool{},
		termCount: map[string]float64{},
		termName:  map[string]string{},
		termID:    map[string]string{},
	}
	var dwellF, p90F, idF *data.Field
	if f, ok := stages.Field("medianSecs"); ok && f.Kind == data.KindNumber {
		dwellF = &f
	} else if f, ok := stages.Field("avgSecs"); ok && f.Kind == data.KindNumber {
		dwellF = &f
	}
	if f, ok := stages.Field("p90Secs"); ok && f.Kind == data.KindNumber {
		p90F = &f
	}
	if f, ok := stages.Field("stateId"); ok && f.Kind == data.KindString {
		idF = &f
	}
	isTerminal := func(r int) bool {
		if f, ok := stages.Field("kind"); ok && f.Kind == data.KindString && f.Str(r) == "terminal" {
			return true
		}
		if f, ok := stages.Field("category"); ok && f.Kind == data.KindString && f.Str(r) == "done" {
			return true
		}
		return false
	}
	// State keys live in disjoint id/name spaces so one map serves both.
	stateKey := func(id, name string) string {
		if id != "" {
			return "i\x00" + id
		}
		return "n\x00" + name
	}
	var chain []sankeyNode
	chainPos := map[string]int{}
	for r := 0; r < stages.Len(); r++ {
		var id string
		if idF != nil {
			id = idF.Str(r)
		}
		name := nameF.Str(r)
		if id == "" && name == "" {
			continue
		}
		count := countF.Num(r)
		dwell := math.NaN()
		if dwellF != nil {
			dwell = dwellF.Num(r)
		}
		p90 := math.NaN()
		if p90F != nil {
			p90 = p90F.Num(r)
		}
		if isTerminal(r) {
			k := stateKey(id, name)
			st.termCount[k] = count
			st.termName[k] = name
			st.termID[k] = id
			continue
		}
		chainPos[stateKey(id, name)] = len(chain)
		chain = append(chain, sankeyNode{id: id, name: name, value: count, dwell: dwell, p90: p90, home: true, col: len(chain)})
	}
	// A workflow of nothing but terminals has no chain to exit from;
	// lay it out ungrouped rather than drawing an empty diagram.
	if len(chain) == 0 {
		for r := 0; r < stages.Len(); r++ {
			var id string
			if idF != nil {
				id = idF.Str(r)
			}
			name := nameF.Str(r)
			if id == "" && name == "" {
				continue
			}
			dwell := math.NaN()
			if dwellF != nil {
				dwell = dwellF.Num(r)
			}
			p90 := math.NaN()
			if p90F != nil {
				p90 = p90F.Num(r)
			}
			chainPos[stateKey(id, name)] = len(chain)
			chain = append(chain, sankeyNode{id: id, name: name, value: countF.Num(r), dwell: dwell, p90: p90, home: true, col: len(chain)})
		}
		st.termCount = map[string]float64{}
		st.termName = map[string]string{}
		st.termID = map[string]string{}
	}
	st.nodes = append([]sankeyNode(nil), chain...)
	for i, nd := range st.nodes {
		st.reg(nd.id, nd.name, i)
	}
	return st
}

// resolveSankeyLinksFrame resolves the links frame moves against the chain.
func (st *sankeyStages) resolveSankeyLinksFrame(links *data.Frame, l Layer) {
	fromF, ok1 := links.Field("from")
	toF, ok2 := links.Field("to")
	linkCountF, ok3 := sankeyNumericCol(*links, "", "count")
	var linkDwellF *data.Field
	if f, ok := links.Field("medianSecs"); ok && f.Kind == data.KindNumber {
		linkDwellF = &f
	} else if f, ok := links.Field("avgSecs"); ok && f.Kind == data.KindNumber {
		linkDwellF = &f
	}
	if ok1 && ok2 && ok3 && fromF.Kind == data.KindString && toF.Kind == data.KindString {
		for r := 0; r < links.Len(); r++ {
			v := linkCountF.Num(r)
			if math.IsNaN(v) || v <= 0 {
				continue
			}
			fi, ok := st.lookup(fromF.Str(r))
			if !ok {
				continue
			}
			linkMed := math.NaN()
			if linkDwellF != nil {
				linkMed = linkDwellF.Num(r)
			}
			toS := toF.Str(r)
			var ti int
			dropout := false
			backward := false
			outcome := OutcomeAdvanced
			if tk := terminalKey(st.termCount, toS); tk != "" {
				// BranchMain collapses every exit into one wedge per
				// step: all terminals leaving one column share a
				// pooled "Exited" instance. BranchTop3Other pools
				// only minor exits; BranchAll keeps every exit.
				poolKey := tk
				poolName := st.termName[tk]
				poolID := st.termID[tk]
				poolVal := st.termCount[tk]
				if l.Branches == BranchMain {
					poolKey = "pooled-exited"
					poolName = "Exited"
					poolID = ""
					poolVal = math.NaN()
				}
				// Exit instance one layer past its source, repeated
				// per layer when several stages drain to one state.
				icol := st.nodes[fi].col + 1
				ik := strconv.Itoa(icol) + "\x00" + poolKey
				var ok bool
				if ti, ok = st.instAt[ik]; !ok {
					ti = len(st.nodes)
					st.instAt[ik] = ti
					st.nodes = append(st.nodes, sankeyNode{
						id: poolID, name: poolName, value: poolVal,
						dwell: math.NaN(), terminal: true, col: icol,
					})
					st.reg(poolID, poolName, ti)
					st.hasExit[tk] = true
				}
				dropout = true
				outcome = OutcomeExited
			} else if j, ok := st.lookup(toS); ok {
				ti = j
				// A move back to an earlier column leaves by the
				// return lane above the band, drawn straight back to
				// the home pillar — never a second copy of the
				// state. The band paints in Warning with its own
				// label, so direction, position and text each tell
				// it apart from an Error exit.
				if st.nodes[j].col < st.nodes[fi].col {
					backward = true
					outcome = OutcomeReopened
				}
			} else {
				continue
			}
			if fi == ti {
				continue
			}
			st.nodes[fi].linked = true
			st.nodes[ti].linked = true
			st.links = append(st.links, sankeyLink{
				from: fi, to: ti, value: v, outcome: outcome,
				backward: backward, dropout: dropout, median: linkMed,
			})
		}
	}
}

// settleTerminalStock places terminal stock with no window exit in a final
// column, largest first.
func (st *sankeyStages) settleTerminalStock() {
	// Terminal stock with no window exit still reads: settled instances
	// in a final column, largest first. Zero stock keeps a hairline so
	// the state stays present rather than silently vanishing.
	var settled []string
	for tk := range st.termCount {
		if !st.hasExit[tk] {
			settled = append(settled, tk)
		}
	}
	sort.Strings(settled)
	if len(settled) > 0 {
		sort.SliceStable(settled, func(a, b int) bool {
			return sval(st.termCount[settled[a]]) > sval(st.termCount[settled[b]])
		})
		endCol := 0
		for _, nd := range st.nodes {
			if nd.col+1 > endCol {
				endCol = nd.col + 1
			}
		}
		for _, tk := range settled {
			ti := len(st.nodes)
			st.nodes = append(st.nodes, sankeyNode{
				id: st.termID[tk], name: st.termName[tk], value: st.termCount[tk],
				dwell: math.NaN(), terminal: true, col: endCol,
			})
			st.reg(st.termID[tk], st.termName[tk], ti)
		}
	}
}

// poolTop3OtherExits merges minor terminal pillars past three per column
// into one grey Other.
func (st *sankeyStages) poolTop3OtherExits() {
	// BranchTop3Other pools minor exits per column: past three terminal
	// pillars the rest merge into one grey "Other" that keeps its own
	// caption. Links re-point at the pool with their own widths, so
	// every band still means its count; the pool's stock is the summed
	// stock of what it absorbed.
	byCol := map[int][]int{}
	for i, nd := range st.nodes {
		if nd.terminal {
			byCol[nd.col] = append(byCol[nd.col], i)
		}
	}
	drop := map[int]bool{}
	poolFor := map[int]int{}
	for col, lst := range byCol {
		if len(lst) <= 3 {
			continue
		}
		ord := append([]int(nil), lst...)
		sort.SliceStable(ord, func(a, b int) bool {
			return sval(st.nodes[ord[a]].value) > sval(st.nodes[ord[b]].value)
		})
		stock := 0.0
		for _, oi := range ord[3:] {
			if v := st.nodes[oi].value; !math.IsNaN(v) && v > 0 {
				stock += v
			}
			drop[oi] = true
		}
		pi := len(st.nodes)
		st.nodes = append(st.nodes, sankeyNode{
			name: "Other", value: stock, terminal: true, col: col, linked: true,
		})
		for _, oi := range ord[3:] {
			poolFor[oi] = pi
		}
	}
	if len(drop) > 0 {
		keep := make([]sankeyNode, 0, len(st.nodes))
		remap := make([]int, len(st.nodes))
		for oi, nd := range st.nodes {
			if drop[oi] {
				remap[oi] = -1
				continue
			}
			remap[oi] = len(keep)
			keep = append(keep, nd)
		}
		st.nodes = keep
		var kept []sankeyLink
		for _, fl := range st.links {
			if drop[fl.to] {
				fl.to = remap[poolFor[fl.to]]
				fl.outcome = OutcomeOther
			}
			if drop[fl.from] {
				continue
			}
			fl.from = remap[fl.from]
			kept = append(kept, fl)
		}
		st.links = kept
	}
}

// finishSankeyFlow orders the nodes, pools BranchMain wedges, promotes the
// chain end, sizes the pillars, and assembles the series.
func (st *sankeyStages) finishSankeyFlow(l Layer) []series {
	inv := make([]int, len(st.nodes))
	nn := make([]sankeyNode, len(st.nodes))
	for ni, oi := range columnOrder(st.nodes) {
		nn[ni] = st.nodes[oi]
		inv[oi] = ni
	}
	st.nodes = nn
	for i := range st.links {
		st.links[i].from = inv[st.links[i].from]
		st.links[i].to = inv[st.links[i].to]
	}
	// BranchMain pools exits per step: a pooled wedge's height is the
	// window moves that left there, so the wedge stays on the shared
	// scale even though no stock column backs it.
	if l.Branches == BranchMain {
		sums := map[int]float64{}
		for _, fl := range st.links {
			if fl.dropout {
				sums[fl.to] += fl.value
			}
		}
		for idx, v := range sums {
			if math.IsNaN(st.nodes[idx].value) {
				st.nodes[idx].value = v
				st.nodes[idx].linked = true
			}
		}
	}
	// The terminal that ends the chain paints as the advance, not an
	// exit: of the dropouts into the final column, the largest is the
	// resolved end state (the purple band), while exits off earlier
	// columns — and smaller shares of the last — stay Error. A single
	// stage fanning to exits has no chain to end, so nothing promotes.
	chainStages := 0
	for _, nd := range st.nodes {
		if nd.home && !nd.terminal {
			chainStages++
		}
	}
	maxCol := 0
	for _, nd := range st.nodes {
		if nd.col > maxCol {
			maxCol = nd.col
		}
	}
	if chainStages >= 2 {
		best, bestV := -1, -1.0
		for i := range st.links {
			fl := st.links[i]
			if fl.dropout && st.nodes[fl.to].col == maxCol && fl.value > bestV {
				best, bestV = i, fl.value
			}
		}
		if best >= 0 {
			st.links[best].outcome = OutcomeAdvanced
		}
	}
	flow := sankeyFlow{nodes: st.nodes, links: st.links}
	// Pillar height is the stage's volume — max of stock, inflow and
	// outflow — so every anchor stack tiles within its pillar and no
	// band overhangs into the legend or the next column. Well-behaved
	// windows (flows that sum to stock) render exactly as stock pillars;
	// only contradictory data grows a pillar past its stock, and the
	// captions keep naming the stock either way.
	inSum := make([]float64, len(st.nodes))
	outSum := make([]float64, len(st.nodes))
	for _, fl := range flow.links {
		if v := fl.value; !math.IsNaN(v) && v > 0 {
			inSum[fl.to] += v
			outSum[fl.from] += v
		}
	}
	for i := range flow.nodes {
		sz := 0.0
		if v := flow.nodes[i].value; !math.IsNaN(v) && v > sz {
			sz = v
		}
		if inSum[i] > sz {
			sz = inSum[i]
		}
		if outSum[i] > sz {
			sz = outSum[i]
		}
		flow.nodes[i].size = sz
	}
	s := series{layer: l, sankey: &flow}
	s.xs = make([]float64, len(st.nodes))
	s.ys = make([]float64, len(st.nodes))
	s.cats = make([]string, len(st.nodes))
	s.dwell = make([]float64, len(st.nodes))
	s.dwellP90 = make([]float64, len(st.nodes))
	for i, nd := range st.nodes {
		s.xs[i] = float64(nd.col)
		s.ys[i] = nd.value
		s.cats[i] = nd.name
		s.dwell[i] = nd.dwell
		s.dwellP90[i] = nd.p90
	}
	s.label = l.Label
	if s.label == "" {
		s.label = st.stages.Name
	}
	s.srcKey = "sankey\x00" + st.stages.Name
	return []series{s}
}

// terminalKey matches a link endpoint against the terminal states by id
// first, then by name, returning the state's key or "".
func terminalKey(termCount map[string]float64, s string) string {
	if _, ok := termCount["i\x00"+s]; ok {
		return "i\x00" + s
	}
	if _, ok := termCount["n\x00"+s]; ok {
		return "n\x00" + s
	}
	return ""
}

// sval orders node values with unmeasured stock last.
func sval(v float64) float64 {
	if math.IsNaN(v) {
		return -1
	}
	return v
}

// columnOrder returns node indices column-major: each column's chain
// stage first, then its exits largest-first. The paint stacks them in
// this order, so order is layout.
func columnOrder(nodes []sankeyNode) []int {
	byCol := map[int][]int{}
	maxCol := -1
	for i, nd := range nodes {
		byCol[nd.col] = append(byCol[nd.col], i)
		if nd.col > maxCol {
			maxCol = nd.col
		}
	}
	var out []int
	for c := 0; c <= maxCol; c++ {
		lst := byCol[c]
		sort.SliceStable(lst, func(a, b int) bool {
			ha, hb := nodes[lst[a]].home, nodes[lst[b]].home
			if ha != hb {
				return ha
			}
			return sval(nodes[lst[a]].value) > sval(nodes[lst[b]].value)
		})
		out = append(out, lst...)
	}
	return out
}

// columnMajor is columnOrder applied in place, for tests that build
// flows by hand.
func columnMajor(nodes []sankeyNode) []sankeyNode {
	ord := columnOrder(nodes)
	out := make([]sankeyNode, len(nodes))
	for ni, oi := range ord {
		out[ni] = nodes[oi]
	}
	return out
}

// sankeyStringCol picks a name column: the layer binding when it names a
// string column, else the preferred column, else the first string column.
func sankeyStringCol(fr data.Frame, bound, preferred string) (data.Field, bool) {
	if bound != "" {
		if f, ok := fr.Field(bound); ok && f.Kind == data.KindString {
			return f, true
		}
	}
	if preferred != "" {
		if f, ok := fr.Field(preferred); ok && f.Kind == data.KindString {
			return f, true
		}
	}
	return fr.FirstOfKind(data.KindString)
}

// sankeyNumericCol picks a value column on the same terms, over numbers.
func sankeyNumericCol(fr data.Frame, bound, preferred string) (data.Field, bool) {
	if bound != "" {
		if f, ok := fr.Field(bound); ok && f.Kind == data.KindNumber {
			return f, true
		}
	}
	if preferred != "" {
		if f, ok := fr.Field(preferred); ok && f.Kind == data.KindNumber {
			return f, true
		}
	}
	return fr.FirstOfKind(data.KindNumber)
}
