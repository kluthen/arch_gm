package market

// The names of the lower packages that the market's types use under short
// names, the market's notice kinds the coordinator also names, the market's
// own copies of two text helpers, and what the market reads of the game's
// events and writes for the validator.
//

import (
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/calendar"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	clk "github.com/kluthen/arch_gm/internal/sim/clock"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/notice"
	"github.com/kluthen/arch_gm/internal/sim/traffic"
)

type (
	encoder = codec.Encoder
	decoder = codec.Decoder
	// clock is the game's calendar, the one package clock holds.
	clock = clk.Clock
	// noticeOutbox is the notices emitted and not yet taken.
	noticeOutbox = notice.Outbox
	// NoticeKind is a notice's kind.
	NoticeKind = notice.Kind
	// Field is one of a notice's fields.
	Field = notice.Field
	// The flow plan's types, as traffic names them.
	pathStep = traffic.PathStep
	callTree = traffic.CallTree
	handle   = traffic.Handle
)

const (
	secondsPerMinute = calendar.SecondsPerMinute
	secondsPerDay    = calendar.SecondsPerDay
)

// The notice kinds of the customers and the contract accounts (MS §11.7,
// MS v0.3 §11.1).
const (
	NoticeCustomersLost   NoticeKind = "customers_lost"
	NoticeCustomersWon    NoticeKind = "customers_won"
	NoticeRenewalUpcoming NoticeKind = "renewal_upcoming"
	NoticeAccountRenewed  NoticeKind = "account_renewed"
	NoticeAccountLost     NoticeKind = "account_lost"
)

// The effect kinds the market reads of an offer.
const (
	EffectAddAccount = "add_account"
	EffectStartPush  = "start_push"
)

// HasEffect reports whether one of the scenario's offers has an effect of one
// of these kinds.
func HasEffect(s *scenario.Scenario, kinds ...string) bool {
	found := false
	s.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		found = found || slices.Contains(kinds, ev.Kind)
	})
	return found
}

// modelJourneyMix is the journey model whose journeys have their own
// observables (MS v0.3 §6.2).
const modelJourneyMix = "journey_mix"

func intText(v int64) string { return strconv.FormatInt(v, 10) }

// CustomersText is a count of customers in words: "1 customer", "3
// customers".
func CustomersText(n int64) string {
	if n == 1 {
		return "1 customer"
	}
	return intText(n) + " customers"
}

// RenewalDraw is a contract account's renewal as it was decided: the value
// drawn from its stream against the probability of renewing.
type RenewalDraw struct {
	Segment, Account string
	Tick             int64
	Drawn            float64 // u
	Probability      float64 // p
	Renewed          bool    // u < p
}

// Reads is what the market writes for the validator: the coordinator's, handed
// to the market once.
// @spec-link [[specification_sim_market_api]]
type Reads interface {
	// AddRenewal records a renewal as it was decided.
	AddRenewal(d RenewalDraw)
	// AddPushWon adds won customers to the push event at index event.
	AddPushWon(event, won int64)
}

// Event is one scenario event as the market reads it, a value taken when
// asked.
type Event struct {
	ID          string
	Background  bool
	Conditional bool // a conditional event: its tick is the trigger's
	Target      int  // the target's index within its kind's list
	Tick        int64
	// NotFired and FiredWithEffect are the event's own outcome; a background
	// event's are its occurrences' (EventBook).
	NotFired        bool
	FiredWithEffect bool
	Push            *registry.Push
	Offer           *registry.Offer
	Accept          bool // the game accepts the event's offers as they open
	OccTicks        []int64
}

// EventBook is the scenario's events, in file order, as the coordinator keeps
// them: the market reads them where they stand.
// @spec-link [[specification_sim_market_api]]
type EventBook interface {
	Len() int
	Event(i int) Event
	// OccurrenceNotFired and OccurrenceFiredWithEffect are the outcome of
	// occurrence n, counted from 0, of background event i.
	OccurrenceNotFired(i, n int) bool
	OccurrenceFiredWithEffect(i, n int) bool
	// OccurrenceID is the id of occurrence n, counted from 1, of event i.
	OccurrenceID(i, n int) string
}
