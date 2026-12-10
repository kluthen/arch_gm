package sim

import (
	"slices"
	"testing"
)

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
func noticesOf(ns []Notice, kind string) []Notice {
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
		arrived += g.segments[0].signals.TicketWindow[(g.Tick()/60-1)%60]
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
			want := instantText(g.clock.instant(notices[i-1].Tick + 1))
			if field(n, "since") != want {
				t.Errorf("notice %d since %s; want %s", i, field(n, "since"), want)
			}
		}
		c, _ := parseInt(field(n, "count"))
		counted += c
	}
	sig := g.segments[0].signals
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
	if g.social.LastHour() != 0 && g.social.Window[(signalsCrashTick/60+4)%60] != 0 {
		t.Errorf("mentions before social_delay")
	}
	if g.reputation.Level != 1 {
		t.Fatalf("reputation %v before any spike; want 1", g.reputation.Level)
	}
	var spikes []Notice
	for g.Tick() < signalsCrashTick+7*3600 {
		before := g.reputation.Level
		stepTo(t, g, g.Tick()+60)
		got := noticesOf(g.TakeNotices(), NoticeSocialSpike)
		if len(got) > 0 && g.reputation.Level > before-0.1+1e-4 { // a minute's recovery aside
			t.Errorf("a spike at tick %d left the reputation at %v from %v", got[0].Tick, g.reputation.Level, before)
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
	if social := valueOf(t, g, "social"); social.Int != g.social.LastHour() || social.Int == 0 {
		t.Errorf("social %+v; want the company's mentions of the last hour, %d", social, g.social.LastHour())
	}
}

// Two mentions in 15 minutes never make a spike, whatever the baseline.
//
// @test-link [[rule_social_spike]]
func TestTwoMentionsNeverSpike(t *testing.T) {
	g := newGame(t, signalsSpec(), Options{})
	g.social.Add(10, 2)
	if _, ok := g.social.Spike(11*60, 10, 0); ok {
		t.Error("two mentions made a spike")
	}
	g.social.Add(10, 1)
	if _, ok := g.social.Spike(11*60, 10, 1.01); ok {
		t.Error("three mentions under three times the baseline made a spike")
	}
	if m, ok := g.social.Spike(11*60, 10, 1); !ok || m != 3 {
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
	if g.social != nil || g.segments[0].signals != nil || slices.Contains(g.optional, signalsSection) {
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
	if g.reputation.Level != 1 {
		t.Errorf("reputation %v; want 1", g.reputation.Level)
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

	g.segments[0].signals.TicketAcc = 1.5
	if _, err := Restore(g.sc, g.set, g.Encode(), g.EncodeOutputs()); err == nil {
		t.Error("a ticket accumulator of 1.5 restored")
	}
}

func sameNotice(a, b Notice) bool {
	return a.Tick == b.Tick && a.Kind == b.Kind && a.Severity == b.Severity && a.Text == b.Text &&
		slices.Equal(a.Fields, b.Fields)
}
