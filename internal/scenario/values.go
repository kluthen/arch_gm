package scenario

// @spec-link [[req_scenario_values]]
// @spec-link [[rule_scenario_format_version]]
// @spec-link [[rule_real_utc_calendar]]

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// FormatName is the format every scenario file names first (MS §10.2).
const FormatName = "archgm/scenario"

// Versions are the format versions this engine reads, oldest first.
var Versions = []int64{1}

// ReservedNames are the identifiers no id may take: they are observable
// names, the journey's among them (MS §10.3).
var ReservedNames = []string{"cash", "customers", "journey", "mrr", "social", "time", "unbilled"}

// MaxSeed is the largest scenario seed, 2^53 − 1: every seed is exact in
// JSON (MS §6.4).
const MaxSeed = 1<<53 - 1

// MaxSpan is the longest a scenario may run, from start to end: 366 days
// (MS §12.1).
const MaxSpan = 366 * 24 * time.Hour

// currencySyntax is an ISO 4217 code's form; which codes are accepted is
// stage 3's check (MS §9.1).
var currencySyntax = regexp.MustCompile(`^[A-Z]{3}$`)

// nameSyntax is a registry entry's name: a kind, a model, a timing.
var nameSyntax = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// The typed fields of the format's own structure, declared as registry
// parameters so that the decoder checks them and the schema describes them
// from one declaration. The ranges are MS §9.1's and §11.1's.
var (
	pID        = registry.Param{Name: "id", Type: registry.Identifier, Required: true, Doc: "The id, unique in its block; boxes and segments share one namespace."}
	pRef       = registry.Param{Name: "ref", Type: registry.Identifier, Required: true, Doc: "The id of what it refers to."}
	pSeed      = registry.Param{Name: "seed", Type: registry.Integer, Min: "0", Max: strconv.Itoa(MaxSeed), Required: true, Doc: "The seed every random draw derives from."}
	pStart     = registry.Param{Name: "start", Type: registry.Instant, Required: true, Doc: "The first instant of the game, on a whole minute."}
	pEnd       = registry.Param{Name: "end", Type: registry.Instant, Required: true, Doc: "The instant the game ends (exclusive), on a whole minute."}
	pVCPU      = registry.Param{Name: "vcpu", Type: registry.Integer, Min: "1", Max: "64", Required: true, Unit: "vCPU", Doc: "Virtual CPUs."}
	pRAM       = registry.Param{Name: "ram_mb", Type: registry.Integer, Min: "256", Max: "1048576", Required: true, Unit: "MB", Doc: "Memory, in MB."}
	pDisk      = registry.Param{Name: "disk_gb", Type: registry.Integer, Min: "1", Max: "65536", Required: true, Unit: "GB", Doc: "Disk, in GB: shown and priced only."}
	pSizePPM   = registry.Param{Name: "price_per_month", Type: registry.Money, Min: "0", Max: "1000000", Required: true, Doc: "The size's monthly price."}
	pCash      = registry.Param{Name: "starting_cash", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true, Doc: "The cash at the start."}
	pOverdraft = registry.Param{Name: "overdraft", Type: registry.Money, Min: "0", Max: "1000000000", Default: "0.00", Doc: "How far below zero the balance may go before bankruptcy."}
	pAmount    = registry.Param{Name: "amount", Type: registry.Money, Min: "-1000000000", Max: "1000000000", Required: true, Doc: "The monthly amount."}
	pDue       = registry.Param{Name: "due", Type: registry.Enum, Values: []string{DueFirstOfMonth, DueLastWorkingDay}, Default: DueFirstOfMonth, Doc: "When the expense is paid: first_of_month, on each 1st for the month starting; last_working_day, on the month's last Monday to Friday (UTC, no public holidays), for the month (payroll)."}
	pInstant   = registry.Param{Name: "instant", Type: registry.Instant, Required: true, Doc: "An instant within the game."}
	pDelay     = registry.Param{Name: TimingDelay, Type: registry.Duration, Unit: "s", Min: "0s", Max: "30d", Default: "0s", Doc: "With when only: how long after the condition has held for its for the event fires."}
	pIOPS      = registry.Param{Name: "iops", Type: registry.Integer, Min: "1", Max: "1000000", Unit: "operations per second", Doc: "Disk I/O operations per second; absent, 3000 for a server or database size (a cloud volume's baseline), 5500 for object storage."}
	pMBs       = registry.Param{Name: "mb_s", Type: registry.Integer, Min: "1", Max: "100000", Unit: "MB/s", Doc: "Disk throughput, in MB per second; absent, 125 for a server or database size, 1000 for object storage."}
	pPriceGB   = registry.Param{Name: "price_gb_month", Type: registry.Money, Min: "0", Max: "1000", Doc: "An object storage size's price per GB-month, on the month's mean stored size; required there, refused on another size."}
	pLabel     = registry.Param{Name: "label", Type: registry.Text, Required: true, Doc: "Its name, shown on the map."}
	pDataGB    = registry.Param{Name: "gb", Type: registry.Decimal, Min: "0", Max: "1048576", Required: true, Unit: "GB", Doc: "The data's size at the start, in GB."}
	pSteps     = registry.Param{Name: "steps", Type: registry.List, MinItems: 1, Required: true, Fields: registry.StepFields(), Doc: "The workload's call tree: a flat list, each step called by the one before it or by the one its from names."}
)

// The workload drivers (MS v0.5 §10): each its parameters, the arrivals at
// its tree's first step.
const (
	DriverScheduled         = "scheduled"
	DriverPerActiveCustomer = "per_active_customer"
	DriverSteady            = "steady"
)

// WorkloadDrivers are the drivers' parameter specifications, by kind.
//
// @spec-link [[rule_workload_drivers]]
var WorkloadDrivers = map[string]registry.Spec{
	DriverScheduled: {
		{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "100000", Required: true,
			Doc: "Arrivals per second while a run lasts."},
		{Name: "every", Type: registry.Duration, Unit: "s", Min: "1h", Max: "30d", Required: true,
			Doc: "The time from one run's start to the next."},
		{Name: "at", Type: registry.Instant, Required: true,
			Doc: "A run's start (UTC), from which the runs repeat every every."},
		{Name: "runs_for", Type: registry.Duration, Unit: "s", Min: "1m", Max: "30d", Required: true,
			Doc: "How long each run lasts."},
	},
	DriverPerActiveCustomer: {
		{Name: "segments", Type: registry.List, MinItems: 1, Required: true, Elem: &registry.Param{Type: registry.Identifier},
			Doc: "The segments whose active customers (users, for a contract segment) make the work."},
		{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "1000", Required: true,
			Doc: "Arrivals per second per active customer."},
	},
	DriverSteady: {
		{Name: "rate", Type: registry.Decimal, Unit: "requests per second", Min: "0", Max: "100000", Required: true,
			Doc: "Arrivals per second, or at full activity when it follows a segment."},
		{Name: "follows", Type: registry.Identifier,
			Doc: "A segment whose activity the rate follows; absent, the rate is constant."},
	},
}

// driverNames are the drivers' kinds, sorted.
func driverNames() []string { return slices.Sorted(maps.Keys(WorkloadDrivers)) }

// ReputationSpec is the block customers.reputation (MS v0.3 §7.4): the
// company's reputation at the start, what each social spike takes off it,
// and how fast it recovers towards its start.
var ReputationSpec = registry.Spec{
	{Name: "initial", Type: registry.Decimal, Min: "0", Max: "1", Default: "1",
		Doc: "The company's reputation at the start, from 0 to 1: it scales the acquisition of every bass segment."},
	{Name: "spike_damage", Type: registry.Decimal, Min: "0", Max: "1", Default: "0.1",
		Doc: "What each social spike takes off the reputation, floored at 0."},
	{Name: "recovery_half_life", Type: registry.Duration, Unit: "s", Min: "1d", Max: "365d", Default: "30d",
		Doc: "How fast the reputation recovers towards its initial value, in calendar time: the gap halves every recovery_half_life."},
}

// ReputationDefaults is the block customers.reputation of a scenario that
// has none: every default.
func ReputationDefaults() registry.Block {
	b, errs := ReputationSpec.Check(registry.Raw{Kind: registry.RawBlock, Fields: map[string]registry.Raw{}})
	if len(errs) > 0 {
		panic(fmt.Sprintf("scenario: the reputation's defaults do not check: %v", errs[0]))
	}
	return b
}

// expectParam is an event's expect field: one of the values some event
// kind accepts, in the kinds' registration order; stage 3 checks it
// against the event's own kind (specification_event_target_kind).
func expectParam(reg *registry.Set) registry.Param {
	values := []string{}
	for _, e := range reg.EventKinds.Entries() {
		if e.Impl == nil {
			continue
		}
		for _, v := range e.Impl.Expects() {
			if !slices.Contains(values, v) {
				values = append(values, v)
			}
		}
	}
	return registry.Param{Name: "expect", Type: registry.Enum, Values: values, Required: true,
		Doc: "What the game master expects of the event, among the values its kind accepts (felt or unnoticed for a crash); the validator checks it."}

}

// The canonical texts (specification_scenario_canonical_json).

const instantLayout = "2006-01-02T15:04:05Z"

// canonicalInstant writes an instant in RFC 3339, UTC, whole seconds.
func canonicalInstant(t time.Time) string { return t.UTC().Format(instantLayout) }

// canonicalDecimal writes a decimal as the shortest text without exponent
// that reads back to the same float64.
func canonicalDecimal(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// canonicalMoney writes an amount exactly, with at least two decimals and no
// trailing zero beyond them: 49.00, 0.0125, -3.50.
func canonicalMoney(a money.Amount) string {
	m := uint64(a)
	sign := ""
	if a < 0 {
		sign, m = "-", -uint64(a)
	}
	frac := fmt.Sprintf("%06d", m%money.MicrosPerUnit)
	frac = strings.TrimRight(frac, "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return fmt.Sprintf("%s%d.%s", sign, m/money.MicrosPerUnit, frac)
}

// canonicalDuration writes a duration as its d, h, m, s and ms parts,
// largest first, zero parts left out: 1m30s, 1d2h, 250ms; 0s for zero.
func canonicalDuration(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	var b strings.Builder
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}, {"ms", time.Millisecond}} {
		if n := d / u.size; n > 0 {
			fmt.Fprintf(&b, "%d%s", n, u.name)
			d -= n * u.size
		}
	}
	return b.String()
}
