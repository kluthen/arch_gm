package site

// @spec-link [[req_hardware_repairs]]

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
	"github.com/kluthen/arch_gm/internal/sim/boxes"
	"github.com/kluthen/arch_gm/internal/sim/codec"
	"github.com/kluthen/arch_gm/internal/sim/notice"
)

// The notices of orders, swaps and installs.
const (
	NoticePartsDelivered notice.Kind = "parts_delivered"
	NoticePartSwapped    notice.Kind = "part_swapped"
	NoticePartInstalled  notice.Kind = "part_installed"
	NoticeLineInstalled  notice.Kind = "line_installed"
)

// MaxStock is the most spares of one model a site may hold, those on order
// for it included (MS v0.4 §10); MaxOrder is the most one order takes.
const (
	MaxStock int64 = 20
	MaxOrder int64 = 10
)

// order is an order in transit: count parts of a model, by its index among
// the scenario's, for a site, delivered at a tick.
type order struct {
	site, model int
	count       int64
	at          int64
}

// subscription is an internet line subscribed in play and not yet
// installed: its site, its model, its fee fixed when subscribed and its
// installation tick.
type subscription struct {
	site, model int
	fee         money.Amount
	at          int64
}

// ComingLine is a line subscribed in play and not yet installed: its site's
// index, its model's label, the fee fixed when subscribed and the tick it
// installs.
type ComingLine struct {
	Site  int
	Label string
	Fee   money.Amount
	At    int64
}

// Delivery is what is on its way to a site: an order of parts, or a line
// subscribed and not yet installed (Count 1, Line set); its site's index,
// its model's id and the tick it arrives.
type Delivery struct {
	Site  int
	Model string
	Count int64
	At    int64
	Line  bool
}

// Orders is what sits on the sites' shelves, what is on its way and the
// lines subscribed in play (specification_spares_and_orders_state), with the
// player's swaps and installs of spares. It reads the shop, the parts, the
// power, the player's place and the tickets.
// @spec-link [[specification_spares_and_orders_state]]
// @spec-link [[specification_sim_site_front]]
type Orders struct {
	shop    *Shop
	parts   *Parts
	arrays  *Arrays
	inv     *Inventory
	power   *Power
	player  *Player
	tickets *Tickets
	log     *factLog
	// Handed when the game is built, read only: the scenario's hardware
	// block, the boxes, and the scenario's segments' ids, which a part
	// installed in play does not take (NewPartID).
	block      *scenario.Hardware
	boxes      *boxes.Fleet
	segmentIDs []string

	// spares are each site's spares, per model by its index; transit are
	// the orders in transit, in placing order; lines are the lines
	// subscribed in play and not yet installed, in subscribing order.
	spares  [][]int64
	transit []order
	lines   []subscription
}

// newOrders makes the orders, reading the shop, the parts, the arrays, the
// inventory, the power, the player's place and the tickets, and recording
// facts in log.
// @spec-link [[specification_sim_site_front]]
func newOrders(shop *Shop, parts *Parts, arrays *Arrays, inv *Inventory, power *Power, player *Player, tickets *Tickets, log *factLog) *Orders {
	return &Orders{shop: shop, parts: parts, arrays: arrays, inv: inv, power: power, player: player, tickets: tickets, log: log}
}

// hand takes what the orders read of the scenario and the boxes.
func (o *Orders) hand(sc *scenario.Scenario, bx *boxes.Fleet) {
	o.block, o.boxes = sc.Hardware, bx
	for _, sg := range sc.Customers.Segments {
		o.segmentIDs = append(o.segmentIDs, sg.ID)
	}
}

// buildSpares fills each site's shelf from the scenario's spares.
func (o *Orders) buildSpares() {
	o.spares = make([][]int64, len(o.block.Sites))
	for k, st := range o.block.Sites {
		o.spares[k] = make([]int64, o.shop.count())
		for _, sp := range st.Spares {
			m, _ := o.shop.ModelIndex(sp.Model)
			o.spares[k][m] = sp.Count
		}
	}
}

// SpareCount is site k's count of model m's spares, before any action takes
// one.
func (o *Orders) SpareCount(k, m int) int64 { return o.spares[k][m] }

// Shelf is site k's spares on its shelf, per model, by the model's index
// among the scenario's.
func (o *Orders) Shelf(k int) []int64 { return slices.Clone(o.spares[k]) }

// ComingLines are the lines subscribed and not yet installed, from their
// installation tick, in that order.
func (o *Orders) ComingLines() []ComingLine {
	lines := slices.Clone(o.lines)
	slices.SortStableFunc(lines, func(a, b subscription) int { return cmp.Compare(a.at, b.at) })
	out := make([]ComingLine, len(lines))
	for i, l := range lines {
		out[i] = ComingLine{Site: l.site, Label: o.shop.model(l.model).Label, Fee: l.fee, At: l.at}
	}
	return out
}

// Deliveries are the orders in transit, in placing order, then the lines
// subscribed and not yet installed, in subscribing order.
func (o *Orders) Deliveries() []Delivery {
	var out []Delivery
	for _, t := range o.transit {
		out = append(out, Delivery{Site: t.site, Model: o.shop.model(t.model).ID, Count: t.count, At: t.at})
	}
	for _, l := range o.lines {
		out = append(out, Delivery{Site: l.site, Model: o.shop.model(l.model).ID, Count: 1, At: l.at, Line: true})
	}
	return out
}

// PartFee is the monthly fee part i pays and whether it pays one: a line
// on a site that owns its network pays the price fixed when it was
// subscribed (its scenario model's for a line there at the start); a line
// on a shared site, which the rent covers, and any part bought once pay
// none.
// @spec-link [[rule_hardware_ledger_entry_kinds]]
func (o *Orders) PartFee(i int) (money.Amount, bool) {
	if !o.shop.kindOf(o.parts.Kind(i)).Terms().Monthly {
		return 0, false
	}
	if place, at := o.parts.placeOf(i); place == registry.PlaceSite && !o.power.FeedsGear(at) {
		return 0, false
	}
	if i >= o.parts.Fixed() {
		return o.parts.fee(i), true
	}
	return o.shop.model(o.parts.ModelOf(i)).Price, true
}

// Holds tells whether site k may hold a part of the model: never network
// gear on a site whose network is the landlord's; a box's housing (an
// enclosure) only on a site with a box it may house that has none (spec
// D495).
//
// @spec-link [[specification_part_kind_enclosure]]
func (o *Orders) Holds(k int, model string) bool {
	m, _ := o.shop.ModelIndex(model)
	kind := o.shop.model(m).Kind
	if o.shop.kindOf(kind).Installed().Housing {
		for i := range o.boxes.Count() {
			if o.power.Place(i) == k && o.Free(registry.TargetBox, i, kind) > 0 {
				return true
			}
		}
		return false
	}
	return o.block.Sites[k].Landlord == nil || !scenario.NetworkGear(kind)
}

// Stock is site k's spares of the model plus its orders in transit.
func (o *Orders) Stock(k int, model string) int64 {
	m, _ := o.shop.ModelIndex(model)
	n := o.spares[k][m]
	for _, t := range o.transit {
		if t.site == k && t.model == m {
			n += t.count
		}
	}
	return n
}

// Free is how many more parts of the part kind fit at a box or a site.
func (o *Orders) Free(kind registry.TargetKind, target int, partKind string) int {
	var place registry.PartPlace
	switch kind {
	case registry.TargetBox:
		if !o.parts.SiteBox(target) {
			return 0
		}
		place = registry.PlaceBox
	case registry.TargetSite:
		place = registry.PlaceSite
	default:
		return 0
	}
	inst := o.shop.kindOf(partKind).Installed()
	if inst.Place != place || (inst.Housing && !o.boxes.Profile(target).Housed) {
		return 0
	}
	return max(inst.Count.Max-o.placed(place, kind, target, partKind), 0)
}

// placed is how many parts of the part kind are at a box or a site, or on
// their way there: installed, subscribed (a line) or awaiting the player's
// arrival.
func (o *Orders) placed(place registry.PartPlace, kind registry.TargetKind, target int, partKind string) int {
	n := o.inv.countAt(place, target, partKind)
	for _, l := range o.lines {
		if place == registry.PlaceSite && l.site == target && o.shop.model(l.model).Kind == partKind {
			n++
		}
	}
	for _, a := range o.player.Waiting() {
		if m, ok := a.Params[registry.ParamModel]; ok && a.TargetKind == kind && a.Target == target {
			mi, _ := o.shop.ModelIndex(m.Text)
			if o.shop.model(mi).Kind == partKind {
				n++
			}
		}
	}
	return n
}

// OrderPart places an order of count parts of the model for site k at tick
// t, booked in the books, delivered after the shop's lead time.
// @spec-link [[rule_order_part_action]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]
func (o *Orders) OrderPart(k int, model string, count, t int64, b *books.Books) {
	m, _ := o.shop.ModelIndex(model)
	_, failures := b.Ledger().Purchase(t, model, o.shop.model(m).Label, o.shop.price(model), count)
	b.AddCash(failures)
	o.transit = append(o.transit, order{site: k, model: m, count: count, at: t + o.shop.leadTime(model)})
}

// SwapPart replaces part i by a spare of the model from its site's shelf
// at tick t, by the doer. Its facts: its box's equipment changed by the
// player's swap (a boot it starts is the player's), then the notice.
// @spec-link [[rule_swap_part_action]]
// @spec-link [[api_hardware_action_entries]]
func (o *Orders) SwapPart(i int, model, by string, t int64) {
	o.takeSpare(o.power.TargetSite(registry.TargetPart, i), model)
	o.arrays.ReplacePart(i, model, t, true)
	label := o.parts.Label(i)
	m := o.shop.model(o.parts.ModelOf(i))
	o.log.record(noticeFactOf(NoticePartSwapped, notice.Info, label+" swapped "+doerWords(by)+" ("+m.Label+").",
		o.partNoticeFields(i, notice.Field{Name: "model", Value: m.ID}, notice.Field{Name: "model_label", Value: m.Label}, notice.Field{Name: "by", Value: by})...))
}

// InstallSpare installs a spare of the model at tick t, by the doer.
// @spec-link [[rule_install_part_action]]
// @spec-link [[api_hardware_action_entries]]
func (o *Orders) InstallSpare(place registry.PartPlace, at int, model, by string, t int64) {
	k := at
	if place == registry.PlaceBox {
		k = o.power.Place(at)
	}
	o.takeSpare(k, model)
	i := o.InstallPart(o.NewPartID(), place, at, model, t)
	m := o.shop.model(o.parts.ModelOf(i))
	o.log.record(noticeFactOf(NoticePartInstalled, notice.Info, o.parts.Label(i)+" installed "+doerWords(by)+" ("+m.Label+").",
		o.partNoticeFields(i, notice.Field{Name: "model", Value: m.ID}, notice.Field{Name: "model_label", Value: m.Label}, notice.Field{Name: "by", Value: by})...))
}

// InstallPart adds a part of model at a place, a box or a site: installed
// at tick t, generation 0, its failure drawn from age 0, an internet line
// with its supplier. Its fact, in a box: the box's equipment changed.
func (o *Orders) InstallPart(id string, place registry.PartPlace, at int, model string, t int64) int {
	i := o.parts.install(id, place, at, model, t)
	if o.parts.Kind(i) == KindLine {
		o.tickets.addISP(o.parts.ModelOf(i))
	}
	return i
}

// SubscribeLine subscribes a line of the model at site k at tick t.
// @spec-link [[rule_install_part_action]]
func (o *Orders) SubscribeLine(k int, model string, t int64) {
	m, _ := o.shop.ModelIndex(model)
	o.lines = append(o.lines, subscription{site: k, model: m, fee: o.shop.price(model), at: t + o.shop.leadTime(model)})
}

// takeSpare takes a spare of the model from site k's shelf. The listing
// offered the action only with one, held for it.
func (o *Orders) takeSpare(k int, model string) {
	m, _ := o.shop.ModelIndex(model)
	n := &o.spares[k][m]
	if *n < 1 {
		panic(fmt.Sprintf("sim: no spare %s on site %s", model, o.block.Sites[k].ID))
	}
	*n--
}

// NewPartID is the id of a part installed in play: part-<n>, n the
// smallest from 1 that no box, segment, part or site has.
func (o *Orders) NewPartID() string {
	for n := 1; ; n++ {
		id := "part-" + strconv.Itoa(n)
		if _, ok := o.boxes.Index(id); ok {
			continue
		}
		if _, ok := o.parts.Index(id); ok {
			continue
		}
		if _, ok := o.power.SiteIndex(id); ok {
			continue
		}
		if !slices.Contains(o.segmentIDs, id) {
			return id
		}
	}
}

// partNoticeFields are a notice's fields naming part i: the part and its
// label, then more, then its box or its site.
// @spec-link [[rule_hardware_notice_kinds]]
func (o *Orders) partNoticeFields(i int, more ...notice.Field) []notice.Field {
	fs := append([]notice.Field{{Name: "part", Value: o.parts.ID(i)}, {Name: "part_label", Value: o.parts.Label(i)}}, more...)
	if place, at := o.parts.placeOf(i); place == registry.PlaceSite {
		return append(fs, notice.Field{Name: "site", Value: o.block.Sites[at].ID})
	} else {
		return append(fs, notice.Field{Name: "box", Value: o.boxes.ID(at)})
	}
}

// doerWords are the words naming a doer in a notice.
func doerWords(by string) string {
	switch by {
	case registry.DoerRemoteHands:
		return "by remote hands"
	case registry.DoerContractor:
		return "by the contractor"
	}
	return "by you"
}

// due appends the deliveries' instant when an order or a line falls due at t.
func (o *Orders) due(t int64, q []Instant) []Instant {
	if o.nextInstant() == t {
		q = append(q, Instant{Kind: InstantDelivery})
	}
	return q
}

// apply delivers what falls due at t: the orders, in placing order, each
// onto its site's shelf with parts_delivered; then the lines, in
// subscribing order, each installed by its provider with line_installed.
// @spec-link [[specification_spares_and_orders_state]]
func (o *Orders) apply(t int64) {
	transit := o.transit[:0]
	for _, d := range o.transit {
		if d.at != t {
			transit = append(transit, d)
			continue
		}
		o.spares[d.site][d.model] += d.count
		st := &o.block.Sites[d.site]
		m := o.shop.model(d.model)
		spares := "spares"
		if d.count == 1 {
			spares = "spare"
		}
		o.log.record(noticeFactOf(NoticePartsDelivered, notice.Info, fmt.Sprintf("%d %s delivered to %s: %s.", d.count, spares, st.Label, m.Label),
			notice.Field{Name: "site", Value: st.ID}, notice.Field{Name: "model", Value: m.ID}, notice.Field{Name: "model_label", Value: m.Label}, notice.Field{Name: "count", Value: strconv.FormatInt(d.count, 10)}))
	}
	o.transit = transit
	lines := o.lines[:0]
	var due []subscription
	for _, l := range o.lines {
		if l.at == t {
			due = append(due, l)
		} else {
			lines = append(lines, l)
		}
	}
	o.lines = lines
	// As an event installs a part: on a site, it changes no box.
	for _, l := range due {
		m := o.shop.model(l.model)
		i := o.InstallPart(o.NewPartID(), registry.PlaceSite, l.site, m.ID, t)
		o.parts.setFee(i, l.fee)
		o.log.record(noticeFactOf(NoticeLineInstalled, notice.Info, "The ISP installed "+o.parts.Label(i)+".",
			o.partNoticeFields(i, notice.Field{Name: "model", Value: m.ID}, notice.Field{Name: "model_label", Value: m.Label})...))
	}
}

// nextInstant is the earliest delivery of an order or a line, −1 for none.
func (o *Orders) nextInstant() int64 {
	next := int64(-1)
	for _, d := range o.transit {
		if next < 0 || d.at < next {
			next = d.at
		}
	}
	for _, l := range o.lines {
		if next < 0 || l.at < next {
			next = l.at
		}
	}
	return next
}

// project appends the spares, the orders in transit and the lines
// subscribed to the known-state projection p, each list prefixed with its
// length.
// @spec-link [[specification_known_hardware_projection]]
func (o *Orders) project(p []int64) []int64 {
	for _, shelf := range o.spares {
		p = append(p, shelf...)
	}
	p = append(p, int64(len(o.transit)))
	for _, d := range o.transit {
		p = append(p, int64(d.site), int64(d.model), d.count, d.at)
	}
	p = append(p, int64(len(o.lines)))
	for _, l := range o.lines {
		p = append(p, int64(l.site), int64(l.model), l.at)
	}
	return p
}

// encode writes the shelves and orders' part of the hardware section: per
// site in file order and per model in the block's order, its spares; then
// the orders in transit, length-prefixed, each its site, its model, its
// count and its delivery tick; then the lines subscribed, length-prefixed,
// each its site, its model, its fee and its installation tick.
// @spec-link [[specification_spares_and_orders_state]]
func (o *Orders) encode(e *codec.Encoder) {
	for _, shelf := range o.spares {
		for _, n := range shelf {
			e.Int(n)
		}
	}
	e.Int(int64(len(o.transit)))
	for _, d := range o.transit {
		e.Int(int64(d.site))
		e.Int(int64(d.model))
		e.Int(d.count)
		e.Int(d.at)
	}
	e.Int(int64(len(o.lines)))
	for _, l := range o.lines {
		e.Int(int64(l.site))
		e.Int(int64(l.model))
		e.Int(int64(l.fee))
		e.Int(l.at)
	}
}

// decode reads the shelves and orders at tick now, refusing a count, a
// site, a model, a fee or a tick out of range.
func (o *Orders) decode(d *codec.Decoder, now int64) {
	facts := o.shop.ModelFacts()
	for k := range o.spares {
		for m := range o.spares[k] {
			o.spares[k][m] = d.Int()
			if d.Err() == nil && (o.spares[k][m] < 0 || o.spares[k][m] > MaxStock || (o.spares[k][m] > 0 && !facts[m].Spare)) {
				d.Fail("%d spares of model %d on site %d", o.spares[k][m], m, k)
			}
		}
	}
	if !o.decodeOrderList(d, facts, now) {
		return
	}
	o.decodeLines(d, now)
}

// decodeOrderList reads the orders in transit. It reports false when
// decoding stopped before the list's end.
func (o *Orders) decodeOrderList(d *codec.Decoder, facts []registry.ModelFacts, now int64) bool {
	sites, models := int64(len(o.spares)), int64(o.shop.count())
	o.transit = nil
	n := d.Count(32)
	for range n {
		t := order{site: int(d.Int()), model: int(d.Int()), count: d.Int(), at: d.Int()}
		if d.Err() != nil {
			return false
		}
		if int64(t.site) < 0 || int64(t.site) >= sites || int64(t.model) < 0 || int64(t.model) >= models ||
			!facts[t.model].Spare || t.count < 1 || t.count > MaxOrder || t.at < now {
			d.Fail("an order of %d of model %d for site %d at %d", t.count, t.model, t.site, t.at)
			return false
		}
		o.transit = append(o.transit, t)
	}
	return true
}

// decodeLines reads the internet lines subscribed and not yet installed.
func (o *Orders) decodeLines(d *codec.Decoder, now int64) {
	sites, models := int64(len(o.spares)), int64(o.shop.count())
	o.lines = nil
	n := d.Count(32)
	for range n {
		l := subscription{site: int(d.Int()), model: int(d.Int()), fee: money.Amount(d.Int()), at: d.Int()}
		if d.Err() != nil {
			return
		}
		if int64(l.site) < 0 || int64(l.site) >= sites || int64(l.model) < 0 || int64(l.model) >= models ||
			o.shop.model(l.model).Kind != KindLine || l.fee < 0 || l.at < now {
			d.Fail("a line of model %d subscribed on site %d at %d", l.model, l.site, l.at)
			return
		}
		o.lines = append(o.lines, l)
	}
}
