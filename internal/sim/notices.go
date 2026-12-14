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

// The notice kinds the simulation emits (MS §11.7), each equal to its
// registry entry's name.
const (
	NoticeGameStarted     = "game_started"
	NoticeCustomersLost   = "customers_lost"
	NoticeCustomersWon    = "customers_won"
	NoticeBilling         = "billing"
	NoticeActionStarted   = "action_started"
	NoticeActionCompleted = "action_completed"
	NoticeObjectiveMet    = "objective_met"
	NoticeObjectiveFailed = "objective_failed"
	NoticeGameEnded       = "game_ended"
	// MS v0.3 §11.1: a contract account's renewal.
	NoticeRenewalUpcoming = "renewal_upcoming"
	NoticeAccountRenewed  = "account_renewed"
	NoticeAccountLost     = "account_lost"
)

// NoticeKinds lists the notice kinds the simulation emits, in the order of
// MS §11.7, then v0.3's.
var NoticeKinds = []string{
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
	Kind     string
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

func (g *Game) notify(kind string, sev Severity, text string, fields ...Field) {
	g.outbox = append(g.outbox, Notice{Tick: g.tick, Kind: kind, Severity: sev, Text: text, Fields: fields})
}

func intText(v int64) string { return strconv.FormatInt(v, 10) }

// moneyText writes an amount exactly, with at least two decimals and no
// trailing zero beyond them: 49.00, 0.0125, -3.50.
func moneyText(a money.Amount) string {
	m := uint64(a)
	sign := ""
	if a < 0 {
		sign, m = "-", -uint64(a)
	}
	frac := strings.TrimRight(fmt.Sprintf("%06d", m%money.MicrosPerUnit), "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return fmt.Sprintf("%s%d.%s", sign, m/money.MicrosPerUnit, frac)
}

func instantText(t time.Time) string { return t.UTC().Format(time.RFC3339) }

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
func (g *Game) customersLost(segment string, unhappy, other int64) {
	g.notify(NoticeCustomersLost, Warning,
		fmt.Sprintf("%s cancelled their subscription: %d unhappy with the service, %d for other reasons.",
			customersText(unhappy+other), unhappy, other),
		Field{"segment", segment}, Field{"unhappy", intText(unhappy)}, Field{"other", intText(other)})
}

// customersWon emits customers_won for a minute in which customers joined,
// from acquisition or from a marketing push. In a scenario that can start a
// push it gives their source; without, the notice is v0.1's exactly.
func (g *Game) customersWon(segment string, count int64, source string) {
	text := customersText(count) + " subscribed."
	if source == sourcePush {
		text = customersText(count) + " subscribed, from the marketing push."
	}
	fields := []Field{{"segment", segment}, {"count", intText(count)}}
	if g.pushNotices {
		fields = append(fields, Field{"source", source})
	}
	g.notify(NoticeCustomersWon, Info, text, fields...)
}

// billed emits billing for a batch (MS v0.3 §11.1 item 6): its
// subscription revenue, monthly and anniversary, its hosting charges and
// its expenses (the recurring expenses, payroll included, and the service
// fees), the last two as what they cost, and the balance after it. With day-level cash (payments not nil)
// it adds the batch's invoice payments, zero when nothing was paid;
// without, the notice is v0.1's exactly.
func (g *Game) billed(revenue money.Amount, payments *money.Amount, charges, expenses, balance money.Amount) {
	fields := []Field{{"revenue", moneyText(revenue)}}
	text := "Billing: revenue " + revenue.Display()
	if payments != nil {
		fields = append(fields, Field{"invoice_payments", moneyText(*payments)})
		text += ", invoice payments " + payments.Display()
	}
	fields = append(fields, Field{"charges", moneyText(charges)},
		Field{"expenses", moneyText(expenses)}, Field{"balance", moneyText(balance)})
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
		text += fmt.Sprintf("; %s is due up at %s", target, instantText(at))
		fields = append(fields, Field{"up_at", instantText(at)})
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
func (g *Game) renewalNotice(segment string, a registry.Account, renewal time.Time, outlook string) {
	sev, read := Info, "on track"
	if outlook == customers.OutlookAtRisk {
		sev, read = Warning, "at risk"
	}
	g.notify(NoticeRenewalUpcoming, sev,
		fmt.Sprintf("%s's contract comes up for renewal on %s; the account manager says it is %s.", a.Label, instantText(renewal), read),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"renewal", instantText(renewal)}, Field{"outlook", outlook})
}

// accountRenewed emits account_renewed: the account's new term has started.
func (g *Game) accountRenewed(segment string, a registry.Account, next time.Time) {
	g.notify(NoticeAccountRenewed, Info,
		fmt.Sprintf("%s renewed its contract; its next renewal is on %s.", a.Label, instantText(next)),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"next_renewal", instantText(next)})
}

// accountLost emits account_lost: the account did not renew, and why.
func (g *Game) accountLost(segment string, a registry.Account, cause string) {
	why := "for other reasons"
	if cause == customers.CauseUnhappy {
		why = "unhappy with the service"
	}
	g.notify(NoticeAccountLost, Critical, fmt.Sprintf("%s did not renew its contract, %s.", a.Label, why),
		Field{"segment", segment}, Field{"account", a.ID}, Field{"cause", cause})
}
