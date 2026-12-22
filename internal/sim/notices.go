package sim

// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[rule_churn_counted_by_cause]]

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/notice"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// NoticeKind is a notice's kind: the name of its registry entry.
type NoticeKind = notice.Kind

// The notice kinds the simulation emits (MS §11.7), each equal to its
// registry entry's name.
const (
	NoticeGameStarted     NoticeKind = "game_started"
	NoticeCustomersLost   NoticeKind = market.NoticeCustomersLost
	NoticeCustomersWon    NoticeKind = market.NoticeCustomersWon
	NoticeBilling         NoticeKind = "billing"
	NoticeActionStarted   NoticeKind = site.NoticeActionStarted
	NoticeActionCompleted NoticeKind = "action_completed"
	NoticeObjectiveMet    NoticeKind = "objective_met"
	NoticeObjectiveFailed NoticeKind = "objective_failed"
	NoticeGameEnded       NoticeKind = "game_ended"
	// MS v0.3 §11.1: a contract account's renewal.
	NoticeRenewalUpcoming NoticeKind = market.NoticeRenewalUpcoming
	NoticeAccountRenewed  NoticeKind = market.NoticeAccountRenewed
	NoticeAccountLost     NoticeKind = market.NoticeAccountLost
)

// NoticeKinds lists the notice kinds the simulation emits, in the order of
// MS §11.7, then v0.3's.
// @spec-link [[rule_notice_kinds]]
var NoticeKinds = []NoticeKind{
	NoticeGameStarted, NoticeCustomersLost, NoticeCustomersWon, NoticeBilling, NoticeActionStarted,
	NoticeActionCompleted, NoticeObjectiveMet, NoticeObjectiveFailed, NoticeGameEnded,
	NoticeSupportTickets, NoticeSocialSpike, NoticeRefundRequested,
	NoticeRenewalUpcoming, NoticeAccountRenewed, NoticeAccountLost,
	NoticeMarketingPushAnnounced, NoticeMarketingPushStarted,
	NoticeOfferReceived, NoticeOfferAccepted, NoticeOfferDeclined, NoticeOfferLapsed,
	NoticeSegmentActivated,
	NoticeArrivedOnSite, NoticePartsDelivered, NoticePartSwapped, NoticePartInstalled, NoticeLineInstalled,
	NoticeRebuildStarted, NoticeRebuildFinished, NoticeRebuildFailed, NoticeReinstallFinished, NoticeActionFailed,
	NoticeTicketOpened, NoticeTicketUpdated, NoticeTicketResolved,
	NoticeBackupFailed, NoticeShippingStopped, NoticeShippingCaughtUp,
	NoticeTestFinished, NoticeRestoreStarted, NoticeRestorePaused, NoticeRestoreResumed, NoticeRestoreFinished, NoticeRestoreFailed,
	NoticeBoxEncrypted, NoticeDataLost, NoticeRegionOutage,
}

// The notice's own types are package notice's, kept here under their
// names for session and the views.
type (
	// Severity is a notice's severity.
	Severity = notice.Severity
	// Field is one of a notice's fields: its name and its value as text.
	Field = notice.Field
	// Notice is a player-visible, tick-stamped message (entity_notice).
	// @spec-link [[entity_notice]]
	Notice = notice.Notice
)

// noticeOutbox is the notices emitted and not yet taken: the coordinator's,
// the package's outbox with the wording of the coordinator's own kinds, the
// tick handed per call. It is the port the market and durability emit
// through.
type noticeOutbox struct{ notice.Outbox }

// The severities.
const (
	Info     = notice.Info
	Warning  = notice.Warning
	Critical = notice.Critical
)

// TakeNotices returns the notices emitted since the last call, in emission
// order, and empties the outbox.
// @spec-link [[entity_notice]]
func (g *Game) TakeNotices() []Notice { return g.outbox.Take() }

func intText(v int64) string { return strconv.FormatInt(v, 10) }

// started emits game_started, at tick 0, with the briefing.
func (o *noticeOutbox) started(t int64, briefing string) {
	text := "The game has started."
	if b := strings.TrimSpace(briefing); b != "" {
		text += " " + b
	}
	o.Notify(t, NoticeGameStarted, Info, text, Field{Name: "briefing", Value: briefing})
}

// billed emits billing for a batch (MS v0.3 §11.1 item 6): its
// subscription revenue, monthly and anniversary, its hosting charges and
// its expenses (the recurring expenses, payroll included, and the service
// fees), the last two as what they cost, and the balance after it. With day-level cash (payments not nil)
// it adds the batch's invoice payments, zero when nothing was paid;
// without, the notice is v0.1's exactly.
func (o *noticeOutbox) billed(t int64, revenue money.Amount, payments *money.Amount, charges, expenses, balance money.Amount) {
	fields := []Field{{Name: "revenue", Value: registry.MoneyText(revenue)}}
	text := "Billing: revenue " + revenue.Display()
	if payments != nil {
		fields = append(fields, Field{Name: "invoice_payments", Value: registry.MoneyText(*payments)})
		text += ", invoice payments " + payments.Display()
	}
	fields = append(fields, Field{Name: "charges", Value: registry.MoneyText(charges)},
		Field{Name: "expenses", Value: registry.MoneyText(expenses)}, Field{Name: "balance", Value: registry.MoneyText(balance)})
	o.Notify(t, NoticeBilling, Info,
		fmt.Sprintf("%s, hosting charges %s, expenses %s; balance %s.",
			text, charges.Display(), expenses.Display(), balance.Display()),
		fields...)
}

// actionStarted emits action_started for a player action applied: its kind
// and target, the new size for a resize, and the instant the box is due up
// when it is.
func (o *noticeOutbox) actionStarted(t int64, c *clock, kind, target, size string, upAt int64) {
	text := fmt.Sprintf("%s of %s started", kind, target)
	fields := []Field{{Name: "kind", Value: kind}, {Name: "target", Value: target}}
	if size != "" {
		text = fmt.Sprintf("%s of %s to %s started", kind, target, size)
		fields = append(fields, Field{Name: "size", Value: size})
	}
	if upAt >= 0 {
		at := c.Instant(upAt)
		text += fmt.Sprintf("; %s is due up at %s", target, registry.InstantText(at))
		fields = append(fields, Field{Name: "up_at", Value: registry.InstantText(at)})
	}
	o.Notify(t, NoticeActionStarted, Info, capitalize(text)+".", fields...)
}

// actionCompleted emits action_completed when the player's restart or
// resize has finished.
func (o *noticeOutbox) actionCompleted(t int64, kind, target string) {
	o.Notify(t, NoticeActionCompleted, Info, capitalize(fmt.Sprintf("%s of %s completed; %s is up.", kind, target, target)),
		Field{Name: "kind", Value: kind}, Field{Name: "target", Value: target})
}

func (o *noticeOutbox) objectiveMet(t int64, index int, kind string) {
	o.Notify(t, NoticeObjectiveMet, Info, fmt.Sprintf("Objective %d met: %s.", index, kind),
		Field{Name: "index", Value: intText(int64(index))}, Field{Name: "kind", Value: kind})
}

func (o *noticeOutbox) objectiveFailed(t int64, index int, kind string) {
	o.Notify(t, NoticeObjectiveFailed, Critical, fmt.Sprintf("Objective %d failed: %s.", index, kind),
		Field{Name: "index", Value: intText(int64(index))}, Field{Name: "kind", Value: kind})
}

// gameEnded emits game_ended with the outcome and the reason: critical if
// the game is lost, info if it is won.
func (o *noticeOutbox) gameEnded(t int64, outcome, reason string) {
	sev := Info
	if outcome == OutcomeLost {
		sev = Critical
	}
	o.Notify(t, NoticeGameEnded, sev, fmt.Sprintf("The game has ended: %s (%s).", outcome, reason),
		Field{Name: "outcome", Value: outcome}, Field{Name: "reason", Value: reason})
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
