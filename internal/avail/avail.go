// Package avail computes what the player may do now (MS §13.3): the
// actions listing, the intersection of the build's action registry, the
// scenario's availability and each action's precondition, read from nothing
// the player cannot see. Every client gets the same listing, and the
// session checks a submitted action against it.
package avail

// @spec-link [[req_visibility_and_availability]]
// @spec-link [[rule_rebuild_array_action]]
// @spec-link [[req_hardware_repairs]]

import (
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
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
// @spec-link [[entity_actions_listing]]
type Listing struct {
	API        int            `json:"api"`
	Tick       int64          `json:"tick"`
	Actions    []ListedAction `json:"actions"`
	MoreLocked bool           `json:"more_locked"`
}

// ListedAction is one action the player may take now, with the choices its
// parameters take.
// @spec-link [[entity_actions_listing]]
type ListedAction struct {
	Kind       string                 `json:"kind"`
	Target     string                 `json:"target"`
	TargetKind string                 `json:"target_kind"`
	Label      string                 `json:"label"`
	Params     map[string]ParamChoice `json:"params"`
	// A repair ticket's (open_ticket): the part's supplier, the instant the
	// ticket would be expected by, opened now, and its cost with its note.
	Supplier   *Supplier `json:"supplier,omitempty"`
	ExpectedBy string    `json:"expected_by,omitempty"`
	Cost       string    `json:"cost,omitempty"`
	CostNote   string    `json:"cost_note,omitempty"`
	// DiskInUse is a resize's, on a box with a disk gauge: its disk in use
	// as the gauge's last reading gives it (MS v0.5 §21.3).
	DiskInUse *DiskInUse `json:"disk_in_use,omitempty"`
	// Restore is a restore's offer: the choices of its parameters on this
	// box (MS v0.5 §21.3, D484, D531).
	Restore *RestoreOffer `json:"restore,omitempty"`
	// Policy is set_policy's offer: exactly what it would accept now (MS
	// v0.5 §21.3, D542).
	Policy *PolicyOffer `json:"policy,omitempty"`
}

// PolicyOffer is set_policy's offer: each what the player may protect with
// what it may take, the sites a removable target may be carried to, the
// policy cap and whether the game holds that many.
//
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_set_policy_action]]
type PolicyOffer struct {
	Whats        []PolicyWhat `json:"whats"`
	Sites        []string     `json:"sites"`
	MaxPolicies  int          `json:"max_policies"`
	LimitReached bool         `json:"limit_reached"`
}

// PolicyWhat is a what a policy may protect (data.<id>, image.<box>,
// copies.<policy>) with the kinds, methods, targets (where, in the design's
// order) and test boxes it may take, and its source disk's rate in MB/s (the
// estimate's source_mb_s; null for none).
type PolicyWhat struct {
	What      string   `json:"what"`
	Kinds     []string `json:"kinds"`
	Methods   []string `json:"methods"`
	Where     []string `json:"where"`
	TestInto  []string `json:"test_into"`
	SourceMBs *float64 `json:"source_mb_s"`
}

// RestoreOffer is the choices of a box's restore: what it may restore, each
// with its copies, windows, modes and test boxes, and whether the box can be
// reinstalled (what: image.<box> alone). A box down for a lost array or for
// encryption has its image restore among the whats when a copy of its image
// looks usable.
//
// @spec-link [[specification_v05_durability_view]]
// @spec-link [[rule_restore_button]]
type RestoreOffer struct {
	Whats     []RestoreWhat `json:"whats"`
	Reinstall bool          `json:"reinstall"`

	ReinstallSeconds *int64 `json:"reinstall_seconds,omitempty"`
}

// RestoreWhat is a data a box holds, or the box's image, with what a restore
// of it may name: the modes that apply, the copies (by policy, at and from),
// each continuous policy's restorable window and the boxes that can take a
// test of it (a data's, never an image's).
type RestoreWhat struct {
	What    string          `json:"what"`
	Modes   []string        `json:"modes"`
	Copies  []RestoreCopy   `json:"copies"`
	Windows []RestoreWindow `json:"windows"`
	Tests   []string        `json:"tests"`
}

// RestoreCopy is a copy a restore may read: its policy, its target (from),
// its point in time (at) and size, its lock's end, its test outcome
// (untested, proved or failed; never whether it is usable) and, on a
// removable disk, the disk, the site it rests at and the site a courier
// carries it to.
type RestoreCopy struct {
	Policy      string  `json:"policy"`
	From        string  `json:"from"`
	At          string  `json:"at"`
	GB          float64 `json:"gb"`
	LockedUntil string  `json:"locked_until,omitempty"`
	Test        string  `json:"test"`
	Disk        string  `json:"disk,omitempty"`
	Site        string  `json:"site,omitempty"`
	CarriedTo   string  `json:"carried_to,omitempty"`
}

// RestoreWindow is a continuous policy's restorable window and the targets
// holding a full copy a point in time reads first (from).
type RestoreWindow struct {
	Policy  string   `json:"policy"`
	From    string   `json:"from"`
	To      string   `json:"to"`
	Targets []string `json:"targets"`
}

// DiskInUse is a box's disk in use as the player reads it, from the
// <box>.disk gauge's last minute and never from a hidden figure: the
// gauge's percent and the GB it stands for of the box's disk, both null
// for no data, and the disk itself, in GB.
type DiskInUse struct {
	Percent *int64   `json:"percent"`
	UsedGB  *float64 `json:"used_gb"`
	DiskGB  int64    `json:"disk_gb"`
}

// Supplier names a supplier: its id, kind and label.
type Supplier struct {
	ID    string `json:"id"`
	Kind  string `json:"kind"`
	Label string `json:"label"`
}

// costIncluded is a repair ticket's cost note: the line's and the
// contract's fees, and the landlord's rent, cover it.
const costIncluded = "included"

// The target kinds of a listed action (MS v0.3 §11, MS v0.4 §10).
// @spec-link [[rule_listing_target_kind]]
const (
	TargetBox   = "box"
	TargetOffer = "offer"
	TargetSite  = "site"
	TargetPart  = "part"
	// TargetPolicy: a backup policy's action (set_policy), listed once with
	// an empty target, the policy's id the player names (MS v0.5 §21.3).
	TargetPolicy = "policy"
)

// ParamChoice describes a parameter: an enum with its values, or any other
// parameter by its registry type's name. An optional parameter may be left
// out: by then takes its first value, the default doer.
type ParamChoice struct {
	Type     string   `json:"type"`
	Values   []Option `json:"values,omitempty"`
	Optional bool     `json:"optional,omitempty"`
	// A set_policy parameter's bounds as the registry writes them, the unit
	// of a number, the most items of a list and the values the editor offers
	// for a duration (the server takes any within the bounds).
	Min      string   `json:"min,omitempty"`
	Max      string   `json:"max,omitempty"`
	Unit     string   `json:"unit,omitempty"`
	MaxItems int      `json:"max_items,omitempty"`
	Presets  []string `json:"presets,omitempty"`
}

// Option is an enum's value, an object with its id first: a size, with its
// figures, a part model, with its label, price and lead time, or a doer,
// with its delay and cost.
type Option struct {
	ID string `json:"id"`
	// A size's.
	VCPU          int64  `json:"vcpu,omitempty"`
	RAMMB         int64  `json:"ram_mb,omitempty"`
	DiskGB        int64  `json:"disk_gb,omitempty"`
	PricePerMonth string `json:"price_per_month,omitempty"`
	// TooSmall marks a resize's size whose disk cannot hold the box's disk
	// in use; the size is refused (disk_too_small).
	TooSmall bool `json:"too_small,omitempty"`
	// A part model's: its label, its price in the shop now (per month for
	// a line), its lead time in whole seconds and, for order_part, the most
	// the order may take of it now.
	Label    string `json:"label,omitempty"`
	Price    string `json:"price,omitempty"`
	LeadTime *int64 `json:"lead_time,omitempty"`
	MaxCount *int64 `json:"max_count,omitempty"`
	// A doer's: the whole seconds until the action applies, and what it
	// costs.
	Delay *int64 `json:"delay,omitempty"`
	Cost  string `json:"cost,omitempty"`
}

// List gives the actions listing of game g, played from scenario sc with
// the build's registry set, at the tick the game is at, from the game's
// availability. Boxes come in scenario order and, on each, the box kinds in
// the availability's order; then, with a hardware block, the sites in file
// order and the parts in the part list's order, each with its kinds in the
// availability's order; then the open offers in opening order and, on
// each, the answer kinds in the availability's order. It reads of the
// state only whether the player's own action is in progress on a box (an
// array action: their own rebuild or reinstall, on site boxes only), the
// box's current size, which offers are open and, for a hardware action,
// what the player can see of the hardware (the location and trip, the
// sites' doers, the parts' suppliers and open tickets).
// @spec-link [[module_availability]]
// @spec-link [[rule_availability_three_layers]]
// @spec-link [[rule_preconditions_depend_on_visible_state]]
// @spec-link [[rule_unavailable_actions_absent]]
// @spec-link [[rule_availability_widened_by_offers]]
// @spec-link [[specification_offer_answer_actions]]
// @spec-link [[specification_availability_state]]
func List(g *sim.Game, sc *scenario.Scenario, set *registry.Set) Listing {
	l := Listing{API: API, Tick: g.Tick(), Actions: []ListedAction{}}
	kinds := g.AvailableActions()
	// An answer to an offer never counts as locked: a scenario that can open
	// an offer lists both answers (stage 3), and one that cannot has nothing
	// to answer, so a v0.1 scenario's listing stays as it was. Nor does an
	// array action or a hardware action in a scenario without a hardware
	// block, which has nothing for it to act on.
	// Nor does a policy action in a game without backups (no durability
	// section), which a scenario before v0.5 never has.
	for _, e := range set.Actions.Entries() {
		route := registry.RouteOf(e.Impl)
		if route == registry.RouteOffer || ((isArrayAction(e.Impl) || route == registry.RouteHardware) && sc.Hardware == nil) ||
			((route == registry.RoutePolicy || isRestoreAction(e.Impl)) && !g.HasDurability()) {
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
			if err != nil {
				continue
			}
			route := registry.RouteOf(entry.Impl)
			if route == registry.RouteOffer || route == registry.RoutePolicy {
				continue
			}
			if route == registry.RouteHardware {
				if a, listed := hardwareEntry(g, entry, entry.Impl.(registry.HardwareAction), registry.TargetBox, i, b.ID, b.Label); listed {
					l.Actions = append(l.Actions, a)
				}
				continue
			}
			if _, excluded := entry.Impl.(registry.RecoveryExcluded); excluded && g.Recovering(i) {
				continue
			}
			if isArrayAction(entry.Impl) {
				if !g.SiteBox(i) || !entry.Impl.Available(g.OwnWorkInProgress(i)) {
					continue
				}
			} else if isRestoreAction(entry.Impl) {
				if !g.HoldsData(i) && !g.Recoverable(i) {
					continue
				}
			} else if !entry.Impl.Available(own) {
				continue
			}
			a := ListedAction{Kind: kind, Target: b.ID, TargetKind: TargetBox, Label: label(entry, registry.TargetBox, b.Label),
				Params: map[string]ParamChoice{}}
			listed := true
			for _, p := range entry.Params {
				if p.Name == sizeParam && p.Type == registry.Identifier {
					values := sizes(sc, g.AvailableSizes(i), g.BoxSize(i))
					if len(values) == 0 {
						listed = false
						break
					}
					a.DiskInUse = diskInUse(g, sc, i, b.ID, values)
					a.Params[p.Name] = ParamChoice{Type: registry.Enum.String(), Values: values}
					continue
				}
				c := ParamChoice{Type: p.Type.String()}
				if isRestoreAction(entry.Impl) && p.Type == registry.Enum {
					c.Values = enumOptions(p.Values)
				}
				a.Params[p.Name] = c
			}
			if isRestoreAction(entry.Impl) {
				a.Restore = restoreOffer(g, i)
			}
			if listed {
				l.Actions = append(l.Actions, a)
			}
		}
	}
	l.Actions = append(l.Actions, hardwareEntries(g, sc, set, kinds)...)
	l.Actions = append(l.Actions, policyEntries(g, sc, set, kinds)...)
	for _, o := range g.Offers() {
		if o.Status != sim.OfferOpen {
			continue
		}
		for _, kind := range kinds {
			if entry, err := set.Actions.Lookup(kind); err == nil && registry.RouteOf(entry.Impl) == registry.RouteOffer {
				l.Actions = append(l.Actions, ListedAction{Kind: kind, Target: o.ID, TargetKind: TargetOffer,
					Label: label(entry, 0, o.Title), Params: map[string]ParamChoice{}})
			}
		}
	}
	return l
}

// hardwareEntries are the site entries, then the part entries, of a game
// with a hardware block, a part's labelled with its part label: "Swap Disk
// d1 of App server".
func hardwareEntries(g *sim.Game, sc *scenario.Scenario, set *registry.Set, kinds []string) []ListedAction {
	if sc.Hardware == nil {
		return nil
	}
	var out []ListedAction
	each := func(tk registry.TargetKind, i int, id, label string) {
		for _, kind := range kinds {
			entry, err := set.Actions.Lookup(kind)
			if err != nil {
				continue
			}
			if registry.RouteOf(entry.Impl) == registry.RouteHardware {
				if a, listed := hardwareEntry(g, entry, entry.Impl.(registry.HardwareAction), tk, i, id, label); listed {
					out = append(out, a)
				}
			}
		}
	}
	for k, st := range sc.Hardware.Sites {
		each(registry.TargetSite, k, st.ID, st.Label)
	}
	for i, p := range g.Parts() {
		each(registry.TargetPart, i, p.ID, g.PartLabel(i))
	}
	return out
}

// hardwareEntry is a hardware action's entry on a target, and whether it
// is listed: the action takes that kind of target and its precondition
// holds, and a doer is available when it needs one. An action with model
// choices lists those it may use now, without those needing hands when no
// doer is available, and is listed only with one; it takes by only when
// one of them needs hands.
func hardwareEntry(g *sim.Game, entry registry.Entry[registry.Action], h registry.HardwareAction,
	tk registry.TargetKind, i int, id, targetLabel string) (ListedAction, bool) {
	site := g.SiteOf(tk, i)
	if !slices.Contains(h.Targets(), tk) || site < 0 || !h.AvailableOn(g, tk, i) {
		return ListedAction{}, false
	}
	takesBy := slices.ContainsFunc(entry.Params, func(p registry.Param) bool { return p.Name == registry.ParamBy })
	var doers []sim.Doer
	if takesBy {
		doers = g.Doers(site)
	}
	hands := takesBy
	ma, modelled := h.(registry.ModelAction)
	var choices []registry.ModelChoice
	if modelled {
		choices, hands = usableModels(g, ma, tk, i, takesBy, len(doers) > 0)
		if len(choices) == 0 {
			return ListedAction{}, false
		}
	}
	a := ListedAction{Kind: entry.Name, Target: id, TargetKind: tk.String(), Label: label(entry, tk, targetLabel),
		Params: map[string]ParamChoice{}}
	if _, ok := h.(registry.TicketAction); ok && !ticketTerms(g, i, &a) {
		return ListedAction{}, false
	}
	if !hardwareParams(g, entry.Params, &a, hands, doers, modelled, choices) {
		return ListedAction{}, false
	}
	return a, true
}

// usableModels are the model choices a modelled action may use now,
// without those needing hands when no doer is available, and whether one
// of them needs hands (and so the action takes by).
func usableModels(g *sim.Game, ma registry.ModelAction, tk registry.TargetKind, i int,
	takesBy, anyDoer bool) ([]registry.ModelChoice, bool) {
	var choices []registry.ModelChoice
	hands := false
	for _, c := range ma.ModelChoices(g, tk, i) {
		needs := takesBy && !ma.HandsFree(g, registry.Block{registry.ParamModel: {Type: registry.Identifier, Text: c.Model}})
		if needs && !anyDoer {
			continue
		}
		hands = hands || needs
		choices = append(choices, c)
	}
	return choices, hands
}

// ticketTerms gives a ticket action's entry its supplier, expected_by and
// cost, 0.00 included; false when no supplier covers the part.
// @spec-link [[rule_open_ticket_action]]
func ticketTerms(g *sim.Game, i int, a *ListedAction) bool {
	s, by, supplied := g.TicketTerms(i)
	if !supplied {
		return false
	}
	a.Supplier = &Supplier{ID: s.ID, Kind: s.Kind, Label: s.Label}
	a.ExpectedBy = by.Format(time.RFC3339)
	a.Cost, a.CostNote = money.Amount(0).Display(), costIncluded
	return true
}

// hardwareParams fills a hardware entry's parameters: by when it takes
// hands (false when it does and no doer is available), model from the
// usable choices, an enum's values, any other by its type.
// @spec-link [[rule_who_acts_on_a_repair]]
func hardwareParams(g *sim.Game, params registry.Spec, a *ListedAction, hands bool, doers []sim.Doer,
	modelled bool, choices []registry.ModelChoice) bool {
	for _, p := range params {
		switch {
		case p.Name == registry.ParamBy:
			if !hands {
				continue
			}
			if len(doers) == 0 {
				return false
			}
			a.Params[p.Name] = ParamChoice{Type: registry.Enum.String(), Values: doerOptions(doers), Optional: !p.Required}
		case p.Name == registry.ParamModel && modelled:
			a.Params[p.Name] = ParamChoice{Type: registry.Enum.String(), Values: modelOptions(g, choices)}
		case p.Type == registry.Enum && len(p.Values) > 0:
			a.Params[p.Name] = ParamChoice{Type: registry.Enum.String(), Values: enumOptions(p.Values), Optional: !p.Required}
		default:
			a.Params[p.Name] = ParamChoice{Type: p.Type.String(), Optional: !p.Required}
		}
	}
	return true
}

// enumOptions are a registry enum's values as the listing's.
func enumOptions(values []string) []Option {
	out := make([]Option, len(values))
	for k, v := range values {
		out[k] = Option{ID: v}
	}
	return out
}

// modelOptions are the model choices as a model enum's values, each with
// the shop's label, price and lead time now, and its most count when it
// has one.
// @spec-link [[api_hardware_listing_options]]
func modelOptions(g *sim.Game, choices []registry.ModelChoice) []Option {
	shop := g.Shop()
	out := make([]Option, 0, len(choices))
	for _, c := range choices {
		for _, m := range shop {
			if m.ID != c.Model {
				continue
			}
			lead := int64(m.LeadTime.Seconds())
			o := Option{ID: m.ID, Label: m.Label, Price: m.Price.Display(), LeadTime: &lead}
			if c.MaxCount > 0 {
				most := c.MaxCount
				o.MaxCount = &most
			}
			out = append(out, o)
		}
	}
	return out
}

// doerOptions are the doers as a by enum's values.
// @spec-link [[api_hardware_listing_options]]
// @spec-link [[rule_who_acts_on_a_repair]]
func doerOptions(doers []sim.Doer) []Option {
	out := make([]Option, len(doers))
	for k, d := range doers {
		out[k] = Option{ID: d.ID, Delay: &doers[k].Delay, Cost: d.Cost.Display()}
	}
	return out
}

// isRestoreAction reports whether an action restores the data a box holds.
func isRestoreAction(a registry.Action) bool {
	_, ok := a.(registry.RestoreAction)
	return ok
}

// policyEntries are the policy actions available, each listed once with
// an empty target, for any policy id, its parameters by their types, an
// enum with its values, each optional.
//
// @spec-link [[rule_set_policy_action]]
func policyEntries(g *sim.Game, sc *scenario.Scenario, set *registry.Set, kinds []string) []ListedAction {
	var out []ListedAction
	for _, kind := range kinds {
		entry, err := set.Actions.Lookup(kind)
		if err != nil || registry.RouteOf(entry.Impl) != registry.RoutePolicy {
			continue
		}
		a := ListedAction{Kind: kind, Target: "", TargetKind: TargetPolicy, Label: entry.Words.Default,
			Params: map[string]ParamChoice{}}
		for _, p := range entry.Params {
			c := ParamChoice{Type: p.Type.String(), Optional: true}
			if p.Type == registry.Enum {
				c.Values = enumOptions(p.Values)
			}
			if p.Type != registry.Duration {
				c.Unit = p.Unit
			}
			c.Min, c.Max, c.MaxItems, c.Presets = p.Min, p.Max, p.MaxItems, p.Presets
			a.Params[p.Name] = c
		}
		a.Policy = policyOffer(g, sc)
		out = append(out, a)
	}
	return out
}

// policyOffer is set_policy's offer in the game's state now: what its checks
// accept, as the scenario's own policy checks read it.
func policyOffer(g *sim.Game, sc *scenario.Scenario) *PolicyOffer {
	o := &PolicyOffer{Whats: []PolicyWhat{}, Sites: []string{}, MaxPolicies: registry.MaxPolicies,
		LimitReached: len(g.Policies()) >= registry.MaxPolicies}
	for _, c := range g.PolicyChoices() {
		w := PolicyWhat{What: c.What, Kinds: nonNil(c.Kinds), Methods: nonNil(c.Methods), Where: nonNil(c.Where), TestInto: nonNil(c.TestInto)}
		if mbs, ok := g.PolicySourceMBs(c.What); ok {
			w.SourceMBs = &mbs
		}
		o.Whats = append(o.Whats, w)
	}
	if sc.Hardware != nil {
		for _, s := range sc.Hardware.Sites {
			o.Sites = append(o.Sites, s.ID)
		}
	}
	return o
}

// nonNil is s, or an empty list for none, so a list is written as [].
func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// isArrayAction reports whether an action acts on a site box's array.
func isArrayAction(a registry.Action) bool {
	_, ok := a.(registry.ArrayAction)
	return ok
}

// Find gives the listed action of that kind on that target, or false; a
// policy action, listed with an empty target, is found on any.
// @spec-link [[module_availability]]
// @spec-link [[rule_unavailable_actions_absent]]
func (l Listing) Find(kind, target string) (ListedAction, bool) {
	for _, a := range l.Actions {
		if a.Kind == kind && (a.Target == target || a.TargetKind == TargetPolicy) {
			return a, true
		}
	}
	return ListedAction{}, false
}

// label is the action's words on a target of kind tk (an offer's: 0, the
// default), a space, then the target's label, a box's, a site's, a part's
// or an offer's title: "Rebuild array of App server", "Accept offer: …".
// An entry without words, which the completeness check refuses, is named
// by its name without underscores, so no label ever holds an action's id.
func label(entry registry.Entry[registry.Action], tk registry.TargetKind, target string) string {
	words := entry.Words.For(tk)
	if words == "" {
		words = strings.ReplaceAll(entry.Name, "_", " ")
		words = strings.ToUpper(words[:1]) + words[1:]
	}
	return words + " " + target
}

// sizes is the enum of the allowed sizes, in that list's order, without the
// box's current size.
// @spec-link [[rule_resize_action]]
func sizes(sc *scenario.Scenario, allowed []string, current string) []Option {
	var out []Option
	for _, id := range allowed {
		if id == current {
			continue
		}
		for _, z := range sc.Catalogue.Sizes {
			if z.ID == id {
				out = append(out, Option{ID: z.ID, VCPU: z.VCPU, RAMMB: z.RAMMB, DiskGB: z.DiskGB, PricePerMonth: z.PricePerMonth.Display()})
			}
		}
	}
	return out
}

// diskInUse is box i's disk in use, as its resize offer shows it beside
// the sizes values, nil on a box without a disk gauge: the gauge's last
// reading, as the player reads it, of the box's current size's disk. Each
// size whose disk cannot hold it is marked too small; none is while the
// reading is no data.
//
// @spec-link [[rule_resize_offer_shows_disk_usage]]
// @spec-link [[specification_v05_view_documents]]
// @spec-link [[rule_resize_action]]
func diskInUse(g *sim.Game, sc *scenario.Scenario, i int, id string, values []Option) *DiskInUse {
	k, ok := g.Lookup(id + "." + sim.DiskMetric)
	if !ok {
		return nil
	}
	d := &DiskInUse{}
	for _, z := range sc.Catalogue.Sizes {
		if z.ID == g.BoxSize(i) {
			d.DiskGB = z.DiskGB
		}
	}
	v := g.Value(k)
	if !v.Data {
		return d
	}
	used := float64(v.Int*d.DiskGB) / 100
	d.Percent, d.UsedGB = &v.Int, &used
	for n := range values {
		values[n].TooSmall = float64(values[n].DiskGB) < used
	}
	return d
}

// restoreOffer is box i's restore offer, from the game's reads of the copies
// the player knows of and never of their usability.
func restoreOffer(g *sim.Game, i int) *RestoreOffer {
	c := g.RestoreChoices(i)
	out := &RestoreOffer{Whats: []RestoreWhat{}, Reinstall: c.Reinstall}
	if c.Reinstall {
		out.ReinstallSeconds = &c.ReinstallSeconds
	}
	for _, w := range c.Whats {
		ow := RestoreWhat{What: w.What, Modes: w.Modes, Copies: []RestoreCopy{}, Windows: []RestoreWindow{}, Tests: []string{}}
		ow.Tests = append(ow.Tests, w.Tests...)
		for _, k := range w.Copies {
			oc := RestoreCopy{Policy: k.Policy, From: k.From, At: registry.InstantText(k.At), GB: k.GB, Test: testState(k.Proved, k.Failed),
				Disk: k.Place.Disk, Site: k.Place.At, CarriedTo: k.Place.CarriedTo}
			if !k.LockedUntil.IsZero() {
				oc.LockedUntil = registry.InstantText(k.LockedUntil)
			}
			ow.Copies = append(ow.Copies, oc)
		}
		for _, k := range w.Windows {
			ow.Windows = append(ow.Windows, RestoreWindow{Policy: k.Policy, From: registry.InstantText(k.From), To: registry.InstantText(k.To), Targets: k.Targets})
		}
		out.Whats = append(out.Whats, ow)
	}
	return out
}

// testState is a copy's test outcome as the player knows it.
func testState(proved, failed bool) string {
	switch {
	case proved:
		return "proved"
	case failed:
		return "failed"
	}
	return "untested"
}
