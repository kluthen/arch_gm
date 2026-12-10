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
	generated, err := Schema()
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
	generated, err := Schema()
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
