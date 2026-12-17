package durability

// The names of the lower packages that durability's types use under short
// names: the calendar's units, the disks' and the site hardware's, the
// flow's plan types, the recovery records' codes.
//
// @spec-link [[specification_durability_api]]

import (
	"strconv"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/boxlife"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/notice"
	"github.com/kluthen/arch_gm/internal/sim/site"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

type (
	encoder = codec.Encoder
	decoder = codec.Decoder
	// clock is the game's calendar, the one package clock holds.
	clock = clk.Clock
	// noticeOutbox is the notices emitted and not yet taken.
	noticeOutbox = notice.Outbox
	// The flow plan's types, as traffic names them.
	pathStep = traffic.PathStep
	callTree = traffic.CallTree
	handle   = traffic.Handle
)

const (
	secondsPerMinute = calendar.SecondsPerMinute
	secondsPerDay    = calendar.SecondsPerDay
	kbPerGB          = disks.KBPerGB
	outside          = site.Outside
	kindSwitch       = site.KindSwitch
	kindLine         = site.KindLine
	kindRemovable    = site.KindRemovable

	recoveryNone      = boxlife.RecoveryNone
	recoveryImage     = boxlife.RecoveryImage
	recoveryReinstall = boxlife.RecoveryReinstall
)

func intText(v int64) string { return strconv.FormatInt(v, 10) }

// indexOfBox is the index of the box of that id, 0 for an id that is no box's:
// the callers hold an id the scenario checked.
func indexOfBox(f *boxes.Fleet, id string) int {
	i, _ := f.Index(id)
	return i
}
