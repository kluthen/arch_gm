package scenario

import (
	"bytes"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/registry"
)

// shippedDir holds the game's scenarios, which use the richest models.
const shippedDir = "../../scenarios"

// The canonical round trip: whatever loads, its canonical JSON loads back to
// the same value and encodes to the same bytes. The seed corpus is every
// valid fixture the stand-ins know, as YAML and as its canonical JSON, and
// variants of the example that change its values, against the stand-in
// registry.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
func FuzzCanonicalRoundTrip(f *testing.F) {
	reg := standIns(f)
	cat := testCatalogue(f, reg)
	seedCanonical(f, reg, cat, beyondStandIns, validDir)
	f.Fuzz(func(t *testing.T, data []byte, json bool) {
		checkCanonicalRoundTrip(t, reg, cat, data, json)
	})
}

// The same round trip against the real registry (the content package's
// registration), so that every model the game ships with is fuzzed: the
// seed corpus adds the game's scenarios to the valid fixtures and the
// example's variants.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
func FuzzCanonicalRoundTripRegistered(f *testing.F) {
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		f.Fatal(err)
	}
	cat := testCatalogue(f, reg)
	seedCanonical(f, reg, cat, nil, validDir, shippedDir)
	f.Fuzz(func(t *testing.T, data []byte, json bool) {
		checkCanonicalRoundTrip(t, reg, cat, data, json)
	})
}

// beyondStandIns are the valid fixtures that use models the stand-in
// registry does not know: the v0.4 reference scenario's bass acquisition,
// remembered_hazard churn, anniversary billing and network outage (MS v0.4
// §17.1), and v0.5's backups map's policy actions. The fuzz against the
// real registry seeds them.
var beyondStandIns = map[string]bool{"v04-reference": true, "v05-backups": true, "data-no-policy": true,
	"tier-unmet": true, "estimate-over-free-space": true, "data-lost-in-idle-run": true, "caps": true}

// seedCanonical adds every scenario under dirs but the folders in skip, as
// YAML and as its canonical JSON, and variants of the example to the fuzz's
// seed corpus.
func seedCanonical(f *testing.F, reg *registry.Set, cat *hardware.Catalogue, skip map[string]bool, dirs ...string) {
	f.Helper()
	for _, dir := range dirs {
		files, err := filepath.Glob(filepath.Join(dir, "*", FolderFile))
		if err != nil || len(files) == 0 {
			f.Fatalf("no scenario under %s: %v", dir, err)
		}
		for _, name := range files {
			if skip[filepath.Base(filepath.Dir(name))] {
				continue
			}
			data := readFile(f, name)
			f.Add(data, false)
			f.Add(canonical(f, reg, mustLoad(f, reg, data, Input{Hardware: cat})), true)
		}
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
}

// checkCanonicalRoundTrip checks load(canonical(s)) = s and that the
// canonical JSON encodes to the same bytes again, for whatever data loads
// against the catalogue; the canonical JSON loads with none.
func checkCanonicalRoundTrip(t *testing.T, reg *registry.Set, cat *hardware.Catalogue, data []byte, json bool) {
	t.Helper()
	s, err := Load(reg, data, Input{JSON: json, Hardware: cat})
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
}
