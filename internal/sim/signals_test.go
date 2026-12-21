package sim

import (
	"slices"
	"testing"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim/market"
)

func moneyAmount(micros int64) money.Amount { return money.Amount(micros) }

// The tick of the crash at 2027-01-06T11:00:00Z, two days and eleven hours
// after the test games' start.
const signalsCrashTick = 2*86400 + 11*3600

// A game of 100 customers whose segment raises delayed signals, its server
// crashing for good at 11:00 on its third day. Light enough that the
// service is good until then.
func signalsSpec() spec {
	s := defaults()
	s.customers = 100
	s.rate = "0.05"
	s.signals = "{model: delayed_signals, mentions_per_hour: 1}"
	s.events = crashAt("outage", "app", "2027-01-06T11:00:00Z", "")
	return s
}

// noticesOf are the notices of one kind among ns.
func noticesOf(ns []Notice, kind NoticeKind) []Notice {
	var out []Notice
	for _, n := range ns {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

func field(n Notice, name string) string {
	for _, f := range n.Fields {
		if f.Name == name {
			return f.Value
		}
	}
	return ""
}

// A crash at 11:00 with ticket_delay 30m gives the segment's first tickets
// at 11:30, never before: the tickets observable reads 0 until then, and
// the first support_tickets notice comes in the 11:30 minute with the
// tickets counted since the start.
//
// @test-link [[req_signals_without_monitoring]]
// @test-link [[rule_signal_delays_fixed]]
// @test-link [[rule_support_tickets_notice]]
// @test-link [[specification_signal_delay_lines]]
// @test-link [[specification_signal_observables]]
func TestTicketsArriveAfterTheirDelay(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	stepTo(t, g, signalsCrashTick+30*60)
	if got := noticesOf(g.TakeNotices(), NoticeSupportTickets); len(got) != 0 {
		t.Fatalf("support_tickets before 11:30: %+v", got)
	}
	if v := valueOf(t, g, "bakeries.tickets"); !v.Data || v.Int != 0 {
		t.Fatalf("bakeries.tickets at 11:30:00 %+v; want 0", v)
	}
	stepTo(t, g, signalsCrashTick+31*60)
	tickets := valueOf(t, g, "bakeries.tickets").Int
	if tickets < 1 {
		t.Fatalf("no ticket by 11:31")
	}
	got := noticesOf(g.TakeNotices(), NoticeSupportTickets)
	if len(got) != 1 {
		t.Fatalf("support_tickets notices %+v; want one", got)
	}
	n := got[0]
	if n.Tick != signalsCrashTick+30*60+59 || n.Severity != Warning || field(n, "segment") != "bakeries" ||
		field(n, "count") != intText(tickets) || field(n, "since") != "2027-01-04T00:00:00Z" {
		t.Errorf("notice %+v; want the 11:30 minute's, warning, bakeries, %d since the start", n, tickets)
	}
}

// Tickets arriving every minute give a support_tickets notice at most once
// an hour, each counting the tickets since the previous one from the minute
// after it; tickets stop counting an hour after the last one arrived.
//
// @test-link [[rule_support_tickets_notice]]
// @test-link [[rule_signals_are_business_observables]]
func TestSupportTicketsNoticeHourly(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	stepTo(t, g, signalsCrashTick)
	g.TakeNotices()
	var arrived int64
	var notices []Notice
	end := int64(signalsCrashTick + 30*60 + 3*3600)
	for g.Tick() < end {
		stepTo(t, g, g.Tick()+60)
		notices = append(notices, noticesOf(g.TakeNotices(), NoticeSupportTickets)...)
		line, _ := market.SeamOf(&g.market).SignalLine(0)
		arrived += line.TicketWindow[(g.Tick()/60-1)%60]
	}
	if len(notices) != 3 {
		t.Fatalf("%d support_tickets notices over three hours of tickets; want 3", len(notices))
	}
	var counted int64
	for i, n := range notices {
		if i > 0 && n.Tick-notices[i-1].Tick != 3600 {
			t.Errorf("notice %d an interval of %d s after the previous one; want 3600", i, n.Tick-notices[i-1].Tick)
		}
		if i > 0 {
			want := registry.InstantText(g.clock.Instant(notices[i-1].Tick + 1))
			if field(n, "since") != want {
				t.Errorf("notice %d since %s; want %s", i, field(n, "since"), want)
			}
		}
		c, _ := parseInt(field(n, "count"))
		counted += c
	}
	sig, _ := market.SeamOf(&g.market).SignalLine(0)
	if counted+sig.SinceNotice != arrived {
		t.Errorf("notices count %d, %d waiting; %d arrived", counted, sig.SinceNotice, arrived)
	}
}

func parseInt(s string) (int64, bool) {
	var v int64
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
		v = v*10 + int64(c-'0')
	}
	return v, s != ""
}

// A burst of mentions makes a social spike, which damages the reputation by
// spike_damage at once; a second burst within six hours makes none, one
// after six hours does. Mentions arrive social_delay after the bad minute.
//
// @test-link [[rule_social_spike]]
// @test-link [[rule_reputation]]
// @test-link [[specification_signal_delay_lines]]
func TestSocialSpikeDamagesReputation(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	stepTo(t, g, signalsCrashTick+5*60)
	if market.SeamOf(&g.market).SocialLastHour() != 0 && market.SeamOf(&g.market).SocialWindow((signalsCrashTick/60+4)%60) != 0 {
		t.Errorf("mentions before social_delay")
	}
	if g.Reputation() != 1 {
		t.Fatalf("reputation %v before any spike; want 1", g.Reputation())
	}
	var spikes []Notice
	for g.Tick() < signalsCrashTick+7*3600 {
		before := g.Reputation()
		stepTo(t, g, g.Tick()+60)
		got := noticesOf(g.TakeNotices(), NoticeSocialSpike)
		if len(got) > 0 && g.Reputation() > before-0.1+1e-4 { // a minute's recovery aside
			t.Errorf("a spike at tick %d left the reputation at %v from %v", got[0].Tick, g.Reputation(), before)
		}
		spikes = append(spikes, got...)
	}
	if len(spikes) != 2 {
		t.Fatalf("%d spikes in seven hours of complaints; want 2", len(spikes))
	}
	if gap := spikes[1].Tick - spikes[0].Tick; gap < 6*3600 || gap >= 6*3600+60 {
		t.Errorf("spikes %d s apart; want the first minute six hours on", gap)
	}
	if m, _ := parseInt(field(spikes[0], "mentions")); m < 3 || spikes[0].Severity != Warning {
		t.Errorf("spike %+v; want a warning with at least 3 mentions", spikes[0])
	}
	if social := valueOf(t, g, "social"); social.Int != market.SeamOf(&g.market).SocialLastHour() || social.Int == 0 {
		t.Errorf("social %+v; want the company's mentions of the last hour, %d", social, market.SeamOf(&g.market).SocialLastHour())
	}
}

// Two mentions in 15 minutes never make a spike, whatever the baseline.
//
// @test-link [[rule_social_spike]]
func TestTwoMentionsNeverSpike(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	market.SeamOf(&g.market).ForceSocial(10, 2)
	if _, ok := market.SeamOf(&g.market).SocialSpike(11*60, 10, 0); ok {
		t.Error("two mentions made a spike")
	}
	market.SeamOf(&g.market).ForceSocial(10, 1)
	if _, ok := market.SeamOf(&g.market).SocialSpike(11*60, 10, 1.01); ok {
		t.Error("three mentions under three times the baseline made a spike")
	}
	if m, ok := market.SeamOf(&g.market).SocialSpike(11*60, 10, 1); !ok || m != 3 {
		t.Errorf("three mentions at three times the baseline: %d, %v; want a spike of 3", m, ok)
	}
}

// A scenario whose segments all have signals none raises nothing: no
// signal notice, its tickets and social at 0, no signals state encoded.
//
// @test-link [[req_signals_without_monitoring]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestNoSignalsRaisesNothing(t *testing.T) {
	s := signalsSpec()
	s.signals = ""
	g := newGame(t, s, Options{})
	if _, hasLine := market.SeamOf(&g.market).SignalLine(0); market.SeamOf(&g.market).HasSocial() || hasLine || slices.Contains(g.optional, signalsSection) {
		t.Fatal("a game without delayed_signals has signals state")
	}
	stepTo(t, g, signalsCrashTick+3*3600)
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeSupportTickets || n.Kind == NoticeSocialSpike || n.Kind == NoticeRefundRequested {
			t.Errorf("notice %+v under signals none", n)
		}
	}
	for _, name := range []string{"bakeries.tickets", "social"} {
		if v := valueOf(t, g, name); !v.Data || v.Int != 0 {
			t.Errorf("%s = %+v; want 0", name, v)
		}
	}
	if g.Reputation() != 1 {
		t.Errorf("reputation %v; want 1", g.Reputation())
	}
}

// A state saved mid-delay restores to the same arrivals at the same
// minutes, and a signals state out of range is refused.
//
// @test-link [[specification_signal_delay_lines]]
// @test-link [[rule_state_encoded_only_when_present]]
func TestSignalsSectionRestores(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	if !slices.Contains(g.optional, signalsSection) {
		t.Fatal("no signals section in a game with delayed_signals")
	}
	stepTo(t, g, signalsCrashTick+15*60)
	g.TakeNotices()
	r, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs())
	if err != nil {
		t.Fatal(err)
	}
	sameGame(t, r, g)
	stepTo(t, g, signalsCrashTick+8*3600)
	stepTo(t, r, signalsCrashTick+8*3600)
	sameGame(t, r, g)
	if a, b := g.TakeNotices(), r.TakeNotices(); !slices.EqualFunc(a, b, sameNotice) {
		t.Errorf("restored game's notices differ:\n%+v\n%+v", b, a)
	}
	if g.Hash() != r.Hash() {
		t.Error("hashes differ")
	}

	market.SeamOf(&g.market).ForceTicketAcc(0, 1.5)
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("a ticket accumulator of 1.5 restored")
	}
}

func sameNotice(a, b Notice) bool {
	return a.Tick == b.Tick && a.Kind == b.Kind && a.Severity == b.Severity && a.Text == b.Text &&
		slices.Equal(a.Fields, b.Fields)
}

// A game whose customers leave unhappy fast once the server crashes, and
// ask for refunds an hour after leaving.
func refundSpec() spec {
	s := signalsSpec()
	s.signals = "{model: delayed_signals, refund_delay: 1h}"
	s.churn = "{model: linear_hazard, dissatisfied_per_active_day: 1, threshold: 0.95}"
	s.cash = "100000.00"
	return s
}

// Customers lost unhappy bring refund requests refund_delay after the
// minute they left, refund_share of them through an accumulator: one
// refund entry and one refund_requested notice per segment and minute,
// one month's price each, booked at once.
//
// @test-link [[rule_refund_requests]]
// @test-link [[specification_signal_delay_lines]]
func TestRefundsAfterTheirDelay(t *testing.T) {
	g := newGame(t, refundSpec(), Options{})
	var lost []Notice
	var refunds []Notice
	for g.Tick() < signalsCrashTick+6*3600 {
		stepTo(t, g, g.Tick()+3600)
		ns := g.TakeNotices()
		lost = append(lost, noticesOf(ns, NoticeCustomersLost)...)
		refunds = append(refunds, noticesOf(ns, NoticeRefundRequested)...)
	}
	unhappyAt := map[int64]int64{}
	var unhappy int64
	for _, n := range lost {
		u, _ := parseInt(field(n, "unhappy"))
		unhappyAt[n.Tick] += u
		unhappy += u
	}
	if unhappy < 10 || len(refunds) == 0 {
		t.Fatalf("%d lost unhappy, %d refund notices; want customers lost and refunds", unhappy, len(refunds))
	}
	entries := map[int64]int64{}
	for _, e := range g.LedgerEntries(0) {
		if e.Kind == "refund" {
			entries[e.Tick] = int64(e.Amount)
			if e.Subject != "bakeries" {
				t.Errorf("refund entry %+v; want bakeries'", e)
			}
		}
	}
	var requested int64
	for _, n := range refunds {
		c, _ := parseInt(field(n, "count"))
		requested += c
		if unhappyAt[n.Tick-3600] == 0 {
			t.Errorf("a refund at tick %d, an hour after a minute nobody left unhappy", n.Tick)
		}
		want := int64(c) * 49_000_000
		if field(n, "segment") != "bakeries" || field(n, "amount") != registry.MoneyText(moneyAmount(want)) || entries[n.Tick] != -want || n.Severity != Warning {
			t.Errorf("refund notice %+v, entry %d; want %d customers at 49.00, booked", n, entries[n.Tick], c)
		}
	}
	if len(entries) != len(refunds) {
		t.Errorf("%d refund entries, %d notices", len(entries), len(refunds))
	}
	// Half of those lost unhappy more than an hour before the last tick
	// asked, give or take the accumulator's half.
	var due int64
	for tick, u := range unhappyAt {
		if tick+3600 < g.Tick() {
			due += u
		}
	}
	if d := 2*requested - due; d < -1 || d > 1 {
		t.Errorf("%d refunds for %d customers lost unhappy an hour ago; want half", requested, due)
	}
}

// Customers lost for other reasons bring no refund, and a segment under
// signals none none at all.
//
// @test-link [[rule_refund_requests]]
func TestNoRefundsWithoutUnhappyLeavers(t *testing.T) {
	calm := refundSpec()
	calm.events = ""
	calm.churn = "{model: linear_hazard, base_per_month: 0.5}"
	none := refundSpec()
	none.signals = ""
	for name, s := range map[string]spec{"other reasons": calm, "signals none": none} {
		g := newGame(t, s, Options{})
		stepTo(t, g, signalsCrashTick+6*3600)
		if got := noticesOf(g.TakeNotices(), NoticeRefundRequested); len(got) != 0 {
			t.Errorf("%s: refunds %+v", name, got)
		}
		if name == "other reasons" && market.SeamOf(&g.market).Seg(0).State().LostOther == 0 {
			t.Errorf("%s: nobody left", name)
		}
	}
}

// A refund that takes the balance below minus the overdraft ends the game,
// bankrupt, at its tick.
//
// @test-link [[rule_refund_requests]]
// @test-link [[rule_bankruptcy_below_overdraft]]
func TestRefundBankrupts(t *testing.T) {
	s := refundSpec()
	s.cash = "100.00"
	g := newGame(t, s, Options{})
	for !g.Ended() && g.Tick() < signalsCrashTick+6*3600 {
		step(t, g, 60)
	}
	r, ok := g.Result()
	if !ok || r.Reason != "bankrupt" {
		t.Fatalf("result %+v, %v; want bankrupt", r, ok)
	}
	var last Notice
	for _, n := range g.TakeNotices() {
		if n.Kind == NoticeRefundRequested {
			last = n
		}
	}
	if last.Kind == "" || last.Tick != g.Tick()-1 {
		t.Errorf("the last refund at tick %d; the game ended after tick %d", last.Tick, g.Tick()-1)
	}
}

// An alert rule on <segment>.tickets > 0 fires at the minute the first
// tickets arrive and resolves an hour after the last one; one on
// <segment>.mrr below an amount fires when the segment's MRR falls under
// it, as mrr does for the total, compared as money.
//
// @test-link [[rule_alert_conditions_on_signals]]
// @test-link [[specification_signal_observables]]
func TestAlertsOnSignalsAndSegmentMRR(t *testing.T) {
	s := signalsSpec()
	s.events = crashAt("outage", "app", "2027-01-06T11:00:00Z", "20m")
	s.churn = "{model: linear_hazard, dissatisfied_per_active_day: 1, threshold: 0.95}"
	g := newGame(t, s, Options{})
	for rule, cond := range map[string]string{"tickets": "bakeries.tickets>0", "segment-mrr": "bakeries.mrr<4900.00", "mrr": "mrr<4900.00", "social": "social>=1"} {
		g.QueueAlert(AlertAction{Kind: AlertSet, Rule: rule, Condition: cond})
	}
	var changes []AlertChange
	var lost []Notice
	for g.Tick() < signalsCrashTick+4*3600 {
		step(t, g, 60)
		changes = append(changes, g.TakeAlertChanges()...)
		lost = append(lost, noticesOf(g.TakeNotices(), NoticeCustomersLost)...)
	}
	first := map[string]AlertChange{}
	resolved := map[string]AlertChange{}
	for _, c := range changes {
		if _, ok := first[c.Rule]; !ok && c.Change == ChangeFired {
			first[c.Rule] = c
		}
		if c.Change == ChangeResolved {
			resolved[c.Rule] = c
		}
	}
	if c := first["tickets"]; c.Tick != signalsCrashTick+30*60+59 || c.Value.Int < 1 {
		t.Errorf("tickets alert fired %+v; want at the 11:30 minute's end", c)
	}
	sig, _ := market.SeamOf(&g.market).SignalLine(0)
	if c, ok := resolved["tickets"]; !ok || c.Tick != (sig.LastTicket+60)*60+59 {
		t.Errorf("tickets alert resolved %+v; want an hour after the last ticket, minute %d", c, sig.LastTicket)
	}
	if len(lost) == 0 {
		t.Fatal("nobody left")
	}
	if c := first["segment-mrr"]; c.Tick != lost[0].Tick || c.Unit != UnitMoney || c.Tick != first["mrr"].Tick {
		t.Errorf("segment MRR alert fired %+v; want at the first loss, tick %d, as mrr's %+v", c, lost[0].Tick, first["mrr"])
	}
	if _, ok := first["social"]; !ok {
		t.Error("the social alert never fired")
	}
}

// Conditions on the signals take an integer, on a segment's MRR an amount;
// an inactive segment's tickets are outside the player view.
//
// @test-link [[rule_alert_conditions_on_signals]]
// @test-link [[specification_signal_observables]]
func TestSignalConditionForms(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	for _, ok := range []string{"bakeries.tickets>0", "social>=5", "bakeries.mrr<500.00", "bakeries.mrr>=12", "social<=0"} {
		if _, err := g.CheckCondition(ok); err != nil {
			t.Errorf("%s refused: %v", ok, err)
		}
	}
	for _, bad := range []string{"bakeries.tickets>0.5", "social>-1", "bakeries.mrr<1.005", "social=nodata"} {
		if _, err := g.CheckCondition(bad); err == nil || err.(*ConditionError).Code != CodeInvalidCondition {
			t.Errorf("%s: %v; want invalid_condition", bad, err)
		}
	}
	market.SeamOf(&g.market).Seg(0).ForceActive(false)
	if _, err := g.CheckCondition("bakeries.tickets>0"); err == nil || err.(*ConditionError).Code != CodeUnknownObservable {
		t.Errorf("an inactive segment's tickets: %v; want unknown_observable", err)
	}
	if _, err := g.CheckCondition("social>0"); err != nil {
		t.Errorf("social refused with a segment inactive: %v", err)
	}
}
