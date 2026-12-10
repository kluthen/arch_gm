package content

// @spec-link [[specification_hardware_kind_registries]]
// @spec-link [[req_hardware_catalogue]]
// @spec-link [[module_content]]

import "github.com/kluthen/arch_gm/internal/registry"

// partKind is a part kind (MS v0.4 §7.3, §8.1): where its parts are
// installed and which of a model's common fields it takes; its own fields
// are its entry's parameters.
type partKind struct {
	installed registry.Installation
	terms     registry.PartTerms
}

func (k partKind) Installed() registry.Installation { return k.installed }
func (k partKind) Terms() registry.PartTerms        { return k.terms }

// supplierClock is a wait on a supplier, {clock, hours} (MS v0.4 §9.3).
func supplierClock(name, doc string) registry.Param {
	return registry.Param{Name: name, Type: registry.Record, Required: true, Doc: doc, Fields: registry.Spec{
		{Name: "clock", Type: registry.Enum, Values: []string{"business", "always"}, Required: true,
			Doc: "business counts the site's business hours, Monday to Friday; always counts every hour"},
		{Name: "hours", Type: registry.Integer, Unit: "hours", Min: "1", Max: "720", Required: true,
			Doc: "the hours the clock counts: next business day is 9 business hours"},
	}}
}

// partKindEntries are v0.4's part kinds, in the order of MS v0.4 §7.3.
func partKindEntries() []registry.Entry[registry.PartKind] {
	part := registry.PartTerms{LeadTime: true, Life: true, Curve: registry.CurveAFR}
	return []registry.Entry[registry.PartKind]{
		{
			Name: "disk",
			Params: registry.Spec{
				{Name: "capacity_gb", Type: registry.Integer, Unit: "GB", Min: "1", Max: "100000", Required: true,
					Doc: "what the disk holds; with the rebuild rate, how long a rebuild onto it takes"},
				{Name: "medium", Type: registry.Enum, Values: []string{"hdd", "ssd"}, Required: true,
					Doc: "a hard drive or a solid-state drive"},
				{Name: "ure_class", Type: registry.Integer, Min: "14", Max: "15", Required: true,
					Doc: "the datasheet's unrecoverable read error rate: one per 10^k bits read"},
				{Name: "rebuild_mb_s", Type: registry.Integer, Unit: "MB/s", Min: "1", Max: "10000", Required: true,
					Doc: "how fast a rebuild writes onto the disk"},
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceArray}, part},
			Doc: registry.Doc{
				Summary:       "A disk in a box's array: the array is degraded when it fails, or lost beyond its level's tolerance.",
				Teaches:       "Redundancy buys time, not immunity: a degraded array works on with no margin, and a rebuild can fail on an unrecoverable read error.",
				WhenToUse:     "For every box on a site: its array is made of disks of one or more disk models.",
				TypicalValues: "4,000 GB hard drives, URE class 14 (NAS) or 15 (pro), 150 to 180 MB/s; a 1,000 GB SSD, class 15, 400 MB/s.",
				PlayerSees:    "Each disk of a box's array, its model, install date, expected retirement date, and its status where someone looks.",
			},
		},
		{
			Name:   "psu",
			Params: registry.NoParams,
			Impl:   partKind{registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Min: 1, Max: 2}}, part},
			Doc: registry.Doc{
				Summary:       "A power supply in a box, one or two: the box goes down when every one of its power supplies has failed.",
				Teaches:       "A second power supply turns a failure that stops the box into one that only needs a swap.",
				WhenToUse:     "For every box on a site; give it two when the lesson is redundant power.",
				TypicalValues: "One or two per box; a 550 W power supply.",
				PlayerSees:    "A box's power supplies, their model, install date and status where someone looks.",
			},
		},
		{
			Name:   "switch",
			Params: registry.NoParams,
			Impl:   partKind{registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}}, part},
			Doc: registry.Doc{
				Summary:       "A switch at a site, none to two: every box on the site is unreachable when every switch has failed.",
				Teaches:       "A box can run and still serve nobody: unreachable looks the same as down from afar.",
				WhenToUse:     "On a site whose network the lesson is about; on shared premises the switch is the landlord's.",
				TypicalValues: "One switch per site; an 8-port office switch.",
				PlayerSees:    "The site's switches in its network, their model and status where someone looks.",
			},
		},
		{
			Name: "isp_line",
			Params: registry.Spec{
				{Name: "class", Type: registry.Enum, Values: []string{"consumer", "pro", "enterprise"}, Required: true,
					Doc: "the offer's class, for the text"},
				supplierClock("repair", "the internet service provider's repair clock on a repair ticket"),
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}},
				registry.PartTerms{Monthly: true, LeadTime: true, Curve: registry.CurvePerYear, Provider: true}},
			Doc: registry.Doc{
				Summary:       "An internet line at a site, none to two, rented by the month: the site is offline when every line has failed.",
				Teaches:       "An offline site still runs inside, yet nobody outside reaches it; a better line is a faster repair clock, paid for every month.",
				WhenToUse:     "On a site whose connection the lesson is about; on shared premises the line is the landlord's.",
				TypicalValues: "Consumer, best effort in 27 business hours; pro, next business day; enterprise, 4 hours at any time; 0.5 to 2 outages a year.",
				PlayerSees:    "The site's lines with their provider and monthly price, their status where someone looks, and a repair ticket to open on one.",
			},
		},
		{
			Name: "ups",
			Params: registry.Spec{
				{Name: "runtime", Type: registry.Duration, Unit: "s", Min: "1m", Max: "24h", Required: true,
					Doc: "how long the battery holds the load through a power cut"},
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 1}}, part},
			Doc: registry.Doc{
				Summary:       "An uninterruptible power supply at a site, none or one: when it has failed, the next power cut is not covered.",
				Teaches:       "A UPS's battery wears out in 3 to 5 years, silently: the failure shows only at the next power cut.",
				WhenToUse:     "On a site that may meet a power cut; a UPS on shared premises is the player's own.",
				TypicalValues: "One per site; 1500 VA, 50 minutes of runtime.",
				PlayerSees:    "The site's UPS, its runtime, install date and status where someone looks.",
			},
		},
		{
			Name: "support_contract",
			Params: registry.Spec{
				supplierClock("response", "the vendor's response clock on a repair ticket"),
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceNone},
				registry.PartTerms{Monthly: true, Curve: registry.CurveNone, Provider: true}},
			Doc: registry.Doc{
				Summary:       "A hardware vendor's support contract a box names, paid by the month: failed parts of the box replaced within its response clock.",
				Teaches:       "Paying every month for someone else to replace a part is a choice against keeping spares and travelling.",
				WhenToUse:     "On a site box whose repairs the lesson is about, as the box's support.",
				TypicalValues: "Next business day, 25.00 a month.",
				PlayerSees:    "The vendor among the suppliers, covering the boxes under contract, and a repair ticket to open on their parts.",
			},
		},
	}
}
