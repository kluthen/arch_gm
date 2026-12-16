package sim

// @spec-link [[module_simulation]]
// @spec-link [[specification_segment_minute_pipeline]]
// @spec-link [[specification_offer_state]]
// @spec-link [[specification_contract_account_state]]
// @spec-link [[specification_marketing_push_state]]

import (
	"fmt"
	"time"

	"github.com/kluthen/arch_gm/internal/customers"
	"github.com/kluthen/arch_gm/internal/ledger"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
)

// market is the customers' side: segments, reputation, mentions, pushes,
// offers and renewals (specs/versions/v0.5.1/master-spec.md §7.1). It
// holds no pointer to the game: what it reads of the coordinator and the
// other subsystems is handed to it once, when the game is built (open),
// and the tick being processed is passed to each method that needs it. An
// effect that spans subsystems (the flow laid out again, an accepted
// offer's effects) is the coordinator's, in today's order.
type market struct {
	segments []segment
	// reputation is the company's reputation (MS v0.3 §7.4), kept in every
	// game; only bass segments read it.
	reputation *customers.Reputation
	// social is the company's mentions and its last spike, nil without a
	// delayed_signals segment.
	social *customers.Social
	// pushes are the running marketing pushes, in start order
	// (specification_marketing_push_state); pushNotices says the scenario
	// can start one, so customers_won gives its source.
	pushes      []push
	pushNotices bool
	// pushLost are the prospects not won of the pushes the objectives name
	// (specification_push_prospects_lost_count), in event order.
	pushLost []pushLost
	// offers are the offers that have opened, in opening order
	// (specification_offer_state); offerOpened says one opened in the tick
	// being processed, which is not state.
	offers      []offer
	offerOpened bool
	// renewals are the renewals decided in the tick being processed, which
	// the renewal objectives are judged on.
	renewals []decidedRenewal
	// nextContract is the tick the contract step is next due at, −1 for
	// none: derived from the accounts (planContract), never encoded.
	nextContract int64

	// Its ports, handed by the coordinator when the game is built, never
	// encoded: the scenario and the registries, read only; the clock, a
	// copy; the books, for the refunds and the contract invoices; the
	// notice outbox; the validator's reads, for the renewals drawn and the
	// customers pushes won; and the scenario's events, read only (the
	// offers' terms and ids, the pushes' parameters), handed once they are
	// built and never grown after.
	sc     *scenario.Scenario
	set    *registry.Set
	clock  clock
	books  *books.Books
	out    *noticeOutbox
	reads  *validatorReads
	events []event
}

// open hands the market its ports (the events excepted, built later) and
// reads from the scenario whether a push can start.
func (m *market) open(sc *scenario.Scenario, set *registry.Set, c clock, b *books.Books, out *noticeOutbox, reads *validatorReads) {
	m.sc, m.set, m.clock, m.books, m.out, m.reads = sc, set, c, b, out, reads
	m.pushNotices = hasPushes(sc)
}

// handEvents hands the market the scenario's events, once built.
func (m *market) handEvents(events []event) { m.events = events }

// beginTick forgets what the previous tick left that is not state: whether
// an offer opened, the renewals decided.
func (m *market) beginTick() {
	m.offerOpened = false
	m.renewals = m.renewals[:0]
}

// buildSegments builds the segments in scenario order, each with its trait
// models and its journeys, on the boxes boxIndex finds. A segment
// declared active: false starts with no customers: it has them once
// activated.
func (m *market) buildSegments(boxIndex func(id string) (int, bool)) error {
	if n := len(m.sc.Customers.Segments); n < 1 || n > scenario.MaxSegments {
		return fmt.Errorf("sim: %d segments: this engine plays 1 to %d", n, scenario.MaxSegments)
	}
	for _, sg := range m.sc.Customers.Segments {
		kind, err := m.set.SegmentKinds.Lookup(sg.Kind)
		if err != nil {
			return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
		}
		seg := segment{spec: kind.Impl.Segment(sg.Params), active: sg.Active}
		var models customers.Models
		var journeys []registry.Journey
		var anniversary bool
		var renewal customers.Renewal
		accounts, isContract := kind.Impl.(registry.AccountKind)
		if isContract {
			// Accounts leave only at renewal and join only through offers.
			models.Churn, models.Acquisition = customers.NoChurn{}, customers.NoAcquisition{}
		}
		for _, tr := range sg.Traits {
			e, err := m.set.TraitModel(sg.Kind, tr.Trait, tr.Model)
			if err != nil {
				return fmt.Errorf("sim: segment %s: %w", sg.ID, err)
			}
			switch impl := e.Impl.(type) {
			case registry.ActivityModel:
				models.Activity = impl.Activity(tr.Params)
			case registry.JourneyModel:
				journeys = impl.Journeys(tr.Params)
				seg.mix = tr.Model == modelJourneyMix
			case registry.SatisfactionModel:
				models.Satisfaction, seg.adequacy = impl.Satisfaction(tr.Params)
			case registry.ChurnModel:
				models.Churn = impl.Churn(tr.Params)
			case registry.AcquisitionModel:
				models.Acquisition = impl.Acquisition(tr.Params)
			case registry.AnniversaryModel:
				seg.plan, anniversary = impl.Anniversary(tr.Params, seg.spec.PricePerMonth), true
			case registry.BillingModel:
				// the monthly calendar is the ledger's
			case registry.DelayedSignalsModel:
				seg.signals = customers.NewSignals(impl.DelayedSignals(tr.Params))
				if m.social == nil {
					m.social = customers.NewSocial()
				}
			case registry.RenewalModel:
				renewal = impl.Renewal(tr.Params)
			case registry.SignalsModel:
				// none raises nothing
			default:
				return fmt.Errorf("sim: segment %s: trait model %q implements no trait interface", sg.ID, tr.Model)
			}
		}
		if models.Activity == nil || models.Satisfaction == nil || models.Churn == nil || models.Acquisition == nil || journeys == nil ||
			isContract != (renewal != nil) {
			return fmt.Errorf("sim: segment %s: a trait without a model", sg.ID)
		}
		if err := m.buildJourneys(&seg, sg.ID, journeys, boxIndex); err != nil {
			return err
		}
		initial := seg.spec.InitialCustomers
		if !seg.active {
			initial = 0
		}
		seg.Segment = customers.New(sg.ID, initial, seg.spec.UTCOffset, models)
		seg.activeAtStart = seg.active
		if anniversary {
			seg.groups = ledger.NewGroups(seg.plan.Yearly, m.sc.Start, initial)
		}
		if isContract {
			m.buildContract(&seg, sg.ID, accounts, sg.Params, renewal)
			seg.figures()
			seg.contract.startCustomers, seg.contract.startMRR = seg.Customers, seg.contract.mrr
		}
		m.segments = append(m.segments, seg)
	}
	return nil
}

// anniversaryBills settles, at instant at, each anniversary segment's
// customers due that day and its sign-ups: their bills, in scenario order.
func (m *market) anniversaryBills(at time.Time) []ledger.AnniversaryBill {
	var anniversary []ledger.AnniversaryBill
	for i := range m.segments {
		s := &m.segments[i]
		if s.groups == nil {
			continue
		}
		if n := s.groups.Settle(at); n > 0 {
			anniversary = append(anniversary, ledger.AnniversaryBill{ID: s.ID, Customers: n, Price: s.plan.Price, Yearly: s.plan.Yearly})
		}
	}
	return anniversary
}

// monthlyBills is what each segment billed on the 1st pays: every active
// segment but the anniversary ones.
func (m *market) monthlyBills() []ledger.SegmentBill {
	bills := make([]ledger.SegmentBill, 0, len(m.segments))
	for i := range m.segments {
		s := &m.segments[i]
		if s.groups == nil && s.contract == nil && s.active {
			bills = append(bills, ledger.SegmentBill{ID: s.ID, Customers: s.Customers, PricePerMonth: s.spec.PricePerMonth})
		}
	}
	return bills
}

// encodeSegments writes section 4: each segment's figures, in scenario
// order.
func (m *market) encodeSegments(e *encoder) {
	for i := range m.segments {
		s := &m.segments[i]
		e.Int(s.Customers)
		e.Float(s.Satisfaction)
		e.Float(s.BaseChurnAcc)
		e.Float(s.DissatisfactionChurnAcc)
		e.Float(s.AcquisitionAcc)
		e.Float(s.NotWon)
		e.Int(s.Won)
		e.Int(s.LostUnhappy)
		e.Int(s.LostOther)
		e.Float(s.badMinutes)
	}
}

// decodeSegments reads section 4.
func (m *market) decodeSegments(d *decoder) {
	for i := range m.segments {
		s := &m.segments[i]
		s.Customers = d.Int()
		s.Satisfaction = d.Float()
		s.BaseChurnAcc = d.Float()
		s.DissatisfactionChurnAcc = d.Float()
		s.AcquisitionAcc = d.Float()
		s.NotWon = d.Float()
		s.Won = d.Int()
		s.LostUnhappy = d.Int()
		s.LostOther = d.Int()
		s.badMinutes = d.Float()
	}
}

// encodeMinute writes the segments' part of section 5: per segment in
// scenario order, each of its journeys' E, XE and ErrE in file order, then
// its Asum.
func (m *market) encodeMinute(e *encoder) {
	for i := range m.segments {
		s := &m.segments[i]
		for k := range s.journeys {
			j := &s.journeys[k]
			e.Float(j.e)
			e.Float(j.xe)
			e.Float(j.errE)
		}
		e.Float(s.asum)
	}
}

// decodeMinute reads the segments' part of section 5.
func (m *market) decodeMinute(d *decoder) {
	for i := range m.segments {
		s := &m.segments[i]
		for k := range s.journeys {
			j := &s.journeys[k]
			j.e = d.Float()
			j.xe = d.Float()
			j.errE = d.Float()
		}
		s.asum = d.Float()
	}
}
