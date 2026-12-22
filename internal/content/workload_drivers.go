package content

// @spec-link [[rule_workloads_beyond_customers]]
// @spec-link [[specification_scenario_workloads]]
// @spec-link [[module_content]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// workloadDriverEntries are v0.5's workload drivers, in MS v0.5 §10's
// order: when and how much of a workload arrives at its tree's first step.
func workloadDriverEntries() []registry.Entry[registry.WorkloadDriver] {
	return []registry.Entry[registry.WorkloadDriver]{scheduledEntry(), perActiveCustomerEntry(), steadyDriverEntry()}
}

// scheduled is the driver `scheduled`: a batch that runs at its rate for
// runs_for, every every, from at.
type scheduled struct{}

func (scheduled) Arrivals(p registry.Block) registry.ArrivalRate {
	return scheduledRate{
		rate:    value(p, "rate", registry.Decimal).Decimal,
		at:      value(p, "at", registry.Instant).Instant.Unix(),
		every:   int64(value(p, "every", registry.Duration).Duration / time.Second),
		runsFor: int64(value(p, "runs_for", registry.Duration).Duration / time.Second),
	}
}

// scheduledRate is a scheduled workload: whether it runs follows from the
// clock alone, so it keeps no state.
type scheduledRate struct {
	rate               float64
	at, every, runsFor int64 // Unix seconds, seconds, seconds
}

// @spec-link [[rule_workload_drivers]]
func (s scheduledRate) At(now time.Time, _ registry.SegmentReads) float64 {
	since := now.Unix() - s.at
	if since < 0 || since%s.every >= s.runsFor {
		return 0
	}
	return s.rate
}

func scheduledEntry() registry.Entry[registry.WorkloadDriver] {
	return registry.Entry[registry.WorkloadDriver]{
		Name: registry.DriverScheduled,
		Params: registry.Spec{
			{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "100000", Required: true,
				Doc: "Arrivals per second while a run lasts."},
			{Name: "every", Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Required: true,
				Doc: "The time from one run's start to the next."},
			{Name: "at", Type: registry.Instant, Required: true,
				Doc: "A run's start (UTC), from which the runs repeat every every."},
			{Name: "runs_for", Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Required: true,
				Doc: "How long each run lasts."},
		},
		Impl: scheduled{},
		Doc: registry.Doc{
			Summary: "A batch job: it arrives at a steady rate while each run lasts, runs repeating from a start instant.",
			Teaches: "A nightly batch shares the boxes with the customers: in its window their queries wait behind it, " +
				"and outside it nothing shows.",
			WhenToUse: "Internal batches and syncs the company runs on a timetable: a nightly report, an hourly export, a weekly reindex.",
			TypicalValues: "every 1d, at 02:00 UTC, runs_for 2h, rate a few tens of requests per second for a database batch; " +
				"every 1h, runs_for 5m for a frequent sync.",
			PlayerSees: "Nothing of the workload itself: its boxes' load in the window. Its rate and success are in the omniscient view.",
		},
	}
}

// perActiveCustomer is the driver `per_active_customer`: work made by the
// segments' active customers.
type perActiveCustomer struct{}

func (perActiveCustomer) Arrivals(p registry.Block) registry.ArrivalRate {
	r := perActiveRate{rate: value(p, "rate", registry.Decimal).Decimal}
	for _, s := range value(p, "segments", registry.List).Items {
		r.segments = append(r.segments, s.Text)
	}
	return r
}

// perActiveRate is Σ_s N_s · A_s(t) · rate, over its segments in list
// order.
type perActiveRate struct {
	segments []string
	rate     float64
}

// @spec-link [[rule_workload_drivers]]
func (r perActiveRate) At(_ time.Time, c registry.SegmentReads) float64 {
	n := 0.0
	for _, s := range r.segments {
		n += c.ActiveCustomers(s)
	}
	return n * r.rate
}

func perActiveCustomerEntry() registry.Entry[registry.WorkloadDriver] {
	return registry.Entry[registry.WorkloadDriver]{
		Name: registry.DriverPerActiveCustomer,
		Params: registry.Spec{
			{Name: "segments", Type: registry.List, MinItems: 1, Required: true, Elem: &registry.Param{Type: registry.Identifier},
				Doc: "The segments whose active customers (users, for a contract segment) make the work."},
			{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "1000", Required: true,
				Doc: "Arrivals per second per active customer."},
		},
		Impl: perActiveCustomer{},
		Doc: registry.Doc{
			Summary: "Work the customers make without waiting for it: per active customer of the named segments, a rate of arrivals.",
			Teaches: "Background work grows with the business: more customers, or a busier hour, load the boxes behind the scenes too.",
			WhenToUse: "Work that follows the customers' use but is not their journey: notifications to send, " +
				"search indexing, usage metering.",
			TypicalValues: "rate 0.01 to 0.1 requests per second per active customer.",
			PlayerSees:    "Nothing of the workload itself: its boxes' load. Its rate and success are in the omniscient view.",
		},
	}
}

// steadyDriver is the driver `steady`: a constant rate, or one following a
// segment's activity.
type steadyDriver struct{}

func (steadyDriver) Arrivals(p registry.Block) registry.ArrivalRate {
	r := steadyArrivals{rate: value(p, "rate", registry.Decimal).Decimal}
	if f, ok := p["follows"]; ok {
		r.follows = f.Text
	}
	return r
}

// steadyArrivals is rate, times the activity of the segment it follows
// when it follows one.
type steadyArrivals struct {
	rate    float64
	follows string // empty: constant
}

// @spec-link [[rule_workload_drivers]]
func (r steadyArrivals) At(_ time.Time, c registry.SegmentReads) float64 {
	if r.follows == "" {
		return r.rate
	}
	return r.rate * c.Activity(r.follows)
}

func steadyDriverEntry() registry.Entry[registry.WorkloadDriver] {
	return registry.Entry[registry.WorkloadDriver]{
		Name: registry.DriverSteady,
		Params: registry.Spec{
			{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "100000", Required: true,
				Doc: "Arrivals per second, or at full activity when it follows a segment."},
			{Name: "follows", Type: registry.Identifier,
				Doc: "A segment whose activity the rate follows; absent, the rate is constant."},
		},
		Impl: steadyDriver{},
		Doc: registry.Doc{
			Summary: "Traffic at a constant rate, or at a rate following a segment's activity through the day and week.",
			Teaches: "Someone else's traffic shares your capacity: a partner's webhooks or a steady sync take " +
				"their part of a box whatever the customers do.",
			WhenToUse: "A third party's inbound events (with the workload's source), or constant internal traffic: " +
				"health checks, a replication stream.",
			TypicalValues: "rate 1 to 50 requests per second; follows the segment whose business drives the partner's events, if any.",
			PlayerSees: "Nothing of the workload itself: its boxes' load. Its rate and success, and a third party's lost events, " +
				"are in the omniscient view.",
		},
	}
}
