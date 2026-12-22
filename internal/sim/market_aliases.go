package sim

// The market package's names that the packages above sim keep reaching in sim
// (only sim imports the packages under it), and the ones sim's own code and
// tests name: its types as aliases, its constants declared again from the
// package's.
//
// @spec-link [[module_simulation]]

import "github.com/kluthen/arch_gm/internal/sim/market"

type (
	// AccountOutcome is a contract account's outcome so far.
	AccountOutcome = market.AccountOutcome
	// AccountStatus is a contract account as the player view shows it.
	AccountStatus = market.AccountStatus
	// Receivable is an open invoice, as the view shows it.
	Receivable = market.Receivable
	// OfferStatus is an offer's status.
	OfferStatus = market.OfferStatus
	// RenewalDraw is a contract account's renewal as it was decided.
	// @spec-link [[specification_sim_market_api]]
	RenewalDraw = market.RenewalDraw
	// PushOrigin is what started a push.
	PushOrigin = market.PushOrigin
)

// The outcomes of a contract account in the result.
const (
	AccountRenewed = market.AccountRenewed
	AccountLost    = market.AccountLost
	AccountPending = market.AccountPending
	AccountInTerm  = market.AccountInTerm
)

// The offer statuses.
const (
	OfferOpen     = market.OfferOpen
	OfferAccepted = market.OfferAccepted
	OfferDeclined = market.OfferDeclined
	OfferLapsed   = market.OfferLapsed
)

// The origin kinds of a push.
const (
	originEvent = market.OriginEvent
	originOffer = market.OriginOffer
)

// The market's own notice kinds, and the parameter it reads.
const (
	NoticeSupportTickets         = market.NoticeSupportTickets
	NoticeSocialSpike            = market.NoticeSocialSpike
	NoticeRefundRequested        = market.NoticeRefundRequested
	NoticeOfferReceived          = market.NoticeOfferReceived
	NoticeOfferAccepted          = market.NoticeOfferAccepted
	NoticeOfferDeclined          = market.NoticeOfferDeclined
	NoticeOfferLapsed            = market.NoticeOfferLapsed
	NoticeMarketingPushAnnounced = market.NoticeMarketingPushAnnounced
	NoticeMarketingPushStarted   = market.NoticeMarketingPushStarted
	paramPush                    = market.ParamPush
)
