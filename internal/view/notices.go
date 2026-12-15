package view

import "github.com/kluthen/arch_gm/internal/jsonschema"

// @spec-link [[entity_notice]]
// @spec-link [[rule_notice_kinds]]

// NoticeKind is a notice kind and the names of its fields, in their
// order: Fields always come first, then any of Optional, in its order; or,
// when Variant is set, exactly Variant. The schema builder states it.
type NoticeKind struct {
	Kind     string
	Fields   []string
	Optional []string
	Variant  []string
}

// NoticeKinds are the notice kinds the engine emits, in the order of the
// catalogue, each with its field names (entity_notice): the closed list
// the API and stream schemas state, which grows only by addition. An
// action_started has size for a resize, then up_at when the box is due
// up, as a reinstall's has. A billing notice of a game with day-level cash has invoice_payments
// after its revenue (MS v0.3 §11.1 item 6); any other game's is v0.1's.
var NoticeKinds = []NoticeKind{
	{Kind: "game_started", Fields: []string{"briefing"}},
	{Kind: "customers_lost", Fields: []string{"segment", "unhappy", "other"}},
	{Kind: "customers_won", Fields: []string{"segment", "count"}, Optional: []string{"source"}},
	{Kind: "billing", Fields: []string{"revenue", "charges", "expenses", "balance"},
		Variant: []string{"revenue", "invoice_payments", "charges", "expenses", "balance"}},
	{Kind: "action_started", Fields: []string{"kind", "target"}, Optional: []string{"size", "up_at"}},
	{Kind: "action_completed", Fields: []string{"kind", "target"}},
	{Kind: "objective_met", Fields: []string{"index", "kind"}},
	{Kind: "objective_failed", Fields: []string{"index", "kind"}},
	{Kind: "game_ended", Fields: []string{"outcome", "reason"}},
	{Kind: "support_tickets", Fields: []string{"segment", "count", "since"}},
	{Kind: "social_spike", Fields: []string{"mentions"}},
	{Kind: "refund_requested", Fields: []string{"segment", "count", "amount"}},
	{Kind: "renewal_upcoming", Fields: []string{"segment", "account", "renewal", "outlook"}},
	{Kind: "account_renewed", Fields: []string{"segment", "account", "next_renewal"}},
	{Kind: "account_lost", Fields: []string{"segment", "account", "cause"}},
	{Kind: "marketing_push_announced", Fields: []string{"segment", "starts"}},
	{Kind: "marketing_push_started", Fields: []string{"segment", "ends"}},
	{Kind: "offer_received", Fields: []string{"offer", "title", "deadline"}},
	{Kind: "offer_accepted", Fields: []string{"offer", "title"}},
	{Kind: "offer_declined", Fields: []string{"offer", "title"}},
	{Kind: "offer_lapsed", Fields: []string{"offer", "title"}},
	{Kind: "segment_activated", Fields: []string{"segment"}},
	{Kind: "arrived_on_site", Fields: []string{"site"}},
	{Kind: "parts_delivered", Fields: []string{"site", "model", "model_label", "count"}},
	{Kind: "part_swapped", Fields: []string{"part", "part_label", "model", "model_label", "by"}, Optional: []string{"site", "box"}},
	{Kind: "part_installed", Fields: []string{"part", "part_label", "model", "model_label", "by"}, Optional: []string{"site", "box"}},
	{Kind: "line_installed", Fields: []string{"part", "part_label", "model", "model_label", "site"}},
	{Kind: "rebuild_started", Fields: []string{"box", "ends"}},
	{Kind: "rebuild_finished", Fields: []string{"box"}},
	{Kind: "rebuild_failed", Fields: []string{"box", "cause"}},
	{Kind: "reinstall_finished", Fields: []string{"box"}},
	{Kind: "action_failed", Fields: []string{"kind", "target", "reason"}},
	{Kind: "ticket_opened", Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status", "expected_by"}},
	{Kind: "ticket_updated", Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status"}},
	{Kind: "ticket_resolved", Fields: []string{"ticket", "supplier", "supplier_kind", "supplier_label", "part", "part_label", "status"}},
	{Kind: "backup_failed", Fields: []string{"policy", "target", "reason"}},
	{Kind: "shipping_stopped", Fields: []string{"policy", "target"}},
	{Kind: "shipping_caught_up", Fields: []string{"policy"}},
	{Kind: "test_finished", Fields: []string{"policy", "from", "at", "box", "usable", "duration"}},
	{Kind: "restore_started", Fields: []string{"box", "what", "mode", "policy", "from", "at", "test", "expected_end"}},
	{Kind: "restore_paused", Fields: []string{"box", "reason"}},
	{Kind: "restore_resumed", Fields: []string{"box"}},
	{Kind: "restore_finished", Fields: []string{"box", "what", "mode", "rpo_hours", "rpo_gb", "rto"}},
	{Kind: "restore_failed", Fields: []string{"box", "what", "reason"}, Optional: []string{"policy", "from", "at"}},
	{Kind: "box_encrypted", Fields: []string{"box"}},
	{Kind: "data_lost", Fields: []string{"data", "cause", "share"}},
	{Kind: "region_outage", Fields: []string{"until"}},
}

// NoticeAlternatives are NoticeKinds as the schema builder's alternatives,
// for the API and stream schemas.
func NoticeAlternatives() []jsonschema.Alternative {
	out := make([]jsonschema.Alternative, 0, len(NoticeKinds))
	for _, k := range NoticeKinds {
		out = append(out, jsonschema.Alternative{Name: k.Kind, Fields: k.Fields, Optional: k.Optional, Variant: k.Variant})
	}
	return out
}
