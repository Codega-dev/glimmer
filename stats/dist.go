package stats

import "math"

// NormalQuantile returns z such that P(|Z| <= z) = level for a standard
// normal Z (a two-sided critical value): level 0.95 gives 1.95996. level <= 0
// gives 0 and level >= 1 gives +Inf.
//
// P(|Z| <= z) is erf(z/sqrt2), so the inverse is sqrt2 * erfinv(level) — no
// rational approximation needed, the standard library already carries erfinv.
func NormalQuantile(level float64) float64 {
	if math.IsNaN(level) {
		return math.NaN()
	}
	if level <= 0 {
		return 0
	}
	if level >= 1 {
		return math.Inf(1)
	}
	return math.Sqrt2 * math.Erfinv(level)
}

// TQuantile returns the two-sided critical value t such that P(|T| <= t) =
// level for a Student t distribution with df degrees of freedom: level 0.95
// with df 10 gives 2.228. df <= 0 falls back to NormalQuantile, which is the
// df -> infinity limit anyway.
//
// There is no closed form, so this inverts the CDF numerically. The identity
// P(|T| <= t) = I(t^2/(t^2+df); 1/2, df/2) turns the CDF into a regularized
// incomplete beta, which is monotonic in t — bracket by doubling, then bisect.
// Bisection rather than Newton because the derivative buys little here and
// bisection cannot diverge on the heavy tails at small df.
func TQuantile(level float64, df int) float64 {
	if math.IsNaN(level) {
		return math.NaN()
	}
	if df <= 0 {
		return NormalQuantile(level)
	}
	if level <= 0 {
		return 0
	}
	if level >= 1 {
		return math.Inf(1)
	}
	v := float64(df)
	cdf := func(t float64) float64 {
		return regIncBeta(0.5, v/2, t*t/(t*t+v))
	}

	hi := 1.0
	for cdf(hi) < level {
		hi *= 2
		if hi > 1e15 {
			return math.Inf(1)
		}
	}
	lo := 0.0
	for i := 0; i < 200 && hi-lo > 1e-13*math.Max(1, hi); i++ {
		mid := (lo + hi) / 2
		if cdf(mid) < level {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// regIncBeta is the regularized incomplete beta function I(x; a, b).
//
// The continued fraction converges quickly only on the side of the
// distribution where x is small relative to a/(a+b), so above that point the
// symmetry I(x;a,b) = 1 - I(1-x;b,a) is used to swap sides.
func regIncBeta(a, b, x float64) float64 {
	if math.IsNaN(a) || math.IsNaN(b) || math.IsNaN(x) {
		return math.NaN()
	}
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lga, _ := math.Lgamma(a)
	lgb, _ := math.Lgamma(b)
	lgab, _ := math.Lgamma(a + b)
	front := math.Exp(lgab - lga - lgb + a*math.Log(x) + b*math.Log1p(-x))
	if x < (a+1)/(a+b+2) {
		return front * betaCF(a, b, x) / a
	}
	return 1 - front*betaCF(b, a, 1-x)/b
}

// betaCF evaluates the continued fraction for the incomplete beta function by
// the modified Lentz algorithm. tiny stands in for a zero denominator, which
// is what keeps Lentz from dividing by zero mid-fraction.
func betaCF(a, b, x float64) float64 {
	const (
		maxIter = 300
		eps     = 3e-16
		tiny    = 1e-300
	)
	qab := a + b
	qap := a + 1
	qam := a - 1
	c := 1.0
	d := 1 - qab*x/qap
	if math.Abs(d) < tiny {
		d = tiny
	}
	d = 1 / d
	h := d
	for m := 1; m <= maxIter; m++ {
		fm := float64(m)
		m2 := 2 * fm

		aa := fm * (b - fm) * x / ((qam + m2) * (a + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		h *= d * c

		aa = -(a + fm) * (qab + fm) * x / ((a + m2) * (qap + m2))
		d = 1 + aa*d
		if math.Abs(d) < tiny {
			d = tiny
		}
		c = 1 + aa/c
		if math.Abs(c) < tiny {
			c = tiny
		}
		d = 1 / d
		del := d * c
		h *= del

		if math.Abs(del-1) < eps {
			break
		}
	}
	return h
}
