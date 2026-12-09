package detmath

import (
	"errors"
	"math"
	"math/big"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// ulps is the distance between two finite non-negative floats in units in
// the last place: their bit patterns are ordered like the values.
func ulps(a, b float64) uint64 {
	x, y := math.Float64bits(a), math.Float64bits(b)
	if x > y {
		return x - y
	}
	return y - x
}

// The models' arguments: dense where the Apdex exponentials and the
// customer model live, coarse up to ±700. math.Exp's amd64 assembly
// overflows to +Inf a little below the true limit (about 709.78), so the
// sweeps stop at 700.
var expSweeps = []struct {
	lo, hi float64
	n      int
}{
	{-50, 50, 1_000_000},
	{-700, 700, 200_000},
	{-1e-6, 1e-6, 10_000},
}

func sweepPoint(lo, hi float64, n, i int) float64 {
	return lo + (hi-lo)*float64(i)/float64(n)
}

// exactExp returns e**x to 300 bits: x is halved m times to below 2^-10,
// the Taylor series is summed there, and the sum squared m times.
func exactExp(x float64) *big.Float {
	const prec = 300
	r := new(big.Float).SetPrec(prec).SetFloat64(x)
	m := 0
	for math.Abs(x) >= 0x1p-10 {
		x /= 2
		m++
	}
	r.SetMantExp(r, -m)
	sum := new(big.Float).SetPrec(prec).SetInt64(1)
	term := new(big.Float).SetPrec(prec).SetInt64(1)
	for n := int64(1); n < 40; n++ {
		term.Mul(term, r)
		term.Quo(term, new(big.Float).SetPrec(prec).SetInt64(n))
		sum.Add(sum, term)
	}
	for ; m > 0; m-- {
		sum.Mul(sum, sum)
	}
	return sum
}

// @test-link [[module_detmath]]
func TestExpWithinOneULPOfExactValue(t *testing.T) {
	// Every 50th point of the sweeps, against e**x to 300 bits: the
	// portable exp's error is below one ulp (FreeBSD's error analysis).
	for _, s := range expSweeps {
		worst := 0.0
		for i := 0; i <= s.n; i += 50 {
			x := sweepPoint(s.lo, s.hi, s.n, i)
			got := Exp(x)
			ulp := math.Nextafter(got, math.Inf(1)) - got
			diff := new(big.Float).SetPrec(300).SetFloat64(got)
			diff.Sub(diff, exactExp(x))
			e, _ := diff.Quo(diff, new(big.Float).SetFloat64(ulp)).Float64()
			if math.Abs(e) >= 1 {
				t.Fatalf("Exp(%v) = %v (%#016x): %.3f ulp from e**x", x, got, math.Float64bits(got), e)
			}
			worst = max(worst, math.Abs(e))
		}
		t.Logf("[%v, %v]: at most %.3f ulp from e**x", s.lo, s.hi, worst)
	}
}

// @test-link [[module_detmath]]
func TestExpNearMathExp(t *testing.T) {
	// math.Exp's amd64 assembly is itself up to about 1.5 ulp from e**x
	// (with or without FMA), so the two can be 2 ulps apart.
	for _, s := range expSweeps {
		apart := [3]int{}
		for i := 0; i <= s.n; i++ {
			x := sweepPoint(s.lo, s.hi, s.n, i)
			got, want := Exp(x), math.Exp(x)
			d := ulps(got, want)
			if d > 2 {
				t.Fatalf("Exp(%v) = %v (%#016x), math.Exp = %v (%#016x): %d ulps apart", x, got, math.Float64bits(got), want, math.Float64bits(want), d)
			}
			apart[d]++
		}
		t.Logf("[%v, %v], %d points: equal %d, 1 ulp apart %d, 2 ulps apart %d", s.lo, s.hi, s.n+1, apart[0], apart[1], apart[2])
	}
}

// @test-link [[module_detmath]]
func TestExpFixedBits(t *testing.T) {
	// The bits of the portable exp on go1.27.5. They are the same on every
	// x86-64 processor; a change here is a change of every model's results.
	cases := []struct {
		x    float64
		bits uint64
	}{
		{0, 0x3ff0000000000000},
		{1, 0x4005bf0a8b145769},
		{-1, 0x3fd78b56362cef38},
		{0.5, 0x3ffa61298e1e069c},
		{-0.5, 0x3fe368b2fc6f960a},
		{2, 0x401d8e64b8d4ddae},
		{-3.25, 0x3fa3da368521902d},
		{10, 0x40d5829dcf950560},
		{-10, 0x3f07cd79b5647c9a},
		{1e-9, 0x3ff000000044b830},
		{-1e-9, 0x3fefffffff768fa1},
		{0.1, 0x3ff1aec7b35a00d4},
		{-0.1, 0x3fecf46d99d52b3a},
		{1.0 / 3, 0x3ff6546db1ba2d13},
		{-7.5, 0x3f421f9ba40f31d5},
		{20, 0x41bceb088b68e804},
		{-20, 0x3e21b48655f37267},
		{100, 0x48f3494a9b171bf5},
		{-100, 0x36ea8c1f14e2af5d},
		{700, 0x7f0d945df4f8ec8e},
		{-700, 0x00d14f2b0fb9307f},
		{709.7, 0x7fed75ae7a50ee14},
		{-745, 0x0000000000000001},
		{math.Ln2, 0x4000000000000000},
		{-math.Ln2, 0x3fe0000000000000},
		{710, 0x7ff0000000000000},  // +Inf
		{-746, 0x0000000000000000}, // underflow to 0
		{math.Inf(1), 0x7ff0000000000000},
		{math.Inf(-1), 0x0000000000000000},
	}
	for _, c := range cases {
		if got := math.Float64bits(Exp(c.x)); got != c.bits {
			t.Errorf("Exp(%v) = %#016x, want %#016x", c.x, got, c.bits)
		}
	}
	if got := Exp(math.NaN()); !math.IsNaN(got) {
		t.Errorf("Exp(NaN) = %v, want NaN", got)
	}
}

// @test-link [[module_detmath]]
func TestCheckFinite(t *testing.T) {
	for _, v := range []float64{0, -1.5, math.MaxFloat64, math.SmallestNonzeroFloat64} {
		if err := CheckFinite(3, "flow", "latency", v); err != nil {
			t.Errorf("CheckFinite(%v) = %v, want nil", v, err)
		}
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		err := CheckFinite(86400, "flow", "box web: backlog", v)
		var nf *NonFiniteError
		if !errors.As(err, &nf) {
			t.Fatalf("CheckFinite(%v) = %v, want a *NonFiniteError", v, err)
		}
		if nf.Tick != 86400 || nf.Layer != "flow" || nf.Quantity != "box web: backlog" {
			t.Errorf("CheckFinite(%v) = %+v, want tick 86400, layer flow, quantity box web: backlog", v, nf)
		}
		for _, part := range []string{"86400", "flow", "box web: backlog"} {
			if !strings.Contains(err.Error(), part) {
				t.Errorf("message %q does not name %q", err.Error(), part)
			}
		}
	}
}

// @test-link [[module_detmath]]
func TestBuildRefusedOffPlatform(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the package for other targets")
	}
	gobin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("no go command on PATH")
	}
	targets := [][]string{
		{"GOAMD64=v2"},
		{"GOAMD64=v3"},
		{"GOARCH=arm64"},
		{"GOOS=darwin"},
	}
	for _, target := range targets {
		t.Run(strings.Join(target, " "), func(t *testing.T) {
			cmd := exec.Command(gobin, "build", ".")
			cmd.Env = append(append(os.Environ(), "GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0"), target...)
			out, err := cmd.CombinedOutput()
			if err == nil {
				t.Fatalf("the build succeeded; it must fail")
			}
			if !strings.Contains(string(out), "arch_gm builds only for "+Platform) {
				t.Fatalf("the build failed without naming the requirement:\n%s", out)
			}
		})
	}
}
