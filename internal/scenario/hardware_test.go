package scenario

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
)

const (
	// catalogueDir is the game's hardware catalogue.
	catalogueDir = "../../hardware"
	// hardwareMinimal is the smallest scenario with hardware: an office, a
	// RAID 1 server, a line and a switch.
	hardwareMinimal = validDir + "/hardware-minimal/scenario.yaml"
)

// testCatalogue is the game's catalogue, read against reg's part kinds.
func testCatalogue(t testing.TB, reg *registry.Set) *hardware.Catalogue {
	t.Helper()
	return testCatalogueIn(t, reg, catalogueDir)
}

// testCatalogueIn is the catalogue in dir, every file valid.
func testCatalogueIn(t testing.TB, reg *registry.Set, dir string) *hardware.Catalogue {
	t.Helper()
	cat, err := hardware.Load(dir, reg.PartKinds, ReadRaw)
	if err != nil {
		t.Fatalf("the catalogue: %v", err)
	}
	return cat
}

// editHardware returns hardware-minimal with old replaced by new, once.
func editHardware(t testing.TB, old, new string) []byte {
	t.Helper()
	data := readFile(t, hardwareMinimal)
	if bytes.Count(data, []byte(old)) != 1 {
		t.Fatalf("%q is not in hardware-minimal exactly once", old)
	}
	return bytes.Replace(data, []byte(old), []byte(new), 1)
}

func amount(t testing.TB, text string) money.Amount {
	t.Helper()
	a, err := money.Parse(text, 0, money.MaxAbsAmount)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// hardware-minimal loads against the catalogue: its models resolved, the
// catalogue's data with the scenario's override, and every default of its
// block, its site and its box filled in.
//
// @test-link [[rule_scenario_hardware_models]]
// @test-link [[specification_scenario_hardware_resolution]]
// @test-link [[req_sites]]
// @test-link [[rule_boxes_on_sites]]
func TestHardwareMinimalLoads(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	s, err := LoadFile(reg, cat, hardwareMinimal)
	if err != nil {
		t.Fatal(err)
	}
	h := s.Hardware
	if h == nil || h.Preset != hardware.PresetModern || h.PlayerAt != PlayerElsewhere || h.Disclose != nil {
		t.Fatalf("hardware block %+v; want the defaults: modern, elsewhere, nothing disclosed", h)
	}
	if len(h.Models) != 4 {
		t.Fatalf("%d models, want 4", len(h.Models))
	}
	disk, _ := h.Model("hdd-4tb-nas")
	inCat, _ := cat.Lookup("hdd-4tb-nas")
	if disk.Price != amount(t, "120.00") || inCat.Price != amount(t, "110.00") {
		t.Errorf("the disk's price %v (catalogue %v); want the override 120.00 over the catalogue's 110.00", disk.Price, inCat.Price)
	}
	if disk.Disk == nil || disk.Disk.CapacityGB != 4000 || disk.Label != inCat.Label || len(disk.Failure.Modern) != len(inCat.Failure.Modern) {
		t.Errorf("the disk %+v does not carry the catalogue's other fields", disk.Model)
	}
	line, _ := h.Model("isp-pro")
	if line.Line == nil || line.Provider != line.Label || line.Shop != "" {
		t.Errorf("the line %+v: want its kind's fields, its provider defaulted to its label, no shop mark", line)
	}

	st := h.Sites[0]
	if st.BusinessHours != DefaultBusinessHours || st.Landlord != nil || st.RemoteHands != nil || st.Contractor != nil || st.Spares != nil {
		t.Errorf("site %+v; want 09:00 to 18:00, no landlord on an office, no remote hands, contractor or spares", st)
	}
	if st.UTCOffset != 60 || st.Travel != (Travel{Time: 40 * time.Minute, Cost: amount(t, "6.00")}) {
		t.Errorf("site %+v: utc_offset or travel misread", st)
	}
	if !st.Parts[1].Installed.Equal(s.Start) || st.Parts[0].Installed.Equal(s.Start) {
		t.Errorf("parts %+v: a part without installed is installed at the start, one with keeps its date", st.Parts)
	}
	app := s.Architecture.Boxes[0]
	if app.Site != "office" || app.Hardware == nil || app.Hardware.Array.Level != "raid1" || len(app.Hardware.Array.Disks) != 2 ||
		len(app.Hardware.PSUs) != 1 || app.Hardware.Support != "" || app.Hardware.ReinstallTime != 4*time.Hour {
		t.Errorf("box %+v, hardware %+v", app, app.Hardware)
	}
	if db := s.Architecture.Boxes[1]; db.Site != "" || db.Hardware != nil {
		t.Errorf("the cloud box %+v has a site or hardware", db)
	}
}

// A model with use needs the catalogue: with none, each is refused, saying
// so; a model given in full needs none.
//
// @test-link [[specification_hardware_directory]]
// @test-link [[rule_validator_hardware_checks]]
func TestModelsWithoutCatalogue(t *testing.T) {
	reg := standIns(t)
	fs := findings(t, reg, readFile(t, hardwareMinimal), Input{})
	if len(fs) != 4 {
		t.Fatalf("%d findings, want one per model:\n%v", len(fs), fs)
	}
	for _, f := range fs {
		if f.Code != CodeModelNotInCatalogue || f.Stage != StageSemantics {
			t.Errorf("finding %v; want %s", f, CodeModelNotInCatalogue)
		}
	}
	inline := editHardware(t, "    - {use: psu-550w}\n",
		`    - {id: psu-550w, kind: psu, label: "550 W power supply", price: "60.00", lead_time: 3d, life: 1825d,
       failure: {modern: [{from: 0d, afr: 1}]}, assumption: "a test model"}
`)
	fs = findings(t, reg, inline, Input{})
	if len(fs) != 3 {
		t.Fatalf("%d findings, want the three models with use:\n%v", len(fs), fs)
	}
	s := mustLoad(t, reg, inline, Input{Hardware: testCatalogue(t, reg)})
	if m, _ := s.Hardware.Model("psu-550w"); m.Price != amount(t, "60.00") {
		t.Errorf("the inline model's price %v, want its own 60.00", m.Price)
	}
}

// A shared site's landlord is filled in by default, and may be given; a
// landlord on a site whose network is its own is refused.
//
// @test-link [[req_sites]]
// @test-link [[rule_shared_premises_network_is_the_landlords]]
func TestLandlord(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	shared := editHardware(t, "kind: office", "kind: shared")
	s := mustLoad(t, reg, shared, Input{Hardware: cat})
	if l := s.Hardware.Sites[0].Landlord; l == nil || *l != (Landlord{Label: "The office's landlord", Repair: hardware.Clock{Clock: "business", Hours: 9}}) {
		t.Errorf("landlord %+v; want the default", l)
	}
	given := editHardware(t, "kind: office", "kind: shared\n      landlord: {label: \"Station F\", repair: {clock: always, hours: 4}}")
	s = mustLoad(t, reg, given, Input{Hardware: cat})
	if l := s.Hardware.Sites[0].Landlord; *l != (Landlord{Label: "Station F", Repair: hardware.Clock{Clock: "always", Hours: 4}}) {
		t.Errorf("landlord %+v; want the one given", l)
	}
	office := editHardware(t, "kind: office", "kind: office\n      landlord: {label: \"Station F\"}")
	one(t, findings(t, reg, office, Input{Hardware: cat}), StageSchema, CodeBadValue, "hardware.sites[0].landlord")
}

// Stage 2 refuses a site box's hardware block out of its shape: hardware
// without a site, a site without hardware, an array without its level, 21
// spares of a model, business hours not in HH:MM, three power supplies.
//
// @test-link [[rule_boxes_on_sites]]
// @test-link [[req_sites]]
// @test-link [[rule_scenario_size_limits]]
func TestHardwareShape(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	for _, c := range []struct {
		name, old, new, code, path string
	}{
		{"hardware without site", "      site: office\n", "", CodeBadValue, "architecture.boxes[0].hardware"},
		{"site without hardware", "size: db-1}", "size: db-1, site: office}", CodeMissingField, "architecture.boxes[1].hardware"},
		{"array without level", "          level: raid1\n", "", CodeMissingField, "architecture.boxes[0].hardware.array.level"},
		{"21 spares", "      parts:\n", "      spares: {hdd-4tb-nas: 21}\n      parts:\n", CodeOutOfRange, "hardware.sites[0].spares.hdd-4tb-nas"},
		{"business hours", "      parts:\n", "      business_hours: {from: \"9h\", to: \"18:00\"}\n      parts:\n", CodeBadValue, "hardware.sites[0].business_hours.from"},
		{"three power supplies", "psus: [{id: p1, model: psu-550w}]", "psus: [{id: p1, model: psu-550w}, {id: p2, model: psu-550w}, {id: p3, model: psu-550w}]",
			CodeOutOfRange, "architecture.boxes[0].hardware.psus"},
		{"use with id", "{use: switch-8p}", "{use: switch-8p, id: switch-8p}", CodeBadValue, "hardware.models[2].id"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, editHardware(t, c.old, c.new), Input{Hardware: cat}), StageSchema, c.code, c.path)
		})
	}
}

// A site's sensors are read in file order; stage 3 refuses a name that is
// not a hardware sensor (unknown, or host_metrics_basic) and a repeat,
// each with one finding.
//
// @test-link [[req_sites]]
// @test-link [[rule_hardware_health_sensor]]
func TestSiteSensors(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	const line = "        - {id: line1, model: isp-pro}\n"
	s := mustLoad(t, reg, editHardware(t, line, line+"      sensors: [hardware_health]\n"), Input{Hardware: cat})
	if got := s.Hardware.Sites[0].Sensors; !reflect.DeepEqual(got, []string{"hardware_health"}) {
		t.Errorf("sensors %v, want [hardware_health]", got)
	}
	if s := mustLoad(t, reg, editHardware(t, line, line+"      sensors: []\n"), Input{Hardware: cat}); s.Hardware.Sites[0].Sensors != nil {
		t.Errorf("sensors: [] read as %v, want none", s.Hardware.Sites[0].Sensors)
	}
	for _, c := range []struct {
		name, list, code, path string
	}{
		{"unknown", "[smoke_detector]", CodeNotHardwareSensor, "hardware.sites[0].sensors[0]"},
		{"host_metrics_basic", "[host_metrics_basic]", CodeNotHardwareSensor, "hardware.sites[0].sensors[0]"},
		{"twice", "[hardware_health, hardware_health]", CodeSensorTwice, "hardware.sites[0].sensors[1]"},
	} {
		t.Run(c.name, func(t *testing.T) {
			one(t, findings(t, reg, editHardware(t, line, line+"      sensors: "+c.list+"\n"), Input{Hardware: cat}), StageSemantics, c.code, c.path)
		})
	}
}

// Business hours given are read; from after to is refused.
//
// @test-link [[req_sites]]
func TestBusinessHours(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	s := mustLoad(t, reg, editHardware(t, "      parts:\n", "      business_hours: {from: \"08:30\", to: \"24:00\"}\n      parts:\n"), Input{Hardware: cat})
	if bh := s.Hardware.Sites[0].BusinessHours; bh != (Hours{From: 8*60 + 30, To: 24 * 60}) {
		t.Errorf("business hours %+v", bh)
	}
	reversed := editHardware(t, "      parts:\n", "      business_hours: {from: \"18:00\", to: \"09:00\"}\n      parts:\n")
	one(t, findings(t, reg, reversed, Input{Hardware: cat}), StageSemantics, CodeWindowReversed, "hardware.sites[0].business_hours")
}

// ReadCatalogue: no directory named, or one that does not exist, is no
// catalogue and no error; the game's directory is read whole; an invalid
// model file is left out, its faults returned beside the catalogue; a
// directory that cannot be read otherwise is an error.
//
// @test-link [[specification_hardware_directory]]
func TestReadCatalogue(t *testing.T) {
	reg := standIns(t)
	for _, dir := range []string{"", filepath.Join(t.TempDir(), "none")} {
		if cat, faults, err := ReadCatalogue(reg, dir); cat != nil || faults != nil || err != nil {
			t.Errorf("ReadCatalogue(%q) = %v, %v, %v; want no catalogue and no error", dir, cat, faults, err)
		}
	}
	want := len(testCatalogue(t, reg).Models())
	cat, faults, err := ReadCatalogue(reg, catalogueDir)
	if err != nil || faults != nil || cat == nil || len(cat.Models()) != want {
		t.Fatalf("the game's catalogue: %v, faults %v, error %v; want its %d models", cat, faults, err, want)
	}

	dir := t.TempDir()
	files, err := filepath.Glob(filepath.Join(catalogueDir, "*"+hardware.Ext))
	if err != nil || len(files) == 0 {
		t.Fatalf("no catalogue file: %v", err)
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(f)), readFile(t, f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "broken"+hardware.Ext), []byte("id: broken\nkind: disk\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cat, faults, err = ReadCatalogue(reg, dir)
	if err != nil || len(faults) == 0 || cat == nil || len(cat.Models()) != want {
		t.Errorf("a catalogue with an invalid file: %v, faults %v, error %v; want its %d valid models and the file's faults", cat, faults, err, want)
	}
	if _, ok := cat.Lookup("broken"); ok {
		t.Error("the invalid model is in the catalogue")
	}

	if cat, faults, err := ReadCatalogue(reg, hardwareMinimal); cat != nil || faults != nil || err == nil {
		t.Errorf("ReadCatalogue on a file = %v, %v, %v; want an error and no catalogue", cat, faults, err)
	}
}

// An override of a model's price applies to that scenario only: the
// catalogue keeps its own, and another scenario using the model sees it.
//
// @test-link [[rule_scenario_hardware_models]]
func TestOverrideIsTheScenarios(t *testing.T) {
	reg := standIns(t)
	cat := testCatalogue(t, reg)
	plain := mustLoad(t, reg, editHardware(t, `{use: hdd-4tb-nas, price: "120.00"}`, "{use: hdd-4tb-nas}"), Input{Hardware: cat})
	over := mustLoad(t, reg, readFile(t, hardwareMinimal), Input{Hardware: cat})
	a, _ := plain.Hardware.Model("hdd-4tb-nas")
	b, _ := over.Hardware.Model("hdd-4tb-nas")
	inCat, _ := cat.Lookup("hdd-4tb-nas")
	if a.Price != inCat.Price || b.Price == inCat.Price {
		t.Errorf("prices %v and %v, catalogue %v: the override is the scenario's alone", a.Price, b.Price, inCat.Price)
	}
}
