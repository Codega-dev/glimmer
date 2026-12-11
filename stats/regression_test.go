package stats

import (
	"math"
	"testing"
)

// anscombeX is the shared x column of Anscombe's quartet sets I-III.
var anscombeX = []float64{10, 8, 13, 9, 11, 14, 6, 4, 12, 7, 5}

var (
	anscombeY1 = []float64{8.04, 6.95, 7.58, 8.81, 8.33, 9.96, 7.24, 4.26, 10.84, 4.82, 5.68}
	anscombeY2 = []float64{9.14, 8.14, 8.74, 8.77, 9.26, 8.10, 6.13, 3.10, 9.13, 7.26, 4.74}
	anscombeY3 = []float64{7.46, 6.77, 12.74, 7.11, 7.81, 8.84, 6.08, 5.39, 8.15, 6.42, 5.73}
	// Set IV has its own x: ten points stacked at x=8 plus one leverage point.
	anscombeX4 = []float64{8, 8, 8, 8, 8, 8, 8, 19, 8, 8, 8}
	anscombeY4 = []float64{6.58, 5.76, 7.71, 8.84, 8.47, 7.04, 5.25, 12.50, 5.56, 7.91, 6.89}
)

// TestLinRegExactLine is the sanity floor: y = 2x + 1 with no noise must come
// back as slope 2, intercept 1, R2 1, and a residual standard error of 0.
func TestLinRegExactLine(t *testing.T) {
	x := make([]float64, 10)
	y := make([]float64, 10)
	for i := range x {
		x[i] = float64(i + 1)
		y[i] = 2*x[i] + 1
	}
	f, ok := LinReg(x, y)
	if !ok {
		t.Fatal("LinReg on an exact line reported not-ok")
	}
	approx(t, "Slope", f.Slope, 2, 1e-12)
	approx(t, "Intercept", f.Intercept, 1, 1e-12)
	approx(t, "R2", f.R2, 1, 1e-12)
	approx(t, "StdErr", f.StdErr, 0, 1e-9)
	if f.N != 10 {
		t.Errorf("N = %d, want 10", f.N)
	}
	// x = 1..10 -> MeanX 5.5, SXX = sum of (x-5.5)^2 = 82.5.
	approx(t, "MeanX", f.MeanX, 5.5, 1e-12)
	approx(t, "SXX", f.SXX, 82.5, 1e-12)
	approx(t, "At(0)", f.At(0), 1, 1e-12)
	approx(t, "At(100)", f.At(100), 201, 1e-12)
}

// TestLinRegHandDerived uses x = {1,2,3,4,5}, y = {2,4,5,4,5}, a five-point
// set small enough to work through in full:
//
//	meanX = 3, meanY = 4
//	SXX = 4+1+0+1+4 = 10
//	SXY = (-2)(-2) + (-1)(0) + (0)(1) + (1)(0) + (2)(1) = 4 + 2 = 6
//	slope = 6/10 = 0.6 ; intercept = 4 - 0.6*3 = 2.2
//	fitted = 2.8, 3.4, 4.0, 4.6, 5.2
//	residuals = -0.8, 0.6, 1.0, -0.6, -0.2 -> SSres = 2.40
//	SStot = 4 + 0 + 1 + 0 + 1 = 6 -> R2 = 1 - 2.4/6 = 0.6
//	StdErr = sqrt(SSres/(n-2)) = sqrt(2.4/3) = sqrt(0.8) = 0.894427
func TestLinRegHandDerived(t *testing.T) {
	x := []float64{1, 2, 3, 4, 5}
	y := []float64{2, 4, 5, 4, 5}
	f, ok := LinReg(x, y)
	if !ok {
		t.Fatal("LinReg reported not-ok")
	}
	approx(t, "Slope", f.Slope, 0.6, 1e-12)
	approx(t, "Intercept", f.Intercept, 2.2, 1e-12)
	approx(t, "R2", f.R2, 0.6, 1e-12)
	approx(t, "StdErr", f.StdErr, math.Sqrt(0.8), 1e-12)
	approx(t, "MeanX", f.MeanX, 3, 1e-12)
	approx(t, "SXX", f.SXX, 10, 1e-12)
	if f.N != 5 {
		t.Errorf("N = %d, want 5", f.N)
	}
}

// TestLinRegAnscombe is the classic fixture: four datasets with wildly
// different shapes that share (to three decimals) the same OLS line. Passing
// all four is strong evidence the moments are accumulated correctly, since a
// subtly wrong SXY or SStot would break at least one of them.
//
// Set I's numbers are checkable by hand: sum(x) = 99 so meanX = 9, SXX = 110,
// and sum((x-9)*y) = 55.01, giving slope 55.01/110 = 0.5000909 and intercept
// 82.51/11 - 9*0.5000909 = 3.0000909.
func TestLinRegAnscombe(t *testing.T) {
	// The published four-decimal values for each set. All four agree to
	// ~0.500 / ~3.00 / ~0.666; the fourth decimal is what distinguishes them,
	// so the tolerance is 1e-4.
	cases := []struct {
		name             string
		x, y             []float64
		slope, intercept float64
		r2               float64
	}{
		{"I", anscombeX, anscombeY1, 0.5001, 3.0001, 0.6665},
		{"II", anscombeX, anscombeY2, 0.5000, 3.0009, 0.6662},
		{"III", anscombeX, anscombeY3, 0.4997, 3.0025, 0.6663},
		{"IV", anscombeX4, anscombeY4, 0.4999, 3.0017, 0.6667},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f, ok := LinReg(c.x, c.y)
			if !ok {
				t.Fatal("LinReg reported not-ok")
			}
			approx(t, "Slope", f.Slope, c.slope, 1e-4)
			approx(t, "Intercept", f.Intercept, c.intercept, 1e-4)
			approx(t, "R2", f.R2, c.r2, 1e-4)
			if f.N != 11 {
				t.Errorf("N = %d, want 11", f.N)
			}
		})
	}

	// Set I to full precision, from the hand derivation above.
	f, _ := LinReg(anscombeX, anscombeY1)
	approx(t, "set I slope", f.Slope, 55.01/110.0, 1e-12)
	approx(t, "set I intercept", f.Intercept, 82.51/11.0-9*(55.01/110.0), 1e-12)
	approx(t, "set I MeanX", f.MeanX, 9, 1e-12)
	approx(t, "set I SXX", f.SXX, 110, 1e-12)
}

func TestLinRegNaNPairsAreDropped(t *testing.T) {
	// The same exact line, with holes punched into both columns. A pair is
	// usable only when BOTH coordinates are present, so the junk x paired
	// with a NaN y must not shift the fit.
	x := []float64{1, 2, math.NaN(), 4, 5, 999}
	y := []float64{3, 5, 7, 9, 11, math.NaN()}
	f, ok := LinReg(x, y)
	if !ok {
		t.Fatal("LinReg reported not-ok")
	}
	approx(t, "Slope", f.Slope, 2, 1e-12)
	approx(t, "Intercept", f.Intercept, 1, 1e-12)
	if f.N != 4 {
		t.Errorf("N = %d, want 4 usable pairs", f.N)
	}
}

func TestLinRegNotOK(t *testing.T) {
	if _, ok := LinReg(nil, nil); ok {
		t.Error("LinReg(nil) should not be ok")
	}
	if _, ok := LinReg([]float64{1}, []float64{2}); ok {
		t.Error("one pair should not be ok")
	}
	if _, ok := LinReg([]float64{3, 3, 3}, []float64{1, 2, 3}); ok {
		t.Error("zero x-variance should not be ok (SXX == 0)")
	}
	if _, ok := LinReg([]float64{1, math.NaN()}, []float64{1, 2}); ok {
		t.Error("one usable pair should not be ok")
	}
	// Mismatched lengths use the shorter; here that leaves a valid fit.
	if _, ok := LinReg([]float64{1, 2, 3}, []float64{2, 4}); !ok {
		t.Error("mismatched lengths should fit over the shared prefix")
	}
}

// TestLinRegFlatY: with no variance in y the line is horizontal and fits
// exactly, so R2 reports 1 rather than the 0/0 the textbook formula gives.
func TestLinRegFlatY(t *testing.T) {
	f, ok := LinReg([]float64{1, 2, 3, 4}, []float64{7, 7, 7, 7})
	if !ok {
		t.Fatal("LinReg reported not-ok")
	}
	approx(t, "Slope", f.Slope, 0, 1e-12)
	approx(t, "Intercept", f.Intercept, 7, 1e-12)
	approx(t, "R2", f.R2, 1, 1e-12)
}

// TestBandsHandDerived reuses the five-point set (StdErr = sqrt(0.8),
// N = 5, MeanX = 3, SXX = 10, df = 3, t(0.95,3) = 3.182446). At x = MeanX the
// leverage term vanishes, so
//
//	conf = 3.182446 * sqrt(0.8) * sqrt(1/5)      = 1.272979
//	pred = 3.182446 * sqrt(0.8) * sqrt(1 + 1/5)  = 3.118149  (= conf * sqrt 6)
func TestBandsHandDerived(t *testing.T) {
	f, ok := LinReg([]float64{1, 2, 3, 4, 5}, []float64{2, 4, 5, 4, 5})
	if !ok {
		t.Fatal("LinReg reported not-ok")
	}
	conf := f.ConfHalfWidth(3, 0.95)
	pred := f.PredHalfWidth(3, 0.95)
	approx(t, "ConfHalfWidth at MeanX", conf, 1.272979, 1e-5)
	approx(t, "PredHalfWidth at MeanX", pred, 3.118149, 1e-5)
	// The two differ only by the extra 1 under the root: sqrt(1.2/0.2).
	approx(t, "pred/conf", pred/conf, math.Sqrt(6), 1e-9)
	if pred <= conf {
		t.Errorf("prediction band (%v) must be wider than confidence band (%v)", pred, conf)
	}
}

// TestBandsShape: the confidence band is an hourglass — narrowest at MeanX,
// widening symmetrically with distance from it.
func TestBandsShape(t *testing.T) {
	f, ok := LinReg([]float64{1, 2, 3, 4, 5}, []float64{2, 4, 5, 4, 5})
	if !ok {
		t.Fatal("LinReg reported not-ok")
	}
	at3 := f.ConfHalfWidth(3, 0.95)
	at5 := f.ConfHalfWidth(5, 0.95)
	at1 := f.ConfHalfWidth(1, 0.95)
	at9 := f.ConfHalfWidth(9, 0.95)
	if !(at3 < at5 && at5 < at9) {
		t.Errorf("band should widen away from MeanX: %v %v %v", at3, at5, at9)
	}
	approx(t, "band symmetric about MeanX", at1, at5, 1e-12)

	// A wider level must produce a wider band.
	if f.ConfHalfWidth(3, 0.99) <= at3 {
		t.Error("99% band should be wider than 95%")
	}
}

func TestBandsNeedThreePoints(t *testing.T) {
	f, ok := LinReg([]float64{1, 2}, []float64{3, 5})
	if !ok {
		t.Fatal("two points should still fit a line")
	}
	if got := f.ConfHalfWidth(1, 0.95); got != 0 {
		t.Errorf("ConfHalfWidth with N=2 = %v, want 0", got)
	}
	if got := f.PredHalfWidth(1, 0.95); got != 0 {
		t.Errorf("PredHalfWidth with N=2 = %v, want 0", got)
	}
	var zero Fit
	if got := zero.ConfHalfWidth(0, 0.95); got != 0 {
		t.Errorf("zero Fit band = %v, want 0", got)
	}
}

// TestPolyFitRecoversCoefficients: y = 1 + 2x + 3x^2 sampled exactly must come
// back as its own coefficients.
func TestPolyFitRecoversCoefficients(t *testing.T) {
	x := []float64{0, 1, 2, 3, 4, 5}
	y := make([]float64, len(x))
	for i, xi := range x {
		y[i] = 1 + 2*xi + 3*xi*xi
	}
	coef, ok := PolyFit(x, y, 2)
	if !ok {
		t.Fatal("PolyFit reported not-ok")
	}
	if len(coef) != 3 {
		t.Fatalf("len(coef) = %d, want 3", len(coef))
	}
	approx(t, "coef[0]", coef[0], 1, 1e-8)
	approx(t, "coef[1]", coef[1], 2, 1e-8)
	approx(t, "coef[2]", coef[2], 3, 1e-8)

	for _, xi := range []float64{-2, 0.5, 7} {
		approx(t, "PolyAt", PolyAt(coef, xi), 1+2*xi+3*xi*xi, 1e-6)
	}
}

// TestPolyFitDegree1MatchesLinReg: the normal equations at degree 1 are the
// OLS line, so the two paths must agree.
func TestPolyFitDegree1MatchesLinReg(t *testing.T) {
	coef, ok := PolyFit(anscombeX, anscombeY1, 1)
	if !ok {
		t.Fatal("PolyFit reported not-ok")
	}
	f, _ := LinReg(anscombeX, anscombeY1)
	approx(t, "intercept", coef[0], f.Intercept, 1e-9)
	approx(t, "slope", coef[1], f.Slope, 1e-9)
}

func TestPolyFitNaNAndDegenerate(t *testing.T) {
	x := []float64{0, 1, math.NaN(), 3, 4, 5, 6}
	y := []float64{1, 6, 100, 34, 57, 86, math.NaN()}
	// The NaN pairs drop out; the remaining points still sit on 1+2x+3x^2.
	coef, ok := PolyFit(x, y, 2)
	if !ok {
		t.Fatal("PolyFit reported not-ok")
	}
	approx(t, "coef[0]", coef[0], 1, 1e-6)
	approx(t, "coef[1]", coef[1], 2, 1e-6)
	approx(t, "coef[2]", coef[2], 3, 1e-6)

	if _, ok := PolyFit(x, y, -1); ok {
		t.Error("negative degree should not be ok")
	}
	if _, ok := PolyFit([]float64{1, 2}, []float64{1, 2}, 5); ok {
		t.Error("too few points for the degree should not be ok")
	}
	// Every x identical: the Gram matrix is singular beyond degree 0.
	if _, ok := PolyFit([]float64{2, 2, 2, 2}, []float64{1, 2, 3, 4}, 1); ok {
		t.Error("zero x-variance should not be ok")
	}
	if _, ok := PolyFit(nil, nil, 1); ok {
		t.Error("PolyFit(nil) should not be ok")
	}
}

func TestPolyAtEdges(t *testing.T) {
	approx(t, "empty polynomial", PolyAt(nil, 5), 0, 0)
	approx(t, "constant", PolyAt([]float64{3}, 99), 3, 0)
	// 2 - x + 0.5x^2 at x=4 -> 2 - 4 + 8 = 6
	approx(t, "cubic-free quadratic", PolyAt([]float64{2, -1, 0.5}, 4), 6, 1e-12)
}
