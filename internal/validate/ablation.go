package validate

// @spec-link [[module_validate]]
// @spec-link [[rule_felt_or_unnoticed_by_ablation]]
// @spec-link [[api_game_reads]]

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The runs, as findings name them.
const (
	runIdle    = "idle"
	runHealthy = "healthy"
	runRepeat  = "repeated idle"
)

// What a run watches beyond its minute series.
type watchKind int

const (
	watchIdle    watchKind = iota // the lowest balance, the server's cpu, an objective met at the first tick
	watchHealthy                  // the active minutes' Apdex and the response time at every tick
)

// The observables the runs read (specification_observable_names).
const (
	obsCash         = "cash"
	obsSatisfaction = ".satisfaction"
	obsCustomers    = ".customers"
	obsCPU          = ".cpu"
	obsApdex        = "journey.apdex"
	obsArrivals     = "journey.arrivals"
	obsResponse     = "journey.response_time"
	componentServer = "server"
	ticksPerMinute  = 60
)

// Run is one full run of stage 4 and what was measured in it.
type Run struct {
	Result sim.Result
	Events []sim.EventStatus
	// End is the tick the run ended at; Hash the state hash then.
	End  int64
	Hash string

	// LowestBalance is the lowest cash at the start, at any minute's end
	// or at the end, and LowestBalanceTick the first tick it was reached.
	LowestBalance     money.Amount
	LowestBalanceTick int64
	// ServerCPUMax is the highest cpu reading of the server box at a
	// minute's end, −1 when it never read any.
	ServerCPUMax int64
	// ObjectiveMetAtStart reports an objective met by the first tick.
	ObjectiveMetAtStart bool

	// ActiveMinutes counts the minutes with traffic, and LowestActiveApdex
	// is the lowest journey Apdex among them.
	ActiveMinutes     int64
	LowestActiveApdex float64
	// Traffic reports a tick with requests, and MeanResponseTime is the
	// journey's response time, in seconds, weighted by each tick's
	// arrivals.
	Traffic          bool
	MeanResponseTime float64

	// The series, per segment in scenario order, at the start and at every
	// minute's end: index m holds tick 60·m, segment k at m·segments+k.
	segments     int
	satisfaction []float64
	customers    []int64
	cash         []money.Amount
}

// SettleLevel is segment k's mean satisfaction over the minute ends of the
// run's last seven days, or of the whole run when shorter (MS §8.2).
func (r *Run) SettleLevel(k int) float64 {
	from := r.End - 7*86400
	var sum float64
	var n int
	for m := 1; m*r.segments < len(r.satisfaction); m++ {
		if int64(m)*ticksPerMinute > from {
			sum += r.satisfaction[m*r.segments+k]
			n++
		}
	}
	if n == 0 {
		return r.satisfaction[len(r.satisfaction)-r.segments+k]
	}
	return sum / float64(n)
}

// reads are a run's observables, resolved once.
type reads struct {
	cash                    int
	satisfaction, customers []int
	cpu                     int // −1 without a server's cpu
	apdex, arrivals, resp   int
}

func (v *validator) resolve(g game) (reads, error) {
	var r reads
	var missing []string
	look := func(name string) int {
		i, ok := g.Lookup(name)
		if !ok {
			missing = append(missing, name)
		}
		return i
	}
	r.cash = look(obsCash)
	for _, sg := range v.s.Customers.Segments {
		r.satisfaction = append(r.satisfaction, look(sg.ID+obsSatisfaction))
		r.customers = append(r.customers, look(sg.ID+obsCustomers))
	}
	// The journey's figures exist for one segment with one journey only;
	// with several, the healthy run reads none of them until the report
	// is per segment (MS v0.3 §12).
	r.apdex, r.arrivals, r.resp = -1, -1, -1
	if _, ok := g.Lookup(obsApdex); ok {
		r.apdex, r.arrivals, r.resp = look(obsApdex), look(obsArrivals), look(obsResponse)
	}
	r.cpu = -1
	for _, b := range v.s.Architecture.Boxes {
		if b.Kind == componentServer {
			if i, ok := g.Lookup(b.ID + obsCPU); ok {
				r.cpu = i
			}
			break
		}
	}
	if missing != nil {
		return r, fmt.Errorf("the game has no observable %v", missing)
	}
	return r, nil
}

// hooks are what play calls as a run goes.
type hooks struct {
	stop   int64         // the tick to stop at, if the game has not ended before
	first  func()        // after the first tick
	tick   func()        // after every tick; the run then steps tick by tick
	minute func(t int64) // at the start, at every minute's end, and where the run stopped
}

// play steps g to its end or to h.stop, whichever comes first.
func play(g game, h hooks) error {
	h.minute(0)
	for !g.Ended() && g.Tick() < h.stop {
		t := g.Tick()
		n := ticksPerMinute - t%ticksPerMinute
		if h.tick != nil || (h.first != nil && t == 0) {
			n = 1
		}
		if err := g.step(min(n, h.stop-t)); err != nil {
			return err
		}
		t = g.Tick()
		if t == 1 && h.first != nil {
			h.first()
		}
		if h.tick != nil {
			h.tick()
		}
		if t%ticksPerMinute == 0 || g.Ended() || t == h.stop {
			h.minute(t)
		}
	}
	return nil
}

// record runs the scenario to its end without the events listed, and
// records the run's series and what w asks for. A run that cannot be
// built, or whose Step fails, is the finding engine_error.
func (v *validator) record(name string, without []int, w watchKind) (*Run, *scenario.Finding) {
	fail := func(err error) (*Run, *scenario.Finding) {
		f := engineError(StageRuns, name, err)
		return nil, &f
	}
	g, err := newGame(v.s, v.set, sim.Options{Without: without})
	if err != nil {
		return fail(err)
	}
	rd, err := v.resolve(g)
	if err != nil {
		return fail(err)
	}
	r := &Run{segments: len(rd.satisfaction), ServerCPUMax: -1, LowestActiveApdex: math.Inf(1)}
	var weighted, arrivals float64
	h := hooks{stop: g.EndTick()}
	h.minute = func(t int64) {
		cash := money.Amount(g.Value(rd.cash).Int)
		if t == 0 || cash < r.LowestBalance {
			r.LowestBalance, r.LowestBalanceTick = cash, t
		}
		if t%ticksPerMinute != 0 {
			return
		}
		r.cash = append(r.cash, cash)
		for k := range rd.satisfaction {
			r.satisfaction = append(r.satisfaction, g.Value(rd.satisfaction[k]).Float)
			r.customers = append(r.customers, g.Value(rd.customers[k]).Int)
		}
		if t == 0 {
			return
		}
		switch w {
		case watchIdle:
			if rd.cpu >= 0 {
				if c := g.Value(rd.cpu); c.Data && c.Int > r.ServerCPUMax {
					r.ServerCPUMax = c.Int
				}
			}
		case watchHealthy:
			if rd.apdex < 0 {
				break
			}
			if a := g.Value(rd.apdex); a.Data {
				r.ActiveMinutes++
				r.LowestActiveApdex = min(r.LowestActiveApdex, a.Float)
			}
		}
	}
	switch w {
	case watchIdle:
		h.first = func() {
			for _, o := range g.Objectives() {
				if o.Status == sim.ObjectiveMet {
					r.ObjectiveMetAtStart = true
				}
			}
		}
	case watchHealthy:
		h.tick = func() {
			if rd.arrivals < 0 {
				return
			}
			a, rt := g.Value(rd.arrivals), g.Value(rd.resp)
			if a.Data && rt.Data && a.Float > 0 {
				weighted += rt.Float * a.Float
				arrivals += a.Float
			}
		}
	}
	if err := play(g, h); err != nil {
		return fail(err)
	}
	if arrivals > 0 {
		r.Traffic, r.MeanResponseTime = true, weighted/arrivals
	}
	if r.ActiveMinutes == 0 {
		r.LowestActiveApdex = 0
	}
	res, ok := g.Result()
	if !ok {
		return fail(fmt.Errorf("the run stopped at tick %d without a result", g.Tick()))
	}
	r.Result, r.Events, r.End, r.Hash = res, g.Events(), g.Tick(), g.Hash()
	return r, nil
}

// Measured is an event's measured effect on customers (MS §12.2).
type Measured int

// The measures, as the report writes them.
const (
	Unnoticed  Measured = iota // satisfaction bit for bit, customers and cash all equal
	Felt                       // satisfaction 0.01 apart, or customers apart, at some minute
	BarelyFelt                 // neither: the validator refuses it
)

func (m Measured) String() string {
	switch m {
	case Unnoticed:
		return expectUnnoticed
	case Felt:
		return expectFelt
	}
	return "barely_felt"
}

// EventResult is one event's ablation, against the idle run.
type EventResult struct {
	Measured Measured
	// MaxSatisfactionDifference is the largest satisfaction difference at
	// a minute's end, over every segment.
	MaxSatisfactionDifference float64
	// CustomersLost is the ablation run's customers minus the idle run's,
	// at the earlier of their ends.
	CustomersLost int64
}

// ablations is stage 6: per event, the idle run without it, compared with
// the idle run against the event's expect.
func (v *validator) ablations(idle *Run) ([]EventResult, scenario.Findings) {
	var out []EventResult
	var fs scenario.Findings
	for i, e := range v.s.Events {
		path := fmt.Sprintf("events[%d]", i)
		res, err := v.ablate(idle, i)
		if err != nil {
			fs = append(fs, engineError(StageFelt, "ablation of "+e.ID, err))
			continue
		}
		out = append(out, res)
		status := idle.Events[i]
		if e.Timing.Kind == scenario.TimingWhen && status.Outcome == sim.EventNotFired {
			// not fired in the idle run: nothing to measure; its expect is
			// checked on the author path (rule_validator_events_fire_by_timing)
			continue
		}
		at := v.when(status.Tick)
		switch {
		case res.Measured == BarelyFelt:
			fs = append(fs, finding(StageFelt, CodeBarelyFelt, path, fmt.Sprintf(
				"the %s %s at %s is barely felt (largest satisfaction difference %s, no customer lost): move it, or declare it unnoticed and move it out of active hours",
				e.Kind, e.ID, at, measure(res.MaxSatisfactionDifference, fractionOfOne))))
		case e.Expect == expectFelt && res.Measured == Unnoticed:
			fs = append(fs, finding(StageFelt, CodeFeltUnnoticed, path, fmt.Sprintf(
				"the %s %s at %s is declared felt, and no customer notices it: satisfaction, customers and cash are the same without it; move it into active hours, or declare it unnoticed",
				e.Kind, e.ID, at)))
		case e.Expect == expectUnnoticed && res.Measured == Felt:
			fs = append(fs, finding(StageFelt, CodeUnnoticedFelt, path, fmt.Sprintf(
				"the %s %s at %s is declared unnoticed, and customers feel it (largest satisfaction difference %s, %d customers lost): move it out of active hours, or declare it felt",
				e.Kind, e.ID, at, measure(res.MaxSatisfactionDifference, fractionOfOne), res.CustomersLost)))
		}
	}
	return out, fs
}

// ablate runs the scenario without event i, up to the idle run's end, and
// compares it with the idle run at every minute's end up to the earlier of
// their ends. Customers move only at a minute's end, so the idle run's
// customers at a run's end are those of the last minute's end before it.
func (v *validator) ablate(idle *Run, i int) (EventResult, error) {
	g, err := newGame(v.s, v.set, sim.Options{Without: []int{i}})
	if err != nil {
		return EventResult{}, err
	}
	rd, err := v.resolve(g)
	if err != nil {
		return EventResult{}, err
	}
	n := idle.segments
	var maxDiff float64
	satEqual, custEqual, cashEqual := true, true, true
	last := make([]int64, n)
	h := hooks{stop: idle.End, minute: func(t int64) {
		for k := range n {
			last[k] = g.Value(rd.customers[k]).Int
		}
		if t%ticksPerMinute != 0 {
			return
		}
		m := int(t / ticksPerMinute)
		for k := range n {
			s, ref := g.Value(rd.satisfaction[k]).Float, idle.satisfaction[m*n+k]
			if math.Float64bits(s) != math.Float64bits(ref) {
				satEqual = false
				maxDiff = max(maxDiff, math.Abs(s-ref))
			}
			if last[k] != idle.customers[m*n+k] {
				custEqual = false
			}
		}
		if money.Amount(g.Value(rd.cash).Int) != idle.cash[m] {
			cashEqual = false
		}
	}}
	if err := play(g, h); err != nil {
		return EventResult{}, err
	}
	end := min(g.Tick(), idle.End)
	m := int(end / ticksPerMinute)
	var lost int64
	for k := range n {
		ref := idle.customers[m*n+k]
		if last[k] != ref {
			custEqual = false
		}
		lost += last[k] - ref
	}
	res := EventResult{MaxSatisfactionDifference: maxDiff, CustomersLost: lost}
	switch {
	case maxDiff >= feltSatisfactionDelta || !custEqual:
		res.Measured = Felt
	case satEqual && cashEqual:
		res.Measured = Unnoticed
	default:
		res.Measured = BarelyFelt
	}
	return res, nil
}

// decimals is how many decimals a measure prints with in the text report
// and in the messages (MS §12.3); the JSON keeps full precision.
type decimals int

const (
	// fractionOfOne: Apdex, satisfaction, the settle level, a
	// satisfaction difference, an adequacy, a churn threshold.
	fractionOfOne decimals = 4
	// inSeconds: a response time.
	inSeconds decimals = 3
	// inMonths: the runway, the game's length.
	inMonths decimals = 1
	// inCustomerMinutes: bad-service customer-minutes.
	inCustomerMinutes decimals = 1
)

// measure writes x rounded half away from zero to d decimals, from its
// exact binary value; a nonzero x that rounds to zero is written as the
// smallest step, after < (or after > and its minus sign when negative):
// < 0.0001. Warnings and verdicts compare the full values, never these.
func measure(x float64, d decimals) string {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return fmt.Sprint(x)
	}
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(d)), nil)
	r := new(big.Rat).SetFloat64(math.Abs(x))
	r.Mul(r, new(big.Rat).SetInt(scale))
	r.Add(r, big.NewRat(1, 2))
	q := new(big.Int).Quo(r.Num(), r.Denom())
	if q.Sign() == 0 {
		switch {
		case x > 0:
			return "< " + fixed(big.NewInt(1), d)
		case x < 0:
			return "> -" + fixed(big.NewInt(1), d)
		}
	}
	s := fixed(q, d)
	if x < 0 && q.Sign() != 0 {
		s = "-" + s
	}
	return s
}

// fixed writes q·10^−d, q not negative, with d decimals.
func fixed(q *big.Int, d decimals) string {
	digits := q.String()
	if n := int(d) + 1 - len(digits); n > 0 {
		digits = strings.Repeat("0", n) + digits
	}
	if d == 0 {
		return digits
	}
	at := len(digits) - int(d)
	return digits[:at] + "." + digits[at:]
}
