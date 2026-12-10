package validate

// @spec-link [[entity_validation_report]]
// @spec-link [[rule_validator_report_contents]]
// @spec-link [[module_validate]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	Warnings     []Warning       `json:"warnings"`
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
}

// instant writes t in RFC 3339 UTC, whole seconds.
func instant(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// at is tick t of the outcome's scenario as an instant.
func (o *Outcome) at(t int64) string {
	return instant(o.Scenario.Start.Add(time.Duration(t) * time.Second))
}

// Report is the outcome's report document.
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
		Outcome: idle.Result.Outcome, Reason: idle.Result.Reason, End: instant(idle.Result.End),
		Cash: idle.Result.Cash.Display(), LowestBalance: idle.LowestBalance.Display(),
		LowestBalanceAt: o.at(idle.LowestBalanceTick), Customers: customersEnd(idle),
	}
	for _, sg := range idle.Result.Omniscient.Segments {
		r.Idle.BadServiceCustomerMinutes += sg.BadServiceCustomerMinutes
	}
	if months, ok := o.RunwayMonths(); ok {
		r.RunwayMonths = &months
	}
	r.Healthy = &HealthySummary{
		Outcome: healthy.Result.Outcome, Reason: healthy.Result.Reason,
		Customers: customersEnd(healthy), SettleLevel: healthy.SettleLevel(0),
	}
	if healthy.ActiveMinutes > 0 {
		apdex := healthy.LowestActiveApdex
		r.Healthy.LowestActiveApdex = &apdex
	}
	if healthy.Traffic {
		rt := healthy.MeanResponseTime
		r.Healthy.MeanResponseTime = &rt
	}
	r.Events = []ReportEvent{}
	for i, e := range o.Scenario.Events {
		st, m := idle.Events[i], o.Events[i]
		if e.Timing.Kind == scenario.TimingWhen && st.Outcome == sim.EventNotFired {
			continue // nothing measured; its warning says so
		}
		r.Events = append(r.Events, ReportEvent{
			ID: e.ID, Kind: e.Kind, Target: e.Target, Expect: e.Expect,
			Windowed: e.Timing.Kind == scenario.TimingWindow, Tick: st.Tick, Time: o.at(st.Tick),
			Outcome: st.Outcome.String(), Measured: m.Measured.String(),
			MaxSatisfactionDifference: m.MaxSatisfactionDifference, CustomersLost: m.CustomersLost,
		})
	}
	return r
}

// customersEnd is a run's customers at its end, every segment.
func customersEnd(r *Run) int64 {
	var n int64
	for _, sg := range r.Result.Segments {
		n += sg.CustomersEnd
	}
	return n
}

// Encode is the report as it is written: keys in the type's order,
// indented by two spaces, HTML escaping off, a final newline.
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
	if r.RunwayMonths != nil {
		line("runway at zero customers: %s months", measure(*r.RunwayMonths, inMonths))
	} else {
		line("runway at zero customers: none (nothing costs money at the start)")
	}
	line("")
	line("healthy run (no event, no player action)")
	line("  outcome          %s (%s) at %s", r.Healthy.Outcome, r.Healthy.Reason, when(healthy.End))
	line("  customers        %d", r.Healthy.Customers)
	if r.Healthy.LowestActiveApdex != nil {
		line("  lowest active Apdex  %s", measure(*r.Healthy.LowestActiveApdex, fractionOfOne))
	} else {
		line("  lowest active Apdex  none (no active minute)")
	}
	if r.Healthy.MeanResponseTime != nil {
		line("  mean response time   %s s", measure(*r.Healthy.MeanResponseTime, inSeconds))
	} else {
		line("  mean response time   none (no traffic)")
	}
	line("  settle level     %s", measure(r.Healthy.SettleLevel, fractionOfOne))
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
		line("  %s: %s on %s, %s tick %d, %s; %s", e.ID, e.Kind, e.Target, drawn, e.Tick, when(e.Tick), e.Outcome)
		line("    %s, as declared: largest satisfaction difference %s, %d customer(s) lost",
			e.Measured, measure(e.MaxSatisfactionDifference, fractionOfOne), e.CustomersLost)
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
