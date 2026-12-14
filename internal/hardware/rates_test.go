package hardware_test

import (
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/hardware"
	"github.com/kluthen/arch_gm/internal/money"
	"github.com/kluthen/arch_gm/internal/scenario"
)

// checkText checks a model written inline, as a scenario's would be.
func checkText(t *testing.T, text string) (hardware.Model, hardware.Faults) {
	t.Helper()
	raw, err := scenario.ReadRaw([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	return hardware.Check(partKinds(t), raw)
}

// The removable disk and the NAS enclosures load from hardware/ with their
// own fields: a capacity and a rate, a number of bays.
//
// @test-link [[specification_part_kind_removable_disk]]
// @test-link [[specification_part_kind_enclosure]]
// @test-link [[rule_removable_media_and_courier]]
// @test-link [[rule_site_storage_prices]]
func TestRemovableDiskAndEnclosureModels(t *testing.T) {
	c, err := hardware.Load("../../hardware", partKinds(t), scenario.ReadRaw)
	if err != nil {
		t.Fatal(err)
	}
	rem, _ := c.Lookup("removable-hdd-2tb")
	if rem.Kind != "removable_disk" || rem.Removable == nil ||
		*rem.Removable != (hardware.Removable{CapacityGB: 2000, MBs: 120}) ||
		rem.LeadTime == 0 || rem.Life != 0 || rem.Failure.Modern != nil {
		t.Errorf("removable-hdd-2tb: %+v", rem)
	}
	for id, want := range map[string]struct {
		bays  int64
		price money.Amount
	}{"nas-2bay": {2, money.Amount(300_000_000)}, "nas-4bay": {4, money.Amount(600_000_000)}} {
		m, _ := c.Lookup(id)
		if m.Kind != "enclosure" || m.Enclosure == nil || m.Enclosure.Bays != want.bays || m.Price != want.price ||
			m.LeadTime == 0 || m.Life != 0 || m.Failure.Modern != nil || m.Failure.Harsh != nil {
			t.Errorf("%s: %+v", id, m)
		}
	}
}

// An enclosure has 1 to 24 bays and neither a life nor a failure curve; a
// removable disk has a rate.
//
// @test-link [[specification_part_kind_removable_disk]]
// @test-link [[specification_part_kind_enclosure]]
func TestRemovableDiskAndEnclosureRefusals(t *testing.T) {
	enclosure := "id: nas\nkind: enclosure\nlabel: NAS\nprice: \"300.00\"\nlead_time: 5d\nassumption: a test model\n"
	removable := "id: rem\nkind: removable_disk\nlabel: Removable\nprice: \"75.00\"\nlead_time: 3d\ncapacity_gb: 2000\nassumption: a test model\n"
	for name, c := range map[string]struct{ text, want string }{
		"25 bays":           {enclosure + "bays: 25\n", "bays: 25 is above the maximum 24"},
		"no bays":           {enclosure, "bays: missing required parameter"},
		"enclosure life":    {enclosure + "bays: 2\nlife: 1825d\n", `unknown parameter "life"`},
		"enclosure failure": {enclosure + "bays: 2\nfailure: {modern: [{from: 0d, afr: 1}]}\n", `unknown parameter "failure"`},
		"no mb_s":           {removable, "mb_s: missing required parameter"},
	} {
		_, faults := checkText(t, c.text)
		if len(faults) != 1 || !strings.Contains(faults[0].String(), c.want) {
			t.Errorf("%s: faults %v, want one saying %q", name, faults, c.want)
		}
	}
	if _, faults := checkText(t, enclosure+"bays: 24\n"); faults != nil {
		t.Errorf("24 bays: %v", faults)
	}
}

// The starting catalogue's disks carry their operations per second and
// throughput, its internet lines and switch their rate, as decided with
// their sources (spec D495).
//
// @test-link [[specification_hardware_rate_fields]]
// @test-link [[rule_disk_io_is_a_queue]]
// @test-link [[rule_line_rate_for_bulk_transfers]]
// @test-link [[req_starting_hardware_catalogue]]
func TestStartingCatalogueRates(t *testing.T) {
	c, err := hardware.Load("../../hardware", partKinds(t), scenario.ReadRaw)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string][2]int64{
		"hdd-4tb-nas": {60, 180}, "hdd-4tb-pro": {75, 220}, "ssd-1tb": {88_000, 530},
	} {
		m, _ := c.Lookup(id)
		if m.Disk == nil || m.Disk.IOPS != want[0] || m.Disk.MBs != want[1] {
			t.Errorf("%s: disk %+v, want iops %d and mb_s %d", id, m.Disk, want[0], want[1])
		}
	}
	for id, want := range map[string]int64{"isp-consumer": 500, "isp-pro": 800, "isp-enterprise": 1000} {
		m, _ := c.Lookup(id)
		if m.Line == nil || m.Line.Mbps != want {
			t.Errorf("%s: line %+v, want mbps %d", id, m.Line, want)
		}
	}
	if m, _ := c.Lookup("switch-8p"); m.Switch == nil || m.Switch.Mbps != 1000 {
		t.Errorf("switch-8p: switch %+v, want mbps 1000", m.Switch)
	}
}

// A disk without its operations per second or its throughput, an internet
// line without its rate or with one out of range, is refused with its own
// message; a switch without a rate reads as 1,000 Mbit/s.
//
// @test-link [[specification_hardware_rate_fields]]
// @test-link [[req_hardware_catalogue]]
func TestRateFieldsChecked(t *testing.T) {
	disk := "id: d\nkind: disk\nlabel: Disk\nprice: \"100.00\"\nlead_time: 3d\nlife: 1825d\ncapacity_gb: 4000\nmedium: hdd\n" +
		"ure_class: 14\nrebuild_mb_s: 150\nfailure: {modern: [{from: 0d, afr: 1}]}\nassumption: a test model\n"
	line := "id: l\nkind: isp_line\nlabel: Line\nprice: \"35.00\"\nlead_time: 10d\nclass: pro\nrepair: {clock: business, hours: 9}\n" +
		"failure: {modern: [{from: 0d, per_year: 1}]}\nassumption: a test model\n"
	for name, c := range map[string]struct{ text, want string }{
		"disk without iops":  {disk + "mb_s: 180\n", "iops: missing required parameter"},
		"disk without mb_s":  {disk + "iops: 60\n", "mb_s: missing required parameter"},
		"disk iops of 0":     {disk + "iops: 0\nmb_s: 180\n", "iops: 0 is below the minimum 1"},
		"line without mbps":  {line, "mbps: missing required parameter"},
		"line mbps too high": {line + "mbps: 100001\n", "mbps: 100001 is above the maximum 100000"},
		"line mbps of 0":     {line + "mbps: 0\n", "mbps: 0 is below the minimum 1"},
	} {
		_, faults := checkText(t, c.text)
		if len(faults) != 1 || !strings.Contains(faults[0].String(), c.want) {
			t.Errorf("%s: faults %v, want one saying %q", name, faults, c.want)
		}
	}
	m, faults := checkText(t, "id: s\nkind: switch\nlabel: Switch\nprice: \"60.00\"\nlead_time: 2d\nlife: 2920d\n"+
		"failure: {modern: [{from: 0d, afr: 2}]}\nassumption: a test model\n")
	if faults != nil || m.Switch == nil || m.Switch.Mbps != 1000 || m.Fields["mbps"].Int != 1000 {
		t.Errorf("a switch without mbps: %+v, %v; want 1000", m.Switch, faults)
	}
}
