package content

// @spec-link [[req_hardware_catalogue]]

import "github.com/kluthen/arch_gm/internal/registry"

// partKind is a part kind (MS v0.4 §7.3, §8.1): where its parts are
// installed and which of a model's common fields it takes; its own fields
// are its entry's parameters.
type partKind struct {
	installed registry.Installation
	terms     registry.PartTerms
}

// @spec-link [[specification_hardware_kind_registries]]
func (k partKind) Installed() registry.Installation { return k.installed }

// @spec-link [[specification_hardware_kind_registries]]
func (k partKind) Terms() registry.PartTerms { return k.terms }

// maxRemovableDisks is the most removable disks one box holds: a rotation
// of daily, weekly and monthly disks.
const maxRemovableDisks = 8

// lineRate is a line's rate for bulk transfers (MS v0.5 §11.3), in
// Mbit/s: required, or with a default.
//
// @spec-link [[specification_hardware_rate_fields]]
func lineRate(def, doc string) registry.Param {
	return registry.Param{Name: "mbps", Type: registry.Integer, Unit: "Mbit/s", Min: "1", Max: "100000",
		Required: def == "", Default: def, Doc: doc}
}

// supplierClock is a wait on a supplier, {clock, hours} (MS v0.4 §9.3).
func supplierClock(name, doc string) registry.Param {
	return registry.Param{Name: name, Type: registry.Record, Required: true, Doc: doc, Fields: registry.Spec{
		{Name: "clock", Type: registry.Enum, Values: []string{"business", "always"}, Required: true,
			Doc: "business counts the site's business hours, Monday to Friday; always counts every hour"},
		{Name: "hours", Type: registry.Integer, Unit: "hours", Min: "1", Max: "720", Required: true,
			Doc: "the hours the clock counts: next business day is 9 business hours"},
	}}
}

// partKindEntries are v0.4's part kinds, in the order of MS v0.4 §7.3,
// then v0.5's: a removable disk (MS v0.5 §14.3) and a NAS's enclosure
// (§20, spec D489).
//
// @spec-link [[specification_part_kind_removable_disk]]
// @spec-link [[specification_part_kind_enclosure]]
// @spec-link [[specification_hardware_kind_registries]]
// @spec-link [[module_content]]
func partKindEntries() []registry.Entry[registry.PartKind] {
	part := registry.PartTerms{LeadTime: true, Life: true, Curve: registry.CurveAFR}
	// bought: a price at order and a lead time, no life and no curve.
	bought := registry.PartTerms{LeadTime: true, Curve: registry.CurveNone}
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
				{Name: "iops", Type: registry.Integer, Unit: "operations per second", Min: "1", Max: "1000000", Required: true,
					Doc: "the random operations a second one disk serves; an array's are its disks' that serve reads"},
				{Name: "mb_s", Type: registry.Integer, Unit: "MB/s", Min: "1", Max: "10000", Required: true,
					Doc: "one disk's sustained throughput; an array's is its disks' that serve reads"},
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceArray}, part},
			Doc: registry.Doc{
				Summary:       "A disk in a box's array: the array is degraded when it fails, or lost beyond its level's tolerance.",
				Teaches:       "Redundancy buys time, not immunity: a degraded array works on with no margin, and a rebuild can fail on an unrecoverable read error.",
				WhenToUse:     "For every box on a site: its array is made of disks of one or more disk models.",
				TypicalValues: "4,000 GB hard drives, URE class 14 (NAS) or 15 (pro), 60 to 75 IOPS, 180 to 220 MB/s, rebuilt at 150 to 180 MB/s; a 1,000 GB SSD, class 15, 88,000 IOPS, 530 MB/s.",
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
			Name: "switch",
			Params: registry.Spec{
				lineRate("1000", "the rate of a line between two boxes of the site, for bulk transfers"),
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}}, part},
			Doc: registry.Doc{
				Summary:       "A switch at a site, none to two: every box on the site is unreachable when every switch has failed.",
				Teaches:       "A box can run and still serve nobody: unreachable looks the same as down from afar.",
				WhenToUse:     "On a site whose network the lesson is about; on shared premises the switch is the landlord's.",
				TypicalValues: "One switch per site; an 8-port office switch at 1,000 Mbit/s.",
				PlayerSees:    "The site's switches in its network, their model and status where someone looks.",
			},
		},
		{
			Name: "isp_line",
			Params: registry.Spec{
				{Name: "class", Type: registry.Enum, Values: []string{"consumer", "pro", "enterprise"}, Required: true,
					Doc: "the offer's class, for the text"},
				supplierClock("repair", "the internet service provider's repair clock on a repair ticket"),
				lineRate("", "the upload rate of a line leaving the site, for bulk transfers"),
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceSite, Count: registry.Count{Max: 2}},
				registry.PartTerms{Monthly: true, LeadTime: true, Curve: registry.CurvePerYear, Provider: true}},
			Doc: registry.Doc{
				Summary:       "An internet line at a site, none to two, rented by the month: the site is offline when every line has failed.",
				Teaches:       "An offline site still runs inside, yet nobody outside reaches it; a better line is a faster repair clock, paid for every month.",
				WhenToUse:     "On a site whose connection the lesson is about; on shared premises the line is the landlord's.",
				TypicalValues: "Consumer, best effort in 27 business hours, 500 Mbit/s up; pro, next business day, 800 Mbit/s; enterprise, 4 hours at any time, 1,000 Mbit/s; 0.5 to 2 outages a year.",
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
		{
			Name: "removable_disk",
			Params: registry.Spec{
				{Name: "capacity_gb", Type: registry.Integer, Unit: "GB", Min: "1", Max: "100000", Required: true,
					Doc: "what the disk holds: one copy each"},
				{Name: "mb_s", Type: registry.Integer, Unit: "MB/s", Min: "1", Max: "10000", Required: true,
					Doc: "how fast a copy is written to it and read back from it in its box"},
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Max: maxRemovableDisks}}, bought},
			Doc: registry.Doc{
				Summary:       "A removable disk bought for a site box, a backup's target: carried away by a courier, its copy is offline.",
				Teaches:       "An offline copy off the site survives what takes everything connected: ransomware, the site's loss.",
				WhenToUse:     "On a site box whose backups the lesson is about, as the cheap offline copy beside the cloud.",
				TypicalValues: "A 2,000 GB portable hard drive at about 120 MB/s; two to four disks rotated.",
				PlayerSees:    "A box's removable disks, their model, where each is and what copy it holds.",
			},
		},
		{
			Name: "enclosure",
			Params: registry.Spec{
				{Name: "bays", Type: registry.Integer, Unit: "disks", Min: "1", Max: "24", Required: true,
					Doc: "the most disks the box's array holds"},
			},
			Impl: partKind{registry.Installation{Place: registry.PlaceBox, Count: registry.Count{Max: 1}, Housing: true}, bought},
			Doc: registry.Doc{
				Summary:       "A NAS's housing, one per object storage box on a site: its array holds at most its bays' disks, bought apart.",
				Teaches:       "Owned storage is paid once, housing and disks, and is as far from disaster as the site it sits on.",
				WhenToUse:     "For every object storage box on a site, with its disks and power supplies.",
				TypicalValues: "2 bays for 300.00, 4 bays for 600.00, without disks.",
				PlayerSees:    "The NAS's model and bays beside its array's disks.",
			},
		},
	}
}
