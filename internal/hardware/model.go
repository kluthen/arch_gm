// Package hardware is the game master's catalogue of part models (MS v0.4
// §7): the part model type, reading the catalogue directory and checking a
// model against its part kind. A model is data, read from disk at load; a
// part kind is code, an entry of the part kinds registry, from which a
// model's own fields, units and ranges are taken.
package hardware

// @spec-link [[module_hardware_catalogue]]
// @spec-link [[req_hardware_catalogue]]
// @spec-link [[rule_failure_rate_presets]]

import (
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The failure presets (MS v0.4 §7.5): which curve of every model a game
// draws from.
const (
	PresetModern = "modern"
	PresetHarsh  = "harsh"
)

// Model is one part model (MS v0.4 §7.3): the fields every model has, its
// kind's own fields, and its failure curves.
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
	Fields  registry.Block
	Disk    *Disk
	Line    *Line
	UPS     *UPS
	Support *Support
}

// Failure is a model's failure curves, one per preset; a preset the model
// does not cover is nil.
type Failure struct {
	Modern Curve
	Harsh  Curve
}

// Curve returns the curve of a preset, nil when the model does not cover it.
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
type Disk struct {
	CapacityGB int64
	Medium     string // hdd or ssd
	UREClass   int64  // one unrecoverable read error per 10^UREClass bits
	RebuildMBs int64
}

// Clock is a supplier's wait, {clock, hours}: business counts business
// hours, always every hour.
type Clock struct {
	Clock string
	Hours int64
}

// Line is an internet line model's own fields.
type Line struct {
	Class  string // consumer, pro or enterprise
	Repair Clock
}

// UPS is a UPS model's own fields.
type UPS struct {
	Runtime time.Duration
}

// Support is a support contract model's own fields.
type Support struct {
	Response Clock
}
