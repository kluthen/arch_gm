package sim

// @spec-link [[specification_spares_and_orders_state]]
// @spec-link [[rule_order_part_action]]
// @spec-link [[rule_swap_part_action]]
// @spec-link [[specification_known_hardware_projection]]
// @spec-link [[rule_install_part_action]]
// @spec-link [[rule_hardware_notice_kinds]]
// @spec-link [[rule_hardware_ledger_entry_kinds]]
// @spec-link [[api_hardware_action_entries]]
// @spec-link [[req_hardware_repairs]]

import (
	"fmt"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// The notices of orders, swaps and installs.
const (
	NoticePartsDelivered NoticeKind = "parts_delivered"
	NoticePartSwapped    NoticeKind = "part_swapped"
	NoticePartInstalled  NoticeKind = "part_installed"
	NoticeLineInstalled  NoticeKind = "line_installed"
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

// buildSpares fills each site's shelf from the scenario's spares.
func (g *Game) buildSpares() {
	hw := g.hw
	hw.spares = make([][]int64, len(g.sc.Hardware.Sites))
	for k, st := range g.sc.Hardware.Sites {
		hw.spares[k] = make([]int64, len(hw.models))
		for _, sp := range st.Spares {
			hw.spares[k][hw.modelAt[sp.Model]] = sp.Count
		}
	}
}

// Models are the scenario's hardware models, in the block's order, as the
// shop marks them now.
func (g *Game) Models() []registry.ModelFacts {
	hw := g.hw
	out := make([]registry.ModelFacts, len(hw.models))
	for i, m := range hw.models {
		k := g.partKind(m.Kind)
		place := k.Installed().Place
		f := registry.ModelFacts{ID: m.ID, Kind: m.Kind, Place: place, Monthly: k.Terms().Monthly,
			Shown: shopMarks[hw.shop[i].mark] == scenario.ShopShown}
		f.Spare = place != registry.PlaceNone && !f.Monthly
		if m.Disk != nil {
			f.CapacityGB = m.Disk.CapacityGB
		}
		out[i] = f
	}
	return out
}

// partKind is the part kind of that name; the scenario's checks made it one.
func (g *Game) partKind(name string) registry.PartKind {
	e, err := g.set.PartKinds.Lookup(name)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Impl
}

// Holds tells whether site k may hold a part of the model: never network
// gear on a site whose network is the landlord's; a box's housing (an
// enclosure) only on a site with a box it may house that has none (spec
// D495).
//
// @spec-link [[specification_part_kind_enclosure]]
func (g *Game) Holds(k int, model string) bool {
	kind := g.hw.models[g.hw.modelAt[model]].Kind
	if g.partKind(kind).Installed().Housing {
		for i := range g.boxes {
			if g.hw.siteOf[i] == k && g.Free(registry.TargetBox, i, kind) > 0 {
				return true
			}
		}
		return false
	}
	return g.sc.Hardware.Sites[k].Landlord == nil || !scenario.NetworkGear(kind)
}

// PartModel is the id of part i's current model.
func (g *Game) PartModel(i int) string { return g.hw.models[g.hw.parts[i].model].ID }

// Spares is site k's spares of the model less those the actions accepted
// for this tick, or waiting for the player's arrival, will take.
func (g *Game) Spares(k int, model string) int64 {
	m := g.hw.modelAt[model]
	n := g.hw.spares[k][m]
	take := func(impl registry.Action, tk registry.TargetKind, target int, p registry.Block) {
		if id, ok := g.takesSpare(impl, p); ok && id == model && g.targetSite(tk, target) == k {
			n--
		}
	}
	for i := range g.actions {
		if a := &g.actions[i]; a.route == routeHardware {
			take(a.impl, a.targetKind, a.target, a.Params)
		}
	}
	if tr := g.hw.trip; tr != nil {
		for _, a := range tr.then {
			take(g.actionImpl(a.kind), a.targetKind, a.target, a.params)
		}
	}
	return n
}

// Stock is site k's spares of the model plus its orders in transit.
func (g *Game) Stock(k int, model string) int64 {
	m := g.hw.modelAt[model]
	n := g.hw.spares[k][m]
	for _, o := range g.hw.orders {
		if o.site == k && o.model == m {
			n += o.count
		}
	}
	return n
}

// Free is how many more parts of the part kind fit at a box or a site.
func (g *Game) Free(kind registry.TargetKind, target int, partKind string) int {
	hw := g.hw
	var place registry.PartPlace
	switch kind {
	case registry.TargetBox:
		if hw.array[target] < 0 {
			return 0
		}
		place = registry.PlaceBox
	case registry.TargetSite:
		place = registry.PlaceSite
	default:
		return 0
	}
	inst := g.partKind(partKind).Installed()
	if inst.Place != place || (inst.Housing && !g.boxes[target].prof.Housed) {
		return 0
	}
	return max(inst.Count.Max-g.placed(place, kind, target, partKind), 0)
}

// placed is how many parts of the part kind are at a box or a site, or on
// their way there: installed, subscribed (a line) or awaiting the player's
// arrival.
func (g *Game) placed(place registry.PartPlace, kind registry.TargetKind, target int, partKind string) int {
	hw := g.hw
	n := 0
	for _, p := range hw.parts {
		if p.place == place && p.at == target && p.kind == partKind {
			n++
		}
	}
	for _, l := range hw.lines {
		if place == registry.PlaceSite && l.site == target && hw.models[l.model].Kind == partKind {
			n++
		}
	}
	if tr := hw.trip; tr != nil {
		for _, a := range tr.then {
			if m, ok := a.params[registry.ParamModel]; ok && a.targetKind == kind && a.target == target &&
				hw.models[hw.modelAt[m.Text]].Kind == partKind {
				n++
			}
		}
	}
	return n
}

// Awaiting tells whether an action on the target waits for the player's
// arrival.
func (g *Game) Awaiting(kind registry.TargetKind, target int) bool {
	if tr := g.hw.trip; tr != nil {
		for _, a := range tr.then {
			if a.targetKind == kind && a.target == target {
				return true
			}
		}
	}
	return false
}

// handsBy is the doer of a hardware action with its parameters, and
// whether it needs one: it takes ParamBy, and its model does not make it
// hands-free (a line).
func (g *Game) handsBy(impl registry.Action, p registry.Block) (string, bool) {
	by, ok := p[registry.ParamBy]
	if !ok {
		return "", false
	}
	if ma, model := impl.(registry.ModelAction); model && ma.HandsFree(g, p) {
		return "", false
	}
	return by.Text, true
}

// takesSpare tells whether a hardware action with its parameters takes a
// spare from its target's site, and of which model: one needing hands
// with a model.
func (g *Game) takesSpare(impl registry.Action, p registry.Block) (string, bool) {
	if _, hands := g.handsBy(impl, p); !hands {
		return "", false
	}
	m, ok := p[registry.ParamModel]
	return m.Text, ok
}

// actionImpl is the registered action of that kind.
func (g *Game) actionImpl(kind string) registry.Action {
	e, err := g.set.Actions.Lookup(kind)
	if err != nil {
		panic(fmt.Sprintf("sim: %v", err))
	}
	return e.Impl
}

// OrderPart places an order of count parts of the model for site k.
func (e *entryGame) OrderPart(k int, model string, count int64) {
	g := e.g
	hw := g.hw
	m := hw.modelAt[model]
	sm := g.shopModelAt(model)
	_, failures := g.ledger.Purchase(g.tick, model, hw.models[m].Label, sm.price, count)
	g.cash.add(failures)
	hw.orders = append(hw.orders, order{site: k, model: m, count: count, at: g.tick + sm.leadTime})
	g.planHardware()
}

// SwapPart replaces part i by a spare of the model from its site's shelf.
func (e *entryGame) SwapPart(i int, model, by string) {
	g := e.g
	g.takeSpare(g.targetSite(registry.TargetPart, i), model)
	p := &g.hw.parts[i]
	box, gen := -1, int64(0)
	if p.place != registry.PlaceSite {
		box, gen = p.at, g.boxes[p.at].gen
	}
	g.replacePart(i, model)
	if box >= 0 {
		g.markPlayerBoot(box, gen)
	}
	label := g.partLabel(i)
	m := &g.hw.models[p.model]
	g.notify(NoticePartSwapped, Info, label+" swapped "+doerWords(by)+" ("+m.Label+").",
		g.partNoticeFields(i, Field{"model", m.ID}, Field{"model_label", m.Label}, Field{"by", by})...)
}

// InstallSpare installs a spare of the model from the shelf of the site
// of the place, a site box or a site, under a new id.
func (e *entryGame) InstallSpare(place registry.PartPlace, at int, model, by string) {
	g := e.g
	k := at
	if place == registry.PlaceBox {
		k = g.hw.siteOf[at]
	}
	g.takeSpare(k, model)
	i := g.installPart(g.newPartID(), place, at, model)
	m := &g.hw.models[g.hw.parts[i].model]
	g.notify(NoticePartInstalled, Info, g.partLabel(i)+" installed "+doerWords(by)+" ("+m.Label+").",
		g.partNoticeFields(i, Field{"model", m.ID}, Field{"model_label", m.Label}, Field{"by", by})...)
}

// SubscribeLine subscribes a line of the model at site k: its fee the
// shop's price now, installed by its provider after the shop's lead time.
func (e *entryGame) SubscribeLine(k int, model string) {
	g := e.g
	sm := g.shopModelAt(model)
	g.hw.lines = append(g.hw.lines, subscription{site: k, model: g.hw.modelAt[model], fee: sm.price, at: g.tick + sm.leadTime})
	g.planHardware()
}

// takeSpare takes a spare of the model from site k's shelf. The listing
// offered the action only with one, held for it.
func (g *Game) takeSpare(k int, model string) {
	s := &g.hw.spares[k][g.hw.modelAt[model]]
	if *s < 1 {
		panic(fmt.Sprintf("sim: no spare %s on site %s", model, g.sc.Hardware.Sites[k].ID))
	}
	*s--
}

// newPartID is the id of a part installed in play: part-<n>, n the
// smallest from 1 that no box, segment, part or site has.
func (g *Game) newPartID() string {
	for n := 1; ; n++ {
		id := "part-" + strconv.Itoa(n)
		if _, ok := g.boxByID[id]; ok {
			continue
		}
		if _, ok := g.hw.partByID[id]; ok {
			continue
		}
		if _, ok := g.siteIndex(id); ok {
			continue
		}
		taken := false
		for _, s := range g.sc.Customers.Segments {
			taken = taken || s.ID == id
		}
		if !taken {
			return id
		}
	}
}

// partNoticeFields are a notice's fields naming part i: the part and its
// label, then more, then its box or its site.
func (g *Game) partNoticeFields(i int, more ...Field) []Field {
	p := &g.hw.parts[i]
	fs := append([]Field{{"part", p.id}, {"part_label", g.partLabel(i)}}, more...)
	if p.place == registry.PlaceSite {
		return append(fs, Field{"site", g.sc.Hardware.Sites[p.at].ID})
	}
	return append(fs, Field{"box", g.boxes[p.at].id})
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

func dueDeliveries(g *Game, t int64, q []entry) []entry {
	if nextDelivery(g) == t {
		q = append(q, entry{class: classCompletion, seq: g.hardwareSeq(rankDelivery), gen: 0})
	}
	return q
}

// applyDeliveries delivers what falls due at t: the orders, in placing
// order, each onto its site's shelf with parts_delivered; then the lines,
// in subscribing order, each installed by its provider with
// line_installed.
func applyDeliveries(g *Game, t, _ int64) {
	hw := g.hw
	orders := hw.orders[:0]
	for _, o := range hw.orders {
		if o.at != t {
			orders = append(orders, o)
			continue
		}
		hw.spares[o.site][o.model] += o.count
		st := &g.sc.Hardware.Sites[o.site]
		m := &hw.models[o.model]
		spares := "spares"
		if o.count == 1 {
			spares = "spare"
		}
		g.notify(NoticePartsDelivered, Info, fmt.Sprintf("%d %s delivered to %s: %s.", o.count, spares, st.Label, m.Label),
			Field{"site", st.ID}, Field{"model", m.ID}, Field{"model_label", m.Label}, Field{"count", intText(o.count)})
	}
	hw.orders = orders
	lines := hw.lines[:0]
	var due []subscription
	for _, l := range hw.lines {
		if l.at == t {
			due = append(due, l)
		} else {
			lines = append(lines, l)
		}
	}
	hw.lines = lines
	// Through the game's surface, as an event installs a part.
	var eg registry.Game = &entryGame{g: g}
	for _, l := range due {
		m := &hw.models[l.model]
		i := eg.InstallPart(g.newPartID(), registry.PlaceSite, l.site, m.ID)
		hw.parts[i].fee = l.fee
		g.notify(NoticeLineInstalled, Info, "The ISP installed "+g.partLabel(i)+".",
			g.partNoticeFields(i, Field{"model", m.ID}, Field{"model_label", m.Label})...)
	}
}

func nextDelivery(g *Game) int64 {
	next := int64(-1)
	for _, o := range g.hw.orders {
		if next < 0 || o.at < next {
			next = o.at
		}
	}
	for _, l := range g.hw.lines {
		if next < 0 || l.at < next {
			next = l.at
		}
	}
	return next
}

// encodeOrders writes the shelves and orders' part of the hardware
// section: per site in file order and per model in the block's order, its
// spares; then the orders in transit, length-prefixed, each its site, its
// model, its count and its delivery tick; then the lines subscribed,
// length-prefixed, each its site, its model, its fee and its installation
// tick.
func (g *Game) encodeOrders(e *encoder) {
	hw := g.hw
	for _, shelf := range hw.spares {
		for _, n := range shelf {
			e.int(n)
		}
	}
	e.int(int64(len(hw.orders)))
	for _, o := range hw.orders {
		e.int(int64(o.site))
		e.int(int64(o.model))
		e.int(o.count)
		e.int(o.at)
	}
	e.int(int64(len(hw.lines)))
	for _, l := range hw.lines {
		e.int(int64(l.site))
		e.int(int64(l.model))
		e.int(int64(l.fee))
		e.int(l.at)
	}
}

// decodeOrders reads the shelves and orders, refusing a count, a site, a
// model, a fee or a tick out of range.
func (g *Game) decodeOrders(d *decoder) {
	hw := g.hw
	facts := g.Models()
	for k := range hw.spares {
		for m := range hw.spares[k] {
			hw.spares[k][m] = d.int()
			if d.err == nil && (hw.spares[k][m] < 0 || hw.spares[k][m] > MaxStock || (hw.spares[k][m] > 0 && !facts[m].Spare)) {
				d.fail("%d spares of model %d on site %d", hw.spares[k][m], m, k)
			}
		}
	}
	if !g.decodeOrderList(d, facts) {
		return
	}
	g.decodeLines(d)
}

// decodeOrderList reads the orders in transit. It reports false when
// decoding stopped before the list's end.
func (g *Game) decodeOrderList(d *decoder, facts []registry.ModelFacts) bool {
	hw := g.hw
	sites, models := int64(len(hw.spares)), int64(len(hw.models))
	hw.orders = nil
	n := d.count(32)
	for range n {
		o := order{site: int(d.int()), model: int(d.int()), count: d.int(), at: d.int()}
		if d.err != nil {
			return false
		}
		if int64(o.site) < 0 || int64(o.site) >= sites || int64(o.model) < 0 || int64(o.model) >= models ||
			!facts[o.model].Spare || o.count < 1 || o.count > MaxOrder || o.at < g.tick {
			d.fail("an order of %d of model %d for site %d at %d", o.count, o.model, o.site, o.at)
			return false
		}
		hw.orders = append(hw.orders, o)
	}
	return true
}

// decodeLines reads the internet lines subscribed and not yet installed.
func (g *Game) decodeLines(d *decoder) {
	hw := g.hw
	sites, models := int64(len(hw.spares)), int64(len(hw.models))
	hw.lines = nil
	n := d.count(32)
	for range n {
		l := subscription{site: int(d.int()), model: int(d.int()), fee: money.Amount(d.int()), at: d.int()}
		if d.err != nil {
			return
		}
		if int64(l.site) < 0 || int64(l.site) >= sites || int64(l.model) < 0 || int64(l.model) >= models ||
			hw.models[l.model].Kind != kindLine || l.fee < 0 || l.at < g.tick {
			d.fail("a line of model %d subscribed on site %d at %d", l.model, l.site, l.at)
			return
		}
		hw.lines = append(hw.lines, l)
	}
}
