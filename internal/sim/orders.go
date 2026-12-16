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
	"slices"
	"strconv"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim/books"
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
func (s *siteHardware) buildSpares() {
	hw := s.hw
	hw.spares = make([][]int64, len(s.block.Sites))
	for k, st := range s.block.Sites {
		hw.spares[k] = make([]int64, len(hw.models))
		for _, sp := range st.Spares {
			hw.spares[k][hw.modelAt[sp.Model]] = sp.Count
		}
	}
}

// Models are the scenario's hardware models, in the block's order, as the
// shop marks them now.
func (g *Game) Models() []registry.ModelFacts { return g.hardware.models() }

func (s *siteHardware) models() []registry.ModelFacts {
	hw := s.hw
	out := make([]registry.ModelFacts, len(hw.models))
	for i, m := range hw.models {
		k := s.partKind(m.Kind)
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
func (s *siteHardware) partKind(name string) registry.PartKind {
	e, err := s.partKinds.Lookup(name)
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
func (g *Game) Holds(k int, model string) bool { return g.hardware.holds(k, model) }

func (s *siteHardware) holds(k int, model string) bool {
	kind := s.hw.models[s.hw.modelAt[model]].Kind
	if s.partKind(kind).Installed().Housing {
		for i := range s.boxes.Count() {
			if s.place(i) == k && s.free(registry.TargetBox, i, kind) > 0 {
				return true
			}
		}
		return false
	}
	return s.block.Sites[k].Landlord == nil || !scenario.NetworkGear(kind)
}

// PartModel is the id of part i's current model.
func (g *Game) PartModel(i int) string {
	hw := g.hardware.hw
	return hw.models[hw.parts[i].model].ID
}

// Spares is site k's spares of the model less those the actions accepted
// for this tick, or waiting for the player's arrival, will take.
func (g *Game) Spares(k int, model string) int64 {
	s := &g.hardware
	m := s.hw.modelAt[model]
	n := s.hw.spares[k][m]
	take := func(impl registry.Action, tk registry.TargetKind, target int, p registry.Block) {
		if id, ok := g.takesSpare(impl, p); ok && id == model && s.targetSite(tk, target) == k {
			n--
		}
	}
	for i := range g.actions {
		if a := &g.actions[i]; a.route == routeHardware {
			take(a.impl, a.targetKind, a.target, a.Params)
		}
	}
	if tr := s.hw.trip; tr != nil {
		for _, a := range tr.then {
			take(g.actionImpl(a.kind), a.targetKind, a.target, a.params)
		}
	}
	return n
}

// Stock is site k's spares of the model plus its orders in transit.
func (g *Game) Stock(k int, model string) int64 { return g.hardware.stock(k, model) }

func (s *siteHardware) stock(k int, model string) int64 {
	m := s.hw.modelAt[model]
	n := s.hw.spares[k][m]
	for _, o := range s.hw.orders {
		if o.site == k && o.model == m {
			n += o.count
		}
	}
	return n
}

// Free is how many more parts of the part kind fit at a box or a site.
func (g *Game) Free(kind registry.TargetKind, target int, partKind string) int {
	return g.hardware.free(kind, target, partKind)
}

func (s *siteHardware) free(kind registry.TargetKind, target int, partKind string) int {
	hw := s.hw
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
	inst := s.partKind(partKind).Installed()
	if inst.Place != place || (inst.Housing && !s.boxes.Profile(target).Housed) {
		return 0
	}
	return max(inst.Count.Max-s.placed(place, kind, target, partKind), 0)
}

// placed is how many parts of the part kind are at a box or a site, or on
// their way there: installed, subscribed (a line) or awaiting the player's
// arrival.
func (s *siteHardware) placed(place registry.PartPlace, kind registry.TargetKind, target int, partKind string) int {
	hw := s.hw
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
	if tr := g.hardware.hw.trip; tr != nil {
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
	n := len(e.g.hardware.Facts())
	e.g.hardware.orderPart(k, model, count, e.g.tick, &e.g.books)
	e.g.afterSite(n)
}

// orderPart places an order of count parts of the model for site k at tick
// t, booked in the books, delivered after the shop's lead time.
func (s *siteHardware) orderPart(k int, model string, count, t int64, b *books.Books) {
	hw := s.hw
	m := hw.modelAt[model]
	sm := s.shopModelAt(model)
	_, failures := b.Ledger().Purchase(t, model, hw.models[m].Label, sm.price, count)
	b.AddCash(failures)
	hw.orders = append(hw.orders, order{site: k, model: m, count: count, at: t + sm.leadTime})
}

// SwapPart replaces part i by a spare of the model from its site's shelf.
func (e *entryGame) SwapPart(i int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.swapPart(i, model, by, e.g.tick)
	e.g.afterSite(n)
}

// swapPart replaces part i by a spare of the model from its site's shelf
// at tick t, by the doer. Its facts: its box's equipment changed by the
// player's swap (a boot it starts is the player's), then the notice.
func (s *siteHardware) swapPart(i int, model, by string, t int64) {
	s.takeSpare(s.targetSite(registry.TargetPart, i), model)
	p := &s.hw.parts[i]
	s.replacePart(i, model, t, true)
	label := s.partLabel(i)
	m := &s.hw.models[p.model]
	s.facts = append(s.facts, noticeFactOf(NoticePartSwapped, Info, label+" swapped "+doerWords(by)+" ("+m.Label+").",
		s.partNoticeFields(i, Field{Name: "model", Value: m.ID}, Field{Name: "model_label", Value: m.Label}, Field{Name: "by", Value: by})...))
}

// InstallSpare installs a spare of the model from the shelf of the site
// of the place, a site box or a site, under a new id.
func (e *entryGame) InstallSpare(place registry.PartPlace, at int, model, by string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.installSpare(place, at, model, by, e.g.tick)
	e.g.afterSite(n)
}

// installSpare installs a spare of the model at tick t, by the doer.
func (s *siteHardware) installSpare(place registry.PartPlace, at int, model, by string, t int64) {
	k := at
	if place == registry.PlaceBox {
		k = s.place(at)
	}
	s.takeSpare(k, model)
	i := s.installPart(s.newPartID(), place, at, model, t)
	m := &s.hw.models[s.hw.parts[i].model]
	s.facts = append(s.facts, noticeFactOf(NoticePartInstalled, Info, s.partLabel(i)+" installed "+doerWords(by)+" ("+m.Label+").",
		s.partNoticeFields(i, Field{Name: "model", Value: m.ID}, Field{Name: "model_label", Value: m.Label}, Field{Name: "by", Value: by})...))
}

// SubscribeLine subscribes a line of the model at site k: its fee the
// shop's price now, installed by its provider after the shop's lead time.
func (e *entryGame) SubscribeLine(k int, model string) {
	n := len(e.g.hardware.Facts())
	e.g.hardware.subscribeLine(k, model, e.g.tick)
	e.g.afterSite(n)
}

// subscribeLine subscribes a line of the model at site k at tick t.
func (s *siteHardware) subscribeLine(k int, model string, t int64) {
	sm := s.shopModelAt(model)
	s.hw.lines = append(s.hw.lines, subscription{site: k, model: s.hw.modelAt[model], fee: sm.price, at: t + sm.leadTime})
}

// takeSpare takes a spare of the model from site k's shelf. The listing
// offered the action only with one, held for it.
func (s *siteHardware) takeSpare(k int, model string) {
	n := &s.hw.spares[k][s.hw.modelAt[model]]
	if *n < 1 {
		panic(fmt.Sprintf("sim: no spare %s on site %s", model, s.block.Sites[k].ID))
	}
	*n--
}

// newPartID is the id of a part installed in play: part-<n>, n the
// smallest from 1 that no box, segment, part or site has.
func (s *siteHardware) newPartID() string {
	for n := 1; ; n++ {
		id := "part-" + strconv.Itoa(n)
		if _, ok := s.boxes.Index(id); ok {
			continue
		}
		if _, ok := s.hw.partByID[id]; ok {
			continue
		}
		if _, ok := s.siteIndex(id); ok {
			continue
		}
		if !slices.Contains(s.segmentIDs, id) {
			return id
		}
	}
}

// partNoticeFields are a notice's fields naming part i: the part and its
// label, then more, then its box or its site.
func (s *siteHardware) partNoticeFields(i int, more ...Field) []Field {
	p := &s.hw.parts[i]
	fs := append([]Field{{Name: "part", Value: p.id}, {Name: "part_label", Value: s.partLabel(i)}}, more...)
	if p.place == registry.PlaceSite {
		return append(fs, Field{Name: "site", Value: s.block.Sites[p.at].ID})
	}
	return append(fs, Field{Name: "box", Value: s.boxes.ID(p.at)})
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

func dueDeliveries(s *siteHardware, t int64, q []entry) []entry {
	if nextDelivery(s) == t {
		q = append(q, entry{kind: entryDelivery})
	}
	return q
}

// applyDeliveries delivers what falls due at t: the orders, in placing
// order, each onto its site's shelf with parts_delivered; then the lines,
// in subscribing order, each installed by its provider with
// line_installed.
func applyDeliveries(s *siteHardware, t, _ int64) {
	hw := s.hw
	orders := hw.orders[:0]
	for _, o := range hw.orders {
		if o.at != t {
			orders = append(orders, o)
			continue
		}
		hw.spares[o.site][o.model] += o.count
		st := &s.block.Sites[o.site]
		m := &hw.models[o.model]
		spares := "spares"
		if o.count == 1 {
			spares = "spare"
		}
		s.facts = append(s.facts, noticeFactOf(NoticePartsDelivered, Info, fmt.Sprintf("%d %s delivered to %s: %s.", o.count, spares, st.Label, m.Label),
			Field{Name: "site", Value: st.ID}, Field{Name: "model", Value: m.ID}, Field{Name: "model_label", Value: m.Label}, Field{Name: "count", Value: intText(o.count)}))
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
	// As an event installs a part: on a site, it changes no box.
	for _, l := range due {
		m := &hw.models[l.model]
		i := s.installPart(s.newPartID(), registry.PlaceSite, l.site, m.ID, t)
		hw.parts[i].fee = l.fee
		s.facts = append(s.facts, noticeFactOf(NoticeLineInstalled, Info, "The ISP installed "+s.partLabel(i)+".",
			s.partNoticeFields(i, Field{Name: "model", Value: m.ID}, Field{Name: "model_label", Value: m.Label})...))
	}
}

func nextDelivery(s *siteHardware) int64 {
	next := int64(-1)
	for _, o := range s.hw.orders {
		if next < 0 || o.at < next {
			next = o.at
		}
	}
	for _, l := range s.hw.lines {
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
func (s *siteHardware) encodeOrders(e *encoder) {
	hw := s.hw
	for _, shelf := range hw.spares {
		for _, n := range shelf {
			e.Int(n)
		}
	}
	e.Int(int64(len(hw.orders)))
	for _, o := range hw.orders {
		e.Int(int64(o.site))
		e.Int(int64(o.model))
		e.Int(o.count)
		e.Int(o.at)
	}
	e.Int(int64(len(hw.lines)))
	for _, l := range hw.lines {
		e.Int(int64(l.site))
		e.Int(int64(l.model))
		e.Int(int64(l.fee))
		e.Int(l.at)
	}
}

// decodeOrders reads the shelves and orders at tick now, refusing a count,
// a site, a model, a fee or a tick out of range.
func (s *siteHardware) decodeOrders(d *decoder, now int64) {
	hw := s.hw
	facts := s.models()
	for k := range hw.spares {
		for m := range hw.spares[k] {
			hw.spares[k][m] = d.Int()
			if d.Err() == nil && (hw.spares[k][m] < 0 || hw.spares[k][m] > MaxStock || (hw.spares[k][m] > 0 && !facts[m].Spare)) {
				d.Fail("%d spares of model %d on site %d", hw.spares[k][m], m, k)
			}
		}
	}
	if !s.decodeOrderList(d, facts, now) {
		return
	}
	s.decodeLines(d, now)
}

// decodeOrderList reads the orders in transit. It reports false when
// decoding stopped before the list's end.
func (s *siteHardware) decodeOrderList(d *decoder, facts []registry.ModelFacts, now int64) bool {
	hw := s.hw
	sites, models := int64(len(hw.spares)), int64(len(hw.models))
	hw.orders = nil
	n := d.Count(32)
	for range n {
		o := order{site: int(d.Int()), model: int(d.Int()), count: d.Int(), at: d.Int()}
		if d.Err() != nil {
			return false
		}
		if int64(o.site) < 0 || int64(o.site) >= sites || int64(o.model) < 0 || int64(o.model) >= models ||
			!facts[o.model].Spare || o.count < 1 || o.count > MaxOrder || o.at < now {
			d.Fail("an order of %d of model %d for site %d at %d", o.count, o.model, o.site, o.at)
			return false
		}
		hw.orders = append(hw.orders, o)
	}
	return true
}

// decodeLines reads the internet lines subscribed and not yet installed.
func (s *siteHardware) decodeLines(d *decoder, now int64) {
	hw := s.hw
	sites, models := int64(len(hw.spares)), int64(len(hw.models))
	hw.lines = nil
	n := d.Count(32)
	for range n {
		l := subscription{site: int(d.Int()), model: int(d.Int()), fee: money.Amount(d.Int()), at: d.Int()}
		if d.Err() != nil {
			return
		}
		if int64(l.site) < 0 || int64(l.site) >= sites || int64(l.model) < 0 || int64(l.model) >= models ||
			hw.models[l.model].Kind != kindLine || l.fee < 0 || l.at < now {
			d.Fail("a line of model %d subscribed on site %d at %d", l.model, l.site, l.at)
			return
		}
		hw.lines = append(hw.lines, l)
	}
}
