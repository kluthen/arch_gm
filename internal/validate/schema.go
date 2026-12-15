package validate

// @spec-link [[entity_validation_report]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/sim"
)

// The value syntaxes the schema states.
const (
	moneySyntax   = `^-?[0-9]+\.[0-9]{2}$`
	instantSyntax = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`
	hashSyntax    = `^[0-9a-f]{64}$`
)

// Schema is the report's JSON Schema (draft 2020-12), generated from the
// report's types: what archgm schema validation-report prints and
// schema/validation-report-v1.schema.json holds.
func Schema() ([]byte, error) {
	str := func(doc string) *obj { return describe(doc, "type", "string") }
	integer := func(doc string) *obj { return describe(doc, "type", "integer") }
	count := func(doc string) *obj { return describe(doc, "type", "integer", "minimum", 0) }
	at := func(doc string) *obj { return describe(doc, "type", "string", "pattern", instantSyntax) }
	outcome := func(doc string) *obj { return describe(doc, "type", "string", "enum", []string{"won", "lost"}) }
	stage := describe("The stage: 1 parse, 2 schema, 3 references and semantics, 4 the runs, 5 events fire, 6 felt or unnoticed, 7 determinism.",
		"type", "integer", "minimum", 1, "maximum", StageDeterminism)

	scen, err := closedObject(reflect.TypeFor[ReportScenario](), "The scenario validated, once stages 1 to 3 have passed; null before.", map[string]*obj{
		"id":     describe("The scenario's id.", "type", "string", "minLength", 1),
		"sha256": describe("The scenario hash: the canonical scenario JSON's SHA-256.", "type", "string", "pattern", hashSyntax),
	})
	if err != nil {
		return nil, err
	}
	finding, err := closedObject(reflect.TypeFor[ReportFinding](), "", map[string]*obj{
		"stage":   stage,
		"code":    describe("The rule broken, a stable snake_case word.", "type", "string", "pattern", "^[a-z][a-z0-9_]*$"),
		"path":    str("The offending node (events[1].timing.window.to); empty for the document or a run as a whole."),
		"line":    count("The node's line, from 1; 0 when none is known or the finding is about a run."),
		"column":  count("The node's column, from 1; 0 when none is known or the finding is about a run."),
		"message": str("What is wrong, for people."),
	})
	if err != nil {
		return nil, err
	}
	runMap, err := mapSchema()
	if err != nil {
		return nil, err
	}
	loads, err := loadsSchema()
	if err != nil {
		return nil, err
	}
	durability, err := durabilitySchema()
	if err != nil {
		return nil, err
	}
	idle, err := idleSchema(runMap, durability)
	if err != nil {
		return nil, err
	}
	healthy, err := healthySchema(runMap)
	if err != nil {
		return nil, err
	}
	accept, err := closedObject(reflect.TypeFor[ReportAccept](), "An offered event's accept run: the idle run with the offer accepted as it opens, every occurrence for a background offer.", map[string]*obj{
		"outcome":   outcome("How the accept run ended."),
		"reason":    str("Why: end, bankrupt or objective_failed:<index>."),
		"end":       at("The instant it ended."),
		"customers": count("The customers at its end, every segment."),
	})
	if err != nil {
		return nil, err
	}
	renewal, err := renewalSchema()
	if err != nil {
		return nil, err
	}
	event, err := closedObject(reflect.TypeFor[ReportEvent](), "", map[string]*obj{
		"id":                          str("The event's id."),
		"kind":                        str("The event's kind."),
		"target":                      str("What it acts on, by its kind: a box, a segment, a site or a part; empty for a kind without a target."),
		"expect":                      describe("What the game master declared.", "type", "string", "enum", []string{expectFelt, expectUnnoticed, expectOffered}),
		"windowed":                    describe("Whether the tick was drawn in a window.", "type", "boolean"),
		"tick":                        count("The event's tick, drawn at load for a windowed event."),
		"time":                        at("The event's instant."),
		"outcome":                     describe("Its fired status in the idle run.", "type", "string", "enum", []string{"fired_with_effect"}),
		"measured":                    describe("What the ablation measured; barely_felt only for an offered event, which its accept run judges.", "type", "string", "enum", []string{expectFelt, expectUnnoticed, BarelyFelt.String()}),
		"max_satisfaction_difference": describe("The largest remembered satisfaction difference at a minute's end, with and without the event.", "type", "number", "minimum", 0),
		"customers_lost":              integer("The customers lost to it: the run without it minus the idle run, at the earlier end."),
		"accept":                      accept,
	})
	if err != nil {
		return nil, err
	}
	hardware, err := hardwareSchema()
	if err != nil {
		return nil, err
	}
	warning, err := closedObject(reflect.TypeFor[Warning](), "", map[string]*obj{
		"code":    describe("The warning.", "type", "string", "enum", warningCodes),
		"message": str("What the scenario does, for the game master."),
	})
	if err != nil {
		return nil, err
	}
	top, err := closedObject(reflect.TypeFor[Report](), "", map[string]*obj{
		"format":        describe("The document's format.", "const", ReportFormat),
		"version":       describe("The format version.", "enum", []int{ReportVersion}),
		"engine":        describe("The engine version that wrote the report.", "type", "string", "minLength", 1),
		"scenario":      nullable(scen),
		"valid":         describe("Whether every stage passed.", "type", "boolean"),
		"stage":         describe("The last stage run: 7 when valid.", "type", "integer", "minimum", 1, "maximum", StageDeterminism),
		"findings":      describe("The last stage's findings, in its order; [] when valid.", "type", "array", "items", finding),
		"idle":          nullable(idle),
		"runway_months": describe("The runway at zero customers, in months: the starting cash over the monthly costs at the start; null when those costs are zero or the scenario is invalid.", "type", []string{"number", "null"}),
		"healthy":       nullable(healthy),
		"events":        describe("Each event in file order; null unless valid.", "type", []string{"array", "null"}, "items", event),
		"renewals":      describe("Each contract renewal decided in the healthy or the idle run, paired by account and rank; absent without one.", "type", "array", "items", renewal),
		"hardware":      hardware,
		"loads":         loads,
		"warnings":      describe("What is probably a mistake; warnings do not fail validation. [] when none.", "type", "array", "items", warning),
	})
	if err != nil {
		return nil, err
	}
	o := newObj(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm validation report (%s, version %d)", ReportFormat, ReportVersion),
		"description", "Generated by archgm schema validation-report from the engine's types; do not edit.",
	)
	for _, k := range top.keys {
		o.set(k, top.vals[k])
	}
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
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

// renewalSchema is the schema of a renewal in the report: its account and
// rank, and the draw each run decided it with.
func renewalSchema() (*obj, error) {
	draw, err := closedObject(reflect.TypeFor[RenewalDraw](), "The renewal as one run decided it; null when that run did not decide it.", map[string]*obj{
		"time":        describe("The renewal's instant.", "type", "string", "pattern", instantSyntax),
		"drawn":       describe("The value drawn from the account's stream, u.", "type", "number", "minimum", 0, "exclusiveMaximum", 1),
		"probability": describe("The probability of renewing, p.", "type", "number", "minimum", 0, "maximum", 1),
		"renewed":     describe("Whether it renewed: drawn below probability.", "type", "boolean"),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[ReportRenewal](), "", map[string]*obj{
		"segment": describe("The contract segment's id.", "type", "string"),
		"account": describe("The account's id.", "type", "string"),
		"renewal": describe("Which of its renewals, from 1.", "type", "integer", "minimum", 1),
		"healthy": nullable(draw),
		"idle":    nullable(draw),
	})
}

// hardwareSchema is the schema of the report's hardware block: the idle
// run's hardware failures.
func hardwareSchema() (*obj, error) {
	failure, err := closedObject(reflect.TypeFor[ReportFailure](), "", map[string]*obj{
		"time": describe("The failure's instant.", "type", "string", "pattern", instantSyntax),
		"part": describe("The part's id.", "type", "string"),
		"effect": describe("What failing did then: the array degraded or lost, the box down, the site unreachable or offline, the UPS down, or none for a part with another of its kind working.",
			"type", "string", "enum", []string{sim.FailureArrayDegraded, sim.FailureArrayLost, sim.FailureBoxDown, sim.FailureSiteUnreachable,
				sim.FailureSiteOffline, sim.FailureUPSDown, sim.FailureNone}),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[ReportHardware](), "What a scenario with a hardware block adds; absent without one.", map[string]*obj{
		"failures": describe("Each hardware failure the idle run draws, in the order they happen; [] when none.", "type", "array", "items", failure),
	})
}

// idleSchema is the schema of the idle run's summary, its figures of the
// map runMap's.
func idleSchema(runMap, durability *obj) (*obj, error) {
	str := func(doc string) *obj { return describe(doc, "type", "string") }
	count := func(doc string) *obj { return describe(doc, "type", "integer", "minimum", 0) }
	number := func(doc string) *obj { return describe(doc, "type", "number") }
	money := func(doc string) *obj { return describe(doc, "type", "string", "pattern", moneySyntax) }
	at := func(doc string) *obj { return describe(doc, "type", "string", "pattern", instantSyntax) }
	idleSegment, err := closedObject(reflect.TypeFor[IdleSegment](), "", map[string]*obj{
		"id":                           str("The segment's id."),
		"customers":                    count("Its customers at the end."),
		"bad_service_customer_minutes": number("Its customer-minutes of bad service."),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[IdleSummary](), "The idle run's summary: every event, no player action; null unless valid.", map[string]*obj{
		"outcome":                      describe("How the run ended.", "type", "string", "enum", []string{"won", "lost"}),
		"reason":                       str("Why: end, bankrupt or objective_failed:<index>."),
		"end":                          at("The instant the run ended."),
		"cash":                         money("The balance at the end."),
		"lowest_balance":               money("The lowest balance, at the start or at a minute's end."),
		"lowest_balance_at":            at("The first instant the lowest balance was reached."),
		"customers":                    count("The customers at the end, every segment."),
		"bad_service_customer_minutes": number("The customer-minutes of bad service, every segment."),
		"segments":                     describe("The same per segment, in scenario order; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", idleSegment),
		"map":                          runMap,
		"durability":                   durability,
	})
}

// durabilitySchema is the schema of the idle run's durability figures (MS
// v0.5 §15.3, §23).
func durabilitySchema() (*obj, error) {
	at := func(doc string) *obj { return describe(doc, "type", "string", "pattern", instantSyntax) }
	seconds := func(doc string) *obj { return describe(doc, "type", "integer", "minimum", 0) }
	loss, err := closedObject(reflect.TypeFor[ReportLoss](), "", map[string]*obj{
		"data":        describe("The data's id.", "type", "string"),
		"time":        at("The loss's instant."),
		"share":       describe("The share of the data lost, above 0 and at most 1.", "type", "number", "exclusiveMinimum", 0, "maximum", 1),
		"settled":     describe("Whether the loss was settled by the end of the run.", "type", "boolean"),
		"restored":    describe("Whether a restore settled it.", "type", "boolean"),
		"rpo_seconds": describe("The achieved RPO, in seconds; null when no restore settled the loss.", "type", []string{"integer", "null"}, "minimum", 0),
		"rto_seconds": describe("The achieved RTO, in seconds; null when no restore settled the loss.", "type", []string{"integer", "null"}, "minimum", 0),
		"b":           describe("The shock the customers felt, 0 when the loss is not settled.", "type", "number", "minimum", 0, "maximum", 1),
	})
	if err != nil {
		return nil, err
	}
	tier, err := closedObject(reflect.TypeFor[ReportTier](), "", map[string]*obj{
		"objective": describe("The objective's index in the scenario's objectives.", "type", "integer", "minimum", 0),
		"kind":      describe("The tier objective.", "type", "string", "enum", []string{kindRPOMet, kindRTOMet}),
		"status":    describe("Its outcome at the end of the idle run.", "type", "string", "enum", []string{"pending", "met", "failed", "unresolved"}),
	})
	if err != nil {
		return nil, err
	}
	restore, err := closedObject(reflect.TypeFor[ReportRestore](), "", map[string]*obj{
		"time":        at("The instant the restore or test ended."),
		"data":        describe("The data's id, or image.<box> for an image restore.", "type", "string"),
		"mode":        describe("The restore's mode.", "type", "string", "enum", []string{registry.ModeFull, registry.ModePartial, registry.ModePointInTime}),
		"policy":      describe("The policy whose copy it read.", "type", "string"),
		"from":        describe("The copy's target, as the restore named it.", "type", "string"),
		"at":          at("The copy's point in time, as the restore named it."),
		"test":        describe("Whether it was a test.", "type", "boolean"),
		"succeeded":   describe("Whether it succeeded.", "type", "boolean"),
		"rpo_seconds": seconds("The achieved RPO, in seconds."),
		"rpo_gb":      describe("The achieved RPO, in GB.", "type", "number", "minimum", 0),
		"rto_seconds": seconds("The achieved RTO, in seconds."),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[ReportDurability](), "The idle run's losses, tier objectives and the restores and tests that ended; absent without any.", map[string]*obj{
		"losses":   describe("The losses the data carry at the end, per data in scenario order.", "type", "array", "items", loss),
		"tiers":    describe("Each rpo_met and rto_met objective, in the objectives' order.", "type", "array", "items", tier),
		"restores": describe("The restores and tests that ended, the last 64, oldest first.", "type", "array", "items", restore),
	})
}

// healthySchema is the schema of the healthy run's summary, its figures of
// the map runMap's.
func healthySchema(runMap *obj) (*obj, error) {
	str := func(doc string) *obj { return describe(doc, "type", "string") }
	count := func(doc string) *obj { return describe(doc, "type", "integer", "minimum", 0) }
	number := func(doc string) *obj { return describe(doc, "type", "number") }
	healthySegment, err := closedObject(reflect.TypeFor[HealthySegment](), "", map[string]*obj{
		"id":                  str("The segment's id."),
		"customers":           count("Its customers at the end."),
		"lowest_active_apdex": describe("Its lowest minute Apdex, as it felt it, in its active time; null without an active minute.", "type", []string{"number", "null"}),
		"mean_response_time":  describe("Its journeys' mean response time, in seconds, weighted by arrivals; null without traffic.", "type", []string{"number", "null"}),
		"settle_level":        number("The settle level of its remembered satisfaction: the mean over the run's last seven days."),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[HealthySummary](), "The healthy run's summary: no event, no player action; null unless valid.", map[string]*obj{
		"outcome":             describe("How the run ended.", "type", "string", "enum", []string{"won", "lost"}),
		"reason":              str("Why: end, bankrupt or objective_failed:<index>."),
		"customers":           count("The customers at the end, every segment."),
		"lowest_active_apdex": describe("The lowest minute Apdex in active time; null without an active minute, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"mean_response_time":  describe("The mean response time, in seconds, weighted by arrivals; null without traffic, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"settle_level":        number("The settle level: the mean satisfaction over the run's last seven days, the first segment's."),
		"segments":            describe("The figures per segment, in scenario order, for every shape; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", healthySegment),
		"map":                 runMap,
	})
}

// mapSchema is the schema of a run's figures of the map (MS v0.5 §21.5).
func mapSchema() (*obj, error) {
	share := func(doc string) *obj { return describe(doc, "type", "number", "minimum", 0, "maximum", 1) }
	nullShare := func(doc string) *obj {
		return describe(doc, "type", []string{"number", "null"}, "minimum", 0, "maximum", 1)
	}
	journey, err := closedObject(reflect.TypeFor[MapJourney](), "", map[string]*obj{
		"journey":      describe("The journey, as its segment's: <segment>.<journey>.", "type", "string"),
		"most_blocked": nullShare("Its highest minute's share of requests blocked by the journey it requires; null when no minute measured it."),
	})
	if err != nil {
		return nil, err
	}
	workload, err := closedObject(reflect.TypeFor[MapWorkload](), "", map[string]*obj{
		"workload":       describe("The workload's id.", "type", "string"),
		"lowest_success": nullShare("Its lowest minute's successful share of arrivals; null without traffic."),
	})
	if err != nil {
		return nil, err
	}
	third, err := closedObject(reflect.TypeFor[MapThirdParty](), "", map[string]*obj{
		"third_party": describe("The third party's id.", "type", "string"),
		"lost":        describe("Its events lost over the run: its workloads' rejected and timed-out arrivals.", "type", "number", "minimum", 0),
	})
	if err != nil {
		return nil, err
	}
	io, err := closedObject(reflect.TypeFor[MapIOBox](), "", map[string]*obj{
		"box":             describe("The box's id.", "type", "string"),
		"highest_busy":    share("Its I/O queue's highest busy share at a minute's end."),
		"highest_backlog": describe("Its I/O queue's highest backlog at a minute's end, in calls.", "type", "number", "minimum", 0),
	})
	if err != nil {
		return nil, err
	}
	return closedObject(reflect.TypeFor[ReportMap](), "The run's figures of the map; absent for a map without a journey that requires another, a workload, a third party or a box whose calls meet an I/O queue.", map[string]*obj{
		"journeys":      describe("Each journey that requires another, in scenario order.", "type", "array", "items", journey),
		"workloads":     describe("Each workload, in file order.", "type", "array", "items", workload),
		"third_parties": describe("Each third party, in file order.", "type", "array", "items", third),
		"io_boxes":      describe("Each box whose calls meet an I/O queue, in scenario order.", "type", "array", "items", io),
	})
}

// loadsSchema is the schema of the healthy run's per-source shares (MS
// v0.5 §11.6).
func loadsSchema() (*obj, error) {
	share := func(doc string) *obj { return describe(doc, "type", "number", "minimum", 0, "maximum", 1) }
	source, err := closedObject(reflect.TypeFor[LoadShare](), "", map[string]*obj{
		"source":       describe("The source: a segment, a segment's journey (<segment>.<journey>) or a workload (workload.<id>).", "type", "string"),
		"calls_share":  share("Its share of the box's calls over the healthy run."),
		"cpu_share":    share("Its share of the box's processor use at the box's peak of it; absent when none is used."),
		"io_share":     share("Its share of the box's disk I/O use at the box's peak of it; absent when none is used."),
		"memory_share": share("Its share of the box's memory held in flight at the box's peak of it; absent when none is held."),
	})
	if err != nil {
		return nil, err
	}
	load, err := closedObject(reflect.TypeFor[ReportLoad](), "", map[string]*obj{
		"box":     describe("The box's id.", "type", "string"),
		"sources": describe("Each source calling it, in the order of the call trees.", "type", "array", "items", source),
	})
	if err != nil {
		return nil, err
	}
	return describe("At each box several sources call, each one's shares of its calls and resources in the healthy run; absent without such a box.", "type", "array", "items", load), nil
}

func describe(doc string, kv ...any) *obj { return newObj(append([]any{"description", doc}, kv...)...) }

// nullable is the object schema o, admitting null too.
func nullable(o *obj) *obj { return o.set("type", []string{"object", "null"}) }

// closedObject is the schema of struct type t, described by doc when it is
// not empty: its fields' schemas from props, by JSON name, in the type's
// order; every field required but those omitted when empty; no other
// property. A field without a schema, or a schema naming no field, is an
// error.
func closedObject(t reflect.Type, doc string, props map[string]*obj) (*obj, error) {
	properties := newObj()
	required := []string{}
	for i := range t.NumField() {
		name, opts, _ := strings.Cut(t.Field(i).Tag.Get("json"), ",")
		p, ok := props[name]
		if !ok {
			return nil, fmt.Errorf("validate: schema: %s.%s has no schema", t.Name(), name)
		}
		properties.set(name, p)
		if opts != "omitempty" {
			required = append(required, name)
		}
	}
	if len(properties.keys) != len(props) {
		return nil, fmt.Errorf("validate: schema: %s has schemas for fields it does not have", t.Name())
	}
	o := newObj()
	if doc != "" {
		o.set("description", doc)
	}
	return o.set("type", "object").set("properties", properties).set("required", required).set("additionalProperties", false), nil
}
