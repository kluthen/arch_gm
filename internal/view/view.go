// Package view projects a game onto what a client may see (MS §13.1,
// §13.2): the player view, which every client gets by default, and the
// omniscient view, which authors ask for. It builds the state document from
// the game's reads and the scenario alone, and changes nothing. Whether a
// caller may have the omniscient view is decided above this package.
package view

// @spec-link [[module_view]]
// @spec-link [[entity_state_document]]
// @spec-link [[rule_two_views]]
// @spec-link [[req_player_view]]
// @spec-link [[req_visibility_and_availability]]
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_state_carries_scenario_text]]
// @spec-link [[rule_segment_utc_offset_visible]]

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// API is the state document's version.
const API = 1

// View is a projection of the game state.
type View uint8

// The two views.
const (
	Player View = iota
	Omniscient
)

var viewNames = map[View]string{Player: "player", Omniscient: "omniscient"}

func (v View) String() string {
	if n, ok := viewNames[v]; ok {
		return n
	}
	return fmt.Sprintf("View(%d)", int(v))
}

// Parse reads a view's name: player or omniscient, and an empty name is the
// player view.
func Parse(name string) (View, error) {
	switch name {
	case "", "player":
		return Player, nil
	case "omniscient":
		return Omniscient, nil
	}
	return Player, fmt.Errorf("view: unknown view %q: player or omniscient", name)
}

// Document is the state document (entity_state_document). Its fields are
// in the JSON's key order.
type Document struct {
	API    int    `json:"api"`
	View   string `json:"view"`
	Tick   int64  `json:"tick"`
	Time   string `json:"time"`
	Start  string `json:"start"`
	End    string `json:"end"`
	Status string `json:"status"`
	// Until is the run-until bound in force, null when none: a live
	// game's, which the live driver sets.
	Until *string `json:"until"`
	// HeldBy are the ids of the alert rules holding the speed at x1, in
	// the order the rules were set: the rules whose alert is firing and
	// unacknowledged. The live driver also leaves out those released by
	// an acknowledgement or a deletion it accepted for the tick the game
	// is at.
	HeldBy     []string        `json:"held_by"`
	Scenario   ScenarioInfo    `json:"scenario"`
	Objectives []Objective     `json:"objectives"`
	Boxes      []Box           `json:"boxes"`
	Lines      []Line          `json:"lines"`
	Segments   []Segment       `json:"segments"`
	Catalogue  Catalogue       `json:"catalogue"`
	Customers  int64           `json:"customers"`
	MRR        string          `json:"mrr"`
	Cash       string          `json:"cash"`
	Unbilled   string          `json:"unbilled"`
	Costs      Costs           `json:"costs"`
	Alerts     []Alert         `json:"alerts"`
	Result     *Result         `json:"result"`
	Omniscient *OmniscientPart `json:"omniscient,omitempty"`
}

// ScenarioInfo is what the document tells of the scenario. The briefing
// describes the company.
type ScenarioInfo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Briefing string `json:"briefing"`
	Currency string `json:"currency"`
}

// Objective is one objective and its status.
type Objective struct {
	Index  int            `json:"index"`
	Kind   string         `json:"kind"`
	Params map[string]any `json:"params"`
	Status string         `json:"status"`
}

// Size is a size object.
type Size struct {
	ID            string `json:"id"`
	VCPU          int64  `json:"vcpu"`
	RAMMB         int64  `json:"ram_mb"`
	DiskGB        int64  `json:"disk_gb"`
	PricePerMonth string `json:"price_per_month"`
}

// SizeOf is a catalogue size as a size object.
func SizeOf(z scenario.Size) Size {
	return Size{ID: z.ID, VCPU: z.VCPU, RAMMB: z.RAMMB, DiskGB: z.DiskGB, PricePerMonth: z.PricePerMonth.Display()}
}

// Box is one box as the player sees it.
type Box struct {
	ID      string            `json:"id"`
	Kind    string            `json:"kind"`
	Label   string            `json:"label"`
	Size    Size              `json:"size"`
	Action  *BoxAction        `json:"action"`
	Metrics map[string]*int64 `json:"metrics"`
}

// BoxAction is the player's own action in progress on a box: its kind,
// the new size for a resize, the instant the box is due up, and the ticks
// it started and completes at. StartedTick is read from the action log,
// which the session holds and sets (session.State).
type BoxAction struct {
	Kind        string `json:"kind"`
	Size        *Size  `json:"size,omitempty"` // for a resize: the new size
	UpAt        string `json:"up_at"`
	StartedTick int64  `json:"started_tick"`
	DoneTick    int64  `json:"done_tick"`
}

// Line is a line of the map.
type Line struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Segment is one customer segment as the player sees it. UTCOffset is its
// customers' fixed UTC offset, "+01:00", as the scenario writes it: a
// client shows times in the segments' local time from it.
type Segment struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	PricePerMonth string `json:"price_per_month"`
	UTCOffset     string `json:"utc_offset"`
	Customers     int64  `json:"customers"`
}

// Catalogue is what can be bought.
type Catalogue struct {
	Sizes []Size `json:"sizes"`
}

// Costs is what the service costs each month (rule_player_view_costs_block):
// what the scenario fixes of the company's economy, scenario constants
// and not observables (MS §9.3, §13.2), then what view computes from the
// state: each box's monthly hosting price at its size (the new size from
// the start of the player's own resize), the monthly totals, and the
// hosting not yet billed this month.
type Costs struct {
	RecurringExpenses []Expense `json:"recurring_expenses"`
	Overdraft         string    `json:"overdraft"`
	Boxes             []BoxCost `json:"boxes"`
	HostingPerMonth   string    `json:"hosting_per_month"`
	ExpensesPerMonth  string    `json:"expenses_per_month"`
	TotalPerMonth     string    `json:"total_per_month"`
	Unbilled          string    `json:"unbilled"`
}

// BoxCost is a box's monthly hosting price.
type BoxCost struct {
	ID            string `json:"id"`
	PricePerMonth string `json:"price_per_month"`
}

// Expense is a recurring monthly expense line.
type Expense struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Amount string `json:"amount"`
}

// Alert is one of the player's alert rules and its alert's state.
type Alert struct {
	Rule      string `json:"rule"`
	Condition string `json:"condition"`
	State     string `json:"state"`
}

// Result is the player's end-of-game result.
type Result struct {
	Outcome       string            `json:"outcome"`
	Reason        string            `json:"reason"`
	Failures      []string          `json:"failures"`
	End           string            `json:"end"`
	Cash          string            `json:"cash"`
	LowestBalance string            `json:"lowest_balance"`
	Unbilled      string            `json:"unbilled"`
	Objectives    []ObjectiveResult `json:"objectives"`
	Segments      []SegmentResult   `json:"segments"`
	// MRR is the monthly recurring revenue at the end, in total: the sum of
	// the segments' mrr_end.
	MRR string `json:"mrr"`
}

// ObjectiveResult is an objective's status at the end.
type ObjectiveResult struct {
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// SegmentResult is a segment's part of the player result.
type SegmentResult struct {
	ID             string  `json:"id"`
	CustomersStart int64   `json:"customers_start"`
	CustomersEnd   int64   `json:"customers_end"`
	Won            int64   `json:"won"`
	LostUnhappy    int64   `json:"lost_unhappy"`
	LostOther      int64   `json:"lost_other"`
	NotWon         float64 `json:"not_won"`
	MRRStart       string  `json:"mrr_start"`
	MRREnd         string  `json:"mrr_end"`
}

// OmniscientPart is what the omniscient view adds.
type OmniscientPart struct {
	Seed        int64               `json:"seed"`
	GMNotes     string              `json:"gm_notes"`
	Boxes       []BoxStatus         `json:"boxes"`
	Events      []Event             `json:"events"`
	Observables map[string]*float64 `json:"observables"`
	Result      *OmniscientResult   `json:"result"`
}

// BoxStatus is a box's whole state.
type BoxStatus struct {
	ID          string `json:"id"`
	State       string `json:"state"`
	Size        string `json:"size"`
	BilledSize  string `json:"billed_size"`
	OwnAction   bool   `json:"own_action"`
	PendingTick *int64 `json:"pending_tick"`
}

// Event is a scenario event, its drawn tick and its outcome.
type Event struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"`
	Target  string `json:"target"`
	Expect  string `json:"expect"`
	Tick    int64  `json:"tick"`
	Time    string `json:"time"`
	Outcome string `json:"outcome"`
}

// OmniscientResult is what the omniscient result adds.
type OmniscientResult struct {
	Segments []OmniscientSegment `json:"segments"`
}

// OmniscientSegment is a segment's part of the omniscient result.
type OmniscientSegment struct {
	ID                        string  `json:"id"`
	Satisfaction              float64 `json:"satisfaction"`
	BadServiceCustomerMinutes float64 `json:"bad_service_customer_minutes"`
}

const instantLayout = "2006-01-02T15:04:05Z"

func instant(t time.Time) string { return t.UTC().Format(instantLayout) }

// tickInstant is the start of tick t of the scenario's game.
func tickInstant(sc *scenario.Scenario, t int64) string {
	return instant(sc.Start.Add(time.Duration(t) * time.Second))
}

// State builds the state document of game g, played from scenario sc, in
// view v. It changes nothing.
func State(g *sim.Game, sc *scenario.Scenario, v View) Document {
	sizes := make(map[string]scenario.Size, len(sc.Catalogue.Sizes)) // lookup only
	for _, z := range sc.Catalogue.Sizes {
		sizes[z.ID] = z
	}
	d := Document{
		API:    API,
		View:   v.String(),
		Tick:   g.Tick(),
		Time:   instant(g.Now()),
		Start:  instant(sc.Start),
		End:    instant(sc.End),
		Status: "running",
		HeldBy: []string{},
		Scenario: ScenarioInfo{
			ID: sc.ID, Title: sc.Title, Briefing: sc.Briefing, Currency: sc.Currency,
		},
		Objectives: []Objective{},
		Boxes:      []Box{},
		Lines:      []Line{},
		Segments:   []Segment{},
		Catalogue:  Catalogue{Sizes: []Size{}},
		Customers:  readInt(g, "customers"),
		MRR:        readMoney(g, "mrr"),
		Cash:       readMoney(g, "cash"),
		Unbilled:   readMoney(g, "unbilled"),
		Costs:      Costs{RecurringExpenses: []Expense{}, Overdraft: sc.Economy.Overdraft.Display(), Boxes: []BoxCost{}},
		Alerts:     []Alert{},
	}
	if g.Ended() {
		d.Status = "ended"
	}
	for _, o := range g.Objectives() {
		d.Objectives = append(d.Objectives, Objective{
			Index: o.Index, Kind: o.Kind, Params: params(sc.Objectives[o.Index].Params), Status: o.Status.String(),
		})
	}
	sensors := g.SensorObservables()
	var hosting, expenses money.Amount
	for i, b := range sc.Architecture.Boxes {
		box := Box{ID: b.ID, Kind: b.Kind, Label: b.Label, Size: SizeOf(sizes[g.BoxSize(i)]), Metrics: map[string]*int64{}}
		price := sizes[g.BoxSize(i)].PricePerMonth
		if a, ok := g.OwnAction(i); ok {
			box.Action = &BoxAction{Kind: a.Kind, UpAt: tickInstant(sc, a.UpAt), DoneTick: a.UpAt}
			if a.Size != "" {
				z := SizeOf(sizes[a.Size])
				box.Action.Size = &z
				price = sizes[a.Size].PricePerMonth
			}
		}
		hosting += price
		d.Costs.Boxes = append(d.Costs.Boxes, BoxCost{ID: b.ID, PricePerMonth: price.Display()})
		for _, s := range sensors {
			for _, name := range s.Observables {
				box.Metrics[name] = nil
				if k, ok := g.Lookup(b.ID + "." + name); ok {
					if val := g.Value(k); val.Data {
						n := val.Int
						box.Metrics[name] = &n
					}
				}
			}
		}
		d.Boxes = append(d.Boxes, box)
	}
	for _, l := range sc.Architecture.Lines {
		d.Lines = append(d.Lines, Line{From: l.From, To: l.To})
	}
	for i, s := range g.Segments() {
		if v == Player && !s.Active {
			continue // out of the player view until activated
		}
		spec := sc.Customers.Segments[i]
		d.Segments = append(d.Segments, Segment{
			ID: s.ID, Label: spec.Label, PricePerMonth: s.PricePerMonth.Display(),
			UTCOffset: registry.FormatUTCOffset(spec.Params["utc_offset"].UTCOffset), Customers: s.Customers,
		})
	}
	for _, z := range sc.Catalogue.Sizes {
		d.Catalogue.Sizes = append(d.Catalogue.Sizes, SizeOf(z))
	}
	for _, e := range sc.Economy.RecurringExpenses {
		d.Costs.RecurringExpenses = append(d.Costs.RecurringExpenses, Expense{ID: e.ID, Label: e.Label, Amount: e.Amount.Display()})
		expenses += e.Amount
	}
	d.Costs.HostingPerMonth, d.Costs.ExpensesPerMonth = hosting.Display(), expenses.Display()
	d.Costs.TotalPerMonth, d.Costs.Unbilled = (hosting + expenses).Display(), d.Unbilled
	for _, a := range g.Alerts() {
		d.Alerts = append(d.Alerts, Alert{Rule: a.Rule, Condition: a.Condition, State: a.State.String()})
		if a.State == sim.AlertFiring {
			d.HeldBy = append(d.HeldBy, a.Rule)
		}
	}
	r, ended := g.Result()
	if ended {
		d.Result = playerResult(r)
	}
	if v == Omniscient {
		d.Omniscient = omniscient(g, sc, r, ended)
	}
	return d
}

// readInt reads an observable that always has data, as a count.
func readInt(g *sim.Game, name string) int64 {
	i, ok := g.Lookup(name)
	if !ok {
		panic("view: the game has no observable " + name)
	}
	return g.Value(i).Int
}

// readMoney reads a money observable that always has data.
func readMoney(g *sim.Game, name string) string {
	return money.Amount(readInt(g, name)).Display()
}

func playerResult(r sim.Result) *Result {
	out := &Result{
		Outcome: r.Outcome, Reason: r.Reason, Failures: []string{}, End: instant(r.End),
		Cash: r.Cash.Display(), LowestBalance: r.LowestBalance.Display(), Unbilled: r.Unbilled.Display(),
		Objectives: []ObjectiveResult{}, Segments: []SegmentResult{},
	}
	for _, f := range r.Failures {
		out.Failures = append(out.Failures, f.String())
	}
	for _, o := range r.Objectives {
		out.Objectives = append(out.Objectives, ObjectiveResult{Index: o.Index, Kind: o.Kind, Status: o.Status.String()})
	}
	var mrr money.Amount
	for _, s := range r.Segments {
		out.Segments = append(out.Segments, SegmentResult{
			ID: s.ID, CustomersStart: s.CustomersStart, CustomersEnd: s.CustomersEnd,
			Won: s.Won, LostUnhappy: s.LostUnhappy, LostOther: s.LostOther, NotWon: s.NotWon,
			MRRStart: s.MRRStart.Display(), MRREnd: s.MRREnd.Display(),
		})
		mrr += s.MRREnd
	}
	out.MRR = mrr.Display()
	return out
}

func omniscient(g *sim.Game, sc *scenario.Scenario, r sim.Result, ended bool) *OmniscientPart {
	o := &OmniscientPart{
		Seed: sc.Seed, GMNotes: sc.GMNotes, Boxes: []BoxStatus{}, Events: []Event{}, Observables: map[string]*float64{},
	}
	for i, id := range g.Boxes() {
		s := g.BoxStatus(i)
		b := BoxStatus{ID: id, State: s.State.String(), Size: s.Size, BilledSize: s.BilledSize, OwnAction: s.Own}
		if s.Pending >= 0 {
			p := s.Pending
			b.PendingTick = &p
		}
		o.Boxes = append(o.Boxes, b)
	}
	for i, e := range g.Events() {
		o.Events = append(o.Events, Event{
			ID: e.ID, Kind: e.Kind, Target: e.Target, Expect: sc.Events[i].Expect,
			Tick: e.Tick, Time: tickInstant(sc, e.Tick), Outcome: e.Outcome.String(),
		})
	}
	for i, info := range g.Observables() {
		if info.Grant != "" {
			continue
		}
		o.Observables[info.Name] = nil
		if val := g.Value(i); val.Data {
			f := val.Float
			if info.Unit != sim.UnitNumber {
				f = float64(val.Int)
			}
			o.Observables[info.Name] = &f
		}
	}
	if ended {
		o.Result = &OmniscientResult{Segments: []OmniscientSegment{}}
		for _, s := range r.Omniscient.Segments {
			o.Result.Segments = append(o.Result.Segments, OmniscientSegment{
				ID: s.ID, Satisfaction: s.Satisfaction, BadServiceCustomerMinutes: s.BadServiceCustomerMinutes,
			})
		}
	}
	return o
}

// params writes a checked parameter block as the scenario's canonical JSON
// writes it: integers as numbers; decimals, money, durations, instants,
// identifiers, enums and UTC offsets as strings; lists as arrays.
func params(b registry.Block) map[string]any {
	out := make(map[string]any, len(b))
	for name, v := range b { // building a map: the order is the encoder's (byte order)
		out[name] = paramValue(v)
	}
	return out
}

func paramValue(v registry.Value) any {
	switch v.Type {
	case registry.Integer:
		return v.Int
	case registry.Decimal:
		return strconv.FormatFloat(v.Decimal, 'f', -1, 64)
	case registry.Money:
		return exactMoney(v.Money)
	case registry.Duration:
		return duration(v.Duration)
	case registry.Instant:
		return instant(v.Instant)
	case registry.Identifier, registry.Enum, registry.Text:
		return v.Text
	case registry.UTCOffset:
		return registry.FormatUTCOffset(v.UTCOffset)
	case registry.Period:
		return map[string]any{"from": instant(v.Period.From), "to": instant(v.Period.To)}
	case registry.List:
		if v.Blocks != nil {
			items := make([]any, len(v.Blocks))
			for i, b := range v.Blocks {
				items[i] = params(b)
			}
			return items
		}
		items := make([]any, len(v.Items))
		for i, item := range v.Items {
			items[i] = paramValue(item)
		}
		return items
	}
	panic(fmt.Sprintf("view: a parameter of type %v", v.Type))
}

// exactMoney writes an amount exactly, with at least two decimals and no
// trailing zero beyond them: 49.00, 0.0125, -3.50.
func exactMoney(a money.Amount) string {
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

// duration writes a duration as its d, h, m, s and ms parts, largest first,
// zero parts left out: 1m30s, 1d2h, 250ms; 0s for zero.
func duration(d time.Duration) string {
	if d == 0 {
		return "0s"
	}
	var b strings.Builder
	for _, u := range []struct {
		name string
		size time.Duration
	}{{"d", 24 * time.Hour}, {"h", time.Hour}, {"m", time.Minute}, {"s", time.Second}, {"ms", time.Millisecond}} {
		if n := d / u.size; n > 0 {
			fmt.Fprintf(&b, "%d%s", n, u.name)
			d -= n * u.size
		}
	}
	return b.String()
}
