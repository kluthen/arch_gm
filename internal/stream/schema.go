package stream

// @spec-link [[specification_state_stream]]
// @spec-link [[req_state_stream]]
// @spec-link [[specification_v03_stream_additions]]
// @spec-link [[rule_open_box_state_and_upcoming_kind]]

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"strings"

	"github.com/kluthen/arch_gm/internal/live"
	"github.com/kluthen/arch_gm/internal/view"
)

// The value syntaxes the schema states.
const (
	moneySyntax   = `^-?[0-9]+\.[0-9]{2}$`
	instantSyntax = `^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`
)

// docs describes every field of every type a message holds, by the Go
// type's name and the field's JSON name. A field without a description is
// an error, so the schema follows the types.
var docs = map[string]string{
	"stream.Header.type": "The message's type, also its server-sent event's name.",
	"stream.Header.seq":  "The message's number in its stream, from 1; a reconnected stream starts afresh at 1.",
	"stream.Header.tick": "The tick the message is about: an entry's own tick, a frame's to_tick, the tick the stream opened or ended at.",

	"stream.Hello.api":                  "The engine API's version.",
	"stream.Hello.game":                 "The game's id in the server; null for a headless stream.",
	"stream.Hello.scenario":             "The scenario played.",
	"stream.Hello.start":                "The scenario's start, tick 0's instant.",
	"stream.Hello.end":                  "The scenario's end.",
	"stream.Hello.view":                 "The view the stream is rendered through.",
	"stream.Hello.observables":          "The observables of the view, in the game's order.",
	"stream.HelloScenario.id":           "The scenario's id.",
	"stream.HelloScenario.title":        "The scenario's title.",
	"stream.ObservableEntry.name":       "The observable's stable name.",
	"stream.ObservableEntry.unit":       "Its unit.",
	"stream.Frame.from_tick":            "The span's first tick.",
	"stream.Frame.to_tick":              "The tick the span ends at: the ticks from_tick to to_tick - 1 ran in it.",
	"stream.Frame.time":                 "to_tick's instant.",
	"stream.Frame.status":               "The game's status at the span's end.",
	"stream.Frame.observables":          "Each box's sampled reading (box.observable), aggregated over the minute samples taken in the span.",
	"stream.Frame.customers":            "The customers at the span's end.",
	"stream.Frame.mrr":                  "The monthly recurring revenue at the span's end.",
	"stream.Frame.cash":                 "The cash at the span's end.",
	"stream.Frame.unbilled":             "The usage not yet billed at the span's end.",
	"stream.Frame.segments":             "The customers per segment at the span's end, by the segment's id.",
	"stream.Frame.objectives":           "Each objective's status at the span's end, in file order.",
	"stream.Frame.durability":           "The backups at the span's end, with the durability section only: runs' progress, restores' phases and continuous windows; the same in both views.",
	"stream.FrameOmniscient.durability": "The backups' hidden state at the span's end, with the durability section only: each data's lost share, each copy's usability, each transfer's rate and line shares.",
	"stream.FrameDurability.runs":       "Each run in progress.",
	"stream.FrameDurability.restores":   "Each restore, test, image restore or reinstall in progress.",
	"stream.FrameDurability.windows":    "Each continuous policy's restorable window; a policy with none is left out.",
	"stream.FrameRun.policy":            "The run's policy.",
	"stream.FrameRun.target":            "The target the run is writing.",
	"stream.FrameRun.progress":          "The share of the run's expected size moved, from 0 to 1.",
	"stream.FrameRestore.box":           "The box the restore runs on.",
	"stream.FrameRestore.what":          "What it restores: data.<id> or image.<box>.",
	"stream.FrameRestore.phase":         "start, fetch, copy, log or replay.",
	"stream.FrameRestore.test":          "Whether it is a test.",
	"stream.FrameRestore.expected_end":  "The instant the restore is expected to end, worked out on each read; absent when the end is not known (a phase with no rate).",
	"stream.FrameRestore.progress":      "The share of the copy moved, from 0 to 1.",
	"stream.FrameRestore.paused":        "Whether the copy is paused, a line or the copy's target being down.",
	"stream.FrameWindow.policy":         "The continuous policy.",
	"stream.FrameWindow.from":           "The oldest point in time a restore can reach.",
	"stream.FrameWindow.to":             "The close of the last log segment shipped whole.",
	"stream.Frame.hardware_rev": "A counter of the hardware changes the player can know, at the span's end, the same in both views: " +
		"read the state again when it moves. Only in a game with a hardware block.",
	"stream.ObjectiveStatus.index":  "The objective's place in the scenario, from 0.",
	"stream.ObjectiveStatus.status": "Its status.",
	"stream.Reading.nodata_minutes": "The minutes of the span whose sample was no data; 0 when the span took no sample.",
	"stream.Frame.speed":            "A live game's speed; left out of a headless stream.",
	"stream.Frame.omniscient":       "What the omniscient view adds; left out of the player view.",
	"stream.Aggregate.min":          "The least sample with data in the span; null for no data.",
	"stream.Aggregate.max":          "The greatest sample with data in the span; null for no data.",
	"stream.Aggregate.mean":         "The mean of the samples with data in the span; null for no data.",
	"stream.Aggregate.last":         "The span's last sample; null for no data.",
	"stream.Aggregate.samples":      "The samples taken in the span. With 0, the four values repeat the latest sample, null when that sample was no data.",
	"stream.FrameSpeed.target":      "The speed asked: 1, 10, 100, 1000, 10000 or max.",
	"stream.FrameSpeed.achieved":    "The speed achieved, in game seconds per real second.",
	"stream.FrameOmniscient.observables": "Every omniscient-only observable (flow quantities, satisfaction, accumulators) " +
		"aggregated per tick over the span, samples counting the ticks.",
	"stream.FrameOmniscient.boxes": "Each box's whole state at the span's end.",
	"stream.FrameOmniscient.lanes": "A scenario with more boxes only: the lanes block, one entry per call (one lane on one line) of every " +
		"segment's journeys, in scenario then file order, then the workloads, in file order; a display feed, not observables.",
	"view.LaneCall.source_kind": "The call's source's kind: segment, internal (a workload with no source) or third_party " +
		"(a workload its third party sends).",
	"view.LaneCall.source":        "The segment's id, the workload's for internal traffic, or the third party's.",
	"view.LaneCall.journey":       "The segment's journey's id, or the workload's id in the journey's place; left out for a segment's single journey.",
	"view.LaneCall.step":          "The call's step id in its tree: its box's id when the scenario names none.",
	"view.LaneCall.from":          "The line's calling end: the calling box, or for the tree's first call the segment or third party; left out for internal traffic's first step.",
	"view.LaneCall.to":            "The line's called end: the box the call reaches.",
	"view.LaneCall.offered":       "The calls per second offered to the box, the last minute's mean; null before the stream's first minute ends.",
	"view.LaneCall.admitted":      "The calls per second the box admitted, the last minute's mean; null before the stream's first minute ends.",
	"view.BoxStatus.id":           "The box's id.",
	"view.BoxStatus.state":        "Its state. Known values: up, down, restarting, resizing; a later version may add others.",
	"view.BoxStatus.size":         "The size it runs at.",
	"view.BoxStatus.billed_size":  "The size it is billed at: the new one from a resize's start.",
	"view.BoxStatus.own_action":   "The player's own restart or resize is in progress.",
	"view.BoxStatus.pending_tick": "The tick of its pending completion; null when none.",

	"stream.Notice.kind":          "The notice's kind.",
	"stream.Notice.severity":      "Its severity.",
	"stream.Notice.text":          "The sentence the player reads.",
	"stream.Notice.fields":        "Its fields, in order.",
	"stream.NoticeField.name":     "The field's name.",
	"stream.NoticeField.value":    "Its value as text, in its canonical form.",
	"stream.Action.kind":          "The action: restart, resize, alert_set, alert_delete or alert_ack.",
	"stream.Action.target":        "The box acted on; left out for the alert actions.",
	"stream.Action.params":        "The action's parameters; {} when there is none.",
	"stream.Action.size":          "For a resize that started an action in progress, the new size; left out otherwise.",
	"stream.Action.up_at":         "For a box action that started an action in progress, the instant the box is due up; left out otherwise.",
	"stream.Action.started_tick":  "For a box action that started an action in progress, the tick it started at; left out otherwise.",
	"stream.Action.done_tick":     "For a box action that started an action in progress, the tick it completes at; left out otherwise.",
	"view.Size.id":                "The size's id.",
	"view.Size.vcpu":              "Its virtual CPUs.",
	"view.Size.ram_mb":            "Its memory, in MB.",
	"view.Size.disk_gb":           "Its disk, in GB.",
	"view.Size.price_per_month":   "Its monthly price.",
	"stream.Alert.rule":           "The rule's id.",
	"stream.Alert.condition":      "The rule's condition, as set.",
	"stream.Alert.state":          "The alert's new state; deleted when its rule was deleted.",
	"stream.Alert.unit":           "The unit of the condition's observable.",
	"stream.Alert.value":          "The condition's observable's value then: a number in its unit, money as a decimal string, null for no data.",
	"stream.Ledger.kind":          "The entry's kind.",
	"stream.Ledger.subject":       "The id of the segment, box or expense line it is for.",
	"stream.Ledger.description":   "The entry, for people.",
	"stream.Ledger.amount":        "Its signed amount.",
	"stream.Ledger.balance_after": "The cash once it is booked.",
	"stream.Speed.status":         "The game's status.",
	"stream.Speed.target":         "The target speed: 1, 10, 100, 1000, 10000 or max.",
	"stream.Speed.until":          "The run-until bound in force; null when none.",
	"stream.Speed.held_by":        "The ids of the alert rules holding the speed at x1, in the order they were set; [] when none.",
	"stream.Speed.reason":         "Why it changed: alert is an alert that fired, alert_released the last alert holding the speed released, offer an offer that opened.",
	"stream.End.result":           "The end-of-game result in the stream's view.",

	"session.Result.omniscient":                           "What the omniscient view adds; left out of the player view.",
	"view.Result.outcome":                                 "won or lost.",
	"view.Result.reason":                                  "Why the game ended.",
	"view.Result.failures":                                "The failures that lost it.",
	"view.Result.end":                                     "The instant the game ended.",
	"view.Result.cash":                                    "The cash at the end.",
	"view.Result.lowest_balance":                          "The lowest balance over the game.",
	"view.Result.unbilled":                                "The usage not yet billed at the end.",
	"view.Result.hardware_costs":                          "What owned hardware cost over the game; absent without a hardware block.",
	"view.HardwareCosts.purchases":                        "The parts bought.",
	"view.HardwareCosts.travel":                           "The trips to sites.",
	"view.HardwareCosts.interventions":                    "The interventions, remote hands and contractors together.",
	"view.HardwareCosts.service_fees":                     "The internet lines' and support contracts' monthly fees.",
	"view.Result.objectives":                              "Each objective's status at the end.",
	"view.Result.segments":                                "Each segment's figures.",
	"view.Result.mrr":                                     "The monthly recurring revenue at the end, in total.",
	"view.ObjectiveResult.index":                          "The objective's place in the scenario, from 0.",
	"view.ObjectiveResult.kind":                           "Its kind.",
	"view.ObjectiveResult.status":                         "Its status at the end.",
	"view.SegmentResult.id":                               "The segment's id.",
	"view.SegmentResult.customers_start":                  "Its customers at the start.",
	"view.SegmentResult.customers_end":                    "Its customers at the end.",
	"view.SegmentResult.won":                              "The customers won.",
	"view.SegmentResult.lost_unhappy":                     "The customers lost unhappy with the service.",
	"view.SegmentResult.lost_other":                       "The customers lost otherwise.",
	"view.SegmentResult.not_won":                          "The customers not won because of the service.",
	"view.SegmentResult.mrr_start":                        "Its monthly recurring revenue at the start.",
	"view.SegmentResult.mrr_end":                          "Its monthly recurring revenue at the end.",
	"view.SegmentResult.kind":                             "Its kind.",
	"view.SegmentResult.won_acquisition":                  "Of won, those won by acquisition.",
	"view.SegmentResult.won_push":                         "Of won, those won from marketing pushes.",
	"view.SegmentResult.won_offer":                        "Of won, those brought by offers.",
	"view.SegmentResult.accounts":                         "A contract segment's accounts with their outcomes, in list order; left out for any other kind.",
	"view.SegmentResult.renewed":                          "A contract segment's accounts renewed; left out for any other kind.",
	"view.SegmentResult.lost_accounts":                    "A contract segment's accounts lost; left out for any other kind.",
	"view.SegmentResult.pending":                          "A contract segment's accounts pending; left out for any other kind.",
	"view.AccountResult.id":                               "The account's id.",
	"view.AccountResult.label":                            "Its label.",
	"view.AccountResult.outcome":                          "renewed (in the game, not lost since), lost, pending (its renewal at or after the end, its renewal_upcoming given) or in_term.",
	"view.AccountResult.cause":                            "A lost account's cause; left out otherwise.",
	"view.OmniscientResult.reputation":                    "The company's reputation at the end.",
	"view.OmniscientSegment.remembered":                   "Its remembered satisfaction at the end.",
	"view.OmniscientResult.segments":                      "Each segment's hidden figures.",
	"view.OmniscientSegment.id":                           "The segment's id.",
	"view.OmniscientSegment.satisfaction":                 "Its satisfaction at the end.",
	"view.OmniscientSegment.bad_service_customer_minutes": "Its customer-minutes of bad service over the game.",
}

// overrides are the fields whose schema says more than their Go type.
var overrides = map[string][]any{
	"stream.Header.seq":                  {"type", "integer", "minimum", 1},
	"stream.Header.tick":                 {"type", "integer", "minimum", 0},
	"stream.Hello.start":                 {"type", "string", "pattern", instantSyntax},
	"stream.Hello.end":                   {"type", "string", "pattern", instantSyntax},
	"stream.Hello.view":                  {"type", "string", "enum", []string{"player", "omniscient"}},
	"stream.ObservableEntry.unit":        {"type", "string", "enum", []string{"percent", "count", "money", "number"}},
	"stream.Frame.from_tick":             {"type", "integer", "minimum", 0},
	"stream.Frame.to_tick":               {"type", "integer", "minimum", 0},
	"stream.Frame.time":                  {"type", "string", "pattern", instantSyntax},
	"stream.Frame.status":                {"type", "string", "enum", []string{"stopped", "running", "ended"}},
	"stream.Frame.mrr":                   {"type", "string", "pattern", moneySyntax},
	"stream.Frame.cash":                  {"type", "string", "pattern", moneySyntax},
	"stream.Frame.unbilled":              {"type", "string", "pattern", moneySyntax},
	"stream.Aggregate.samples":           {"type", "integer", "minimum", 0},
	"stream.Reading.nodata_minutes":      {"type", "integer", "minimum", 0},
	"stream.Frame.segments":              {"type", "object", "additionalProperties", newObj("type", "integer", "minimum", 0)},
	"stream.Frame.hardware_rev":          {"type", "integer", "minimum", 0},
	"stream.ObjectiveStatus.index":       {"type", "integer", "minimum", 0},
	"stream.ObjectiveStatus.status":      {"type", "string", "enum", []string{"pending", "met", "failed", "unresolved"}},
	"stream.Notice.kind":                 {"type", "string", "enum", noticeKindNames()},
	"stream.Action.up_at":                {"type", "string", "pattern", instantSyntax},
	"stream.Action.started_tick":         {"type", "integer", "minimum", 0},
	"stream.Action.done_tick":            {"type", "integer", "minimum", 0},
	"view.Size.price_per_month":          {"type", "string", "pattern", moneySyntax},
	"stream.Speed.until":                 {"type", []string{"string", "null"}, "pattern", instantSyntax},
	"stream.Speed.reason":                {"type", "string", "enum", speedReasons()},
	"view.BoxStatus.state":               {"type", "string"},
	"view.LaneCall.source_kind":          {"type", "string", "enum", []string{"segment", "internal", "third_party"}},
	"view.LaneCall.offered":              {"type", []string{"number", "null"}, "minimum", 0},
	"view.LaneCall.admitted":             {"type", []string{"number", "null"}, "minimum", 0},
	"stream.Notice.severity":             {"type", "string", "enum", []string{"info", "warning", "critical"}},
	"stream.Alert.state":                 {"type", "string", "enum", []string{"firing", "resolved", "acknowledged", "deleted"}},
	"stream.Alert.unit":                  {"type", "string", "enum", []string{"percent", "count", "money", "number"}},
	"stream.Alert.value":                 {"type", []string{"number", "string", "null"}},
	"stream.Ledger.amount":               {"type", "string", "pattern", moneySyntax},
	"stream.Ledger.balance_after":        {"type", "string", "pattern", moneySyntax},
	"stream.Speed.status":                {"type", "string", "enum", []string{"stopped", "running", "ended"}},
	"view.Result.outcome":                {"type", "string", "enum", []string{"won", "lost"}},
	"view.Result.end":                    {"type", "string", "pattern", instantSyntax},
	"view.Result.cash":                   {"type", "string", "pattern", moneySyntax},
	"view.Result.lowest_balance":         {"type", "string", "pattern", moneySyntax},
	"view.Result.unbilled":               {"type", "string", "pattern", moneySyntax},
	"view.HardwareCosts.purchases":       {"type", "string", "pattern", moneySyntax},
	"view.HardwareCosts.travel":          {"type", "string", "pattern", moneySyntax},
	"view.HardwareCosts.interventions":   {"type", "string", "pattern", moneySyntax},
	"view.HardwareCosts.service_fees":    {"type", "string", "pattern", moneySyntax},
	"view.Result.mrr":                    {"type", "string", "pattern", moneySyntax},
	"view.SegmentResult.mrr_start":       {"type", "string", "pattern", moneySyntax},
	"view.SegmentResult.mrr_end":         {"type", "string", "pattern", moneySyntax},
	"view.ObjectiveResult.index":         {"type", "integer", "minimum", 0},
	"view.SegmentResult.customers_start": {"type", "integer", "minimum", 0},
	"view.SegmentResult.customers_end":   {"type", "integer", "minimum", 0},
	"view.SegmentResult.won_acquisition": {"type", "integer", "minimum", 0},
	"view.SegmentResult.won_push":        {"type", "integer", "minimum", 0},
	"view.SegmentResult.won_offer":       {"type", "integer", "minimum", 0},
	"view.SegmentResult.renewed":         {"type", "integer", "minimum", 0},
	"view.SegmentResult.lost_accounts":   {"type", "integer", "minimum", 0},
	"view.SegmentResult.pending":         {"type", "integer", "minimum", 0},
	"view.AccountResult.outcome":         {"type", "string", "enum", []string{"renewed", "lost", "pending", "in_term"}},
	"view.AccountResult.cause":           {"type", "string", "enum", []string{"unhappy", "other"}},
}

// messageTypes are the message types, in the order of the schema's oneOf.
var messageTypes = []struct {
	name string
	typ  reflect.Type
	doc  string
}{
	{TypeHello, reflect.TypeFor[Hello](), "First: what the stream shows."},
	{TypeFrame, reflect.TypeFor[Frame](), "Each cadence interval: the span's aggregates and the business figures at its end."},
	{TypeNotice, reflect.TypeFor[Notice](), "Each notice."},
	{TypeAction, reflect.TypeFor[Action](), "Each applied action, alert actions included."},
	{TypeAlert, reflect.TypeFor[Alert](), "Each alert change: fired, resolved, acknowledged, rule deleted."},
	{TypeLedger, reflect.TypeFor[Ledger](), "Each cash entry."},
	{TypeSpeed, reflect.TypeFor[Speed](), "Live games only: each change of status or speed."},
	{TypeEnd, reflect.TypeFor[End](), "Once, when the game has ended: the result."},
}

// Schema is the stream's JSON Schema (draft 2020-12), generated from the
// message types: one message, any of them, as an NDJSON line or a
// server-sent event's data. It is what archgm schema stream prints and
// schema/stream-v1.schema.json holds.
func Schema() ([]byte, error) {
	defs := newObj()
	var oneOf []any
	used := map[string]bool{}
	for _, m := range messageTypes {
		o, err := schemaOf(m.typ, false, used)
		if err != nil {
			return nil, err
		}
		props := o.vals["properties"].(*obj)
		props.set("type", describe(docs["stream.Header.type"], "const", m.name))
		def := newObj("description", m.doc)
		for _, k := range o.keys {
			def.set(k, o.vals[k])
		}
		if m.name == TypeNotice {
			def.set("oneOf", noticeKinds())
		}
		defs.set(m.name, def)
		oneOf = append(oneOf, newObj("$ref", "#/$defs/"+m.name))
	}
	for _, m := range []map[string]string{docs, overridden()} {
		for k := range m { // checking each: the order is irrelevant
			if !used[k] {
				return nil, fmt.Errorf("stream: schema: %s describes no field", k)
			}
		}
	}
	o := newObj(
		"$schema", "https://json-schema.org/draft/2020-12/schema",
		"title", fmt.Sprintf("arch_gm state stream message (version %d)", API),
		"description", "Generated by archgm schema stream from the engine's types; do not edit. "+
			"One message: an NDJSON line, or a server-sent event's data.",
		"oneOf", oneOf,
		"$defs", defs,
	)
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(o); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// noticeKindNames are the notice kinds, the closed list of view.NoticeKinds.
func noticeKindNames() []string {
	out := make([]string, 0, len(view.NoticeKinds))
	for _, k := range view.NoticeKinds {
		out = append(out, k.Kind)
	}
	return out
}

// noticeKinds are a notice's alternatives, one per kind of
// view.NoticeKinds: its fields' names, in their order.
func noticeKinds() []any {
	out := make([]any, 0, len(view.NoticeKinds))
	for _, k := range view.NoticeKinds {
		fields := fieldList(k.Fields, k.Optional)
		if k.Variant != nil {
			fields = newObj("anyOf", []any{fields, fieldList(k.Variant, nil)})
		}
		out = append(out, newObj("description", k.Kind+": its fields, in order.",
			"properties", newObj("kind", newObj("const", k.Kind), "fields", fields)))
	}
	return out
}

// fieldList is a notice's fields' schema: names, in their order, then any
// of optional.
func fieldList(names, optional []string) *obj {
	prefix := make([]any, 0, len(names))
	for _, f := range names {
		prefix = append(prefix, newObj("properties", newObj("name", newObj("const", f))))
	}
	fields := newObj("prefixItems", prefix)
	if len(optional) > 0 {
		fields.set("items", newObj("properties", newObj("name", newObj("enum", optional))))
	} else {
		fields.set("items", false)
	}
	return fields.set("minItems", len(names)).set("maxItems", len(names)+len(optional))
}

// speedReasons are the speed reasons, the closed list of live.Reasons.
func speedReasons() []string {
	out := make([]string, 0, len(live.Reasons))
	for _, r := range live.Reasons {
		out = append(out, string(r))
	}
	return out
}

// overridden is the overrides' keys.
func overridden() map[string]string {
	out := make(map[string]string, len(overrides))
	for k := range overrides { // building a set: the order is irrelevant
		out[k] = ""
	}
	return out
}

var rawMessage = reflect.TypeFor[json.RawMessage]()

// schemaOf is Go type t's schema; a pointer admits null unless omitted
// when empty. used collects the descriptions and overrides read.
func schemaOf(t reflect.Type, omitEmpty bool, used map[string]bool) (*obj, error) {
	switch {
	case t == rawMessage:
		return newObj(), nil
	case t.Kind() == reflect.Pointer:
		o, err := schemaOf(t.Elem(), false, used)
		if err != nil || omitEmpty {
			return o, err
		}
		return o.set("type", []string{o.vals["type"].(string), "null"}), nil
	case t.Kind() == reflect.Struct:
		return closedObject(t, used)
	case t.Kind() == reflect.Slice:
		items, err := schemaOf(t.Elem(), false, used)
		if err != nil {
			return nil, err
		}
		return newObj("type", "array", "items", items), nil
	case t.Kind() == reflect.Map && t.Key().Kind() == reflect.String:
		values, err := schemaOf(t.Elem(), false, used)
		if err != nil {
			return nil, err
		}
		return newObj("type", "object", "additionalProperties", values), nil
	case t.Kind() == reflect.String:
		return newObj("type", "string"), nil
	case t.Kind() == reflect.Int || t.Kind() == reflect.Int64:
		return newObj("type", "integer"), nil
	case t.Kind() == reflect.Float64:
		return newObj("type", "number"), nil
	case t.Kind() == reflect.Bool:
		return newObj("type", "boolean"), nil
	}
	return nil, fmt.Errorf("stream: schema: no schema for type %v", t)
}

// closedObject is struct type t's schema: its JSON fields, embedded
// structs' included, in order, each described; every field required
// unless omitted when empty; no other property.
func closedObject(t reflect.Type, used map[string]bool) (*obj, error) {
	properties := newObj()
	var required []string
	if err := addFields(t, properties, &required, used); err != nil {
		return nil, err
	}
	o := newObj("type", "object", "properties", properties, "required", required)
	if t == reflect.TypeFor[Frame]() {
		o.set("patternProperties", newObj(businessFigure, newObj(
			"description", "A v0.3 business observable at the span's end, under its name as hello lists it: "+
				"<segment>.mrr (money, a decimal string, as mrr), <segment>.tickets or social (a count). "+
				"Left out for a segment not yet active.",
			"type", []string{"string", "integer"})))
	}
	return o.set("additionalProperties", false), nil
}

// businessFigure is the names of the business figures a frame carries
// under their names.
const businessFigure = `^([a-z][a-z0-9-]{0,39}\.(mrr|tickets)|social)$`

func addFields(t reflect.Type, properties *obj, required *[]string, used map[string]bool) error {
	for i := range t.NumField() {
		f := t.Field(i)
		name, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			continue // written by the type's own MarshalJSON
		}
		if f.Anonymous && name == "" {
			if err := addFields(f.Type, properties, required, used); err != nil {
				return err
			}
			continue
		}
		key := t.String() + "." + name
		used[key] = true
		doc, ok := docs[key]
		if !ok {
			return fmt.Errorf("stream: schema: %s has no description", key)
		}
		omitEmpty := opts == "omitempty"
		p := describe(doc)
		if kv, ok := overrides[key]; ok {
			for j := 0; j+1 < len(kv); j += 2 {
				p.set(kv[j].(string), kv[j+1])
			}
		} else {
			s, err := schemaOf(f.Type, omitEmpty, used)
			if err != nil {
				return fmt.Errorf("%s: %w", key, err)
			}
			for _, k := range s.keys {
				p.set(k, s.vals[k])
			}
		}
		properties.set(name, p)
		if !omitEmpty {
			*required = append(*required, name)
		}
	}
	return nil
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

func describe(doc string, kv ...any) *obj { return newObj(append([]any{"description", doc}, kv...)...) }

func init() { maps.Copy(docs, view.SharedDocs) }
