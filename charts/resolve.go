package charts

import (
	"math"
	"sort"

	"github.com/ricochet2200/glimmer/data"
	"github.com/ricochet2200/glimmer/numfmt"
	"github.com/ricochet2200/glimmer/stats"
)

// series is one resolved, renderable series: a layer's spec bound to concrete
// numbers, with its statistic already applied and its uncertainty already
// turned into lo/hi bounds. Everything downstream — scales, painters, the
// crosshair — reads this and never touches a Frame again.
//
// xs and ys are in data space, not pixels. Keeping the projection out of
// resolution is what lets a zoom re-project without re-running any statistic.
type series struct {
	label string
	layer Layer

	xs []float64
	ys []float64
	// los and his bound the uncertainty band, or are nil when the series
	// carries none.
	los, his []float64

	// dwell carries per-sample dwell seconds for a funnel layer, read from
	// the frame's medianSecs column (avgSecs as a legacy fallback) when
	// one is bound. NaN where the stage went untouched — rendered as no
	// dwell text, never zero. Nil for every other mark.
	dwell []float64

	// dwellP90 carries the p90 dwell alongside dwell, from p90Secs.
	dwellP90 []float64

	// cats holds the category label per sample for a band-scaled layer.
	cats []string

	// labels holds the text to write over each sample (Layer.LabelBy), or nil.
	labels []string

	// sankey carries the resolved flow diagram for a Sankey layer, which
	// paints from the plot rect rather than projecting samples. Nil for
	// every other mark.
	sankey *sankeyFlow

	// fit is the regression behind a StatLinReg series, kept so the legend
	// can report r² — the number that says whether the line means anything.
	fit *stats.Fit

	// baseline is the per-sample stack base for a stacked layer; nil when the
	// layer is unstacked, in which case the mark falls to the axis zero.
	baseline []float64

	yAxis  int
	unit   string
	format numfmt.Format
	xUnit  string

	colorIdx int
	hidden   bool
	// srcKey identifies the series across refreshes so its colour and its
	// legend toggle survive new data arriving.
	srcKey string
}

// len is the sample count.
func (s series) len() int { return len(s.xs) }

// hasBand reports whether the series carries uncertainty bounds to paint.
func (s series) hasBand() bool { return len(s.los) == len(s.xs) && len(s.los) > 0 }

// resolveFrames turns the bound frames into renderable series, one pass per
// layer. Order matters for painting: earlier layers sit beneath later ones,
// so a variant puts its band and its dots in the order it wants them stacked.
func resolveFrames(frames []data.Frame, layers []Layer, hidden map[string]bool) []series {
	var out []series
	for li := range layers {
		out = append(out, resolveLayer(frames, layers[li])...)
	}
	// Assign palette slots and visibility after the full set is known, so a
	// series' colour depends only on its position in a stable ordering. A rule
	// is chrome rather than data — it paints in the threshold colour — so it
	// takes no palette slot, and adding one to a chart does not recolour the
	// series around it.
	slot := 0
	for i := range out {
		if out[i].layer.Mark != MarkRule {
			out[i].colorIdx = slot
			slot++
		} else {
			out[i].colorIdx = -1
		}
		if hidden[out[i].srcKey] {
			out[i].hidden = true
		}
	}
	applyStacking(out)
	return out
}

// resolveLayer binds one layer against every frame.
func resolveLayer(frames []data.Frame, l Layer) []series {
	// A rule pinned to a constant describes the plot, not the data, so it
	// resolves once however many frames are bound. Resolving it per frame
	// would put the same threshold in the legend twice on a two-series chart.
	if l.Mark == MarkRule && l.Y == "" {
		return resolveLayerFrame(data.Frame{}, l)
	}
	// A sankey joins two frames (stages plus links), which a per-frame
	// binding cannot express — it resolves once across all of them.
	if l.Mark == MarkSankey {
		return resolveSankey(frames, l)
	}
	var out []series
	for _, fr := range frames {
		out = append(out, resolveLayerFrame(fr, l)...)
	}
	return out
}

// resolveLayerFrame binds one layer against one frame, producing a series per
// y column (or per distinct value of the colour column when one is bound).
func resolveLayerFrame(fr data.Frame, l Layer) []series {
	if fr.Len() == 0 && l.Mark != MarkRule {
		return nil
	}
	xf, ok := resolveX(fr, l)
	if !ok && l.Mark != MarkRule {
		return nil
	}

	// A rule pinned to a constant needs no data columns at all.
	if l.Mark == MarkRule && l.Y == "" {
		return []series{{
			label:  ruleLabel(l),
			layer:  l,
			xs:     []float64{l.Value},
			ys:     []float64{l.Value},
			yAxis:  l.YAxis,
			srcKey: "rule:" + ruleLabel(l),
		}}
	}

	yFields := resolveY(fr, l, xf)
	if len(yFields) == 0 {
		return nil
	}

	var out []series
	for _, yf := range yFields {
		if l.Color != "" {
			out = append(out, splitByColor(fr, l, xf, yf)...)
			continue
		}
		s := buildSeries(fr, l, xf, yf, nil)
		if s.len() > 0 || l.Mark == MarkRule {
			s.label = seriesLabel(fr, l, yf, len(yFields))
			// Identity includes the mark AND the transform: two layers over
			// one column that differ only in statistic (a raw line plus its
			// rolling average) are two independently togglable series, and
			// sharing a key would fuse their legend switches.
			s.srcKey = fr.Name + "\x00" + yf.Name + "\x00" + l.Mark.String() +
				"\x00" + l.Stat.String() + "\x00" + l.Uncertainty.String()
			out = append(out, s)
		}
	}
	return out
}

// resolveX picks the position column: the layer's binding, else the frame's
// first time column, else its first numeric column. Inference is what makes a
// freshly bound chart draw before anyone configures a channel. Funnels and
// bars prefer the stage column by name so an id column never steals the axis.
func resolveX(fr data.Frame, l Layer) (data.Field, bool) {
	if l.X != "" {
		return fr.Field(l.X)
	}
	if l.Mark == MarkFunnel || l.Mark == MarkBar {
		if f, ok := fr.Field("stage"); ok && f.Kind == data.KindString {
			return f, true
		}
	}
	if f, ok := fr.FirstOfKind(data.KindTime); ok {
		return f, true
	}
	if f, ok := fr.FirstOfKind(data.KindString); ok && (l.Mark == MarkBar || l.Mark == MarkFunnel) {
		return f, true
	}
	if f, ok := fr.FirstOfKind(data.KindNumber); ok {
		return f, true
	}
	return data.Field{}, false
}

// resolveY picks the value columns: the layer's binding, else every numeric
// column that is not already spoken for by another channel. A funnel with
// no binding reads the count column alone — medianSecs and p90Secs ride
// beside it as dwell labels, and plotting them as second and third
// funnels would draw seconds as sessions.
func resolveY(fr data.Frame, l Layer, xf data.Field) []data.Field {
	if l.Y != "" {
		if f, ok := fr.Field(l.Y); ok {
			return []data.Field{f}
		}
		return nil
	}
	if l.Mark == MarkFunnel {
		if f, ok := fr.Field("count"); ok && f.Kind == data.KindNumber {
			return []data.Field{f}
		}
	}
	reserved := map[string]bool{
		xf.Name: true, l.Lo: true, l.Hi: true,
		l.Spread: true, l.Count: true, l.Color: true,
	}
	var out []data.Field
	for _, f := range fr.NumberFields() {
		if !reserved[f.Name] {
			out = append(out, f)
		}
	}
	return out
}

// splitByColor divides a frame's rows by the distinct values of the colour
// column, producing one series per group. This is where "a series" actually
// comes from in the grammar sense: it is emergent from the data, not an object
// the caller constructed.
func splitByColor(fr data.Frame, l Layer, xf, yf data.Field) []series {
	cf, ok := fr.Field(l.Color)
	if !ok {
		return nil
	}
	groups := map[string][]int{}
	var order []string
	for i := 0; i < fr.Len(); i++ {
		k := cf.Str(i)
		if _, seen := groups[k]; !seen {
			order = append(order, k)
		}
		groups[k] = append(groups[k], i)
	}
	sort.Strings(order)

	out := make([]series, 0, len(order))
	for _, k := range order {
		s := buildSeries(fr, l, xf, yf, groups[k])
		if s.len() == 0 {
			continue
		}
		s.label = k
		s.srcKey = fr.Name + "\x00" + yf.Name + "\x00" + k +
			"\x00" + l.Mark.String() + "\x00" + l.Stat.String()
		out = append(out, s)
	}
	return out
}

// buildSeries extracts the raw channels for one series, then runs the layer's
// statistic and uncertainty over them. rows selects a subset (a colour group);
// nil means every row.
func buildSeries(fr data.Frame, l Layer, xf, yf data.Field, rows []int) series {
	n := fr.Len()
	idx := rows
	if idx == nil {
		idx = make([]int, n)
		for i := range idx {
			idx[i] = i
		}
	}

	s := series{
		layer:  l,
		yAxis:  l.YAxis,
		unit:   yf.Unit,
		format: yf.Format,
		xUnit:  xf.Unit,
	}
	s.xs = make([]float64, len(idx))
	s.ys = make([]float64, len(idx))
	if xf.Kind == data.KindString {
		s.cats = make([]string, len(idx))
	}
	for i, r := range idx {
		s.xs[i] = xf.Num(r)
		s.ys[i] = yf.Num(r)
		if s.cats != nil {
			s.cats[i] = xf.Str(r)
		}
	}
	if l.LabelBy != "" {
		if lf, ok := fr.Field(l.LabelBy); ok {
			s.labels = make([]string, len(idx))
			for i, r := range idx {
				s.labels[i] = lf.Str(r)
			}
		}
	}

	// Explicit bounds win over anything derivable: a server that computed the
	// interval knows more than a client-side estimate can.
	if l.Lo != "" && l.Hi != "" {
		if lof, ok := fr.Field(l.Lo); ok {
			if hif, ok2 := fr.Field(l.Hi); ok2 {
				s.los = make([]float64, len(idx))
				s.his = make([]float64, len(idx))
				for i, r := range idx {
					s.los[i] = lof.Num(r)
					s.his[i] = hif.Num(r)
				}
			}
		}
	}

	var spread, counts []float64
	if l.Spread != "" {
		if sf, ok := fr.Field(l.Spread); ok {
			spread = make([]float64, len(idx))
			for i, r := range idx {
				spread[i] = sf.Num(r)
			}
		}
	}
	if l.Count != "" {
		if cf, ok := fr.Field(l.Count); ok {
			counts = make([]float64, len(idx))
			for i, r := range idx {
				counts[i] = cf.Num(r)
			}
		}
	}

	// A funnel layer reads dwell beside count: medianSecs (avgSecs as a
	// legacy fallback) plus optional p90Secs become per-stage labels.
	// Absent columns read as all-NaN, which paints as no dwell text
	// rather than a zero that was never measured.
	if l.Mark == MarkFunnel {
		dwell := make([]float64, len(idx))
		p90 := make([]float64, len(idx))
		for i := range dwell {
			dwell[i] = math.NaN()
			p90[i] = math.NaN()
		}
		if df, ok := fr.Field("medianSecs"); ok {
			for i, r := range idx {
				dwell[i] = df.Num(r)
			}
		} else if df, ok := fr.Field("avgSecs"); ok {
			for i, r := range idx {
				dwell[i] = df.Num(r)
			}
		}
		if pf, ok := fr.Field("p90Secs"); ok {
			for i, r := range idx {
				p90[i] = pf.Num(r)
			}
		}
		s.dwell = dwell
		s.dwellP90 = p90
	}

	applyStat(&s, l)
	if !s.hasBand() {
		applyUncertainty(&s, l, spread, counts)
	}
	applyNullPolicy(&s, l)
	return s
}

// applyStat runs the layer's transform, replacing the series' samples.
func applyStat(s *series, l Layer) {
	switch l.Stat {
	case StatLinReg:
		applyRegression(s, l)
	case StatRolling:
		s.ys = stats.Rolling(s.ys, l.window(), l.Reducer)
	case StatEWMA:
		s.ys = stats.EWMA(s.ys, l.alpha())
	case StatCumSum:
		s.ys = stats.CumSum(s.ys)
	case StatBins:
		applyBins(s, l)
	}
}

// applyRegression replaces the samples with the fitted line, evaluated at a
// smooth sweep across the observed x range rather than at the original sample
// positions — a fit drawn only where data happens to sit looks ragged, and its
// confidence band's characteristic waist disappears.
func applyRegression(s *series, l Layer) {
	if l.Degree > 1 {
		applyPolyRegression(s, l)
		return
	}
	fit, ok := stats.LinReg(s.xs, s.ys)
	if !ok {
		s.xs, s.ys = nil, nil
		return
	}
	lo, hi := finiteRange(s.xs)
	if !(hi > lo) {
		s.xs, s.ys = nil, nil
		return
	}
	xs := make([]float64, regressionSamples)
	ys := make([]float64, regressionSamples)
	for i := range xs {
		t := float64(i) / float64(regressionSamples-1)
		xs[i] = lo + t*(hi-lo)
		ys[i] = fit.At(xs[i])
	}
	s.xs, s.ys = xs, ys
	s.fit = &fit
}

// applyPolyRegression is applyRegression for a polynomial of Layer.Degree.
func applyPolyRegression(s *series, l Layer) {
	lo, hi := finiteRange(s.xs)
	if !(hi > lo) {
		s.xs, s.ys = nil, nil
		return
	}
	// Fit in a centred, scaled coordinate u = (x - c) / half so the Gram
	// matrix stays well-conditioned on wide x ranges (e.g. epoch millis).
	c := (lo + hi) / 2
	half := (hi - lo) / 2

	ux := make([]float64, len(s.xs))
	for i := range s.xs {
		ux[i] = (s.xs[i] - c) / half
	}
	coef, ok := stats.PolyFit(ux, s.ys, l.Degree)
	if !ok {
		s.xs, s.ys = nil, nil
		return
	}
	xs := make([]float64, regressionSamples)
	ys := make([]float64, regressionSamples)
	for i := range xs {
		t := float64(i) / float64(regressionSamples-1)
		xs[i] = lo + t*(hi-lo)
		u := (xs[i] - c) / half
		ys[i] = stats.PolyAt(coef, u)
	}
	s.xs, s.ys = xs, ys
}

// applyBins replaces the samples with histogram bins: x is the bin centre,
// y the count. The bin edges are kept as categories so a tooltip can report
// the actual interval rather than a midpoint the data never had.
func applyBins(s *series, l Layer) {
	// A histogram bins the VALUE channel, so the y column supplies the
	// observations and the resulting counts become the new y.
	bins := stats.Bins(s.ys, l.BinRule, l.BinCount)
	if len(bins) == 0 {
		s.xs, s.ys = nil, nil
		return
	}
	xs := make([]float64, len(bins))
	ys := make([]float64, len(bins))
	cats := make([]string, len(bins))
	for i, b := range bins {
		xs[i] = (b.Lo + b.Hi) / 2
		ys[i] = float64(b.Count)
		cats[i] = formatTick(s.format, b.Lo, s.unit) + "–" + formatTick(s.format, b.Hi, s.unit)
	}
	s.xs, s.ys, s.cats = xs, ys, cats
	// The counts axis has no unit of its own, whatever the observations were
	// measured in.
	s.unit = ""
	s.format = numfmt.Format{}
	s.los, s.his = nil, nil
}

// applyUncertainty derives the band bounds. The order of preference is: a
// regression's own interval, a bound spread column, then a rolling estimate
// over the series itself.
func applyUncertainty(s *series, l Layer, spread, counts []float64) {
	if l.Uncertainty == UncertaintyNone || len(s.ys) == 0 {
		return
	}
	if s.fit != nil {
		applyFitBand(s, l)
		return
	}
	if spread != nil && len(spread) == len(s.ys) {
		applySpreadBand(s, l, spread, counts)
		return
	}
	applyWindowBand(s, l)
}

// applyFitBand bands a regression line with its confidence or prediction
// interval. Any other uncertainty choice on a fitted line still means "how
// sure are we about this line", so it resolves to the confidence interval
// rather than silently drawing nothing.
func applyFitBand(s *series, l Layer) {
	level := l.level()
	s.los = make([]float64, len(s.xs))
	s.his = make([]float64, len(s.xs))
	for i, x := range s.xs {
		var hw float64
		if l.Uncertainty == UncertaintyPI {
			hw = s.fit.PredHalfWidth(x, level)
		} else {
			hw = s.fit.ConfHalfWidth(x, level)
		}
		s.los[i] = s.ys[i] - hw
		s.his[i] = s.ys[i] + hw
	}
}

// applySpreadBand bands a series using a per-sample dispersion column — the
// honest path on server-bucketed data, where the raw observations never
// reached the client.
func applySpreadBand(s *series, l Layer, spread, counts []float64) {
	level := l.level()
	s.los = make([]float64, len(s.ys))
	s.his = make([]float64, len(s.ys))
	tqCache := make(map[int]float64)
	for i := range s.ys {
		sd := spread[i]
		if math.IsNaN(sd) || math.IsNaN(s.ys[i]) {
			s.los[i], s.his[i] = math.NaN(), math.NaN()
			continue
		}
		n := 1.0
		if counts != nil && i < len(counts) && counts[i] > 0 {
			n = counts[i]
		}
		var hw float64
		switch l.Uncertainty {
		case UncertaintySD:
			hw = sd
		case UncertaintySEM:
			hw = sd / math.Sqrt(n)
		case UncertaintyCI:
			df := int(n) - 1
			tq, ok := tqCache[df]
			if !ok {
				tq = stats.TQuantile(level, df)
				tqCache[df] = tq
			}
			hw = tq * sd / math.Sqrt(n)
		case UncertaintyPI:
			df := int(n) - 1
			tq, ok := tqCache[df]
			if !ok {
				tq = stats.TQuantile(level, df)
				tqCache[df] = tq
			}
			hw = tq * sd * math.Sqrt(1+1/n)
		default:
			// MinMax, IQR and the percentile bands describe a distribution
			// this column cannot reconstruct; a symmetric spread is the
			// closest honest answer.
			hw = sd
		}
		s.los[i] = s.ys[i] - hw
		s.his[i] = s.ys[i] + hw
	}
}

// applyWindowBand estimates a band from the series' own local variation. It is
// the fallback when nothing better is bound, and it is what makes "show me the
// error margin" work on a plain series with no extra query.
func applyWindowBand(s *series, l Layer) {
	k := l.window()
	if k < 2 {
		k = 2
	}
	n := len(s.ys)
	s.los = make([]float64, n)
	s.his = make([]float64, n)
	level := l.level()
	tqCache := make(map[int]float64)

	for i := 0; i < n; i++ {
		w := windowSlice(s.ys, i, k)
		if len(w) == 0 || math.IsNaN(s.ys[i]) {
			s.los[i], s.his[i] = math.NaN(), math.NaN()
			continue
		}
		switch l.Uncertainty {
		case UncertaintyMinMax:
			s.los[i], s.his[i] = stats.Min(w), stats.Max(w)
		case UncertaintyIQR:
			s.los[i], s.his[i] = stats.Quantile(w, 0.25), stats.Quantile(w, 0.75)
		case UncertaintyP5P95:
			s.los[i], s.his[i] = stats.Quantile(w, 0.05), stats.Quantile(w, 0.95)
		default:
			sd := stats.StdDev(w)
			cnt := float64(stats.Count(w))
			if math.IsNaN(sd) || cnt < 2 {
				s.los[i], s.his[i] = s.ys[i], s.ys[i]
				continue
			}
			var hw float64
			switch l.Uncertainty {
			case UncertaintySD:
				hw = sd
			case UncertaintySEM:
				hw = sd / math.Sqrt(cnt)
			case UncertaintyCI:
				df := int(cnt) - 1
				tq, ok := tqCache[df]
				if !ok {
					tq = stats.TQuantile(level, df)
					tqCache[df] = tq
				}
				hw = tq * sd / math.Sqrt(cnt)
			case UncertaintyPI:
				df := int(cnt) - 1
				tq, ok := tqCache[df]
				if !ok {
					tq = stats.TQuantile(level, df)
					tqCache[df] = tq
				}
				hw = tq * sd * math.Sqrt(1+1/cnt)
			}
			s.los[i], s.his[i] = s.ys[i]-hw, s.ys[i]+hw
		}
	}
}

// windowSlice returns the centred window of k samples around index i.
func windowSlice(v []float64, i, k int) []float64 {
	half := k / 2
	lo := i - half
	if lo < 0 {
		lo = 0
	}
	hi := lo + k
	if hi > len(v) {
		hi = len(v)
		lo = hi - k
		if lo < 0 {
			lo = 0
		}
	}
	return v[lo:hi]
}

// applyNullPolicy rewrites missing values per the layer's choice. NullGap
// needs no work — NaN already means "break here" to every painter.
func applyNullPolicy(s *series, l Layer) {
	switch l.Nulls {
	case NullZero:
		for i, v := range s.ys {
			if math.IsNaN(v) {
				s.ys[i] = 0
			}
		}
	case NullConnect:
		compactMissing(s)
	case NullConnectUnder:
		// Close short gaps, keep long ones. This is the policy that lets a
		// missed scrape heal over without hiding a real outage — the
		// distinction a plain connect/gap pair cannot express.
		thresh := float64(l.ConnectUnder.Milliseconds())
		if thresh <= 0 {
			compactMissing(s)
			return
		}
		keep := make([]bool, len(s.ys))
		for i, v := range s.ys {
			if !math.IsNaN(v) {
				keep[i] = true
				continue
			}
			// Drop this hole only when its neighbours are close enough in x
			// that joining them does not invent a long straight run.
			p, nx := prevValid(s.ys, i), nextValid(s.ys, i)
			if p >= 0 && nx >= 0 && math.Abs(s.xs[nx]-s.xs[p]) <= thresh {
				keep[i] = false
			} else {
				keep[i] = true
			}
		}
		filterSeries(s, keep)
	}
}

// compactMissing drops every sample whose y is missing, joining the survivors.
func compactMissing(s *series) {
	keep := make([]bool, len(s.ys))
	for i, v := range s.ys {
		keep[i] = !math.IsNaN(v)
	}
	filterSeries(s, keep)
}

// filterSeries keeps the marked samples across every parallel channel.
func filterSeries(s *series, keep []bool) {
	n := 0
	for _, k := range keep {
		if k {
			n++
		}
	}
	if n == len(s.ys) {
		return
	}
	xs := make([]float64, 0, n)
	ys := make([]float64, 0, n)
	var los, his []float64
	var cats []string
	if s.hasBand() {
		los = make([]float64, 0, n)
		his = make([]float64, 0, n)
	}
	if s.cats != nil {
		cats = make([]string, 0, n)
	}
	for i, k := range keep {
		if !k {
			continue
		}
		xs = append(xs, s.xs[i])
		ys = append(ys, s.ys[i])
		if los != nil {
			los = append(los, s.los[i])
			his = append(his, s.his[i])
		}
		if cats != nil {
			cats = append(cats, s.cats[i])
		}
	}
	s.xs, s.ys, s.los, s.his, s.cats = xs, ys, los, his, cats
}

func prevValid(v []float64, i int) int {
	for j := i - 1; j >= 0; j-- {
		if !math.IsNaN(v[j]) {
			return j
		}
	}
	return -1
}

func nextValid(v []float64, i int) int {
	for j := i + 1; j < len(v); j++ {
		if !math.IsNaN(v[j]) {
			return j
		}
	}
	return -1
}

// applyStacking accumulates the series of each stacked layer, so each one's
// baseline is the sum of those beneath it. Stacking runs across resolved
// series rather than inside a layer because a stack is a relationship between
// series, which only exists once they all have numbers.
func applyStacking(ss []series) {
	// Group by (layer stack mode, y axis): only series that stack together
	// share an accumulator.
	acc := map[int][]float64{}
	for i := range ss {
		s := &ss[i]
		if s.layer.Stack == StackNone || s.hidden {
			continue
		}
		key := s.yAxis
		base := acc[key]
		if base == nil {
			base = make([]float64, s.len())
		}
		if len(base) != s.len() {
			// Misaligned series cannot stack coherently; leaving this one
			// unstacked is more honest than adding it to the wrong x
			// positions.
			continue
		}
		s.baseline = append([]float64(nil), base...)
		for j := range s.ys {
			if math.IsNaN(s.ys[j]) {
				continue
			}
			base[j] += s.ys[j]
		}
		acc[key] = base
		// A stacked series' drawn value is its cumulative top edge.
		top := make([]float64, s.len())
		copy(top, base)
		s.ys = top
	}

	// Percent stacking normalises each x position by its column total, which
	// is only knowable after every contributor has been summed.
	for i := range ss {
		s := &ss[i]
		if s.layer.Stack != StackPercent || s.hidden || s.baseline == nil {
			continue
		}
		total := acc[s.yAxis]
		for j := range s.ys {
			if j >= len(total) || total[j] == 0 {
				continue
			}
			s.ys[j] = s.ys[j] / total[j] * 100
			s.baseline[j] = s.baseline[j] / total[j] * 100
		}
		if s.format.Kind != numfmt.KindAuto {
			s.format = numfmt.Format{Kind: numfmt.KindPercent, Decimals: s.format.Decimals}
		} else {
			s.unit = "%"
		}
	}
}

// finiteRange returns the min and max of the finite values in v.
func finiteRange(v []float64) (float64, float64) {
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			continue
		}
		if x < lo {
			lo = x
		}
		if x > hi {
			hi = x
		}
	}
	if math.IsInf(lo, 1) {
		return math.NaN(), math.NaN()
	}
	return lo, hi
}

// seriesLabel names a series for the legend: the layer's explicit label, else
// the frame's name when the frame is the series (the group-by case), else the
// column's display name.
func seriesLabel(fr data.Frame, l Layer, yf data.Field, yCount int) string {
	if l.Label != "" {
		return l.Label
	}
	if fr.Name != "" && yCount == 1 {
		return fr.Name
	}
	if yf.Label != "" {
		return yf.Label
	}
	return yf.Name
}

// ruleLabel names a constant rule for the legend and its inline tag.
func ruleLabel(l Layer) string {
	if l.Label != "" {
		return l.Label
	}
	return FormatValue(l.Value, "")
}

// regressionSamples is how many points a fitted curve is drawn with. Enough
// that the confidence band's waist is smooth, few enough to cost nothing.
const regressionSamples = 64
