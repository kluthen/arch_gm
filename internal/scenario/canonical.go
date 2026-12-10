package scenario

// @spec-link [[specification_scenario_canonical_json]]
// @spec-link [[rule_scenario_canonical_json]]

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// Canonical returns the scenario's canonical JSON: compact UTF-8, keys in
// schema order (a typed entry's fixed fields, then its parameters in its
// registry entry's order), defaults filled in, integers as JSON integers
// and every other number as a decimal string, no trailing newline. Loading
// it gives the same scenario. The registries are the ones it was loaded
// against; an entry they lack is an error.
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
	o.key("start").str(canonicalInstant(s.Start))
	o.key("end").str(canonicalInstant(s.End))
	o.key("currency").str(s.Currency)
	o.key("briefing").str(s.Briefing)
	o.key("gm_notes").str(s.GMNotes)

	c := o.key("catalogue").open()
	c.key("sizes").list(len(s.Catalogue.Sizes), func(i int) {
		z := s.Catalogue.Sizes[i]
		x := e.open()
		x.key("id").str(z.ID)
		x.key("for").str(z.For)
		x.key("vcpu").int(z.VCPU)
		x.key("ram_mb").int(z.RAMMB)
		x.key("disk_gb").int(z.DiskGB)
		x.key("price_per_month").str(canonicalMoney(z.PricePerMonth))
		x.close()
	})
	c.close()

	a := o.key("architecture").open()
	a.key("boxes").list(len(s.Architecture.Boxes), func(i int) {
		b := s.Architecture.Boxes[i]
		x := e.open()
		x.key("id").str(b.ID)
		x.key("kind").str(b.Kind)
		x.key("label").str(b.Label)
		x.key("size").str(b.Size)
		x.key("params").params(spec(e, e.reg.Components, b.Kind), b.Params)
		x.close()
	})
	a.key("lines").list(len(s.Architecture.Lines), func(i int) {
		l := s.Architecture.Lines[i]
		x := e.open()
		x.key("from").str(l.From)
		x.key("to").str(l.To)
		x.close()
	})
	a.close()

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
	ec.key("starting_cash").str(canonicalMoney(s.Economy.StartingCash))
	ec.key("overdraft").str(canonicalMoney(s.Economy.Overdraft))
	ec.key("recurring_expenses").list(len(s.Economy.RecurringExpenses), func(i int) {
		x := e.open()
		ex := s.Economy.RecurringExpenses[i]
		x.key("id").str(ex.ID)
		x.key("label").str(ex.Label)
		x.key("amount").str(canonicalMoney(ex.Amount))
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
			t.key(TimingAt).str(canonicalInstant(ev.Timing.At))
		case TimingWindow:
			w := t.key(TimingWindow).open()
			w.key("from").str(canonicalInstant(ev.Timing.Window.From))
			w.key("to").str(canonicalInstant(ev.Timing.Window.To))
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

// canonicalRelative is an instant, or an offset written "+30d".
func canonicalRelative(rel bool, off time.Duration, t time.Time) string {
	if rel {
		return "+" + canonicalDuration(off)
	}
	return canonicalInstant(t)
}

// params writes a parameter block as an object of its own.
func (e *encoder) params(s registry.Spec, b registry.Block) {
	o := e.open()
	e.fields(o, s, b)
	o.close()
}

// fields writes a block's parameters into an open object, in specification
// order, leaving out an absent optional parameter without a default.
func (e *encoder) fields(o *object, s registry.Spec, b registry.Block) {
	for _, p := range s {
		if v, ok := b[p.Name]; ok {
			o.key(p.Name).value(p, v)
		}
	}
}

func (e *encoder) value(p registry.Param, v registry.Value) {
	switch p.Type {
	case registry.Integer:
		e.int(v.Int)
	case registry.Decimal:
		e.str(canonicalDecimal(v.Decimal))
	case registry.Money:
		e.str(canonicalMoney(v.Money))
	case registry.Duration:
		e.str(canonicalDuration(v.Duration))
	case registry.Instant:
		e.str(canonicalRelative(v.Relative, v.Offset, v.Instant))
	case registry.Identifier, registry.Enum, registry.Text:
		e.str(v.Text)
	case registry.UTCOffset:
		e.str(registry.FormatUTCOffset(v.UTCOffset))
	case registry.Period:
		o := e.open()
		o.key("from").str(canonicalRelative(v.Period.FromRel, v.Period.FromOffset, v.Period.From))
		o.key("to").str(canonicalRelative(v.Period.ToRel, v.Period.ToOffset, v.Period.To))
		o.close()
	case registry.Record:
		e.params(p.Fields, v.Record)
	case registry.ObjectiveDef:
		x := e.open()
		x.key("kind").str(v.Objective.Kind)
		var ps registry.Spec
		if o, err := e.reg.Objectives.Lookup(v.Objective.Kind); err != nil {
			e.fail(fmt.Errorf("scenario: canonical JSON: %w", err))
		} else {
			ps = registry.RelativeObjectiveParams(o)
		}
		x.key("params").params(ps, v.Objective.Params)
		x.close()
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
