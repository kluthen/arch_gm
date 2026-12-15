package httpapi

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/session"
	"github.com/kluthen/arch_gm/internal/view"
)

// The API schema is generated, valid JSON, and the committed file is its
// output.
//
// @test-link [[api_http_server]]
func TestSchemaIsTheCommittedOne(t *testing.T) {
	generated, err := Schema(registries(t))
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(generated, &sch); err != nil {
		t.Fatalf("Schema() is not JSON: %v", err)
	}
	if sch["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("$schema is %v", sch["$schema"])
	}
	raw, err := os.ReadFile("../../schema/api-v1.schema.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(generated, raw) {
		t.Fatal("schema/api-v1.schema.json is not Schema()'s output: run make generate")
	}
}

// The error def describes what session.Error marshals to: each refusal
// decodes into errorDocument with no field left over.
//
// @test-link [[api_http_server]]
// @test-link [[rule_api_errors_have_stable_codes]]
func TestSchemaErrorDocumentMatchesSessionError(t *testing.T) {
	for _, e := range []*session.Error{
		{Code: session.CodeInvalidParams, Message: "bad", Path: "until"},
		{Code: session.CodeGameEnded, Message: "ended", Result: &session.Result{Result: view.Result{Outcome: "won"}}},
	} {
		data, err := json.Marshal(e)
		if err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		var d errorDocument
		if err := dec.Decode(&d); err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		if d.API != API || d.Code != e.Code || d.Message != e.Message || d.Path != e.Path || (d.Result == nil) != (e.Result == nil) {
			t.Fatalf("%s decodes to %+v", data, d)
		}
	}
}

// The player view's state document carries the fields v0.2 adds, and no
// field of the player part bears a name only the omniscient part has:
// no omniscient-only quantity in the player view.
//
// @test-link [[entity_state_document]]
// @test-link [[req_player_view]]
// @test-link [[rule_api_grows_by_addition]]
func TestPlayerStateCarriesNoOmniscientOnlyField(t *testing.T) {
	generated, err := Schema(registries(t))
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(generated, &sch); err != nil {
		t.Fatal(err)
	}
	state := sch["$defs"].(map[string]any)["state"].(map[string]any)
	props := state["properties"].(map[string]any)
	player, omniscient := map[string]bool{}, map[string]bool{}
	for name, p := range props {
		if name == "omniscient" {
			fieldPaths(p, name, omniscient)
			continue
		}
		fieldPaths(p, name, player)
	}
	for _, path := range []string{
		"start", "until", "held_by",
		"boxes.action.started_tick", "boxes.action.done_tick",
		"costs.boxes.id", "costs.boxes.price_per_month", "costs.hosting_per_month",
		"costs.expenses_per_month", "costs.total_per_month", "costs.unbilled",
		"result.mrr",
	} {
		if !player[path] {
			t.Errorf("the player state has no %s", path)
		}
	}
	names := map[string]bool{}
	for path := range player {
		names[path[strings.LastIndex(path, ".")+1:]] = true
	}
	for path := range omniscient {
		name := path[strings.LastIndex(path, ".")+1:]
		switch name {
		case "omniscient", "id", "size", "kind", "state", "tick", "time", "boxes", "segments", "result", "observables", "outcome":
			continue // names both parts use, for what each part holds
		case "not_won":
			continue // the result's once the game has ended, the omniscient part's during play
		case "durability", "data", "copies", "policy", "at", "gb", "from", "to", "lines":
			// v0.5's: the backups block's keys, which the omniscient part
			// repeats for the hidden figures of the same things (a data's
			// lost share, a copy's usability, a transfer's rates), each
			// under its own name; and the names a transfer's route shares
			// with a policy's.
			continue
		case "parts", "status", "box", "target", "cause":
			// v0.4's: the inventory's parts and their status where known
			// against every part's status; a part's or an array's box, a
			// waiting action's target, an account's cause, against the
			// omniscient part's own
			continue
		}
		if names[name] {
			t.Errorf("the player state has a field named %s, as the omniscient part's %s", name, path)
		}
	}
}

// fieldPaths adds to out the dotted path of every property under schema
// s, at path, through objects and array items.
func fieldPaths(s any, path string, out map[string]bool) {
	out[path] = true
	m, ok := s.(map[string]any)
	if !ok {
		return
	}
	if items, ok := m["items"]; ok {
		fieldPaths(items, path, out)
	}
	if props, ok := m["properties"].(map[string]any); ok {
		for name, p := range props {
			fieldPaths(p, path+"."+name, out)
		}
	}
}

// A box's state and an upcoming movement's kind are strings whose known
// values the description lists, not enums.
//
// @test-link [[rule_open_box_state_and_upcoming_kind]]
func TestBoxStateAndUpcomingKindAreOpenStrings(t *testing.T) {
	generated, err := Schema(registries(t))
	if err != nil {
		t.Fatal(err)
	}
	var sch any
	if err := json.Unmarshal(generated, &sch); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, sibling string
		known         []string
	}{
		{"state", "billed_size", []string{"up", "down", "restarting", "resizing"}},
		{"kind", "estimate", []string{"subscription_revenue", "invoice_payment", "recurring_expense", "hosting_charge"}},
	} {
		found := openStringProperties(sch, c.name, c.sibling)
		if len(found) == 0 {
			t.Fatalf("no %s beside a %s in the schema", c.name, c.sibling)
		}
		for _, p := range found {
			if p["type"] != "string" || p["enum"] != nil {
				t.Errorf("%s: type %v, enum %v; want a string without an enum", c.name, p["type"], p["enum"])
			}
			desc, _ := p["description"].(string)
			for _, v := range c.known {
				if !strings.Contains(desc, v) {
					t.Errorf("%s: the description %q does not list %s", c.name, desc, v)
				}
			}
		}
	}
}

// openStringProperties returns, for every object schema under node whose
// properties have both name and sibling, its name property.
func openStringProperties(node any, name, sibling string) []map[string]any {
	var out []map[string]any
	switch n := node.(type) {
	case map[string]any:
		if props, ok := n["properties"].(map[string]any); ok && props[sibling] != nil {
			if p, ok := props[name].(map[string]any); ok {
				out = append(out, p)
			}
		}
		for _, v := range n {
			out = append(out, openStringProperties(v, name, sibling)...)
		}
	case []any:
		for _, v := range n {
			out = append(out, openStringProperties(v, name, sibling)...)
		}
	}
	return out
}
