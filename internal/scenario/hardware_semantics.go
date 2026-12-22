package scenario

// @spec-link [[entity_scenario_finding]]
// @spec-link [[req_sites]]

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
)

// The finding codes of stage 3's hardware checks (MS v0.4 §14).
const (
	CodeModelNotInCatalogue = "model_not_in_catalogue"      // a use naming no model of the catalogue
	CodeInvalidModel        = "invalid_model"               // a resolved model the catalogue's check refuses
	CodePresetNotCovered    = "preset_not_covered"          // a model with no curve for the scenario's preset
	CodePartMisplaced       = "part_kind_misplaced"         // a part, a spare or a support of a kind that does not go there
	CodeArrayDisks          = "array_disks_for_level"       // an array whose disks are not as many as its level holds
	CodeInstalledAfterStart = "installed_after_start"       // a part installed after the start
	CodeNetworkGearShared   = "network_gear_on_shared_site" // the player's own network gear on a site whose network is the landlord's
	CodeSiteBoxResized      = "site_box_resized"            // availability.sizes listing another size for a site box
	CodeSiteWithoutLine     = "site_without_line"           // a segment reaching a box through a site with no internet line
	CodeNotHardwareSensor   = "not_hardware_sensor"         // a site's sensor that is not a hardware sensor
	CodeSensorTwice         = "sensor_given_twice"          // a site naming one sensor twice
)

// The v0.4 limits on a scenario's hardware (MS v0.4 §17.2); a box's disks
// and power supplies are bounded by their parameters, a site's parts of a
// kind by the kind's count.
const (
	// @spec-link [[rule_scenario_size_limits]]
	MaxSites = 4
	// @spec-link [[rule_scenario_size_limits]]
	MaxModels = 64
)

// The part kinds that are network gear: on a site whose network is the
// landlord's, none is the player's (MS v0.4 §6.1).
var networkKinds = []string{"switch", "isp_line"}

// lineKind is the part kind that takes a site online (MS v0.4 §8.5).
const lineKind = "isp_line"

// eachPart calls f with every part of the scenario and its path: the sites'
// parts, then each site box's disks and power supplies.
func (c *semantics) eachPart(f func(path string, p Part)) {
	if h := c.s.Hardware; h != nil {
		for k, st := range h.Sites {
			for j, p := range st.Parts {
				f(fmt.Sprintf("hardware.sites[%d].parts[%d]", k, j), p)
			}
		}
	}
	for i, b := range c.s.Architecture.Boxes {
		if b.Hardware == nil {
			continue
		}
		for j, p := range b.Hardware.Array.Disks {
			f(fmt.Sprintf("architecture.boxes[%d].hardware.array.disks[%d]", i, j), p)
		}
		for j, p := range b.Hardware.PSUs {
			f(fmt.Sprintf("architecture.boxes[%d].hardware.psus[%d]", i, j), p)
		}
		if p := b.Hardware.Enclosure; p != nil {
			f(fmt.Sprintf("architecture.boxes[%d].hardware.enclosure", i), *p)
		}
		for j, p := range b.Hardware.Removable {
			f(fmt.Sprintf("architecture.boxes[%d].hardware.removable_disks[%d]", i, j), p)
		}
	}
}

// hardware is stage 3's hardware checks: the models resolved against cat
// and checked, covering the preset; the sites; the site boxes; and a
// segment's way to each site box.
// @spec-link [[rule_validator_hardware_checks]]
func (c *semantics) hardware(cat *hardware.Catalogue) {
	h := c.s.Hardware
	sites := map[string]Site{}
	listed := map[string]bool{}
	var resolved map[string]hardware.Model
	if h != nil {
		resolved = c.models(cat)
		for _, m := range h.Models {
			listed[m.ID] = true
		}
		c.sites(sites)
	}
	part := func(path, place string, p Part, want registry.PartPlace) {
		if !resolve(c, join(path, "model"), "model in hardware.models", p.Model, listed) {
			return
		}
		c.placed(join(path, "model"), place, p.Model, resolved, want)
	}
	c.eachPart(func(path string, p Part) {
		if p.Installed.After(c.s.Start) {
			c.add(join(path, "installed"), CodeInstalledAfterStart,
				fmt.Sprintf("the part %q is installed at %s, after the start %s: a part is installed at or before the start", p.ID, registry.InstantText(p.Installed), registry.InstantText(c.s.Start)))
		}
	})
	if h != nil {
		for k, st := range h.Sites {
			c.siteParts(k, st, listed, resolved, part)
		}
	}
	for i, b := range c.s.Architecture.Boxes {
		path := fmt.Sprintf("architecture.boxes[%d]", i)
		if b.Site != "" {
			resolve(c, join(path, "site"), "site", b.Site, sites)
		}
		if b.Hardware != nil {
			c.boxHardware(join(path, "hardware"), b, listed, resolved, part)
		}
	}
	if h != nil && c.fs == nil {
		c.reachability()
	}
}

// boxHardware checks a site box's hardware: its array's disk count, its
// disks, power supplies and support, and its sizes in availability.
// @spec-link [[rule_boxes_on_sites]]
func (c *semantics) boxHardware(hw string, b Box, listed map[string]bool, resolved map[string]hardware.Model,
	part func(path, place string, p Part, want registry.PartPlace)) {
	a := b.Hardware.Array
	if lv, err := c.reg.ArrayLevels.Lookup(a.Level); err == nil && lv.Impl != nil {
		if n := lv.Impl.Disks(); len(a.Disks) < n.Min || len(a.Disks) > n.Max {
			c.add(join(hw, "array.disks"), CodeArrayDisks,
				fmt.Sprintf("a %s array holds %s disks, not %d", a.Level, countText(n), len(a.Disks)))
		}
	}
	for j, p := range a.Disks {
		part(fmt.Sprintf("%s.array.disks[%d]", hw, j), "a box's array", p, registry.PlaceArray)
	}
	for j, p := range b.Hardware.PSUs {
		path := fmt.Sprintf("%s.psus[%d]", hw, j)
		part(path, "a box's power supplies", p, registry.PlaceBox)
		c.housing(join(path, "model"), "a box's power supplies", p.Model, resolved, false)
	}
	c.enclosure(hw, b, resolved, part)
	for j, p := range b.Hardware.Removable {
		path := fmt.Sprintf("%s.removable_disks[%d]", hw, j)
		part(path, "a box's removable disks", p, registry.PlaceBox)
		c.removable(join(path, "model"), p.Model, resolved)
	}
	if s := b.Hardware.Support; s != "" {
		if resolve(c, join(hw, "support"), "model in hardware.models", s, listed) {
			c.placed(join(hw, "support"), "a box's support", s, resolved, registry.PlaceNone)
		}
	}
	c.siteBoxSizes(b)
}

// enclosure checks a site box's housing (MS v0.5 §20, spec D489): a box
// whose kind is housed on a site (object storage: a NAS) stands in one
// enclosure, whose bays bound its array's disks; any other box has none.
//
// @spec-link [[specification_part_kind_enclosure]]
func (c *semantics) enclosure(hw string, b Box, resolved map[string]hardware.Model,
	part func(path, place string, p Part, want registry.PartPlace)) {
	housed := false
	if e, err := c.reg.Components.Lookup(b.Kind); err == nil && e.Impl != nil {
		housed = e.Impl.Profile().Housed
	}
	path := join(hw, "enclosure")
	p := b.Hardware.Enclosure
	switch {
	case p == nil && housed:
		c.add(path, CodeMissingField, fmt.Sprintf("the %s box %q stands on a site: it stands in an enclosure, given as hardware.enclosure", b.Kind, b.ID))
		return
	case p == nil:
		return
	case !housed:
		c.add(path, CodePartMisplaced, fmt.Sprintf("the %s box %q stands in no enclosure: an enclosure houses only an object storage box on a site", b.Kind, b.ID))
		return
	}
	part(path, "a box's enclosure", *p, registry.PlaceBox)
	c.housing(join(path, "model"), "a box's enclosure", p.Model, resolved, true)
	m, ok := resolved[p.Model]
	if n := int64(len(b.Hardware.Array.Disks)); ok && m.Enclosure != nil && n > m.Enclosure.Bays {
		c.add(join(hw, "array.disks"), CodeArrayDisks,
			fmt.Sprintf("the enclosure %q has %d bays: the box %q's array holds at most %d disks, not %d", p.Model, m.Enclosure.Bays, b.ID, m.Enclosure.Bays, n))
	}
}

// removable refuses a model of another kind among a box's removable disks
// (spec D495: a removable disk goes only in a site box, at most 8).
//
// @spec-link [[specification_part_kind_removable_disk]]
// @spec-link [[rule_removable_media_and_courier]]
func (c *semantics) removable(path, id string, resolved map[string]hardware.Model) {
	if m, ok := resolved[id]; ok && m.Removable == nil {
		c.add(path, CodePartMisplaced, fmt.Sprintf("the model %q is a %s, which does not go in a box's removable disks", id, m.Kind))
	}
}

// housing refuses a model where its kind's housing does not fit: a housing
// part anywhere but a box's enclosure, any other part there.
func (c *semantics) housing(path, place, id string, resolved map[string]hardware.Model, want bool) {
	m, ok := resolved[id]
	if !ok {
		return // its own finding
	}
	kind, err := c.reg.PartKinds.Lookup(m.Kind)
	if err != nil || kind.Impl == nil || kind.Impl.Installed().Place != registry.PlaceBox {
		return // placed reports it
	}
	if kind.Impl.Installed().Housing != want {
		c.add(path, CodePartMisplaced, fmt.Sprintf("the model %q is a %s, which does not go in %s", id, m.Kind, place))
	}
}

// models resolves and checks every entry of hardware.models (MS v0.4
// §7.4): an entry with use is the catalogue's model, each field the entry
// gives replacing the catalogue's; one without is the model as written.
// Every resolved model is checked as a catalogue file is, and covers the
// preset. It returns the models resolved, by id, and sets them in the
// scenario.
// @spec-link [[specification_scenario_hardware_resolution]]
// @spec-link [[rule_scenario_hardware_models]]
func (c *semantics) models(cat *hardware.Catalogue) map[string]hardware.Model {
	h := c.s.Hardware
	if len(h.Models) > MaxModels {
		c.add("hardware.models", CodeLimitExceeded, fmt.Sprintf("%d models; a scenario uses at most %d", len(h.Models), MaxModels))
	}
	var ids, paths []string
	out := map[string]hardware.Model{}
	for i := range h.Models {
		path := fmt.Sprintf("hardware.models[%d]", i)
		n := descend(c.root, path)
		raw, err := rawOf(n)
		if err != nil {
			continue // a key stage 2 refused
		}
		fields := modelFields(raw)
		base := registry.Raw{Kind: registry.RawBlock, Fields: fields, Line: n.Line}
		idPath := join(path, "id")
		if _, use := raw.Fields["use"]; use {
			idPath = join(path, "use")
			var ok bool
			if base, ok = c.useBase(path, idPath, h.Models[i].ID, n, fields, cat); !ok {
				continue
			}
		}
		ids, paths = append(ids, h.Models[i].ID), append(paths, idPath)
		m, faults := hardware.Check(c.reg.PartKinds, base)
		for _, f := range faults {
			p := path
			if f.Path != "" {
				p = join(path, f.Path)
			}
			c.add(p, CodeInvalidModel, f.Msg)
		}
		if faults != nil {
			continue
		}
		h.Models[i].Model = m
		if kind, err := c.reg.PartKinds.Lookup(m.Kind); err == nil && kind.Impl.Terms().Curve != registry.CurveNone &&
			m.Failure.Curve(h.Preset) == nil {
			c.add(path, CodePresetNotCovered,
				fmt.Sprintf("the model %q has no %s curve, and the scenario's preset is %s: every model it uses covers its preset", m.ID, h.Preset, h.Preset))
		}
		if _, dup := out[m.ID]; !dup {
			out[m.ID] = m
		}
	}
	seen := map[string]string{}
	for i, id := range ids {
		if first, dup := seen[id]; dup {
			c.add(paths[i], CodeDuplicateID, fmt.Sprintf("the model %q is already listed at %s", id, first))
			continue
		}
		seen[id] = paths[i]
	}
	return out
}

// useBase is the model an entry with use names: the catalogue's model as a
// block of fields, each field the entry gives replacing the catalogue's;
// false after a finding.
// @spec-link [[specification_scenario_hardware_resolution]]
// @spec-link [[rule_scenario_hardware_models]]
func (c *semantics) useBase(path, idPath, id string, n *Node, fields map[string]registry.Raw, cat *hardware.Catalogue) (registry.Raw, bool) {
	var cm hardware.Model
	ok := false
	if cat != nil {
		cm, ok = cat.Lookup(id)
	}
	if !ok {
		c.notInCatalogue(idPath, id, cat)
		return registry.Raw{}, false
	}
	base, err := c.modelRaw(cm)
	if err != nil {
		c.add(path, CodeInvalidModel, err.Error())
		return registry.Raw{}, false
	}
	base.Line = n.Line
	maps.Copy(base.Fields, fields)
	return base, true
}

// notInCatalogue refuses a use naming no model of the catalogue.
func (c *semantics) notInCatalogue(path, id string, cat *hardware.Catalogue) {
	if cat == nil {
		c.add(path, CodeModelNotInCatalogue, fmt.Sprintf("%q names a catalogue model, and no hardware catalogue was read: give the hardware directory, or the model in full without use", id))
		return
	}
	var known []string
	for _, m := range cat.Models() {
		known = append(known, m.ID)
	}
	u := &registry.UnknownError{What: "catalogue model", Name: id, Known: known}
	c.add(path, CodeModelNotInCatalogue, u.Error())
}

// modelRaw is a catalogue model as a block of fields, as its canonical JSON
// reads: the base a scenario's overrides replace fields of.
func (c *semantics) modelRaw(m hardware.Model) (registry.Raw, error) {
	e := &encoder{reg: c.reg}
	e.model(PartModel{Model: m})
	if e.err != nil {
		return registry.Raw{}, e.err
	}
	n, fs := readJSON(e.b.Bytes())
	if fs != nil {
		return registry.Raw{}, fs
	}
	return rawOf(n)
}

// placed refuses a model of a kind that does not go where it is named.
func (c *semantics) placed(path, place, id string, resolved map[string]hardware.Model, want registry.PartPlace) {
	m, ok := resolved[id]
	if !ok {
		return // its own finding
	}
	kind, err := c.reg.PartKinds.Lookup(m.Kind)
	if err != nil || kind.Impl == nil {
		return
	}
	if kind.Impl.Installed().Place != want {
		c.add(path, CodePartMisplaced, fmt.Sprintf("the model %q is a %s, which does not go in %s", id, m.Kind, place))
	}
}

// sites checks the sites: their count, ids (unique with the boxes',
// segments' and parts' in ids), business hours and the player's place at
// the start; it fills sites by id.
func (c *semantics) sites(sites map[string]Site) {
	h := c.s.Hardware
	if len(h.Sites) > MaxSites {
		c.add("hardware.sites", CodeLimitExceeded, fmt.Sprintf("%d sites; a scenario has at most %d", len(h.Sites), MaxSites))
	}
	for k, st := range h.Sites {
		path := fmt.Sprintf("hardware.sites[%d]", k)
		if st.ID == PlayerElsewhere {
			c.add(join(path, "id"), CodeReservedID, fmt.Sprintf("%q is reserved: player_at names it for no site", st.ID))
		}
		if _, dup := sites[st.ID]; !dup {
			sites[st.ID] = st
		}
		if bh := st.BusinessHours; bh.From >= bh.To {
			c.add(join(path, "business_hours"), CodeWindowReversed,
				fmt.Sprintf("business hours from %s to %s: from is before to", clockText(bh.From), clockText(bh.To)))
		}
		c.sensors(path, st)
	}
	if h.PlayerAt != PlayerElsewhere {
		resolve(c, "hardware.player_at", "site", h.PlayerAt, sites)
	}
}

// sensors checks a site's sensors: each a hardware sensor of the registry,
// each at most once.
// @spec-link [[specification_scenario_hardware_resolution]]
func (c *semantics) sensors(path string, st Site) {
	seen := map[string]bool{}
	for j, name := range st.Sensors {
		p := fmt.Sprintf("%s.sensors[%d]", path, j)
		if seen[name] {
			c.add(p, CodeSensorTwice, fmt.Sprintf("the sensor %s is given twice on the site %q", name, st.ID))
			continue
		}
		seen[name] = true
		if !slices.Contains(HardwareSensors(c.reg), name) {
			c.add(p, CodeNotHardwareSensor, fmt.Sprintf("%q is not a hardware sensor: a site takes %s",
				name, strings.Join(HardwareSensors(c.reg), " or ")))
		}
	}
}

// HardwareSensors are the registry's hardware sensors' names, in name order.
func HardwareSensors(reg *registry.Set) []string {
	out := []string{}
	for _, e := range reg.Sensors.Entries() {
		if _, ok := e.Impl.(registry.HardwareSensor); ok {
			out = append(out, e.Name)
		}
	}
	return out
}

// siteParts checks a site's parts and spares: kinds that go on a site, as
// many of each as the kind allows, spares of parts the player may stock,
// and no network gear of the player's on a site whose network is the
// landlord's.
func (c *semantics) siteParts(k int, st Site, listed map[string]bool, resolved map[string]hardware.Model,
	part func(path, place string, p Part, want registry.PartPlace)) {
	path := fmt.Sprintf("hardware.sites[%d]", k)
	count := map[string]int{}
	for j, p := range st.Parts {
		part(fmt.Sprintf("%s.parts[%d]", path, j), "a site", p, registry.PlaceSite)
		if m, ok := resolved[p.Model]; ok {
			count[m.Kind]++
		}
	}
	for _, kind := range slices.Sorted(maps.Keys(count)) {
		e, err := c.reg.PartKinds.Lookup(kind)
		if err != nil || e.Impl == nil || e.Impl.Installed().Place != registry.PlaceSite {
			continue
		}
		if max := e.Impl.Installed().Count.Max; count[kind] > max {
			c.add(join(path, "parts"), CodeLimitExceeded, fmt.Sprintf("%d parts of kind %s on the site %q; a site has at most %d", count[kind], kind, st.ID, max))
		}
	}
	c.spares(path, st, listed, resolved)
}

// spares checks a site's spares: of models listed, of kinds the player
// keeps as spares, and no network gear on a site whose network is the
// landlord's.
// @spec-link [[rule_shared_premises_network_is_the_landlords]]
func (c *semantics) spares(path string, st Site, listed map[string]bool, resolved map[string]hardware.Model) {
	owns := true
	if e, err := c.reg.SiteKinds.Lookup(st.Kind); err == nil && e.Impl != nil {
		owns = e.Impl.OwnsNetwork()
	}
	for _, sp := range st.Spares {
		p := fmt.Sprintf("%s.spares.%s", path, sp.Model)
		if !resolve(c, p, "model in hardware.models", sp.Model, listed) {
			continue
		}
		m, ok := resolved[sp.Model]
		if !ok {
			continue
		}
		kind, err := c.reg.PartKinds.Lookup(m.Kind)
		if err != nil || kind.Impl == nil {
			continue
		}
		switch {
		case kind.Impl.Installed().Place == registry.PlaceNone || kind.Impl.Terms().Monthly:
			c.add(p, CodePartMisplaced, fmt.Sprintf("the model %q is a %s, rented by the month: it is not kept as a spare", sp.Model, m.Kind))
		case !owns && slices.Contains(networkKinds, m.Kind):
			c.add(p, CodeNetworkGearShared, fmt.Sprintf("the site %q is %s, whose network is the landlord's: the player keeps no %s there", st.ID, st.Kind, m.Kind))
		}
	}
}

// siteBoxSizes refuses availability.sizes listing a size other than a site
// box's own for it: owned hardware is never resized (MS v0.4 §6.3).
// @spec-link [[rule_site_box_never_resized]]
func (c *semantics) siteBoxSizes(b Box) {
	for _, bs := range c.s.Availability.Sizes {
		if bs.Box != b.ID {
			continue
		}
		for j, z := range bs.Sizes {
			if z != b.Size {
				c.add(fmt.Sprintf("availability.sizes.%s[%d]", bs.Box, j), CodeSiteBoxResized,
					fmt.Sprintf("the box %q stands on the site %q and is never resized: availability.sizes lists only its size %q for it, not %q", b.ID, b.Site, b.Size, z))
			}
		}
	}
}

// reachability refuses a site with no internet line that a segment's
// requests cross (MS v0.4 §8.5): to a box on it from a segment, from a box
// elsewhere or from the cloud, or from a box on it to one elsewhere. Only
// lines a segment reaches count.
// @spec-link [[rule_validator_hardware_checks]]
func (c *semantics) reachability() {
	site := map[string]string{}
	for _, b := range c.s.Architecture.Boxes {
		site[b.ID] = b.Site
	}
	reached := map[string]bool{}
	var queue []string
	for _, g := range c.s.Customers.Segments {
		reached[g.ID] = true
		queue = append(queue, g.ID)
	}
	crossed := map[string][]string{} // site id → what crosses it, "a → b"
	for len(queue) > 0 {
		from := queue[0]
		queue = queue[1:]
		for _, l := range c.s.Architecture.Lines {
			if l.From != from {
				continue
			}
			fs, ts := site[l.From], site[l.To]
			if fs != ts { // a call within one site stays on it
				for _, s := range []string{fs, ts} {
					if s != "" {
						crossed[s] = append(crossed[s], l.From+" → "+l.To)
					}
				}
			}
			if !reached[l.To] {
				reached[l.To] = true
				queue = append(queue, l.To)
			}
		}
	}
	for k, st := range c.s.Hardware.Sites {
		calls, ok := crossed[st.ID]
		if !ok {
			continue
		}
		if slices.ContainsFunc(st.Parts, func(p Part) bool {
			m, ok := c.s.Hardware.Model(p.Model)
			return ok && m.Kind == lineKind
		}) {
			continue
		}
		c.add(fmt.Sprintf("hardware.sites[%d]", k), CodeSiteWithoutLine,
			fmt.Sprintf("the site %q has no internet line, and the segments' requests cross it (%s): give it an isp_line", st.ID, strings.Join(calls, ", ")))
	}
}

// countText is a count's range, "2 to 4", or "1".
func countText(n registry.Count) string {
	if n.Min == n.Max {
		return fmt.Sprint(n.Min)
	}
	return fmt.Sprintf("%d to %d", n.Min, n.Max)
}
