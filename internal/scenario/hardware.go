package scenario

// @spec-link [[req_sites]]

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Hardware is the scenario's hardware block (MS v0.4 §7.4): the failure
// preset, what is disclosed to the player, where the player starts, the
// part models it uses, resolved, and its sites.
// @spec-link [[specification_scenario_hardware_resolution]]
type Hardware struct {
	Preset   string   // hardware.PresetModern by default
	Disclose []string // the disclosure keys beyond the default; nil by default
	PlayerAt string   // a site id, or PlayerElsewhere (the default)
	// Models are the models the scenario uses, each resolved in full: the
	// catalogue's data, then the scenario's overrides. Nothing in them
	// refers back to the catalogue.
	Models []PartModel
	Sites  []Site
}

// PlayerElsewhere is player_at's default: the player on no site.
const PlayerElsewhere = "elsewhere"

// DiscloseFailureCurve is the disclosure key that shows each model's curve
// for the preset (rule_failure_curve_disclosure).
const DiscloseFailureCurve = "failure_curve"

// The shop's marks (MS v0.4 §11): a model or a size without one is not
// marked, which for a model is shown.
const (
	ShopShown  = "shown"
	ShopMore   = "more"
	ShopHidden = "hidden"
)

// PartModel is a part model as the scenario uses it, resolved, with its
// shop mark and reason when the scenario gives them.
type PartModel struct {
	hardware.Model
	Shop   string // more or hidden; empty when not given or shown
	Reason string // empty when not given
}

// Site is a site (MS v0.4 §6.2), every default filled in.
type Site struct {
	ID    string
	Kind  string // a site kind
	Label string
	// UTCOffset is the site's local time, in whole minutes east of UTC.
	UTCOffset     int
	BusinessHours Hours
	Travel        Travel
	// RemoteHands and Contractor are their cost per intervention, nil when
	// the site has none.
	RemoteHands *money.Amount
	Contractor  *money.Amount
	// Landlord is a shared site's landlord, its default filled in; nil on a
	// site whose kind owns its network.
	Landlord *Landlord
	Parts    []Part  // the site's switches, lines and UPS; nil for none
	Spares   []Spare // in model id order; nil for none
	// Sensors are the hardware sensors that cover the site, their registry
	// names in file order; nil for none.
	Sensors []string
}

// Hours is a site's business hours, Monday to Friday, in minutes after
// local midnight.
type Hours struct {
	From, To int
}

// DefaultBusinessHours are 09:00 to 18:00.
var DefaultBusinessHours = Hours{From: 9 * 60, To: 18 * 60}

// Travel is the time and cost of going to a site, from anywhere.
type Travel struct {
	Time time.Duration
	Cost money.Amount
}

// Landlord is the landlord of shared premises, as a supplier.
type Landlord struct {
	Label  string
	Repair hardware.Clock
}

// DefaultLandlordRepair is the landlord's repair clock by default: next
// business day.
var DefaultLandlordRepair = hardware.Clock{Clock: "business", Hours: 9}

// defaultLandlord is the landlord of a shared site labelled label.
func defaultLandlord(label string) Landlord {
	return Landlord{Label: label + "'s landlord", Repair: DefaultLandlordRepair}
}

// Spare is a site's spares of one model.
type Spare struct {
	Model string
	Count int64
}

// Part is one installed part: a disk, a power supply, a site's switch,
// line or UPS.
type Part struct {
	ID    string
	Model string // a model listed in hardware.models
	// Installed is at or before the start; the start by default.
	Installed time.Time
}

// BoxHardware is a site box's hardware (MS v0.4 §6.3).
type BoxHardware struct {
	Array Array
	PSUs  []Part
	// Enclosure is the housing of an object storage box on a site (a NAS,
	// MS v0.5 §20), nil for any other box.
	Enclosure *Part
	// Removable are a site box's removable disks (MS v0.5 §14.3), at most
	// 8; nil for none.
	Removable []Part
	// Support is the box's support contract model, empty for none.
	Support       string
	ReinstallTime time.Duration
}

// Array is a box's disk array: its level and its disks.
type Array struct {
	Level string // an array level
	Disks []Part
}

// The typed fields of the hardware block, declared as registry parameters
// so that the decoder checks them and the schema describes them.
var (
	pPreset = registry.Param{Name: "preset", Type: registry.Enum, Values: []string{hardware.PresetModern, hardware.PresetHarsh},
		Default: hardware.PresetModern, Doc: "Which failure curve of every model the game draws from."}
	pDisclose = registry.Param{Name: "disclose", Type: registry.List, Elem: &registry.Param{Type: registry.Enum, Values: []string{DiscloseFailureCurve}},
		Doc: "What the player is shown beyond the default: failure_curve shows each model's curve for the preset."}
	pPlayerAt = registry.Param{Name: "player_at", Type: registry.Identifier, Default: PlayerElsewhere,
		Doc: "Where the player is at the start: a site's id, or elsewhere."}
	pUse = registry.Param{Name: "use", Type: registry.Text,
		Doc: "A catalogue model's id: the model, with any field given beside use overriding the catalogue's for this scenario."}
	pShop = registry.Param{Name: "shop", Type: registry.Enum, Values: []string{ShopShown, ShopMore, ShopHidden},
		Doc: "The shop's mark: shown (orderable), more (under more, with the reason, not orderable) or hidden (until unlocked)."}
	pReason = registry.Param{Name: "reason", Type: registry.Text, Doc: "Why it cannot be bought, shown under more."}
	pModel  = registry.Param{Name: "model", Type: registry.Text, Required: true, Doc: "A model listed in hardware.models."}

	pUTCOffset = registry.Param{Name: "utc_offset", Type: registry.UTCOffset, Required: true, Doc: "The site's local time."}
	pSpare     = registry.Param{Name: "count", Type: registry.Integer, Min: "0", Max: "20", Required: true, Doc: "Spares of the model at the site."}
	pPSUs      = registry.Param{Name: "psus", Type: registry.List, Fields: partSpec, MinItems: 1, MaxItems: 2, Required: true,
		Doc: "The box's power supplies, 1 or 2."}
	pDisks = registry.Param{Name: "disks", Type: registry.List, Fields: partSpec, MinItems: 1, MaxItems: 8, Required: true,
		Doc: "The array's disks, as many as its level holds."}
	pSupport   = registry.Param{Name: "support", Type: registry.Text, Doc: "A support_contract model listed in hardware.models, or absent."}
	pEnclosure = registry.Param{Name: "enclosure", Type: registry.Record, Fields: partSpec,
		Doc: "A NAS's enclosure, an enclosure model listed in hardware.models: required on an object storage box, refused on any other."}
	pRemovable = registry.Param{Name: "removable_disks", Type: registry.List, Fields: partSpec, MaxItems: 8,
		Doc: "The box's removable disks, removable_disk models listed in hardware.models: a backup's target removable.<box>, at most 8."}
	pReinstall = registry.Param{Name: "reinstall_time", Type: registry.Duration, Unit: "s", Min: "10m", Max: "7d", Default: "4h",
		Doc: "How long reinstalling takes after a lost array."}

	partSpec = registry.Spec{
		{Name: "id", Type: registry.Identifier, Required: true, Doc: "The part's id, unique beside box and segment ids."},
		pModel,
		{Name: "installed", Type: registry.Instant, Doc: "When it was installed, at or before the start; the start (new) by default."},
	}
	hoursSpec = registry.Spec{
		{Name: "from", Type: registry.Text, Required: true, Doc: "Local HH:MM."},
		{Name: "to", Type: registry.Text, Required: true, Doc: "Local HH:MM, after from."},
	}
	travelSpec = registry.Spec{
		{Name: "time", Type: registry.Duration, Unit: "s", Min: "1m", Max: "7d", Required: true, Doc: "From wherever the player is to the site."},
		{Name: "cost", Type: registry.Money, Min: "0", Max: "1000000", Required: true, Doc: "The trip's cost."},
	}
	costSpec = registry.Spec{
		{Name: "cost", Type: registry.Money, Min: "0", Max: "1000000", Required: true, Doc: "Per intervention."},
	}
	landlordSpec = registry.Spec{
		{Name: "label", Type: registry.Text, Doc: "The landlord's name; \"<site label>'s landlord\" by default."},
		{Name: "repair", Type: registry.Record, Doc: "The landlord's repair clock; {business, 9} by default.", Fields: clockSpec},
	}
	clockSpec = registry.Spec{
		{Name: "clock", Type: registry.Enum, Values: []string{"business", "always"}, Required: true,
			Doc: "business counts the site's business hours, Monday to Friday; always counts every hour."},
		{Name: "hours", Type: registry.Integer, Unit: "hours", Min: "1", Max: "720", Required: true, Doc: "The hours the clock counts."},
	}
)

// hoursSyntax is a local time of day, HH:MM; 24:00 ends a day.
var hoursSyntax = regexp.MustCompile(`^(([01][0-9]|2[0-3]):[0-5][0-9]|24:00)$`)

// The hardware block's own fields, the site's and the box hardware's, in
// canonical order.
var (
	hardwareFields    = []string{"preset", "disclose", "player_at", "models", "sites"}
	siteFields        = []string{"id", "kind", "label", "utc_offset", "business_hours", "travel", "remote_hands", "contractor", "landlord", "parts", "spares", "sensors"}
	boxHardwareFields = []string{"array", "psus", "enclosure", "removable_disks", "support", "reinstall_time"}
)

// hardware reads the hardware block. Its models are read as written: stage
// 3 resolves them against the catalogue and checks them.
func (d *decoder) hardware(n *Node) *Hardware {
	h := &Hardware{Preset: pPreset.Default, PlayerAt: pPlayerAt.Default}
	f := d.mapping(n, hardwareFields...)
	if f == nil {
		return h
	}
	d.require(n, f, "models", "sites")
	if x := f["preset"]; x != nil {
		h.Preset = d.value(x, pPreset).Text
	}
	if x := f["disclose"]; x != nil {
		for _, v := range d.value(x, pDisclose).Items {
			h.Disclose = append(h.Disclose, v.Text)
		}
	}
	if x := f["player_at"]; x != nil {
		h.PlayerAt = d.value(x, pPlayerAt).Text
	}
	if x := f["models"]; x != nil {
		h.Models = []PartModel{}
		for _, item := range d.list(x) {
			h.Models = append(h.Models, d.modelEntry(item))
		}
	}
	if x := f["sites"]; x != nil {
		h.Sites = []Site{}
		for _, item := range d.list(x) {
			h.Sites = append(h.Sites, d.site(item))
		}
	}
	return h
}

// modelEntry reads an entry of hardware.models as far as stage 2 does: its
// use or id, its shop mark and reason. With use, the id and kind are the
// catalogue's and are not given. A model's shown is its default, read as no
// mark, so that it is written like an unmarked model (MS v0.4 §5).
// @spec-link [[rule_scenario_hardware_models]]
func (d *decoder) modelEntry(n *Node) PartModel {
	var m PartModel
	f := d.mapping(n)
	if f == nil {
		return m
	}
	if x := f["shop"]; x != nil {
		if m.Shop = d.value(x, pShop).Text; m.Shop == ShopShown {
			m.Shop = ""
		}
	}
	if x := f["reason"]; x != nil {
		m.Reason, _ = d.text(x)
	}
	if x := f["use"]; x != nil {
		m.ID = d.value(x, pUse).Text
		for _, k := range []string{"id", "kind"} {
			if y := f[k]; y != nil {
				d.addAt(y, CodeBadValue, fmt.Sprintf("a model with use takes its %s from the catalogue: %s is not overridden", k, k))
			}
		}
		return m
	}
	if x := f["id"]; x != nil && x.Kind == ScalarNode {
		m.ID = x.Value
	}
	return m
}

// modelFields are an entry's fields that belong to the model itself, for
// its check: all but use, shop and reason.
// @spec-link [[rule_scenario_hardware_models]]
func modelFields(raw registry.Raw) map[string]registry.Raw {
	out := map[string]registry.Raw{}
	for k, v := range raw.Fields {
		if k != "use" && k != "shop" && k != "reason" {
			out[k] = v
		}
	}
	return out
}

func (d *decoder) site(n *Node) Site {
	var s Site
	f := d.mapping(n, siteFields...)
	if f == nil {
		return s
	}
	d.require(n, f, "id", "kind", "label", "utc_offset", "travel")
	if x := f["id"]; x != nil {
		s.ID = d.value(x, pID).Text
	}
	d.textField(f["label"], &s.Label)
	owns := true
	if x := f["kind"]; x != nil {
		if e, ok := lookup(d, x, d.reg.SiteKinds, CodeUnknownKind); ok {
			s.Kind = e.Name
			owns = e.Impl == nil || e.Impl.OwnsNetwork()
		}
	}
	if x := f["utc_offset"]; x != nil {
		s.UTCOffset = d.value(x, pUTCOffset).UTCOffset
	}
	s.BusinessHours = d.businessHours(f["business_hours"])
	s.Travel = d.travel(f["travel"])
	s.RemoteHands = d.cost(f["remote_hands"])
	s.Contractor = d.cost(f["contractor"])
	if !owns {
		s.Landlord = d.landlord(f["landlord"], s.Label)
	} else if x := f["landlord"]; x != nil && s.Kind != "" {
		d.addAt(x, CodeBadValue, fmt.Sprintf("a landlord goes with a site whose network is the landlord's, and a %s site's is its own", s.Kind))
	}
	d.siteContents(f, &s)
	return s
}

// siteContents reads a site's parts, its spares (by model) and its
// sensors.
func (d *decoder) siteContents(f map[string]*Node, s *Site) {
	if x := f["parts"]; x != nil {
		for _, item := range d.list(x) {
			s.Parts = append(s.Parts, d.part(item))
		}
	}
	if x := f["spares"]; x != nil {
		for model, count := range d.mapping(x) {
			s.Spares = append(s.Spares, Spare{Model: model, Count: d.value(count, pSpare).Int})
		}
		slices.SortFunc(s.Spares, func(a, b Spare) int { return strings.Compare(a.Model, b.Model) })
	}
	if x := f["sensors"]; x != nil {
		for _, item := range d.list(x) {
			if name, ok := d.text(item); ok {
				s.Sensors = append(s.Sensors, name)
			}
		}
	}
}

// businessHours reads a site's business hours, the default when absent.
func (d *decoder) businessHours(x *Node) Hours {
	h := DefaultBusinessHours
	if x == nil {
		return h
	}
	if g := d.mapping(x); g != nil {
		b := d.block(hoursSpec, x, x.Path(), g)
		h.From = d.clockTime(g["from"], b["from"])
		h.To = d.clockTime(g["to"], b["to"])
	}
	return h
}

// travel reads a site's travel block, the zero Travel when absent.
func (d *decoder) travel(x *Node) Travel {
	if x == nil {
		return Travel{}
	}
	g := d.mapping(x)
	if g == nil {
		return Travel{}
	}
	b := d.block(travelSpec, x, x.Path(), g)
	return Travel{Time: b["time"].Duration, Cost: b["cost"].Money}
}

// landlord reads the landlord of a site whose network is the landlord's:
// the default for the site's label, with the fields x gives.
func (d *decoder) landlord(x *Node, label string) *Landlord {
	l := defaultLandlord(label)
	if x == nil {
		return &l
	}
	if g := d.mapping(x); g != nil {
		b := d.block(landlordSpec, x, x.Path(), g)
		if v, ok := b["label"]; ok {
			l.Label = v.Text
		}
		if v, ok := b["repair"]; ok {
			l.Repair = hardware.Clock{Clock: v.Record["clock"].Text, Hours: v.Record["hours"].Int}
		}
	}
	return &l
}

// clockTime reads a local HH:MM, in minutes after midnight.
func (d *decoder) clockTime(n *Node, v registry.Value) int {
	if n == nil || v.Type != registry.Text {
		return 0
	}
	if !hoursSyntax.MatchString(v.Text) {
		d.addAt(n, CodeBadValue, fmt.Sprintf("%q is not a local time of day such as 09:00", v.Text))
		return 0
	}
	// The syntax holds two digits, a colon and two digits.
	t := v.Text
	h := int(t[0]-'0')*10 + int(t[1]-'0')
	m := int(t[3]-'0')*10 + int(t[4]-'0')
	return h*60 + m
}

// cost reads a {cost} block, nil when absent.
func (d *decoder) cost(n *Node) *money.Amount {
	if n == nil {
		return nil
	}
	g := d.mapping(n)
	if g == nil {
		return nil
	}
	a := d.block(costSpec, n, n.Path(), g)["cost"].Money
	return &a
}

// part reads a part; its installed is filled with the start afterwards
// when absent.
func (d *decoder) part(n *Node) Part {
	g := d.mapping(n)
	if g == nil {
		return Part{}
	}
	return partOf(d.block(partSpec, n, n.Path(), g))
}

func partOf(b registry.Block) Part {
	return Part{ID: b["id"].Text, Model: b["model"].Text, Installed: b["installed"].Instant}
}

// boxHardware reads a site box's hardware block.
// @spec-link [[rule_boxes_on_sites]]
func (d *decoder) boxHardware(n *Node) *BoxHardware {
	h := &BoxHardware{}
	h.ReinstallTime, _ = registry.ParseDuration(pReinstall.Default)
	f := d.mapping(n, boxHardwareFields...)
	if f == nil {
		return h
	}
	d.require(n, f, "array", "psus")
	if x := f["array"]; x != nil {
		if g := d.mapping(x, "level", "disks"); g != nil {
			d.require(x, g, "level", "disks")
			if y := g["level"]; y != nil {
				if e, ok := lookup(d, y, d.reg.ArrayLevels, CodeUnknownKind); ok {
					h.Array.Level = e.Name
				}
			}
			if y := g["disks"]; y != nil {
				for _, b := range d.value(y, pDisks).Blocks {
					h.Array.Disks = append(h.Array.Disks, partOf(b))
				}
			}
		}
	}
	if x := f["psus"]; x != nil {
		for _, b := range d.value(x, pPSUs).Blocks {
			h.PSUs = append(h.PSUs, partOf(b))
		}
	}
	d.boxExtras(f, h)
	if x := f["support"]; x != nil {
		h.Support = d.value(x, pSupport).Text
	}
	if x := f["reinstall_time"]; x != nil {
		h.ReinstallTime = d.value(x, pReinstall).Duration
	}
	return h
}

// boxExtras reads a box's enclosure and removable disks.
func (d *decoder) boxExtras(f map[string]*Node, h *BoxHardware) {
	if x := f["enclosure"]; x != nil {
		if g := d.mapping(x); g != nil {
			p := partOf(d.block(partSpec, x, x.Path(), g))
			h.Enclosure = &p
		}
	}
	if x := f["removable_disks"]; x != nil {
		for _, b := range d.value(x, pRemovable).Blocks {
			h.Removable = append(h.Removable, partOf(b))
		}
	}
}

// fillInstalled gives every part without an install date the start.
// @spec-link [[rule_boxes_on_sites]]
func (s *Scenario) fillInstalled() {
	fill := func(ps []Part) {
		for i := range ps {
			if ps[i].Installed.IsZero() {
				ps[i].Installed = s.Start
			}
		}
	}
	if s.Hardware != nil {
		for i := range s.Hardware.Sites {
			fill(s.Hardware.Sites[i].Parts)
		}
	}
	for _, b := range s.Architecture.Boxes {
		if b.Hardware != nil {
			fill(b.Hardware.Array.Disks)
			fill(b.Hardware.PSUs)
			fill(b.Hardware.Removable)
			if e := b.Hardware.Enclosure; e != nil && e.Installed.IsZero() {
				e.Installed = s.Start
			}
		}
	}
}

// NetworkGear tells whether a part kind is network gear (a switch, an
// internet line), which a site whose network is the landlord's never holds.
func NetworkGear(kind string) bool { return slices.Contains(networkKinds, kind) }

// Model returns the scenario's model of that id.
func (h *Hardware) Model(id string) (PartModel, bool) {
	if h == nil {
		return PartModel{}, false
	}
	for _, m := range h.Models {
		if m.ID == id {
			return m, true
		}
	}
	return PartModel{}, false
}

// modelBlock is a resolved model as a parameter block of its kind's
// specification (hardware.Spec): what the canonical JSON writes, and what
// a catalogue model is checked again from with a scenario's overrides.
// @spec-link [[specification_scenario_hardware_resolution]]
func modelBlock(m hardware.Model) registry.Block {
	txt := func(s string) registry.Value { return registry.Value{Type: registry.Text, Text: s} }
	dur := func(d time.Duration) registry.Value { return registry.Value{Type: registry.Duration, Duration: d} }
	b := registry.Block{
		"id": txt(m.ID), "kind": txt(m.Kind), "label": txt(m.Label),
		"price":     {Type: registry.Money, Money: m.Price},
		"lead_time": dur(m.LeadTime), "life": dur(m.Life), // written only where the kind's spec has them
	}
	failure := registry.Block{}
	for _, c := range []struct {
		preset string
		curve  hardware.Curve
	}{{hardware.PresetModern, m.Failure.Modern}, {hardware.PresetHarsh, m.Failure.Harsh}} {
		if c.curve == nil {
			continue
		}
		rate := "afr"
		if m.Line != nil {
			rate = "per_year"
		}
		v := registry.Value{Type: registry.List}
		for _, band := range c.curve {
			v.Blocks = append(v.Blocks, registry.Block{"from": dur(band.From), rate: {Type: registry.Decimal, Decimal: band.Rate}})
		}
		failure[c.preset] = v
	}
	if len(failure) > 0 {
		b["failure"] = registry.Value{Type: registry.Record, Record: failure}
	}
	if len(m.Sources) > 0 {
		v := registry.Value{Type: registry.List}
		for _, s := range m.Sources {
			v.Items = append(v.Items, txt(s))
		}
		b["sources"] = v
	}
	if m.Assumption != "" {
		b["assumption"] = txt(m.Assumption)
	}
	if m.Provider != "" {
		b["provider"] = txt(m.Provider)
	}
	if m.Notes != "" {
		b["notes"] = txt(m.Notes)
	}
	for k, v := range m.Fields {
		b[k] = v
	}
	return b
}

// ReadCatalogue reads the hardware catalogue directory, under the reader's
// rules, for a tool that loads scenario files. A directory that does not
// exist, or none named, is no catalogue: a scenario without models needs
// none, and one naming a catalogue model is refused for it. An invalid
// model file is left out of the catalogue and its faults returned beside
// it; any other error is no catalogue.
//
// @spec-link [[specification_hardware_directory]]
func ReadCatalogue(reg *registry.Set, dir string) (*hardware.Catalogue, hardware.Faults, error) {
	if dir == "" {
		return nil, nil, nil
	}
	cat, err := hardware.Load(dir, reg.PartKinds, ReadRaw)
	var faults hardware.Faults
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil, nil
	case errors.As(err, &faults):
		return cat, faults, nil
	case err != nil:
		return nil, nil, err
	}
	return cat, nil, nil
}
