package sim

// @spec-link [[specification_observable_names]]
// @spec-link [[specification_signal_observables]]
// @spec-link [[rule_signals_are_business_observables]]
// @spec-link [[rule_alert_conditions_on_signals]]
// @spec-link [[specification_added_observable_names]]
// @spec-link [[api_game_reads]]
// @spec-link [[rule_observables_granted_by_sensors]]
// @spec-link [[rule_omniscient_customer_observables]]
// @spec-link [[specification_v03_stream_additions]]

import (
	"slices"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/disks"
	"github.com/kluthen/arch_gm/internal/sim/market"
	"github.com/kluthen/arch_gm/internal/sim/monitoring"
	"github.com/kluthen/arch_gm/internal/sim/site"
)

// obsKind is what an observable reads.
type obsKind uint8

const (
	obsCustomers obsKind = iota + 1
	obsSegCustomers
	obsMRR
	obsCash
	obsUnbilled
	obsSensor // a box's reading
	obsBacklog
	obsBoxCalls
	obsBoxAdmitted
	obsBoxUtilisation
	obsBoxBusy
	obsBoxResponse
	obsBoxInFlight
	obsBoxMem
	obsJourneyArrivals
	obsJourneyAdmittedShare
	obsJourneyResponseTime
	obsJourneyTickApdex
	obsJourneyTickErrorRate
	obsJourneyActivity
	obsJourneyApdex
	obsJourneyErrorRate
	obsSegSatisfaction
	obsSegBaseChurnAcc
	obsSegDissatisfactionChurnAcc
	obsSegAcquisitionAcc
	obsSegNotWon
	obsSegBadMinutes
	obsSegWon
	obsSegLostUnhappy
	obsSegLostOther
	obsSegMRR
	obsSegJourneyApdex
	obsSegJourneyRate
	obsSegJourneyErrorRate
	obsSegRemembered
	obsSegWorst
	obsSegGrievances
	obsReputation
	obsSegTickets
	obsSocial
	obsHardware // a hardware sensor's: at is its index among the game's hwObservables
	obsSegJourneyBlocked
	obsWorkloadRate
	obsWorkloadSuccess
	obsThirdPartyLost
	obsDisk // a data-holding box's disk gauge (disk.go)
)

type obsSuffix struct {
	suffix string
	unit   Unit
	kind   obsKind
}

// The omniscient-only observables, per box, of the journey and per
// segment, in their fixed order.
var (
	boxObservables = []obsSuffix{
		{"backlog", UnitNumber, obsBacklog}, {"calls", UnitNumber, obsBoxCalls},
		{"admitted_calls", UnitNumber, obsBoxAdmitted}, {"utilisation", UnitNumber, obsBoxUtilisation},
		{"busy", UnitNumber, obsBoxBusy}, {"response", UnitNumber, obsBoxResponse},
		{"in_flight", UnitNumber, obsBoxInFlight}, {"mem_mb", UnitNumber, obsBoxMem},
	}
	journeyObservables = []obsSuffix{
		{"arrivals", UnitNumber, obsJourneyArrivals}, {"admitted_share", UnitNumber, obsJourneyAdmittedShare},
		{"response_time", UnitNumber, obsJourneyResponseTime}, {"tick_apdex", UnitNumber, obsJourneyTickApdex},
		{"tick_error_rate", UnitNumber, obsJourneyTickErrorRate}, {"activity", UnitNumber, obsJourneyActivity},
		{"apdex", UnitNumber, obsJourneyApdex}, {"error_rate", UnitNumber, obsJourneyErrorRate},
	}
	segmentObservables = []obsSuffix{
		{"satisfaction", UnitNumber, obsSegSatisfaction},
		{"base_churn_accumulator", UnitNumber, obsSegBaseChurnAcc},
		{"dissatisfaction_churn_accumulator", UnitNumber, obsSegDissatisfactionChurnAcc},
		{"acquisition_accumulator", UnitNumber, obsSegAcquisitionAcc},
		{"not_won", UnitNumber, obsSegNotWon},
		{"bad_service_customer_minutes", UnitNumber, obsSegBadMinutes},
		{"won", UnitCount, obsSegWon}, {"lost_unhappy", UnitCount, obsSegLostUnhappy},
		{"lost_other", UnitCount, obsSegLostOther},
	}
	// v0.3's, per segment: the remembered satisfaction and its memories.
	memoryObservables = []obsSuffix{
		{"remembered", UnitNumber, obsSegRemembered}, {"worst", UnitNumber, obsSegWorst},
		{"grievances", UnitNumber, obsSegGrievances},
	}
)

// journeyPrefix names the journey's observables.
const journeyPrefix = "journey"

// observableSocial is the company's mentions of the last 60 minutes, a
// reserved identifier.
const observableSocial = "social"

// obsBuilder lists the game's observables: each one is added with the
// source that answers for it.
type obsBuilder struct {
	mon   *monitoring.Monitoring
	sc    *scenario.Scenario
	fleet *boxes.Fleet
	hw    *site.Hardware
	mk    *market.Market
	disk  *disks.Disks
	src   sources
}

func (b obsBuilder) add(src monitoring.Source, name string, unit Unit, grant string, kind obsKind, idx, at int) {
	b.mon.Add(ObservableInfo{Name: name, Unit: unit, Grant: grant}, src, monitoring.Ref{Kind: int(kind), Idx: idx, At: at})
}

// addSeg adds the business observable of segment seg.
func (b obsBuilder) addSeg(seg int, src monitoring.Source, name string, unit Unit, grant string, kind obsKind, at int) {
	b.mon.AddOfSegment(seg, ObservableInfo{Name: name, Unit: unit, Grant: grant}, src, monitoring.Ref{Kind: int(kind), Idx: seg, At: at})
}

// buildObservables lists the game's observables in their fixed order: the
// business ones, granted by the game; each box's sensor observables,
// granted by their sensors; then the omniscient-only ones, without a
// grant. The sensors' readings are integer percents: v0.1's one sensor,
// host_metrics_basic, grants cpu and mem in percent.
func (g *Game) buildObservables() {
	g.monitoring.Open(func(seg int) bool { return g.market.Segments().Seg(seg).Active() })
	src := g.sources()
	b := obsBuilder{mon: &g.monitoring, sc: g.sc, fleet: &g.fleet, hw: &g.hardware, mk: &g.market, disk: &g.disk, src: src}
	mk, segs := src.market, g.market.Segments()
	b.add(mk, "customers", UnitCount, GrantGame, obsCustomers, 0, 0)
	for i := range segs.Len() {
		b.addSeg(i, mk, segs.Seg(i).ID()+".customers", UnitCount, GrantGame, obsSegCustomers, 0)
	}
	b.add(mk, "mrr", UnitMoney, GrantGame, obsMRR, 0, 0)
	b.add(src.books, "cash", UnitMoney, GrantGame, obsCash, 0, 0)
	b.add(src.books, "unbilled", UnitMoney, GrantGame, obsUnbilled, 0, 0)
	b.addBoxObservables()
	// journey.* exist for one segment with one journey only.
	if segs.Len() == 1 && segs.Seg(0).JourneyCount() == 1 {
		for _, o := range journeyObservables {
			b.add(src.flow, journeyPrefix+"."+o.suffix, o.unit, "", o.kind, 0, 0)
		}
	}
	for i := range segs.Len() {
		for _, o := range segmentObservables {
			b.add(mk, segs.Seg(i).ID()+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	b.addSegmentObservables()
	b.addHardwareObservables()
	// v0.5's: each journey that requires another, its requests blocked in
	// the last minute (MS v0.5 §9.1).
	for i := range segs.Len() {
		s := segs.Seg(i)
		for k := range s.JourneyCount() {
			j := s.Journey(k)
			if j.Requires() >= 0 {
				b.add(mk, s.ID()+"."+j.ID()+".blocked", UnitNumber, "", obsSegJourneyBlocked, i, k)
			}
		}
	}
	g.addWorkloadObservables(b, src.workloads)
	// v0.5's disk gauge, on each data-holding box, granted with its basic
	// host metrics (MS v0.5 §21.1).
	if len(g.fleet.SensorObservables()) > 0 {
		for i := range g.fleet.Count() {
			if g.disk.Observable(i) {
				b.add(src.disks, g.fleet.ID(i)+"."+DiskMetric, UnitPercent, g.fleet.SensorObservables()[0].Sensor, obsDisk, i, 0)
			}
		}
	}
}

// addBoxObservables adds each box's sensor observables, then its
// omniscient-only ones.
func (b obsBuilder) addBoxObservables() {
	src := b.src
	for i := range b.fleet.Count() {
		at := 0
		// Object storage has no CPU queue and no memory model: no <box>.cpu
		// and no <box>.mem (MS v0.5 §11.5, §21.1, D529); its internal
		// readings are kept, and at counts them.
		hasHostMetrics := b.fleet.Profile(i).CPU
		for _, s := range b.fleet.SensorObservables() {
			for _, name := range s.Observables {
				if hasHostMetrics {
					b.add(src.boxes, b.fleet.ID(i)+"."+name, UnitPercent, s.Sensor, obsSensor, i, at)
				}
				at++
			}
		}
	}
	for i := range b.fleet.Count() {
		for _, o := range boxObservables {
			b.add(src.boxFigure(o.kind), b.fleet.ID(i)+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
}

// addSegmentObservables adds v0.3's names, after every existing one
// (specification_added_observable_names), and the signals, business figures
// (specification_signal_observables).
func (b obsBuilder) addSegmentObservables() {
	src := b.src
	segs := b.mk.Segments()
	for i := range segs.Len() {
		b.addSeg(i, src.market, segs.Seg(i).ID()+".mrr", UnitMoney, GrantGame, obsSegMRR, 0)
	}
	for i := range segs.Len() {
		s := segs.Seg(i)
		if !s.Mix() {
			continue
		}
		for k := range s.JourneyCount() {
			prefix := s.ID() + "." + s.Journey(k).ID() + "."
			b.add(src.market, prefix+"apdex", UnitNumber, "", obsSegJourneyApdex, i, k)
			b.add(src.flow, prefix+"rate", UnitNumber, "", obsSegJourneyRate, i, k)
			b.add(src.market, prefix+"error_rate", UnitNumber, "", obsSegJourneyErrorRate, i, k)
		}
	}
	for i := range segs.Len() {
		for _, o := range memoryObservables {
			b.add(src.market, segs.Seg(i).ID()+"."+o.suffix, o.unit, "", o.kind, i, 0)
		}
	}
	b.add(src.market, "reputation", UnitNumber, "", obsReputation, 0, 0)
	for i := range segs.Len() {
		b.addSeg(i, src.market, segs.Seg(i).ID()+".tickets", UnitCount, GrantGame, obsSegTickets, 0)
	}
	b.add(src.market, observableSocial, UnitCount, GrantGame, obsSocial, 0, 0)
}

// addHardwareObservables adds, in a game with hardware, each hardware
// sensor's observables, in the sensor's order, on every target of their
// kind on the sites the sensor covers: the parts the scenario lists, the
// site boxes, the sites, each in its list's order. A part installed in
// play has none (spec D369).
func (b obsBuilder) addHardwareObservables() {
	r := b.hw
	src := b.src.hardware
	if !r.HasHardware() {
		return
	}
	for at := range r.Known().ObservableCount() {
		o := r.Known().Observable(at)
		var ids []string
		switch o.On {
		case registry.TargetPart:
			for i := range r.Parts().Fixed() {
				ids = append(ids, r.Parts().ID(i))
			}
		case registry.TargetBox:
			for i := range b.fleet.Count() {
				if r.Parts().SiteBox(i) {
					ids = append(ids, b.fleet.ID(i))
				}
			}
		case registry.TargetSite:
			for _, s := range b.sc.Hardware.Sites {
				ids = append(ids, s.ID)
			}
		}
		for _, id := range ids {
			idx := b.hardwareIndex(o.On, id)
			if slices.Contains(b.sc.Hardware.Sites[r.Power().TargetSite(o.On, idx)].Sensors, o.Grant) {
				b.add(src, id+"."+o.Name, UnitCount, o.Grant, obsHardware, idx, at)
			}
		}
	}
}

// hardwareIndex is the index of the part, box or site of that id.
func (b obsBuilder) hardwareIndex(on registry.TargetKind, id string) int {
	switch on {
	case registry.TargetPart:
		i, _ := b.hw.Parts().Index(id)
		return i
	case registry.TargetBox:
		i, _ := b.fleet.Index(id)
		return i
	}
	k, _ := b.hw.Power().SiteIndex(id)
	return k
}

// SegmentStatus is one segment as a view shows it (MS v0.3 §11.1 item 2).
type SegmentStatus struct {
	ID            string
	Customers     int64
	PricePerMonth money.Amount
	Active        bool // false: out of the player view until activated
	MRR           money.Amount
	// Anniversary is set for a segment billed on each customer's
	// anniversary, Yearly with a year's period, AnnualPrice its price.
	Anniversary, Yearly bool
	AnnualPrice         money.Amount
	// Since the start: Won every customer who joined, of which WonPush
	// from marketing pushes and WonOffer brought by offers; the losses by
	// cause.
	Won, WonPush, WonOffer, LostUnhappy, LostOther int64
	// Accounts are a contract segment's, every one that has been in the
	// game, in list order; nil for any other kind.
	Accounts []AccountStatus
	// The hidden figures, for the omniscient view: the remembered
	// satisfaction, the worst episode, the grievances, the customers not won.
	Remembered, Worst, Grievances, NotWon float64
}

// Segments lists the segments, in scenario order.
func (g *Game) Segments() []SegmentStatus {
	out := make([]SegmentStatus, g.market.Segments().Len())
	for i := range g.market.Segments().Len() {
		s := g.market.Segments().Seg(i)
		out[i] = SegmentStatus{
			ID: s.ID(), Customers: s.State().Customers, PricePerMonth: s.Spec().PricePerMonth, Active: s.Active(), MRR: s.MRR(),
			Won: s.State().Won, WonPush: s.WonPush(), WonOffer: s.WonOffer(), LostUnhappy: s.State().LostUnhappy, LostOther: s.State().LostOther,
			Remembered: s.State().Remembered, Worst: s.State().Worst, Grievances: s.State().Grievances, NotWon: s.State().NotWon,
		}
		if s.Groups() != nil {
			out[i].Anniversary, out[i].Yearly = true, s.Plan().Yearly
			if s.Plan().Yearly {
				out[i].AnnualPrice = s.Plan().Price
			}
		}
		if s.IsContract() {
			out[i].Accounts = g.market.Accounts().Statuses(i)
		}
	}
	return out
}

// OwnAction is the player's own restart or resize in progress on box i,
// else their rebuild, reinstall or the boot after it, and false when there
// is none: never a crash, a recovery or an out-of-memory restart, which
// are no one's.
func (g *Game) OwnAction(i int) (OwnAction, bool) { return g.hardware.Work().OwnAction(i) }

// BoxStatus is a box's whole state, for the omniscient view.
type BoxStatus struct {
	State      registry.BoxState
	Size       string // the size it runs at
	BilledSize string // the size it is billed at: the new one from a resize's start
	Own        bool   // the player's own restart or resize is in progress
	Pending    int64  // the tick of its pending completion, −1 when none
}

// BoxStatus is box i's whole state.
func (g *Game) BoxStatus(i int) BoxStatus {
	f := &g.fleet
	return BoxStatus{State: f.State(i), Size: f.Size(i), BilledSize: f.BilledSize(i), Own: f.Own(i), Pending: f.Pending(i)}
}
