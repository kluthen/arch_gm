package flow

import (
	"math/big"
	"testing"
)

// The flow equations against the exact closed forms (MS §17.1, §21 item 2),
// computed in high precision from the same float64 inputs the flow gets.

const exactPrec = 300

func bigf(x float64) *big.Float {
	return new(big.Float).SetPrec(exactPrec).SetFloat64(x)
}

func bigi(n int64) *big.Float {
	return new(big.Float).SetPrec(exactPrec).SetInt64(n)
}

// exactMM1Response returns the M/M/1 mean response time R = D / (1 − ρ),
// with ρ = λ·D, to 300 bits.
func exactMM1Response(lambda, d float64) *big.Float {
	rho := new(big.Float).SetPrec(exactPrec).Mul(bigf(lambda), bigf(d))
	den := new(big.Float).SetPrec(exactPrec).Sub(bigi(1), rho)
	return new(big.Float).SetPrec(exactPrec).Quo(bigf(d), den)
}

// exactErlangCWait returns the M/M/c mean wait in queue from Erlang C's
// definition, with the offered load a = λ·D, to 300 bits:
//
//	top = a^c / c! · c / (c − a)
//	C   = top / (Σ_{k<c} a^k / k! + top)
//	W   = C · D / (c − a)
func exactErlangCWait(c int, lambda, d float64) *big.Float {
	a := new(big.Float).SetPrec(exactPrec).Mul(bigf(lambda), bigf(d))
	sum := bigi(0)
	term := bigi(1) // a^k / k!
	for k := 0; k < c; k++ {
		sum.Add(sum, term)
		term.Mul(term, a)
		term.Quo(term, bigi(int64(k+1)))
	}
	// term is now a^c / c!.
	cMinusA := new(big.Float).SetPrec(exactPrec).Sub(bigi(int64(c)), a)
	top := new(big.Float).SetPrec(exactPrec).Mul(term, bigi(int64(c)))
	top.Quo(top, cMinusA)
	prob := new(big.Float).SetPrec(exactPrec).Add(sum, top)
	prob.Quo(top, prob)
	w := new(big.Float).SetPrec(exactPrec).Mul(prob, bigf(d))
	return w.Quo(w, cMinusA)
}

// relErr returns |got − want| / |want|.
func relErr(got float64, want *big.Float) float64 {
	diff := new(big.Float).SetPrec(exactPrec).Sub(bigf(got), want)
	diff.Quo(diff, want)
	r, _ := diff.Abs(diff).Float64()
	return r
}

// oneBox runs one tick of a one-step path with an empty backlog and a
// queue too long to reject, and returns the step's output.
func oneBox(t *testing.T, vcpus int, d, lambda float64) BoxOutput {
	t.Helper()
	in := input01{
		Arrivals: lambda, Activity: 1, ApdexT: 0.5, Timeout: 2,
		Path: []step01{{CPU: d, Calls: 1, Box: Box{
			Serves: true, VCPUs: vcpus, RAM: 4096, BaseMem: 100, MemPerInFlight: 1, MaxQueue: 1e6,
		}}},
	}
	var out Output
	if err := runOne(&in, &out); err != nil {
		t.Fatal(err)
	}
	return out.Boxes[0]
}

// @test-link [[req_flow_model]]
// @test-link [[api_flow_step]]
func TestMM1ResponseExact(t *testing.T) {
	for _, d := range []float64{0.005, 0.25} {
		for _, rho := range []float64{0.5, 0.8, 0.9, 0.95, 0.99} {
			lambda := rho / d
			got := oneBox(t, 1, d, lambda)
			if got.Backlog != 0 {
				t.Fatalf("D=%v ρ=%v: backlog %v below saturation", d, rho, got.Backlog)
			}
			want := exactMM1Response(lambda, d)
			if e := relErr(got.Response, want); e > 1e-9 {
				t.Errorf("D=%v ρ=%v: R = %v, exact %v, relative error %.3g", d, rho, got.Response, want.Text('g', 20), e)
			}
		}
	}
}

// @test-link [[req_flow_model]]
// @test-link [[api_flow_step]]
func TestErlangCWaitExact(t *testing.T) {
	for _, d := range []float64{0.005, 0.25} {
		for _, c := range []int{1, 4, 16} {
			for _, rho := range []float64{0.8, 0.9} {
				lambda := rho * float64(c) / d
				want := exactErlangCWait(c, lambda, d)

				// The function alone, at the offered load the flow forms.
				a := min(lambda/(float64(c)/d), maxUtilisation) * float64(c)
				if e := relErr(ErlangCWait(c, a, d), want); e > 1e-9 {
					t.Errorf("ErlangCWait c=%d D=%v ρ=%v: relative error %.3g", c, d, rho, e)
				}

				// Through the step: R = W + D with no backlog.
				got := oneBox(t, c, d, lambda)
				wantR := new(big.Float).SetPrec(exactPrec).Add(want, bigf(d))
				if e := relErr(got.Response, wantR); e > 1e-9 {
					t.Errorf("step c=%d D=%v ρ=%v: R = %v, exact %v, relative error %.3g", c, d, rho, got.Response, wantR.Text('g', 20), e)
				}
			}
		}
	}
}

// The research's rounded table of R/S for M/M/1, as a sanity check only
// (MS §17.1): the exact values above are the test.
//
// @test-link [[req_flow_model]]
func TestMM1RoundedTable(t *testing.T) {
	const d = 0.01
	for _, c := range []struct{ rho, rs float64 }{
		{0.5, 2}, {0.8, 5}, {0.9, 10}, {0.95, 20}, {0.99, 100},
	} {
		got := oneBox(t, 1, d, c.rho/d).Response / d
		if e := relErr(got, bigf(c.rs)); e > 1e-6 {
			t.Errorf("ρ=%v: R/S = %v, table %v", c.rho, got, c.rs)
		}
	}
}

// Pooling: at the same utilisation, more vCPUs give a lower response time
// relative to the service time (MS §7.2, "what the equations teach").
//
// @test-link [[req_flow_model]]
func TestPoolingFlattensTheKnee(t *testing.T) {
	const d = 0.01
	for _, rho := range []float64{0.5, 0.8, 0.9, 0.95} {
		prev := oneBox(t, 1, d, rho/d).Response
		for _, c := range []int{2, 4, 16} {
			r := oneBox(t, c, d, rho*float64(c)/d).Response
			if !(r < prev) {
				t.Errorf("ρ=%v: R with %d vCPUs %v not below %v", rho, c, r, prev)
			}
			prev = r
		}
	}
}
