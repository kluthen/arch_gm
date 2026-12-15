package scenario

// @spec-link [[specification_scenario_policies]]
// @spec-link [[rule_policy_targets]]
// @spec-link [[rule_policy_kinds]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/registry"
)

// PolicyRef is a policy the game holds, as the offer reads it.
type PolicyRef struct {
	ID, What, Kind string
}

// PolicyChoice is one what a policy may protect, with the kinds, methods,
// targets and test boxes set_policy accepts for it (MS v0.5 §21.3, D542),
// read from the same checks. Source is the box holding what is protected,
// followed through copies, −1 for none.
type PolicyChoice struct {
	What     string
	Source   int
	Kinds    []string
	Methods  []string
	Where    []string
	TestInto []string
}

// follow gives the box holding what: a data's, an image's, or, for the copies
// of a policy, the box holding what that policy protects; −1 for none.
func (w policyWorld) follow(what string) int {
	for depth := 0; depth <= registry.MaxPolicies; depth++ {
		prefix, ref, ok := registry.SplitRef(what, registry.WhatData, registry.WhatImage, registry.WhatCopies)
		if !ok {
			return -1
		}
		switch prefix {
		case registry.WhatData:
			return slices.IndexFunc(w.s.Architecture.Boxes, func(b Box) bool { return b.Data != nil && b.Data.ID == ref })
		case registry.WhatImage:
			return w.box(ref)
		}
		o, found := w.others[ref]
		if !found {
			return -1
		}
		what = o.What
	}
	return -1
}

// PolicyChoices are the whats a policy may protect now, in the offer's
// order (each data, each server's and database's image, each policy's
// copies), each with what set_policy accepts for it, given the policies
// the game holds in their order.
func (s *Scenario) PolicyChoices(reg *registry.Set, policies []PolicyRef) []PolicyChoice {
	others := map[string]registry.PolicySettings{}
	for _, p := range policies {
		others[p.ID] = registry.PolicySettings{What: p.What, Kind: p.Kind}
	}
	w := policyWorld{reg: reg, s: s, others: others}
	var out []PolicyChoice
	for _, b := range s.Architecture.Boxes {
		if b.Data != nil {
			out = append(out, w.choice(registry.WhatData+b.Data.ID, policies))
		}
	}
	for i, b := range s.Architecture.Boxes {
		if w.hasImage(i) {
			out = append(out, w.choice(registry.WhatImage+b.ID, policies))
		}
	}
	for _, p := range policies {
		out = append(out, w.choice(registry.WhatCopies+p.ID, policies))
	}
	return out
}

func (w policyWorld) choice(what string, policies []PolicyRef) PolicyChoice {
	c := PolicyChoice{What: what, Source: w.follow(what), Kinds: []string{registry.PolicyFull}, Methods: []string{registry.MethodImage}}
	if prefix, _, _ := registry.SplitRef(what, registry.WhatData); prefix != "" {
		c.Kinds = append(c.Kinds, registry.PolicyIncremental)
		if slices.ContainsFunc(policies, func(p PolicyRef) bool { return p.What == what && p.Kind != registry.PolicyContinuous }) {
			c.Kinds = append(c.Kinds, registry.PolicyContinuous)
		}
		c.Methods = append(c.Methods, registry.MethodDump)
	}
	// The own box of a policy's copies is none: the check's source is −1.
	own := c.Source
	if prefix, _, _ := registry.SplitRef(what, registry.WhatCopies); prefix != "" {
		own = -1
	}
	c.Where = w.targets(own)
	c.TestInto = w.testBoxes(c.Source)
	return c
}

// targets are the targets set_policy accepts, in the design's order: object
// storage boxes, database boxes other than the source (own), the source's
// own box, then removable.<box> for every site box.
func (w policyWorld) targets(own int) []string {
	var stores, databases []string
	for i, b := range w.s.Architecture.Boxes {
		if i == own {
			continue
		}
		if prof := w.profile(i); prof.Data {
			databases = append(databases, b.ID)
		} else if prof.Space {
			stores = append(stores, b.ID)
		}
	}
	out := append(stores, databases...)
	if own >= 0 {
		out = append(out, w.s.Architecture.Boxes[own].ID)
	}
	for _, b := range w.s.Architecture.Boxes {
		if b.Site != "" {
			out = append(out, registry.WhereRemovable+b.ID)
		}
	}
	return out
}

// testBoxes are the boxes of the source's kind, not the source.
func (w policyWorld) testBoxes(src int) []string {
	if src < 0 {
		return nil
	}
	var out []string
	for i, b := range w.s.Architecture.Boxes {
		if i != src && b.Kind == w.s.Architecture.Boxes[src].Kind {
			out = append(out, b.ID)
		}
	}
	return out
}
