package content

import (
	"slices"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// segmentsAt is a stand-in for the game's segments: each segment's
// activity and active customers by id, 0 for any other.
type segmentsAt struct {
	activity, active map[string]float64
}

func (s segmentsAt) Activity(id string) float64        { return s.activity[id] }
func (s segmentsAt) ActiveCustomers(id string) float64 { return s.active[id] }

// driver builds a driver's arrival rate from its parameters, checked as the
// scenario loader checks them.
func driver(t *testing.T, name string, fields map[string]registry.Raw) registry.ArrivalRate {
	t.Helper()
	e, err := set(t).WorkloadDrivers.Lookup(name)
	if err != nil {
		t.Fatal(err)
	}
	p, errs := e.Params.Check(registry.Raw{Kind: registry.RawBlock, Fields: fields})
	if len(errs) > 0 {
		t.Fatalf("%s: %v", name, errs)
	}
	return e.Impl.Arrivals(p)
}

// The three drivers are registry entries, in MS v0.5 §10's order, each
// with its parameters.
//
// @test-link [[rule_workload_drivers]]
// @test-link [[specification_scenario_workloads]]
func TestWorkloadDriverEntries(t *testing.T) {
	r := set(t).WorkloadDrivers
	if got, want := registered(r), []string{registry.DriverScheduled, registry.DriverPerActiveCustomer, registry.DriverSteady}; !slices.Equal(got, want) {
		t.Fatalf("drivers %v, want %v", got, want)
	}
	for name, want := range map[string][]string{
		registry.DriverScheduled:         {"rate", "every", "at", "runs_for"},
		registry.DriverPerActiveCustomer: {"segments", "rate"},
		registry.DriverSteady:            {"rate", "follows"},
	} {
		e, _ := r.Lookup(name)
		var got []string
		for _, p := range e.Params {
			got = append(got, p.Name)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: parameters %v, want %v", name, got, want)
		}
	}
}

// A scheduled workload runs at its rate from at, every every, for
// runs_for, and not before at or between its runs.
//
// @test-link [[rule_workload_drivers]]
func TestScheduledDriver(t *testing.T) {
	d := driver(t, registry.DriverScheduled, map[string]registry.Raw{
		"rate": num("40"), "every": str("1d"), "at": str("2027-01-01T02:00:00Z"), "runs_for": str("2h"),
	})
	for _, c := range []struct {
		at   string
		want float64
	}{
		{"2027-01-01T01:59:59Z", 0},
		{"2027-01-01T02:00:00Z", 40},
		{"2027-01-01T03:59:59Z", 40},
		{"2027-01-01T04:00:00Z", 0},
		{"2027-01-02T01:59:59Z", 0},
		{"2027-01-02T02:00:00Z", 40},
		{"2027-01-31T03:30:00Z", 40},
		{"2026-12-31T02:30:00Z", 0},
	} {
		at, _ := time.Parse(time.RFC3339, c.at)
		if got := d.At(at, segmentsAt{}); got != c.want {
			t.Errorf("at %s: %v, want %v", c.at, got, c.want)
		}
	}
}

// per_active_customer sums its segments' active customers, in its list's
// order, times its rate; steady is its rate, or its rate times the
// activity of the segment it follows.
//
// @test-link [[rule_workload_drivers]]
func TestCustomerDrivers(t *testing.T) {
	segs := segmentsAt{
		activity: map[string]float64{"shops": 0.5, "firms": 0.25},
		active:   map[string]float64{"shops": 60, "firms": 8},
	}
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	per := driver(t, registry.DriverPerActiveCustomer, map[string]registry.Raw{
		"segments": {Kind: registry.RawList, Items: []registry.Raw{str("shops"), str("firms"), str("idle")}},
		"rate":     num("0.5"),
	})
	if got := per.At(now, segs); got != 34 {
		t.Errorf("per_active_customer: %v, want (60 + 8 + 0) · 0.5 = 34", got)
	}
	steady := driver(t, registry.DriverSteady, map[string]registry.Raw{"rate": num("12")})
	if got := steady.At(now, segs); got != 12 {
		t.Errorf("steady: %v, want 12", got)
	}
	follows := driver(t, registry.DriverSteady, map[string]registry.Raw{"rate": num("12"), "follows": str("shops")})
	if got := follows.At(now, segs); got != 6 {
		t.Errorf("steady following shops: %v, want 12 · 0.5 = 6", got)
	}
}
