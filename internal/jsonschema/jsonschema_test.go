package jsonschema_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/jsonschema"
)

func text(t *testing.T, v any) string {
	t.Helper()
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		t.Fatal(err)
	}
	return strings.TrimSuffix(b.String(), "\n")
}

func TestObjKeepsOrderAndDoesNotEscapeHTML(t *testing.T) {
	o := jsonschema.New("b", 1, "a", "<x>").Set("b", 2).Set("c", true)
	if got, want := text(t, o), `{"b":2,"a":"<x>","c":true}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	m := jsonschema.Describe("doc", "type", "string").Merge(jsonschema.New("type", "number", "min", 0))
	if got, want := text(t, m), `{"description":"doc","type":"number","min":0}`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

type inner struct {
	N int `json:"n"`
}

type doc struct {
	inner
	A string   `json:"a"`
	B *int     `json:"b"`
	C []string `json:"c,omitempty"`
	D bool     `json:"d"`
	E string   `json:"-"`
	F float64  `json:"f"`
}

func TestWalker(t *testing.T) {
	used := map[string]bool{}
	w := &jsonschema.Walker{
		Pkg: "t", Used: used, SkipDash: true, Optional: map[string]bool{"jsonschema_test.doc.f": true},
		Docs: map[string]string{
			"jsonschema_test.inner.n": "n", "jsonschema_test.doc.a": "a", "jsonschema_test.doc.b": "b",
			"jsonschema_test.doc.c": "c", "jsonschema_test.doc.d": "d", "jsonschema_test.doc.f": "f",
		},
		Overrides: map[string][]any{"jsonschema_test.doc.d": {"type", "boolean", "const", true}},
		After:     func(reflect.Type) []any { return []any{"x", 1} },
	}
	o, err := w.SchemaOf(reflect.TypeFor[doc](), false)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"type":"object","properties":{` +
		`"n":{"description":"n","type":"integer"},"a":{"description":"a","type":"string"},` +
		`"b":{"description":"b","type":["integer","null"]},"c":{"description":"c","type":"array","items":{"type":"string"}},` +
		`"d":{"description":"d","type":"boolean","const":true},"f":{"description":"f","type":"number"}},` +
		`"required":["n","a","b","d"],"additionalProperties":false,"x":1}`
	if got := text(t, o); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	if len(used) != 6 {
		t.Errorf("used = %v", used)
	}
	if _, err := (&jsonschema.Walker{Pkg: "t", Used: used}).SchemaOf(reflect.TypeFor[inner](), false); err == nil {
		t.Error("a field without a description is accepted")
	}
	if _, err := w.SchemaOf(reflect.TypeFor[chan int](), false); err == nil {
		t.Error("a channel has a schema")
	}
}

type none struct {
	A string `json:"a,omitempty"`
}

func TestEmptyRequired(t *testing.T) {
	docs := map[string]string{"jsonschema_test.none.a": "a"}
	for _, null := range []bool{false, true} {
		w := &jsonschema.Walker{Pkg: "t", Docs: docs, Used: map[string]bool{}, RequiredNull: null}
		o, err := w.ClosedObject(reflect.TypeFor[none]())
		if err != nil {
			t.Fatal(err)
		}
		want := `"required":[]`
		if null {
			want = `"required":null`
		}
		if got := text(t, o); !strings.Contains(got, want) {
			t.Errorf("walker null=%v: %s", null, got)
		}
		var opts []jsonschema.Option
		if null {
			opts = append(opts, jsonschema.RequiredNull)
		}
		f, err := jsonschema.FieldObject("t", reflect.TypeFor[none](), "", map[string]*jsonschema.Obj{"a": jsonschema.New()}, opts...)
		if err != nil {
			t.Fatal(err)
		}
		if got := text(t, f); !strings.Contains(got, want) {
			t.Errorf("field object null=%v: %s", null, got)
		}
	}
}

func TestFieldObjectErrors(t *testing.T) {
	if _, err := jsonschema.FieldObject("t", reflect.TypeFor[none](), "", map[string]*jsonschema.Obj{}); err == nil {
		t.Error("a field without a schema is accepted")
	}
	props := map[string]*jsonschema.Obj{"a": jsonschema.New(), "z": jsonschema.New()}
	if _, err := jsonschema.FieldObject("t", reflect.TypeFor[none](), "", props); err == nil {
		t.Error("a schema without a field is accepted")
	}
}

func TestNoticeAlternatives(t *testing.T) {
	kinds := []jsonschema.Alternative{
		{Name: "a", Fields: []string{"x"}, Optional: []string{"y"}},
		{Name: "b", Fields: []string{"x"}, Variant: []string{"x", "z"}},
	}
	if got, want := jsonschema.KindNames(kinds), []string{"a", "b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("names %v", got)
	}
	got := text(t, jsonschema.NoticeAlternatives(kinds))
	want := `[{"description":"a: its fields, in order.","properties":{"kind":{"const":"a"},"fields":{"prefixItems":[{"properties":{"name":{"const":"x"}}}],` +
		`"items":{"properties":{"name":{"enum":["y"]}}},"minItems":1,"maxItems":2}}},` +
		`{"description":"b: its fields, in order.","properties":{"kind":{"const":"b"},"fields":{"anyOf":[` +
		`{"prefixItems":[{"properties":{"name":{"const":"x"}}}],"items":false,"minItems":1,"maxItems":1},` +
		`{"prefixItems":[{"properties":{"name":{"const":"x"}}},{"properties":{"name":{"const":"z"}}}],"items":false,"minItems":2,"maxItems":2}]}}}]`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}
