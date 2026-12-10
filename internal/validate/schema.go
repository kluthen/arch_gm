package validate

// @spec-link [[entity_validation_report]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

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
	number := func(doc string) *obj { return describe(doc, "type", "number") }
	money := func(doc string) *obj { return describe(doc, "type", "string", "pattern", moneySyntax) }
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
	idleSegment, err := closedObject(reflect.TypeFor[IdleSegment](), "", map[string]*obj{
		"id":                           str("The segment's id."),
		"customers":                    count("Its customers at the end."),
		"bad_service_customer_minutes": number("Its customer-minutes of bad service."),
	})
	if err != nil {
		return nil, err
	}
	idle, err := closedObject(reflect.TypeFor[IdleSummary](), "The idle run's summary: every event, no player action; null unless valid.", map[string]*obj{
		"outcome":                      outcome("How the run ended."),
		"reason":                       str("Why: end, bankrupt or objective_failed:<index>."),
		"end":                          at("The instant the run ended."),
		"cash":                         money("The balance at the end."),
		"lowest_balance":               money("The lowest balance, at the start or at a minute's end."),
		"lowest_balance_at":            at("The first instant the lowest balance was reached."),
		"customers":                    count("The customers at the end, every segment."),
		"bad_service_customer_minutes": number("The customer-minutes of bad service, every segment."),
		"segments":                     describe("The same per segment, in scenario order; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", idleSegment),
	})
	if err != nil {
		return nil, err
	}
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
	healthy, err := closedObject(reflect.TypeFor[HealthySummary](), "The healthy run's summary: no event, no player action; null unless valid.", map[string]*obj{
		"outcome":             outcome("How the run ended."),
		"reason":              str("Why: end, bankrupt or objective_failed:<index>."),
		"customers":           count("The customers at the end, every segment."),
		"lowest_active_apdex": describe("The lowest minute Apdex in active time; null without an active minute, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"mean_response_time":  describe("The mean response time, in seconds, weighted by arrivals; null without traffic, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"settle_level":        number("The settle level: the mean satisfaction over the run's last seven days, the first segment's."),
		"segments":            describe("The figures per segment, in scenario order, for every shape; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", healthySegment),
	})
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
	var required []string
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
