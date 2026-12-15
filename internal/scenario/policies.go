package scenario

// @spec-link [[specification_scenario_policies]]
// @spec-link [[rule_backup_policy]]
// @spec-link [[rule_policy_kinds]]
// @spec-link [[rule_policy_targets]]
// @spec-link [[rule_retention_and_lock]]
// @spec-link [[rule_dump_or_image_method]]
// @spec-link [[rule_what_a_backup_holds]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/registry"
)

// Policy is a backup policy of the starting state (MS v0.5 §13): its id,
// its checked block as the policies list writes it (id, settings with
// their defaults filled, copies), and the copies it has at the start.
type Policy struct {
	ID     string
	Block  registry.Block
	Copies []StartCopy
}

// StartCopy is a copy a policy has made before the start: a full copy at
// its point in time, kept at one of its targets; GB is its size, 0 when
// the file leaves it to the size of what it protects at the start.
type StartCopy struct {
	At     time.Time
	Target string
	GB     float64
}

// Settings are the policy's settings.
func (p Policy) Settings() registry.PolicySettings { return registry.ReadPolicy(p.Block) }

// policy reads one policy of the policies list.
func (d *decoder) policy(n *Node) Policy {
	var p Policy
	f := d.mapping(n)
	if f == nil {
		return p
	}
	p.Block = d.block(registry.PolicyItemFields(), n, n.Path(), f)
	p.ID = p.Block[registry.PolicyID].Text
	for _, c := range p.Block[registry.PolicyCopies].Blocks {
		p.Copies = append(p.Copies, StartCopy{At: c[registry.PolicyCopyAt].Instant,
			Target: c[registry.PolicyCopyTarget].Text, GB: c[registry.PolicyCopyGB].Decimal})
	}
	return p
}

// PolicyProblem is why a policy's settings are refused: the setting it
// names (where[1] for a list item) and why.
type PolicyProblem struct {
	Field string
	Code  string
	Msg   string
}

// policyWorld is what a policy's settings are checked against: the
// scenario's boxes, data and sites, and the other policies by id.
type policyWorld struct {
	reg    *registry.Set
	s      *Scenario
	others map[string]registry.PolicySettings
}

// CheckPolicy checks a policy's settings against the scenario and the
// other policies (others, by id, without id itself), as stage 3 checks the
// file's and set_policy its parameters: the first problem, or nil.
func (s *Scenario) CheckPolicy(reg *registry.Set, id string, p registry.PolicySettings,
	others map[string]registry.PolicySettings) *PolicyProblem {
	w := policyWorld{reg: reg, s: s, others: others}
	return w.check(id, p)
}

func (w policyWorld) check(id string, p registry.PolicySettings) *PolicyProblem {
	src, what, pr := w.what(id, p)
	if pr != nil {
		return pr
	}
	for _, check := range []func() *PolicyProblem{
		func() *PolicyProblem { return w.kind(id, p, what) },
		func() *PolicyProblem { return w.schedule(p, what) },
		func() *PolicyProblem { return w.where(p, src) },
		func() *PolicyProblem { return w.extras(p, src) },
	} {
		if pr := check(); pr != nil {
			return pr
		}
	}
	return nil
}

func problem(field, code, format string, args ...any) *PolicyProblem {
	return &PolicyProblem{Field: field, Code: code, Msg: fmt.Sprintf(format, args...)}
}

// what checks what the policy protects, and gives its source box (−1 for
// another policy's copies) and its prefix.
func (w policyWorld) what(id string, p registry.PolicySettings) (int, string, *PolicyProblem) {
	f := registry.PolicyWhat
	prefix, ref, ok := registry.SplitRef(p.What, registry.WhatData, registry.WhatImage, registry.WhatCopies)
	if !ok {
		return -1, "", problem(f, CodeBadValue, "%q is not data.<id>, image.<box> or copies.<policy>", p.What)
	}
	switch prefix {
	case registry.WhatData:
		for i, b := range w.s.Architecture.Boxes {
			if b.Data != nil && b.Data.ID == ref {
				return i, prefix, nil
			}
		}
		return -1, "", problem(f, CodeUnknownReference, "no box holds the data %q", ref)
	case registry.WhatImage:
		i := w.box(ref)
		if i < 0 {
			return -1, "", problem(f, CodeUnknownReference, "no box %q", ref)
		}
		if !w.hasImage(i) {
			return -1, "", problem(f, CodeBadValue, "the box %q is a %s: only a server or a database has an image", ref, w.s.Architecture.Boxes[i].Kind)
		}
		return i, prefix, nil
	}
	if ref == id {
		return -1, "", problem(f, CodeBadValue, "a policy does not copy its own copies")
	}
	if _, ok := w.others[ref]; !ok {
		return -1, "", problem(f, CodeUnknownReference, "no policy %q", ref)
	}
	return -1, prefix, nil
}

// kind checks the kind against what is protected: an image or copies are
// full; a continuous policy needs a full or incremental policy on the same
// data before it.
func (w policyWorld) kind(id string, p registry.PolicySettings, what string) *PolicyProblem {
	f := registry.PolicyKind
	switch {
	case what != registry.WhatData && p.Kind != registry.PolicyFull:
		return problem(f, CodeBadValue, "a policy on an image or on copies is full, not %s", p.Kind)
	case p.Kind == registry.PolicyContinuous:
		for _, o := range sortedIDs(w.others) {
			q := w.others[o]
			if o != id && q.What == p.What && q.Kind != registry.PolicyContinuous {
				return nil
			}
		}
		return problem(f, CodeBadValue, "a continuous policy needs a full or incremental policy on %s before it", p.What)
	}
	return nil
}

// schedule checks full_every, method, every and at.
func (w policyWorld) schedule(p registry.PolicySettings, what string) *PolicyProblem {
	incremental, continuous := p.Kind == registry.PolicyIncremental, p.Kind == registry.PolicyContinuous
	switch {
	case incremental && p.FullEvery == 0:
		return problem(registry.PolicyFullEvery, CodeMissingField, "an incremental policy takes full_every")
	case !incremental && p.FullEvery != 0:
		return problem(registry.PolicyFullEvery, CodeBadValue, "full_every goes with an incremental policy only")
	case p.Method == registry.MethodDump && what != registry.WhatData:
		return problem(registry.PolicyMethod, CodeBadValue, "a dump is of a database's data only")
	case !continuous && p.Every == 0:
		return problem(registry.PolicyEvery, CodeMissingField, "a %s policy takes every", p.Kind)
	case continuous && p.Every != 0:
		return problem(registry.PolicyEvery, CodeBadValue, "a continuous policy ships as it goes: it takes no every")
	case !validAt(p):
		return problem(registry.PolicyAt, CodeBadValue, "at is a UTC time of day, HH:MM from 00:00 to 23:59")
	}
	return nil
}

// where checks the targets: distinct, each an object storage box, a
// database box, the source's own box or removable.<box> on a site box.
func (w policyWorld) where(p registry.PolicySettings, src int) *PolicyProblem {
	if p.Kind == registry.PolicyContinuous && len(p.Where) > 1 {
		return problem(registry.PolicyWhere, CodeBadValue, "a continuous policy ships to one target, not %d", len(p.Where))
	}
	for k, t := range p.Where {
		f := fmt.Sprintf("%s[%d]", registry.PolicyWhere, k)
		if slices.Index(p.Where, t) < k {
			return problem(f, CodeDuplicateID, "the target %q is given twice", t)
		}
		if _, box, ok := registry.SplitRef(t, registry.WhereRemovable); ok {
			i := w.box(box)
			switch {
			case i < 0:
				return problem(f, CodeUnknownReference, "no box %q", box)
			case w.s.Architecture.Boxes[i].Site == "":
				return problem(f, CodeBadValue, "the box %q is in the cloud: removable disks are a site box's", box)
			}
			continue
		}
		i := w.box(t)
		if i < 0 {
			return problem(f, CodeUnknownReference, "no box %q", t)
		}
		if prof := w.profile(i); i != src && !prof.Data && !(prof.Space && !prof.Data) {
			return problem(f, CodeBadValue, "the box %q keeps no copies: a target is object storage, a database, the source's own box or removable.<box>", t)
		}
	}
	return nil
}

// extras checks the object lock, testing and carrying.
func (w policyWorld) extras(p registry.PolicySettings, src int) *PolicyProblem {
	removable, stores := false, false
	for _, t := range p.Where {
		if _, _, ok := registry.SplitRef(t, registry.WhereRemovable); ok {
			removable = true
		} else if i := w.box(t); i >= 0 && w.profile(i).Space && !w.profile(i).Data {
			stores = true
		}
	}
	switch {
	case p.ObjectLock != 0 && !stores:
		return problem(registry.PolicyObjectLock, CodeBadValue, "an object lock needs an object storage target")
	case p.CarryTo != "" && !removable:
		return problem(registry.PolicyCarryTo, CodeBadValue, "carry_to needs a removable target")
	case p.CarryTo != "" && !w.site(p.CarryTo):
		return problem(registry.PolicyCarryTo, CodeUnknownReference, "no site %q", p.CarryTo)
	}
	return w.testing(p, src)
}

// testing checks test_every and test_into: together, into a box other
// than the source, of its kind; for the copies of a policy, the source is
// the box holding what that policy protects (MS v0.5 §21.3, D542).
func (w policyWorld) testing(p registry.PolicySettings, src int) *PolicyProblem {
	if src < 0 {
		src = w.follow(p.What)
	}
	if (p.TestEvery != 0) != (p.TestInto != "") {
		return problem(registry.PolicyTestInto, CodeMissingField, "test_every and test_into go together")
	}
	if p.TestInto == "" {
		return nil
	}
	i := w.box(p.TestInto)
	switch {
	case i < 0:
		return problem(registry.PolicyTestInto, CodeUnknownReference, "no box %q", p.TestInto)
	case i == src:
		return problem(registry.PolicyTestInto, CodeBadValue, "a test restores into another box than the source")
	case src >= 0 && w.s.Architecture.Boxes[i].Kind != w.s.Architecture.Boxes[src].Kind:
		return problem(registry.PolicyTestInto, CodeBadValue, "a test restores into a %s, the source's kind", w.s.Architecture.Boxes[src].Kind)
	}
	return nil
}

// validAt tells whether the settings' at was read: ReadPolicy leaves a
// time it cannot read at −1.
func validAt(p registry.PolicySettings) bool { return p.At >= 0 }

func (w policyWorld) box(id string) int {
	return slices.IndexFunc(w.s.Architecture.Boxes, func(b Box) bool { return b.ID == id })
}

func (w policyWorld) site(id string) bool {
	return w.s.Hardware != nil && slices.ContainsFunc(w.s.Hardware.Sites, func(s Site) bool { return s.ID == id })
}

func (w policyWorld) profile(i int) registry.Profile {
	e, err := w.reg.Components.Lookup(w.s.Architecture.Boxes[i].Kind)
	if err != nil || e.Impl == nil {
		return registry.Profile{}
	}
	return e.Impl.Profile()
}

// hasImage tells whether box i's kind has an image: its parameters have
// image_gb.
func (w policyWorld) hasImage(i int) bool {
	_, ok := w.s.Architecture.Boxes[i].Params[registry.ImageGB]
	return ok
}

func sortedIDs[T any](m map[string]T) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// policies checks the file's policies (stage 3): at most 16, their ids
// unique and not reserved, each one's settings, and its starting copies
// before the start, within the retention and at one of its targets.
func (c *semantics) policies() {
	ps := c.s.Policies
	if len(ps) > registry.MaxPolicies {
		c.add("policies", CodeOutOfRange, fmt.Sprintf("%d policies: at most %d", len(ps), registry.MaxPolicies))
	}
	var ids, paths []string
	all := map[string]registry.PolicySettings{}
	for i, p := range ps {
		ids, paths = append(ids, p.ID), append(paths, fmt.Sprintf("policies[%d].id", i))
		all[p.ID] = p.Settings()
	}
	c.idBlock(map[string]string{}, ids, paths)
	w := policyWorld{reg: c.reg, s: c.s, others: all}
	for i, p := range ps {
		base := fmt.Sprintf("policies[%d]", i)
		set := p.Settings()
		if pr := w.check(p.ID, set); pr != nil {
			c.add(base+"."+pr.Field, pr.Code, pr.Msg)
			continue
		}
		for k, cp := range p.Copies {
			at := fmt.Sprintf("%s.copies[%d]", base, k)
			switch {
			case !cp.At.Before(c.s.Start):
				c.add(at+".at", CodeInstantOutside, "a starting copy is made before the start")
			case cp.At.Before(c.s.Start.Add(-set.Retention)):
				c.add(at+".at", CodeInstantOutside, "a starting copy older than the retention is already deleted")
			case !slices.Contains(set.Where, cp.Target):
				c.add(at+".target", CodeUnknownReference, fmt.Sprintf("%q is not one of the policy's targets", cp.Target))
			}
		}
	}
}
