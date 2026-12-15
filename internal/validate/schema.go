package validate

// @spec-link [[entity_validation_report]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/kluthen/arch_gm/internal/jsonschema"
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
	str := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "string") }
	integer := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer") }
	count := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer", "minimum", 0) }
	at := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "string", "pattern", instantSyntax)
	}
	outcome := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "string", "enum", []string{"won", "lost"})
	}
	stage := jsonschema.Describe("The stage: 1 parse, 2 schema, 3 references and semantics, 4 the runs, 5 events fire, 6 felt or unnoticed, 7 determinism.",
		"type", "integer", "minimum", 1, "maximum", StageDeterminism)

	scen, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportScenario](), "The scenario validated, once stages 1 to 3 have passed; null before.", map[string]*jsonschema.Obj{
		"id":     jsonschema.Describe("The scenario's id.", "type", "string", "minLength", 1),
		"sha256": jsonschema.Describe("The scenario hash: the canonical scenario JSON's SHA-256.", "type", "string", "pattern", hashSyntax),
	})
	if err != nil {
		return nil, err
	}
	finding, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportFinding](), "", map[string]*jsonschema.Obj{
		"stage":   stage,
		"code":    jsonschema.Describe("The rule broken, a stable snake_case word.", "type", "string", "pattern", "^[a-z][a-z0-9_]*$"),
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
	accept, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportAccept](), "An offered event's accept run: the idle run with the offer accepted as it opens, every occurrence for a background offer.", map[string]*jsonschema.Obj{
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
	event, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportEvent](), "", map[string]*jsonschema.Obj{
		"id":                          str("The event's id."),
		"kind":                        str("The event's kind."),
		"target":                      str("What it acts on, by its kind: a box, a segment, a site or a part; empty for a kind without a target."),
		"expect":                      jsonschema.Describe("What the game master declared.", "type", "string", "enum", []string{expectFelt, expectUnnoticed, expectOffered}),
		"windowed":                    jsonschema.Describe("Whether the tick was drawn in a window.", "type", "boolean"),
		"tick":                        count("The event's tick, drawn at load for a windowed event."),
		"time":                        at("The event's instant."),
		"outcome":                     jsonschema.Describe("Its fired status in the idle run.", "type", "string", "enum", []string{"fired_with_effect"}),
		"measured":                    jsonschema.Describe("What the ablation measured; barely_felt only for an offered event, which its accept run judges.", "type", "string", "enum", []string{expectFelt, expectUnnoticed, BarelyFelt.String()}),
		"max_satisfaction_difference": jsonschema.Describe("The largest remembered satisfaction difference at a minute's end, with and without the event.", "type", "number", "minimum", 0),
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
	warning, err := jsonschema.FieldObject("validate", reflect.TypeFor[Warning](), "", map[string]*jsonschema.Obj{
		"code":    jsonschema.Describe("The warning.", "type", "string", "enum", warningCodes),
		"message": str("What the scenario does, for the game master."),
	})
	if err != nil {
		return nil, err
	}
	top, err := jsonschema.FieldObject("validate", reflect.TypeFor[Report](), "", map[string]*jsonschema.Obj{
		"format":        jsonschema.Describe("The document's format.", "const", ReportFormat),
		"version":       jsonschema.Describe("The format version.", "enum", []int{ReportVersion}),
		"engine":        jsonschema.Describe("The engine version that wrote the report.", "type", "string", "minLength", 1),
		"scenario":      nullable(scen),
		"valid":         jsonschema.Describe("Whether every stage passed.", "type", "boolean"),
		"stage":         jsonschema.Describe("The last stage run: 7 when valid.", "type", "integer", "minimum", 1, "maximum", StageDeterminism),
		"findings":      jsonschema.Describe("The last stage's findings, in its order; [] when valid.", "type", "array", "items", finding),
		"idle":          nullable(idle),
		"runway_months": jsonschema.Describe("The runway at zero customers, in months: the starting cash over the monthly costs at the start; null when those costs are zero or the scenario is invalid.", "type", []string{"number", "null"}),
		"healthy":       nullable(healthy),
		"events":        jsonschema.Describe("Each event in file order; null unless valid.", "type", []string{"array", "null"}, "items", event),
		"renewals":      jsonschema.Describe("Each contract renewal decided in the healthy or the idle run, paired by account and rank; absent without one.", "type", "array", "items", renewal),
		"hardware":      hardware,
		"loads":         loads,
		"warnings":      jsonschema.Describe("What is probably a mistake; warnings do not fail validation. [] when none.", "type", "array", "items", warning),
	})
	if err != nil {
		return nil, err
	}
	o := jsonschema.New(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm validation report (%s, version %d)", ReportFormat, ReportVersion),
		"description", "Generated by archgm schema validation-report from the engine's types; do not edit.",
	)
	o.Merge(top)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// renewalSchema is the schema of a renewal in the report: its account and
// rank, and the draw each run decided it with.
func renewalSchema() (*jsonschema.Obj, error) {
	draw, err := jsonschema.FieldObject("validate", reflect.TypeFor[RenewalDraw](), "The renewal as one run decided it; null when that run did not decide it.", map[string]*jsonschema.Obj{
		"time":        jsonschema.Describe("The renewal's instant.", "type", "string", "pattern", instantSyntax),
		"drawn":       jsonschema.Describe("The value drawn from the account's stream, u.", "type", "number", "minimum", 0, "exclusiveMaximum", 1),
		"probability": jsonschema.Describe("The probability of renewing, p.", "type", "number", "minimum", 0, "maximum", 1),
		"renewed":     jsonschema.Describe("Whether it renewed: drawn below probability.", "type", "boolean"),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[ReportRenewal](), "", map[string]*jsonschema.Obj{
		"segment": jsonschema.Describe("The contract segment's id.", "type", "string"),
		"account": jsonschema.Describe("The account's id.", "type", "string"),
		"renewal": jsonschema.Describe("Which of its renewals, from 1.", "type", "integer", "minimum", 1),
		"healthy": nullable(draw),
		"idle":    nullable(draw),
	})
}

// hardwareSchema is the schema of the report's hardware block: the idle
// run's hardware failures.
func hardwareSchema() (*jsonschema.Obj, error) {
	failure, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportFailure](), "", map[string]*jsonschema.Obj{
		"time": jsonschema.Describe("The failure's instant.", "type", "string", "pattern", instantSyntax),
		"part": jsonschema.Describe("The part's id.", "type", "string"),
		"effect": jsonschema.Describe("What failing did then: the array degraded or lost, the box down, the site unreachable or offline, the UPS down, or none for a part with another of its kind working.",
			"type", "string", "enum", []sim.FailureEffect{sim.FailureArrayDegraded, sim.FailureArrayLost, sim.FailureBoxDown, sim.FailureSiteUnreachable,
				sim.FailureSiteOffline, sim.FailureUPSDown, sim.FailureNone}),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[ReportHardware](), "What a scenario with a hardware block adds; absent without one.", map[string]*jsonschema.Obj{
		"failures": jsonschema.Describe("Each hardware failure the idle run draws, in the order they happen; [] when none.", "type", "array", "items", failure),
	})
}

// idleSchema is the schema of the idle run's summary, its figures of the
// map runMap's.
func idleSchema(runMap, durability *jsonschema.Obj) (*jsonschema.Obj, error) {
	str := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "string") }
	count := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer", "minimum", 0) }
	number := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "number") }
	money := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "string", "pattern", moneySyntax)
	}
	at := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "string", "pattern", instantSyntax)
	}
	idleSegment, err := jsonschema.FieldObject("validate", reflect.TypeFor[IdleSegment](), "", map[string]*jsonschema.Obj{
		"id":                           str("The segment's id."),
		"customers":                    count("Its customers at the end."),
		"bad_service_customer_minutes": number("Its customer-minutes of bad service."),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[IdleSummary](), "The idle run's summary: every event, no player action; null unless valid.", map[string]*jsonschema.Obj{
		"outcome":                      jsonschema.Describe("How the run ended.", "type", "string", "enum", []string{"won", "lost"}),
		"reason":                       str("Why: end, bankrupt or objective_failed:<index>."),
		"end":                          at("The instant the run ended."),
		"cash":                         money("The balance at the end."),
		"lowest_balance":               money("The lowest balance, at the start or at a minute's end."),
		"lowest_balance_at":            at("The first instant the lowest balance was reached."),
		"customers":                    count("The customers at the end, every segment."),
		"bad_service_customer_minutes": number("The customer-minutes of bad service, every segment."),
		"segments":                     jsonschema.Describe("The same per segment, in scenario order; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", idleSegment),
		"map":                          runMap,
		"durability":                   durability,
	})
}

// durabilitySchema is the schema of the idle run's durability figures (MS
// v0.5 §15.3, §23).
func durabilitySchema() (*jsonschema.Obj, error) {
	at := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "string", "pattern", instantSyntax)
	}
	seconds := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer", "minimum", 0) }
	loss, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportLoss](), "", map[string]*jsonschema.Obj{
		"data":        jsonschema.Describe("The data's id.", "type", "string"),
		"time":        at("The loss's instant."),
		"share":       jsonschema.Describe("The share of the data lost, above 0 and at most 1.", "type", "number", "exclusiveMinimum", 0, "maximum", 1),
		"settled":     jsonschema.Describe("Whether the loss was settled by the end of the run.", "type", "boolean"),
		"restored":    jsonschema.Describe("Whether a restore settled it.", "type", "boolean"),
		"rpo_seconds": jsonschema.Describe("The achieved RPO, in seconds; null when no restore settled the loss.", "type", []string{"integer", "null"}, "minimum", 0),
		"rto_seconds": jsonschema.Describe("The achieved RTO, in seconds; null when no restore settled the loss.", "type", []string{"integer", "null"}, "minimum", 0),
		"b":           jsonschema.Describe("The shock the customers felt, 0 when the loss is not settled.", "type", "number", "minimum", 0, "maximum", 1),
	})
	if err != nil {
		return nil, err
	}
	tier, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportTier](), "", map[string]*jsonschema.Obj{
		"objective": jsonschema.Describe("The objective's index in the scenario's objectives.", "type", "integer", "minimum", 0),
		"kind":      jsonschema.Describe("The tier objective.", "type", "string", "enum", []string{kindRPOMet, kindRTOMet}),
		"status":    jsonschema.Describe("Its outcome at the end of the idle run.", "type", "string", "enum", []string{"pending", "met", "failed", "unresolved"}),
	})
	if err != nil {
		return nil, err
	}
	restore, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportRestore](), "", map[string]*jsonschema.Obj{
		"time":        at("The instant the restore or test ended."),
		"data":        jsonschema.Describe("The data's id, or image.<box> for an image restore.", "type", "string"),
		"mode":        jsonschema.Describe("The restore's mode.", "type", "string", "enum", []string{registry.ModeFull, registry.ModePartial, registry.ModePointInTime}),
		"policy":      jsonschema.Describe("The policy whose copy it read.", "type", "string"),
		"from":        jsonschema.Describe("The copy's target, as the restore named it.", "type", "string"),
		"at":          at("The copy's point in time, as the restore named it."),
		"test":        jsonschema.Describe("Whether it was a test.", "type", "boolean"),
		"succeeded":   jsonschema.Describe("Whether it succeeded.", "type", "boolean"),
		"rpo_seconds": seconds("The achieved RPO, in seconds."),
		"rpo_gb":      jsonschema.Describe("The achieved RPO, in GB.", "type", "number", "minimum", 0),
		"rto_seconds": seconds("The achieved RTO, in seconds."),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[ReportDurability](), "The idle run's losses, tier objectives and the restores and tests that ended; absent without any.", map[string]*jsonschema.Obj{
		"losses":   jsonschema.Describe("The losses the data carry at the end, per data in scenario order.", "type", "array", "items", loss),
		"tiers":    jsonschema.Describe("Each rpo_met and rto_met objective, in the objectives' order.", "type", "array", "items", tier),
		"restores": jsonschema.Describe("The restores and tests that ended, the last 64, oldest first.", "type", "array", "items", restore),
	})
}

// healthySchema is the schema of the healthy run's summary, its figures of
// the map runMap's.
func healthySchema(runMap *jsonschema.Obj) (*jsonschema.Obj, error) {
	str := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "string") }
	count := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "integer", "minimum", 0) }
	number := func(doc string) *jsonschema.Obj { return jsonschema.Describe(doc, "type", "number") }
	healthySegment, err := jsonschema.FieldObject("validate", reflect.TypeFor[HealthySegment](), "", map[string]*jsonschema.Obj{
		"id":                  str("The segment's id."),
		"customers":           count("Its customers at the end."),
		"lowest_active_apdex": jsonschema.Describe("Its lowest minute Apdex, as it felt it, in its active time; null without an active minute.", "type", []string{"number", "null"}),
		"mean_response_time":  jsonschema.Describe("Its journeys' mean response time, in seconds, weighted by arrivals; null without traffic.", "type", []string{"number", "null"}),
		"settle_level":        number("The settle level of its remembered satisfaction: the mean over the run's last seven days."),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[HealthySummary](), "The healthy run's summary: no event, no player action; null unless valid.", map[string]*jsonschema.Obj{
		"outcome":             jsonschema.Describe("How the run ended.", "type", "string", "enum", []string{"won", "lost"}),
		"reason":              str("Why: end, bankrupt or objective_failed:<index>."),
		"customers":           count("The customers at the end, every segment."),
		"lowest_active_apdex": jsonschema.Describe("The lowest minute Apdex in active time; null without an active minute, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"mean_response_time":  jsonschema.Describe("The mean response time, in seconds, weighted by arrivals; null without traffic, and beyond one segment with one journey.", "type", []string{"number", "null"}),
		"settle_level":        number("The settle level: the mean satisfaction over the run's last seven days, the first segment's."),
		"segments":            jsonschema.Describe("The figures per segment, in scenario order, for every shape; absent for one segment with one journey whose remembered satisfaction is its stock.", "type", "array", "items", healthySegment),
		"map":                 runMap,
	})
}

// mapSchema is the schema of a run's figures of the map (MS v0.5 §21.5).
func mapSchema() (*jsonschema.Obj, error) {
	share := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "number", "minimum", 0, "maximum", 1)
	}
	nullShare := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", []string{"number", "null"}, "minimum", 0, "maximum", 1)
	}
	journey, err := jsonschema.FieldObject("validate", reflect.TypeFor[MapJourney](), "", map[string]*jsonschema.Obj{
		"journey":      jsonschema.Describe("The journey, as its segment's: <segment>.<journey>.", "type", "string"),
		"most_blocked": nullShare("Its highest minute's share of requests blocked by the journey it requires; null when no minute measured it."),
	})
	if err != nil {
		return nil, err
	}
	workload, err := jsonschema.FieldObject("validate", reflect.TypeFor[MapWorkload](), "", map[string]*jsonschema.Obj{
		"workload":       jsonschema.Describe("The workload's id.", "type", "string"),
		"lowest_success": nullShare("Its lowest minute's successful share of arrivals; null without traffic."),
	})
	if err != nil {
		return nil, err
	}
	third, err := jsonschema.FieldObject("validate", reflect.TypeFor[MapThirdParty](), "", map[string]*jsonschema.Obj{
		"third_party": jsonschema.Describe("The third party's id.", "type", "string"),
		"lost":        jsonschema.Describe("Its events lost over the run: its workloads' rejected and timed-out arrivals.", "type", "number", "minimum", 0),
	})
	if err != nil {
		return nil, err
	}
	io, err := jsonschema.FieldObject("validate", reflect.TypeFor[MapIOBox](), "", map[string]*jsonschema.Obj{
		"box":             jsonschema.Describe("The box's id.", "type", "string"),
		"highest_busy":    share("Its I/O queue's highest busy share at a minute's end."),
		"highest_backlog": jsonschema.Describe("Its I/O queue's highest backlog at a minute's end, in calls.", "type", "number", "minimum", 0),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.FieldObject("validate", reflect.TypeFor[ReportMap](), "The run's figures of the map; absent for a map without a journey that requires another, a workload, a third party or a box whose calls meet an I/O queue.", map[string]*jsonschema.Obj{
		"journeys":      jsonschema.Describe("Each journey that requires another, in scenario order.", "type", "array", "items", journey),
		"workloads":     jsonschema.Describe("Each workload, in file order.", "type", "array", "items", workload),
		"third_parties": jsonschema.Describe("Each third party, in file order.", "type", "array", "items", third),
		"io_boxes":      jsonschema.Describe("Each box whose calls meet an I/O queue, in scenario order.", "type", "array", "items", io),
	})
}

// loadsSchema is the schema of the healthy run's per-source shares (MS
// v0.5 §11.6).
func loadsSchema() (*jsonschema.Obj, error) {
	share := func(doc string) *jsonschema.Obj {
		return jsonschema.Describe(doc, "type", "number", "minimum", 0, "maximum", 1)
	}
	source, err := jsonschema.FieldObject("validate", reflect.TypeFor[LoadShare](), "", map[string]*jsonschema.Obj{
		"source":       jsonschema.Describe("The source: a segment, a segment's journey (<segment>.<journey>) or a workload (workload.<id>).", "type", "string"),
		"calls_share":  share("Its share of the box's calls over the healthy run."),
		"cpu_share":    share("Its share of the box's processor use at the box's peak of it; absent when none is used."),
		"io_share":     share("Its share of the box's disk I/O use at the box's peak of it; absent when none is used."),
		"memory_share": share("Its share of the box's memory held in flight at the box's peak of it; absent when none is held."),
	})
	if err != nil {
		return nil, err
	}
	load, err := jsonschema.FieldObject("validate", reflect.TypeFor[ReportLoad](), "", map[string]*jsonschema.Obj{
		"box":     jsonschema.Describe("The box's id.", "type", "string"),
		"sources": jsonschema.Describe("Each source calling it, in the order of the call trees.", "type", "array", "items", source),
	})
	if err != nil {
		return nil, err
	}
	return jsonschema.Describe("At each box several sources call, each one's shares of its calls and resources in the healthy run; absent without such a box.", "type", "array", "items", load), nil
}

// nullable is the object schema o, admitting null too.
func nullable(o *jsonschema.Obj) *jsonschema.Obj { return o.Set("type", []string{"object", "null"}) }
