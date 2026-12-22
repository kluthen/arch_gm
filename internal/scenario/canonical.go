package scenario

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Canonical returns the scenario's canonical JSON: compact UTF-8, keys in
// schema order (a typed entry's fixed fields, then its parameters in its
// registry entry's order), defaults filled in, integers as JSON integers
// and every other number as a decimal string, no trailing newline. Loading
// it gives the same scenario. The registries are the ones it was loaded
// against; an entry they lack is an error.
// @spec-link [[specification_scenario_canonical_json]]
// @spec-link [[rule_scenario_canonical_json]]
func Canonical(reg *registry.Set, s *Scenario) ([]byte, error) {
	e := &encoder{reg: reg}
	e.scenario(s)
	if e.err != nil {
		return nil, e.err
	}
	return e.b.Bytes(), nil
}

// Hash returns the scenario hash: the SHA-256 of its canonical JSON, as 64
// lowercase hexadecimal digits.
// @spec-link [[specification_scenario_canonical_json]]
func Hash(reg *registry.Set, s *Scenario) (string, error) {
	c, err := Canonical(reg, s)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(c)
	return hex.EncodeToString(sum[:]), nil
}

type encoder struct {
	reg *registry.Set
	b   bytes.Buffer
	err error
}

// object is an open JSON object.
type object struct {
	e *encoder
	n int
}

func (e *encoder) open() *object {
	e.b.WriteByte('{')
	return &object{e: e}
}

// key writes the next key, and returns the encoder for its value.
func (o *object) key(k string) *encoder {
	if o.n > 0 {
		o.e.b.WriteByte(',')
	}
	o.n++
	o.e.str(k)
	o.e.b.WriteByte(':')
	return o.e
}

func (o *object) close() { o.e.b.WriteByte('}') }

func (e *encoder) str(s string) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		e.fail(err)
		return
	}
	e.b.Write(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
}

func (e *encoder) int(n int64) { e.b.WriteString(strconv.FormatInt(n, 10)) }

func (e *encoder) boolean(b bool) { e.b.WriteString(strconv.FormatBool(b)) }

func (e *encoder) list(n int, item func(i int)) {
	e.b.WriteByte('[')
	for i := range n {
		if i > 0 {
			e.b.WriteByte(',')
		}
		item(i)
	}
	e.b.WriteByte(']')
}

func (e *encoder) strings(ss []string) { e.list(len(ss), func(i int) { e.str(ss[i]) }) }

func (e *encoder) fail(err error) {
	if e.err == nil {
		e.err = err
	}
}

// spec is a registry entry's parameter specification, or nil after an error.
func spec[T any](e *encoder, r *registry.Registry[T], name string) registry.Spec {
	entry, err := r.Lookup(name)
	if err != nil {
		e.fail(fmt.Errorf("scenario: canonical JSON: %w", err))
		return nil
	}
	return entry.Params
}

func (e *encoder) scenario(s *Scenario) {
	o := e.open()
	o.key("format").str(s.Format)
	o.key("version").int(s.Version)
	o.key("id").str(s.ID)
	o.key("title").str(s.Title)
	o.key("seed").int(s.Seed)
	o.key("start").str(registry.InstantText(s.Start))
	o.key("end").str(registry.InstantText(s.End))
	o.key("currency").str(s.Currency)
	o.key("briefing").str(s.Briefing)
	o.key("gm_notes").str(s.GMNotes)

	c := o.key("catalogue").open()
	c.key("sizes").list(len(s.Catalogue.Sizes), func(i int) { e.size(s.Catalogue.Sizes[i]) })
	c.close()

	// Written only when the file has it, so that a scenario without one
	// keeps its canonical form and its hash (MS v0.4 §5).
	if s.Hardware != nil {
		o.key("hardware").hardware(s)
	}

	o.key("architecture").architecture(s)

	e.policies(o, s)

	cu := o.key("customers").open()
	cu.key("segments").list(len(s.Customers.Segments), func(i int) {
		g := s.Customers.Segments[i]
		x := e.open()
		x.key("id").str(g.ID)
		x.key("kind").str(g.Kind)
		x.key("label").str(g.Label)
		// active and the signals trait are written only when not their
		// default, so that a scenario written before v0.3 keeps its
		// canonical form and its hash (MS v0.3 §5).
		if !g.Active {
			x.key("active").boolean(false)
		}
		e.fields(x, spec(e, e.reg.SegmentKinds, g.Kind), g.Params)
		for _, t := range g.Traits {
			if t.Trait == registry.TraitSignals && t.Model == ModelNoSignals {
				continue
			}
			y := x.key(t.Trait).open()
			y.key("model").str(t.Model)
			e.fields(y, spec(e, e.reg.TraitModels, t.Model), t.Params)
			y.close()
		}
		x.close()
	})
	// Written only when the file has it, so that a scenario written before
	// v0.3 keeps its canonical form and its hash (MS v0.3 §5).
	if s.Customers.Reputation != nil {
		x := cu.key("reputation").open()
		e.fields(x, ReputationSpec, s.Customers.Reputation)
		x.close()
	}
	cu.close()

	ec := o.key("economy").open()
	ec.key("starting_cash").str(registry.MoneyText(s.Economy.StartingCash))
	ec.key("overdraft").str(registry.MoneyText(s.Economy.Overdraft))
	ec.key("recurring_expenses").list(len(s.Economy.RecurringExpenses), func(i int) {
		x := e.open()
		ex := s.Economy.RecurringExpenses[i]
		x.key("id").str(ex.ID)
		x.key("label").str(ex.Label)
		x.key("amount").str(registry.MoneyText(ex.Amount))
		// Written only when not the default, so that a scenario written
		// before due existed keeps its canonical form and its hash (MS v0.3
		// §5): loading it fills the default back in.
		if ex.Due != DueFirstOfMonth {
			x.key("due").str(ex.Due)
		}
		x.close()
	})
	ec.close()

	av := o.key("availability").open()
	av.key("actions").strings(s.Availability.Actions)
	sz := av.key("sizes").open()
	for _, bs := range s.Availability.Sizes {
		sz.key(bs.Box).strings(bs.Sizes)
	}
	sz.close()
	av.close()

	o.key("objectives").list(len(s.Objectives), func(i int) {
		ob := s.Objectives[i]
		x := e.open()
		x.key("kind").str(ob.Kind)
		var ps registry.Spec
		if o, err := e.reg.Objectives.Lookup(ob.Kind); err != nil {
			e.fail(fmt.Errorf("scenario: canonical JSON: %w", err))
		} else {
			ps = registry.ObjectiveParams(o)
		}
		x.key("params").params(ps, ob.Params)
		x.close()
	})
	o.key("events").list(len(s.Events), func(i int) {
		ev := s.Events[i]
		x := e.open()
		x.key("id").str(ev.ID)
		x.key("kind").str(ev.Kind)
		if ev.Target != "" {
			x.key("target").str(ev.Target)
		}
		t := x.key("timing").open()
		switch ev.Timing.Kind {
		case TimingAt:
			t.key(TimingAt).str(registry.InstantText(ev.Timing.At))
		case TimingWindow:
			w := t.key(TimingWindow).open()
			w.key("from").str(registry.InstantText(ev.Timing.Window.From))
			w.key("to").str(registry.InstantText(ev.Timing.Window.To))
			w.close()
		case TimingBackground:
			t.key(TimingBackground).params(spec(e, e.reg.EventTimings, TimingBackground), ev.Timing.Params)
		case TimingWhen:
			t.key(TimingWhen).params(spec(e, e.reg.EventTimings, TimingWhen), ev.Timing.Params)
			t.key(TimingDelay).value(pDelay, registry.Value{Type: registry.Duration, Duration: ev.Timing.Delay})
		default:
			e.fail(fmt.Errorf("scenario: canonical JSON: event %q: no timing", ev.ID))
		}
		t.close()
		x.key("params").params(spec(e, e.reg.EventKinds, ev.Kind), ev.Params)
		x.key("expect").str(ev.Expect)
		x.close()
	})
	o.close()
}

// size writes a size of the catalogue: a machine's fields for a component
// with a processor, its price per GB-month for one without, and its disk
// rates when they depart from its component's defaults (MS v0.5 §5).
// @spec-link [[specification_scenario_canonical_v05_defaults]]
func (e *encoder) size(z Size) {
	var prof registry.Profile
	if c, err := e.reg.Components.Lookup(z.For); err != nil {
		e.fail(fmt.Errorf("scenario: canonical JSON: %w", err))
	} else {
		prof = c.Impl.Profile()
	}
	x := e.open()
	x.key("id").str(z.ID)
	x.key("for").str(z.For)
	if prof.CPU {
		x.key("vcpu").int(z.VCPU)
		x.key("ram_mb").int(z.RAMMB)
		x.key("disk_gb").int(z.DiskGB)
		x.key("price_per_month").str(registry.MoneyText(z.PricePerMonth))
	}
	// The shop's mark, written only when more or hidden (shown reads as no
	// mark), and its reason when given (MS v0.4 §5).
	if z.Shop != "" && z.Shop != ShopShown {
		x.key("shop").str(z.Shop)
	}
	if z.Reason != "" {
		x.key("reason").str(z.Reason)
	}
	if z.IOPS != prof.IOPS {
		x.key(pIOPS.Name).int(z.IOPS)
	}
	if z.MBs != prof.MBs {
		x.key(pMBs.Name).int(z.MBs)
	}
	if !prof.CPU {
		x.key(pPriceGB.Name).str(registry.MoneyText(z.PriceGBMonth))
	}
	x.close()
}

// policies writes the backup policies, only when the file has some (MS
// v0.5 §5).
func (e *encoder) policies(o *object, s *Scenario) {
	if len(s.Policies) > 0 {
		o.key("policies").list(len(s.Policies), func(i int) { e.params(registry.PolicyItemFields(), s.Policies[i].Block) })
	}
	// settle_after, written only when it departs from its default.
	if s.SettleAfter != 0 && s.SettleAfter != DefaultSettleAfter {
		o.key("settle_after").value(pSettle, registry.Value{Type: registry.Duration, Duration: s.SettleAfter})
	}
}

// architecture writes the map: boxes, lines, and the third parties and
// workloads, written only when the file has them (MS v0.5 §5).
// @spec-link [[specification_scenario_canonical_v05_defaults]]
func (e *encoder) architecture(s *Scenario) {
	a := e.open()
	a.key("boxes").list(len(s.Architecture.Boxes), func(i int) { e.box(s, s.Architecture.Boxes[i]) })
	a.key("lines").list(len(s.Architecture.Lines), func(i int) {
		l := s.Architecture.Lines[i]
		x := e.open()
		x.key("from").str(l.From)
		x.key("to").str(l.To)
		x.close()
	})
	if tps := s.Architecture.ThirdParties; len(tps) > 0 {
		a.key("third_parties").list(len(tps), func(i int) {
			x := e.open()
			x.key("id").str(tps[i].ID)
			x.key("label").str(tps[i].Label)
			x.close()
		})
	}
	if ws := s.Architecture.Workloads; len(ws) > 0 {
		a.key("workloads").list(len(ws), func(i int) { e.workload(ws[i]) })
	}
	a.close()
}

// workload writes a workload: its call tree, its driver's kind beside its
// parameters, and its source when it has one.
func (e *encoder) workload(w Workload) {
	x := e.open()
	x.key("id").str(w.ID)
	x.key("label").str(w.Label)
	x.key("steps").value(pSteps, registry.Value{Type: registry.List, Blocks: w.Steps})
	d := x.key("driver").open()
	d.key("kind").str(w.Driver.Kind)
	e.fields(d, spec(e, e.reg.WorkloadDrivers, w.Driver.Kind), w.Driver.Params)
	d.close()
	if w.Source != "" {
		x.key("source").str(w.Source)
	}
	x.close()
}

// box writes a box of the architecture.
func (e *encoder) box(s *Scenario, b Box) {
	x := e.open()
	x.key("id").str(b.ID)
	x.key("kind").str(b.Kind)
	x.key("label").str(b.Label)
	x.key("size").str(b.Size)
	// A box's site and hardware, written only when given (MS v0.4 §5).
	if b.Site != "" {
		x.key("site").str(b.Site)
	}
	if b.Hardware != nil {
		x.key("hardware").boxHardware(s, b.Hardware)
	}
	ps := spec(e, e.reg.Components, b.Kind)
	if c, err := e.reg.Components.Lookup(b.Kind); err == nil {
		ps = BoxParams(c, b.Site != "")
	}
	x.key("params").params(ps, b.Params)
	// A box's data, written only when given (MS v0.5 §5).
	if b.Data != nil {
		d := x.key("data").open()
		d.key("id").str(b.Data.ID)
		d.key("gb").str(registry.DecimalText(b.Data.GB))
		if b.Data.Label != "" {
			d.key("label").str(b.Data.Label)
		}
		if b.Data.HasTargets {
			t := d.key("targets").open()
			if b.Data.Targets.RPO > 0 {
				t.key("rpo").value(pTargetRPO, registry.Value{Type: registry.Duration, Duration: b.Data.Targets.RPO})
			}
			if b.Data.Targets.RTO > 0 {
				t.key("rto").value(pTargetRTO, registry.Value{Type: registry.Duration, Duration: b.Data.Targets.RTO})
			}
			t.close()
		}
		d.close()
	}
	x.close()
}

// canonicalRelative is an instant, or an offset written "+30d".
func canonicalRelative(rel bool, off time.Duration, t time.Time) string {
	if rel {
		return "+" + registry.DurationText(off)
	}
	return registry.InstantText(t)
}

// params writes a parameter block as an object of its own.
func (e *encoder) params(s registry.Spec, b registry.Block) {
	o := e.open()
	e.fields(o, s, b)
	o.close()
}

// fields writes a block's parameters into an open object, in specification
// order, leaving out an absent optional parameter without a default, and a
// parameter left out at its default (registry.Param.OmitDefault) when it
// holds it.
func (e *encoder) fields(o *object, s registry.Spec, b registry.Block) {
	for _, p := range s {
		if v, ok := b[p.Name]; ok && !e.atDefault(p, v) {
			o.key(p.Name).value(p, v)
		}
	}
}

// atDefault reports whether a parameter left out at its default holds it:
// whether its value and its default write the same text.
// @spec-link [[rule_more_boxes_changes_nothing_for_old_games]]
func (e *encoder) atDefault(p registry.Param, v registry.Value) bool {
	def, ok := p.DefaultValue()
	if !p.OmitDefault || !ok {
		return false
	}
	text := func(v registry.Value) string {
		x := &encoder{reg: e.reg}
		x.value(p, v)
		return x.b.String()
	}
	return text(v) == text(def)
}

func (e *encoder) value(p registry.Param, v registry.Value) {
	switch p.Type {
	case registry.Integer:
		e.int(v.Int)
	case registry.Decimal:
		e.str(registry.DecimalText(v.Decimal))
	case registry.Money:
		e.str(registry.MoneyText(v.Money))
	case registry.Duration:
		e.str(registry.DurationText(v.Duration))
	case registry.Instant:
		e.str(canonicalRelative(v.Relative, v.Offset, v.Instant))
	case registry.Identifier, registry.Enum, registry.Text:
		e.str(v.Text)
	case registry.UTCOffset:
		e.str(registry.FormatUTCOffset(v.UTCOffset))
	case registry.Boolean:
		e.boolean(v.Bool)
	default:
		e.composite(p, v)
	}
}

// composite writes a value whose JSON is an object or a list (or, for a
// range whose ends are equal, a single duration).
func (e *encoder) composite(p registry.Param, v registry.Value) {
	switch p.Type {
	case registry.DurationOrRange:
		e.durationOrRange(v.Range)
	case registry.Period:
		o := e.open()
		o.key("from").str(canonicalRelative(v.Period.FromRel, v.Period.FromOffset, v.Period.From))
		o.key("to").str(canonicalRelative(v.Period.ToRel, v.Period.ToOffset, v.Period.To))
		o.close()
	case registry.Record:
		e.params(p.Fields, v.Record)
	case registry.ObjectiveDef:
		e.objective(v.Objective)
	case registry.EffectList:
		e.list(len(v.Effects), func(i int) {
			ef := v.Effects[i]
			x := e.open()
			x.key("kind").str(ef.Kind)
			e.fields(x, spec(e, e.reg.Effects, ef.Kind), ef.Params)
			x.close()
		})
	case registry.List:
		if p.Fields != nil {
			e.list(len(v.Blocks), func(i int) { e.params(p.Fields, v.Blocks[i]) })
		} else {
			e.list(len(v.Items), func(i int) { e.value(*p.Elem, v.Items[i]) })
		}
	default:
		e.fail(fmt.Errorf("scenario: canonical JSON: parameter %q: type %v", p.Name, p.Type))
	}
}

// durationOrRange writes a duration range: a single duration when its ends
// are equal, else an object with its two ends.
func (e *encoder) durationOrRange(r registry.DurationRange) {
	if r.From == r.To {
		e.str(registry.DurationText(r.From))
		return
	}
	o := e.open()
	o.key("from").str(registry.DurationText(r.From))
	o.key("to").str(registry.DurationText(r.To))
	o.close()
}

// objective writes an objective: its kind, then its parameters in the
// objective's specification order.
func (e *encoder) objective(ov *registry.ObjectiveValue) {
	x := e.open()
	x.key("kind").str(ov.Kind)
	var ps registry.Spec
	if o, err := e.reg.Objectives.Lookup(ov.Kind); err != nil {
		e.fail(fmt.Errorf("scenario: canonical JSON: %w", err))
	} else {
		ps = registry.RelativeObjectiveParams(o)
	}
	x.key("params").params(ps, ov.Params)
	x.close()
}

// hardware writes the hardware block (MS v0.4 §7.4). Each of its fields is
// written only when it departs from its default; models and sites always.
// Every model is written resolved, in full, as an inline model with no use,
// so that the text loads with no catalogue (MS v0.4 §7.2).
//
// @spec-link [[specification_scenario_hardware_resolution]]
// @spec-link [[rule_hardware_models_resolved_into_scenario]]
func (e *encoder) hardware(s *Scenario) {
	h := s.Hardware
	o := e.open()
	if h.Preset != pPreset.Default {
		o.key("preset").str(h.Preset)
	}
	if len(h.Disclose) > 0 {
		o.key("disclose").strings(h.Disclose)
	}
	if h.PlayerAt != pPlayerAt.Default {
		o.key("player_at").str(h.PlayerAt)
	}
	o.key("models").list(len(h.Models), func(i int) { e.model(h.Models[i]) })
	o.key("sites").list(len(h.Sites), func(i int) { e.site(s, h.Sites[i]) })
	o.close()
}

// model writes a resolved model: its kind's fields in the order of
// hardware.Spec, then the shop's mark and reason when given; a model's
// shown is its default, never written.
func (e *encoder) model(m PartModel) {
	o := e.open()
	if kind, err := e.reg.PartKinds.Lookup(m.Kind); err != nil {
		e.fail(fmt.Errorf("scenario: canonical JSON: model %q: %w", m.ID, err))
	} else {
		e.fields(o, hardware.Spec(kind), modelBlock(m.Model))
	}
	if m.Shop != "" && m.Shop != ShopShown {
		o.key("shop").str(m.Shop)
	}
	if m.Reason != "" {
		o.key("reason").str(m.Reason)
	}
	o.close()
}

func (e *encoder) site(s *Scenario, st Site) {
	o := e.open()
	o.key("id").str(st.ID)
	o.key("kind").str(st.Kind)
	o.key("label").str(st.Label)
	o.key("utc_offset").str(registry.FormatUTCOffset(st.UTCOffset))
	if st.BusinessHours != DefaultBusinessHours {
		x := o.key("business_hours").open()
		x.key("from").str(clockText(st.BusinessHours.From))
		x.key("to").str(clockText(st.BusinessHours.To))
		x.close()
	}
	t := o.key("travel").open()
	t.key("time").str(registry.DurationText(st.Travel.Time))
	t.key("cost").str(registry.MoneyText(st.Travel.Cost))
	t.close()
	for _, c := range []struct {
		key  string
		cost *money.Amount
	}{{"remote_hands", st.RemoteHands}, {"contractor", st.Contractor}} {
		if c.cost != nil {
			x := o.key(c.key).open()
			x.key("cost").str(registry.MoneyText(*c.cost))
			x.close()
		}
	}
	if l := st.Landlord; l != nil && *l != defaultLandlord(st.Label) {
		x := o.key("landlord").open()
		x.key("label").str(l.Label)
		r := x.key("repair").open()
		r.key("clock").str(l.Repair.Clock)
		r.key("hours").int(l.Repair.Hours)
		r.close()
		x.close()
	}
	if len(st.Parts) > 0 {
		o.key("parts").list(len(st.Parts), func(i int) { e.part(s, st.Parts[i]) })
	}
	if len(st.Spares) > 0 {
		x := o.key("spares").open()
		for _, sp := range st.Spares {
			x.key(sp.Model).int(sp.Count)
		}
		x.close()
	}
	if len(st.Sensors) > 0 {
		o.key("sensors").strings(st.Sensors)
	}
	o.close()
}

// part writes a part, its install date only when before the start.
func (e *encoder) part(s *Scenario, p Part) {
	o := e.open()
	o.key("id").str(p.ID)
	o.key("model").str(p.Model)
	if !p.Installed.Equal(s.Start) {
		o.key("installed").str(registry.InstantText(p.Installed))
	}
	o.close()
}

func (e *encoder) boxHardware(s *Scenario, h *BoxHardware) {
	o := e.open()
	a := o.key("array").open()
	a.key("level").str(h.Array.Level)
	a.key("disks").list(len(h.Array.Disks), func(i int) { e.part(s, h.Array.Disks[i]) })
	a.close()
	o.key("psus").list(len(h.PSUs), func(i int) { e.part(s, h.PSUs[i]) })
	if h.Enclosure != nil {
		o.key("enclosure").part(s, *h.Enclosure)
	}
	if len(h.Removable) > 0 {
		o.key("removable_disks").list(len(h.Removable), func(i int) { e.part(s, h.Removable[i]) })
	}
	if h.Support != "" {
		o.key("support").str(h.Support)
	}
	if def, _ := registry.ParseDuration(pReinstall.Default); h.ReinstallTime != def {
		o.key("reinstall_time").str(registry.DurationText(h.ReinstallTime))
	}
	o.close()
}

// clockText writes minutes after midnight as HH:MM.
func clockText(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }
