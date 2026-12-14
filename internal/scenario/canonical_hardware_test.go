package scenario

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/registry"
)

// hardware-minimal's canonical JSON holds every model it uses resolved, in
// full and inline, with no use, so it loads back to the same value with no
// catalogue, and encodes to the same bytes again.
//
// @test-link [[rule_hardware_models_resolved_into_scenario]]
// @test-link [[specification_scenario_hardware_resolution]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_hardware_directory]]
func TestCanonicalHardwareResolved(t *testing.T) {
	reg := standIns(t)
	s := mustLoad(t, reg, readFile(t, hardwareMinimal), Input{Hardware: testCatalogue(t, reg)})
	c := canonical(t, reg, s)
	var doc struct {
		Hardware struct {
			Models []map[string]any `json:"models"`
		} `json:"hardware"`
	}
	if err := json.Unmarshal(c, &doc); err != nil {
		t.Fatal(err)
	}
	if len(doc.Hardware.Models) != 4 {
		t.Fatalf("%d models in the canonical JSON, want 4:\n%s", len(doc.Hardware.Models), c)
	}
	disk := doc.Hardware.Models[0]
	if _, use := disk["use"]; use || disk["id"] != "hdd-4tb-nas" || disk["kind"] != "disk" || disk["price"] != "120.00" ||
		disk["capacity_gb"] != float64(4000) || disk["failure"] == nil || disk["sources"] == nil {
		t.Errorf("the disk model as written: %v; want it in full, resolved, without use", disk)
	}
	if bytes.Contains(c, []byte(`"use"`)) {
		t.Errorf("the canonical JSON names use:\n%s", c)
	}

	back, err := Load(reg, c, Input{JSON: true}) // no catalogue
	if err != nil {
		t.Fatalf("the canonical JSON does not load without a catalogue: %v", err)
	}
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
	if again := canonical(t, reg, back); !bytes.Equal(again, c) {
		t.Fatalf("canonical(load(canonical(s))) differs:\n%s\n%s", again, c)
	}
}

// Every v0.4 field is written only when the scenario departs from its
// default: hardware-minimal's canonical JSON has no preset, disclose,
// player_at, business hours, landlord, spares, sensors, support or
// reinstall time, and a part installed at the start has no installed; what
// departs is written, a site's sensors after its spares.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_canonical_json]]
// @test-link [[specification_scenario_hardware_resolution]]
func TestCanonicalHardwareDefaultsLeftOut(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	c := string(canonical(t, reg, mustLoad(t, reg, readFile(t, hardwareMinimal), Input{Hardware: cat})))
	for _, key := range []string{"preset", "disclose", "player_at", "business_hours", "landlord", "spares", "support", "reinstall_time",
		"remote_hands", "contractor", "shop", "reason", "sensors"} {
		if strings.Contains(c, `"`+key+`"`) {
			t.Errorf("the canonical JSON writes %s at its default:\n%s", key, c)
		}
	}
	if !strings.Contains(c, `{"id":"line1","model":"isp-pro"}`) || !strings.Contains(c, `{"id":"sw1","model":"switch-8p","installed":"2025-09-01T00:00:00Z"}`) {
		t.Errorf("installed is to be written only before the start:\n%s", c)
	}
	departs := editHardware(t, "  models:\n", "  preset: harsh\n  disclose: [failure_curve]\n  player_at: office\n  models:\n")
	departs = bytes.Replace(departs, []byte("    - {use: switch-8p}"), []byte("    - {use: switch-8p, shop: more, reason: \"Out of stock\"}"), 1)
	departs = bytes.Replace(departs, []byte("psus: [{id: p1, model: psu-550w}]"), []byte("psus: [{id: p1, model: psu-550w}]\n        reinstall_time: 6h"), 1)
	departs = bytes.Replace(departs, []byte(`price_per_month: "0.00"}`), []byte(`price_per_month: "0.00", shop: hidden}`), 1)
	departs = bytes.Replace(departs, []byte("      parts:\n"), []byte("      sensors: [hardware_health]\n      remote_hands: {cost: \"0.00\"}\n      spares: {psu-550w: 1}\n      parts:\n"), 1)
	s := mustLoad(t, reg, departs, Input{Hardware: cat})
	d := string(canonical(t, reg, s))
	for _, want := range []string{`"preset":"harsh"`, `"disclose":["failure_curve"]`, `"player_at":"office"`, `"shop":"more","reason":"Out of stock"}`,
		`"reinstall_time":"6h"`, `"price_per_month":"0.00","shop":"hidden"}`, `"remote_hands":{"cost":"0.00"}`,
		`"spares":{"psu-550w":1},"sensors":["hardware_health"]}`} {
		if !strings.Contains(d, want) {
			t.Errorf("the canonical JSON lacks %s:\n%s", want, d)
		}
	}
	back := mustLoad(t, reg, []byte(d), Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
}

// A site's business hours, contractor and given landlord are written when
// they depart from their defaults, and load back to the same value; a
// shared site's default landlord is not written.
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_hardware_resolution]]
// @test-link [[req_sites]]
func TestCanonicalSiteDeparts(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	shared := mustLoad(t, reg, editHardware(t, "kind: office", "kind: shared"), Input{Hardware: cat})
	if c := string(canonical(t, reg, shared)); strings.Contains(c, `"landlord"`) {
		t.Errorf("the canonical JSON writes a shared site's default landlord:\n%s", c)
	}
	departs := editHardware(t, "kind: office", "kind: shared\n      landlord: {label: \"Station F\", repair: {clock: always, hours: 4}}\n"+
		"      business_hours: {from: \"08:30\", to: \"24:00\"}\n      contractor: {cost: \"90.00\"}")
	s := mustLoad(t, reg, departs, Input{Hardware: cat})
	d := string(canonical(t, reg, s))
	for _, want := range []string{`"business_hours":{"from":"08:30","to":"24:00"}`, `"contractor":{"cost":"90.00"}`,
		`"landlord":{"label":"Station F","repair":{"clock":"always","hours":4}}`} {
		if !strings.Contains(d, want) {
			t.Errorf("the canonical JSON lacks %s:\n%s", want, d)
		}
	}
	back := mustLoad(t, reg, []byte(d), Input{JSON: true})
	if !reflect.DeepEqual(back, s) {
		t.Fatalf("load(canonical(s)) differs from s:\n%+v\n%+v", back, s)
	}
}

// A scenario's hash moves with a change to a catalogue model it uses, and
// only then: a model it does not use may change freely.
//
// @test-link [[rule_hardware_models_resolved_into_scenario]]
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[specification_scenario_hardware_resolution]]
func TestHashMovesWithUsedModelsOnly(t *testing.T) {
	reg := standIns(t)
	dir := t.TempDir()
	files, err := filepath.Glob(filepath.Join(catalogueDir, "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no catalogue file: %v", err)
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), readFile(t, f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	hash := func() string {
		t.Helper()
		cat := testCatalogueIn(t, reg, dir)
		h, err := Hash(reg, mustLoad(t, reg, readFile(t, hardwareMinimal), Input{Hardware: cat}))
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	change := func(id, old, new string) {
		t.Helper()
		path := filepath.Join(dir, id+".yaml")
		data := readFile(t, path)
		if bytes.Count(data, []byte(old)) != 1 {
			t.Fatalf("%q is not in %s exactly once", old, id)
		}
		if err := os.WriteFile(path, bytes.Replace(data, []byte(old), []byte(new), 1), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	before := hash()
	change("ssd-1tb", "price: ", "notes: \"corrected\"\nprice: ")
	change("ups-1500va", "lead_time: 5d", "lead_time: 9d")
	if h := hash(); h != before {
		t.Fatalf("changing models the scenario does not use moved its hash")
	}
	change("psu-550w", "lead_time: ", "notes: \"corrected\"\nlead_time: ")
	moved := hash()
	if moved == before {
		t.Fatalf("changing a model the scenario uses left its hash")
	}
	// The disk's price is the scenario's own: the catalogue's no longer
	// shows, its life does.
	change("hdd-4tb-nas", `price: "110.00"`, `price: "99.00"`)
	if h := hash(); h != moved {
		t.Fatalf("changing a field the scenario overrides moved its hash")
	}
	change("hdd-4tb-nas", "life: 1825d", "life: 1460d")
	if h := hash(); h == moved {
		t.Fatalf("changing a field of a used model the scenario does not override left its hash")
	}
}

// Every scenario with a committed validation report has the hash the
// report names. A scenario without a hardware block keeps its canonical
// JSON and hash through v0.4's and v0.5's fields; one naming a disk,
// internet line or switch model carries the model's rates in its
// canonical JSON, its hash and report moved once when the models gained
// them (spec D494).
//
// @test-link [[rule_scenario_canonical_json]]
// @test-link [[rule_old_scenarios_play_unchanged]]
// @test-link [[rule_hardware_models_resolved_into_scenario]]
// @test-link [[specification_scenario_canonical_v05_defaults]]
// @test-link [[specification_hardware_rate_fields]]
func TestHashesUnchangedWithoutHardware(t *testing.T) {
	reg := registry.NewSet()
	if err := content.Register(reg); err != nil {
		t.Fatal(err)
	}
	cat := testCatalogue(t, reg)
	var reports []string
	for _, dir := range []string{shippedDir, validDir} {
		r, err := filepath.Glob(filepath.Join(dir, "*", "validation.json"))
		if err != nil {
			t.Fatal(err)
		}
		reports = append(reports, r...)
	}
	if len(reports) < 10 {
		t.Fatalf("only %d validation reports found", len(reports))
	}
	for _, report := range reports {
		t.Run(report, func(t *testing.T) {
			var r struct {
				Scenario struct {
					SHA256 string `json:"sha256"`
				} `json:"scenario"`
			}
			if err := json.Unmarshal(readFile(t, report), &r); err != nil {
				t.Fatal(err)
			}
			s := mustLoad(t, reg, readFile(t, filepath.Join(filepath.Dir(report), FolderFile)), Input{Hardware: cat})
			h, err := Hash(reg, s)
			if err != nil {
				t.Fatal(err)
			}
			if h != r.Scenario.SHA256 {
				t.Errorf("hash %s, the committed report's %s", h, r.Scenario.SHA256)
			}
			if s.Hardware == nil {
				return
			}
			c := string(canonical(t, reg, s))
			for _, m := range s.Hardware.Models {
				for _, rate := range modelRates(m) {
					if !strings.Contains(c, rate) {
						t.Errorf("model %s: the canonical JSON lacks %s", m.ID, rate)
					}
				}
			}
		})
	}
}

// modelRates are a resolved model's rate fields as its canonical JSON
// writes them, after its kind's other fields: none for a kind without
// rates.
func modelRates(m PartModel) []string {
	switch {
	case m.Disk != nil:
		return []string{fmt.Sprintf(`"rebuild_mb_s":%d,"iops":%d,"mb_s":%d`, m.Disk.RebuildMBs, m.Disk.IOPS, m.Disk.MBs)}
	case m.Line != nil:
		return []string{fmt.Sprintf(`"mbps":%d}`, m.Line.Mbps)}
	case m.Switch != nil:
		return []string{fmt.Sprintf(`"mbps":%d}`, m.Switch.Mbps)}
	}
	return nil
}
