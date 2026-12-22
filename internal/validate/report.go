package validate

// @spec-link [[module_validate]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
	"github.com/kluthen/arch_gm/internal/version"
)

// The report format.
const (
	ReportFormat  = "archgm/validation-report"
	ReportVersion = 1
	// ReportFile is the report's name beside its folder's scenario.yaml.
	ReportFile = "validation.json"
)

// Report is the validator's verdict and what it measured
// (entity_validation_report). Its fields' order is the JSON's key order.
// @spec-link [[entity_validation_report]]
type Report struct {
	Format   string          `json:"format"`
	Version  int             `json:"version"`
	Engine   string          `json:"engine"`
	Scenario *ReportScenario `json:"scenario"`
	Valid    bool            `json:"valid"`
	Stage    int             `json:"stage"`
	Findings []ReportFinding `json:"findings"`
	// Idle, RunwayMonths, Healthy and Events are null unless the scenario
	// is valid; Events is then [] for a scenario without events.
	Idle         *IdleSummary    `json:"idle"`
	RunwayMonths *float64        `json:"runway_months"`
	Healthy      *HealthySummary `json:"healthy"`
	Events       []ReportEvent   `json:"events"`
	// Renewals are every contract renewal decided in the healthy or the
	// idle run; absent without one (MS v0.3 §12).
	Renewals []ReportRenewal `json:"renewals,omitempty"`
	// Hardware is the idle run's drawn failures, for a scenario with a
	// hardware block; absent without one (MS v0.4 §14).
	Hardware *ReportHardware `json:"hardware,omitempty"`
	// Loads are, at each box several sources call, each one's shares of
	// its calls and resources in the healthy run; absent without such a
	// box (MS v0.5 §11.6).
	Loads    []ReportLoad `json:"loads,omitempty"`
	Warnings []Warning    `json:"warnings"`
}

// ReportScenario is the scenario validated, once stages 1 to 3 passed.
type ReportScenario struct {
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

// ReportFinding is a finding of the last stage run.
type ReportFinding struct {
	Stage   int    `json:"stage"`
	Code    string `json:"code"`
	Path    string `json:"path"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

// IdleSummary is the idle run's summary. Money is a decimal string with
// the currency's two decimals; instants are RFC 3339 UTC.
type IdleSummary struct {
	Outcome                   string  `json:"outcome"`
	Reason                    string  `json:"reason"`
	End                       string  `json:"end"`
	Cash                      string  `json:"cash"`
	LowestBalance             string  `json:"lowest_balance"`
	LowestBalanceAt           string  `json:"lowest_balance_at"`
	Customers                 int64   `json:"customers"`
	BadServiceCustomerMinutes float64 `json:"bad_service_customer_minutes"`
	// Segments are the same figures per segment, when the report is per
	// segment (Outcome.PerSegment).
	Segments []IdleSegment `json:"segments,omitempty"`
	// Map is the run's figures of the map (MS v0.5 §21.5).
	Map *ReportMap `json:"map,omitempty"`
	// Durability is the run's losses, tier objectives and ended restores
	// (MS v0.5 §15.3, §23).
	Durability *ReportDurability `json:"durability,omitempty"`
}

// IdleSegment is a segment's part of the idle run's summary.
type IdleSegment struct {
	ID                        string  `json:"id"`
	Customers                 int64   `json:"customers"`
	BadServiceCustomerMinutes float64 `json:"bad_service_customer_minutes"`
}

// HealthySummary is the healthy run's summary.
type HealthySummary struct {
	Outcome   string `json:"outcome"`
	Reason    string `json:"reason"`
	Customers int64  `json:"customers"`
	// LowestActiveApdex is null without an active minute, and
	// MeanResponseTime, in seconds, null without traffic.
	LowestActiveApdex *float64 `json:"lowest_active_apdex"`
	MeanResponseTime  *float64 `json:"mean_response_time"`
	SettleLevel       float64  `json:"settle_level"`
	// Segments are the figures per segment, for every shape, when the
	// report is per segment; the top-level Apdex and response time are then
	// null beyond one segment with one journey.
	Segments []HealthySegment `json:"segments,omitempty"`
	// Map is the run's figures of the map (MS v0.5 §21.5).
	Map *ReportMap `json:"map,omitempty"`
}

// HealthySegment is a segment's part of the healthy run's summary.
type HealthySegment struct {
	ID                string   `json:"id"`
	Customers         int64    `json:"customers"`
	LowestActiveApdex *float64 `json:"lowest_active_apdex"`
	MeanResponseTime  *float64 `json:"mean_response_time"`
	// SettleLevel is the settle level of its remembered satisfaction.
	SettleLevel float64 `json:"settle_level"`
}

// ReportAccept is an offer's accept run, beside the idle run.
// @spec-link [[rule_validator_accept_run]]
type ReportAccept struct {
	Outcome   string `json:"outcome"`
	Reason    string `json:"reason"`
	End       string `json:"end"`
	Customers int64  `json:"customers"`
}

// ReportRenewal is a contract account's n-th renewal, in the healthy and
// the idle runs: the value drawn and the probability of renewing, for the
// game master.
type ReportRenewal struct {
	Segment string       `json:"segment"`
	Account string       `json:"account"`
	Renewal int          `json:"renewal"`
	Healthy *RenewalDraw `json:"healthy"`
	Idle    *RenewalDraw `json:"idle"`
}

// RenewalDraw is a renewal as one run decided it.
type RenewalDraw struct {
	Time        string  `json:"time"`
	Drawn       float64 `json:"drawn"`
	Probability float64 `json:"probability"`
	Renewed     bool    `json:"renewed"`
}

// ReportEvent is an event's drawn tick, its fired status in the idle run
// and its felt measurement.
type ReportEvent struct {
	ID                        string  `json:"id"`
	Kind                      string  `json:"kind"`
	Target                    string  `json:"target"`
	Expect                    string  `json:"expect"`
	Windowed                  bool    `json:"windowed"`
	Tick                      int64   `json:"tick"`
	Time                      string  `json:"time"`
	Outcome                   string  `json:"outcome"`
	Measured                  string  `json:"measured"`
	MaxSatisfactionDifference float64 `json:"max_satisfaction_difference"`
	CustomersLost             int64   `json:"customers_lost"`
	// Accept is an offered event's accept run.
	Accept *ReportAccept `json:"accept,omitempty"`
}

// at is tick t of the outcome's scenario as an instant.
func (o *Outcome) at(t int64) string {
	return registry.InstantText(calendar.Instant(o.Scenario.Start, t))
}

// Report is the outcome's report document.
// @spec-link [[rule_validator_report_contents]]
func (o *Outcome) Report() *Report {
	r := &Report{
		Format: ReportFormat, Version: ReportVersion, Engine: version.EngineVersion,
		Valid: o.Valid(), Stage: o.Stage, Findings: []ReportFinding{}, Warnings: o.Warnings(),
	}
	if o.Scenario != nil {
		r.Scenario = &ReportScenario{ID: o.Scenario.ID, SHA256: o.Hash}
	}
	for _, f := range o.Findings {
		r.Findings = append(r.Findings, ReportFinding{Stage: f.Stage, Code: f.Code, Path: f.Path, Line: f.Line, Column: f.Column, Message: f.Message})
	}
	if !r.Valid {
		return r
	}
	idle, healthy := o.Idle, o.Healthy
	r.Idle = &IdleSummary{
		Outcome: idle.Result.Outcome, Reason: idle.Result.Reason, End: registry.InstantText(idle.Result.End),
		Cash: idle.Result.Cash.Display(), LowestBalance: idle.LowestBalance.Display(),
		LowestBalanceAt: o.at(idle.LowestBalanceTick), Customers: customersEnd(idle), Map: idle.Map, Durability: idle.Durability,
	}
	for k, sg := range idle.Result.Omniscient.Segments {
		r.Idle.BadServiceCustomerMinutes += sg.BadServiceCustomerMinutes
		if o.PerSegment {
			r.Idle.Segments = append(r.Idle.Segments, IdleSegment{ID: sg.ID,
				Customers: idle.Result.Segments[k].CustomersEnd, BadServiceCustomerMinutes: sg.BadServiceCustomerMinutes})
		}
	}
	if months, ok := o.RunwayMonths(); ok {
		r.RunwayMonths = &months
	}
	r.Healthy = &HealthySummary{
		Outcome: healthy.Result.Outcome, Reason: healthy.Result.Reason,
		Customers: customersEnd(healthy), SettleLevel: healthy.SettleLevel(0), Map: healthy.Map,
	}
	if healthy.ActiveMinutes > 0 {
		apdex := healthy.LowestActiveApdex
		r.Healthy.LowestActiveApdex = &apdex
	}
	if healthy.Traffic {
		rt := healthy.MeanResponseTime
		r.Healthy.MeanResponseTime = &rt
	}
	for k, sg := range healthy.Segments {
		if !o.PerSegment {
			break
		}
		hs := HealthySegment{ID: healthy.Result.Segments[k].ID, Customers: healthy.Result.Segments[k].CustomersEnd,
			SettleLevel: healthy.RememberedSettleLevel(k)}
		if sg.ActiveMinutes > 0 {
			apdex := sg.LowestActiveApdex
			hs.LowestActiveApdex = &apdex
		}
		if sg.Traffic {
			rt := sg.MeanResponseTime
			hs.MeanResponseTime = &rt
		}
		r.Healthy.Segments = append(r.Healthy.Segments, hs)
	}
	r.Events = []ReportEvent{}
	for i, e := range o.Scenario.Events {
		st, m := idle.Events[i], o.Events[i]
		if e.Timing.Kind == scenario.TimingWhen && st.Outcome == sim.EventNotFired {
			continue // nothing measured; its warning says so
		}
		re := ReportEvent{
			ID: e.ID, Kind: e.Kind, Target: e.Target, Expect: e.Expect,
			Windowed: e.Timing.Kind == scenario.TimingWindow, Tick: st.Tick, Time: o.at(st.Tick),
			Outcome: st.Outcome.String(), Measured: m.Measured.String(),
			MaxSatisfactionDifference: m.MaxSatisfactionDifference, CustomersLost: m.CustomersLost,
		}
		if a := m.Accept; a != nil {
			re.Accept = &ReportAccept{Outcome: a.Result.Outcome, Reason: a.Result.Reason, End: registry.InstantText(a.Result.End), Customers: customersEnd(a)}
		}
		r.Events = append(r.Events, re)
	}
	r.Renewals = o.renewals()
	r.Hardware = o.hardwareReport()
	r.Loads = o.loads()
	return r
}

// loads are the healthy run's per-source shares at each box several
// sources call; nil without a healthy run that followed them.
func (o *Outcome) loads() []ReportLoad {
	if o.Healthy == nil || o.Healthy.Loads == nil {
		return nil
	}
	return o.Healthy.Loads.shares(o.Scenario)
}

// renewals pairs the healthy and the idle runs' renewals by account and
// rank: the healthy run's in the order decided, then those only the idle
// run decided.
// @spec-link [[rule_validator_report_per_segment]]
func (o *Outcome) renewals() []ReportRenewal {
	var out []ReportRenewal
	at := map[string]int{}
	add := func(d sim.RenewalDraw, rank int, healthy bool) {
		key := fmt.Sprintf("%s/%s/%d", d.Segment, d.Account, rank)
		i, ok := at[key]
		if !ok {
			i = len(out)
			at[key] = i
			out = append(out, ReportRenewal{Segment: d.Segment, Account: d.Account, Renewal: rank})
		}
		draw := &RenewalDraw{Time: o.at(d.Tick), Drawn: d.Drawn, Probability: d.Probability, Renewed: d.Renewed}
		if healthy {
			out[i].Healthy = draw
		} else {
			out[i].Idle = draw
		}
	}
	for _, run := range []struct {
		r       *Run
		healthy bool
	}{{o.Healthy, true}, {o.Idle, false}} {
		rank := map[string]int{}
		for _, d := range run.r.Renewals {
			k := d.Segment + "/" + d.Account
			rank[k]++
			add(d, rank[k], run.healthy)
		}
	}
	return out
}

// customersEnd is a run's customers at its end, every segment.
func customersEnd(r *Run) int64 {
	var n int64
	for _, sg := range r.Result.Segments {
		n += sg.CustomersEnd
	}
	return n
}

// mapLines writes a run's figures of the map, nothing without any.
func mapLines(line func(format string, args ...any), m *ReportMap) {
	if m == nil {
		return
	}
	none := func(x *float64, d decimals, empty string) string {
		if x == nil {
			return empty
		}
		return measure(*x, d)
	}
	for _, j := range m.Journeys {
		line("  journey %s: most blocked in a minute %s", j.Journey, none(j.MostBlocked, fractionOfOne, "none (no minute measured)"))
	}
	for _, w := range m.Workloads {
		line("  workload %s: lowest minute success %s", w.Workload, none(w.LowestSuccess, fractionOfOne, "none (no traffic)"))
	}
	for _, t := range m.ThirdParties {
		line("  third party %s: %s events lost", t.ThirdParty, measure(t.Lost, inCalls))
	}
	for _, b := range m.IOBoxes {
		line("  box %s: I/O busy share at most %s, I/O backlog at most %s", b.Box, measure(b.HighestBusy, fractionOfOne), measure(b.HighestBacklog, inCalls))
	}
}

// loadLines writes the healthy run's per-source shares, nothing without
// any.
func loadLines(line func(format string, args ...any), loads []ReportLoad) {
	if len(loads) > 0 {
		line("")
		line("loads in the healthy run (share of calls; of each resource at its peak)")
	}
	for _, l := range loads {
		line("  %s", l.Box)
		for _, s := range l.Sources {
			shares := "calls " + percent(s.CallsShare)
			for r, share := range []*float64{s.CPUShare, s.IOShare, s.MemoryShare} {
				if share != nil {
					shares += ", " + resourceNames[r] + " " + percent(*share)
				}
			}
			line("    %s: %s", s.Source, shares)
		}
	}
}

// Encode is the report as it is written: keys in the type's order,
// indented by two spaces, HTML escaping off, a final newline.
// @spec-link [[entity_validation_report]]
func Encode(r *Report) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(r); err != nil {
		return nil, fmt.Errorf("validate: encoding the report: %w", err)
	}
	return b.Bytes(), nil
}

// WriteFile writes r to path atomically: encoded in full first, then
// written to a new temporary file in path's directory, synced, closed and
// renamed over path. On any failure the temporary file is removed and the
// previous file at path is left as it was.
func WriteFile(path string, r *Report) (err error) {
	data, err := Encode(r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	tmp := f.Name()
	closed := false
	defer func() {
		if err != nil {
			if !closed {
				f.Close()
			}
			os.Remove(tmp)
		}
	}()
	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("validate: writing %s: %w", tmp, err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	closed = true
	if err := f.Close(); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("validate: %w", err)
	}
	return nil
}

// WriteText writes the report as readable lines: the same content as the
// JSON, instants in UTC and in each segment's local time.
// @spec-link [[rule_validator_report_contents]]
func (o *Outcome) WriteText(w io.Writer) error {
	r := o.Report()
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	when := func(t int64) string { return When(o.Scenario, o.Facts, t) }

	if r.Scenario != nil {
		line("scenario %s, sha256 %s", r.Scenario.ID, r.Scenario.SHA256)
	}
	if !r.Valid {
		line("invalid at stage %d: %d finding(s)", r.Stage, len(r.Findings))
		for _, f := range o.Findings {
			line("  %s [%s]", f, f.Code)
		}
		_, err := io.WriteString(w, b.String())
		return err
	}
	line("valid: stages 1 to %d passed", r.Stage)
	idle, healthy := o.Idle, o.Healthy
	line("")
	line("idle run (every event, no player action)")
	line("  outcome          %s (%s) at %s", r.Idle.Outcome, r.Idle.Reason, when(idle.End))
	line("  cash at the end  %s %s", r.Idle.Cash, o.Scenario.Currency)
	line("  lowest balance   %s %s at %s", r.Idle.LowestBalance, o.Scenario.Currency, when(idle.LowestBalanceTick))
	line("  customers        %d", r.Idle.Customers)
	line("  bad-service customer-minutes  %s", measure(r.Idle.BadServiceCustomerMinutes, inCustomerMinutes))
	for _, sg := range r.Idle.Segments {
		line("  %s: %d customers, %s bad-service customer-minutes", sg.ID, sg.Customers, measure(sg.BadServiceCustomerMinutes, inCustomerMinutes))
	}
	mapLines(line, r.Idle.Map)
	durabilityLines(line, r.Idle.Durability)
	if r.RunwayMonths != nil {
		line("runway at zero customers: %s months", measure(*r.RunwayMonths, inMonths))
	} else {
		line("runway at zero customers: none (nothing costs money at the start)")
	}
	line("")
	line("healthy run (no event, no player action)")
	line("  outcome          %s (%s) at %s", r.Healthy.Outcome, r.Healthy.Reason, when(healthy.End))
	line("  customers        %d", r.Healthy.Customers)
	// Beyond one segment with one journey the top-level figures are null
	// by definition (MS v0.3 §12): each segment's line carries them.
	noApdex, noTraffic := "none (no active minute)", "none (no traffic)"
	if !healthy.Journey {
		noApdex, noTraffic = "none (see each segment below)", "none (see each segment below)"
	}
	if r.Healthy.LowestActiveApdex != nil {
		line("  lowest active Apdex  %s", measure(*r.Healthy.LowestActiveApdex, fractionOfOne))
	} else {
		line("  lowest active Apdex  %s", noApdex)
	}
	if r.Healthy.MeanResponseTime != nil {
		line("  mean response time   %s s", measure(*r.Healthy.MeanResponseTime, inSeconds))
	} else {
		line("  mean response time   %s", noTraffic)
	}
	line("  settle level     %s", measure(r.Healthy.SettleLevel, fractionOfOne))
	for _, sg := range r.Healthy.Segments {
		apdex, rt := "none (no active minute)", "none (no traffic)"
		if sg.LowestActiveApdex != nil {
			apdex = measure(*sg.LowestActiveApdex, fractionOfOne)
		}
		if sg.MeanResponseTime != nil {
			rt = measure(*sg.MeanResponseTime, inSeconds) + " s"
		}
		line("  %s: %d customers, lowest active Apdex %s, mean response time %s, settle level %s",
			sg.ID, sg.Customers, apdex, rt, measure(sg.SettleLevel, fractionOfOne))
	}
	mapLines(line, r.Healthy.Map)
	loadLines(line, r.Loads)
	line("")
	if len(r.Events) == 0 {
		line("events: none")
	} else {
		line("events")
	}
	for _, e := range r.Events {
		drawn := "at"
		if e.Windowed {
			drawn = "drawn at"
		}
		// A kind without a target (an opportunity, a catalogue_change) has
		// no "on".
		on := ""
		if e.Target != "" {
			on = " on " + e.Target
		}
		line("  %s: %s%s, %s tick %d, %s; %s", e.ID, e.Kind, on, drawn, e.Tick, when(e.Tick), e.Outcome)
		if e.Accept != nil {
			line("    offered: accepted at once, %s (%s) with %d customer(s); the idle run %s (%s) with %d",
				e.Accept.Outcome, e.Accept.Reason, e.Accept.Customers, r.Idle.Outcome, r.Idle.Reason, r.Idle.Customers)
			continue
		}
		line("    %s, as declared: largest satisfaction difference %s, %d customer(s) lost",
			e.Measured, measure(e.MaxSatisfactionDifference, fractionOfOne), e.CustomersLost)
	}
	if r.Hardware != nil {
		line("")
		if len(r.Hardware.Failures) == 0 {
			line("hardware failures drawn in the idle run: none")
		} else {
			line("hardware failures drawn in the idle run")
		}
		for _, f := range o.Idle.Failures {
			line("  %s fails at %s: %s", f.Part, when(f.Tick), f.Effect)
		}
	}
	line("")
	if len(r.Warnings) == 0 {
		line("warnings: none")
	} else {
		line("warnings")
	}
	for _, wn := range r.Warnings {
		line("  %s: %s", wn.Code, wn.Message)
	}
	_, err := io.WriteString(w, b.String())
	return err
}
