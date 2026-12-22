package scenario

// @spec-link [[req_headless_tools]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/jsonschema"
	"github.com/kluthen/arch_gm/internal/registry"
)

// Schema returns the scenario's JSON Schema (draft 2020-12), generated from
// the format's Go types and the registries' parameter specifications, with
// properties in canonical order: what archgm schema scenario prints and
// schema/scenario-v1.schema.json holds. Kinds and models are admitted only
// as the registries hold them.
// @spec-link [[rule_scenario_schema_generated]]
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

func text(doc string) *jsonschema.Obj { return jsonschema.New("description", doc, "type", "string") }

// closed is a closed object schema over props, given as name, schema pairs.
func closed(required []string, props ...any) *jsonschema.Obj {
	o := jsonschema.New("type", "object", "properties", jsonschema.New(props...))
	if len(required) > 0 {
		o.Set("required", required)
	}
	return o.Set("additionalProperties", false)
}

func array(items any) *jsonschema.Obj { return jsonschema.New("type", "array", "items", items) }

// names is an enum of a registry's names; with none registered it admits
// nothing.
func names[T any](r *registry.Registry[T]) *jsonschema.Obj {
	return jsonschema.New("type", "string", "enum", append([]string{}, r.Names()...))
}

// param is a parameter's schema.
func param(p registry.Param) *jsonschema.Obj {
	o := jsonschema.New()
	if p.Doc != "" {
		o.Set("description", p.Doc)
	}
	bound := func(text string) json.RawMessage { return json.RawMessage(text) }
	switch p.Type {
	case registry.Integer:
		o.Set("type", "integer")
		if p.Min != "" {
			o.Set("minimum", bound(p.Min))
		}
		if p.Max != "" {
			o.Set("maximum", bound(p.Max))
		}
		if p.Default != "" {
			o.Set("default", bound(p.Default))
		}
		return o
	case registry.Decimal:
		o.Set("type", []string{"number", "string"}).Set("pattern", decimalPattern)
		if p.Min != "" {
			o.Set("minimum", bound(p.Min))
		}
		if p.Max != "" {
			o.Set("maximum", bound(p.Max))
		}
	case registry.Money:
		o.Set("type", "string").Set("pattern", moneyPattern)
	case registry.Duration:
		pattern := durationPattern
		if p.Unit == "ms" {
			pattern = latencyPattern
		}
		o.Set("type", "string").Set("pattern", pattern).Set("minLength", 2)
	case registry.Instant:
		if p.Relative {
			o.Set("type", "string").Set("pattern", relativePattern)
		} else {
			o.Set("type", "string").Set("pattern", instantPattern)
		}
	case registry.Identifier:
		o.Set("type", "string").Set("pattern", identifierPattern)
	case registry.Enum:
		o.Set("type", "string").Set("enum", p.Values)
	case registry.UTCOffset:
		o.Set("type", "string").Set("pattern", utcOffsetPattern)
	case registry.Record:
		return block(p.Fields).Set("description", p.Doc)
	case registry.ObjectiveDef:
		return o.Set("$ref", "#/$defs/offer_objective")
	case registry.EffectList:
		o.Set("type", "array").Set("items", jsonschema.New("$ref", "#/$defs/effect"))
		if p.MinItems > 0 {
			o.Set("minItems", p.MinItems)
		}
		if p.MaxItems > 0 {
			o.Set("maxItems", p.MaxItems)
		}
		return o
	case registry.DurationOrRange:
		end := param(registry.Param{Type: registry.Duration, Unit: p.Unit, Min: p.Min, Max: p.Max})
		o.Set("oneOf", []any{end, closed([]string{"from", "to"}, "from", end, "to", end)})
		if p.Default != "" {
			o.Set("default", p.Default)
		}
		return o
	case registry.Period:
		instant := param(registry.Param{Type: registry.Instant, Relative: p.Relative})
		return o.Set("type", "object").Set("properties", jsonschema.New("from", instant, "to", instant)).
			Set("required", []string{"from", "to"}).Set("additionalProperties", false)
	case registry.Text:
		o.Set("type", "string")
	case registry.Boolean:
		o.Set("type", "boolean")
	case registry.List:
		if p.Fields != nil {
			o.Set("type", "array").Set("items", block(p.Fields))
		} else {
			o.Set("type", "array").Set("items", param(*p.Elem))
		}
		if p.MinItems > 0 {
			o.Set("minItems", p.MinItems)
		}
		if p.MaxItems > 0 {
			o.Set("maxItems", p.MaxItems)
		}
		return o
	}
	if (p.Type == registry.Money || p.Type == registry.Duration) && (p.Min != "" || p.Max != "") {
		o.Set("x-range", jsonschema.New("minimum", p.Min, "maximum", p.Max))
	}
	if p.Default != "" {
		o.Set("default", p.Default)
	}
	return o
}

// properties adds a specification's parameters to props, and returns the
// required ones.
func properties(props *jsonschema.Obj, s registry.Spec) []string {
	var required []string
	for _, p := range s {
		props.Set(p.Name, param(p))
		if p.Required {
			required = append(required, p.Name)
		}
	}
	return required
}

// block is a closed parameter block.
func block(s registry.Spec) *jsonschema.Obj {
	props := jsonschema.New()
	required := properties(props, s)
	o := jsonschema.New("type", "object", "properties", props)
	if len(required) > 0 {
		o.Set("required", required)
	}
	return o.Set("additionalProperties", false)
}

// byName is an allOf of conditions: when key names an entry, then extra.
func byName[T any](r *registry.Registry[T], key string, then func(registry.Entry[T]) *jsonschema.Obj) []any {
	var all []any
	for _, e := range r.Entries() {
		all = append(all, jsonschema.New(
			"if", jsonschema.New("properties", jsonschema.New(key, jsonschema.New("const", e.Name)), "required", []string{key}),
			"then", then(e)))
	}
	return all
}

// withParams is an entry whose parameters are under params:.
func withParams[T any](r *registry.Registry[T], o *jsonschema.Obj) *jsonschema.Obj {
	if all := byName(r, "kind", func(e registry.Entry[T]) *jsonschema.Obj {
		return jsonschema.New("properties", jsonschema.New("params", block(e.Params)))
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// @spec-link [[rule_scenario_schema_generated]]
func (g *schemaGen) scenario() *jsonschema.Obj {
	versions := make([]any, len(Versions))
	for i, v := range Versions {
		versions[i] = v
	}
	required := []string{"format", "version", "id", "title", "seed", "start", "end", "briefing", "gm_notes",
		"catalogue", "architecture", "customers", "economy", "availability", "objectives", "events"}
	o := jsonschema.New(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm scenario (%s, version %d)", FormatName, Versions[len(Versions)-1]),
		"description", "Generated by archgm schema scenario from the engine's types and registries; do not edit.",
	)
	top := closed(required,
		"format", jsonschema.New("description", "The file's format.", "const", FormatName),
		"version", jsonschema.New("description", "The format version.", "enum", versions),
		"id", param(registry.Param{Type: registry.Identifier, Doc: "The scenario's id: its folder's name."}),
		"title", text("The scenario's title."),
		"seed", param(pSeed),
		"start", param(pStart),
		"end", param(pEnd),
		"currency", jsonschema.New("description", "An ISO 4217 code with two decimals; a label, without exchange.", "type", "string", "pattern", currencyPattern, "default", "USD"),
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
			"sizes", jsonschema.New("description", "The sizes each box may be resized to.", "type", "object",
				"propertyNames", jsonschema.New("pattern", identifierPattern), "additionalProperties", array(param(pRef)))),
		"objectives", array(g.objective()).Set("minItems", 1),
		"events", array(g.event()),
	)
	o.Merge(top)
	if len(g.reg.Effects.Names()) > 0 {
		o.Set("$defs", jsonschema.New("effect", g.effect(), "offer_objective", g.offerObjective()))
	}
	return o
}

// effect is an offer effect: its kind and, beside it, its fields.
func (g *schemaGen) effect() *jsonschema.Obj {
	o := jsonschema.New("type", "object", "properties", jsonschema.New("kind", names(g.reg.Effects)), "required", []string{"kind"})
	if all := byName(g.reg.Effects, "kind", func(e registry.Entry[registry.Effect]) *jsonschema.Obj {
		props := jsonschema.New("kind", jsonschema.New("const", e.Name))
		then := jsonschema.New("properties", props, "additionalProperties", false)
		if required := properties(props, e.Params); len(required) > 0 {
			then.Set("required", required)
		}
		return then
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// offerObjective is an objective an offer adds: as an objective, its on and
// during instants possibly offsets from the acceptance.
func (g *schemaGen) offerObjective() *jsonschema.Obj {
	o := closed([]string{"kind"}, "kind", names(g.reg.Objectives), "params", jsonschema.New("type", "object"))
	if all := byName(g.reg.Objectives, "kind", func(e registry.Entry[registry.Objective]) *jsonschema.Obj {
		ps := slices.Clone(e.Params)
		for _, m := range e.Impl.Modes().ModeParams() {
			m.Relative = true
			ps = append(ps, m)
		}
		return jsonschema.New("properties", jsonschema.New("params", block(ps)))
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// objective is an objective: its kind's parameters under params:, with on
// and during for a kind taking them (stage 3 refuses both together).
func (g *schemaGen) objective() *jsonschema.Obj {
	o := closed([]string{"kind"}, "kind", names(g.reg.Objectives), "params", jsonschema.New("type", "object"))
	if all := byName(g.reg.Objectives, "kind", func(e registry.Entry[registry.Objective]) *jsonschema.Obj {
		ps := append(slices.Clip(e.Params), e.Impl.Modes().ModeParams()...)
		return jsonschema.New("properties", jsonschema.New("params", block(ps)))
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// size is a catalogue size: a machine's fields for a component with a
// processor, a price per GB-month for one without.
func (g *schemaGen) size() *jsonschema.Obj {
	o := closed([]string{"id", "for"},
		"id", param(pID), "for", names(g.reg.Components),
		"vcpu", param(pVCPU), "ram_mb", param(pRAM), "disk_gb", param(pDisk), "price_per_month", param(pSizePPM),
		"shop", param(pShop), "reason", param(pReason),
		"iops", param(pIOPS), "mb_s", param(pMBs), "price_gb_month", param(pPriceGB))
	if all := byName(g.reg.Components, "for", func(e registry.Entry[registry.Component]) *jsonschema.Obj {
		own, other := []string{"vcpu", "ram_mb", "disk_gb", "price_per_month"}, []string{pPriceGB.Name}
		if !e.Impl.Profile().CPU {
			own, other = other, own
		}
		refused := jsonschema.New()
		for _, name := range other {
			refused.Set(name, false)
		}
		return jsonschema.New("required", own, "properties", refused)
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// workload is a workload: its call tree, its driver and its source.
func (g *schemaGen) workload() *jsonschema.Obj {
	driver := jsonschema.New("type", "object", "properties", jsonschema.New("kind", names(g.reg.WorkloadDrivers)), "required", []string{"kind"})
	var all []any
	for _, k := range g.reg.WorkloadDrivers.Names() {
		e, _ := g.reg.WorkloadDrivers.Lookup(k)
		props := jsonschema.New("kind", jsonschema.New("const", k))
		then := jsonschema.New("properties", props, "additionalProperties", false)
		if required := properties(props, e.Params); len(required) > 0 {
			then.Set("required", required)
		}
		all = append(all, jsonschema.New(
			"if", jsonschema.New("properties", jsonschema.New("kind", jsonschema.New("const", k)), "required", []string{"kind"}),
			"then", then))
	}
	driver.Set("allOf", all)
	return closed([]string{"id", "label", "steps", "driver"},
		"id", param(pID), "label", param(pLabel), "steps", param(pSteps), "driver", driver,
		"source", param(registry.Param{Type: registry.Identifier, Doc: "The third party whose events the workload is; absent for internal traffic."}))
}

func (g *schemaGen) box() *jsonschema.Obj {
	o := g.boxFields()
	all, _ := o.Get("allOf").([]any)
	for _, e := range g.reg.Components.Entries() {
		if !e.Impl.Profile().Data {
			all = append(all, jsonschema.New(
				"if", jsonschema.New("properties", jsonschema.New("kind", jsonschema.New("const", e.Name)), "required", []string{"kind"}),
				"then", jsonschema.New("properties", jsonschema.New("data", false))))
		}
	}
	if all != nil {
		o.Set("allOf", all)
	}
	return o
}

func (g *schemaGen) boxFields() *jsonschema.Obj {
	return withParams(g.reg.Components, closed([]string{"id", "kind", "label", "size"},
		"id", param(pID), "kind", names(g.reg.Components), "label", text("The box's name on the map."),
		"size", param(pRef),
		"site", param(registry.Param{Type: registry.Identifier, Doc: "The site the box stands on; absent for a box rented in the cloud."}),
		"hardware", closed([]string{"array", "psus"},
			"array", closed([]string{"level", "disks"}, "level", names(g.reg.ArrayLevels), "disks", param(pDisks)),
			"psus", param(pPSUs), "enclosure", param(pEnclosure), "removable_disks", param(pRemovable),
			"support", param(pSupport), "reinstall_time", param(pReinstall)).
			Set("description", "A site box's hardware: required with site, refused without."),
		"params", jsonschema.New("type", "object"),
		"data", closed([]string{"id", "gb"},
			"id", param(registry.Param{Type: registry.Identifier, Doc: "The data's id, unique across the scenario: data.<id> names it."}),
			"gb", param(pDataGB), "label", param(pDataLabel),
			"targets", closed(nil, "rpo", param(pTargetRPO), "rto", param(pTargetRTO)).Set("description", pTargets.Doc)).
			Set("description", "The data the box holds: on a database box only.")))
}

// hardware is the hardware block (MS v0.4 §7.4).
func (g *schemaGen) hardware() *jsonschema.Obj {
	return closed([]string{"models", "sites"},
		"preset", param(pPreset), "disclose", param(pDisclose), "player_at", param(pPlayerAt),
		"models", array(g.model()), "sites", array(g.site()))
}

// model is an entry of hardware.models: a catalogue model by use, with
// overrides beside it, or a model in full, its kind's fields as a model
// file's.
func (g *schemaGen) model() *jsonschema.Obj {
	o := jsonschema.New("description", "A catalogue model named by use, any field beside it overriding the catalogue's; or, without use, a model in full, checked as a catalogue file is.",
		"type", "object", "properties", jsonschema.New("use", param(pUse), "shop", param(pShop), "reason", param(pReason)))
	if all := byName(g.reg.PartKinds, "kind", func(e registry.Entry[registry.PartKind]) *jsonschema.Obj {
		props := jsonschema.New()
		properties(props, hardware.Spec(e))
		return jsonschema.New("properties", props)
	}); all != nil {
		o.Set("allOf", all)
	}
	return o
}

// site is a site (MS v0.4 §6.2).
func (g *schemaGen) site() *jsonschema.Obj {
	cost := func(doc string) *jsonschema.Obj { return block(costSpec).Set("description", doc) }
	return closed([]string{"id", "kind", "label", "utc_offset", "travel"},
		"id", param(pID), "kind", names(g.reg.SiteKinds), "label", text("The site's name."),
		"utc_offset", param(pUTCOffset),
		"business_hours", block(hoursSpec).Set("description", "Monday to Friday, local HH:MM; 09:00 to 18:00 by default."),
		"travel", block(travelSpec).Set("description", "Going to the site, from anywhere."),
		"remote_hands", cost("Remote hands at the site, per intervention; absent for none."),
		"contractor", cost("A contractor at the site, per intervention; absent for none."),
		"landlord", block(landlordSpec).Set("description", "A shared site's landlord, as a supplier; refused on a site whose network is its own."),
		"parts", array(block(partSpec)).Set("description", "The site's switches (0 to 2), internet lines (0 to 2) and UPS (0 or 1)."),
		"spares", jsonschema.New("description", "Spares kept at the site: model id to count.", "type", "object",
			"additionalProperties", param(pSpare)),
		"sensors", array(jsonschema.New("type", "string", "enum", HardwareSensors(g.reg))).Set("description",
			"The hardware sensors that cover the site, each at most once; none by default.").Set("uniqueItems", true))
}

// segment is open to its kind's parameters and traits, which each kind's
// condition adds: unevaluatedProperties closes it over them.
func (g *schemaGen) segment() *jsonschema.Obj {
	o := jsonschema.New("type", "object",
		"properties", jsonschema.New("id", param(pID), "kind", names(g.reg.SegmentKinds), "label", text("The segment's name."),
			"active", jsonschema.New("description", "false: the segment generates nothing, pays nothing and is out of the player view until an offer activates it.",
				"type", "boolean", "default", true)),
		"required", []string{"id", "kind", "label"})
	if all := byName(g.reg.SegmentKinds, "kind", func(e registry.Entry[registry.SegmentKind]) *jsonschema.Obj {
		props := jsonschema.New()
		required := properties(props, e.Params)
		for _, trait := range registry.Traits {
			for _, r := range e.Impl.Traits() {
				if r.Trait != trait {
					continue
				}
				props.Set(trait, g.trait(e.Name, r))
				if r.Required {
					required = append(required, trait)
				}
			}
		}
		then := jsonschema.New("properties", props)
		if len(required) > 0 {
			then.Set("required", required)
		}
		return then
	}); all != nil {
		o.Set("allOf", all)
	}
	return o.Set("unevaluatedProperties", false)
}

// trait is a segment trait: a model the kind accepts, and its parameters
// inline, with the kind's own defaults.
func (g *schemaGen) trait(kind string, r registry.TraitRule) *jsonschema.Obj {
	models := slices.Clone(r.Models)
	slices.Sort(models)
	o := jsonschema.New("type", "object", "properties", jsonschema.New("model", jsonschema.New("type", "string", "enum", models)), "required", []string{"model"})
	if r.Default != "" {
		o.Set("description", fmt.Sprintf("Optional: %s with its defaults when omitted.", r.Default))
	}
	var all []any
	for _, name := range models {
		m, err := g.reg.TraitModel(kind, r.Trait, name)
		if err != nil {
			continue
		}
		props := jsonschema.New()
		then := jsonschema.New("properties", props)
		if required := properties(props, m.Params); len(required) > 0 {
			then.Set("required", required)
		}
		all = append(all, jsonschema.New("if", jsonschema.New("properties", jsonschema.New("model", jsonschema.New("const", name))), "then", then))
	}
	if all != nil {
		o.Set("allOf", all)
	}
	return o.Set("unevaluatedProperties", false)
}

func (g *schemaGen) event() *jsonschema.Obj {
	timings := jsonschema.New()
	for _, name := range g.reg.EventTimings.Names() {
		switch name {
		case TimingAt:
			timings.Set(TimingAt, param(registry.Param{Type: registry.Instant, Doc: "The instant the event happens."}))
		case TimingWindow:
			timings.Set(TimingWindow, closed([]string{"from", "to"},
				"from", param(registry.Param{Type: registry.Instant, Doc: "The window's first instant."}),
				"to", param(registry.Param{Type: registry.Instant, Doc: "The window's last instant (included)."})))
		case TimingBackground, TimingWhen:
			if e, err := g.reg.EventTimings.Lookup(name); err == nil {
				props := jsonschema.New()
				o := jsonschema.New("type", "object", "properties", props, "additionalProperties", false)
				if required := properties(props, e.Params); len(required) > 0 {
					o.Set("required", required)
				}
				timings.Set(name, o)
			}
		}
	}
	timing := jsonschema.New("description", "One timing.", "type", "object", "properties", timings,
		"minProperties", 1, "maxProperties", 1, "additionalProperties", false)
	if _, err := g.reg.EventTimings.Lookup(TimingWhen); err == nil {
		// delay beside when, and only there
		timings.Set(TimingDelay, param(pDelay))
		timing.Set("description", "One timing; with when, a delay beside it.").Set("maxProperties", 2).Set("allOf", []any{
			jsonschema.New("if", jsonschema.New("required", []string{TimingDelay}), "then", jsonschema.New("required", []string{TimingWhen})),
			jsonschema.New("if", jsonschema.New("minProperties", 2), "then", jsonschema.New("required", []string{TimingWhen, TimingDelay})),
		})
	}
	return withParams(g.reg.EventKinds, closed([]string{"id", "kind", "timing", "expect"},
		"id", param(pID), "kind", names(g.reg.EventKinds),
		"target", jsonschema.New("type", "string", "pattern", `^((data|image)\.)?[a-z][a-z0-9-]{0,39}$`,
			"description", "What the event acts on, by its kind: a box for a crash, a part for a part_failure, a site for a power_cut or a network_outage, data.<id> for a data_deleted, data.<id> or image.<box> for a backup_broken; absent for a kind without target."),
		"timing", timing, "params", jsonschema.New("type", "object"), "expect", param(expectParam(g.reg))))
}
