package view

// @spec-link [[req_hardware_player_view]]
// @spec-link [[req_supplier_interface]]

import (
	"fmt"
	"slices"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// Site is a site as the player sees it: where it is, its business hours,
// what going there costs, who else may act there, and whether its
// hardware's state is known.
type Site struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	Kind          string `json:"kind"`
	UTCOffset     string `json:"utc_offset"`
	LocalTime     string `json:"local_time"`
	BusinessHours Hours  `json:"business_hours"`
	Travel        Travel `json:"travel"`
	RemoteHands   *Cost  `json:"remote_hands"`
	Contractor    *Cost  `json:"contractor"`
	Attended      bool   `json:"attended"`
	Known         bool   `json:"known"`
}

// Hours are a site's business hours, Monday to Friday, local HH:MM.
type Hours struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Travel is the time (seconds) and cost of going to a site.
type Travel struct {
	Time int64  `json:"time"`
	Cost string `json:"cost"`
}

// Cost is what one intervention costs.
type Cost struct {
	Cost string `json:"cost"`
}

// PlayerPlace is where the player is: the site they are on, or the one
// they are travelling to and when they arrive, with the actions waiting
// for the arrival; and where they started.
type PlayerPlace struct {
	Site       *string   `json:"site"`
	Travelling *string   `json:"travelling"`
	Arriving   *string   `json:"arriving"`
	Then       []Waiting `json:"then"`
	StartedAt  *string   `json:"started_at"`
}

// Waiting is an action waiting for the player's arrival: its kind, its
// target's id and the arrival instant it applies at.
type Waiting struct {
	Action string `json:"action"`
	Target string `json:"target"`
	At     string `json:"at"`
}

// Inventory is a site's asset inventory.
type Inventory struct {
	Site        string  `json:"site"`
	Parts       []Part  `json:"parts"`
	Arrays      []Array `json:"arrays"`
	Power       *string `json:"power"`
	BatteryEnds *string `json:"battery_ends"`
	Spares      []Spare `json:"spares"`
	Orders      []Order `json:"orders"`
}

// KindFields are a model's kind's own fields, each only for its kind.
type KindFields struct {
	CapacityGB *int64 `json:"capacity_gb,omitempty"`
	Medium     string `json:"medium,omitempty"`
	Runtime    *int64 `json:"runtime,omitempty"`
	Class      string `json:"class,omitempty"`
	Provider   string `json:"provider,omitempty"`
	Repair     string `json:"repair,omitempty"`
	Response   string `json:"response,omitempty"`
}

// Part is an installed part with its model's facts. Price is a part
// bought once's; Monthly a line's, present only for a line: the fee it
// pays, null on a shared site (a pointer to a nil pointer writes null).
type Part struct {
	ID         string `json:"id"`
	Model      string `json:"model"`
	ModelLabel string `json:"model_label"`
	Label      string `json:"label"`
	Kind       string `json:"kind"`
	KindFields
	Price        *string       `json:"price,omitempty"`
	Monthly      **string      `json:"monthly,omitempty"`
	Box          *string       `json:"box"`
	Installed    string        `json:"installed"`
	Retires      *string       `json:"retires"`
	Status       *string       `json:"status"`
	Pending      *Pending      `json:"pending"`
	FailureCurve *FailureCurve `json:"failure_curve,omitempty"`
}

// Pending is the action waiting for the player's arrival on a part.
type Pending struct {
	Action string `json:"action"`
	At     string `json:"at"`
}

// Array is a site box's disk array.
type Array struct {
	Box     string   `json:"box"`
	Level   string   `json:"level"`
	State   *string  `json:"state"`
	Rebuild *Rebuild `json:"rebuild"`
}

// Rebuild is a rebuild in progress: how far it is, in whole percent, and
// when it ends.
type Rebuild struct {
	Progress int64  `json:"progress"`
	Ends     string `json:"ends"`
}

// Spare is a site's spares of one model.
type Spare struct {
	Model      string `json:"model"`
	ModelLabel string `json:"model_label"`
	Count      int64  `json:"count"`
}

// Order is what is on its way to a site: parts ordered, or a line
// subscribed (count 1), arriving at an instant.
type Order struct {
	Model      string `json:"model"`
	ModelLabel string `json:"model_label"`
	Count      int64  `json:"count"`
	Arriving   string `json:"arriving"`
}

// FailureCurve is a model's failure curve for the scenario's preset: its
// unit (afr, a percent a year, or per_year, outages a year) and its bands.
type FailureCurve struct {
	Unit  string      `json:"unit"`
	Bands []CurveBand `json:"bands"`
}

// CurveBand is the rate from an age (seconds) on.
type CurveBand struct {
	From int64   `json:"from"`
	Rate float64 `json:"rate"`
}

// Shop is the game's one shop: its part models and its sizes.
type Shop struct {
	Models []ShopModel `json:"models"`
	Sizes  []ShopSize  `json:"sizes"`
}

// ShopModel is a part model in the shop.
type ShopModel struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind"`
	KindFields
	Price        string        `json:"price"`
	LeadTime     *int64        `json:"lead_time,omitempty"`
	Mark         string        `json:"mark"`
	Reason       string        `json:"reason,omitempty"`
	Sites        []string      `json:"sites"`
	FailureCurve *FailureCurve `json:"failure_curve,omitempty"`
}

// ShopSize is a size in the shop, with its mark and its reason.
type ShopSize struct {
	Size
	Mark   string `json:"mark"`
	Reason string `json:"reason,omitempty"`
}

// Supplier is someone the company buys a service from and can open a
// repair ticket with: what it covers, its clock in the server's words and,
// when its clock counts business hours, those of each site it covers.
type Supplier struct {
	ID            string      `json:"id"`
	Kind          string      `json:"kind"`
	Label         string      `json:"label"`
	Covers        Covers      `json:"covers"`
	Clock         string      `json:"clock"`
	BusinessHours []SiteHours `json:"business_hours,omitempty"`
}

// Covers are the sites and the parts a supplier covers, by id.
type Covers struct {
	Sites []string `json:"sites"`
	Parts []string `json:"parts"`
}

// SiteHours are a site's business hours, as a supplier's clock counts them.
type SiteHours struct {
	Site string `json:"site"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Ticket is a repair ticket, every instant the server's.
type Ticket struct {
	ID              string  `json:"id"`
	Supplier        string  `json:"supplier"`
	Part            string  `json:"part"`
	PartLabel       string  `json:"part_label"`
	About           *string `json:"about"`
	Opened          string  `json:"opened"`
	Status          string  `json:"status"`
	ExpectedBy      string  `json:"expected_by"`
	KnownIncidentAt *string `json:"known_incident_at"`
	Closed          *string `json:"closed"`
}

// ServiceFee is a monthly service fee: a line's or a support contract's.
type ServiceFee struct {
	Subject string `json:"subject"`
	Label   string `json:"label"`
	Amount  string `json:"amount"`
}

// OmniscientHardware is what the omniscient view adds of the hardware.
type OmniscientHardware struct {
	Parts    []PartTruth   `json:"parts"`
	Rebuilds []RebuildDraw `json:"rebuilds"`
	Boxes    []BoxCause    `json:"boxes"`
}

// PartTruth is a part's status and its next failure instant.
type PartTruth struct {
	ID          string  `json:"id"`
	Status      string  `json:"status"`
	NextFailure *string `json:"next_failure"`
}

// RebuildDraw is a rebuild in progress and whether its unrecoverable-read-
// error draw hit.
type RebuildDraw struct {
	Box    string `json:"box"`
	UREHit bool   `json:"ure_hit"`
}

// BoxCause is why a box is down or does not serve, null when it serves.
type BoxCause struct {
	ID    string  `json:"id"`
	Cause *string `json:"cause"`
}

// The part statuses.
const (
	statusWorking = "working"
	statusFailed  = "failed"
)

// classBestEffort is the line class whose repair is best effort.
const classBestEffort = "consumer"

// hardwareView is the state's hardware, read once for a document.
type hardwareView struct {
	g      *sim.Game
	sc     *scenario.Scenario
	omni   bool
	models map[string]scenario.PartModel // lookup only, never iterated
	shop   map[string]sim.ShopModel      // lookup only, never iterated
	known  []bool
	loc    sim.Location
}

func newHardwareView(g *sim.Game, sc *scenario.Scenario, v View) *hardwareView {
	h := &hardwareView{g: g, sc: sc, omni: v == Omniscient, models: map[string]scenario.PartModel{},
		shop: map[string]sim.ShopModel{}, loc: g.Location()}
	for _, m := range sc.Hardware.Models {
		h.models[m.ID] = m
	}
	for _, m := range g.Shop() {
		h.shop[m.ID] = m
	}
	for k := range sc.Hardware.Sites {
		h.known = append(h.known, g.KnownSite(k))
	}
	return h
}

// knows tells whether the view gives site k's hardware state: always in
// the omniscient view, where it is known in the player's.
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
func (h *hardwareView) knows(k int) bool { return h.omni || h.known[k] }

// addHardware adds the hardware's keys to document d.
// @spec-link [[specification_v04_view_documents]]
func addHardware(d *Document, g *sim.Game, sc *scenario.Scenario, v View) {
	h := newHardwareView(g, sc, v)
	d.Sites, d.Player = h.sites(), h.player()
	d.Inventory = h.inventory()
	d.Shop = h.shopDoc(d.Catalogue.Sizes)
	suppliers, tickets := h.suppliers(), h.tickets()
	d.Suppliers, d.Tickets = &suppliers, &tickets
}

// suppliers are the suppliers in their derived order, each clock in words;
// an isp's best effort for a consumer line.
func (h *hardwareView) suppliers() []Supplier {
	out := []Supplier{}
	for _, s := range h.g.Suppliers() {
		m := h.models[s.Model]
		best := s.Kind == sim.SupplierISP && m.Line != nil && m.Line.Class == classBestEffort
		sp := Supplier{ID: s.ID, Kind: s.Kind, Label: s.Label, Covers: Covers{Sites: s.Sites, Parts: s.Parts},
			Clock: ClockWords(s.Clock, best)}
		if s.Clock.Clock != hardware.ClockAlways {
			sp.BusinessHours = []SiteHours{}
			for _, id := range s.Sites {
				k, _ := siteIndex(h.sc, id)
				bh := h.sc.Hardware.Sites[k].BusinessHours
				sp.BusinessHours = append(sp.BusinessHours, SiteHours{Site: id, From: hhmm(bh.From), To: hhmm(bh.To)})
			}
		}
		out = append(out, sp)
	}
	return out
}

// tickets are every ticket of the game, in opening order.
func (h *hardwareView) tickets() []Ticket {
	out := []Ticket{}
	parts := h.g.Parts()
	at := func(t int64) *string {
		if t < 0 {
			return nil
		}
		s := tickInstant(h.sc, t)
		return &s
	}
	for _, t := range h.g.Tickets() {
		i := slices.IndexFunc(parts, func(p sim.PartStatus) bool { return p.ID == t.Part })
		tk := Ticket{ID: t.ID, Supplier: t.Supplier, Part: t.Part, PartLabel: h.g.PartLabel(i),
			Opened: tickInstant(h.sc, t.Opened), Status: t.Status, ExpectedBy: tickInstant(h.sc, t.ExpectedBy),
			KnownIncidentAt: at(t.KnownIncidentAt), Closed: at(t.Closed)}
		if t.About != "" {
			about := t.About
			tk.About = &about
		}
		out = append(out, tk)
	}
	return out
}

func (h *hardwareView) sites() []Site {
	out := make([]Site, 0, len(h.sc.Hardware.Sites))
	zone := func(minutes int) *time.Location { return time.FixedZone("", minutes*60) }
	for k, st := range h.sc.Hardware.Sites {
		s := Site{
			ID: st.ID, Label: st.Label, Kind: st.Kind, UTCOffset: registry.FormatUTCOffset(st.UTCOffset),
			LocalTime:     h.g.Now().In(zone(st.UTCOffset)).Format("2006-01-02T15:04:05-07:00"),
			BusinessHours: Hours{From: hhmm(st.BusinessHours.From), To: hhmm(st.BusinessHours.To)},
			Travel:        Travel{Time: int64(st.Travel.Time / time.Second), Cost: st.Travel.Cost.Display()},
			RemoteHands:   costOf(st.RemoteHands), Contractor: costOf(st.Contractor),
			Attended: h.g.Attended(k), Known: h.known[k],
		}
		out = append(out, s)
	}
	return out
}

// @spec-link [[rule_pending_swap_shown]]
// @spec-link [[rule_player_location]]
func (h *hardwareView) player() *PlayerPlace {
	p := &PlayerPlace{Then: []Waiting{}}
	sites := h.sc.Hardware.Sites
	if h.loc.Site >= 0 {
		p.Site = &sites[h.loc.Site].ID
	}
	if h.loc.Dest >= 0 {
		at := tickInstant(h.sc, h.loc.Arrive)
		p.Travelling, p.Arriving = &sites[h.loc.Dest].ID, &at
		for _, w := range h.loc.Then {
			p.Then = append(p.Then, Waiting{Action: w.Kind, Target: w.TargetID, At: at})
		}
	}
	if h.sc.Hardware.PlayerAt != scenario.PlayerElsewhere {
		at := h.sc.Hardware.PlayerAt
		p.StartedAt = &at
	}
	return p
}

func (h *hardwareView) inventory() []Inventory {
	g, sc := h.g, h.sc
	out := make([]Inventory, len(sc.Hardware.Sites))
	for k := range sc.Hardware.Sites {
		out[k] = h.siteInventory(k)
	}
	pending := h.pendingParts()
	for i, ps := range g.Parts() {
		k, box := g.PartPlace(i)
		p := h.part(i, ps, k, box)
		if w, ok := pending[i]; ok {
			p.Pending = &w
		}
		out[k].Parts = append(out[k].Parts, p)
	}
	for i, b := range sc.Architecture.Boxes {
		if !g.SiteBox(i) {
			continue
		}
		k, _ := siteIndex(sc, b.Site)
		a := Array{Box: b.ID, Level: b.Hardware.Array.Level}
		if h.knows(k) {
			state := string(g.ArrayState(i))
			a.State = &state
			if w, ok := g.OwnAction(i); ok && state == string(sim.ArrayRebuilding) {
				a.Rebuild = &Rebuild{Ends: tickInstant(sc, w.UpAt)}
			}
		}
		out[k].Arrays = append(out[k].Arrays, a)
	}
	for _, o := range g.Deliveries() {
		out[o.Site].Orders = append(out[o.Site].Orders, Order{
			Model: o.Model, ModelLabel: h.models[o.Model].Label, Count: o.Count, Arriving: tickInstant(sc, o.At),
		})
	}
	return out
}

// siteInventory is site k's inventory before its parts, arrays and orders:
// its power, when known, and the spares on its shelf.
// @spec-link [[rule_battery_ends_shown]]
func (h *hardwareView) siteInventory(k int) Inventory {
	g, sc := h.g, h.sc
	inv := Inventory{Site: sc.Hardware.Sites[k].ID, Parts: []Part{}, Arrays: []Array{}, Spares: []Spare{}, Orders: []Order{}}
	if h.knows(k) {
		power, ends := g.SitePower(k)
		inv.Power = &power
		if ends >= 0 {
			at := tickInstant(sc, ends)
			inv.BatteryEnds = &at
		}
	}
	for m, n := range g.Shelf(k) {
		if n > 0 {
			model := sc.Hardware.Models[m]
			inv.Spares = append(inv.Spares, Spare{Model: model.ID, ModelLabel: model.Label, Count: n})
		}
	}
	return inv
}

// pendingParts are the actions waiting on the player's arrival, by the
// part they act on; empty when the player is not travelling.
// @spec-link [[rule_pending_swap_shown]]
func (h *hardwareView) pendingParts() map[int]Pending {
	pending := map[int]Pending{} // lookup only, never iterated
	if h.loc.Dest >= 0 {
		for _, w := range h.loc.Then {
			if w.TargetKind == registry.TargetPart {
				pending[w.Target] = Pending{Action: w.Kind, At: tickInstant(h.sc, h.loc.Arrive)}
			}
		}
	}
	return pending
}

// part is part i as the inventory shows it, on site k and in box box (−1
// for the site itself).
// @spec-link [[rule_part_shows_its_model_facts]]
// @spec-link [[rule_hardware_status_known_only_where_someone_looks]]
func (h *hardwareView) part(i int, ps sim.PartStatus, k, box int) Part {
	m := h.models[ps.Model]
	p := Part{
		ID: ps.ID, Model: m.ID, ModelLabel: m.Label, Label: h.g.PartLabel(i), Kind: ps.Kind,
		KindFields: kindFields(&m.Model), Installed: tickInstant(h.sc, ps.Installed),
		FailureCurve: h.curve(m.ID),
	}
	if fee, ok := h.g.PartFee(i); ok {
		s := fee.Display()
		ps := &s
		p.Monthly = &ps
	} else if m.Line != nil {
		var none *string
		p.Monthly = &none
	} else {
		price := h.shop[m.ID].Price.Display()
		p.Price = &price
	}
	if box >= 0 {
		p.Box = &h.sc.Architecture.Boxes[box].ID
	}
	if m.Life > 0 {
		r := tickInstant(h.sc, ps.Installed+int64(m.Life/time.Second))
		p.Retires = &r
	}
	if h.knows(k) {
		s := statusWorking
		if ps.Failed {
			s = statusFailed
		}
		p.Status = &s
	}
	return p
}

// shopDoc is the shop: its models in the scenario's order, those marked
// hidden left out of the player's; its sizes as the catalogue lists them,
// each with its mark.
// @spec-link [[rule_shop_lists_what_can_be_bought_now]]
func (h *hardwareView) shopDoc(catalogue []Size) *Shop {
	s := &Shop{Models: []ShopModel{}, Sizes: []ShopSize{}}
	for _, m := range h.g.Shop() {
		if m.Mark == scenario.ShopHidden && !h.omni {
			continue
		}
		facts := h.models[m.ID]
		sm := ShopModel{
			ID: m.ID, Label: m.Label, Kind: m.Kind, KindFields: kindFields(&facts.Model), Price: m.Price.Display(),
			Mark: m.Mark, Sites: m.Sites, FailureCurve: h.curve(m.ID),
		}
		if sm.Sites == nil {
			sm.Sites = []string{}
		}
		if m.Mark == scenario.ShopMore {
			sm.Reason = m.Reason
		}
		if m.LeadTime > 0 || facts.LeadTime > 0 {
			lead := int64(m.LeadTime / time.Second)
			sm.LeadTime = &lead
		}
		s.Models = append(s.Models, sm)
	}
	marks := make(map[string]scenario.Size, len(h.sc.Catalogue.Sizes)) // lookup only
	for _, z := range h.sc.Catalogue.Sizes {
		marks[z.ID] = z
	}
	for _, z := range catalogue {
		ss := ShopSize{Size: z, Mark: scenario.ShopShown}
		if spec := marks[z.ID]; spec.Shop != "" {
			ss.Mark = spec.Shop
			if spec.Shop == scenario.ShopMore {
				ss.Reason = spec.Reason
			}
		}
		s.Sizes = append(s.Sizes, ss)
	}
	return s
}

// curve is the model's failure curve where the scenario discloses it,
// nil otherwise.
// @spec-link [[rule_failure_curve_disclosure]]
func (h *hardwareView) curve(model string) *FailureCurve {
	if !h.g.DisclosesFailureCurve() {
		return nil
	}
	c, perYear := h.g.FailureCurve(model)
	if len(c) == 0 {
		return nil
	}
	fc := &FailureCurve{Unit: "afr", Bands: []CurveBand{}}
	if perYear {
		fc.Unit = "per_year"
	}
	for _, b := range c {
		fc.Bands = append(fc.Bands, CurveBand{From: int64(b.From / time.Second), Rate: b.Rate})
	}
	return fc
}

// serviceFees are the service fee rows of the costs block, and their
// total.
// @spec-link [[specification_v04_view_documents]]
func serviceFees(g *sim.Game) ([]ServiceFee, money.Amount) {
	out := []ServiceFee{}
	var total money.Amount
	for _, f := range g.ServiceFees() {
		out = append(out, ServiceFee{Subject: f.Subject, Label: f.Label, Amount: f.Amount.Display()})
		total += f.Amount
	}
	return out, total
}

// omniscientHardware is what the omniscient view adds of the hardware.
// @spec-link [[specification_v04_view_documents]]
// @spec-link [[rule_omniscient_box_cause]]
func omniscientHardware(g *sim.Game, sc *scenario.Scenario) *OmniscientHardware {
	o := &OmniscientHardware{Parts: []PartTruth{}, Rebuilds: []RebuildDraw{}, Boxes: []BoxCause{}}
	for _, p := range g.Parts() {
		t := PartTruth{ID: p.ID, Status: statusWorking}
		if p.Failed {
			t.Status = statusFailed
		}
		if p.Failure >= 0 {
			at := tickInstant(sc, p.Failure)
			t.NextFailure = &at
		}
		o.Parts = append(o.Parts, t)
	}
	for i, b := range sc.Architecture.Boxes {
		if hit, ok := g.RebuildHit(i); ok {
			o.Rebuilds = append(o.Rebuilds, RebuildDraw{Box: b.ID, UREHit: hit})
		}
		c := BoxCause{ID: b.ID}
		if cause := g.BoxCause(i); cause != "" {
			c.Cause = &cause
		}
		o.Boxes = append(o.Boxes, c)
	}
	return o
}

// kindFields are model m's kind's own fields.
// @spec-link [[rule_part_shows_its_model_facts]]
func kindFields(m *hardware.Model) KindFields {
	var f KindFields
	switch {
	case m.Disk != nil:
		gb := m.Disk.CapacityGB
		f.CapacityGB, f.Medium = &gb, m.Disk.Medium
	case m.UPS != nil:
		runtime := int64(m.UPS.Runtime / time.Second)
		f.Runtime = &runtime
	case m.Line != nil:
		f.Class, f.Provider = m.Line.Class, provider(m)
		f.Repair = ClockWords(m.Line.Repair, m.Line.Class == classBestEffort)
	case m.Support != nil:
		f.Provider, f.Response = provider(m), ClockWords(m.Support.Response, false)
	}
	return f
}

// provider is the supplier's name of a model: its provider, its label by
// default.
func provider(m *hardware.Model) string {
	if m.Provider != "" {
		return m.Provider
	}
	return m.Label
}

// ClockWords is a supplier's clock in the server's words: "within 9
// business hours", "within 4 hours"; a best-effort clock counting whole
// business days of 9 hours, "best effort, 3 business days".
func ClockWords(c hardware.Clock, bestEffort bool) string {
	if c.Clock == hardware.ClockAlways {
		return "within " + plural(c.Hours, "hour")
	}
	if bestEffort && c.Hours%9 == 0 {
		return "best effort, " + plural(c.Hours/9, "business day")
	}
	return "within " + plural(c.Hours, "business hour")
}

// plural is n and the noun, made plural beyond one.
func plural(n int64, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// hhmm is minutes after midnight as HH:MM.
func hhmm(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

// costOf is a doer's cost, nil for none.
func costOf(a *money.Amount) *Cost {
	if a == nil {
		return nil
	}
	return &Cost{Cost: a.Display()}
}

// siteIndex is the index of the site of that id.
func siteIndex(sc *scenario.Scenario, id string) (int, bool) {
	k := slices.IndexFunc(sc.Hardware.Sites, func(s scenario.Site) bool { return s.ID == id })
	return k, k >= 0
}
