package httpapi

import (
	"bytes"
	"encoding/json"
	"os"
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
