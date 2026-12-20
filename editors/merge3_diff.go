package editors

// lineEdit is one change from a to b: a[start:end] is replaced by
// b[bStart:bEnd], whose elements are lines.
type lineEdit struct {
	start, end   int
	bStart, bEnd int
	lines        []string
}

// maxDiffSteps bounds Myers' search. Past it the changed middle of the two
// inputs is reported as one replacement: coarser, never wrong.
const maxDiffSteps = 2000

// diffLines returns the edits that turn a into b, in order, as a-indexed
// ranges. It is a Myers shortest-edit-script diff over whole elements, after
// the common head and tail are cut off.
//
// **Ensures:** applying the edits to a gives b.
func diffLines(a, b []string) []lineEdit {
	head := 0
	for head < len(a) && head < len(b) && a[head] == b[head] {
		head++
	}
	tail := 0
	for tail < len(a)-head && tail < len(b)-head && a[len(a)-1-tail] == b[len(b)-1-tail] {
		tail++
	}
	ma, mb := a[head:len(a)-tail], b[head:len(b)-tail]
	if len(ma) == 0 && len(mb) == 0 {
		return nil
	}
	var pairs [][2]int
	if len(ma) > 0 && len(mb) > 0 {
		pairs = myersMatches(ma, mb)
	}
	var edits []lineEdit
	pa, pb := 0, 0
	gap := func(na, nb int) {
		if na > pa || nb > pb {
			edits = append(edits, lineEdit{
				start: head + pa, end: head + na,
				bStart: head + pb, bEnd: head + nb,
				lines: mb[pb:nb],
			})
		}
	}
	for _, p := range pairs {
		gap(p[0], p[1])
		pa, pb = p[0]+1, p[1]+1
	}
	gap(len(ma), len(mb))
	return edits
}

// myersMatches returns the index pairs of a longest common subsequence of a
// and b in increasing order, or nil when the search exceeds maxDiffSteps.
func myersMatches(a, b []string) [][2]int {
	n, m := len(a), len(b)
	limit := min(n+m, maxDiffSteps)
	off := limit + 1
	v := make([]int, 2*limit+3)
	var trace [][]int
	found := -1
search:
	for d := 0; d <= limit; d++ {
		trace = append(trace, append([]int(nil), v...))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				found = d
				break search
			}
		}
	}
	if found < 0 {
		return nil
	}
	var rev [][2]int
	x, y := n, m
	for d := found; d >= 0; d-- {
		pv := trace[d]
		k := x - y
		var sx, sy int // where the snake of this round starts
		if d == 0 {
			sx, sy = 0, 0
		} else {
			var pk int
			if k == -d || (k != d && pv[off+k-1] < pv[off+k+1]) {
				pk = k + 1
			} else {
				pk = k - 1
			}
			px := pv[off+pk]
			py := px - pk
			if pk == k+1 {
				sx, sy = px, py+1
			} else {
				sx, sy = px+1, py
			}
			for x > sx && y > sy {
				x--
				y--
				rev = append(rev, [2]int{x, y})
			}
			x, y = px, py
			continue
		}
		for x > sx && y > sy {
			x--
			y--
			rev = append(rev, [2]int{x, y})
		}
	}
	out := make([][2]int, len(rev))
	for i, p := range rev {
		out[len(rev)-1-i] = p
	}
	return out
}
