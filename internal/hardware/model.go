// Package hardware is the game master's catalogue of part models (MS v0.4
// §7): the part model type, reading the catalogue directory and checking a
// model against its part kind. A model is data, read from disk at load; a
// part kind is code, an entry of the part kinds registry, from which a
// model's own fields, units and ranges are taken.
package hardware

// @spec-link [[req_hardware_catalogue]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The failure presets (MS v0.4 §7.5): which curve of every model a game
// draws from.
// @spec-link [[rule_failure_rate_presets]]
const (
	PresetModern = "modern"
	PresetHarsh  = "harsh"
)

// Model is one part model (MS v0.4 §7.3): the fields every model has, its
// kind's own fields, and its failure curves.
// @spec-link [[module_hardware_catalogue]]
type Model struct {
	ID    string
	Kind  string // an entry of the part kinds registry
	Label string
	// Price is at order for a part, per month for a kind whose terms are
	// monthly (an internet line, a support contract).
	Price money.Amount
	// LeadTime is order to delivery (a part) or to installation (a line);
	// zero for a kind that takes none.
	LeadTime time.Duration
	// Life is the service life; zero for a kind that takes none.
	Life time.Duration
	// Failure is the curves, one per preset; empty for a kind without a
	// curve.
	Failure Failure
	// Sources are the research note's references for the model's numbers;
	// Assumption says what was assumed for any number without one.
	Sources    []string
	Assumption string
	// Provider is the supplier's name the player sees, for a kind that has
	// one: the label when the file gives none.
	Provider string
	Notes    string

	// Fields is the kind's own fields as checked against its entry's
	// parameter specification; the kind's typed view below is set from it.
	Fields    registry.Block
	Disk      *Disk
	Line      *Line
	Switch    *Switch
	UPS       *UPS
	Support   *Support
	Removable *Removable
	Enclosure *Enclosure
}

// Failure is a model's failure curves, one per preset; a preset the model
// does not cover is nil.
type Failure struct {
	Modern Curve
	Harsh  Curve
}

// Curve returns the curve of a preset, nil when the model does not cover it.
// @spec-link [[rule_failure_rate_presets]]
func (f Failure) Curve(preset string) Curve {
	switch preset {
	case PresetModern:
		return f.Modern
	case PresetHarsh:
		return f.Harsh
	}
	return nil
}

// Curve is a failure curve: its bands in increasing age, the first from 0.
type Curve []Band

// Band is the rate from an age until the next band's: a percent per year
// for a part's afr, outages a year for an internet line's per_year (the
// kind's curve unit says which).
type Band struct {
	From time.Duration
	Rate float64
}

// Disk is a disk model's own fields.
// @spec-link [[specification_hardware_rate_fields]]
type Disk struct {
	CapacityGB int64
	Medium     string // hdd or ssd
	UREClass   int64  // one unrecoverable read error per 10^UREClass bits
	RebuildMBs int64
	// IOPS and MBs are one disk's operations per second and sustained
	// throughput in MB per second (MS v0.5 §11.3).
	IOPS int64
	MBs  int64
}

// Clock is a supplier's wait, {clock, hours}: business counts business
// hours, always every hour.
type Clock struct {
	Clock string
	Hours int64
}

// Line is an internet line model's own fields.
// @spec-link [[specification_hardware_rate_fields]]
type Line struct {
	Class  string // consumer, pro or enterprise
	Repair Clock
	Mbps   int64 // the upload rate, Mbit/s, for bulk transfers (MS v0.5 §11.3)
}

// Switch is a switch model's own fields: the rate of a line between two
// boxes of its site, Mbit/s, for bulk transfers (MS v0.5 §11.3).
// @spec-link [[specification_hardware_rate_fields]]
type Switch struct {
	Mbps int64
}

// UPS is a UPS model's own fields.
type UPS struct {
	Runtime time.Duration
}

// Removable is a removable disk model's own fields (MS v0.5 §14.3).
type Removable struct {
	CapacityGB int64
	MBs        int64 // MB per second, written and read in its box
}

// Enclosure is a NAS enclosure model's own fields (MS v0.5 §20): the most
// disks the box's array holds.
type Enclosure struct {
	Bays int64
}

// Support is a support contract model's own fields.
type Support struct {
	Response Clock
}
