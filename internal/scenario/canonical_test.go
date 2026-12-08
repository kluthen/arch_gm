package scenario

import (
	"bytes"
	"path/filepath"
	"reflect"
	"testing"
)

// The canonical round trip: whatever loads, its canonical JSON loads back to
// the same value and encodes to the same bytes. The seed corpus is every
// valid fixture, as YAML and as its canonical JSON, and variants of the
// example that change its values.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
func FuzzCanonicalRoundTrip(f *testing.F) {
	reg := standIns(f)
	files, err := filepath.Glob(filepath.Join(validDir, "*", FolderFile))
	if err != nil || len(files) == 0 {
		f.Fatalf("no valid fixture: %v", err)
	}
	for _, name := range files {
		data := readFile(f, name)
		f.Add(data, false)
		f.Add(canonical(f, reg, mustLoad(f, reg, data, Input{})), true)
	}
	for _, c := range [][2]string{
		{`utc_offset: "+01:00"`, `utc_offset: "-09:30"`},
		{"requests_per_customer_per_second: 0.5", `requests_per_customer_per_second: "0.1234567890123456789"`},
		{`starting_cash: "800.00"`, `starting_cash: "-0.000001"`},
		{`recover_after: "25m"`, `recover_after: "6d23h59m59s"`},
		{`apdex_t: "500ms"`, `apdex_t: "1s250ms"`},
		{`title: "Ten customers, one server"`, `title: "<b>&amp;</b> \u00e9\t\"q\""`},
		{"satisfaction:  {model: asymmetric_stock}", "satisfaction:  {model: asymmetric_stock, adequacy: 0.95, fall_time: 1d}"},
		{"{kind: customer_count, params: {at_least: 8}}", `{kind: customer_count, params: {at_least: 8, on: "2027-02-01T00:00:00Z"}}`},
		{"sizes: {app: [vm-1, vm-2], db: [db-1]}", "sizes: {db: [db-1], app: [vm-2, vm-1]}"},
	} {
		f.Add(edit(f, c[0], c[1]), false)
	}
	f.Fuzz(func(t *testing.T, data []byte, json bool) {
		s, err := Load(reg, data, Input{JSON: json})
		if err != nil {
			return
		}
		c, err := Canonical(reg, s)
		if err != nil {
			t.Fatalf("Canonical of a loaded scenario: %v", err)
		}
		back, err := Load(reg, c, Input{JSON: true})
		if err != nil {
			t.Fatalf("the canonical JSON does not load: %v\n%s", err, c)
		}
		if !reflect.DeepEqual(back, s) {
			t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
		}
		again, err := Canonical(reg, back)
		if err != nil || !bytes.Equal(again, c) {
			t.Fatalf("canonical(load(canonical(s))) differs (%v):\n%s\n%s", err, again, c)
		}
	})
}
