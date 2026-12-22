package cli

// The command line's output for backups: the state's backups block, the
// restore offer's choices, the result's restore outcomes, and the estimate of
// an unsaved policy (MS v0.5 §21).
//

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/kluthen/arch_gm/internal/avail"
	"github.com/kluthen/arch_gm/internal/view"
)

var gameEstimateCommand = command{
	group:   "game",
	name:    "estimate",
	usage:   "[<policy>] [--param k=v]... [--server <url>] [--game <id>] [--json]",
	summary: "estimate an unsaved backup policy from set_policy's parameters; nothing moves and nothing is saved",
	run:     runGameEstimate,
}

func runGameEstimate(c command, args []string, e *env) int {
	g := newGameCall(c, e, true)
	ps := params{}
	g.fs.Var(ps, "param", "a set_policy parameter, k=v, read as JSON when it parses, else a string; repeat for each")
	return g.onGame(args, 0, 1, func(ctx context.Context, id string, pos []string) int {
		target := ""
		if len(pos) == 1 {
			target = pos[0]
		}
		est, err := g.cl.PolicyEstimate(ctx, id, target, ps)
		if err != nil {
			return g.fail(err)
		}
		return g.print(est, func(w io.Writer) { writeEstimate(w, "estimate", est) })
	})
}

// writeEstimate prints an estimate, a projection, one line for the policy
// and one for each target.
// @spec-link [[rule_policy_estimate]]
func writeEstimate(w io.Writer, name string, e view.Estimate) {
	fmt.Fprintf(w, "%s (a projection): a run moves %g GB, asking %g MB/s of a source that gives %g MB/s, %s; a restore from the latest copy takes %s; worst RPO %s\n",
		name, e.RunGB, e.AskedMBs, e.SourceMBs, orNever(e.DiskSeconds), orNever(e.RestoreSeconds), spanText(e.WorstRPOSeconds))
	for _, t := range e.Targets {
		fmt.Fprintf(w, "  target %s: %d copies, %g GB", t.Target, t.Copies, t.GB)
		if t.FreeGB != nil {
			fmt.Fprintf(w, " of %g GB free", *t.FreeGB)
		} else {
			fmt.Fprint(w, ", no limit")
		}
		if t.EgressGB > 0 {
			fmt.Fprintf(w, "; egress %g GB a run, %s", t.EgressGB, t.EgressPerRun)
		}
		fmt.Fprintf(w, "; storage %s a month", t.StorageMonthly)
		if t.LineMBs != nil {
			fmt.Fprintf(w, "; line %g MB/s, %s", *t.LineMBs, orNever(t.LineSeconds))
		}
		fmt.Fprintln(w)
	}
}

// orNever is a duration in seconds as a span, "never ends" when it cannot.
func orNever(n *int64) string {
	if n == nil {
		return "never ends"
	}
	return spanText(*n)
}

// writeDurability prints the state's backups: each policy with its
// settings, estimate, next run, run in progress, window and last report,
// each copy, each restore in progress, the outcomes, the removable disks and
// the egress.
// @spec-link [[specification_v05_durability_view]]
func writeDurability(w io.Writer, z localTimes, d view.Document) {
	b := d.Durability
	if b == nil {
		return
	}
	for _, p := range b.Policies {
		writePolicy(w, z, p)
	}
	for _, c := range b.Copies {
		fmt.Fprintf(w, "copy of %s by %s on %s at %s: %g GB, %s", c.What, c.Policy, c.Target, z.at(c.At), c.GB, c.Test)
		if c.LockedUntil != "" {
			fmt.Fprintf(w, ", locked until %s", z.at(c.LockedUntil))
		}
		writeCopyDisk(w, c.Disk, c.Site, c.CarriedTo)
		fmt.Fprintln(w)
	}
	for _, r := range b.Restores {
		kind := "restore"
		if r.Test {
			kind = "test"
		}
		fmt.Fprintf(w, "%s of %s into %s: %s, %s phase, %.0f%%", kind, r.What, r.Box, r.Mode, r.Phase, r.Progress*100)
		if r.Paused {
			fmt.Fprint(w, ", paused")
		}
		if r.ExpectedEnd == "" {
			fmt.Fprint(w, ", no expected end\n")
		} else {
			fmt.Fprintf(w, ", ends about %s\n", z.at(r.ExpectedEnd))
		}
	}
	writeOutcomes(w, z, b.Outcomes)
	for _, k := range b.Disks {
		fmt.Fprintf(w, "removable disk %s of %s", k.Part, k.Box)
		switch {
		case k.CarriedTo != "":
			fmt.Fprintf(w, ": carried to %s, arriving %s", k.CarriedTo, z.at(k.Arrives))
		case k.At != "":
			fmt.Fprintf(w, ": at %s", k.At)
		}
		if k.Policy != "" {
			fmt.Fprintf(w, ", holding the copy of %s at %s", k.Policy, z.at(k.Point))
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintf(w, "egress: %g of %g free GB used this month, %s a GB after\n", b.Egress.UsedGB, b.Egress.FreeGB, b.Egress.PerGB)
}

// writePolicy prints a policy: its settings, its next run, the run in
// progress, its window and its last report, then its estimate.
func writePolicy(w io.Writer, z localTimes, p view.Policy) {
	s := p.Settings
	fmt.Fprintf(w, "policy %s: %s %s of %s to %s, kept %s", p.ID, s.Kind, s.Method, s.What, strings.Join(s.Where, ", "), s.Retention)
	if s.Every != "" {
		fmt.Fprintf(w, ", every %s at %s", s.Every, s.At)
	}
	if p.NextRun != "" {
		fmt.Fprintf(w, "; next run %s", z.at(p.NextRun))
	}
	if p.Running != nil {
		fmt.Fprintf(w, "; running to %s since %s, %.0f%%", p.Running.Target, z.at(p.Running.Started), p.Running.Progress*100)
	}
	if p.Window != nil {
		fmt.Fprintf(w, "; restorable from %s to %s", z.at(p.Window.From), z.at(p.Window.To))
	}
	if n := len(p.Reports); n > 0 {
		r := p.Reports[n-1]
		fmt.Fprintf(w, "; last run %s at %s, %g GB", r.Outcome, z.at(r.Start), r.GB)
		if r.Reason != "" {
			fmt.Fprintf(w, " (%s on %s)", r.Reason, r.Target)
		}
	}
	fmt.Fprintln(w)
	writeEstimate(w, "  estimate", p.Estimate)
}

// writeCopyDisk prints where a copy on a removable disk is: the disk, and the
// site it rests at or is carried to.
func writeCopyDisk(w io.Writer, disk, site, carriedTo string) {
	if disk == "" {
		return
	}
	fmt.Fprintf(w, ", on disk %s", disk)
	switch {
	case carriedTo != "":
		fmt.Fprintf(w, " carried to %s", carriedTo)
	case site != "":
		fmt.Fprintf(w, " at %s", site)
	}
}

// writeOutcomes prints the restores' and tests' outcomes, oldest first.
func writeOutcomes(w io.Writer, z localTimes, outcomes []view.RestoreOutcome) {
	for _, o := range outcomes {
		kind, result := "restore", "failed"
		if o.Test {
			kind = "test"
		}
		if o.Succeeded {
			result = "succeeded"
		}
		fmt.Fprintf(w, "%s outcome of %s (%s, policy %s) at %s: %s, RPO %s and %g GB, RTO %s\n",
			kind, o.Data, o.Mode, o.Policy, z.at(o.Time), result, spanText(o.RPOSecs), o.RPOGB, spanText(o.RTOSecs))
	}
}

// boundsText is a parameter's bounds, unit, most items and presets, as
// ", 1h to 7d, presets 1h 2h"; empty for a parameter with none.
func boundsText(p avail.ParamChoice) string {
	var out string
	if p.Min != "" || p.Max != "" {
		out += fmt.Sprintf(", %s to %s", p.Min, p.Max)
		if p.Unit != "" {
			out += " " + p.Unit
		}
	}
	if p.MaxItems > 0 {
		out += fmt.Sprintf(", at most %d", p.MaxItems)
	}
	if len(p.Presets) > 0 {
		out += ", presets " + strings.Join(p.Presets, " ")
	}
	return out
}

// writePolicyOffer prints set_policy's offer: per what, its kinds, methods,
// targets, test boxes and source rate, then the sites and the policy cap.
// @spec-link [[specification_v05_durability_view]]
func writePolicyOffer(w io.Writer, o *avail.PolicyOffer) {
	for _, what := range o.Whats {
		fmt.Fprintf(w, "\n  %s: kinds %s; methods %s; where %s", what.What, strings.Join(what.Kinds, ", "),
			strings.Join(what.Methods, ", "), strings.Join(what.Where, ", "))
		if len(what.TestInto) > 0 {
			fmt.Fprintf(w, "; tests into %s", strings.Join(what.TestInto, ", "))
		}
		if what.SourceMBs != nil {
			fmt.Fprintf(w, "; source %g MB/s", *what.SourceMBs)
		}
	}
	if len(o.Sites) > 0 {
		fmt.Fprintf(w, "\n  carry_to sites: %s", strings.Join(o.Sites, ", "))
	}
	fmt.Fprintf(w, "\n  policies: at most %d", o.MaxPolicies)
	if o.LimitReached {
		fmt.Fprint(w, ", limit reached")
	}
}

// writeRestoreOffer prints a restore entry's choices: per what, its modes,
// its copies, its windows and the boxes that can take a test, and a box's
// reinstall.
// @spec-link [[specification_v05_durability_view]]
func writeRestoreOffer(w io.Writer, o *avail.RestoreOffer) {
	for _, what := range o.Whats {
		fmt.Fprintf(w, "\n  %s: modes %s", what.What, strings.Join(what.Modes, ", "))
		for _, c := range what.Copies {
			fmt.Fprintf(w, "\n    copy policy %s at %s from %s: %g GB, %s", c.Policy, c.At, c.From, c.GB, c.Test)
			if c.LockedUntil != "" {
				fmt.Fprintf(w, ", locked until %s", c.LockedUntil)
			}
			writeCopyDisk(w, c.Disk, c.Site, c.CarriedTo)
		}
		for _, k := range what.Windows {
			fmt.Fprintf(w, "\n    window policy %s from %s to %s, full copies on %s", k.Policy, k.From, k.To, strings.Join(k.Targets, ", "))
		}
		if len(what.Tests) > 0 {
			fmt.Fprintf(w, "\n    tests into %s", strings.Join(what.Tests, ", "))
		}
	}
	if o.Reinstall {
		fmt.Fprint(w, "\n  reinstall: what image.<box> alone")
	}
}
