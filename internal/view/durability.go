package view

// The durability part of the state document (MS v0.5 §21.1, §21.5): what
// the player may know of the backups, each field built from the game's
// reads and the scenario alone, and what the omniscient view adds.
//

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// Durability is the backups as the player sees them, present in a game with
// the durability section only: the policies with their estimates, run
// reports and next runs, the copies, the restores and tests in progress and
// the outcomes of those that ended, the removable disks and the month's
// egress.
type Durability struct {
	Policies []Policy `json:"policies"`
	Copies   []Copy   `json:"copies"`
	// Restores are the restores, tests, image restores and reinstalls in
	// progress; Outcomes the last 64 that ended, oldest first.
	Restores []Restore        `json:"restores"`
	Outcomes []RestoreOutcome `json:"restore_outcomes"`
	Disks    []RemovableDisk  `json:"disks"`
	Egress   Egress           `json:"egress"`
}

// Policy is a policy as the backup tool reports it: its settings as
// set_policy sends them, the instant it was last saved (absent for the
// starting state's), its estimate, a projection, its next run (absent for a
// continuous policy), the run in progress with its progress share, a
// continuous policy's restorable window, and its last runs' reports, oldest
// first.
type Policy struct {
	ID       string         `json:"id"`
	Settings PolicySettings `json:"settings"`
	Saved    string         `json:"saved,omitempty"`
	Estimate Estimate       `json:"estimate"`
	NextRun  string         `json:"next_run,omitempty"`
	Running  *RunProgress   `json:"running,omitempty"`
	Window   *Window        `json:"window,omitempty"`
	// Broken: a broken backup on what the policy protects is revealed and
	// not ended; Shipping, a continuous policy's: shipping or stopped (MS
	// v0.5 §21.1, D543).
	Broken   bool        `json:"broken,omitempty"`
	Shipping string      `json:"shipping,omitempty"`
	Reports  []RunReport `json:"reports"`
}

// PolicySettings are a policy's settings, named as set_policy's parameters:
// durations as every other duration is written, at as HH:MM.
type PolicySettings struct {
	What        string   `json:"what"`
	Kind        string   `json:"kind"`
	Method      string   `json:"method"`
	FullEvery   string   `json:"full_every,omitempty"`
	Every       string   `json:"every,omitempty"`
	At          string   `json:"at,omitempty"`
	Where       []string `json:"where"`
	Retention   string   `json:"retention"`
	ObjectLock  string   `json:"object_lock,omitempty"`
	ThrottleMBs float64  `json:"throttle_mb_s,omitempty"`
	TestEvery   string   `json:"test_every,omitempty"`
	TestInto    string   `json:"test_into,omitempty"`
	CarryTo     string   `json:"carry_to,omitempty"`
}

// RunProgress is a run in progress: the target it writes, its start and the
// share of its expected size it has moved, the backup tool's own report.
type RunProgress struct {
	Target   string  `json:"target"`
	Started  string  `json:"started"`
	Progress float64 `json:"progress"`
}

// Window is a continuous policy's restorable window.
type Window struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// RunReport is a run's report: its start, its end, its size in GB, its
// outcome (succeeded, failed, skipped or stopped) and, for a failure, its
// reason and target.
type RunReport struct {
	Start   string  `json:"start"`
	End     string  `json:"end"`
	GB      float64 `json:"gb"`
	Outcome string  `json:"outcome"`
	Reason  string  `json:"reason,omitempty"`
	Target  string  `json:"target,omitempty"`
}

// Estimate is a policy's estimate, labelled a projection (section 13.2): a
// run's size, its load at the source, the restore from the latest copy and
// the worst-case RPO, then each target's lines. A duration that cannot end
// (a rate of 0) is null.
type Estimate struct {
	Projection      bool             `json:"projection"`
	RunGB           float64          `json:"run_gb"`
	SourceMBs       float64          `json:"source_mb_s"`
	AskedMBs        float64          `json:"asked_mb_s"`
	DiskSeconds     *int64           `json:"disk_seconds"`
	RestoreSeconds  *int64           `json:"restore_seconds"`
	WorstRPOSeconds int64            `json:"worst_rpo_seconds"`
	Targets         []TargetEstimate `json:"targets"`
}

// TargetEstimate is one target's lines: the copies kept under retention and
// their space, its free space now (null for no limit), the storage a month
// on cloud object storage costs, the egress a run makes to it and what it
// costs, the slowest line on the way (null for none: a local copy) and the
// transfer's duration (null when it cannot end).
type TargetEstimate struct {
	Target         string   `json:"target"`
	Copies         int64    `json:"copies"`
	GB             float64  `json:"gb"`
	FreeGB         *float64 `json:"free_gb"`
	StorageMonthly string   `json:"storage_monthly"`
	EgressGB       float64  `json:"egress_gb"`
	EgressPerRun   string   `json:"egress_per_run"`
	LineMBs        *float64 `json:"line_mb_s"`
	LineSeconds    *int64   `json:"line_seconds"`
}

// Copy is a copy as the player may know it: the policy that made it, what
// it protects, its target, its point in time, its size, its lock's end,
// whether a test proved it and whether one failed (neither: untested), and
// on a removable disk the disk, the site it rests at and the site a
// courier carries it to. Never whether it is usable.
type Copy struct {
	Policy      string  `json:"policy"`
	What        string  `json:"what"`
	Target      string  `json:"target"`
	At          string  `json:"at"`
	GB          float64 `json:"gb"`
	LockedUntil string  `json:"locked_until,omitempty"`
	Test        string  `json:"test"`
	Disk        string  `json:"disk,omitempty"`
	Site        string  `json:"site,omitempty"`
	CarriedTo   string  `json:"carried_to,omitempty"`
}

// Restore is a restore, a test, an image restore or a reinstall in
// progress: its box, what it restores, its mode, its phase (start, fetch,
// copy, log or replay), its progress share of the copy, whether a test and
// whether the way is down, and the instant it is expected to end, worked
// out on each read (@spec-link [[specification_restore_expected_end]]).
type Restore struct {
	Box      string  `json:"box"`
	What     string  `json:"what"`
	Mode     string  `json:"mode"`
	Phase    string  `json:"phase"`
	Test     bool    `json:"test"`
	Progress float64 `json:"progress"`
	Paused   bool    `json:"paused"`
	Policy   string  `json:"policy,omitempty"`
	From     string  `json:"from,omitempty"`
	At       string  `json:"at,omitempty"`

	ExpectedEnd string `json:"expected_end,omitempty"`
}

// RestoreOutcome is the outcome of a restore or a test that ended: the tick
// and instant it ended, its data, its mode, the policy of its copy, whether
// a test, whether it succeeded, its achieved RPO in seconds and GB and its
// achieved RTO in seconds.
type RestoreOutcome struct {
	Tick      int64   `json:"tick"`
	Time      string  `json:"time"`
	Data      string  `json:"data"`
	Mode      string  `json:"mode"`
	Policy    string  `json:"policy"`
	From      string  `json:"from"`
	At        string  `json:"at"`
	Test      bool    `json:"test"`
	Succeeded bool    `json:"succeeded"`
	RPOSecs   int64   `json:"rpo_seconds"`
	RPOGB     float64 `json:"rpo_gb"`
	RTOSecs   int64   `json:"rto_seconds"`
}

// RemovableDisk is a removable disk: its part, its box, the site it rests at
// (absent in its box), the copy it holds (its policy and point in time,
// absent for none), the site a courier carries it to, when it arrives, and
// whether it is away from its box.
type RemovableDisk struct {
	Part      string `json:"part"`
	Box       string `json:"box"`
	At        string `json:"at,omitempty"`
	Policy    string `json:"policy,omitempty"`
	Point     string `json:"point,omitempty"`
	CarriedTo string `json:"carried_to,omitempty"`
	Arrives   string `json:"arrives,omitempty"`
	Offline   bool   `json:"offline"`
}

// Egress is the month's egress so far: the GB that left the cloud for a
// site, the free GB a month gives and the price of a GB past them.
type Egress struct {
	UsedGB  float64 `json:"used_gb"`
	FreeGB  float64 `json:"free_gb"`
	PerGB   string  `json:"per_gb"`
	Charged bool    `json:"charged"`
}

// Targets are a data's tier, in seconds, each absent for none.
type Targets struct {
	RPOSeconds *int64 `json:"rpo_seconds,omitempty"`
	RTOSeconds *int64 `json:"rto_seconds,omitempty"`
}

// OmniscientDurability is what the omniscient view adds of the backups: each
// data's size and lost share, each copy's usability, each transfer's rate
// and its share of the lines it crosses.
type OmniscientDurability struct {
	Data      []OmniscientData     `json:"data"`
	Copies    []OmniscientCopy     `json:"copies"`
	Transfers []OmniscientTransfer `json:"transfers"`
}

// OmniscientData is a data's size now and its lost share.
type OmniscientData struct {
	ID        string  `json:"id"`
	Box       string  `json:"box"`
	GB        float64 `json:"gb"`
	LostShare float64 `json:"lost_share"`
}

// OmniscientCopy is a copy and whether it is usable, in Durability.Copies'
// order.
type OmniscientCopy struct {
	Policy string `json:"policy"`
	Target string `json:"target"`
	At     string `json:"at"`
	Usable bool   `json:"usable"`
}

// OmniscientTransfer is a transfer in progress: its kind (run, shipping,
// restore or replay), its policy, its source box and its target, the rate it
// asked and the rate it moved last tick in MB/s, and its share of each line
// it crosses.
type OmniscientTransfer struct {
	Kind     string      `json:"kind"`
	Policy   string      `json:"policy,omitempty"`
	From     string      `json:"from"`
	To       string      `json:"to"`
	AskedMBs float64     `json:"asked_rate_mb_s"`
	MovedMBs float64     `json:"moved_rate_mb_s"`
	Lines    []LineShare `json:"lines"`
}

// LineShare is a line a transfer crosses and the share of its rate it has.
type LineShare struct {
	Line  string  `json:"line"`
	Share float64 `json:"share"`
}

// durability is game g's durability part, nil without the section.
// @spec-link [[specification_v05_durability_view]]
func durability(g *sim.Game, sc *scenario.Scenario) *Durability {
	if !g.HasDurability() {
		return nil
	}
	d := &Durability{Policies: []Policy{}, Copies: []Copy{}, Restores: []Restore{}, Outcomes: []RestoreOutcome{}, Disks: []RemovableDisk{}}
	runs := g.Runs()
	for _, p := range g.Policies() {
		d.Policies = append(d.Policies, policyOf(g, sc, p, runs))
	}
	places := g.CopyPlaces()
	for k, c := range g.Copies() {
		out := Copy{Policy: c.Policy, What: c.What, Target: c.Target, At: registry.InstantText(c.At), GB: c.GB, Test: testState(c.Proved, c.Failed)}
		if !c.LockedUntil.IsZero() {
			out.LockedUntil = registry.InstantText(c.LockedUntil)
		}
		out.Disk, out.Site, out.CarriedTo = places[k].Disk, places[k].At, places[k].CarriedTo
		d.Copies = append(d.Copies, out)
	}
	for _, r := range g.Restores() {
		out := Restore{Box: r.Box, What: r.What, Mode: r.Mode, Phase: r.Phase, Test: r.Test, Progress: r.Progress, Paused: r.Paused,
			Policy: r.Policy, From: r.From}
		if !r.At.IsZero() {
			out.At = registry.InstantText(r.At)
		}
		if r.ExpectedEnd >= 0 {
			out.ExpectedEnd = tickInstant(sc, r.ExpectedEnd)
		}
		d.Restores = append(d.Restores, out)
	}
	d.Outcomes = restoreOutcomes(g.RestoreOutcomes(), sc)
	for _, k := range g.Disks() {
		out := RemovableDisk{Part: k.Part, Box: k.Box, At: k.At, Policy: k.Policy, CarriedTo: k.CarriedTo, Offline: k.Offline}
		if k.Policy != "" {
			out.Point = tickInstant(sc, k.Point)
		}
		if k.CarriedTo != "" {
			out.Arrives = tickInstant(sc, k.Arrives)
		}
		d.Disks = append(d.Disks, out)
	}
	d.Egress = Egress{UsedGB: g.EgressUsed(), FreeGB: sim.EgressFreeGB(), PerGB: registry.MoneyText(ledger.EgressPerGB),
		Charged: g.EgressUsed() >= sim.EgressFreeGB()}
	return d
}

// policyOf is policy p as the document shows it, runs the runs in progress.
func policyOf(g *sim.Game, sc *scenario.Scenario, p sim.PolicyInfo, runs []sim.RunInfo) Policy {
	out := Policy{ID: p.ID, Settings: settings(p.Settings), Estimate: estimate(g.Estimate(p.ID, p.Settings)), Reports: []RunReport{},
		Broken: p.Broken, Shipping: p.Shipping}
	if p.SavedAt.After(sc.Start) {
		out.Saved = registry.InstantText(p.SavedAt)
	}
	if next, ok := g.NextRun(p.ID); ok {
		out.NextRun = registry.InstantText(next)
	}
	for _, r := range runs {
		if r.Policy == p.ID {
			out.Running = &RunProgress{Target: r.Target, Started: registry.InstantText(r.Started), Progress: r.Progress}
			break
		}
	}
	if from, to, ok := g.Window(p.ID); ok && p.Settings.Kind == registry.PolicyContinuous {
		out.Window = &Window{From: registry.InstantText(from), To: registry.InstantText(to)}
	}
	for _, r := range g.RunReports(p.ID) {
		out.Reports = append(out.Reports, RunReport{Start: registry.InstantText(r.Start), End: registry.InstantText(r.End), GB: r.GB, Outcome: r.Outcome,
			Reason: r.Reason, Target: r.Target})
	}
	return out
}

// restoreOutcomes are the outcomes as the document lists them.
// @spec-link [[rule_restore_outcomes]]
func restoreOutcomes(in []sim.RestoreOutcome, sc *scenario.Scenario) []RestoreOutcome {
	out := make([]RestoreOutcome, 0, len(in))
	for _, o := range in {
		out = append(out, RestoreOutcome{Tick: o.Tick, Time: tickInstant(sc, o.Tick), Data: o.Data, Mode: o.Mode, Policy: o.Policy,
			From: o.From, At: tickInstant(sc, o.At), Test: o.Test, Succeeded: o.Succeeded, RPOSecs: o.RPOSecs, RPOGB: o.RPOGB, RTOSecs: o.RTOSecs})
	}
	return out
}

// testState is a copy's test outcome as the player knows it.
// @spec-link [[rule_backup_reports_granted]]
func testState(proved, failed bool) string {
	switch {
	case proved:
		return "proved"
	case failed:
		return "failed"
	}
	return "untested"
}

// settings are a policy's settings as the document writes them.
func settings(s registry.PolicySettings) PolicySettings {
	out := PolicySettings{What: s.What, Kind: s.Kind, Method: s.Method, Where: append([]string{}, s.Where...),
		Retention: registry.DurationText(s.Retention), ThrottleMBs: s.ThrottleMBs, TestInto: s.TestInto, CarryTo: s.CarryTo}
	for _, f := range []struct {
		d  time.Duration
		to *string
	}{{s.FullEvery, &out.FullEvery}, {s.Every, &out.Every}, {s.ObjectLock, &out.ObjectLock}, {s.TestEvery, &out.TestEvery}} {
		if f.d > 0 {
			*f.to = registry.DurationText(f.d)
		}
	}
	if s.Kind != registry.PolicyContinuous && s.At >= 0 {
		out.At = fmt.Sprintf("%02d:%02d", s.At/calendar.SecondsPerHour, s.At%calendar.SecondsPerHour/calendar.SecondsPerMinute)
	}
	return out
}

// EstimateOf is the estimate document of an estimate request: the estimate
// of an unsaved policy, labelled a projection.
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
func EstimateOf(e sim.Estimate) Estimate { return estimate(e) }

// estimate is a policy's estimate as the document writes it.
// @spec-link [[rule_estimate_reveals_nothing_hidden]]
// @spec-link [[rule_policy_estimate]]
func estimate(e sim.Estimate) Estimate {
	out := Estimate{Projection: e.Projection, RunGB: e.RunGB, SourceMBs: e.SourceMBs, AskedMBs: e.AskedMBs,
		DiskSeconds: seconds(e.DiskSeconds), RestoreSeconds: seconds(e.RestoreSeconds), WorstRPOSeconds: e.WorstRPOSeconds,
		Targets: []TargetEstimate{}}
	for _, t := range e.Targets {
		te := TargetEstimate{Target: t.Target, Copies: t.Copies, GB: t.GB, StorageMonthly: moneyText(t.StorageMonthly),
			EgressGB: t.EgressGB, EgressPerRun: moneyText(t.EgressPerRun), LineSeconds: seconds(t.LineSeconds)}
		if t.Bounded {
			free := t.FreeGB
			te.FreeGB = &free
		}
		if t.LineMBs > 0 {
			mbs := t.LineMBs
			te.LineMBs = &mbs
		}
		out.Targets = append(out.Targets, te)
	}
	return out
}

// seconds is a duration in whole seconds, null when it cannot end (−1).
func seconds(n int64) *int64 {
	if n < 0 {
		return nil
	}
	return &n
}

func moneyText(a money.Amount) string { return a.Display() }

// targetsOf is a data's tier, nil when the file gives none.
func targetsOf(d *scenario.Data) *Targets {
	if d == nil || !d.HasTargets {
		return nil
	}
	t := &Targets{}
	if d.Targets.RPO > 0 {
		n := int64(d.Targets.RPO / time.Second)
		t.RPOSeconds = &n
	}
	if d.Targets.RTO > 0 {
		n := int64(d.Targets.RTO / time.Second)
		t.RTOSeconds = &n
	}
	return t
}

// omniscientDurability is what the omniscient view adds of the backups, nil
// without the durability section.
// @spec-link [[specification_v05_durability_view]]
func omniscientDurability(g *sim.Game, sc *scenario.Scenario) *OmniscientDurability {
	if !g.HasDurability() {
		return nil
	}
	o := &OmniscientDurability{Data: []OmniscientData{}, Copies: []OmniscientCopy{}, Transfers: []OmniscientTransfer{}}
	for _, d := range g.Data() {
		o.Data = append(o.Data, OmniscientData{ID: d.ID, Box: d.Box, GB: d.GB, LostShare: d.Lost})
	}
	usable := g.CopyUsable()
	for k, c := range g.Copies() {
		o.Copies = append(o.Copies, OmniscientCopy{Policy: c.Policy, Target: c.Target, At: registry.InstantText(c.At), Usable: usable[k]})
	}
	for _, x := range g.Transfers() {
		t := OmniscientTransfer{Kind: x.Kind, Policy: x.Policy, From: x.From, To: x.To, AskedMBs: x.AskedMBs, MovedMBs: x.MovedMBs,
			Lines: []LineShare{}}
		for _, l := range x.Lines {
			t.Lines = append(t.Lines, LineShare{Line: l.Line, Share: l.Share})
		}
		o.Transfers = append(o.Transfers, t)
	}
	return o
}
