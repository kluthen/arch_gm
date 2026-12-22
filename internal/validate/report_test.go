package validate

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the expected validation.json files under testdata/")

// firstServer is the first scenario's folder: never validated in a test
// (C34); the wave gate measures it.
const firstServer = "first-server"

// v03Reference is the v0.3 reference scenario's folder (v0.3 MS §15.3):
// eight weeks, measured as M2 like first-server, never validated in a test.
const v03Reference = "v03-reference"

// v04Reference is the v0.4 reference scenario's folder (MS v0.4 §17.3):
// measured as M2 like the two above, never validated in a test.
const v04Reference = "v04-reference"

// capsScenario is the cap scenario's folder (MS v0.5 §24): every cap full,
// measured by M4, and by a direct validation (its two runs take minutes),
// never validated in this test.
const capsScenario = "caps"

// warningFolders are the valid fixtures that each raise one warning, named
// for it; no-warnings raises none.
var warningFolders = []string{
	"idle-run-won", "objective-met-at-start", "resize-pointless",
	"healthy-apdex-below-adequacy", "healthy-settles-below-churn-threshold",
	"apdex-t-below-five-response-times", "runway-longer-than-game",
	"felt-event-after-last-billing", "peak-end-with-simplest-models", "conditional-event-not-fired",
	"felt-event-unheard", "account-not-renewed-in-healthy-run", "push-converts-nobody", "segment-never-active",
	"offer-accept-run-lost", "customer-count-above-start", "push-objective-met-in-idle-run",
	"hw-unrepairable", "hw-priced-size", "hw-past-retirement", "hw-hidden-model", "hw-cuts-no-ups",
	"circular-dependency", "unused-box", "unused-line", "heavy-hitter",
	"data-no-policy", "tier-unmet", "estimate-over-free-space",
}

// unreachable are the warnings no valid scenario can raise: stage 3 refuses
// the scenario first (carry_to naming no site); a test of its own checks it.
var unreachable = []string{WarnCarryToNotSite}

// alsoWarned are the warnings a warning fixture cannot help raising beside
// its own, in the order Warnings gives them: an accept run lost needs an
// idle run that is not, so won, and its trap asks more customers than the
// start with no offer bringing them; the felt event after the last billing
// asks 11 customers of 10 so that the idle run still loses; the durability
// fixtures are the backups map, whose runway is longer than its month, and
// without its policy on the data its backups box is no longer used.
var alsoWarned = map[string][]string{
	"data-no-policy":                {WarnRunway, WarnUnusedBox, WarnNoPolicy},
	"tier-unmet":                    {WarnRunway, WarnTierUnmet},
	"estimate-over-free-space":      {WarnRunway, WarnEstimateOverFree},
	"offer-accept-run-lost":         {WarnIdleRunWon, WarnOfferAcceptLost, WarnCustomerCountAboveStart},
	"felt-event-after-last-billing": {WarnFeltAfterBilling, WarnCustomerCountAboveStart},
}

// Every valid fixture's report is its expected validation.json, and
// validates against the committed schema. Each warning of MS §12.3 has a
// fixture that raises it, alone, and still validates; no-warnings raises
// none.
//
// @test-link [[rule_validator_report_contents]]
// @test-link [[rule_validator_warnings]]
// @test-link [[entity_validation_report]]
// @test-link [[module_validate]]
// @test-link [[rule_validator_hardware_warnings]]
// @test-link [[rule_validator_customer_warnings]]
// @test-link [[rule_validator_report_per_segment]]
func TestValidFixtureReports(t *testing.T) {
	dirs, err := filepath.Glob(filepath.Join(validDir, "*", "scenario.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	set := entries(t)
	cat := catalogue(t, set)
	raised := map[string]bool{}
	for _, path := range dirs {
		folder := filepath.Base(filepath.Dir(path))
		if folder == firstServer || folder == v03Reference || folder == v04Reference || folder == capsScenario {
			continue
		}
		t.Run(folder, func(t *testing.T) {
			o, err := File(set, cat, path)
			if err != nil {
				t.Fatal(err)
			}
			if !o.Valid() {
				t.Fatalf("stage %d, findings %v; want valid", o.Stage, o.Findings)
			}
			r := o.Report()
			got, err := Encode(r)
			if err != nil {
				t.Fatal(err)
			}
			checkSchema(t, got)
			golden(t, filepath.Join(filepath.Dir(path), ReportFile), got)

			var codes []string
			for _, w := range r.Warnings {
				codes = append(codes, w.Code)
			}
			switch {
			case folder == "no-warnings":
				if len(codes) != 0 {
					t.Errorf("warnings %v; want none", codes)
				}
			case slices.Contains(warningFolders, folder):
				want := strings.ReplaceAll(folder, "-", "_")
				all := alsoWarned[folder]
				if all == nil {
					all = []string{want}
				}
				if !slices.Equal(codes, all) || !slices.Contains(all, want) {
					t.Errorf("warnings %v; want %v", codes, all)
				}
				raised[want] = true
			}
		})
	}
	for _, code := range warningCodes {
		if !raised[code] && !slices.Contains(unreachable, code) {
			t.Errorf("no fixture raises %s", code)
		}
	}
}

// An invalid scenario's report has its findings and null summaries: no
// scenario before stage 3 has passed, the scenario once it has.
//
// @test-link [[entity_validation_report]]
func TestInvalidReports(t *testing.T) {
	t.Run("stage 3", func(t *testing.T) {
		o, err := File(entries(t), nil, filepath.Join(invalidDir, "no-objective.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		r := o.Report()
		if r.Valid || r.Stage != 3 || r.Scenario != nil || len(r.Findings) != 1 || r.Findings[0].Code != "no_objective" || r.Findings[0].Line == 0 {
			t.Fatalf("report %+v", r)
		}
		data := encoded(t, r)
		for _, want := range []string{`"scenario": null`, `"idle": null`, `"runway_months": null`, `"healthy": null`, `"events": null`, `"warnings": []`} {
			if !strings.Contains(data, want) {
				t.Errorf("report lacks %s:\n%s", want, data)
			}
		}
	})
	t.Run("stage 6", func(t *testing.T) {
		o := edited(t, "recover_after: \"25m\"}\n    expect: unnoticed", "recover_after: \"25m\"}\n    expect: felt")
		r := o.Report()
		if r.Valid || r.Stage != StageFelt || r.Scenario == nil || r.Scenario.ID != "few-days" || len(r.Scenario.SHA256) != 64 {
			t.Fatalf("report %+v", r)
		}
		if f := r.Findings; len(f) != 1 || f[0].Code != CodeFeltUnnoticed || f[0].Path != "events[0]" || f[0].Stage != StageFelt {
			t.Fatalf("findings %+v", f)
		}
		if r.Idle != nil || r.Healthy != nil || r.RunwayMonths != nil || r.Events != nil {
			t.Errorf("an invalid report has summaries: %+v", r)
		}
		encoded(t, r)
		var text bytes.Buffer
		if err := o.WriteText(&text); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text.String(), "invalid at stage 6") || !strings.Contains(text.String(), "[felt_event_unnoticed]") {
			t.Errorf("text:\n%s", text.String())
		}
	})
}

// The text gives the JSON's content in readable lines, instants in UTC and
// in the segment's local time.
//
// @test-link [[rule_validator_report_contents]]
// @test-link [[entity_validation_report]]
func TestReportText(t *testing.T) {
	o, err := File(entries(t), nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := o.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	text := b.String()
	for _, want := range []string{
		"scenario few-days, sha256 " + o.Hash,
		"valid: stages 1 to 7 passed",
		"outcome          won (end) at 2027-01-07T00:00:00Z (Thu 01:00 local)",
		"lowest balance   800.00 USD at 2027-01-04T00:00:00Z (Mon 01:00 local)",
		"runway at zero customers: 10.0 months",
		"settle level",
		"night-crash: crash on app, at tick 93600, 2027-01-05T02:00:00Z (Tue 03:00 local); fired_with_effect",
		"day-crash: crash on app, drawn at tick",
		"unnoticed, as declared: largest satisfaction difference 0.0000, 0 customer(s) lost",
		"felt_event_after_last_billing: ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
}

// The text rounds each measure, half away from zero, to its decimals, and
// writes a nonzero measure that rounds to zero as < and the smallest step;
// the JSON keeps the measures as computed.
//
// @test-link [[entity_validation_report]]
// @test-link [[rule_validator_report_contents]]
func TestReportTextRounds(t *testing.T) {
	o, err := File(entries(t), nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	const minutes, apdex, tiny = 51307.19999999855, 0.87654321, 3e-7
	o.Idle.Result.Omniscient.Segments[0].BadServiceCustomerMinutes = minutes
	o.Healthy.LowestActiveApdex = apdex
	o.Events[1].MaxSatisfactionDifference = tiny
	var b bytes.Buffer
	if err := o.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	text := b.String()
	for _, want := range []string{
		"bad-service customer-minutes  51307.2\n",
		"lowest active Apdex  0.8765\n",
		"largest satisfaction difference < 0.0001, ",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	r := o.Report()
	if r.Idle.BadServiceCustomerMinutes != minutes || *r.Healthy.LowestActiveApdex != apdex || r.Events[1].MaxSatisfactionDifference != tiny {
		t.Errorf("the report's measures moved: %+v %+v %+v", r.Idle, r.Healthy, r.Events[1])
	}
	data := encoded(t, r)
	for _, want := range []string{`"bad_service_customer_minutes": 51307.19999999855`, `"lowest_active_apdex": 0.87654321`, `"max_satisfaction_difference": 3e-7`} {
		if !strings.Contains(data, want) {
			t.Errorf("the JSON lacks %s:\n%s", want, data)
		}
	}
}

// The healthy run's top-level Apdex and response time, null beyond one
// segment with one journey, read in the text as a pointer to the segments'
// lines; for one segment with one journey, a null still means no active
// minute or no traffic. The JSON keeps the nulls (ISS-003).
//
// @test-link [[rule_validator_report_contents]]
// @test-link [[entity_validation_report]]
// @test-link [[rule_validator_report_per_segment]]
func TestReportTextHealthyNoneBySegment(t *testing.T) {
	o, err := File(entries(t), nil, validDir+"/two-segments/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := o.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	text := b.String()
	for _, want := range []string{
		"  lowest active Apdex  none (see each segment below)\n",
		"  mean response time   none (see each segment below)\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("text lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "Apdex  none (no active minute)") || strings.Contains(text, "time   none (no traffic)") {
		t.Errorf("text gives v0.1's reasons for a multi-segment null:\n%s", text)
	}
	data := encoded(t, o.Report())
	if !strings.Contains(data, `"lowest_active_apdex": null`) || !strings.Contains(data, `"mean_response_time": null`) {
		t.Errorf("the JSON lacks the top-level nulls:\n%s", data)
	}

	one, err := File(entries(t), nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	one.Healthy.ActiveMinutes, one.Healthy.Traffic = 0, false
	b.Reset()
	if err := one.WriteText(&b); err != nil {
		t.Fatal(err)
	}
	text = b.String()
	for _, want := range []string{
		"  lowest active Apdex  none (no active minute)\n",
		"  mean response time   none (no traffic)\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("one-journey text lacks %q:\n%s", want, text)
		}
	}
}

// measure rounds half away from zero from the exact binary value.
//
// @test-link [[entity_validation_report]]
func TestMeasure(t *testing.T) {
	for _, c := range []struct {
		x    float64
		d    decimals
		want string
	}{
		{0.123456, fractionOfOne, "0.1235"},
		{0.25, inMonths, "0.3"}, // an exact tie: away from zero, not to even
		{-0.25, inMonths, "-0.3"},
		{0.125, inSeconds, "0.125"},
		{1.0005, inSeconds, "1.000"}, // 1.000499999… in binary
		{2.0005, inSeconds, "2.001"}, // 2.000500000…17 in binary
		{10, inMonths, "10.0"},
		{51307.19999999855, inCustomerMinutes, "51307.2"},
		{0, fractionOfOne, "0.0000"},
		{math.Copysign(0, -1), fractionOfOne, "0.0000"},
		{0.00005, fractionOfOne, "0.0001"}, // 5.00000000000000024e-05
		{0.00004999, fractionOfOne, "< 0.0001"},
		{3e-7, fractionOfOne, "< 0.0001"},
		{0.04, inMonths, "< 0.1"},
		{-3e-7, fractionOfOne, "> -0.0001"},
		{-1.04, inMonths, "-1.0"},
	} {
		if got := measure(c.x, c.d); got != c.want {
			t.Errorf("measure(%v, %d) = %q, want %q", c.x, c.d, got, c.want)
		}
	}
}

// The report's JSON: keys in the type's order, two-space indent, no HTML
// escaping, a final newline; written atomically.
//
// @test-link [[entity_validation_report]]
func TestReportWriteFile(t *testing.T) {
	r := &Report{Format: ReportFormat, Version: ReportVersion, Engine: "x", Stage: 1,
		Findings: []ReportFinding{{Stage: 1, Code: "yaml_syntax", Message: "a <b> & c"}}, Warnings: []Warning{}}
	path := filepath.Join(t.TempDir(), ReportFile)
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteFile(path, r); err != nil {
		t.Fatal(err)
	}
	data := string(readFile(t, path))
	if !strings.HasPrefix(data, "{\n  \"format\": \"archgm/validation-report\",\n  \"version\": 1,\n") ||
		!strings.Contains(data, `"a <b> & c"`) || !strings.HasSuffix(data, "}\n") {
		t.Errorf("written:\n%s", data)
	}
	left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".*.tmp"))
	if len(left) != 0 {
		t.Errorf("temporary files left: %v", left)
	}
}

func encoded(t *testing.T, r *Report) string {
	t.Helper()
	data, err := Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	checkSchema(t, data)
	return string(data)
}

// golden compares got with the file at path, or rewrites it under -update.
func golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if want := readFile(t, path); !bytes.Equal(got, want) {
		t.Fatalf("%s differs from what the code gives; if the change is wanted, run go test ./internal/validate -update\ngot:\n%s", path, got)
	}
}

// checkSchema checks a report document against the committed schema, for
// the keywords the schema uses.
func checkSchema(t *testing.T, doc []byte) {
	t.Helper()
	var schema, value any
	for raw, v := range map[string]*any{string(readFile(t, "../../schema/validation-report-v1.schema.json")): &schema, string(doc): &value} {
		d := json.NewDecoder(strings.NewReader(raw))
		d.UseNumber()
		if err := d.Decode(v); err != nil {
			t.Fatal(err)
		}
	}
	if err := conforms(schema.(map[string]any), value, "$"); err != nil {
		t.Errorf("the report does not validate against the committed schema: %v", err)
	}
}

// conforms checks v against schema s: type, const, enum, pattern,
// minLength, minimum, maximum, properties, required, additionalProperties
// and items, the keywords the report's schema uses.
func conforms(s map[string]any, v any, at string) error {
	if typ, ok := s["type"]; ok {
		types := []any{typ}
		if list, ok := typ.([]any); ok {
			types = list
		}
		if !slices.ContainsFunc(types, func(t any) bool { return isType(v, t.(string)) }) {
			return fmt.Errorf("%s: %v is not of type %v", at, v, typ)
		}
	}
	if c, ok := s["const"]; ok && fmt.Sprint(c) != fmt.Sprint(v) {
		return fmt.Errorf("%s: %v is not %v", at, v, c)
	}
	if e, ok := s["enum"]; ok && !slices.ContainsFunc(e.([]any), func(x any) bool { return fmt.Sprint(x) == fmt.Sprint(v) }) {
		return fmt.Errorf("%s: %v is not one of %v", at, v, e)
	}
	switch v := v.(type) {
	case string:
		if p, ok := s["pattern"]; ok && !regexp.MustCompile(p.(string)).MatchString(v) {
			return fmt.Errorf("%s: %q does not match %s", at, v, p)
		}
		if n, ok := s["minLength"]; ok && len(v) < num(n) {
			return fmt.Errorf("%s: %q is too short", at, v)
		}
	case json.Number:
		x, _ := v.Float64()
		if n, ok := s["minimum"]; ok && x < float64(num(n)) {
			return fmt.Errorf("%s: %v below the minimum", at, v)
		}
		if n, ok := s["maximum"]; ok && x > float64(num(n)) {
			return fmt.Errorf("%s: %v above the maximum", at, v)
		}
	case map[string]any:
		props, _ := s["properties"].(map[string]any)
		for _, k := range s["required"].([]any) {
			if _, ok := v[k.(string)]; !ok {
				return fmt.Errorf("%s: %s missing", at, k)
			}
		}
		for k, x := range v {
			p, ok := props[k]
			if !ok {
				if s["additionalProperties"] == false {
					return fmt.Errorf("%s: %s not in the schema", at, k)
				}
				continue
			}
			if err := conforms(p.(map[string]any), x, at+"."+k); err != nil {
				return err
			}
		}
	case []any:
		if items, ok := s["items"].(map[string]any); ok {
			for i, x := range v {
				if err := conforms(items, x, fmt.Sprintf("%s[%d]", at, i)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func isType(v any, t string) bool {
	switch v := v.(type) {
	case nil:
		return t == "null"
	case bool:
		return t == "boolean"
	case string:
		return t == "string"
	case json.Number:
		_, err := v.Int64()
		return t == "number" || (t == "integer" && err == nil)
	case []any:
		return t == "array"
	case map[string]any:
		return t == "object"
	}
	return false
}

func num(n any) int {
	i, _ := n.(json.Number).Int64()
	return int(i)
}
