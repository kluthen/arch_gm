package registry

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/money"
)

func str(s string) Raw { return Raw{Kind: RawString, Text: s, Line: 7} }
func num(s string) Raw { return Raw{Kind: RawNumber, Text: s, Line: 7} }

func block(fields map[string]Raw) Raw { return Raw{Kind: RawBlock, Fields: fields, Line: 3} }

func list(items ...Raw) Raw { return Raw{Kind: RawList, Items: items, Line: 5} }

// checkOne checks a single-parameter block and returns the value or the one
// error it produced.
func checkOne(t *testing.T, p Param, r Raw) (Value, *ParamError) {
	t.Helper()
	got, errs := Spec{p}.Check(block(map[string]Raw{p.Name: r}))
	if len(errs) > 1 {
		t.Fatalf("%d errors, want at most one: %v", len(errs), errs)
	}
	if len(errs) == 1 {
		return Value{}, errs[0]
	}
	return got[p.Name], nil
}

func wantKind(t *testing.T, err *ParamError, kind ErrorKind) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error, want %v", kind)
	}
	if err.Kind != kind {
		t.Fatalf("error kind %v (%v), want %v", err.Kind, err, kind)
	}
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestIntegerParameter(t *testing.T) {
	p := Param{Name: "max_queue", Type: Integer, Min: "1", Max: "100000", Doc: "backlog"}
	v, err := checkOne(t, p, num("500"))
	if err != nil || v.Int != 500 || v.Type != Integer {
		t.Fatalf("500: got %+v, %v", v, err)
	}
	_, err = checkOne(t, p, num("0"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, num("100001"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, num("1.5"))
	wantKind(t, err, ErrSyntax)
	_, err = checkOne(t, p, num("99999999999999999999"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, str("500"))
	wantKind(t, err, ErrType)
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestDecimalParameter(t *testing.T) {
	p := Param{Name: "adequacy", Type: Decimal, Min: "0", Max: "1", Doc: "share"}
	for _, r := range []Raw{num("0.5"), str("0.5")} {
		v, err := checkOne(t, p, r)
		if err != nil || v.Decimal != 0.5 {
			t.Fatalf("%+v: got %+v, %v", r, v, err)
		}
	}
	// Read from its text: 0.03 gives the float64 nearest to 3/100.
	v, err := checkOne(t, p, str("0.03"))
	if err != nil || v.Decimal != 0.03 {
		t.Fatalf("0.03: got %+v, %v", v, err)
	}
	// The bounds are compared exactly, before the conversion.
	_, err = checkOne(t, p, num("1.0000000000000000000001"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, num("-0.1"))
	wantKind(t, err, ErrRange)
	for _, bad := range []string{"1e-2", ".5", "5.", ".inf", ".nan", "0x1", "1_0", "+0.5", ""} {
		_, err = checkOne(t, p, str(bad))
		wantKind(t, err, ErrSyntax)
	}
	_, err = checkOne(t, p, Raw{Kind: RawBool, Text: "true", Line: 7})
	wantKind(t, err, ErrType)
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestMoneyParameter(t *testing.T) {
	p := Param{Name: "price_per_month", Type: Money, Min: "0", Max: "100000.00", Default: "49.00", Doc: "price"}
	for text, want := range map[string]money.Amount{
		"49.00":     49 * money.MicrosPerUnit,
		"0.000001":  1,
		"100000":    100_000 * money.MicrosPerUnit,
		"12.345678": 12_345_678,
	} {
		v, err := checkOne(t, p, str(text))
		if err != nil || v.Type != Money || v.Money != want {
			t.Fatalf("%s: got %+v, %v; want %d", text, v, err, want)
		}
	}
	// A seventh decimal, an exponent, and other text are refused.
	for _, bad := range []string{"49.0000001", "4.9e1", "49,00", "+49", "", "$49"} {
		_, err := checkOne(t, p, str(bad))
		wantKind(t, err, ErrSyntax)
	}
	// The parameter's range, compared exactly.
	_, err := checkOne(t, p, str("100000.000001"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, str("-0.01"))
	wantKind(t, err, ErrRange)
	// Beyond the amounts the engine holds (MS §9.1).
	_, err = checkOne(t, Param{Name: "amount", Type: Money, Doc: "x"}, str("1000000000.000001"))
	wantKind(t, err, ErrRange)
	// Money is written as a string, never as a YAML number.
	_, err = checkOne(t, p, num("49.00"))
	wantKind(t, err, ErrType)
	// The default is filled in micro-units.
	got, errs := Spec{p}.Check(block(nil))
	if len(errs) != 0 || got["price_per_month"].Money != 49*money.MicrosPerUnit {
		t.Fatalf("default: got %+v, %v", got, errs)
	}
	// Bounds and defaults are read as money.
	for what, bad := range map[string]Param{
		"seven decimals": {Name: "x", Type: Money, Max: "1.0000001", Doc: "x"},
		"a number range": {Name: "x", Type: Money, Min: "1e3", Doc: "x"},
		"bad default":    {Name: "x", Type: Money, Max: "10.00", Default: "10.01", Doc: "x"},
	} {
		if errs := (Spec{bad}).Validate(); len(errs) == 0 {
			t.Errorf("%s: no error", what)
		}
	}
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestDurationParameter(t *testing.T) {
	secs := Param{Name: "boot_time", Type: Duration, Unit: "s", Min: "5s", Max: "30m", Doc: "boot"}
	for text, want := range map[string]time.Duration{
		"60s":   time.Minute,
		"90s":   90 * time.Second,
		"1m30s": 90 * time.Second,
		"30m":   30 * time.Minute,
	} {
		v, err := checkOne(t, secs, str(text))
		if err != nil || v.Duration != want {
			t.Fatalf("%s: got %+v, %v; want %v", text, v, err, want)
		}
	}
	_, err := checkOne(t, secs, str("4s"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, secs, str("30m1s"))
	wantKind(t, err, ErrRange)
	// ms only where the parameter is a latency.
	_, err = checkOne(t, secs, str("6000ms"))
	wantKind(t, err, ErrSyntax)
	for _, bad := range []string{"", "60", "1.5h", "30m1h", "1m1m", "-5s", "5 s", "5S", "1w"} {
		_, err = checkOne(t, secs, str(bad))
		wantKind(t, err, ErrSyntax)
	}
	_, err = checkOne(t, secs, num("60"))
	wantKind(t, err, ErrType)

	latency := Param{Name: "apdex_t", Type: Duration, Unit: "ms", Min: "10ms", Max: "60s", Doc: "target"}
	v, err := checkOne(t, latency, str("1s500ms"))
	if err != nil || v.Duration != 1500*time.Millisecond {
		t.Fatalf("1s500ms: got %+v, %v", v, err)
	}
	_, err = checkOne(t, latency, str("9ms"))
	wantKind(t, err, ErrRange)

	long := Param{Name: "recover_after", Type: Duration, Unit: "s", Min: "1m", Max: "7d", Doc: "wait"}
	v, err = checkOne(t, long, str("3d"))
	if err != nil || v.Duration != 72*time.Hour {
		t.Fatalf("3d: got %+v, %v", v, err)
	}
	_, err = checkOne(t, long, str("99999999999999999999d"))
	wantKind(t, err, ErrRange)
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestInstantParameter(t *testing.T) {
	p := Param{Name: "at", Type: Instant, Doc: "when"}
	v, err := checkOne(t, p, str("2027-01-20T10:30:00Z"))
	want := time.Date(2027, 1, 20, 10, 30, 0, 0, time.UTC)
	if err != nil || !v.Instant.Equal(want) || v.Instant.Location() != time.UTC {
		t.Fatalf("got %+v, %v", v, err)
	}
	for _, bad := range []string{
		"2027-01-20T10:30:00+01:00", "2027-01-20T10:30:00.5Z", "2027-01-20 10:30:00Z",
		"2027-01-20T10:30Z", "2027-02-30T10:30:00Z", "2027-01-20t10:30:00z", "2027-01-20",
	} {
		_, err = checkOne(t, p, str(bad))
		wantKind(t, err, ErrSyntax)
	}
}

// A UTC offset is ±HH:MM, the sign always written, minutes 00 to 59, from
// -12:00 to +14:00, -00:00 refused; it is held as whole minutes and written
// back as it reads (MS §10.3, spec D78).
//
// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestUTCOffsetParameter(t *testing.T) {
	p := Param{Name: "utc_offset", Type: UTCOffset, Required: true, Doc: "local time"}
	for text, minutes := range map[string]int{
		"+05:30": 330, "-05:30": -330, "+00:00": 0, "+01:00": 60, "-12:00": -720, "+14:00": 840,
		"-00:30": -30, "+13:59": 839, "-11:59": -719,
	} {
		v, err := checkOne(t, p, str(text))
		if err != nil || v.Type != UTCOffset || v.UTCOffset != minutes {
			t.Fatalf("%s: got %+v, %v; want %d minutes", text, v, err, minutes)
		}
		if back := FormatUTCOffset(v.UTCOffset); back != text {
			t.Errorf("%s: written back as %s", text, back)
		}
	}
	for _, bad := range []string{"05:30", "01:00", "+1:00", "+01:0", "+0100", "+01:00:00", " +01:00", "", "-00:00", "+05:60", "+05:99", "UTC"} {
		_, err := checkOne(t, p, str(bad))
		wantKind(t, err, ErrSyntax)
	}
	for _, far := range []string{"-12:01", "-13:00", "+14:01", "+15:00", "+99:00"} {
		_, err := checkOne(t, p, str(far))
		wantKind(t, err, ErrRange)
	}
	_, err := checkOne(t, p, num("1"))
	wantKind(t, err, ErrType)

	// Every text the syntax admits reads back to itself, and no two read to
	// the same minutes.
	seen := map[int]string{}
	for _, sign := range "+-" {
		for h := 0; h < 100; h++ {
			for m := 0; m < 100; m++ {
				text := fmt.Sprintf("%c%02d:%02d", sign, h, m)
				minutes, err := ParseUTCOffset(text)
				if err != nil {
					continue
				}
				if FormatUTCOffset(minutes) != text || minutes < -720 || minutes > 840 {
					t.Fatalf("%s: read as %d, written %s", text, minutes, FormatUTCOffset(minutes))
				}
				if other, dup := seen[minutes]; dup {
					t.Fatalf("%s and %s both read as %d", text, other, minutes)
				}
				seen[minutes] = text
			}
		}
	}
	if len(seen) != 840+720+1 {
		t.Fatalf("%d offsets accepted, want every minute from -720 to 840", len(seen))
	}
}

// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
func TestIdentifierParameter(t *testing.T) {
	p := Param{Name: "box", Type: Identifier, Doc: "a box"}
	for _, ok := range []string{"app", "db-1", "a", "a" + strings.Repeat("b", 39)} {
		v, err := checkOne(t, p, str(ok))
		if err != nil || v.Text != ok {
			t.Fatalf("%q: got %+v, %v", ok, v, err)
		}
	}
	for _, bad := range []string{"", "App", "1app", "-app", "app_1", "a" + strings.Repeat("b", 40)} {
		_, err := checkOne(t, p, str(bad))
		wantKind(t, err, ErrSyntax)
	}
	_, err := checkOne(t, p, num("12"))
	wantKind(t, err, ErrType)
}

// @test-link [[entity_parameter_specification]]
// @test-link [[rule_unknown_rejected_with_known_list]]
func TestEnumParameter(t *testing.T) {
	p := Param{Name: "recovery", Type: Enum, Values: []string{"manual", "auto"}, Required: true, Doc: "how"}
	v, err := checkOne(t, p, str("auto"))
	if err != nil || v.Text != "auto" {
		t.Fatalf("got %+v, %v", v, err)
	}
	_, err = checkOne(t, p, str("never"))
	wantKind(t, err, ErrUnknown)
	if want := `unknown recovery "never"; this engine knows: auto, manual`; err.Msg != want {
		t.Fatalf("message %q, want %q", err.Msg, want)
	}
	var u *UnknownError
	if !errors.As(err, &u) || u.Name != "never" {
		t.Fatalf("error does not unwrap to an UnknownError: %v", err)
	}
}

// @test-link [[entity_parameter_specification]]
func TestListParameter(t *testing.T) {
	hours := Param{
		Name: "weekdays", Type: List, MinItems: 24, MaxItems: 24, Doc: "hours",
		Elem: &Param{Type: Decimal, Min: "0", Max: "1"},
	}
	items := make([]Raw, 24)
	for i := range items {
		items[i] = num("0.5")
	}
	items[9] = num("1")
	v, err := checkOne(t, hours, list(items...))
	if err != nil || len(v.Items) != 24 || v.Items[9].Decimal != 1 || v.Items[0].Decimal != 0.5 {
		t.Fatalf("got %+v, %v", v, err)
	}
	_, err = checkOne(t, hours, list(items[:23]...))
	wantKind(t, err, ErrRange)
	items[3] = num("1.5")
	_, err = checkOne(t, hours, list(items...))
	wantKind(t, err, ErrRange)
	if err.Path != "weekdays[3]" {
		t.Fatalf("path %q, want weekdays[3]", err.Path)
	}
	_, err = checkOne(t, hours, num("1"))
	wantKind(t, err, ErrType)

	steps := Param{
		Name: "steps", Type: List, MinItems: 1, Doc: "steps",
		Fields: Spec{
			{Name: "box", Type: Identifier, Required: true, Doc: "box"},
			{Name: "cpu_ms", Type: Decimal, Min: "0.01", Max: "60000", Required: true, Doc: "cpu"},
			{Name: "calls", Type: Integer, Min: "0", Max: "1000", Default: "1", Doc: "calls"},
		},
	}
	v, err = checkOne(t, steps, list(
		block(map[string]Raw{"box": str("app"), "cpu_ms": num("40")}),
		block(map[string]Raw{"box": str("db"), "cpu_ms": num("4"), "calls": num("3")}),
	))
	if err != nil || len(v.Blocks) != 2 {
		t.Fatalf("got %+v, %v", v, err)
	}
	if v.Blocks[0]["calls"].Int != 1 || v.Blocks[1]["calls"].Int != 3 || v.Blocks[1]["box"].Text != "db" {
		t.Fatalf("blocks %+v", v.Blocks)
	}
	_, err = checkOne(t, steps, list(block(map[string]Raw{"box": str("app")})))
	wantKind(t, err, ErrRequired)
	if err.Path != "steps[0].cpu_ms" || err.Line != 3 {
		t.Fatalf("path %q line %d, want steps[0].cpu_ms line 3", err.Path, err.Line)
	}
	_, err = checkOne(t, steps, list())
	wantKind(t, err, ErrRange)
}

// @test-link [[entity_parameter_specification]]
func TestBlockFillsDefaultsAndRefusesMissingRequired(t *testing.T) {
	spec := Spec{
		{Name: "recovery", Type: Enum, Values: []string{"auto", "manual"}, Required: true, Doc: "how"},
		{Name: "boot_time", Type: Duration, Unit: "s", Min: "5s", Max: "30m", Default: "60s", Doc: "boot"},
		{Name: "max_queue", Type: Integer, Min: "1", Max: "100000", Default: "500", Doc: "queue"},
		{Name: "recover_after", Type: Duration, Unit: "s", Min: "1m", Max: "7d", Doc: "wait"},
	}
	got, errs := spec.Check(block(map[string]Raw{"recovery": str("manual"), "max_queue": num("50")}))
	if len(errs) != 0 {
		t.Fatalf("errors: %v", errs)
	}
	if got["boot_time"].Duration != time.Minute {
		t.Fatalf("boot_time default not filled: %+v", got["boot_time"])
	}
	if got["max_queue"].Int != 50 {
		t.Fatalf("max_queue = %+v, want the given 50", got["max_queue"])
	}
	if _, ok := got["recover_after"]; ok {
		t.Fatalf("an absent optional parameter without default appears: %+v", got["recover_after"])
	}

	_, errs = spec.Check(block(nil))
	if len(errs) != 1 || errs[0].Kind != ErrRequired || errs[0].Path != "recovery" || errs[0].Line != 3 {
		t.Fatalf("errors %v, want one missing recovery at line 3", errs)
	}
	if want := `recovery: missing required parameter`; errs[0].Error() != want {
		t.Fatalf("message %q, want %q", errs[0].Error(), want)
	}
}

// @test-link [[entity_parameter_specification]]
// @test-link [[rule_unknown_rejected_with_known_list]]
func TestBlockRefusesUnknownParameter(t *testing.T) {
	spec := Spec{
		{Name: "recovery", Type: Enum, Values: []string{"auto", "manual"}, Doc: "how"},
		{Name: "recover_after", Type: Duration, Unit: "s", Doc: "wait"},
	}
	_, errs := spec.Check(block(map[string]Raw{"recovery": str("auto"), "zz": num("1"), "aa": num("2")}))
	if len(errs) != 2 {
		t.Fatalf("errors %v, want two", errs)
	}
	// In name order, and listing what the engine knows.
	if errs[0].Path != "aa" || errs[1].Path != "zz" || errs[0].Kind != ErrUnknown {
		t.Fatalf("errors %v", errs)
	}
	if want := `unknown parameter "aa"; this engine knows: recover_after, recovery`; errs[0].Msg != want {
		t.Fatalf("message %q, want %q", errs[0].Msg, want)
	}
	_, errs = Spec{}.Check(block(map[string]Raw{"x": num("1")}))
	if len(errs) != 1 || errs[0].Msg != `unknown parameter "x"; this engine knows: none` {
		t.Fatalf("errors %v", errs)
	}
	_, errs = spec.Check(num("1"))
	if len(errs) != 1 || errs[0].Kind != ErrType {
		t.Fatalf("a non-block: errors %v", errs)
	}
}

// @test-link [[entity_parameter_specification]]
func TestReportsEveryErrorInSpecOrder(t *testing.T) {
	spec := Spec{
		{Name: "a", Type: Integer, Required: true, Doc: "a"},
		{Name: "b", Type: Integer, Min: "0", Max: "9", Doc: "b"},
		{Name: "c", Type: Identifier, Doc: "c"},
	}
	_, errs := spec.Check(block(map[string]Raw{"b": num("10"), "c": str("C")}))
	var paths []string
	for _, e := range errs {
		paths = append(paths, e.Path)
	}
	if strings.Join(paths, ",") != "a,b,c" {
		t.Fatalf("paths %v, want a,b,c", paths)
	}
}

// @test-link [[entity_parameter_specification]]
func TestSpecValidity(t *testing.T) {
	bad := map[string]Param{
		"no name":               {Type: Integer, Doc: "x"},
		"bad name":              {Name: "Max-Queue", Type: Integer, Doc: "x"},
		"no type":               {Name: "x", Doc: "x"},
		"no doc":                {Name: "x", Type: Integer},
		"min not parsable":      {Name: "x", Type: Integer, Min: "1.5", Doc: "x"},
		"min above max":         {Name: "x", Type: Integer, Min: "5", Max: "1", Doc: "x"},
		"default out of range":  {Name: "x", Type: Integer, Max: "5", Default: "6", Doc: "x"},
		"required with default": {Name: "x", Type: Integer, Default: "6", Required: true, Doc: "x"},
		"duration without unit": {Name: "x", Type: Duration, Doc: "x"},
		"duration bad unit":     {Name: "x", Type: Duration, Unit: "h", Doc: "x"},
		"range on identifier":   {Name: "x", Type: Identifier, Min: "a", Doc: "x"},
		"enum without values":   {Name: "x", Type: Enum, Doc: "x"},
		"enum bad default":      {Name: "x", Type: Enum, Values: []string{"a"}, Default: "b", Doc: "x"},
		"list without element":  {Name: "x", Type: List, Doc: "x"},
		"list with default":     {Name: "x", Type: List, Elem: &Param{Type: Integer}, Default: "1", Doc: "x"},
		"list both elements":    {Name: "x", Type: List, Elem: &Param{Type: Integer}, Fields: Spec{{Name: "y", Type: Integer, Doc: "y"}}, Doc: "x"},
		"list bad item bounds":  {Name: "x", Type: List, Elem: &Param{Type: Integer}, MinItems: 3, MaxItems: 2, Doc: "x"},
		"list of lists":         {Name: "x", Type: List, Elem: &Param{Type: List, Elem: &Param{Type: Integer}}, Doc: "x"},
		"bad block field":       {Name: "x", Type: List, Fields: Spec{{Name: "y", Type: Integer}}, Doc: "x"},
		"values on integer":     {Name: "x", Type: Integer, Values: []string{"a"}, Doc: "x"},
	}
	for what, p := range bad {
		if errs := (Spec{p}).Validate(); len(errs) == 0 {
			t.Errorf("%s: no error", what)
		}
	}
	if errs := (Spec{{Name: "x", Type: Integer, Doc: "x"}, {Name: "x", Type: Integer, Doc: "x"}}).Validate(); len(errs) == 0 {
		t.Errorf("duplicate parameter: no error")
	}
	good := Spec{
		{Name: "boot_time", Type: Duration, Unit: "s", Min: "5s", Max: "30m", Default: "60s", Doc: "boot"},
		{Name: "weekdays", Type: List, MinItems: 24, MaxItems: 24, Elem: &Param{Type: Decimal, Min: "0", Max: "1"}, Doc: "hours"},
		{Name: "recovery", Type: Enum, Values: []string{"auto", "manual"}, Required: true, Doc: "how"},
		{Name: "at", Type: Instant, Doc: "when"},
		{Name: "utc_offset", Type: UTCOffset, Default: "+00:00", Doc: "local time"},
	}
	if errs := (Spec{{Name: "utc_offset", Type: UTCOffset, Min: "-05:00", Doc: "x"}}).Validate(); len(errs) == 0 {
		t.Errorf("a utc_offset with a range of its own: no error")
	}
	if errs := good.Validate(); len(errs) != 0 {
		t.Errorf("a valid specification: %v", errs)
	}
}

// ParseDuration reads a command line's duration as a scenario's, in whole
// seconds (MS §14.5, spec D130).
//
// @test-link [[api_author_commands]]
func TestParseDuration(t *testing.T) {
	for text, want := range map[string]time.Duration{
		"90s": 90 * time.Second, "1h30m": 90 * time.Minute, "3d": 72 * time.Hour,
		"0s": 0, "1d2h3m4s": 26*time.Hour + 3*time.Minute + 4*time.Second,
	} {
		if got, err := ParseDuration(text); err != nil || got != want {
			t.Errorf("ParseDuration(%q) = %v, %v; want %v", text, got, err, want)
		}
	}
	for _, text := range []string{"", "90", "1.5h", "30m1h", "1h1h", "250ms", "-5s", "1 h"} {
		if got, err := ParseDuration(text); err == nil {
			t.Errorf("ParseDuration(%q) = %v, want an error", text, got)
		}
	}
}

// A duration or {from, to}: a fixed duration is both ends at once, a block
// gives each end, each within the parameter's range; their order is stage
// 3's.
// @test-link [[entity_parameter_specification]]
// @test-link [[req_scenario_values]]
// @test-link [[rule_power_cut_event]]
func TestDurationRangeParameter(t *testing.T) {
	p := Param{Name: "duration", Type: DurationOrRange, Unit: "s", Min: "1m", Max: "7d", Required: true, Doc: "how long"}
	if errs := (Spec{p}).Validate(); errs != nil {
		t.Fatalf("Validate: %v", errs)
	}
	v, err := checkOne(t, p, str("90m"))
	if err != nil || v.Type != DurationOrRange || v.Range != (DurationRange{From: 90 * time.Minute, To: 90 * time.Minute}) {
		t.Fatalf("90m: got %+v, %v", v, err)
	}
	if v.Range.Drawn() {
		t.Errorf("a fixed duration is drawn")
	}
	v, err = checkOne(t, p, block(map[string]Raw{"from": str("10m"), "to": str("2h")}))
	if err != nil || v.Range != (DurationRange{From: 10 * time.Minute, To: 2 * time.Hour}) || !v.Range.Drawn() {
		t.Fatalf("{10m, 2h}: got %+v, %v", v, err)
	}
	// Reversed ends read: stage 3 refuses them.
	v, err = checkOne(t, p, block(map[string]Raw{"from": str("2h"), "to": str("10m")}))
	if err != nil || v.Range != (DurationRange{From: 2 * time.Hour, To: 10 * time.Minute}) || v.Range.Drawn() {
		t.Fatalf("{2h, 10m}: got %+v, %v", v, err)
	}
	_, err = checkOne(t, p, str("30s"))
	wantKind(t, err, ErrRange)
	_, err = checkOne(t, p, block(map[string]Raw{"from": str("10m"), "to": str("8d")}))
	wantKind(t, err, ErrRange)
	if err.Path != "duration.to" {
		t.Errorf("path %q, want duration.to", err.Path)
	}
	_, err = checkOne(t, p, block(map[string]Raw{"from": str("10m")}))
	wantKind(t, err, ErrRequired)
	_, err = checkOne(t, p, block(map[string]Raw{"from": str("10m"), "to": str("1h"), "by": str("1h")}))
	wantKind(t, err, ErrUnknown)
	_, err = checkOne(t, p, str("ten minutes"))
	wantKind(t, err, ErrSyntax)
	_, err = checkOne(t, p, num("60"))
	wantKind(t, err, ErrType)
	if errs := (Spec{{Name: "d", Type: DurationOrRange, Unit: "ms", Doc: "d"}}).Validate(); errs == nil {
		t.Errorf("a duration range in ms: no error")
	}
}
