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
	Kind   string                 `json:"kind"`
	Target string                 `json:"target"`
	Label  string                 `json:"label"`
	Params map[string]ParamChoice `json:"params"`
}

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
// the build's registry set, at the tick the game is at. Boxes come in
// scenario order and, on each, the kinds in availability.actions' order.
// It reads of the state only whether the player's own action is in progress
// on a box and the box's current size.
func List(g *sim.Game, sc *scenario.Scenario, set *registry.Set) Listing {
	l := Listing{API: API, Tick: g.Tick(), Actions: []ListedAction{}}
	for _, name := range set.Actions.Names() {
		if !slices.Contains(sc.Availability.Actions, name) {
			l.MoreLocked = true
		}
	}
	for i, b := range sc.Architecture.Boxes {
		own := g.OwnActionInProgress(i)
		for _, kind := range sc.Availability.Actions {
			entry, err := set.Actions.Lookup(kind)
			if err != nil || !entry.Impl.Available(own) {
				continue
			}
			a := ListedAction{Kind: kind, Target: b.ID, Label: label(kind, b.Label), Params: map[string]ParamChoice{}}
			listed := true
			for _, p := range entry.Params {
				if p.Name == sizeParam && p.Type == registry.Identifier {
					values := sizes(sc, b.ID, g.BoxSize(i))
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
	return l
}

// Find gives the listed action of that kind on that box, or false.
func (l Listing) Find(kind, target string) (ListedAction, bool) {
	for _, a := range l.Actions {
		if a.Kind == kind && a.Target == target {
			return a, true
		}
	}
	return ListedAction{}, false
}

// label is the kind's name with its first letter in upper case, a space,
// then the box's label: Restart App server.
func label(kind, box string) string {
	return strings.ToUpper(kind[:1]) + kind[1:] + " " + box
}

// sizes is the enum of the sizes availability.sizes allows for the box, in
// that list's order, without its current size.
func sizes(sc *scenario.Scenario, box, current string) []Size {
	var allowed []string
	for _, bs := range sc.Availability.Sizes {
		if bs.Box == box {
			allowed = bs.Sizes
		}
	}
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
