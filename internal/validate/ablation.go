package validate

import (
	"crypto/sha256"
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The runs, as findings name them.
const (
	runIdle    = "idle"
	runHealthy = "healthy"
	runRepeat  = "repeated idle"
	runAccept  = "accept"
)

// kindCatalogueChange is the event kind that changes the shop (MS v0.4
// §11): declared unnoticed, and judged only on firing.
const kindCatalogueChange = "catalogue_change"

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
	obsRemembered   = ".remembered"
	obsNotWon       = ".not_won"
	obsCustomers    = ".customers"
	obsTickets      = ".tickets"
	obsSocial       = "social"
	obsCPU          = ".cpu"
	obsApdex        = "journey.apdex"
	obsArrivals     = "journey.arrivals"
	obsResponse     = "journey.response_time"
	componentServer = "server"
	ticksPerMinute  = calendar.SecondsPerMinute
	// notWonDelta is the difference in customers not won that is felt
	// (MS v0.3 §12, spec D242).
	notWonDelta = 1
)

// Run is one full run of stage 4, or an accept run, and what was measured
// in it.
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
	// StartFees are the service fees the start charges each month.
	StartFees money.Amount
	// ObjectiveMetAtStart reports an objective met by the first tick.
	ObjectiveMetAtStart bool

	// Journey reports one segment with one journey, the shape whose
	// journey figures below exist (v0.1's figures).
	Journey bool
	// ActiveMinutes counts the minutes with traffic, and LowestActiveApdex
	// is the lowest journey Apdex among them, for one segment with one
	// journey (v0.1's figures).
	ActiveMinutes     int64
	LowestActiveApdex float64
	// Traffic reports a tick with requests, and MeanResponseTime is the
	// journey's response time, in seconds, weighted by each tick's
	// arrivals.
	Traffic          bool
	MeanResponseTime float64
	// Segments are the same figures per segment, in scenario order, for
	// every shape (MS v0.3 §12).
	Segments []SegmentRun

	// Renewals are the contract renewals decided, in the order decided.
	Renewals []sim.RenewalDraw
	// PushWon is, per event in file order, the customers its marketing
	// push won; 0 for an event that is not a push.
	PushWon []int64
	// ActiveEver reports, per segment, whether it was active at the start
	// or at some minute's end.
	ActiveEver []bool
	// Failures are the parts' drawn failures, in the order they happened;
	// none in the healthy run, which draws none.
	Failures []sim.PartFailure
	// Map is the run's figures of the map, nil for a map without any; Loads
	// the sources' loads on the boxes, followed in the healthy run only
	// (MS v0.5 §11.6, §21.5).
	Map   *ReportMap
	Loads *loadWatch
	// Durability is the run's losses, tier objectives and ended restores;
	// nil without any (MS v0.5 §15.3, §23).
	Durability *ReportDurability

	// The series, per segment in scenario order, at the start and at every
	// minute's end: index m holds tick 60·m, segment k at m·segments+k.
	segments     int
	satisfaction []float64
	remembered   []float64
	notWon       []float64
	customers    []int64
	// endCustomers are each segment's customers at End, which differ from
	// the last minute's end's when a renewal resolved since.
	endCustomers []int64
	// Per minute: the cash, the customers' whole state's hash, the
	// accounts' outcomes (with contract segments only), and each segment's
	// tickets then the mentions (with delayed_signals only, segments+1 per
	// minute).
	cash     []money.Amount
	state    [][sha256.Size]byte
	accounts []string
	heard    []int64
}

// SegmentRun is a segment's figures in a run.
type SegmentRun struct {
	ActiveMinutes     int64
	LowestActiveApdex float64
	Traffic           bool
	MeanResponseTime  float64

	weighted, arrivals float64
}

// SettleLevel is segment k's mean satisfaction over the minute ends of the
// run's last seven days, or of the whole run when shorter (MS §8.2).
func (r *Run) SettleLevel(k int) float64 { return r.settle(r.satisfaction, k) }

// RememberedSettleLevel is the settle level of segment k's remembered
// satisfaction R (MS v0.3 §12); the stock's for v0.1's models.
func (r *Run) RememberedSettleLevel(k int) float64 { return r.settle(r.remembered, k) }

func (r *Run) settle(series []float64, k int) float64 {
	from := r.End - 7*calendar.SecondsPerDay
	var sum float64
	var n int
	for m := 1; m*r.segments < len(series); m++ {
		if int64(m)*ticksPerMinute > from {
			sum += series[m*r.segments+k]
			n++
		}
	}
	if n == 0 {
		return series[len(series)-r.segments+k]
	}
	return sum / float64(n)
}

// reads are a run's observables, resolved once.
type reads struct {
	cash                    int
	satisfaction, customers []int
	remembered, notWon      []int
	tickets                 []int // none without delayed_signals
	social                  int
	cpu                     int // −1 without a server's cpu
	apdex, arrivals, resp   int
}

// @spec-link [[api_game_reads]]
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
		r.remembered = append(r.remembered, look(sg.ID+obsRemembered))
		r.notWon = append(r.notWon, look(sg.ID+obsNotWon))
		if v.delayedSignals {
			r.tickets = append(r.tickets, look(sg.ID+obsTickets))
		}
	}
	if v.delayedSignals {
		r.social = look(obsSocial)
	}
	// The journey's figures exist for one segment with one journey only;
	// the per-segment figures cover every shape.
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

// accountsSignature writes every contract account's outcome, which differs
// between two runs when an account does.
// @spec-link [[rule_felt_on_whole_customer_state]]
func accountsSignature(g game) string {
	var b strings.Builder
	for _, a := range g.AccountOutcomes() {
		b.WriteString(a.Outcome)
		b.WriteByte('/')
		b.WriteString(a.Cause)
		b.WriteByte(';')
	}
	return b.String()
}

// sample is a run's customers at a minute's end: what the ablation compares.
type sample struct {
	state    [sha256.Size]byte
	accounts string
}

// @spec-link [[rule_felt_on_whole_customer_state]]
func (v *validator) sample(g game) sample {
	var s sample
	s.state = g.CustomerStateHash()
	if v.contract {
		s.accounts = accountsSignature(g)
	}
	return s
}

// record runs the scenario as opt builds it to its end, and records the
// run's series and what w asks for. A run that cannot be built, or whose
// Step fails, or that panics, is the finding engine_error at stage.
// @spec-link [[module_validate]]
func (v *validator) record(stage int, name string, opt sim.Options, w watchKind) (run *Run, found *scenario.Finding) {
	fail := func(err error) (*Run, *scenario.Finding) {
		f := engineError(stage, name, err)
		return nil, &f
	}
	defer func() {
		if p := recover(); p != nil {
			run, found = fail(panicError(p))
		}
	}()
	g, err := newGame(v.s, v.set, opt)
	if err != nil {
		return fail(err)
	}
	rd, err := v.resolve(g)
	if err != nil {
		return fail(err)
	}
	n := len(rd.satisfaction)
	r := &Run{segments: n, ServerCPUMax: -1, LowestActiveApdex: math.Inf(1), Segments: make([]SegmentRun, n), Journey: rd.apdex >= 0}
	for _, f := range g.ServiceFees() {
		r.StartFees += f.Amount
	}
	for k := range r.Segments {
		r.Segments[k].LowestActiveApdex = math.Inf(1)
	}
	if v.inactive {
		r.ActiveEver = make([]bool, n)
	}
	mw, err := newMapWatch(v.set, v.s, g)
	if err != nil {
		return fail(err)
	}
	if mw != nil {
		r.Map = mw.m
	}
	var weighted, arrivals float64
	h := hooks{stop: g.EndTick()}
	h.minute = func(t int64) {
		cash := money.Amount(g.OmniscientValue(rd.cash).Int)
		if t == 0 || cash < r.LowestBalance {
			r.LowestBalance, r.LowestBalanceTick = cash, t
		}
		if r.ActiveEver != nil {
			for k, sg := range g.Segments() {
				r.ActiveEver[k] = r.ActiveEver[k] || sg.Active
			}
		}
		if t%ticksPerMinute != 0 {
			return
		}
		if mw != nil {
			mw.minute(g)
		}
		r.cash = append(r.cash, cash)
		for k := range n {
			r.satisfaction = append(r.satisfaction, g.OmniscientValue(rd.satisfaction[k]).Float)
			r.remembered = append(r.remembered, g.OmniscientValue(rd.remembered[k]).Float)
			r.notWon = append(r.notWon, g.OmniscientValue(rd.notWon[k]).Float)
			r.customers = append(r.customers, g.OmniscientValue(rd.customers[k]).Int)
		}
		s := v.sample(g)
		r.state = append(r.state, s.state)
		if v.contract {
			r.accounts = append(r.accounts, s.accounts)
		}
		if v.delayedSignals {
			for _, i := range rd.tickets {
				r.heard = append(r.heard, g.OmniscientValue(i).Int)
			}
			r.heard = append(r.heard, g.OmniscientValue(rd.social).Int)
		}
		if t == 0 {
			return
		}
		switch w {
		case watchIdle:
			if rd.cpu >= 0 {
				if c := g.OmniscientValue(rd.cpu); c.Data && c.Int > r.ServerCPUMax {
					r.ServerCPUMax = c.Int
				}
			}
		case watchHealthy:
			for k := range r.Segments {
				if a, ok := g.SegmentMinuteApdex(k); ok {
					sr := &r.Segments[k]
					sr.ActiveMinutes++
					sr.LowestActiveApdex = min(sr.LowestActiveApdex, a)
				}
			}
			if rd.apdex < 0 {
				break
			}
			if a := g.OmniscientValue(rd.apdex); a.Data {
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
		r.Loads = newLoadWatch(len(v.s.Architecture.Boxes), len(v.s.CallTrees()))
		h.tick = func() {
			r.Loads.tick(g)
			for k := range r.Segments {
				sr := &r.Segments[k]
				wt, a := g.SegmentTickResponse(k)
				sr.weighted += wt
				sr.arrivals += a
			}
			if rd.arrivals < 0 {
				return
			}
			a, rt := g.OmniscientValue(rd.arrivals), g.OmniscientValue(rd.resp)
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
	for k := range r.Segments {
		sr := &r.Segments[k]
		if sr.arrivals > 0 {
			sr.Traffic, sr.MeanResponseTime = true, sr.weighted/sr.arrivals
		}
		if sr.ActiveMinutes == 0 {
			sr.LowestActiveApdex = 0
		}
	}
	res, ok := g.Result()
	if !ok {
		return fail(fmt.Errorf("the run stopped at tick %d without a result", g.Tick()))
	}
	r.Result, r.Events, r.End, r.Hash = res, g.Events(), g.Tick(), g.Hash()
	r.endCustomers = make([]int64, n)
	for k := range n {
		r.endCustomers[k] = g.OmniscientValue(rd.customers[k]).Int
	}
	r.Renewals = g.RenewalDraws()
	r.PushWon = make([]int64, len(v.s.Events))
	for i := range v.s.Events {
		r.PushWon[i] = g.PushWon(i)
	}
	r.Failures = g.DrawnFailures()
	r.Durability = durabilityFigures(g, v.s, res)
	return r, nil
}

// Measured is an event's measured effect on customers (MS §12.2).
type Measured int

// The measures, as the report writes them.
const (
	Unnoticed  Measured = iota // the customers' whole state bit for bit, and cash, equal at every minute
	Felt                       // remembered satisfaction 0.01 apart, customers, not won, an account or cash apart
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

// EventResult is one event's ablation, against the idle run, and for an
// offer its accept run.
type EventResult struct {
	Measured Measured
	// MaxSatisfactionDifference is the largest remembered satisfaction
	// difference at a minute's end, over every segment.
	MaxSatisfactionDifference float64
	// CustomersLost is the ablation run's customers minus the idle run's,
	// at the earlier of their ends.
	CustomersLost int64
	// Heard reports whether the event changed some segment's tickets or
	// the mentions at some minute (with delayed_signals only).
	Heard bool
	// Accept is the accept run of an event declared offered that opened
	// in the idle run; nil otherwise.
	Accept *Run
}

// ablations is stage 6: per event, the idle run without it, compared with
// the idle run against the event's expect, and per offer that opened its
// accept run; the runs in parallel.
// @spec-link [[module_validate]]
// @spec-link [[specification_accept_run_entry_point]]
func (v *validator) ablations(idle *Run) ([]EventResult, scenario.Findings) {
	n := len(v.s.Events)
	out := make([]EventResult, n)
	ablErr := make([]error, n)
	accept := make([]*Run, n)
	acceptF := make([]*scenario.Finding, n)
	var jobs []func()
	for i := range v.s.Events {
		if v.s.Events[i].Kind == kindCatalogueChange {
			// it changes the shop, never what customers feel: judged only to
			// fire (rule_event_declares_felt_or_unnoticed)
			out[i] = EventResult{Measured: Unnoticed}
			continue
		}
		jobs = append(jobs, func() {
			defer catchRun(&ablErr[i])
			out[i], ablErr[i] = v.ablate(idle, i)
		})
		if v.s.Events[i].Expect == expectOffered && idle.Events[i].Outcome != sim.EventNotFired {
			jobs = append(jobs, func() {
				accept[i], acceptF[i] = v.record(StageFelt, runAccept, sim.Options{Accept: []int{i}}, watchIdle)
				if acceptF[i] != nil {
					acceptF[i].Path = fmt.Sprintf("events[%d]", i)
				}
			})
		}
	}
	parallel(jobs)
	for i := range out {
		out[i].Accept = accept[i]
	}

	var fs scenario.Findings
	for i, e := range v.s.Events {
		path := fmt.Sprintf("events[%d]", i)
		if ablErr[i] != nil {
			fs = append(fs, engineError(StageFelt, "ablation of "+e.ID, ablErr[i]))
			continue
		}
		if acceptF[i] != nil {
			fs = append(fs, *acceptF[i])
		}
		res := out[i]
		status := idle.Events[i]
		if e.Timing.Kind == scenario.TimingWhen && status.Outcome == sim.EventNotFired {
			// not fired in the idle run: nothing to measure; its expect is
			// checked on the author path (rule_validator_events_fire_by_timing)
			continue
		}
		at := v.when(status.Tick)
		switch {
		case e.Expect == expectOffered:
			// judged by its accept run, not by its measure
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
// their ends, on each segment's whole customer state
// (rule_felt_on_whole_customer_state), then compares both runs' customers
// at the earlier end, at that same tick: an account lost at a renewal moves
// the customers off a minute's end.
// @spec-link [[rule_felt_or_unnoticed_by_ablation]]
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
	stateEqual, custEqual, cashEqual, accountsEqual, heardEqual := true, true, true, true, true
	notWonFelt := false
	last := make([]int64, n)
	h := hooks{stop: idle.End, minute: func(t int64) {
		for k := range n {
			last[k] = g.OmniscientValue(rd.customers[k]).Int
		}
		if t%ticksPerMinute != 0 {
			return
		}
		m := int(t / ticksPerMinute)
		for k := range n {
			r, ref := g.OmniscientValue(rd.remembered[k]).Float, idle.remembered[m*n+k]
			if math.Float64bits(r) != math.Float64bits(ref) {
				maxDiff = max(maxDiff, math.Abs(r-ref))
			}
			if last[k] != idle.customers[m*n+k] {
				custEqual = false
			}
			if math.Abs(g.OmniscientValue(rd.notWon[k]).Float-idle.notWon[m*n+k]) >= notWonDelta {
				notWonFelt = true
			}
		}
		s := v.sample(g)
		if s.state != idle.state[m] {
			stateEqual = false
		}
		if v.contract && s.accounts != idle.accounts[m] {
			accountsEqual = false
		}
		if v.delayedSignals {
			for k, x := range rd.tickets {
				if g.OmniscientValue(x).Int != idle.heard[m*(n+1)+k] {
					heardEqual = false
				}
			}
			if g.OmniscientValue(rd.social).Int != idle.heard[m*(n+1)+n] {
				heardEqual = false
			}
		}
		if money.Amount(g.OmniscientValue(rd.cash).Int) != idle.cash[m] {
			cashEqual = false
		}
	}}
	if err := play(g, h); err != nil {
		return EventResult{}, err
	}
	ref, err := v.idleCustomersAt(idle, g.Tick())
	if err != nil {
		return EventResult{}, err
	}
	var lost int64
	for k := range n {
		if last[k] != ref[k] {
			custEqual = false
		}
		lost += last[k] - ref[k]
	}
	res := EventResult{MaxSatisfactionDifference: maxDiff, CustomersLost: lost, Heard: !heardEqual}
	switch {
	case maxDiff >= feltSatisfactionDelta || !custEqual || notWonFelt || !accountsEqual || !cashEqual:
		res.Measured = Felt
	case stateEqual:
		res.Measured = Unnoticed
	default:
		res.Measured = BarelyFelt
	}
	return res, nil
}

// idleCustomersAt is each segment's customers in the idle run at tick t, t
// at most its end: recorded at its end and at every minute's end, and
// otherwise (an ablation run ending first, off a minute's end) read from
// the idle run replayed to t.
func (v *validator) idleCustomersAt(idle *Run, t int64) ([]int64, error) {
	n := idle.segments
	switch {
	case t == idle.End:
		return idle.endCustomers, nil
	case t%ticksPerMinute == 0:
		m := int(t / ticksPerMinute)
		return idle.customers[m*n : (m+1)*n], nil
	}
	g, err := newGame(v.s, v.set, sim.Options{})
	if err != nil {
		return nil, err
	}
	rd, err := v.resolve(g)
	if err != nil {
		return nil, err
	}
	if err := play(g, hooks{stop: t, minute: func(int64) {}}); err != nil {
		return nil, err
	}
	if g.Tick() != t {
		return nil, fmt.Errorf("the idle run replayed ended at tick %d, before tick %d", g.Tick(), t)
	}
	out := make([]int64, n)
	for k := range n {
		out[k] = g.OmniscientValue(rd.customers[k]).Int
	}
	return out, nil
}

// scenarioShape is what the runs record beyond v0.1's series, read from
// the scenario once.
func (v *validator) scenarioShape() {
	for _, g := range v.s.Customers.Segments {
		if !g.Active {
			v.inactive = true
		}
		if g.Kind == customers.KindContract {
			v.contract = true
		}
		for _, t := range g.Traits {
			if t.Trait == registry.TraitSignals && t.Model == customers.ModelDelayedSignals {
				v.delayedSignals = true
			}
		}
	}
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
