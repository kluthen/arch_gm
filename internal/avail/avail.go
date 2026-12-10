// Package avail computes what the player may do now (MS §13.3): the
// actions listing, the intersection of the build's action registry, the
// scenario's availability and each action's precondition, read from nothing
// the player cannot see. Every client gets the same listing, and the
// session checks a submitted action against it.
package avail

// @spec-link [[module_availability]]
// @spec-link [[entity_actions_listing]]
// @spec-link [[rule_availability_three_layers]]
// @spec-link [[rule_preconditions_depend_on_visible_state]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_resize_action]]
// @spec-link [[req_visibility_and_availability]]
// @spec-link [[rule_listing_target_kind]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[specification_offer_answer_actions]]
// @spec-link [[specification_availability_state]]
// @spec-link [[rule_rebuild_array_action]]

import (
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// API is the listing's version.
const API = 1

// sizeParam is the name of the parameter whose values are the sizes the
// scenario allows for the target box: resize's, found by its name, as the
// scenario loader's checks find theirs.
const sizeParam = "size"

// Listing is the actions listing (entity_actions_listing). Its fields are in
// the JSON's key order.
type Listing struct {
	API        int            `json:"api"`
	Tick       int64          `json:"tick"`
	Actions    []ListedAction `json:"actions"`
	MoreLocked bool           `json:"more_locked"`
}

// ListedAction is one action the player may take now, with the choices its
// parameters take.
type ListedAction struct {
	Kind       string                 `json:"kind"`
	Target     string                 `json:"target"`
	TargetKind string                 `json:"target_kind"`
	Label      string                 `json:"label"`
	Params     map[string]ParamChoice `json:"params"`
}

// The target kinds of a listed action (MS v0.3 §11).
const (
	TargetBox   = "box"
	TargetOffer = "offer"
)

// ParamChoice describes a parameter: an enum with its values, or any other
// parameter by its registry type's name.
type ParamChoice struct {
	Type   string `json:"type"`
	Values []Size `json:"values,omitempty"`
}

// Size is a size object, a size enum's value.
type Size struct {
	ID            string `json:"id"`
	VCPU          int64  `json:"vcpu"`
	RAMMB         int64  `json:"ram_mb"`
	DiskGB        int64  `json:"disk_gb"`
	PricePerMonth string `json:"price_per_month"`
}

// List gives the actions listing of game g, played from scenario sc with
// the build's registry set, at the tick the game is at, from the game's
// availability. Boxes come in scenario order and, on each, the box kinds in
// the availability's order; then the open offers in opening order and, on
// each, the answer kinds in the availability's order. It reads of the
// state only whether the player's own action is in progress on a box (an
// array action: their own rebuild or reinstall, on site boxes only), the
// box's current size and which offers are open.
func List(g *sim.Game, sc *scenario.Scenario, set *registry.Set) Listing {
	l := Listing{API: API, Tick: g.Tick(), Actions: []ListedAction{}}
	kinds := g.AvailableActions()
	// An answer to an offer never counts as locked: a scenario that can open
	// an offer lists both answers (stage 3), and one that cannot has nothing
	// to answer, so a v0.1 scenario's listing stays as it was. Nor does an
	// array action in a scenario without a hardware block, which has no
	// array to act on.
	for _, e := range set.Actions.Entries() {
		if isAnswer(e.Impl) || (isArrayAction(e.Impl) && sc.Hardware == nil) {
			continue
		}
		if !slices.Contains(kinds, e.Name) {
			l.MoreLocked = true
		}
	}
	for i, b := range sc.Architecture.Boxes {
		own := g.OwnActionInProgress(i)
		for _, kind := range kinds {
			entry, err := set.Actions.Lookup(kind)
			if err != nil || isAnswer(entry.Impl) {
				continue
			}
			if isArrayAction(entry.Impl) {
				if !g.SiteBox(i) || !entry.Impl.Available(g.OwnWorkInProgress(i)) {
					continue
				}
			} else if !entry.Impl.Available(own) {
				continue
			}
			a := ListedAction{Kind: kind, Target: b.ID, TargetKind: TargetBox, Label: label(kind, b.Label), Params: map[string]ParamChoice{}}
			listed := true
			for _, p := range entry.Params {
				if p.Name == sizeParam && p.Type == registry.Identifier {
					values := sizes(sc, g.AvailableSizes(i), g.BoxSize(i))
					if len(values) == 0 {
						listed = false
						break
					}
					a.Params[p.Name] = ParamChoice{Type: registry.Enum.String(), Values: values}
					continue
				}
				a.Params[p.Name] = ParamChoice{Type: p.Type.String()}
			}
			if listed {
				l.Actions = append(l.Actions, a)
			}
		}
	}
	for _, o := range g.Offers() {
		if o.Status != sim.OfferOpen {
			continue
		}
		for _, kind := range kinds {
			if entry, err := set.Actions.Lookup(kind); err == nil && isAnswer(entry.Impl) {
				l.Actions = append(l.Actions, ListedAction{Kind: kind, Target: o.ID, TargetKind: TargetOffer,
					Label: label(kind, o.Title), Params: map[string]ParamChoice{}})
			}
		}
	}
	return l
}

// isAnswer reports whether an action answers an offer rather than acting
// on a box.
func isAnswer(a registry.Action) bool {
	_, ok := a.(registry.OfferAction)
	return ok
}

// isArrayAction reports whether an action acts on a site box's array.
func isArrayAction(a registry.Action) bool {
	_, ok := a.(registry.ArrayAction)
	return ok
}

// Find gives the listed action of that kind on that target, or false.
func (l Listing) Find(kind, target string) (ListedAction, bool) {
	for _, a := range l.Actions {
		if a.Kind == kind && a.Target == target {
			return a, true
		}
	}
	return ListedAction{}, false
}

// label is the kind's name with its first letter in upper case, a space,
// then the target's label, a box's or an offer's title: Restart App server.
func label(kind, target string) string {
	return strings.ToUpper(kind[:1]) + kind[1:] + " " + target
}

// sizes is the enum of the allowed sizes, in that list's order, without the
// box's current size.
func sizes(sc *scenario.Scenario, allowed []string, current string) []Size {
	var out []Size
	for _, id := range allowed {
		if id == current {
			continue
		}
		for _, z := range sc.Catalogue.Sizes {
			if z.ID == id {
				out = append(out, Size{ID: z.ID, VCPU: z.VCPU, RAMMB: z.RAMMB, DiskGB: z.DiskGB, PricePerMonth: z.PricePerMonth.Display()})
			}
		}
	}
	return out
}
