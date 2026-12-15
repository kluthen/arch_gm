package validate

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/kluthen/arch_gm/internal/scenario"
	"github.com/kluthen/arch_gm/internal/sim"
)

// hwFixture is a hardware warning fixture whose one warning, its size's
// price, is the one the tests below never look at.
const hwFixture = validDir + "/hw-priced-size/scenario.yaml"

// dayCrash is hwFixture's felt day crash, which leaves the app server down
// to the end.
const dayCrash = `  - id: day-crash
    kind: crash
    target: app
    timing: {window: {from: "2027-01-28T09:00:00Z", to: "2027-01-28T14:00:00Z"}}
    params: {recovery: manual}
    expect: felt
`

// hardwareEdited validates hwFixture, against the game master's catalogue,
// with each old text replaced by its new one, each found exactly once.
func hardwareEdited(t testing.TB, pairs ...string) *Outcome {
	t.Helper()
	data, err := os.ReadFile(hwFixture)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(pairs); i += 2 {
		if bytes.Count(data, []byte(pairs[i])) != 1 {
			t.Fatalf("%q is not in the fixture exactly once", pairs[i])
		}
		data = bytes.Replace(data, []byte(pairs[i]), []byte(pairs[i+1]), 1)
	}
	set := entries(t)
	s, err := scenario.Load(set, data, scenario.Input{Hardware: catalogue(t, set)})
	if err != nil {
		t.Fatalf("the edited fixture does not load: %v", err)
	}
	o, err := Scenario(set, s)
	if err != nil {
		t.Fatal(err)
	}
	if !o.Valid() {
		t.Fatalf("stage %d, findings %v; want valid", o.Stage, o.Findings)
	}
	return o
}

// The idle run draws the parts' failures, and the report lists each with
// its instant, its part and its effect; the healthy run draws none.
//
// @test-link [[rule_validator_runs_with_hardware]]
// @test-link [[rule_validator_report_contents]]
// @test-link [[specification_run_without_drawn_failures]]
func TestIdleRunListsDrawnFailures(t *testing.T) {
	o := hardwareEdited(t, "seed: 4242", "seed: 5",
		"    - {use: hdd-4tb-nas}\n", "    - {use: hdd-4tb-nas, failure: {modern: [{from: 0d, afr: 99.99}], harsh: [{from: 0d, afr: 99.99}]}}\n")
	if len(o.Idle.Failures) == 0 {
		t.Fatal("the idle run draws no failure")
	}
	if len(o.Healthy.Failures) != 0 {
		t.Errorf("the healthy run draws %+v", o.Healthy.Failures)
	}
	r := o.Report()
	if r.Hardware == nil || len(r.Hardware.Failures) != len(o.Idle.Failures) {
		t.Fatalf("the report's hardware %+v; want the idle run's %+v", r.Hardware, o.Idle.Failures)
	}
	for k, f := range o.Idle.Failures {
		want := ReportFailure{Time: o.at(f.Tick), Part: f.Part, Effect: string(f.Effect)}
		if r.Hardware.Failures[k] != want || !slices.Contains([]string{"d1", "d2"}, f.Part) {
			t.Errorf("failure %d: %+v; want %+v, a disk", k, r.Hardware.Failures[k], want)
		}
	}
	if f := o.Idle.Failures[0]; f.Effect != sim.FailureArrayDegraded {
		t.Errorf("the mirror's first failure: %s; want %s", f.Effect, sim.FailureArrayDegraded)
	}
	checkSchema(t, []byte(encoded(t, r)))
	var text bytes.Buffer
	if err := o.WriteText(&text); err != nil {
		t.Fatal(err)
	}
	f := o.Idle.Failures[0]
	if want := f.Part + " fails at " + When(o.Scenario, o.Facts, f.Tick) + ": " + string(f.Effect); !strings.Contains(text.String(), want) {
		t.Errorf("the text lacks %q:\n%s", want, text.String())
	}
}

// A scenario without a hardware block has no hardware in its report.
//
// @test-link [[rule_validator_report_contents]]
func TestNoHardwareNoBlock(t *testing.T) {
	o, err := File(entries(t), nil, fewDays)
	if err != nil {
		t.Fatal(err)
	}
	if r := o.Report(); r.Hardware != nil || strings.Contains(encoded(t, r), `"hardware"`) {
		t.Errorf("a report without hardware has %+v", r.Hardware)
	}
}

// hardware-minimal, whole, is valid against the game master's catalogue;
// archgm validate's test of --hardware checks it cut short, under the race
// detector.
//
// @test-link [[specification_hardware_directory]]
func TestHardwareMinimalValidates(t *testing.T) {
	set := entries(t)
	o, err := File(set, catalogue(t, set), validDir+"/hardware-minimal/scenario.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !o.Valid() {
		t.Errorf("stage %d, findings %v; want valid", o.Stage, o.Findings)
	}
}

// With a UPS in the office, a power cut in business hours shorter than its
// runtime is unnoticed, and one longer than its runtime is felt; a power
// cut, a network outage and a part failure are each judged by ablation.
//
// @test-link [[rule_validator_runs_with_hardware]]
// @test-link [[rule_event_declares_felt_or_unnoticed]]
func TestPowerCutsAndUPS(t *testing.T) {
	o := hardwareEdited(t,
		"    - {use: isp-pro}", "    - {use: isp-pro}\n    - {use: ups-1500va}",
		"        - {id: line1, model: isp-pro}", "        - {id: line1, model: isp-pro}\n        - {id: ups1, model: ups-1500va}",
		dayCrash,
		"  - {id: short-cut, kind: power_cut, target: office, timing: {at: \"2027-01-28T09:00:00Z\"}, params: {duration: 30m}, expect: unnoticed}\n"+
			"  - {id: long-cut, kind: power_cut, target: office, timing: {at: \"2027-01-28T13:00:00Z\"}, params: {duration: 2h}, expect: felt}\n"+
			"  - {id: isp-down, kind: network_outage, target: office, timing: {at: \"2027-01-29T09:00:00Z\"}, params: {duration: 2h}, expect: felt}\n"+
			"  - {id: disk-dies, kind: part_failure, target: d1, timing: {at: \"2027-01-29T13:00:00Z\"}, expect: unnoticed}\n")
	want := map[string]Measured{"short-cut": Unnoticed, "long-cut": Felt, "isp-down": Felt, "disk-dies": Unnoticed}
	for i, e := range o.Scenario.Events {
		if m, ok := want[e.ID]; ok && o.Events[i].Measured != m {
			t.Errorf("%s measured %s; want %s", e.ID, o.Events[i].Measured, m)
		}
	}
}

// A catalogue_change is judged only on firing: unnoticed, with no
// ablation; its report line has no "on".
//
// @test-link [[rule_event_declares_felt_or_unnoticed]]
// @test-link [[rule_validator_report_contents]]
func TestCatalogueChangeJudgedOnFiring(t *testing.T) {
	o := hardwareEdited(t, "    expect: felt", "    expect: felt\n"+
		"  - {id: shortage, kind: catalogue_change, timing: {at: \"2027-01-29T09:00:00Z\"}, params: {model: psu-550w, price: \"160.00\"}, expect: unnoticed}")
	i := len(o.Scenario.Events) - 1
	if e := o.Events[i]; e.Measured != Unnoticed || o.Idle.Events[i].Outcome != sim.EventFiredWithEffect {
		t.Errorf("the catalogue_change: %+v, %s", e, o.Idle.Events[i].Outcome)
	}
	var text bytes.Buffer
	if err := o.WriteText(&text); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text.String(), "shortage: catalogue_change, at tick") {
		t.Errorf("the text's catalogue_change line:\n%s", text.String())
	}
}

// A NAS's size priced per GB-month is warned of, as a site box's monthly
// price is: it is never charged; a NAS size priced 0 is not.
//
// @test-link [[rule_validator_hardware_warnings]]
// @test-link [[specification_object_storage_component]]
func TestNASPricedSizeWarned(t *testing.T) {
	nas := func(price string) *Outcome {
		return hardwareEdited(t,
			"    - {use: psu-550w}\n", "    - {use: psu-550w}\n    - {use: nas-2bay}\n",
			"    - {id: db-1,    for: database", "    - {id: nas-1, for: object_storage, price_gb_month: \""+price+"\"}\n    - {id: db-1,    for: database",
			`    - {id: db,  kind: database, label: "Database",   size: db-1}`+"\n",
			`    - {id: db,  kind: database, label: "Database",   size: db-1}`+"\n"+`    - id: nas
      kind: object_storage
      label: "NAS"
      size: nas-1
      site: office
      hardware:
        array:
          level: raid1
          disks:
            - {id: n1, model: hdd-4tb-nas}
            - {id: n2, model: hdd-4tb-nas}
        psus: [{id: np1, model: psu-550w}]
        enclosure: {id: e1, model: nas-2bay}
`,
			"    - {from: app, to: db}\n", "    - {from: app, to: db}\n    - {from: app, to: nas}\n",
			"{box: db, cpu_ms: 4, calls: 3}]", "{box: db, cpu_ms: 4, calls: 3}, {box: nas, from: app, io_ops: 1}]",
			"sizes: {app: [tower-1], db: [db-1]}", "sizes: {app: [tower-1], db: [db-1], nas: [nas-1]}")
	}
	priced := func(o *Outcome) []string {
		var out []string
		for _, w := range o.Warnings() {
			if w.Code == WarnPricedSize {
				out = append(out, w.Message)
			}
		}
		return out
	}
	want := "the box nas stands on office, and its size nas-1 has a price, 0.023 USD per GB-month, which is never charged: a NAS stores on its own disks"
	if got := priced(nas("0.023")); len(got) != 2 || got[1] != want {
		t.Errorf("priced-size warnings %q; want the app's and %q", got, want)
	}
	if got := priced(nas("0.00")); len(got) != 1 || strings.Contains(got[0], "nas") {
		t.Errorf("priced-size warnings %q; want the app's alone", got)
	}
}
