package sim

// @spec-link [[entity_notice]]
// @spec-link [[rule_notice_kinds]]
// @spec-link [[rule_box_changes_unannounced]]
// @spec-link [[rule_churn_counted_by_cause]]

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// NoticeKind is a notice's kind: the name of its registry entry.
type NoticeKind string

// The notice kinds the simulation emits (MS §11.7), each equal to its
// registry entry's name.
const (
	NoticeGameStarted     NoticeKind = "game_started"
	NoticeCustomersLost   NoticeKind = "customers_lost"
	NoticeCustomersWon    NoticeKind = "customers_won"
	NoticeBilling         NoticeKind = "billing"
	NoticeActionStarted   NoticeKind = "action_started"
	NoticeActionCompleted NoticeKind = "action_completed"
	NoticeObjectiveMet    NoticeKind = "objective_met"
	NoticeObjectiveFailed NoticeKind = "objective_failed"
	NoticeGameEnded       NoticeKind = "game_ended"
	// MS v0.3 §11.1: a contract account's renewal.
	NoticeRenewalUpcoming NoticeKind = "renewal_upcoming"
	NoticeAccountRenewed  NoticeKind = "account_renewed"
	NoticeAccountLost     NoticeKind = "account_lost"
)

// NoticeKinds lists the notice kinds the simulation emits, in the order of
// MS §11.7, then v0.3's.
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

// Severity is a notice's severity.
type Severity int

// The severities.
const (
	Info Severity = iota + 1
	Warning
	Critical
)

func (s Severity) String() string {
	switch s {
	case Info:
		return "info"
	case Warning:
		return "warning"
	case Critical:
		return "critical"
	}
	return fmt.Sprintf("Severity(%d)", int(s))
}

// Field is one of a notice's fields: its name and its value as text in its
// canonical form (integers in decimal, money with at least two decimals,
// instants in RFC 3339 UTC).
type Field struct {
	Name  string
	Value string
}

// Notice is a player-visible, tick-stamped message (entity_notice). Notices
// are not game state: they are not encoded and change no hash.
type Notice struct {
	Tick     int64 // the tick being processed when it was emitted; 0 for game_started
	Kind     NoticeKind
	Severity Severity
	Text     string // the sentence the player reads
	Fields   []Field
}

// TakeNotices returns the notices emitted since the last call, in emission
// order, and empties the outbox.
func (g *Game) TakeNotices() []Notice {
	out := g.outbox
	g.outbox = nil
	return out
}

// noticeOutbox is the notices emitted and not yet taken, in emission order:
// the coordinator's, handed to the market as its port to the notices.
type noticeOutbox []Notice

// notify emits a notice at tick t.
func (o *noticeOutbox) notify(t int64, kind NoticeKind, sev Severity, text string, fields ...Field) {
	*o = append(*o, Notice{Tick: t, Kind: kind, Severity: sev, Text: text, Fields: fields})
}

func (g *Game) notify(kind NoticeKind, sev Severity, text string, fields ...Field) {
	g.outbox.notify(g.tick, kind, sev, text, fields...)
}

func intText(v int64) string { return strconv.FormatInt(v, 10) }

func customersText(n int64) string {
	if n == 1 {
		return "1 customer"
	}
	return intText(n) + " customers"
}

// started emits game_started, at tick 0, with the briefing.
func (g *Game) started() {
	text := "The game has started."
	if b := strings.TrimSpace(g.sc.Briefing); b != "" {
		text += " " + b
	}
	g.notify(NoticeGameStarted, Info, text, Field{"briefing", g.sc.Briefing})
}

// customersLost emits customers_lost for a minute in which customers left,
// with the count by cause.
func (m *market) customersLost(t int64, segment string, unhappy, other int64) {
	m.out.notify(t, NoticeCustomersLost, Warning,
		fmt.Sprintf("%s cancelled their subscription: %d unhappy with the service, %d for other reasons.",
			customersText(unhappy+other), unhappy, other),
		Field{"segment", segment}, Field{"unhappy", intText(unhappy)}, Field{"other", intText(other)})
}

// customersWon emits customers_won for a minute in which customers joined,
// from acquisition or from a marketing push. In a scenario that can start a
// push it gives their source; without, the notice is v0.1's exactly.
func (m *market) customersWon(t int64, segment string, count int64, source string) {
	text := customersText(count) + " subscribed."
	if source == sourcePush {
		text = customersText(count) + " subscribed, from the marketing push."
	}
	fields := []Field{{"segment", segment}, {"count", intText(count)}}
	if m.pushNotices {
		fields = append(fields, Field{"source", source})
	}
	m.out.notify(t, NoticeCustomersWon, Info, text, fields...)
}

// billed emits billing for a batch (MS v0.3 §11.1 item 6): its
// subscription revenue, monthly and anniversary, its hosting charges and
// its expenses (the recurring expenses, payroll included, and the service
// fees), the last two as what they cost, and the balance after it. With day-level cash (payments not nil)
// it adds the batch's invoice payments, zero when nothing was paid;
// without, the notice is v0.1's exactly.
func (g *Game) billed(revenue money.Amount, payments *money.Amount, charges, expenses, balance money.Amount) {
	fields := []Field{{"revenue", registry.MoneyText(revenue)}}
	text := "Billing: revenue " + revenue.Display()
	if payments != nil {
		fields = append(fields, Field{"invoice_payments", registry.MoneyText(*payments)})
		text += ", invoice payments " + payments.Display()
	}
	fields = append(fields, Field{"charges", registry.MoneyText(charges)},
		Field{"expenses", registry.MoneyText(expenses)}, Field{"balance", registry.MoneyText(balance)})
	g.notify(NoticeBilling, Info,
		fmt.Sprintf("%s, hosting charges %s, expenses %s; balance %s.",
			text, charges.Display(), expenses.Display(), balance.Display()),
		fields...)
}

// actionStarted emits action_started for a player action applied: its kind
// and target, the new size for a resize, and the instant the box is due up
// when it is.
func (g *Game) actionStarted(kind, target, size string, upAt int64) {
	text := fmt.Sprintf("%s of %s started", kind, target)
	fields := []Field{{"kind", kind}, {"target", target}}
	if size != "" {
		text = fmt.Sprintf("%s of %s to %s started", kind, target, size)
		fields = append(fields, Field{"size", size})
	}
	if upAt >= 0 {
		at := g.clock.instant(upAt)
		text += fmt.Sprintf("; %s is due up at %s", target, registry.InstantText(at))
		fields = append(fields, Field{"up_at", registry.InstantText(at)})
	}
	g.notify(NoticeActionStarted, Info, capitalize(text)+".", fields...)
}

// actionCompleted emits action_completed when the player's restart or
// resize has finished.
func (g *Game) actionCompleted(kind, target string) {
	g.notify(NoticeActionCompleted, Info, capitalize(fmt.Sprintf("%s of %s completed; %s is up.", kind, target, target)),
		Field{"kind", kind}, Field{"target", target})
}

func (g *Game) objectiveMet(index int, kind string) {
	g.notify(NoticeObjectiveMet, Info, fmt.Sprintf("Objective %d met: %s.", index, kind),
		Field{"index", intText(int64(index))}, Field{"kind", kind})
}

func (g *Game) objectiveFailed(index int, kind string) {
	g.notify(NoticeObjectiveFailed, Critical, fmt.Sprintf("Objective %d failed: %s.", index, kind),
		Field{"index", intText(int64(index))}, Field{"kind", kind})
}

// gameEnded emits game_ended with the outcome and the reason: critical if
// the game is lost, info if it is won.
func (g *Game) gameEnded(outcome, reason string) {
	sev := Info
	if outcome == OutcomeLost {
		sev = Critical
	}
	g.notify(NoticeGameEnded, sev, fmt.Sprintf("The game has ended: %s (%s).", outcome, reason),
		Field{"outcome", outcome}, Field{"reason", reason})
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// renewalNotice emits renewal_upcoming: the account manager's outlook for
// an account's renewal, a warning when at risk.
func (m *market) renewalNotice(t int64, segment string, a registry.Account, renewal time.Time, outlook string) {
	sev, read := Info, "on track"
	if outlook == customers.OutlookAtRisk {
		sev, read = Warning, "at risk"
	}
	m.out.notify(t, NoticeRenewalUpcoming, sev,
		fmt.Sprintf("%s's contract comes up for renewal on %s; the account manager says it is %s.", a.Label, registry.InstantText(renewal), read),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"renewal", registry.InstantText(renewal)}, Field{"outlook", outlook})
}

// accountRenewed emits account_renewed: the account's new term has started.
func (m *market) accountRenewed(t int64, segment string, a registry.Account, next time.Time) {
	m.out.notify(t, NoticeAccountRenewed, Info,
		fmt.Sprintf("%s renewed its contract; its next renewal is on %s.", a.Label, registry.InstantText(next)),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"next_renewal", registry.InstantText(next)})
}

// accountLost emits account_lost: the account did not renew, and why.
func (m *market) accountLost(t int64, segment string, a registry.Account, cause string) {
	why := "for other reasons"
	if cause == customers.CauseUnhappy {
		why = "unhappy with the service"
	}
	m.out.notify(t, NoticeAccountLost, Critical, fmt.Sprintf("%s did not renew its contract, %s.", a.Label, why),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"cause", cause})
}
