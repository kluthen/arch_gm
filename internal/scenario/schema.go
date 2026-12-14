package scenario

// @spec-link [[rule_scenario_schema_generated]]
// @spec-link [[req_headless_tools]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Schema returns the scenario's JSON Schema (draft 2020-12), generated from
// the format's Go types and the registries' parameter specifications, with
// properties in canonical order: what archgm schema scenario prints and
// schema/scenario-v1.schema.json holds. Kinds and models are admitted only
// as the registries hold them.
func Schema(reg *registry.Set) ([]byte, error) {
	g := &schemaGen{reg: reg}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(g.scenario()); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// obj is a JSON object that keeps its keys in the order they were set.
type obj struct {
	keys []string
	vals map[string]any
}

func newObj(kv ...any) *obj {
	o := &obj{vals: map[string]any{}}
	for i := 0; i+1 < len(kv); i += 2 {
		o.set(kv[i].(string), kv[i+1])
	}
	return o
}

func (o *obj) set(k string, v any) *obj {
	if _, ok := o.vals[k]; !ok {
		o.keys = append(o.keys, k)
	}
	o.vals[k] = v
	return o
}

func (o *obj) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, k := range o.keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, err := json.Marshal(k)
		if err != nil {
			return nil, err
		}
		b.Write(kb)
		b.WriteByte(':')
		var vb bytes.Buffer
		enc := json.NewEncoder(&vb)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(o.vals[k]); err != nil {
			return nil, err
		}
		b.Write(bytes.TrimSuffix(vb.Bytes(), []byte("\n")))
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// The value syntaxes' patterns, each accepting exactly the texts the engine
// reads (MS §10.3).
const (
	identifierPattern = `^[a-z][a-z0-9-]{0,39}$`
	decimalPattern    = `^-?[0-9]+(\.[0-9]+)?$`
	moneyPattern      = `^-?[0-9]+(\.[0-9]{1,6})?$`
	durationPattern   = `^([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?$`
	latencyPattern    = `^([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?([0-9]+ms)?$`
	instantPattern    = `^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9]Z$`
	utcOffsetPattern  = `^(\+((0[0-9]|1[0-3]):[0-5][0-9]|14:00)|-(00:(0[1-9]|[1-5][0-9])|(0[1-9]|1[01]):[0-5][0-9]|12:00))$`
	currencyPattern   = `^[A-Z]{3}$`
	// relativePattern is an instant, or an offset from an offer's
	// acceptance written "+30d".
	relativePattern = `^([0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9]Z|\+([0-9]+d)?([0-9]+h)?([0-9]+m)?([0-9]+s)?)$`
)

type schemaGen struct {
	reg *registry.Set
}

func text(doc string) *obj { return newObj("description", doc, "type", "string") }

// closed is a closed object schema over props, given as name, schema pairs.
func closed(required []string, props ...any) *obj {
	o := newObj("type", "object", "properties", newObj(props...))
	if len(required) > 0 {
		o.set("required", required)
	}
	return o.set("additionalProperties", false)
}

func array(items any) *obj { return newObj("type", "array", "items", items) }

// names is an enum of a registry's names; with none registered it admits
// nothing.
func names[T any](r *registry.Registry[T]) *obj {
	return newObj("type", "string", "enum", append([]string{}, r.Names()...))
}

// param is a parameter's schema.
func param(p registry.Param) *obj {
	o := newObj()
	if p.Doc != "" {
		o.set("description", p.Doc)
	}
	bound := func(text string) json.RawMessage { return json.RawMessage(text) }
	switch p.Type {
	case registry.Integer:
		o.set("type", "integer")
		if p.Min != "" {
			o.set("minimum", bound(p.Min))
		}
		if p.Max != "" {
			o.set("maximum", bound(p.Max))
		}
		if p.Default != "" {
			o.set("default", bound(p.Default))
		}
		return o
	case registry.Decimal:
		o.set("type", []string{"number", "string"}).set("pattern", decimalPattern)
		if p.Min != "" {
			o.set("minimum", bound(p.Min))
		}
		if p.Max != "" {
			o.set("maximum", bound(p.Max))
		}
	case registry.Money:
		o.set("type", "string").set("pattern", moneyPattern)
	case registry.Duration:
		pattern := durationPattern
		if p.Unit == "ms" {
			pattern = latencyPattern
		}
		o.set("type", "string").set("pattern", pattern).set("minLength", 2)
	case registry.Instant:
		if p.Relative {
			o.set("type", "string").set("pattern", relativePattern)
		} else {
			o.set("type", "string").set("pattern", instantPattern)
		}
	case registry.Identifier:
		o.set("type", "string").set("pattern", identifierPattern)
	case registry.Enum:
		o.set("type", "string").set("enum", p.Values)
	case registry.UTCOffset:
		o.set("type", "string").set("pattern", utcOffsetPattern)
	case registry.Record:
		return block(p.Fields).set("description", p.Doc)
	case registry.ObjectiveDef:
		return o.set("$ref", "#/$defs/offer_objective")
	case registry.EffectList:
		o.set("type", "array").set("items", newObj("$ref", "#/$defs/effect"))
		if p.MinItems > 0 {
			o.set("minItems", p.MinItems)
		}
		if p.MaxItems > 0 {
			o.set("maxItems", p.MaxItems)
		}
		return o
	case registry.DurationOrRange:
		end := param(registry.Param{Type: registry.Duration, Unit: p.Unit, Min: p.Min, Max: p.Max})
		o.set("oneOf", []any{end, closed([]string{"from", "to"}, "from", end, "to", end)})
		if p.Default != "" {
			o.set("default", p.Default)
		}
		return o
	case registry.Period:
		instant := param(registry.Param{Type: registry.Instant, Relative: p.Relative})
		return o.set("type", "object").set("properties", newObj("from", instant, "to", instant)).
			set("required", []string{"from", "to"}).set("additionalProperties", false)
	case registry.Text:
		o.set("type", "string")
	case registry.Boolean:
		o.set("type", "boolean")
	case registry.List:
		if p.Fields != nil {
			o.set("type", "array").set("items", block(p.Fields))
		} else {
			o.set("type", "array").set("items", param(*p.Elem))
		}
		if p.MinItems > 0 {
			o.set("minItems", p.MinItems)
		}
		if p.MaxItems > 0 {
			o.set("maxItems", p.MaxItems)
		}
		return o
	}
	if (p.Type == registry.Money || p.Type == registry.Duration) && (p.Min != "" || p.Max != "") {
		o.set("x-range", newObj("minimum", p.Min, "maximum", p.Max))
	}
	if p.Default != "" {
		o.set("default", p.Default)
	}
	return o
}

// properties adds a specification's parameters to props, and returns the
// required ones.
func properties(props *obj, s registry.Spec) []string {
	var required []string
	for _, p := range s {
		props.set(p.Name, param(p))
		if p.Required {
			required = append(required, p.Name)
		}
	}
	return required
}

// block is a closed parameter block.
func block(s registry.Spec) *obj {
	props := newObj()
	required := properties(props, s)
	o := newObj("type", "object", "properties", props)
	if len(required) > 0 {
		o.set("required", required)
	}
	return o.set("additionalProperties", false)
}

// byName is an allOf of conditions: when key names an entry, then extra.
func byName[T any](r *registry.Registry[T], key string, then func(registry.Entry[T]) *obj) []any {
	var all []any
	for _, e := range r.Entries() {
		all = append(all, newObj(
			"if", newObj("properties", newObj(key, newObj("const", e.Name)), "required", []string{key}),
			"then", then(e)))
	}
	return all
}

// withParams is an entry whose parameters are under params:.
func withParams[T any](r *registry.Registry[T], o *obj) *obj {
	if all := byName(r, "kind", func(e registry.Entry[T]) *obj {
		return newObj("properties", newObj("params", block(e.Params)))
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

func (g *schemaGen) scenario() *obj {
	versions := make([]any, len(Versions))
	for i, v := range Versions {
		versions[i] = v
	}
	required := []string{"format", "version", "id", "title", "seed", "start", "end", "briefing", "gm_notes",
		"catalogue", "architecture", "customers", "economy", "availability", "objectives", "events"}
	o := newObj(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm scenario (%s, version %d)", FormatName, Versions[len(Versions)-1]),
		"description", "Generated by archgm schema scenario from the engine's types and registries; do not edit.",
	)
	top := closed(required,
		"format", newObj("description", "The file's format.", "const", FormatName),
		"version", newObj("description", "The format version.", "enum", versions),
		"id", param(registry.Param{Type: registry.Identifier, Doc: "The scenario's id: its folder's name."}),
		"title", text("The scenario's title."),
		"seed", param(pSeed),
		"start", param(pStart),
		"end", param(pEnd),
		"currency", newObj("description", "An ISO 4217 code with two decimals; a label, without exchange.", "type", "string", "pattern", currencyPattern, "default", "USD"),
		"briefing", text("Shown to the player at the start."),
		"gm_notes", text("Never shown to the player."),
		"catalogue", closed([]string{"sizes"}, "sizes", array(g.size())),
		"hardware", g.hardware(),
		"architecture", closed([]string{"boxes", "lines"},
			"boxes", array(g.box()),
			"lines", array(closed([]string{"from", "to"}, "from", param(pRef), "to", param(pRef))),
			"third_parties", array(closed([]string{"id", "label"}, "id", param(pID), "label", param(pLabel))),
			"workloads", array(g.workload())),
		"policies", array(block(registry.PolicyItemFields())),
		"settle_after", param(pSettle),
		"customers", closed([]string{"segments"}, "segments", array(g.segment()), "reputation", block(ReputationSpec)),
		"economy", closed([]string{"starting_cash", "recurring_expenses"},
			"starting_cash", param(pCash),
			"overdraft", param(pOverdraft),
			"recurring_expenses", array(closed([]string{"id", "label", "amount"}, "id", param(pID), "label", text("What the expense is."), "amount", param(pAmount), "due", param(pDue)))),
		"availability", closed([]string{"actions", "sizes"},
			"actions", array(names(g.reg.Actions)),
			"sizes", newObj("description", "The sizes each box may be resized to.", "type", "object",
				"propertyNames", newObj("pattern", identifierPattern), "additionalProperties", array(param(pRef)))),
		"objectives", array(g.objective()).set("minItems", 1),
		"events", array(g.event()),
	)
	for _, k := range top.keys {
		o.set(k, top.vals[k])
	}
	if len(g.reg.Effects.Names()) > 0 {
		o.set("$defs", newObj("effect", g.effect(), "offer_objective", g.offerObjective()))
	}
	return o
}

// effect is an offer effect: its kind and, beside it, its fields.
func (g *schemaGen) effect() *obj {
	o := newObj("type", "object", "properties", newObj("kind", names(g.reg.Effects)), "required", []string{"kind"})
	if all := byName(g.reg.Effects, "kind", func(e registry.Entry[registry.Effect]) *obj {
		props := newObj("kind", newObj("const", e.Name))
		then := newObj("properties", props, "additionalProperties", false)
		if required := properties(props, e.Params); len(required) > 0 {
			then.set("required", required)
		}
		return then
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

// offerObjective is an objective an offer adds: as an objective, its on and
// during instants possibly offsets from the acceptance.
func (g *schemaGen) offerObjective() *obj {
	o := closed([]string{"kind"}, "kind", names(g.reg.Objectives), "params", newObj("type", "object"))
	if all := byName(g.reg.Objectives, "kind", func(e registry.Entry[registry.Objective]) *obj {
		ps := slices.Clone(e.Params)
		for _, m := range e.Impl.Modes().ModeParams() {
			m.Relative = true
			ps = append(ps, m)
		}
		return newObj("properties", newObj("params", block(ps)))
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

// objective is an objective: its kind's parameters under params:, with on
// and during for a kind taking them (stage 3 refuses both together).
func (g *schemaGen) objective() *obj {
	o := closed([]string{"kind"}, "kind", names(g.reg.Objectives), "params", newObj("type", "object"))
	if all := byName(g.reg.Objectives, "kind", func(e registry.Entry[registry.Objective]) *obj {
		ps := append(slices.Clip(e.Params), e.Impl.Modes().ModeParams()...)
		return newObj("properties", newObj("params", block(ps)))
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

// size is a catalogue size: a machine's fields for a component with a
// processor, a price per GB-month for one without.
func (g *schemaGen) size() *obj {
	o := closed([]string{"id", "for"},
		"id", param(pID), "for", names(g.reg.Components),
		"vcpu", param(pVCPU), "ram_mb", param(pRAM), "disk_gb", param(pDisk), "price_per_month", param(pSizePPM),
		"shop", param(pShop), "reason", param(pReason),
		"iops", param(pIOPS), "mb_s", param(pMBs), "price_gb_month", param(pPriceGB))
	if all := byName(g.reg.Components, "for", func(e registry.Entry[registry.Component]) *obj {
		own, other := []string{"vcpu", "ram_mb", "disk_gb", "price_per_month"}, []string{pPriceGB.Name}
		if !e.Impl.Profile().CPU {
			own, other = other, own
		}
		refused := newObj()
		for _, name := range other {
			refused.set(name, false)
		}
		return newObj("required", own, "properties", refused)
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

// workload is a workload: its call tree, its driver and its source.
func (g *schemaGen) workload() *obj {
	driver := newObj("type", "object", "properties", newObj("kind", names(g.reg.WorkloadDrivers)), "required", []string{"kind"})
	var all []any
	for _, k := range g.reg.WorkloadDrivers.Names() {
		e, _ := g.reg.WorkloadDrivers.Lookup(k)
		props := newObj("kind", newObj("const", k))
		then := newObj("properties", props, "additionalProperties", false)
		if required := properties(props, e.Params); len(required) > 0 {
			then.set("required", required)
		}
		all = append(all, newObj(
			"if", newObj("properties", newObj("kind", newObj("const", k)), "required", []string{"kind"}),
			"then", then))
	}
	driver.set("allOf", all)
	return closed([]string{"id", "label", "steps", "driver"},
		"id", param(pID), "label", param(pLabel), "steps", param(pSteps), "driver", driver,
		"source", param(registry.Param{Type: registry.Identifier, Doc: "The third party whose events the workload is; absent for internal traffic."}))
}

func (g *schemaGen) box() *obj {
	o := g.boxFields()
	all, _ := o.vals["allOf"].([]any)
	for _, e := range g.reg.Components.Entries() {
		if !e.Impl.Profile().Data {
			all = append(all, newObj(
				"if", newObj("properties", newObj("kind", newObj("const", e.Name)), "required", []string{"kind"}),
				"then", newObj("properties", newObj("data", false))))
		}
	}
	if all != nil {
		o.set("allOf", all)
	}
	return o
}

func (g *schemaGen) boxFields() *obj {
	return withParams(g.reg.Components, closed([]string{"id", "kind", "label", "size"},
		"id", param(pID), "kind", names(g.reg.Components), "label", text("The box's name on the map."),
		"size", param(pRef),
		"site", param(registry.Param{Type: registry.Identifier, Doc: "The site the box stands on; absent for a box rented in the cloud."}),
		"hardware", closed([]string{"array", "psus"},
			"array", closed([]string{"level", "disks"}, "level", names(g.reg.ArrayLevels), "disks", param(pDisks)),
			"psus", param(pPSUs), "enclosure", param(pEnclosure), "removable_disks", param(pRemovable),
			"support", param(pSupport), "reinstall_time", param(pReinstall)).
			set("description", "A site box's hardware: required with site, refused without."),
		"params", newObj("type", "object"),
		"data", closed([]string{"id", "gb"},
			"id", param(registry.Param{Type: registry.Identifier, Doc: "The data's id, unique across the scenario: data.<id> names it."}),
			"gb", param(pDataGB), "label", param(pDataLabel),
			"targets", closed(nil, "rpo", param(pTargetRPO), "rto", param(pTargetRTO)).set("description", pTargets.Doc)).
			set("description", "The data the box holds: on a database box only.")))
}

// hardware is the hardware block (MS v0.4 §7.4).
func (g *schemaGen) hardware() *obj {
	return closed([]string{"models", "sites"},
		"preset", param(pPreset), "disclose", param(pDisclose), "player_at", param(pPlayerAt),
		"models", array(g.model()), "sites", array(g.site()))
}

// model is an entry of hardware.models: a catalogue model by use, with
// overrides beside it, or a model in full, its kind's fields as a model
// file's.
func (g *schemaGen) model() *obj {
	o := newObj("description", "A catalogue model named by use, any field beside it overriding the catalogue's; or, without use, a model in full, checked as a catalogue file is.",
		"type", "object", "properties", newObj("use", param(pUse), "shop", param(pShop), "reason", param(pReason)))
	if all := byName(g.reg.PartKinds, "kind", func(e registry.Entry[registry.PartKind]) *obj {
		props := newObj()
		properties(props, hardware.Spec(e))
		return newObj("properties", props)
	}); all != nil {
		o.set("allOf", all)
	}
	return o
}

// site is a site (MS v0.4 §6.2).
func (g *schemaGen) site() *obj {
	cost := func(doc string) *obj { return block(costSpec).set("description", doc) }
	return closed([]string{"id", "kind", "label", "utc_offset", "travel"},
		"id", param(pID), "kind", names(g.reg.SiteKinds), "label", text("The site's name."),
		"utc_offset", param(pUTCOffset),
		"business_hours", block(hoursSpec).set("description", "Monday to Friday, local HH:MM; 09:00 to 18:00 by default."),
		"travel", block(travelSpec).set("description", "Going to the site, from anywhere."),
		"remote_hands", cost("Remote hands at the site, per intervention; absent for none."),
		"contractor", cost("A contractor at the site, per intervention; absent for none."),
		"landlord", block(landlordSpec).set("description", "A shared site's landlord, as a supplier; refused on a site whose network is its own."),
		"parts", array(block(partSpec)).set("description", "The site's switches (0 to 2), internet lines (0 to 2) and UPS (0 or 1)."),
		"spares", newObj("description", "Spares kept at the site: model id to count.", "type", "object",
			"additionalProperties", param(pSpare)),
		"sensors", array(newObj("type", "string", "enum", HardwareSensors(g.reg))).set("description",
			"The hardware sensors that cover the site, each at most once; none by default.").set("uniqueItems", true))
}

// segment is open to its kind's parameters and traits, which each kind's
// condition adds: unevaluatedProperties closes it over them.
func (g *schemaGen) segment() *obj {
	o := newObj("type", "object",
		"properties", newObj("id", param(pID), "kind", names(g.reg.SegmentKinds), "label", text("The segment's name."),
			"active", newObj("description", "false: the segment generates nothing, pays nothing and is out of the player view until an offer activates it.",
				"type", "boolean", "default", true)),
		"required", []string{"id", "kind", "label"})
	if all := byName(g.reg.SegmentKinds, "kind", func(e registry.Entry[registry.SegmentKind]) *obj {
		props := newObj()
		required := properties(props, e.Params)
		for _, trait := range registry.Traits {
			for _, r := range e.Impl.Traits() {
				if r.Trait != trait {
					continue
				}
				props.set(trait, g.trait(e.Name, r))
				if r.Required {
					required = append(required, trait)
				}
			}
		}
		then := newObj("properties", props)
		if len(required) > 0 {
			then.set("required", required)
		}
		return then
	}); all != nil {
		o.set("allOf", all)
	}
	return o.set("unevaluatedProperties", false)
}

// trait is a segment trait: a model the kind accepts, and its parameters
// inline, with the kind's own defaults.
func (g *schemaGen) trait(kind string, r registry.TraitRule) *obj {
	models := slices.Clone(r.Models)
	slices.Sort(models)
	o := newObj("type", "object", "properties", newObj("model", newObj("type", "string", "enum", models)), "required", []string{"model"})
	if r.Default != "" {
		o.set("description", fmt.Sprintf("Optional: %s with its defaults when omitted.", r.Default))
	}
	var all []any
	for _, name := range models {
		m, err := g.reg.TraitModel(kind, r.Trait, name)
		if err != nil {
			continue
		}
		props := newObj()
		then := newObj("properties", props)
		if required := properties(props, m.Params); len(required) > 0 {
			then.set("required", required)
		}
		all = append(all, newObj("if", newObj("properties", newObj("model", newObj("const", name))), "then", then))
	}
	if all != nil {
		o.set("allOf", all)
	}
	return o.set("unevaluatedProperties", false)
}

func (g *schemaGen) event() *obj {
	timings := newObj()
	for _, name := range g.reg.EventTimings.Names() {
		switch name {
		case TimingAt:
			timings.set(TimingAt, param(registry.Param{Type: registry.Instant, Doc: "The instant the event happens."}))
		case TimingWindow:
			timings.set(TimingWindow, closed([]string{"from", "to"},
				"from", param(registry.Param{Type: registry.Instant, Doc: "The window's first instant."}),
				"to", param(registry.Param{Type: registry.Instant, Doc: "The window's last instant (included)."})))
		case TimingBackground, TimingWhen:
			if e, err := g.reg.EventTimings.Lookup(name); err == nil {
				props := newObj()
				o := newObj("type", "object", "properties", props, "additionalProperties", false)
				if required := properties(props, e.Params); len(required) > 0 {
					o.set("required", required)
				}
				timings.set(name, o)
			}
		}
	}
	timing := newObj("description", "One timing.", "type", "object", "properties", timings,
		"minProperties", 1, "maxProperties", 1, "additionalProperties", false)
	if _, err := g.reg.EventTimings.Lookup(TimingWhen); err == nil {
		// delay beside when, and only there
		timings.set(TimingDelay, param(pDelay))
		timing.set("description", "One timing; with when, a delay beside it.").set("maxProperties", 2).set("allOf", []any{
			newObj("if", newObj("required", []string{TimingDelay}), "then", newObj("required", []string{TimingWhen})),
			newObj("if", newObj("minProperties", 2), "then", newObj("required", []string{TimingWhen, TimingDelay})),
		})
	}
	return withParams(g.reg.EventKinds, closed([]string{"id", "kind", "timing", "expect"},
		"id", param(pID), "kind", names(g.reg.EventKinds),
		"target", newObj("type", "string", "pattern", `^((data|image)\.)?[a-z][a-z0-9-]{0,39}$`,
			"description", "What the event acts on, by its kind: a box for a crash, a part for a part_failure, a site for a power_cut or a network_outage, data.<id> for a data_deleted, data.<id> or image.<box> for a backup_broken; absent for a kind without target."),
		"timing", timing, "params", newObj("type", "object"), "expect", param(expectParam(g.reg))))
}
