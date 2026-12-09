package scenario

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v4"

	"github.com/kluthen/arch_gm/internal/registry"
)

// The schema generated from the test stand-ins equals its committed golden
// file.
//
// @test-link [[rule_scenario_schema_generated]]
func TestStandInSchemaGolden(t *testing.T) {
	s, err := Schema(standIns(t))
	if err != nil {
		t.Fatal(err)
	}
	golden(t, "testdata/standins.schema.json", s)
}

// With no registry entry the schema has the file's whole structure and
// admits no kind or model.
//
// @test-link [[rule_scenario_schema_generated]]
func TestSchemaWithoutEntriesAdmitsNoKind(t *testing.T) {
	s, err := Schema(registry.NewSet())
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(s, &sch); err != nil {
		t.Fatal(err)
	}
	for _, field := range topFields {
		if _, ok := sch["properties"].(map[string]any)[field]; !ok {
			t.Errorf("no property %s", field)
		}
	}
	c := canonicalOf(t)
	errs := validate(sch, c)
	for _, want := range []string{"events[0].kind", "architecture.boxes[0].kind", "customers.segments[0].kind", "objectives[0].kind", "availability.actions[0]", "catalogue.sizes[0].for", "events[0].timing.at"} {
		if !slices.ContainsFunc(errs, func(e string) bool { return strings.HasPrefix(e, want+":") }) {
			t.Errorf("the example's %s is admitted with no entry registered; errors: %v", want, errs)
		}
	}
}

func canonicalOf(t *testing.T) any {
	t.Helper()
	reg := standIns(t)
	var v any
	if err := json.Unmarshal(canonical(t, reg, mustLoad(t, reg, readFile(t, example), Input{})), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// The stand-ins' schema admits the example, as its canonical JSON and as
// written, and refuses what stage 2 refuses for an unknown field or kind:
// the schema and the decoder describe the same format.
//
// @test-link [[rule_scenario_schema_generated]]
func TestSchemaAdmitsWhatTheLoaderLoads(t *testing.T) {
	s, err := Schema(standIns(t))
	if err != nil {
		t.Fatal(err)
	}
	var sch map[string]any
	if err := json.Unmarshal(s, &sch); err != nil {
		t.Fatal(err)
	}
	if errs := validate(sch, canonicalOf(t)); errs != nil {
		t.Fatalf("the canonical example is refused: %v", errs)
	}
	asWritten := func(data []byte) any {
		var v any
		if err := yaml.Unmarshal(data, &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	if errs := validate(sch, asWritten(readFile(t, example))); errs != nil {
		t.Fatalf("the example as written is refused: %v", errs)
	}
	for _, name := range []string{"unknown-field.yaml", "missing-field.yaml", "wrong-type.yaml", "bad-value.yaml",
		"out-of-range.yaml", "unknown-value.yaml", "unknown-kind.yaml", "unknown-model.yaml", "unknown-timing.yaml", "unknown-action.yaml"} {
		if errs := validate(sch, asWritten(readFile(t, invalidDir+"/"+name))); errs == nil {
			t.Errorf("%s: admitted by the schema, refused by the loader", name)
		}
	}
}

// Each value pattern accepts exactly what the engine reads.
//
// @test-link [[rule_scenario_schema_generated]]
// @test-link [[req_scenario_values]]
func TestPatternsMatchTheEngine(t *testing.T) {
	re := regexp.MustCompile(utcOffsetPattern)
	for _, sign := range "+-" {
		for h := 0; h < 100; h++ {
			for m := 0; m < 100; m++ {
				text := fmt.Sprintf("%c%02d:%02d", sign, h, m)
				_, err := registry.ParseUTCOffset(text)
				if re.MatchString(text) != (err == nil) {
					t.Fatalf("utc_offset %s: pattern %v, engine %v", text, re.MatchString(text), err)
				}
			}
		}
	}
	check := func(pattern string, p registry.Param, texts ...string) {
		re := regexp.MustCompile(pattern)
		for _, text := range texts {
			_, errs := p.CheckValue(registry.Raw{Kind: registry.RawString, Text: text})
			syntaxOK := !slices.ContainsFunc(errs, func(e *registry.ParamError) bool { return e.Kind != registry.ErrRange })
			if re.MatchString(text) != syntaxOK {
				t.Errorf("%v %q: pattern %v, engine %v", p.Type, text, re.MatchString(text), errs)
			}
		}
	}
	check(identifierPattern, registry.Param{Type: registry.Identifier}, "app", "a", "vm-1", "a-", "App", "1a", "a_b", strings.Repeat("a", 40), strings.Repeat("a", 41), "")
	check(decimalPattern, registry.Param{Type: registry.Decimal}, "0.5", "1", "-2.25", ".5", "5.", "1e3", "+1", "0x1", "", " 1")
	check(moneyPattern, registry.Param{Type: registry.Money}, "49.00", "0.0125", "-3.5", "1", "1.1234567", "1e2", "+1", ".5", "")
	check(durationPattern, registry.Param{Type: registry.Duration, Unit: "s"}, "90s", "1h30m", "3d", "1d2h3m4s", "250ms", "30m1h", "1h1h", "s", "5") // "" is refused by minLength
	check(latencyPattern, registry.Param{Type: registry.Duration, Unit: "ms"}, "500ms", "1s250ms", "1m", "250ms1s", "ms")
	check(instantPattern, registry.Param{Type: registry.Instant}, "2027-01-20T10:30:00Z", "2027-01-20T10:30:00+01:00", "2027-13-01T00:00:00Z", "2027-01-20T24:00:00Z", "2027-01-20T10:30:00.5Z")
}

// validate is a test-only JSON Schema validator for the keywords Schema
// emits. It returns one error per refusal, "path: why".
func validate(schema map[string]any, v any) []string {
	errs, _ := check(schema, v, "")
	return errs
}

func check(s map[string]any, v any, path string) (errs []string, evaluated map[string]bool) {
	fail := func(format string, args ...any) { errs = append(errs, path+": "+fmt.Sprintf(format, args...)) }
	evaluated = map[string]bool{}
	if t, ok := s["type"]; ok {
		types := []string{}
		switch t := t.(type) {
		case string:
			types = append(types, t)
		case []any:
			for _, x := range t {
				types = append(types, x.(string))
			}
		}
		if !slices.ContainsFunc(types, func(name string) bool { return isType(name, v) }) {
			fail("not of type %v", types)
			return errs, evaluated
		}
	}
	if c, ok := s["const"]; ok && fmt.Sprint(c) != fmt.Sprint(v) {
		fail("not %v", c)
	}
	if e, ok := s["enum"]; ok && !slices.ContainsFunc(e.([]any), func(x any) bool { return fmt.Sprint(x) == fmt.Sprint(v) }) {
		fail("%v not in %v", v, e)
	}
	if str, ok := v.(string); ok {
		if p, ok := s["pattern"]; ok && !regexp.MustCompile(p.(string)).MatchString(str) {
			fail("%q does not match %s", str, p)
		}
		if n, ok := s["minLength"]; ok && len(str) < int(n.(float64)) {
			fail("too short")
		}
	}
	if n, ok := number(v); ok {
		if lo, ok := s["minimum"]; ok && n < lo.(float64) {
			fail("%v below %v", n, lo)
		}
		if hi, ok := s["maximum"]; ok && n > hi.(float64) {
			fail("%v above %v", n, hi)
		}
	}
	if list, ok := v.([]any); ok {
		if n, ok := s["minItems"]; ok && len(list) < int(n.(float64)) {
			fail("too few items")
		}
		if n, ok := s["maxItems"]; ok && len(list) > int(n.(float64)) {
			fail("too many items")
		}
		if items, ok := s["items"].(map[string]any); ok {
			for i, x := range list {
				e, _ := check(items, x, fmt.Sprintf("%s[%d]", path, i))
				errs = append(errs, e...)
			}
		}
	}
	m, isObj := v.(map[string]any)
	if isObj {
		props, _ := s["properties"].(map[string]any)
		for k, x := range m {
			if ps, ok := props[k]; ok {
				evaluated[k] = true
				e, _ := check(ps.(map[string]any), x, join(path, k))
				errs = append(errs, e...)
			}
		}
		for _, r := range asList(s["required"]) {
			if _, ok := m[r.(string)]; !ok {
				fail("missing %s", r)
			}
		}
		if n, ok := s["minProperties"]; ok && len(m) < int(n.(float64)) {
			fail("too few properties")
		}
		if n, ok := s["maxProperties"]; ok && len(m) > int(n.(float64)) {
			fail("too many properties")
		}
		if pn, ok := s["propertyNames"].(map[string]any); ok {
			for k := range m {
				e, _ := check(pn, k, join(path, k))
				errs = append(errs, e...)
			}
		}
		switch ap := s["additionalProperties"].(type) {
		case bool:
			for k := range m {
				if !evaluated[k] && !ap {
					errs = append(errs, join(path, k)+": not allowed")
				}
			}
		case map[string]any:
			for k, x := range m {
				if !evaluated[k] {
					e, _ := check(ap, x, join(path, k))
					errs = append(errs, e...)
				}
			}
		}
	}
	for _, sub := range asList(s["allOf"]) {
		sub := sub.(map[string]any)
		if cond, ok := sub["if"].(map[string]any); ok {
			if e, _ := check(cond, v, path); e == nil {
				e, ev := check(sub["then"].(map[string]any), v, path)
				errs = append(errs, e...)
				for k := range ev {
					evaluated[k] = true
				}
			}
		}
	}
	if u, ok := s["unevaluatedProperties"].(bool); ok && !u && isObj {
		for k := range m {
			if !evaluated[k] {
				errs = append(errs, join(path, k)+": not allowed")
			}
		}
	}
	return errs, evaluated
}

func asList(v any) []any { l, _ := v.([]any); return l }

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	case uint64:
		return float64(n), true
	case int64:
		return float64(n), true
	}
	return 0, false
}

func isType(name string, v any) bool {
	n, isNum := number(v)
	switch name {
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		return isNum
	case "integer":
		return isNum && n == math.Trunc(n)
	}
	return false
}
