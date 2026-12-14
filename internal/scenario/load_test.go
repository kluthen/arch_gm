package scenario

import (
	"bytes"
	"errors"
	"flag"
	"os"

	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

var update = flag.Bool("update", false, "rewrite the golden files under testdata/")

const (
	validDir = "../../testdata/scenarios/valid"
	example  = validDir + "/first-server/scenario.yaml"
)

func readFile(t testing.TB, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// mustLoad loads a scenario that must load.
func mustLoad(t testing.TB, reg *registry.Set, data []byte, in Input) *Scenario {
	t.Helper()
	s, err := Load(reg, data, in)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return s
}

func canonical(t testing.TB, reg *registry.Set, s *Scenario) []byte {
	t.Helper()
	c, err := Canonical(reg, s)
	if err != nil {
		t.Fatalf("Canonical: %v", err)
	}
	return c
}

// findings loads data, which must be refused, and returns the findings.
func findings(t testing.TB, reg *registry.Set, data []byte, in Input) Findings {
	t.Helper()
	s, err := Load(reg, data, in)
	if err == nil {
		t.Fatalf("Load accepted the scenario; want a refusal")
	}
	if s != nil {
		t.Errorf("Load returned a scenario along with its findings")
	}
	var fs Findings
	if !errors.As(err, &fs) || len(fs) == 0 {
		t.Fatalf("Load's error is a %T, not Findings: %v", err, err)
	}
	return fs
}

// one expects exactly one finding, with that stage, code and path.
func one(t testing.TB, fs Findings, stage int, code, path string) Finding {
	t.Helper()
	if len(fs) != 1 || fs[0].Stage != stage || fs[0].Code != code || fs[0].Path != path {
		t.Fatalf("findings:\n%v\n%+v\nwant one: stage %d, %s at %q", fs, fs, stage, code, path)
	}
	return fs[0]
}

// edit returns the example with old replaced by new, once.
func edit(t testing.TB, old, new string) []byte {
	t.Helper()
	data := readFile(t, example)
	if bytes.Count(data, []byte(old)) != 1 {
		t.Fatalf("%q is not in the example exactly once", old)
	}
	return bytes.Replace(data, []byte(old), []byte(new), 1)
}

func golden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if want := readFile(t, path); !bytes.Equal(got, want) {
		t.Fatalf("%s differs from what the code gives; if the change is wanted, run go test ./internal/scenario -update\ngot:\n%s", path, got)
	}
}

// The MS §10.4 example loads, every default filled in, and its canonical
// JSON loads back to the same value, byte-stable.
//
// @test-link [[entity_scenario]]
// @test-link [[req_scenario_contract]]
// @test-link [[req_scenario_structure]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
func TestExampleLoadsAndRoundTrips(t *testing.T) {
	reg := standIns(t)
	s, err := LoadFile(reg, nil, example)
	if err != nil {
		t.Fatalf("LoadFile: %v", err)
	}
	if s.ID != "first-server" || s.Seed != 4242 || s.Version != 1 || s.Currency != "USD" ||
		!s.Start.Equal(time.Date(2027, 1, 4, 0, 0, 0, 0, time.UTC)) || !strings.HasPrefix(s.Briefing, "You run Ledgerly") {
		t.Fatalf("top-level fields: %+v", s)
	}
	if z := s.Catalogue.Sizes[1]; z.ID != "vm-2" || z.For != "server" || z.VCPU != 2 || z.PricePerMonth != 30*money.MicrosPerUnit {
		t.Errorf("size vm-2: %+v", z)
	}
	box := s.Architecture.Boxes[0]
	if box.Params["boot_time"].Duration != time.Minute || box.Params["max_queue"].Int != 500 {
		t.Errorf("app's component defaults: %+v", box.Params)
	}
	seg := s.Customers.Segments[0]
	if seg.Params["utc_offset"].UTCOffset != 60 || seg.Params["price_per_month"].Money != 49*money.MicrosPerUnit {
		t.Errorf("segment parameters: %+v", seg.Params)
	}
	var traits []string
	for _, tr := range seg.Traits {
		traits = append(traits, tr.Trait+":"+tr.Model)
	}
	if want := "activity:weekly_table journey:request_response satisfaction:asymmetric_stock churn:linear_hazard acquisition:steady_rate billing:monthly_calendar"; strings.Join(traits, " ") != want {
		t.Errorf("traits %v, want %s", traits, want)
	}
	steps := seg.Traits[1].Params["steps"].Blocks
	if len(steps) != 2 || steps[0]["calls"].Int != 1 || steps[1]["calls"].Int != 3 || steps[1]["box"].Text != "db" {
		t.Errorf("journey steps: %+v", steps)
	}
	if seg.Traits[2].Params["rise_time"].Duration != 7*24*time.Hour {
		t.Errorf("an omitted trait's model has its defaults: %+v", seg.Traits[2])
	}
	if s.Economy.Overdraft != 0 || s.Economy.StartingCash != 800*money.MicrosPerUnit {
		t.Errorf("economy: %+v", s.Economy)
	}
	if got := s.Availability.Sizes; len(got) != 2 || got[0].Box != "app" || got[1].Box != "db" {
		t.Errorf("availability sizes: %+v", got)
	}
	ev := s.Events[1]
	if ev.Timing.Kind != TimingWindow || ev.Timing.Window.To.Hour() != 14 || ev.Params["recovery"].Text != "manual" || ev.Expect != "felt" {
		t.Errorf("day-crash: %+v", ev)
	}

	c := canonical(t, reg, s)
	golden(t, "testdata/first-server.canonical.json", c)
	back := mustLoad(t, reg, c, Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
	if again := canonical(t, reg, back); !bytes.Equal(again, c) {
		t.Fatalf("canonical(load(canonical(s))) differs:\n%s\n%s", again, c)
	}
	h, err := Hash(reg, s)
	if err != nil || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(h) {
		t.Fatalf("Hash = %q, %v", h, err)
	}
}

// Two files that differ only in formatting, comments, key order, quoting or
// defaults written out have the same canonical bytes and hash.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
func TestFormattingLeavesTheHashAlone(t *testing.T) {
	reg := standIns(t)
	base, err := Hash(reg, mustLoad(t, reg, readFile(t, example), Input{}))
	if err != nil {
		t.Fatal(err)
	}
	for name, data := range map[string][]byte{
		"comments and quoting":        edit(t, `title: "Ten customers, one server"`, "# a comment\ntitle: 'Ten customers, one server'  # another"),
		"key order":                   edit(t, "seed: 4242\n", ""),
		"defaults written":            edit(t, "satisfaction:  {model: asymmetric_stock}", "satisfaction:  {model: asymmetric_stock, rise_time: 7d, initial: \"0.8\"}"),
		"decimal written as a string": edit(t, "requests_per_customer_per_second: 0.5", `requests_per_customer_per_second: "0.50"`),
		"money with more zeros":       edit(t, `starting_cash: "800.00"`, `starting_cash: "800.000000"`),
		"duration in other parts":     edit(t, `recover_after: "25m"`, `recover_after: "1500s"`),
		"currency written":            edit(t, "currency: USD", "currency: \"USD\""),
		"overdraft omitted":           edit(t, "  overdraft: \"0.00\"\n", ""),
	} {
		if name == "key order" {
			data = append(data, "seed: 4242\n"...)
		}
		t.Run(name, func(t *testing.T) {
			h, err := Hash(reg, mustLoad(t, reg, data, Input{}))
			if err != nil || h != base {
				t.Fatalf("hash %s, %v; want %s", h, err, base)
			}
		})
	}
}

// The canonical texts of the values (specification_scenario_canonical_json).
//
// @test-link [[specification_scenario_canonical_json]]
func TestCanonicalTexts(t *testing.T) {
	for a, want := range map[money.Amount]string{
		49 * money.MicrosPerUnit: "49.00", 12_500: "0.0125", -3_500_000: "-3.50", 0: "0.00", 1: "0.000001",
		-money.MaxAbsAmount: "-1000000000.00", 1_234_560: "1.23456",
	} {
		if got := canonicalMoney(a); got != want {
			t.Errorf("canonicalMoney(%d) = %s, want %s", a, got, want)
		}
	}
	for d, want := range map[time.Duration]string{
		0: "0s", 90 * time.Second: "1m30s", 26 * time.Hour: "1d2h", 250 * time.Millisecond: "250ms",
		3*24*time.Hour + 1500*time.Millisecond: "3d1s500ms",
	} {
		if got := canonicalDuration(d); got != want {
			t.Errorf("canonicalDuration(%v) = %s, want %s", d, got, want)
		}
	}
	for f, want := range map[float64]string{0.5: "0.5", 0.03: "0.03", 1: "1", 1e-7: "0.0000001", 1e21: "1000000000000000000000", 0.30000000000000004: "0.30000000000000004"} {
		if got := canonicalDecimal(f); got != want {
			t.Errorf("canonicalDecimal(%v) = %s, want %s", f, got, want)
		}
	}
}

// A newer format version is refused with MS §10.2's message, the engine
// version read from internal/version; another format, or a version that is
// not an integer, is refused too.
//
// @test-link [[rule_scenario_format_version]]
// @test-link [[req_validator]]
func TestFormatAndVersion(t *testing.T) {
	reg := standIns(t)
	f := one(t, findings(t, reg, edit(t, "version: 1", "version: 2"), Input{}), StageParse, CodeUnsupportedVersion, "version")
	if want := "scenario format version 2 is newer than this engine (archgm 0.4.0) supports (1)"; f.Message != want || f.Line != 2 {
		t.Fatalf("message %q at line %d, want %q at line 2", f.Message, f.Line, want)
	}
	one(t, findings(t, reg, edit(t, "version: 1", "version: 99999999999999999999"), Input{}), StageParse, CodeUnsupportedVersion, "version")
	for _, v := range []string{"0", "-1", `"1"`, "1.0", "[1]"} {
		f := one(t, findings(t, reg, edit(t, "version: 1", "version: "+v), Input{}), StageParse, CodeUnsupportedVersion, "version")
		if !strings.Contains(f.Message, "supports (1)") {
			t.Errorf("version %s: message %q does not name the versions supported", v, f.Message)
		}
	}
	one(t, findings(t, reg, edit(t, "version: 1\n", ""), Input{}), StageParse, CodeUnsupportedVersion, "")
	one(t, findings(t, reg, edit(t, "format: archgm/scenario", "format: archgm/save"), Input{}), StageParse, CodeUnknownFormat, "format")
	one(t, findings(t, reg, edit(t, "format: archgm/scenario\n", ""), Input{}), StageParse, CodeUnknownFormat, "")
	one(t, findings(t, reg, []byte("- format: archgm/scenario\n"), Input{}), StageParse, CodeUnknownFormat, "")
	// The format is checked before any field: a newer file's new fields are
	// not what it is refused for.
	one(t, findings(t, reg, append(edit(t, "version: 1", "version: 2"), "new_block: {}\n"...), Input{}), StageParse, CodeUnsupportedVersion, "version")
}

// An unknown kind, model, field, timing or action is refused with the list
// of what the engine knows.
//
// @test-link [[rule_unknown_rejected_with_known_list]]
// @test-link [[rule_segment_traits_are_models]]
// @test-link [[req_scenario_structure]]
func TestUnknownNamesListWhatTheEngineKnows(t *testing.T) {
	reg := standIns(t)
	for _, c := range []struct {
		old, new, code, path, known string
	}{
		{"kind: crash\n    target: app\n    timing: {at:", "kind: flood\n    target: app\n    timing: {at:", CodeUnknownKind, "events[0].kind", `unknown event kind "flood"; this engine knows: catalogue_change, crash`},
		{"kind: server,   label", "kind: router,   label", CodeUnknownKind, "architecture.boxes[0].kind", "this engine knows: database, object_storage, server"},
		{"for: database", "for: cache", CodeUnknownKind, "catalogue.sizes[2].for", "this engine knows: database, object_storage, server"},
		{"kind: self_serve", "kind: enterprise", CodeUnknownKind, "customers.segments[0].kind", "this engine knows: contract, self_serve"},
		{"model: linear_hazard", "model: peak_end_hazard", CodeUnknownModel, "customers.segments[0].churn.model", `unknown churn model "peak_end_hazard"; this engine knows: linear_hazard`},
		{"{kind: survive}", "{kind: thrive}", CodeUnknownKind, "objectives[0].kind", "this engine knows: account_renews, customer_count, keep_cash_above, push_prospects_lost_at_most, survive"},
		{"actions: [restart, resize]", "actions: [restart, rollback]", CodeUnknownAction, "availability.actions[1]", "this engine knows: accept_offer, decline_offer, resize, restart"},
		{"timing: {at:", "timing: {every:", CodeUnknownTiming, "events[0].timing.every", "this engine knows: at, background, when, window"},
		{"currency: USD", "currency: USD\nnotes: x", CodeUnknownField, "notes", "this engine knows: architecture, availability, briefing, catalogue, currency, customers, economy, end, events, format, gm_notes, hardware, id, objectives, policies, seed, settle_after, start, title, version"},
		{"label: \"Bakeries\"", "label: \"Bakeries\"\n      region: eu", CodeUnknownField, "customers.segments[0].region", "this engine knows: acquisition, active, activity, billing, churn, id, initial_customers, journey, kind, label, price_per_month, satisfaction, signals, utc_offset"},
		{"{box: app, cpu_ms: 40}", "{box: app, cpu_ms: 40, gpu_ms: 1}", CodeUnknownField, "customers.segments[0].journey.steps[0].gpu_ms", "this engine knows: box, calls, cpu_ms"},
		{"{model: asymmetric_stock}", "{model: asymmetric_stock, mood: 1}", CodeUnknownField, "customers.segments[0].satisfaction.mood", "this engine knows: adequacy, fall_time, initial, model, rise_time"},
		{"params: {recovery: manual}", "params: {recovery: sometimes}", CodeUnknownValue, "events[1].params.recovery", "this engine knows: auto, manual"},
		{"expect: felt", "expect: maybe", CodeUnknownValue, "events[1].expect", "this engine knows: felt, offered, unnoticed"},
	} {
		t.Run(c.code+" "+c.path, func(t *testing.T) {
			f := one(t, findings(t, reg, edit(t, c.old, c.new), Input{}), StageSchema, c.code, c.path)
			if !strings.Contains(f.Message, c.known) || f.Line == 0 {
				t.Fatalf("finding %+v; want its line and a message containing %q", f, c.known)
			}
		})
	}
}

// Stage 2 refuses a missing field, a value of the wrong type, outside its
// syntax or its range, and reports them all together in document order.
//
// @test-link [[req_scenario_structure]]
// @test-link [[req_scenario_values]]
// @test-link [[req_validator]]
func TestSchemaStage(t *testing.T) {
	reg := standIns(t)
	for _, c := range []struct {
		old, new, code, path string
	}{
		{"title: \"Ten customers, one server\"\n", "", CodeMissingField, "title"},

		{"      initial_customers: 10\n", "", CodeMissingField, "customers.segments[0].initial_customers"},
		{"  starting_cash: \"800.00\"\n", "", CodeMissingField, "economy.starting_cash"},
		{"seed: 4242", "seed: 9007199254740992", CodeOutOfRange, "seed"},
		{"seed: 4242", "seed: -1", CodeOutOfRange, "seed"},
		{"seed: 4242", `seed: "4242"`, CodeWrongType, "seed"},
		{`price_per_month: "49.00"`, `price_per_month: 49.00`, CodeWrongType, "customers.segments[0].price_per_month"},
		{`price_per_month: "49.00"`, `price_per_month: "49.0000001"`, CodeBadValue, "customers.segments[0].price_per_month"},
		{`price_per_month: "49.00"`, `price_per_month: "100000.01"`, CodeOutOfRange, "customers.segments[0].price_per_month"},
		{`"15.00"}`, `"1000000.01"}`, CodeOutOfRange, "catalogue.sizes[0].price_per_month"},
		{"vcpu: 2, ram_mb: 4096", "vcpu: 65, ram_mb: 4096", CodeOutOfRange, "catalogue.sizes[1].vcpu"},
		{"requests_per_customer_per_second: 0.5", "requests_per_customer_per_second: 5e-1", CodeBadValue, "customers.segments[0].journey.requests_per_customer_per_second"},
		{"requests_per_customer_per_second: 0.5", "requests_per_customer_per_second: .inf", CodeBadValue, "customers.segments[0].journey.requests_per_customer_per_second"},
		{`apdex_t: "500ms"`, `apdex_t: "5ms"`, CodeOutOfRange, "customers.segments[0].journey.apdex_t"},
		{`recover_after: "25m"`, `recover_after: "25m500ms"`, CodeBadValue, "events[0].params.recover_after"},
		{`start: "2027-01-04T00:00:00Z"`, `start: "2027-01-04T00:00:30Z"`, CodeNotWholeMin, "start"},
		{`start: "2027-01-04T00:00:00Z"`, `start: "2027-01-04"`, CodeBadValue, "start"},
		{`{at: "2027-01-12T02:00:00Z"}`, `{at: "2027-01-12T02:00:00+01:00"}`, CodeBadValue, "events[0].timing.at"},
		{"id: night-crash", "id: Night-Crash", CodeBadValue, "events[0].id"},
		{"currency: USD", "currency: usd", CodeBadValue, "currency"},
		{"weekend: [0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]", "weekend: [0,0,0]", CodeOutOfRange, "customers.segments[0].activity.weekend"},
		{"0.3,1,1,1,0.8", "0.3,1,1,1,1.8", CodeOutOfRange, "customers.segments[0].activity.weekdays[12]"},
		{`timing: {at: "2027-01-12T02:00:00Z"}`, `timing: {}`, CodeMissingField, "events[0].timing"},
		{`timing: {at: "2027-01-12T02:00:00Z"}`, `timing: {at: "2027-01-12T02:00:00Z", window: {from: "2027-01-12T02:00:00Z", to: "2027-01-12T03:00:00Z"}}`, CodeBadValue, "events[0].timing"},
		{"steps: [{box: app, cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]", "steps: [{cpu_ms: 40}, {box: db, cpu_ms: 4, calls: 3}]", CodeMissingField, "customers.segments[0].journey.steps[0].box"},
		{"{kind: survive}", "survive", CodeWrongType, "objectives[0]"},
	} {
		t.Run(c.code+" "+c.path, func(t *testing.T) {
			f := one(t, findings(t, reg, edit(t, c.old, c.new), Input{}), StageSchema, c.code, c.path)
			if f.Line == 0 || f.Message == "" {
				t.Fatalf("finding not located or without message: %+v", f)
			}
		})
	}

	// Every finding of the stage, together, in document order.
	data := edit(t, "seed: 4242", "seed: -1")
	data = bytes.Replace(data, []byte("expect: felt"), []byte("expect: maybe"), 1)
	data = bytes.Replace(data, []byte("vcpu: 1, ram_mb: 2048, disk_gb: 40"), []byte("vcpu: 0, ram_mb: 2048, disk_gb: 40"), 1)
	fs := findings(t, reg, data, Input{})
	var got []string
	for _, f := range fs {
		got = append(got, f.Path)
	}
	if want := "seed catalogue.sizes[0].vcpu events[1].expect"; strings.Join(got, " ") != want {
		t.Fatalf("findings at %v, want %s", got, want)
	}
}

// A UTC offset without its sign, past -12:00 or +14:00, with minutes over
// 59, or written -00:00 is refused; checked through the segment kind's
// parameter specification (spec D78).
//
// @test-link [[req_scenario_values]]
// @test-link [[entity_parameter_specification]]
func TestSegmentUTCOffset(t *testing.T) {
	reg := standIns(t)
	for text, code := range map[string]string{
		`"01:00"`: CodeBadValue, `"-12:30"`: CodeOutOfRange, `"+14:30"`: CodeOutOfRange,
		`"+05:60"`: CodeBadValue, `"-00:00"`: CodeBadValue, "1": CodeWrongType,
	} {
		one(t, findings(t, reg, edit(t, `utc_offset: "+01:00"`, "utc_offset: "+text), Input{}), StageSchema, code, "customers.segments[0].utc_offset")
	}
	s := mustLoad(t, reg, edit(t, `utc_offset: "+01:00"`, `utc_offset: "-05:30"`), Input{})
	if got := s.Customers.Segments[0].Params["utc_offset"].UTCOffset; got != -330 {
		t.Fatalf("-05:30 held as %d minutes, want -330", got)
	}
	if !bytes.Contains(canonical(t, reg, s), []byte(`"utc_offset":"-05:30"`)) {
		t.Fatalf("-05:30 not written back as it reads")
	}
}

// A plain << in value position is the text << where text is expected, and
// a type error elsewhere, never a merge-key refusal.
//
// @test-link [[entity_scenario_finding]]
// @test-link [[rule_scenario_yaml_strict_subset]]
func TestPlainMergeValueIsText(t *testing.T) {
	reg := standIns(t)
	s := mustLoad(t, reg, edit(t, `label: "App server"`, "label: <<"), Input{})
	if s.Architecture.Boxes[0].Label != "<<" {
		t.Fatalf("label %q, want <<", s.Architecture.Boxes[0].Label)
	}
	one(t, findings(t, reg, edit(t, "seed: 4242", "seed: <<"), Input{}), StageSchema, CodeWrongType, "seed")
}

// A scenario given as JSON is read with the same rules, and refused when it
// carries an unknown field, a duplicate key, trailing data, too much nesting
// or too many bytes, or is not JSON.
//
// @test-link [[rule_scenario_input_bounded]]
// @test-link [[req_scenario_contract]]
func TestJSONInput(t *testing.T) {
	reg := standIns(t)
	c := canonical(t, reg, mustLoad(t, reg, readFile(t, example), Input{}))
	with := func(old, new string) []byte {
		t.Helper()
		if !bytes.Contains(c, []byte(old)) {
			t.Fatalf("%q not in the canonical JSON", old)
		}
		return bytes.Replace(c, []byte(old), []byte(new), 1)
	}
	one(t, findings(t, reg, with(`"seed":4242,`, `"seed":4242,"sede":1,`), Input{JSON: true}), StageSchema, CodeUnknownField, "sede")
	one(t, findings(t, reg, with(`"seed":4242,`, `"seed":"4242",`), Input{JSON: true}), StageSchema, CodeWrongType, "seed")
	one(t, findings(t, reg, with(`"seed":4242,`, `"seed":4242.0,`), Input{JSON: true}), StageSchema, CodeBadValue, "seed")
	one(t, findings(t, reg, with(`"seed":4242,`, `"seed":4242,"seed":4243,`), Input{JSON: true}), StageParse, CodeJSONDuplicateKey, "seed")
	one(t, findings(t, reg, append(slices.Clone(c), " {}"...), Input{JSON: true}), StageParse, CodeJSONTrailingData, "")
	mustLoad(t, reg, append(slices.Clone(c), "\n"...), Input{JSON: true}) // whitespace is not data
	one(t, findings(t, reg, c[:len(c)-1], Input{JSON: true}), StageParse, CodeJSONSyntax, "")
	one(t, findings(t, reg, nil, Input{JSON: true}), StageParse, CodeJSONSyntax, "")
	deep := []byte(`{"format":"archgm/scenario","version":1,"x":` + strings.Repeat("[", 40) + strings.Repeat("]", 40) + "}")
	one(t, findings(t, reg, deep, Input{JSON: true}), StageParse, CodeTooDeep, "x"+strings.Repeat("[0]", 31))
	big := append([]byte(`{"format":"archgm/scenario","version":1,"title":"`), bytes.Repeat([]byte("a"), MaxFileSize)...)
	one(t, findings(t, reg, append(big, `"}`...), Input{JSON: true}), StageParse, CodeTooLarge, "")

	fs := findings(t, reg, []byte("{\n  \"format\": \"archgm/scenario\",\n  \"version\": 1,\n  \"seed\": -1\n}"), Input{JSON: true})
	i := slices.IndexFunc(fs, func(f Finding) bool { return f.Code == CodeOutOfRange })
	if i < 0 || fs[i].Path != "seed" || fs[i].Line != 4 || fs[i].Column != 11 {
		t.Fatalf("findings %+v; want seed out of range at 4:11", fs)
	}
}
