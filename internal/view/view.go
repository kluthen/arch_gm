// Package view projects a game onto what a client may see (MS §13.1,
// §13.2): the player view, which every client gets by default, and the
// omniscient view, which authors ask for. It builds the state document from
// the game's reads and the scenario alone, and changes nothing. Whether a
// caller may have the omniscient view is decided above this package.
package view

// @spec-link [[specification_v04_view_documents]]
// @spec-link [[module_view]]
// @spec-link [[entity_state_document]]
// @spec-link [[rule_two_views]]
// @spec-link [[req_player_view]]
// @spec-link [[req_visibility_and_availability]]
// @spec-link [[rule_end_of_game_result]]
// @spec-link [[rule_state_carries_scenario_text]]
// @spec-link [[rule_segment_utc_offset_visible]]
// @spec-link [[specification_v03_view_documents]]
// @spec-link [[rule_objective_on_or_during]]
// @spec-link [[rule_cash_timing_in_view]]
// @spec-link [[rule_player_view_costs_block]]
// @spec-link [[rule_hardware_work_shown_on_box]]
// @spec-link [[rule_segment_customers_at_start_shown]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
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
	// v0.3's (MS v0.3 §11.1): every offer that has opened, the open
	// invoices and the cash movements of the next 30 days; always present,
	// empty when there are none.
	Offers      []Offer     `json:"offers"`
	Receivables Receivables `json:"receivables"`
	Upcoming    []Upcoming  `json:"upcoming"`
	// v0.4's (specification_v04_view_documents), only with a hardware
	// block: the sites, the player's place, each site's asset inventory,
	// the shop, the suppliers and every repair ticket.
	Sites     []Site       `json:"sites,omitempty"`
	Player    *PlayerPlace `json:"player,omitempty"`
	Inventory []Inventory  `json:"inventory,omitempty"`
	Shop      *Shop        `json:"shop,omitempty"`
	Suppliers *[]Supplier  `json:"suppliers,omitempty"`
	Tickets   *[]Ticket    `json:"tickets,omitempty"`
	// v0.5's (specification_v05_view_documents): every lane, its source,
	// name and route and no number; the third parties, when the map has
	// any.
	Lanes        []Lane       `json:"lanes,omitempty"`
	ThirdParties []ThirdParty `json:"third_parties,omitempty"`
	// v0.5's backups (specification_v05_durability_view), only in a game
	// with the durability section.
	Durability *Durability `json:"durability,omitempty"`
}

// ScenarioInfo is what the document tells of the scenario. The briefing
// describes the company.
type ScenarioInfo struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Briefing string `json:"briefing"`
	Currency string `json:"currency"`
}

// Objective is one objective and its status, then its mode (spec D243):
// exactly one of On, During and Judged.
type Objective struct {
	Index  int            `json:"index"`
	Kind   string         `json:"kind"`
	Params map[string]any `json:"params"`
	Status string         `json:"status"`
	Mode
	Count
	Names
}

// Mode is how an objective is judged, its kind's default filled in and a
// mode written in the file shown as written: on an instant, during a
// period, or, for a kind taking neither, judged over the whole game, at
// its account's renewal or over its push. Over is the push's start and
// end, with judged push, once the push is announced.
type Mode struct {
	On     string  `json:"on,omitempty"`
	During *Period `json:"during,omitempty"`
	Judged string  `json:"judged,omitempty"`
	Over   *Period `json:"over,omitempty"`
}

// Count is what a customer-count objective counts against: Of, its
// segment's customers at the start (every segment's, without a segment),
// and Floor, whether its at_least is at most Of. Neither for another kind.
type Count struct {
	Of    *int64 `json:"of,omitempty"`
	Floor *bool  `json:"floor,omitempty"`
}

// Names name what an objective judges without its id (MS §12.3 item 20):
// Segment, a push objective's push's target segment; AccountLabel, an
// account_renews objective's account's label from the scenario, the
// account held or not yet. Neither for another kind.
type Names struct {
	Segment      string `json:"segment,omitempty"`
	AccountLabel string `json:"account_label,omitempty"`
}

// The objective kinds Names are given for, and the effect adding an
// account.
const (
	kindPushProspectsLost = "push_prospects_lost_at_most"
	kindAccountRenews     = "account_renews"
	effectAddAccount      = "add_account"
)

// namesOf is an objective's Names, from its scenario: a push by its event's
// target, an account by its label in its segment's file accounts or in an
// offer's add_account on that segment.
func namesOf(kind string, p registry.Block, sc *scenario.Scenario) Names {
	switch kind {
	case kindPushProspectsLost:
		for _, e := range sc.Events {
			if e.ID == p["push"].Text {
				return Names{Segment: e.Target}
			}
		}
	case kindAccountRenews:
		return Names{AccountLabel: accountLabel(sc, p["segment"].Text, p["account"].Text)}
	}
	return Names{}
}

// accountLabel is account id's label in segment, from the scenario's file
// accounts, else from the first offer's add_account adding it; empty when
// the scenario has none.
func accountLabel(sc *scenario.Scenario, segment, id string) string {
	for _, s := range sc.Customers.Segments {
		if s.ID != segment {
			continue
		}
		for _, a := range s.Params["accounts"].Blocks {
			if a["id"].Text == id {
				return a["label"].Text
			}
		}
	}
	label := ""
	sc.OfferEffects(func(_, _ int, ev registry.EffectValue) {
		a := ev.Params["account"].Record
		if label == "" && ev.Kind == effectAddAccount && ev.Params["segment"].Text == segment && a["id"].Text == id {
			label = a["label"].Text
		}
	})
	return label
}

// kindCustomerCount is the objective kind a Count is given for.
const kindCustomerCount = "customer_count"

// countOf is an objective's Count, from its scenario's start.
func countOf(kind string, p registry.Block, sc *scenario.Scenario) Count {
	if kind != kindCustomerCount {
		return Count{}
	}
	of := sc.StartingCustomers(p["segment"].Text)
	floor := p["at_least"].Int <= of
	return Count{Of: &of, Floor: &floor}
}

// Period is a span of game time, from its from to its to.
type Period struct {
	From string `json:"from"`
	To   string `json:"to"`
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
	// v0.5's: on a box with a disk gauge (disk among its metrics), its
	// disk's capacity in GB; on a box holding data, each data by name,
	// never its size.
	CapacityGB *int64    `json:"capacity_gb,omitempty"`
	Data       []BoxData `json:"data,omitempty"`
	// Encrypted marks a box ransomware has encrypted, from the tick the
	// ransom note is given until an image restore or a reinstall clears
	// it (MS v0.5 §21.1).
	Encrypted bool `json:"encrypted,omitempty"`
}

// BoxData is a data a box holds, by name (MS v0.5 §21.1): its id and the
// name policies and observables give it, data.<id>, and its label, the id
// when the scenario gives none (D513).
type BoxData struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Label string `json:"label"`
	// Targets are the data's tier, when the scenario gives one.
	Targets *Targets `json:"targets,omitempty"`
}

// BoxAction is the action in progress the view shows on a box
// (sim.Game.ShownAction): the player's own, or on a site box their
// rebuild or reinstall or a boot; its kind, the new size for a resize, the
// instant the box is due up, and the ticks it started and completes at.
// StartedTick is a boot's own; for the player's own action it is read from
// the action log, which the session holds and sets (session.State).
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
//
// v0.3 adds (MS v0.3 §11.1 item 2) its kind, whether it is active, its
// MRR, an anniversary segment's billing period and a yearly one's annual
// price, the counts since the start under the result's names (won the
// total), and a contract segment's accounts: every account that has been
// in the game, a lost one kept to the end.
type Segment struct {
	ID             string     `json:"id"`
	Label          string     `json:"label"`
	PricePerMonth  string     `json:"price_per_month"`
	UTCOffset      string     `json:"utc_offset"`
	Customers      int64      `json:"customers"`
	Kind           string     `json:"kind"`
	Active         bool       `json:"active"`
	MRR            string     `json:"mrr"`
	BillingPeriod  string     `json:"billing_period,omitempty"`
	AnnualPrice    string     `json:"annual_price,omitempty"`
	Won            int64      `json:"won"`
	WonAcquisition int64      `json:"won_acquisition"`
	WonPush        int64      `json:"won_push"`
	WonOffer       int64      `json:"won_offer"`
	LostUnhappy    int64      `json:"lost_unhappy"`
	LostOther      int64      `json:"lost_other"`
	Accounts       *[]Account `json:"accounts,omitempty"`
	// v0.4's (MS §12.3 item 19): its customers at the start, its accounts
	// for a contract segment, none for one an offer activated.
	CustomersStart int64 `json:"customers_start"`
}

// Account is a contract account as the player sees it: an active one with
// its renewal and its outlook (absent before its renewal_upcoming of the
// current term), a lost one with the instant it was lost and its cause.
type Account struct {
	ID               string `json:"id"`
	Label            string `json:"label"`
	Users            int64  `json:"users"`
	ContractValue    string `json:"contract_value"`
	TermMonths       int64  `json:"term_months"`
	TermStart        string `json:"term_start"`
	Renewal          string `json:"renewal,omitempty"`
	Invoicing        string `json:"invoicing"`
	PaymentTermsDays int64  `json:"payment_terms_days"`
	Outlook          string `json:"outlook,omitempty"`
	Status           string `json:"status"`
	LostAt           string `json:"lost_at,omitempty"`
	Cause            string `json:"cause,omitempty"`
}

// Offer is an offer that has opened, open or answered (MS v0.3 §11.1 item
// 3): answered is absent while it is open, requirements when it has none.
type Offer struct {
	ID           string   `json:"id"`
	Category     string   `json:"category"`
	Title        string   `json:"title"`
	Offer        string   `json:"offer"`
	Requirements string   `json:"requirements,omitempty"`
	Opened       string   `json:"opened"`
	Deadline     string   `json:"deadline"`
	Status       string   `json:"status"`
	Answered     string   `json:"answered,omitempty"`
	Effects      []Effect `json:"effects"`
}

// Effect is one of an offer's effects: its kind, its fields as the
// scenario gives them, and the server's sentence describing it.
type Effect struct {
	Kind   string
	Fields map[string]any
	Text   string
}

// MarshalJSON writes the effect as one object: kind, its fields in byte
// order, then text.
func (e Effect) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(`{"kind":`)
	if err := writeJSON(&b, e.Kind); err != nil {
		return nil, err
	}
	for _, name := range slices.Sorted(maps.Keys(e.Fields)) {
		b.WriteByte(',')
		if err := writeJSON(&b, name); err != nil {
			return nil, err
		}
		b.WriteByte(':')
		if err := writeJSON(&b, e.Fields[name]); err != nil {
			return nil, err
		}
	}
	b.WriteString(`,"text":`)
	if err := writeJSON(&b, e.Text); err != nil {
		return nil, err
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// writeJSON writes v as JSON, without escaping HTML.
func writeJSON(b *bytes.Buffer, v any) error {
	var vb bytes.Buffer
	enc := json.NewEncoder(&vb)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return err
	}
	b.Write(bytes.TrimSuffix(vb.Bytes(), []byte("\n")))
	return nil
}

// Receivables are the open invoices and their total.
type Receivables struct {
	Total    string    `json:"total"`
	Invoices []Invoice `json:"invoices"`
}

// Invoice is an open invoice.
type Invoice struct {
	Segment string `json:"segment"`
	Account string `json:"account"`
	Amount  string `json:"amount"`
	Issued  string `json:"issued"`
	Due     string `json:"due"`
}

// Upcoming is a cash movement due in the next 30 days: its batch's date
// (a 00:00 UTC instant), its kind, its subject, the server's words, its
// signed amount and whether it is an estimate.
type Upcoming struct {
	Date     string `json:"date"`
	Kind     string `json:"kind"`
	Subject  string `json:"subject"`
	Label    string `json:"label"`
	Amount   string `json:"amount"`
	Estimate bool   `json:"estimate"`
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
	// ServiceFees are the lines' and support contracts' monthly fees, only
	// with a hardware block.
	ServiceFees      *[]ServiceFee `json:"service_fees,omitempty"`
	HostingPerMonth  string        `json:"hosting_per_month"`
	ExpensesPerMonth string        `json:"expenses_per_month"`
	TotalPerMonth    string        `json:"total_per_month"`
	Unbilled         string        `json:"unbilled"`
}

// BoxCost is a box's monthly hosting price; a box on a site is owned, its
// price 0.00. Cloud object storage, billed per GB-month on the 1st, has
// its price per GB-month and, once a day of the month is counted, its
// charge so far this month, an estimate (rule_cloud_storage_billing).
type BoxCost struct {
	ID            string `json:"id"`
	PricePerMonth string `json:"price_per_month"`
	Owned         bool   `json:"owned,omitempty"`
	PriceGBMonth  string `json:"price_gb_month,omitempty"`
	MonthToDate   string `json:"month_to_date,omitempty"`
	Estimate      bool   `json:"estimate,omitempty"`
}

// Expense is a recurring monthly expense line.
type Expense struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Amount string `json:"amount"`
	Due    string `json:"due"` // first_of_month or last_working_day
}

// Alert is one of the player's alert rules and its alert's state.
type Alert struct {
	Rule      string `json:"rule"`
	Condition string `json:"condition"`
	State     string `json:"state"`
}

// Result is the player's end-of-game result.
type Result struct {
	Outcome       string   `json:"outcome"`
	Reason        string   `json:"reason"`
	Failures      []string `json:"failures"`
	End           string   `json:"end"`
	Cash          string   `json:"cash"`
	LowestBalance string   `json:"lowest_balance"`
	Unbilled      string   `json:"unbilled"`
	// HardwareCosts is what owned hardware cost over the game; absent
	// without a hardware block.
	HardwareCosts *HardwareCosts `json:"hardware_costs,omitempty"`
	// RestoreOutcomes are the last 64 restores' and tests' outcomes, oldest
	// first; absent when there are none (MS v0.5 §15.3).
	RestoreOutcomes []RestoreOutcome  `json:"restore_outcomes,omitempty"`
	Objectives      []ObjectiveResult `json:"objectives"`
	Segments        []SegmentResult   `json:"segments"`
	// MRR is the monthly recurring revenue at the end, in total: the sum of
	// the segments' mrr_end.
	MRR string `json:"mrr"`
}

// HardwareCosts are the result's money totals of owned hardware (MS v0.4
// §12.3 item 12), each what it cost.
type HardwareCosts struct {
	Purchases     string `json:"purchases"`
	Travel        string `json:"travel"`
	Interventions string `json:"interventions"`
	ServiceFees   string `json:"service_fees"`
}

// ObjectiveResult is an objective's status at the end.
type ObjectiveResult struct {
	Index  int    `json:"index"`
	Kind   string `json:"kind"`
	Status string `json:"status"`
}

// SegmentResult is a segment's part of the player result: v0.1's figures,
// then v0.3's (MS v0.3 §11.1 item 8): its kind, what brought the customers
// won, and a contract segment's accounts with their outcomes and counts.
type SegmentResult struct {
	ID             string           `json:"id"`
	CustomersStart int64            `json:"customers_start"`
	CustomersEnd   int64            `json:"customers_end"`
	Won            int64            `json:"won"`
	LostUnhappy    int64            `json:"lost_unhappy"`
	LostOther      int64            `json:"lost_other"`
	NotWon         float64          `json:"not_won"`
	MRRStart       string           `json:"mrr_start"`
	MRREnd         string           `json:"mrr_end"`
	Kind           string           `json:"kind"`
	WonAcquisition int64            `json:"won_acquisition"`
	WonPush        int64            `json:"won_push"`
	WonOffer       int64            `json:"won_offer"`
	Accounts       *[]AccountResult `json:"accounts,omitempty"`
	Renewed        *int64           `json:"renewed,omitempty"`
	LostAccounts   *int64           `json:"lost_accounts,omitempty"`
	Pending        *int64           `json:"pending,omitempty"`
}

// AccountResult is a contract account's outcome at the end: renewed, lost
// (with its cause), pending or in_term.
type AccountResult struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Outcome string `json:"outcome"`
	Cause   string `json:"cause,omitempty"`
}

// OmniscientPart is what the omniscient view adds.
type OmniscientPart struct {
	Seed        int64               `json:"seed"`
	GMNotes     string              `json:"gm_notes"`
	Boxes       []BoxStatus         `json:"boxes"`
	Events      []Event             `json:"events"`
	Observables map[string]*float64 `json:"observables"`
	Result      *OmniscientResult   `json:"result"`
	// v0.3's hidden figures: each segment's memories and customers not
	// won, and the company's reputation.
	Segments   []OmniscientSegmentState `json:"segments"`
	Reputation float64                  `json:"reputation"`
	// Hardware is the hardware's hidden state, only with a hardware block.
	Hardware *OmniscientHardware `json:"hardware,omitempty"`
	// Durability is the backups' hidden state, only with the durability
	// section.
	Durability *OmniscientDurability `json:"durability,omitempty"`
}

// OmniscientSegmentState is a segment's hidden figures now.
type OmniscientSegmentState struct {
	ID         string  `json:"id"`
	Remembered float64 `json:"remembered"`
	Worst      float64 `json:"worst"`
	Grievances float64 `json:"grievances"`
	NotWon     float64 `json:"not_won"`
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

// OmniscientResult is what the omniscient result adds; v0.3 adds the
// company's final reputation.
type OmniscientResult struct {
	Segments   []OmniscientSegment `json:"segments"`
	Reputation float64             `json:"reputation"`
}

// OmniscientSegment is a segment's part of the omniscient result; v0.3
// adds its final remembered satisfaction.
type OmniscientSegment struct {
	ID                        string  `json:"id"`
	Satisfaction              float64 `json:"satisfaction"`
	BadServiceCustomerMinutes float64 `json:"bad_service_customer_minutes"`
	Remembered                float64 `json:"remembered"`
}

// lockedSizes are the sizes not yet available, so not in the player's
// catalogue (req_player_view, rule_unavailable_actions_absent,
// rule_shop_lists_what_can_be_bought_now): those an offer's unlock_sizes
// would add, and those marked hidden, that no box has now as its size or
// in its resize list.
func lockedSizes(g *sim.Game, sc *scenario.Scenario) []string {
	var locked []string
	candidates := sc.OfferSizes()
	for _, z := range sc.Catalogue.Sizes {
		if z.Shop == scenario.ShopHidden && !slices.Contains(candidates, z.ID) {
			candidates = append(candidates, z.ID)
		}
	}
	for _, id := range candidates {
		have := false
		for i := range sc.Architecture.Boxes {
			if g.BoxSize(i) == id || slices.Contains(g.AvailableSizes(i), id) {
				have = true
				break
			}
		}
		if !have {
			locked = append(locked, id)
		}
	}
	return locked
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
		Objectives:  []Objective{},
		Boxes:       []Box{},
		Lines:       []Line{},
		Segments:    []Segment{},
		Catalogue:   Catalogue{Sizes: []Size{}},
		Customers:   readInt(g, "customers"),
		MRR:         readMoney(g, "mrr"),
		Cash:        readMoney(g, "cash"),
		Unbilled:    readMoney(g, "unbilled"),
		Costs:       Costs{RecurringExpenses: []Expense{}, Overdraft: sc.Economy.Overdraft.Display(), Boxes: []BoxCost{}},
		Alerts:      []Alert{},
		Offers:      []Offer{},
		Receivables: Receivables{Invoices: []Invoice{}},
		Upcoming:    []Upcoming{},
	}
	if g.Ended() {
		d.Status = "ended"
	}
	terms := g.ObjectiveTerms()
	for _, o := range g.Objectives() {
		t := terms[o.Index]
		ob := Objective{
			Index: o.Index, Kind: o.Kind, Params: params(t.Params), Status: o.Status.String(),
			Mode: modeOf(t.Modes, t.Params, sc), Count: countOf(o.Kind, t.Params, sc), Names: namesOf(o.Kind, t.Params, sc),
		}
		if p, ok := g.ObjectivePush(o.Index); ok && (p.Announced || v == Omniscient) {
			ob.Over = &Period{From: instant(p.Start), To: instant(p.End)}
		}
		d.Objectives = append(d.Objectives, ob)
	}
	sensors := g.SensorObservables()
	read := g.Value
	if v == Omniscient {
		read = g.OmniscientValue
	}
	var hosting, expenses money.Amount
	for i, b := range sc.Architecture.Boxes {
		box := Box{ID: b.ID, Kind: b.Kind, Label: b.Label, Size: SizeOf(sizes[g.BoxSize(i)]), Metrics: map[string]*int64{}}
		price := sizes[g.BoxSize(i)].PricePerMonth
		if a, ok := g.ShownAction(i); ok {
			box.Action = &BoxAction{Kind: a.Kind, UpAt: tickInstant(sc, a.UpAt), DoneTick: a.UpAt}
			if a.Started >= 0 {
				box.Action.StartedTick = a.Started
			}
			if a.Size != "" {
				z := SizeOf(sizes[a.Size])
				box.Action.Size = &z
				price = sizes[a.Size].PricePerMonth
			}
		}
		cost := BoxCost{ID: b.ID}
		if b.Site != "" {
			price, cost.Owned = 0, true // owned: not billed hosting
		} else if b.Kind == objectStorage {
			cost.PriceGBMonth = exactMoney(sizes[g.BoxSize(i)].PriceGBMonth)
			if so, ok := g.StorageSoFar(i); ok {
				cost.MonthToDate, cost.Estimate = so.Display(), true
			}
		}
		hosting += price
		cost.PricePerMonth = price.Display()
		d.Costs.Boxes = append(d.Costs.Boxes, cost)
		for _, s := range sensors {
			for _, name := range s.Observables {
				if b.Kind == objectStorage && (name == "cpu" || name == "mem") {
					continue // object storage has no CPU queue and no memory model (MS 11.5, 21.1)
				}
				box.Metrics[name] = nil
				if k, ok := g.Lookup(b.ID + "." + name); ok {
					if val := read(k); val.Data {
						n := val.Int
						box.Metrics[name] = &n
					}
				}
			}
		}
		diskOf(&box, g, i, b.Data, read)
		box.Encrypted = g.Encrypted(i)
		d.Boxes = append(d.Boxes, box)
	}
	for _, l := range sc.Architecture.Lines {
		d.Lines = append(d.Lines, Line{From: l.From, To: l.To})
	}
	segments := g.Segments()
	for i, s := range segments {
		if v == Player && !s.Active {
			continue // out of the player view until activated
		}
		d.Segments = append(d.Segments, segment(s, sc.Customers.Segments[i], sc))
	}
	locked := lockedSizes(g, sc)
	for _, z := range sc.Catalogue.Sizes {
		if v == Player && slices.Contains(locked, z.ID) {
			continue // out of the player view until an offer unlocks it
		}
		d.Catalogue.Sizes = append(d.Catalogue.Sizes, SizeOf(z))
	}
	for _, e := range g.ExpenseLines() {
		due := e.Due
		if due == "" {
			due = scenario.DueFirstOfMonth
		}
		d.Costs.RecurringExpenses = append(d.Costs.RecurringExpenses, Expense{ID: e.ID, Label: e.Label, Amount: e.Amount.Display(), Due: due})
		expenses += e.Amount
	}
	d.Offers = offers(g)
	var total money.Amount
	for _, r := range g.Receivables() {
		d.Receivables.Invoices = append(d.Receivables.Invoices, Invoice{
			Segment: r.Segment, Account: r.Account, Amount: r.Amount.Display(), Issued: instant(r.Issued), Due: instant(r.Due),
		})
		total += r.Amount
	}
	d.Receivables.Total = total.Display()
	for _, u := range g.Upcoming() {
		d.Upcoming = append(d.Upcoming, Upcoming{
			Date: tickInstant(sc, u.Tick), Kind: u.Kind, Subject: u.Subject, Label: u.Label,
			Amount: u.Amount.Display(), Estimate: u.Estimate,
		})
	}
	var fees money.Amount
	if sc.Hardware != nil {
		var rows []ServiceFee
		rows, fees = serviceFees(g)
		d.Costs.ServiceFees = &rows
	}
	d.Costs.HostingPerMonth, d.Costs.ExpensesPerMonth = hosting.Display(), expenses.Display()
	d.Costs.TotalPerMonth, d.Costs.Unbilled = (hosting + expenses + fees).Display(), d.Unbilled
	for _, a := range g.Alerts() {
		d.Alerts = append(d.Alerts, Alert{Rule: a.Rule, Condition: a.Condition, State: a.State.String()})
		if a.State == sim.AlertFiring {
			d.HeldBy = append(d.HeldBy, a.Rule)
		}
	}
	r, ended := g.Result()
	if ended {
		d.Result = playerResult(r, segments, sc, g.AccountOutcomes())
	}
	if sc.Hardware != nil {
		addHardware(&d, g, sc, v)
	}
	d.Lanes, d.ThirdParties = lanes(g, sc, v), thirdParties(sc)
	d.Durability = durability(g, sc)
	if v == Omniscient {
		d.Omniscient = omniscient(g, sc, r, ended, segments)
		d.Omniscient.Durability = omniscientDurability(g, sc)
		if sc.Hardware != nil {
			d.Omniscient.Hardware = omniscientHardware(g, sc)
		}
	}
	return d
}

// segment is segment s as the state shows it, spec its scenario entry in
// scenario sc.
func segment(s sim.SegmentStatus, spec scenario.Segment, sc *scenario.Scenario) Segment {
	out := Segment{
		ID: s.ID, Label: spec.Label, PricePerMonth: s.PricePerMonth.Display(),
		UTCOffset: registry.FormatUTCOffset(spec.Params["utc_offset"].UTCOffset), Customers: s.Customers,
		Kind: spec.Kind, Active: s.Active, MRR: s.MRR.Display(),
		Won: s.Won, WonAcquisition: s.Won - s.WonPush - s.WonOffer, WonPush: s.WonPush, WonOffer: s.WonOffer,
		LostUnhappy: s.LostUnhappy, LostOther: s.LostOther, CustomersStart: sc.StartingCustomers(spec.ID),
	}
	if s.Anniversary {
		out.BillingPeriod = "month"
		if s.Yearly {
			out.BillingPeriod, out.AnnualPrice = "year", s.AnnualPrice.Display()
		}
	}
	if s.Accounts != nil {
		accounts := make([]Account, 0, len(s.Accounts))
		for _, a := range s.Accounts {
			ac := Account{
				ID: a.ID, Label: a.Label, Users: a.Users, ContractValue: a.ContractValue.Display(),
				TermMonths: a.TermMonths, TermStart: instant(a.TermStart), Invoicing: a.Invoicing,
				PaymentTermsDays: a.PaymentTermsDays, Status: "active",
			}
			if a.Lost {
				ac.Status, ac.LostAt, ac.Cause = "lost", instant(a.LostAt), a.Cause
			} else {
				ac.Renewal, ac.Outlook = instant(a.Renewal), a.Outlook
			}
			accounts = append(accounts, ac)
		}
		out.Accounts = &accounts
	}
	return out
}

// modeOf is an objective's mode as the state shows it (spec D243): a mode
// written in its parameters as written, else its kind's default, on the
// scenario's end or during the whole game; a kind taking neither is judged
// over the whole game or at its account's renewal.
func modeOf(modes registry.ObjectiveModes, p registry.Block, sc *scenario.Scenario) Mode {
	if !modes.OnOrDuring {
		return Mode{Judged: modes.Default.String()}
	}
	if on, ok := p[registry.ParamOn]; ok {
		return Mode{On: instant(on.Instant)}
	}
	if during, ok := p[registry.ParamDuring]; ok {
		return Mode{During: &Period{From: instant(during.Period.From), To: instant(during.Period.To)}}
	}
	if modes.Default == registry.ModeOn {
		return Mode{On: instant(sc.End)}
	}
	return Mode{During: &Period{From: instant(sc.Start), To: instant(sc.End)}}
}

// offers are the offers that have opened, in opening order, each effect
// with its fields as the scenario gives them and its sentence.
func offers(g *sim.Game) []Offer {
	out := []Offer{}
	for _, o := range g.Offers() {
		of := Offer{
			ID: o.ID, Category: o.Category, Title: o.Title, Offer: o.Offer, Requirements: o.Requirements,
			Opened: instant(o.Opened), Deadline: instant(o.Deadline), Status: o.Status.String(), Effects: []Effect{},
		}
		if !o.Answered.IsZero() {
			of.Answered = instant(o.Answered)
		}
		for _, e := range o.Effects {
			p := e.Params
			if o.Status == sim.OfferAccepted {
				p = resolved(p, o.Answered)
			}
			of.Effects = append(of.Effects, Effect{Kind: e.Kind, Fields: params(p), Text: e.Text})
		}
		out = append(out, of)
	}
	return out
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

func playerResult(r sim.Result, segments []sim.SegmentStatus, sc *scenario.Scenario, outcomes []sim.AccountOutcome) *Result {
	out := &Result{
		Outcome: r.Outcome, Reason: r.Reason, Failures: []string{}, End: instant(r.End),
		Cash: r.Cash.Display(), LowestBalance: r.LowestBalance.Display(), Unbilled: r.Unbilled.Display(),
		Objectives: []ObjectiveResult{}, Segments: []SegmentResult{},
	}
	if h := r.Hardware; h != nil {
		out.HardwareCosts = &HardwareCosts{
			Purchases: h.Purchases.Display(), Travel: h.Travel.Display(),
			Interventions: h.Interventions.Display(), ServiceFees: h.ServiceFees.Display(),
		}
	}
	if len(r.RestoreOutcomes) > 0 {
		out.RestoreOutcomes = restoreOutcomes(r.RestoreOutcomes, sc)
	}
	for _, f := range r.Failures {
		out.Failures = append(out.Failures, f.String())
	}
	for _, o := range r.Objectives {
		out.Objectives = append(out.Objectives, ObjectiveResult{Index: o.Index, Kind: o.Kind, Status: o.Status.String()})
	}
	var mrr money.Amount
	for i, s := range r.Segments {
		mrr += s.MRREnd
		if !segments[i].Active {
			continue // never activated: not listed
		}
		sr := SegmentResult{
			ID: s.ID, CustomersStart: s.CustomersStart, CustomersEnd: s.CustomersEnd,
			Won: s.Won, LostUnhappy: s.LostUnhappy, LostOther: s.LostOther, NotWon: s.NotWon,
			MRRStart: s.MRRStart.Display(), MRREnd: s.MRREnd.Display(),
			Kind: sc.Customers.Segments[i].Kind, WonAcquisition: s.Won - s.WonPush - s.WonOffer, WonPush: s.WonPush, WonOffer: s.WonOffer,
		}
		if segments[i].Accounts != nil {
			accounts := []AccountResult{}
			var renewed, lost, pending int64
			for _, a := range outcomes {
				if a.Segment != s.ID {
					continue
				}
				accounts = append(accounts, AccountResult{ID: a.ID, Label: a.Label, Outcome: a.Outcome, Cause: a.Cause})
				switch a.Outcome {
				case sim.AccountRenewed:
					renewed++
				case sim.AccountLost:
					lost++
				case sim.AccountPending:
					pending++
				}
			}
			sr.Accounts, sr.Renewed, sr.LostAccounts, sr.Pending = &accounts, &renewed, &lost, &pending
		}
		out.Segments = append(out.Segments, sr)
	}
	out.MRR = mrr.Display()
	return out
}

func omniscient(g *sim.Game, sc *scenario.Scenario, r sim.Result, ended bool, segments []sim.SegmentStatus) *OmniscientPart {
	o := &OmniscientPart{
		Seed: sc.Seed, GMNotes: sc.GMNotes, Boxes: []BoxStatus{}, Events: []Event{}, Observables: map[string]*float64{},
		Segments: []OmniscientSegmentState{}, Reputation: g.Reputation(),
	}
	for _, s := range segments {
		o.Segments = append(o.Segments, OmniscientSegmentState{
			ID: s.ID, Remembered: s.Remembered, Worst: s.Worst, Grievances: s.Grievances, NotWon: s.NotWon,
		})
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
		if val := g.OmniscientValue(i); val.Data {
			f := val.Float
			if info.Unit != sim.UnitNumber {
				f = float64(val.Int)
			}
			o.Observables[info.Name] = &f
		}
	}
	if ended {
		o.Result = &OmniscientResult{Segments: []OmniscientSegment{}, Reputation: g.Reputation()}
		for i, s := range r.Omniscient.Segments {
			if !segments[i].Active {
				continue // never activated: not listed
			}
			o.Result.Segments = append(o.Result.Segments, OmniscientSegment{
				ID: s.ID, Satisfaction: s.Satisfaction, BadServiceCustomerMinutes: s.BadServiceCustomerMinutes,
				Remembered: segments[i].Remembered,
			})
		}
	}
	return o
}

// resolved is block p with an added objective's offsets resolved against
// at, its offer's acceptance.
func resolved(p registry.Block, at time.Time) registry.Block {
	out := make(registry.Block, len(p))
	for name, v := range p { // building a map: the order is irrelevant
		if v.Type == registry.ObjectiveDef && v.Objective != nil {
			ps := make(registry.Block, len(v.Objective.Params))
			for k, x := range v.Objective.Params { // building a map: the order is irrelevant
				ps[k] = x.Resolved(at)
			}
			v.Objective = &registry.ObjectiveValue{Kind: v.Objective.Kind, Params: ps}
		}
		out[name] = v
	}
	return out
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
		if v.Relative {
			return "+" + duration(v.Offset)
		}
		return instant(v.Instant)
	case registry.Identifier, registry.Enum, registry.Text:
		return v.Text
	case registry.Boolean:
		return v.Bool
	case registry.UTCOffset:
		return registry.FormatUTCOffset(v.UTCOffset)
	case registry.DurationOrRange:
		if v.Range.From == v.Range.To {
			return duration(v.Range.From)
		}
		return map[string]any{"from": duration(v.Range.From), "to": duration(v.Range.To)}
	case registry.Period:
		from, to := instant(v.Period.From), instant(v.Period.To)
		if v.Period.FromRel {
			from = "+" + duration(v.Period.FromOffset)
		}
		if v.Period.ToRel {
			to = "+" + duration(v.Period.ToOffset)
		}
		return map[string]any{"from": from, "to": to}
	case registry.Record:
		return params(v.Record)
	case registry.ObjectiveDef:
		return map[string]any{"kind": v.Objective.Kind, "params": params(v.Objective.Params)}
	case registry.EffectList:
		items := make([]any, len(v.Effects))
		for i, e := range v.Effects {
			fields := params(e.Params)
			fields["kind"] = e.Kind
			items[i] = fields
		}
		return items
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
