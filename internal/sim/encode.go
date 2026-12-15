package sim

// @spec-link [[specification_state_encoding]]
// @spec-link [[rule_daily_state_checkpoints]]
// @spec-link [[specification_state_optional_sections]]
// @spec-link [[rule_state_encoded_only_when_present]]

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// encodingVersion is the state encoding's version.
const encodingVersion = 1

// encodingMagic opens every encoded state.
const encodingMagic = "archgm-state"

// encoder writes the canonical encoding: an integer, a count or a length
// as an int64, little-endian; a float64 as its IEEE 754 bits, little-endian;
// a boolean or an enumeration as one byte; a string as its byte length then
// its UTF-8 bytes; a list as its length then its items.
type encoder struct {
	buf []byte
}

func (e *encoder) int(v int64) { e.buf = binary.LittleEndian.AppendUint64(e.buf, uint64(v)) }
func (e *encoder) float(v float64) {
	e.buf = binary.LittleEndian.AppendUint64(e.buf, math.Float64bits(v))
}
func (e *encoder) byte(v uint8) { e.buf = append(e.buf, v) }

func (e *encoder) bool(v bool) {
	if v {
		e.byte(1)
	} else {
		e.byte(0)
	}
}

func (e *encoder) string(s string) {
	e.int(int64(len(s)))
	e.buf = append(e.buf, s...)
}

// optionalSection is a part of the state only some scenarios have
// (specification_state_optional_sections). Whether a game has it is read
// from its checked scenario alone, once, when the game is built; nothing in
// the encoding says so. A present section is written after section 10, an
// absent one writes nothing, so a game without it encodes as before.
type optionalSection struct {
	name string
	// present reports whether a scenario's games have the section.
	present func(s *scenario.Scenario) bool
	// presentIn, when set, also reports it from the game built from the
	// scenario, for a condition its registry entries decide (an object
	// storage box): still the scenario's alone.
	presentIn func(g *Game) bool
	// encode writes the section with the encoder's primitives.
	encode func(g *Game, e *encoder)
	// decode reads what encode writes, failing through d on a value out of
	// its range.
	decode func(g *Game, d *decoder)
}

// optionalSections are the encoding's optional sections, in their one
// fixed registration order. A change that adds state registers its section
// at the end of the list, never elsewhere, so the sections already there
// keep their place.
var optionalSections = []*optionalSection{dailyBatchSection, anniversarySection, activeSection, memoriesSection, reputationSection,
	backgroundSection, conditionalSection, signalsSection, accountsSection, pushesSection, sinceSection, invoicesSection,
	offersSection, availabilitySection, pushLostSection, hardwareSection, gatesSection, backEdgesSection, workloadsSection,
	ioBacklogSection, dataSection, durabilitySection}

// buildOptional fixes the optional sections the game has, in registration
// order, from its scenario.
func (g *Game) buildOptional() {
	for _, sec := range optionalSections {
		if sec.present(g.sc) || (sec.presentIn != nil && sec.presentIn(g)) {
			g.optional = append(g.optional, sec)
		}
	}
}

// boxStateCode numbers a box state from 0 in its declared order: up, down,
// restarting, resizing, restoring.
func boxStateCode(s registry.BoxState) uint8 {
	return uint8(s - registry.BoxUp)
}

// Encode returns the canonical encoding of the state between two ticks
// (specification_state_encoding): the header, the clock, the boxes, the
// segments, the minute integrals, the ledger, the events, the objectives,
// the final tick's failures and the alerts, then the optional sections the
// game has, in registration order. The speed, the notices, the
// alert changes, the queued player actions, which rules were set in the
// tick being run and whatever the scenario alone gives are not encoded.
func (g *Game) Encode() []byte {
	g.encode()
	return append([]byte(nil), g.enc.buf...)
}

// Hash is the state hash: sha256: then the SHA-256 of the encoding in 64
// lowercase hexadecimal digits.
func (g *Game) Hash() string {
	g.encode()
	sum := sha256.Sum256(g.enc.buf)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func (g *Game) encode() {
	e := &g.enc
	e.buf = e.buf[:0]

	// 1. Header.
	e.buf = append(e.buf, encodingMagic...)
	e.int(encodingVersion)

	// 2. Clock.
	e.int(g.tick)
	e.byte(uint8(g.status))

	// 3. Boxes, in scenario order.
	g.fleet.encode(e)

	// 4. Segments, in scenario order.
	g.market.encodeSegments(e)

	// 5. The minute integrals: per segment in scenario order, each of its
	// journeys' E, XE and ErrE in file order, then its Asum; then per box
	// in metering order (the server, then the database), its sums. One
	// segment with one journey writes v0.1's E, XE, ErrE, Asum and boxes.
	g.market.encodeMinute(e)
	g.fleet.encodeMinute(e, g.meterOrder)

	// 6. Ledger.
	g.books.encode(e, &g.fleet)

	// 7. Events, in file order: a background event's byte is left out or
	// not fired, its occurrences' outcomes being in background_occurrences.
	for i := range g.events {
		e.byte(uint8(g.events[i].outcome))
	}

	// 8. Objectives, in file order; those offers add are in the offers
	// section.
	for i := range g.sc.Objectives {
		e.byte(uint8(g.objectives[i].status))
	}

	// 9. The final tick's failures: −1 for bankruptcy, else the objective's
	// index; empty while the game runs.
	e.int(int64(len(g.failures)))
	for _, f := range g.failures {
		if f.Bankrupt {
			e.int(-1)
		} else {
			e.int(int64(f.Objective))
		}
	}

	// 10. Alerts: the rules in the order they were set, each as its id,
	// its condition as set and its alert's state.
	e.int(int64(len(g.monitoring.rules)))
	for i := range g.monitoring.rules {
		r := &g.monitoring.rules[i]
		e.string(r.id)
		e.string(r.cond.Text)
		e.byte(uint8(r.state))
	}

	// Then the optional sections the game has; an absent one writes nothing.
	for _, sec := range g.optional {
		sec.encode(g, e)
	}
}
