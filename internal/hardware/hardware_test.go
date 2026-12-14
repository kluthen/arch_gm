package hardware_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kluthen/arch_gm/internal/content"
	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/registry"
	"github.com/kluthen/arch_gm/internal/scenario"
)

const day = 24 * time.Hour

func partKinds(t *testing.T) *registry.Registry[registry.PartKind] {
	t.Helper()
	s := registry.NewSet()
	if err := content.Register(s); err != nil {
		t.Fatal(err)
	}
	return s.PartKinds
}

// Every part kind's model fields form a valid parameter specification.
//
// @test-link [[module_hardware_catalogue]]
// @test-link [[specification_hardware_kind_registries]]
func TestEveryKindsModelSpecIsValid(t *testing.T) {
	for _, e := range partKinds(t).Registered() {
		if errs := hardware.Spec(e).Validate(); errs != nil {
			t.Errorf("%s: %v", e.Name, errs)
		}
	}
}

// The thirteen starting models load from hardware/ and pass the check, with the
// numbers of MS v0.4 §7.6.
//
// @test-link [[req_starting_hardware_catalogue]]
// @test-link [[req_hardware_catalogue]]
// @test-link [[module_hardware_catalogue]]
// @test-link [[rule_failure_rate_presets]]
func TestStartingCatalogueLoads(t *testing.T) {
	c, err := hardware.Load("../../hardware", partKinds(t), scenario.ReadRaw)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range c.Models() {
		ids = append(ids, m.ID)
		if len(m.Sources) == 0 && m.Assumption == "" {
			t.Errorf("%s: neither sources nor an assumption", m.ID)
		}
	}
	want := []string{"hdd-4tb-nas", "hdd-4tb-pro", "isp-consumer", "isp-enterprise", "isp-pro",
		"nas-2bay", "nas-4bay", "psu-550w", "removable-hdd-2tb", "ssd-1tb", "support-nbd", "switch-8p", "ups-1500va"}
	if !slices.Equal(ids, want) {
		t.Fatalf("models %v, want %v", ids, want)
	}

	nas, _ := c.Lookup("hdd-4tb-nas")
	if nas.Kind != "disk" || nas.Price != money.Amount(110_000_000) || nas.LeadTime != 3*day || nas.Life != 1825*day {
		t.Errorf("hdd-4tb-nas: %+v", nas)
	}
	if *nas.Disk != (hardware.Disk{CapacityGB: 4000, Medium: "hdd", UREClass: 14, RebuildMBs: 150, IOPS: 60, MBs: 180}) {
		t.Errorf("hdd-4tb-nas disk: %+v", *nas.Disk)
	}
	wantModern := hardware.Curve{{From: 0, Rate: 1.3}, {From: 2920 * day, Rate: 2.5}, {From: 3650 * day, Rate: 4.25}}
	wantHarsh := hardware.Curve{{From: 0, Rate: 3}, {From: 365 * day, Rate: 6}, {From: 1095 * day, Rate: 9}}
	if !slices.Equal(nas.Failure.Curve(hardware.PresetModern), wantModern) || !slices.Equal(nas.Failure.Curve(hardware.PresetHarsh), wantHarsh) {
		t.Errorf("hdd-4tb-nas curves: %+v", nas.Failure)
	}

	ent, _ := c.Lookup("isp-enterprise")
	if ent.Line == nil || *ent.Line != (hardware.Line{Class: "enterprise", Repair: hardware.Clock{Clock: "always", Hours: 4}, Mbps: 1000}) ||
		ent.Provider != ent.Label || ent.Life != 0 || !slices.Equal(ent.Failure.Modern, hardware.Curve{{Rate: 0.5}}) {
		t.Errorf("isp-enterprise: %+v", ent)
	}
	ups, _ := c.Lookup("ups-1500va")
	if ups.UPS == nil || ups.UPS.Runtime != 50*time.Minute {
		t.Errorf("ups-1500va: %+v", ups)
	}
	nbd, _ := c.Lookup("support-nbd")
	if nbd.Support == nil || nbd.Support.Response != (hardware.Clock{Clock: "business", Hours: 9}) ||
		nbd.LeadTime != 0 || nbd.Failure.Modern != nil || nbd.Price != money.Amount(25_000_000) {
		t.Errorf("support-nbd: %+v", nbd)
	}
}

// Each invalid fixture fails with its own message.
//
// @test-link [[req_hardware_catalogue]]
// @test-link [[module_hardware_catalogue]]
// @test-link [[specification_hardware_kind_registries]]
func TestInvalidModelsFailWithTheirOwnMessage(t *testing.T) {
	kinds := partKinds(t)
	cases := map[string]string{
		"unknown-kind":         `kind: unknown part kind "raid_controller"; this engine knows: disk, enclosure, isp_line, psu, removable_disk, support_contract, switch, ups`,
		"field-not-of-kind":    `unknown parameter "capacity_gb"`,
		"contract-lead-time":   `unknown parameter "lead_time"`,
		"kind-field-missing":   "ure_class: missing required parameter",
		"out-of-range":         "ure_class: 16 is above the maximum 15",
		"first-band-not-zero":  "failure.modern[0].from: the first band starts at 0d, not at 30d",
		"bands-not-increasing": "failure.modern[2].from: 730d does not follow the band before's 730d",
		"afr-of-100":           "failure.harsh[0].afr: an afr of 100 is certain failure",
		"per-year-53":          "failure.modern[0].per_year: 53 is above the maximum 52",
		"too-many-bands":       "failure.modern: 9 items, outside 1 to 8",
		"no-curve":             "failure: no curve",
		"no-source":            "neither sources nor an assumption",
		"not-the-file-name":    `id: "psu-550w" is not the file's name`,
		"Bad_Id":               `id: "Bad_Id" is not an id`,
		"label-too-long":       "label: a label is 1 to 80 characters, not 88",
		"yaml-anchor":          "anchor",
	}
	entries, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(cases) {
		t.Errorf("%d fixtures, %d cases", len(entries), len(cases))
	}
	seen := map[string]string{}
	for _, e := range entries {
		name := strings.TrimSuffix(e.Name(), hardware.Ext)
		want, ok := cases[name]
		if !ok {
			t.Errorf("fixture %s has no case", e.Name())
			continue
		}
		_, err := hardware.ReadFile(filepath.Join("testdata", e.Name()), kinds, scenario.ReadRaw)
		var faults hardware.Faults
		if !errors.As(err, &faults) || len(faults) != 1 {
			t.Errorf("%s: want one fault, got %v", name, err)
			continue
		}
		msg := faults[0].String()
		if !strings.Contains(msg, want) {
			t.Errorf("%s: fault %q, want it to say %q", name, msg, want)
		}
		if other, dup := seen[faults[0].Path+faults[0].Msg]; dup {
			t.Errorf("%s and %s fail with the same message", name, other)
		}
		seen[faults[0].Path+faults[0].Msg] = name
	}
}

// A file over 64 KiB is refused before it is read; a directory's invalid
// file leaves its valid models loaded, the error naming the file.
//
// @test-link [[req_hardware_catalogue]]
// @test-link [[module_hardware_catalogue]]
func TestCatalogueLimitsAndPartialLoad(t *testing.T) {
	kinds := partKinds(t)
	dir := t.TempDir()
	good, err := os.ReadFile("../../hardware/psu-550w.yaml")
	if err != nil {
		t.Fatal(err)
	}
	big := append([]byte("# "+strings.Repeat("x", hardware.MaxFileSize)+"\n"), good...)
	for name, data := range map[string][]byte{"psu-550w.yaml": good, "big.yaml": big, "README.md": []byte("not a model")} {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c, err := hardware.Load(dir, kinds, scenario.ReadRaw)
	var faults hardware.Faults
	if !errors.As(err, &faults) || len(faults) != 1 || !strings.Contains(faults[0].String(), "big.yaml: the file is over the 65536-byte (64 KiB) limit") {
		t.Fatalf("error %v, want the big file refused", err)
	}
	if _, ok := c.Lookup("psu-550w"); !ok || len(c.Models()) != 1 {
		t.Fatalf("models %v, want psu-550w alone", c.Models())
	}

	many := t.TempDir()
	for i := range hardware.MaxFiles + 1 {
		if err := os.WriteFile(filepath.Join(many, fmt.Sprintf("m%04d.yaml", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := hardware.Load(many, kinds, scenario.ReadRaw); err == nil || errors.As(err, &faults) {
		t.Fatalf("1,001 files: error %v, want the limit", err)
	}
	if _, err := hardware.Load(filepath.Join(dir, "missing"), kinds, scenario.ReadRaw); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a missing directory: %v", err)
	}
}
