package stats

import "math"

// Fit is an ordinary-least-squares line fit plus the moments needed to
// evaluate confidence and prediction bands at arbitrary x. Keeping MeanX and
// SXX on the fit is what lets a caller draw the band at any x without
// revisiting the sample data.
type Fit struct {
	Slope     float64
	Intercept float64
	R2        float64
	StdErr    float64 // residual standard error (sqrt of residual variance, n-2 denominator)
	N         int     // number of (x,y) pairs used
	MeanX     float64
	SXX       float64 // sum of (x - MeanX)^2
}

// usablePair reports whether a sample can take part in a fit. NaN means
// missing; an infinity would poison every sum it touches (Inf + -Inf is NaN,
// 0*Inf is NaN), so both are unusable rather than merely the former.
func usablePair(x, y float64) bool {
	return !math.IsNaN(x) && !math.IsNaN(y) &&
		!math.IsInf(x, 0) && !math.IsInf(y, 0)
}

// LinReg fits y = Slope*x + Intercept by least squares over the pairs where
// both x[i] and y[i] are finite. ok is false when fewer than two usable
// pairs survive or when every usable x is identical (SXX == 0), which leaves
// the slope undetermined; the returned Fit is then the zero value.
//
// Extra elements of the longer slice are ignored.
func LinReg(x, y []float64) (Fit, bool) {
	n := len(x)
	if len(y) < n {
		n = len(y)
	}
	sumX, sumY, cnt := 0.0, 0.0, 0
	for i := 0; i < n; i++ {
		if !usablePair(x[i], y[i]) {
			continue
		}
		sumX += x[i]
		sumY += y[i]
		cnt++
	}
	if cnt < 2 {
		return Fit{}, false
	}
	meanX := sumX / float64(cnt)
	meanY := sumY / float64(cnt)

	sxx, sxy := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !usablePair(x[i], y[i]) {
			continue
		}
		dx := x[i] - meanX
		sxx += dx * dx
		sxy += dx * (y[i] - meanY)
	}
	if sxx == 0 {
		return Fit{}, false
	}

	slope := sxy / sxx
	intercept := meanY - slope*meanX

	ssRes, ssTot := 0.0, 0.0
	for i := 0; i < n; i++ {
		if !usablePair(x[i], y[i]) {
			continue
		}
		r := y[i] - (slope*x[i] + intercept)
		ssRes += r * r
		dy := y[i] - meanY
		ssTot += dy * dy
	}

	f := Fit{
		Slope:     slope,
		Intercept: intercept,
		N:         cnt,
		MeanX:     meanX,
		SXX:       sxx,
	}
	// A flat y has no variance to explain; the line reproduces it exactly, so
	// report a perfect fit instead of the 0/0 the usual formula would give.
	if ssTot == 0 {
		f.R2 = 1
	} else {
		f.R2 = 1 - ssRes/ssTot
	}
	if cnt > 2 {
		f.StdErr = math.Sqrt(ssRes / float64(cnt-2))
	}
	return f, true
}

// At evaluates the fitted line at x.
func (f Fit) At(x float64) float64 {
	return f.Slope*x + f.Intercept
}

// ConfHalfWidth is the half-width of the level (e.g. 0.95) confidence
// interval for the MEAN response at x — the hourglass-shaped band that
// pinches at MeanX and flares towards the ends of the data. Returns 0 when
// N < 3, since the residual variance needs n-2 degrees of freedom.
func (f Fit) ConfHalfWidth(x float64, level float64) float64 {
	return f.halfWidth(x, level, 0)
}

// PredHalfWidth is the half-width of the level prediction interval for a NEW
// observation at x. It is wider than the confidence band by the extra "1+"
// term, which accounts for the scatter of an individual point about the mean
// response rather than only the uncertainty in the line itself. Returns 0
// when N < 3.
func (f Fit) PredHalfWidth(x float64, level float64) float64 {
	return f.halfWidth(x, level, 1)
}

// halfWidth is the shared band formula; extra is 0 for the mean response and
// 1 for a new observation.
func (f Fit) halfWidth(x, level, extra float64) float64 {
	if f.N < 3 || f.SXX <= 0 {
		return 0
	}
	dx := x - f.MeanX
	t := TQuantile(level, f.N-2)
	return t * f.StdErr * math.Sqrt(extra+1/float64(f.N)+dx*dx/f.SXX)
}

// PolyFit fits a polynomial of the given degree by least squares, returning
// coefficients lowest-order first (coef[0] + coef[1]*x + coef[2]*x^2 ...).
// Only pairs where both x[i] and y[i] are finite take part. ok is false when
// degree is negative, when fewer than degree+1 usable pairs survive, or when
// the normal-equation matrix is singular.
//
// This solves the normal equations directly with Gaussian elimination and
// partial pivoting. That is the textbook method and it is fine for the low
// degrees a chart trendline uses; it does square the condition number, so
// high degrees over a wide x range will lose accuracy and may report
// singular. Centring x before calling helps.
func PolyFit(x, y []float64, degree int) (coef []float64, ok bool) {
	if degree < 0 {
		return nil, false
	}
	n := len(x)
	if len(y) < n {
		n = len(y)
	}
	m := degree + 1

	// Powers of x up to 2*degree feed the Gram matrix; powers up to degree
	// weighted by y feed the right-hand side.
	sx := make([]float64, 2*degree+1)
	sy := make([]float64, m)
	cnt := 0
	for i := 0; i < n; i++ {
		if !usablePair(x[i], y[i]) {
			continue
		}
		cnt++
		p := 1.0
		for k := 0; k < len(sx); k++ {
			sx[k] += p
			if k < m {
				sy[k] += p * y[i]
			}
			p *= x[i]
		}
	}
	if cnt < m {
		return nil, false
	}

	a := make([][]float64, m)
	for r := 0; r < m; r++ {
		a[r] = make([]float64, m+1)
		for c := 0; c < m; c++ {
			a[r][c] = sx[r+c]
		}
		a[r][m] = sy[r]
	}

	for col := 0; col < m; col++ {
		piv := col
		for r := col + 1; r < m; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[piv][col]) {
				piv = r
			}
		}
		if a[piv][col] == 0 || math.IsNaN(a[piv][col]) {
			return nil, false
		}
		a[col], a[piv] = a[piv], a[col]
		for r := col + 1; r < m; r++ {
			factor := a[r][col] / a[col][col]
			if factor == 0 {
				continue
			}
			for c := col; c <= m; c++ {
				a[r][c] -= factor * a[col][c]
			}
		}
	}

	coef = make([]float64, m)
	for r := m - 1; r >= 0; r-- {
		sum := a[r][m]
		for c := r + 1; c < m; c++ {
			sum -= a[r][c] * coef[c]
		}
		coef[r] = sum / a[r][r]
		if math.IsNaN(coef[r]) || math.IsInf(coef[r], 0) {
			return nil, false
		}
	}
	return coef, true
}

// PolyAt evaluates a coefficients-lowest-order-first polynomial at x by
// Horner's rule. An empty coef is the zero polynomial.
func PolyAt(coef []float64, x float64) float64 {
	out := 0.0
	for i := len(coef) - 1; i >= 0; i-- {
		out = out*x + coef[i]
	}
	return out
}
