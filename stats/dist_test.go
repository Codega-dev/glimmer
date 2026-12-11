package stats

import (
	"math"
	"testing"
)

// TestNormalQuantile checks the two-sided z against the values every
// statistics text prints on its inside cover.
func TestNormalQuantile(t *testing.T) {
	approx(t, "z(0.90)", NormalQuantile(0.90), 1.644854, 1e-5)
	approx(t, "z(0.95)", NormalQuantile(0.95), 1.959964, 1e-5)
	approx(t, "z(0.99)", NormalQuantile(0.99), 2.575829, 1e-5)
	approx(t, "z(0.50)", NormalQuantile(0.50), 0.674490, 1e-5)

	if got := NormalQuantile(0); got != 0 {
		t.Errorf("z(0) = %v, want 0", got)
	}
	if got := NormalQuantile(-1); got != 0 {
		t.Errorf("z(-1) = %v, want 0", got)
	}
	if got := NormalQuantile(1); !math.IsInf(got, 1) {
		t.Errorf("z(1) = %v, want +Inf", got)
	}
	mustNaN(t, "z(NaN)", NormalQuantile(math.NaN()))
}

// TestTQuantileTable checks the 95% two-sided critical values against the
// standard published t table. The table itself is only quoted to three or
// four significant digits, so the assertion is relative: 0.5% of the tabled
// value, which is far tighter than the rounding in the table but loose enough
// not to chase the last printed digit.
func TestTQuantileTable(t *testing.T) {
	cases := []struct {
		df   int
		want float64
	}{
		{1, 12.706},
		{2, 4.303},
		{3, 3.182},
		{5, 2.571},
		{10, 2.228},
		{20, 2.086},
		{30, 2.042},
		{100, 1.984},
	}
	for _, c := range cases {
		got := TQuantile(0.95, c.df)
		tol := 0.005 * c.want
		if math.IsNaN(got) || math.Abs(got-c.want) > tol {
			t.Errorf("t(0.95, df=%d) = %v, want %v (tol %g)", c.df, got, c.want, tol)
		}
	}

	// 99% column, a second slice through the same table.
	for _, c := range []struct {
		df   int
		want float64
	}{
		{1, 63.657},
		{5, 4.032},
		{10, 3.169},
		{30, 2.750},
	} {
		got := TQuantile(0.99, c.df)
		tol := 0.005 * c.want
		if math.IsNaN(got) || math.Abs(got-c.want) > tol {
			t.Errorf("t(0.99, df=%d) = %v, want %v (tol %g)", c.df, got, c.want, tol)
		}
	}
}

// TestTQuantileApproachesNormal: as df grows the t distribution converges on
// the normal, so a very large df must land on 1.95996, and df <= 0 is defined
// to be that limit outright.
func TestTQuantileApproachesNormal(t *testing.T) {
	approx(t, "t(0.95, df=100000)", TQuantile(0.95, 100000), 1.959964, 1e-3)
	approx(t, "t(0.95, df=0)", TQuantile(0.95, 0), NormalQuantile(0.95), 1e-12)
	approx(t, "t(0.95, df=-5)", TQuantile(0.95, -5), NormalQuantile(0.95), 1e-12)

	// The t tail is always at least as heavy as the normal's.
	for _, df := range []int{1, 2, 5, 30, 500} {
		if TQuantile(0.95, df) < NormalQuantile(0.95) {
			t.Errorf("t(0.95, df=%d) fell below the normal quantile", df)
		}
	}
}

// TestTQuantileDF1IsCauchy: with one degree of freedom the t distribution is
// the standard Cauchy, whose two-sided quantile has the closed form
// tan(level*pi/2). That is an independent check on the incomplete-beta path.
func TestTQuantileDF1IsCauchy(t *testing.T) {
	for _, level := range []float64{0.5, 0.8, 0.9, 0.95, 0.99} {
		want := math.Tan(level * math.Pi / 2)
		got := TQuantile(level, 1)
		if math.Abs(got-want) > 1e-6*math.Max(1, want) {
			t.Errorf("t(%v, df=1) = %v, want %v", level, got, want)
		}
	}
}

func TestTQuantileMonotonic(t *testing.T) {
	prev := 0.0
	for _, level := range []float64{0.1, 0.5, 0.8, 0.9, 0.95, 0.975, 0.99} {
		got := TQuantile(level, 10)
		if got <= prev {
			t.Fatalf("t(%v, 10) = %v is not above t of the previous level (%v)", level, got, prev)
		}
		prev = got
	}
}

func TestTQuantileEdges(t *testing.T) {
	if got := TQuantile(0, 10); got != 0 {
		t.Errorf("t(0, 10) = %v, want 0", got)
	}
	if got := TQuantile(1, 10); !math.IsInf(got, 1) {
		t.Errorf("t(1, 10) = %v, want +Inf", got)
	}
	mustNaN(t, "t(NaN, 10)", TQuantile(math.NaN(), 10))
}

// TestRegIncBeta pins the helper against identities that hold for any a, b:
// I(0)=0, I(1)=1, and the symmetry I(x;a,b) = 1 - I(1-x;b,a).
func TestRegIncBeta(t *testing.T) {
	if got := regIncBeta(0.5, 3, 0); got != 0 {
		t.Errorf("I(0) = %v, want 0", got)
	}
	if got := regIncBeta(0.5, 3, 1); got != 1 {
		t.Errorf("I(1) = %v, want 1", got)
	}
	for _, c := range []struct{ a, b, x float64 }{
		{0.5, 1.5, 0.3}, {2, 3, 0.7}, {0.5, 50, 0.02}, {5, 0.5, 0.9},
	} {
		lhs := regIncBeta(c.a, c.b, c.x)
		rhs := 1 - regIncBeta(c.b, c.a, 1-c.x)
		if math.Abs(lhs-rhs) > 1e-12 {
			t.Errorf("I(%v;%v,%v) = %v, symmetry says %v", c.x, c.a, c.b, lhs, rhs)
		}
	}
	// I(x; 1, 1) is the uniform CDF, i.e. x itself.
	for _, x := range []float64{0.1, 0.25, 0.5, 0.9} {
		approx(t, "I(x;1,1)", regIncBeta(1, 1, x), x, 1e-12)
	}
	mustNaN(t, "I(NaN)", regIncBeta(1, 1, math.NaN()))
}
